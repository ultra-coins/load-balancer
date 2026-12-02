package xds

import (
	"testing"

	core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	"github.com/stretchr/testify/assert"
)

func TestClusterHash(t *testing.T) {
	a := &core.Node{Id: "envoy-a", Cluster: "lb"}
	b := &core.Node{Id: "envoy-b", Cluster: "lb"}
	assert.Equal(t, ClusterHash{}.ID(a), ClusterHash{}.ID(b))
	assert.NotEqual(t, ClusterHash{}.ID(a), ClusterHash{}.ID(&core.Node{Id: "envoy-a", Cluster: "other"}))
}
