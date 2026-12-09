package xds

import (
	"context"
	"fmt"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"

	clusterservice "github.com/envoyproxy/go-control-plane/envoy/service/cluster/v3"
	discoverygrpc "github.com/envoyproxy/go-control-plane/envoy/service/discovery/v3"
	endpointservice "github.com/envoyproxy/go-control-plane/envoy/service/endpoint/v3"
	listenerservice "github.com/envoyproxy/go-control-plane/envoy/service/listener/v3"
	routeservice "github.com/envoyproxy/go-control-plane/envoy/service/route/v3"
	runtimeservice "github.com/envoyproxy/go-control-plane/envoy/service/runtime/v3"
	secretservice "github.com/envoyproxy/go-control-plane/envoy/service/secret/v3"
	"github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	"github.com/envoyproxy/go-control-plane/pkg/server/v3"

	"github.com/ultra-coins/load-balancer/servers/internal/conf"
)

// Run serves the snapshots in snapshotCache on c.Port over mutual TLS, and the
// gRPC health service in plaintext on c.HealthPort, until ctx is canceled or
// serving fails. The health service reports SERVING once ready is closed.
func Run(ctx context.Context, c conf.XDSConf, snapshotCache cache.SnapshotCache, ready <-chan struct{}) error {
	tlsConfig, err := mutualTLSConfig(c.TLS)
	if err != nil {
		return err
	}
	grpcServer := grpc.NewServer(
		grpc.Creds(credentials.NewTLS(tlsConfig)),
		grpc.MaxConcurrentStreams(c.GRPC.MaxConcurrentStreams),
		grpc.KeepaliveParams(keepalive.ServerParameters{
			Time:    c.GRPC.KeepaliveTime,
			Timeout: c.GRPC.KeepaliveTimeout,
		}),
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime:             c.GRPC.KeepaliveMinTime,
			PermitWithoutStream: true,
		}),
	)
	register(grpcServer, server.NewServer(ctx, snapshotCache, newCallbacks()))

	healthServer := health.NewServer()
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	healthGRPC := grpc.NewServer()
	healthpb.RegisterHealthServer(healthGRPC, healthServer)
	go func() {
		select {
		case <-ready:
			healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
		case <-ctx.Done():
		}
	}()

	lc := &net.ListenConfig{}
	lis, err := lc.Listen(ctx, "tcp", fmt.Sprintf(":%d", c.Port))
	if err != nil {
		return err
	}
	healthLis, err := lc.Listen(ctx, "tcp", fmt.Sprintf(":%d", c.HealthPort))
	if err != nil {
		_ = lis.Close()
		return err
	}

	go func() {
		<-ctx.Done()
		healthServer.Shutdown()
		grpcServer.GracefulStop()
		healthGRPC.GracefulStop()
	}()
	errs := make(chan error, 2)
	go func() { errs <- healthGRPC.Serve(healthLis) }()
	go func() { errs <- grpcServer.Serve(lis) }()
	err = <-errs
	grpcServer.Stop()
	healthGRPC.Stop()
	return err
}

func register(grpcServer *grpc.Server, srv server.Server) {
	discoverygrpc.RegisterAggregatedDiscoveryServiceServer(grpcServer, srv)
	endpointservice.RegisterEndpointDiscoveryServiceServer(grpcServer, srv)
	clusterservice.RegisterClusterDiscoveryServiceServer(grpcServer, srv)
	routeservice.RegisterRouteDiscoveryServiceServer(grpcServer, srv)
	listenerservice.RegisterListenerDiscoveryServiceServer(grpcServer, srv)
	secretservice.RegisterSecretDiscoveryServiceServer(grpcServer, srv)
	runtimeservice.RegisterRuntimeDiscoveryServiceServer(grpcServer, srv)
}
