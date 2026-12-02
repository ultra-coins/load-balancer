package xds

import (
	route "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"

	"github.com/appare45/load-balancer/internal/conf"
)

func makeRoute(c conf.XDSConf) *route.RouteConfiguration {
	return &route.RouteConfiguration{
		Name: c.RouteName,
		VirtualHosts: []*route.VirtualHost{{
			Name:    "local_service",
			Domains: []string{"*"},
			Routes: []*route.Route{{
				Match: &route.RouteMatch{
					PathSpecifier: &route.RouteMatch_Prefix{
						Prefix: "/",
					},
				},
				Action: &route.Route_Route{
					Route: &route.RouteAction{
						ClusterSpecifier: &route.RouteAction_Cluster{
							Cluster: c.ClusterName,
						},
						HostRewriteSpecifier: &route.RouteAction_HostRewriteLiteral{
							HostRewriteLiteral: upstreamHost,
						},
					},
				},
			}},
		}},
	}
}
