package conf

import (
	"time"

	"github.com/caarlos0/env/v11"
)

// XDSConf configures the xDS control plane.
type XDSConf struct {
	// Port is where the xDS management server listens.
	Port uint `env:"XDS_PORT" envDefault:"18000"`
	// NodeCluster is the node.cluster of the envoys the snapshot is served
	// to. Envoys of one cluster share a snapshot whatever their node IDs.
	NodeCluster string `env:"XDS_NODE_CLUSTER" envDefault:"load-balancer"`

	RouteName    string `env:"XDS_ROUTE_NAME" envDefault:"local_route"`
	ListenerName string `env:"XDS_LISTENER_NAME" envDefault:"listener_0"`
	// HostSuffix is the DNS zone the domains are served under: a domain is
	// served on <name>-<id>.<HostSuffix>.
	HostSuffix string `env:"XDS_HOST_SUFFIX" envDefault:"lb.local"`
	// ListenerPort is where envoy accepts the proxied traffic.
	ListenerPort uint32 `env:"XDS_LISTENER_PORT" envDefault:"10000"`
	// HealthPort is where the plaintext gRPC health service listens, for
	// probes that cannot present a client certificate.
	HealthPort uint `env:"XDS_HEALTH_PORT" envDefault:"18001"`

	// PollInterval is how often the sites are read from the database.
	PollInterval time.Duration `env:"XDS_POLL_INTERVAL" envDefault:"5s"`
	DB           DBConf

	// TLS authenticates the management server and its clients.
	TLS TLSConf

	// GRPC bounds the streams and connections of the management server.
	GRPC GRPCConf
}

// TLSConf locates the PEM files of the mutual TLS of the management server.
// The files are read on every handshake, so a renewed certificate is used
// without a restart.
type TLSConf struct {
	CertFile     string `env:"XDS_TLS_CERT_FILE,required"`
	KeyFile      string `env:"XDS_TLS_KEY_FILE,required"`
	ClientCAFile string `env:"XDS_TLS_CLIENT_CA_FILE,required"`
}

// GRPCConf configures the gRPC server of the management server.
type GRPCConf struct {
	MaxConcurrentStreams uint32        `env:"XDS_GRPC_MAX_CONCURRENT_STREAMS" envDefault:"1000000"`
	KeepaliveTime        time.Duration `env:"XDS_GRPC_KEEPALIVE_TIME" envDefault:"30s"`
	KeepaliveTimeout     time.Duration `env:"XDS_GRPC_KEEPALIVE_TIMEOUT" envDefault:"5s"`
	KeepaliveMinTime     time.Duration `env:"XDS_GRPC_KEEPALIVE_MIN_TIME" envDefault:"30s"`
}

// NewXDSConf reads the xDS configuration from the environment.
func NewXDSConf() (*XDSConf, error) {
	var c XDSConf
	if err := env.Parse(&c); err != nil {
		return nil, err
	}
	return &c, nil
}
