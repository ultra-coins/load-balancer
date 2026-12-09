package xds

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	"github.com/ultra-coins/load-balancer/servers/internal/conf"
)

type pki struct {
	dir  string
	ca   *x509.Certificate
	caKy *ecdsa.PrivateKey
}

func newPKI(t *testing.T) *pki {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test-ca"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)
	ca, err := x509.ParseCertificate(der)
	require.NoError(t, err)
	p := &pki{dir: t.TempDir(), ca: ca, caKy: key}
	p.write(t, "ca.crt", "CERTIFICATE", der)
	return p
}

func (p *pki) write(t *testing.T, name, typ string, der []byte) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(p.dir, name), pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: der}), 0o600))
}

// issue signs a leaf for usage and writes <name>.crt and <name>.key.
func (p *pki) issue(t *testing.T, name string, usage x509.ExtKeyUsage) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: name},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{usage},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, p.ca, &key.PublicKey, p.caKy)
	require.NoError(t, err)
	keyDER, err := x509.MarshalECPrivateKey(key)
	require.NoError(t, err)
	p.write(t, name+".crt", "CERTIFICATE", der)
	p.write(t, name+".key", "EC PRIVATE KEY", keyDER)
	cert, err := tls.LoadX509KeyPair(filepath.Join(p.dir, name+".crt"), filepath.Join(p.dir, name+".key"))
	require.NoError(t, err)
	return cert
}

// freePorts returns n distinct free ports.
func freePorts(t *testing.T, n int) []uint {
	t.Helper()
	ports := make([]uint, n)
	for i := range ports {
		lis, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		defer lis.Close()
		ports[i] = uint(lis.Addr().(*net.TCPAddr).Port)
	}
	return ports
}

func TestRunHealthFollowsReady(t *testing.T) {
	p := newPKI(t)
	p.issue(t, "server", x509.ExtKeyUsageServerAuth)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	conf := testConf
	ports := freePorts(t, 2)
	conf.Port, conf.HealthPort = ports[0], ports[1]
	conf.TLS = confTLS(p, "server")
	ready := make(chan struct{})
	go func() { _ = Run(ctx, conf, cache.NewSnapshotCache(false, ClusterHash{}, nil), ready) }()

	conn, err := grpc.NewClient(net.JoinHostPort("127.0.0.1", strconv.FormatUint(uint64(conf.HealthPort), 10)), grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	defer conn.Close()
	client := healthpb.NewHealthClient(conn)

	serving := func() healthpb.HealthCheckResponse_ServingStatus {
		resp, err := client.Check(ctx, &healthpb.HealthCheckRequest{})
		if err != nil {
			return healthpb.HealthCheckResponse_UNKNOWN
		}
		return resp.Status
	}
	require.Eventually(t, func() bool { return serving() == healthpb.HealthCheckResponse_NOT_SERVING }, 2*time.Second, 20*time.Millisecond)

	close(ready)
	assert.Eventually(t, func() bool { return serving() == healthpb.HealthCheckResponse_SERVING }, 2*time.Second, 20*time.Millisecond)
}

func TestRunRequiresClientCertificateFromClientCA(t *testing.T) {
	p := newPKI(t)
	p.issue(t, "server", x509.ExtKeyUsageServerAuth)
	good := p.issue(t, "good", x509.ExtKeyUsageClientAuth)
	other := newPKI(t).issue(t, "other", x509.ExtKeyUsageClientAuth)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	conf := testConf
	ports := freePorts(t, 2)
	conf.Port, conf.HealthPort = ports[0], ports[1]
	conf.TLS = confTLS(p, "server")
	go func() { _ = Run(ctx, conf, cache.NewSnapshotCache(false, ClusterHash{}, nil), make(chan struct{})) }()

	roots := x509.NewCertPool()
	roots.AddCert(p.ca)
	check := func(certs ...tls.Certificate) error {
		creds := credentials.NewTLS(&tls.Config{RootCAs: roots, Certificates: certs, MinVersion: tls.VersionTLS13})
		conn, err := grpc.NewClient(net.JoinHostPort("127.0.0.1", strconv.FormatUint(uint64(conf.Port), 10)), grpc.WithTransportCredentials(creds))
		require.NoError(t, err)
		defer conn.Close()
		cctx, ccancel := context.WithTimeout(ctx, time.Second)
		defer ccancel()
		_, err = healthpb.NewHealthClient(conn).Check(cctx, &healthpb.HealthCheckRequest{})
		return err
	}

	// The xDS port serves no health service, so a call that gets through the
	// handshake is answered with Unimplemented rather than Unavailable.
	assert.Eventually(t, func() bool {
		err := check(good)
		return err != nil && status.Code(err) == codes.Unimplemented
	}, 2*time.Second, 50*time.Millisecond)
	assert.Equal(t, codes.Unavailable, status.Code(check()))
	assert.Equal(t, codes.Unavailable, status.Code(check(other)))
}

func confTLS(p *pki, server string) conf.TLSConf {
	return conf.TLSConf{
		CertFile:     filepath.Join(p.dir, server+".crt"),
		KeyFile:      filepath.Join(p.dir, server+".key"),
		ClientCAFile: filepath.Join(p.dir, "ca.crt"),
	}
}

func TestRunFailsAtStartWhenTLSFilesAreMissing(t *testing.T) {
	conf := testConf
	conf.TLS = confTLS(&pki{dir: t.TempDir()}, "server")

	err := Run(context.Background(), conf, cache.NewSnapshotCache(false, ClusterHash{}, nil), make(chan struct{}))

	assert.Error(t, err)
}
