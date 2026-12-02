// Package snapshot translates the sites stored in the database into the xDS
// snapshot served to envoy.
package snapshot

import (
	"errors"
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/wrapperspb"

	cluster "github.com/envoyproxy/go-control-plane/envoy/config/cluster/v3"
	core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	endpoint "github.com/envoyproxy/go-control-plane/envoy/config/endpoint/v3"
	route "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
	"github.com/envoyproxy/go-control-plane/pkg/cache/types"
	"github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	"github.com/envoyproxy/go-control-plane/pkg/resource/v3"

	"github.com/appare45/load-balancer/internal/conf"
	routemodel "github.com/appare45/load-balancer/internal/route"
)

var (
	// ErrCrossOwner is returned when a site sends traffic to a target group
	// of another user.
	ErrCrossOwner = errors.New("site routes to a target group of another user")
	// ErrNoDestination is returned for a site without a target group.
	ErrNoDestination = errors.New("site has no target group")
	// ErrDuplicateHost is returned when two sites are served on the same host.
	ErrDuplicateHost = errors.New("host served by more than one site")
)

// Validate returns the first of ErrNoDestination, ErrCrossOwner and
// ErrDuplicateHost that the sites would cause in the snapshot.
func Validate(hostSuffix string, sites []routemodel.Site) error {
	hosts := make(map[string]bool, len(sites))
	for _, s := range sites {
		if len(s.Destinations) == 0 {
			return fmt.Errorf("domain %s: %w", s.Domain.ID, ErrNoDestination)
		}
		for _, d := range s.Destinations {
			if d.Group.UserID != s.Domain.UserID {
				return fmt.Errorf("domain %s, target group %s: %w", s.Domain.ID, d.Group.ID, ErrCrossOwner)
			}
		}
		host := Host(hostSuffix, s)
		if hosts[host] {
			return fmt.Errorf("host %s: %w", host, ErrDuplicateHost)
		}
		hosts[host] = true
	}
	return nil
}

// BuildSnapshot returns the snapshot that sends the traffic of each site's
// host to its target groups, split evenly. It returns what Validate returns
// for sites that would give a wrong configuration.
func BuildSnapshot(c conf.XDSConf, version string, sites []routemodel.Site) (*cache.Snapshot, error) {
	if err := Validate(c.HostSuffix, sites); err != nil {
		return nil, err
	}
	var clusters []types.Resource
	seen := map[string]bool{}
	virtualHosts := make([]*route.VirtualHost, 0, len(sites))
	for _, s := range sites {
		for _, d := range s.Destinations {
			name := clusterName(d)
			if seen[name] {
				continue
			}
			seen[name] = true
			clusters = append(clusters, makeGroupCluster(name, d))
		}
		virtualHosts = append(virtualHosts, makeVirtualHost(c.HostSuffix, s))
	}

	return cache.NewSnapshot(version, map[resource.Type][]types.Resource{
		resource.ClusterType: clusters,
		resource.RouteType: {&route.RouteConfiguration{
			Name:                     c.RouteName,
			VirtualHosts:             virtualHosts,
			IgnorePortInHostMatching: true,
		}},
		resource.ListenerType: {HTTPListener(c)},
	})
}

// Host returns the host name the site's domain is served on under hostSuffix.
func Host(hostSuffix string, s routemodel.Site) string {
	return fmt.Sprintf("%s-%s.%s", s.Domain.Name, s.Domain.ID, hostSuffix)
}

func clusterName(d routemodel.Destination) string {
	return string(d.Group.ID)
}

func makeGroupCluster(name string, d routemodel.Destination) *cluster.Cluster {
	lbEndpoints := make([]*endpoint.LbEndpoint, 0, len(d.Targets))
	for _, t := range d.Targets {
		lbEndpoints = append(lbEndpoints, &endpoint.LbEndpoint{
			HostIdentifier: &endpoint.LbEndpoint_Endpoint{
				Endpoint: &endpoint.Endpoint{
					Address: &core.Address{
						Address: &core.Address_SocketAddress{
							SocketAddress: &core.SocketAddress{
								Protocol:      core.SocketAddress_TCP,
								Address:       t.IP,
								PortSpecifier: &core.SocketAddress_PortValue{PortValue: uint32(t.Port)},
							},
						},
					},
				},
			},
		})
	}
	return &cluster.Cluster{
		Name:                 name,
		ConnectTimeout:       durationpb.New(5 * time.Second),
		ClusterDiscoveryType: &cluster.Cluster_Type{Type: cluster.Cluster_STATIC},
		LbPolicy:             cluster.Cluster_ROUND_ROBIN,
		LoadAssignment: &endpoint.ClusterLoadAssignment{
			ClusterName: name,
			Endpoints:   []*endpoint.LocalityLbEndpoints{{LbEndpoints: lbEndpoints}},
		},
	}
}

func makeVirtualHost(hostSuffix string, s routemodel.Site) *route.VirtualHost {
	weighted := make([]*route.WeightedCluster_ClusterWeight, 0, len(s.Destinations))
	for _, d := range s.Destinations {
		weighted = append(weighted, &route.WeightedCluster_ClusterWeight{
			Name:   clusterName(d),
			Weight: wrapperspb.UInt32(1),
		})
	}
	return &route.VirtualHost{
		Name:    string(s.Domain.ID),
		Domains: []string{Host(hostSuffix, s)},
		Routes: []*route.Route{{
			Match: &route.RouteMatch{PathSpecifier: &route.RouteMatch_Prefix{Prefix: "/"}},
			Action: &route.Route_Route{Route: &route.RouteAction{
				ClusterSpecifier: &route.RouteAction_WeightedClusters{
					WeightedClusters: &route.WeightedCluster{Clusters: weighted},
				},
			}},
		}},
	}
}
