package xds

import core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"

// ClusterHash is a cache.NodeHash that keys a node by its node.cluster.
type ClusterHash struct{}

func (ClusterHash) ID(node *core.Node) string { return node.GetCluster() }
