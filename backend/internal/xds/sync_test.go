package xds

import (
	"context"
	"errors"
	"testing"

	"github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	"github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/domain"
	"github.com/appare45/load-balancer/internal/route"
	"github.com/appare45/load-balancer/internal/target"
	"github.com/appare45/load-balancer/internal/user"
)

type fakeSites struct {
	sites []route.Site
	err   error
}

func (f *fakeSites) ListSites(context.Context) ([]route.Site, error) { return f.sites, f.err }

var testConf = conf.XDSConf{NodeID: "node", RouteName: "route", ListenerName: "listener", ListenerPort: 10000, HostSuffix: "lb.local"}

func site(domainID string, ip string) route.Site {
	return route.Site{
		Domain: domain.Domain{ID: domain.ID(domainID), Name: "web", UserID: user.ID("u1")},
		Destination: route.Destination{
			Group:   target.Group{ID: target.GroupID("g1"), UserID: user.ID("u1")},
			Targets: []target.Target{{IP: ip, Port: 80}},
		},
	}
}

func version(t *testing.T, c cache.SnapshotCache) string {
	t.Helper()
	snap, err := c.GetSnapshot(testConf.NodeID)
	require.NoError(t, err)
	return snap.GetVersion(resource.ClusterType)
}

func TestSync(t *testing.T) {
	ctx := context.Background()
	sites := &fakeSites{sites: []route.Site{site("d1", "10.0.0.1")}}
	c := cache.NewSnapshotCache(false, cache.IDHash{}, nil)
	s := NewSyncer(testConf, sites, c)

	require.NoError(t, s.Sync(ctx))
	first := version(t, c)

	sites.sites = []route.Site{site("d1", "10.0.0.2")}
	require.NoError(t, s.Sync(ctx))
	second := version(t, c)
	assert.NotEqual(t, first, second, "changed sites get a new version")

	sites.err = errors.New("db down")
	require.Error(t, s.Sync(ctx))
	assert.Equal(t, second, version(t, c), "a failed read keeps the last snapshot")
}

func TestSyncVersionSurvivesRestart(t *testing.T) {
	ctx := context.Background()
	sites := &fakeSites{sites: []route.Site{site("d1", "10.0.0.1")}}

	versions := make([]string, 2)
	for i := range versions {
		c := cache.NewSnapshotCache(false, cache.IDHash{}, nil)
		require.NoError(t, NewSyncer(testConf, sites, c).Sync(ctx))
		versions[i] = version(t, c)
	}
	assert.Equal(t, versions[0], versions[1])
}

func TestSyncLeavesUnservedTypesUnversioned(t *testing.T) {
	c := cache.NewSnapshotCache(false, cache.IDHash{}, nil)
	require.NoError(t, NewSyncer(testConf, &fakeSites{sites: []route.Site{site("d1", "10.0.0.1")}}, c).Sync(context.Background()))

	snap, err := c.GetSnapshot(testConf.NodeID)
	require.NoError(t, err)
	assert.Empty(t, snap.GetVersion(resource.EndpointType))
}
