package xds

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"os"

	"github.com/ultra-coins/load-balancer/servers/internal/conf"
)

// mutualTLSConfig returns the server config that requires every client to
// present a certificate signed by the client CA. The files are read on each
// handshake. It fails if they cannot be read now.
func mutualTLSConfig(c conf.TLSConf) (*tls.Config, error) {
	if _, err := loadServerTLS(c); err != nil {
		return nil, err
	}
	return &tls.Config{
		GetConfigForClient: func(*tls.ClientHelloInfo) (*tls.Config, error) { return loadServerTLS(c) },
	}, nil
}

func loadServerTLS(c conf.TLSConf) (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(c.CertFile, c.KeyFile)
	if err != nil {
		return nil, err
	}
	caPEM, err := os.ReadFile(c.ClientCAFile)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		return nil, errors.New("no certificate in " + c.ClientCAFile)
	}
	return &tls.Config{
		MinVersion:   tls.VersionTLS13,
		NextProtos:   []string{"h2"},
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    pool,
	}, nil
}
