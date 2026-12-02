// Package xds builds the resources served to envoy and runs the xDS server.
package xds

import (
	"github.com/envoyproxy/go-control-plane/pkg/cache/types"
	"github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	"github.com/envoyproxy/go-control-plane/pkg/resource/v3"

	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/snapshot"
)

// The example upstream every request is proxied to.
const (
	upstreamHost = "www.envoyproxy.io"
	upstreamPort = 80
)

// GenerateSnapshot returns the snapshot that proxies every request to the example upstream.
func GenerateSnapshot(c conf.XDSConf) *cache.Snapshot {
	snap, _ := cache.NewSnapshot("1",
		map[resource.Type][]types.Resource{
			resource.ClusterType:  {makeCluster(c)},
			resource.RouteType:    {makeRoute(c)},
			resource.ListenerType: {snapshot.HTTPListener(c)},
		},
	)
	return snap
}
