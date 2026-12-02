// Package snapshot translates the sites stored in the database into the xDS
// snapshot served to envoy.
package snapshot

import (
	"errors"
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/durationpb"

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
	// ErrDuplicateHost is returned when more than one site is served on the
	// same host.
	ErrDuplicateHost = errors.New("host served by more than one site")
)

// Rejection is a site left out of the snapshot, with why.
type Rejection struct {
	Site routemodel.Site
	// Err wraps ErrCrossOwner or ErrDuplicateHost.
	Err error
}

// Validate splits the sites into those that can be served and those that
// cannot. Of sites sharing a host none is served, since which of them owns the
// host is not known.
func Validate(hostSuffix string, sites []routemodel.Site) (valid []routemodel.Site, rejected []Rejection) {
	sitesOfHost := make(map[string]int, len(sites))
	for _, s := range sites {
		sitesOfHost[Host(hostSuffix, s)]++
	}
	for _, s := range sites {
		host := Host(hostSuffix, s)
		switch {
		case s.Destination.Group.UserID != s.Domain.UserID:
			rejected = append(rejected, Rejection{s, fmt.Errorf("domain %s, target group %s: %w", s.Domain.ID, s.Destination.Group.ID, ErrCrossOwner)})
		case sitesOfHost[host] > 1:
			rejected = append(rejected, Rejection{s, fmt.Errorf("domain %s, host %s: %w", s.Domain.ID, host, ErrDuplicateHost)})
		default:
			valid = append(valid, s)
		}
	}
	return valid, rejected
}

// BuildSnapshot returns the snapshot that sends the traffic of each site's
// host to its target group. Sites that Validate rejects are left out and
// returned, so that one broken site does not stop the others.
func BuildSnapshot(c conf.XDSConf, version string, sites []routemodel.Site) (*cache.Snapshot, []Rejection, error) {
	sites, rejected := Validate(c.HostSuffix, sites)
	var clusters []types.Resource
	seen := map[string]bool{}
	virtualHosts := make([]*route.VirtualHost, 0, len(sites))
	for _, s := range sites {
		if name := clusterName(s.Destination); !seen[name] {
			seen[name] = true
			clusters = append(clusters, makeGroupCluster(name, s.Destination))
		}
		virtualHosts = append(virtualHosts, makeVirtualHost(c.HostSuffix, s))
	}

	snap, err := cache.NewSnapshot(version, map[resource.Type][]types.Resource{
		resource.ClusterType: clusters,
		resource.RouteType: {&route.RouteConfiguration{
			Name:                     c.RouteName,
			VirtualHosts:             virtualHosts,
			IgnorePortInHostMatching: true,
		}},
		resource.ListenerType: {HTTPListener(c)},
	})
	return snap, rejected, err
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
	return &route.VirtualHost{
		Name:    string(s.Domain.ID),
		Domains: []string{Host(hostSuffix, s)},
		Routes: []*route.Route{{
			Match: &route.RouteMatch{PathSpecifier: &route.RouteMatch_Prefix{Prefix: "/"}},
			Action: &route.Route_Route{Route: &route.RouteAction{
				ClusterSpecifier: &route.RouteAction_Cluster{Cluster: clusterName(s.Destination)},
			}},
		}},
	}
}
