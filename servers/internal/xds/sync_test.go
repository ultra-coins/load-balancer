package xds

import (
	"context"
	"errors"
	"testing"

	"github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	"github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ultra-coins/load-balancer/servers/internal/conf"
	"github.com/ultra-coins/load-balancer/servers/internal/domain"
	"github.com/ultra-coins/load-balancer/servers/internal/route"
	"github.com/ultra-coins/load-balancer/servers/internal/target"
	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

type fakeSites struct {
	sites []route.Site
	err   error
}

func (f *fakeSites) ListSites(context.Context) ([]route.Site, error) { return f.sites, f.err }

var testConf = conf.XDSConf{NodeCluster: "cluster", RouteName: "route", ListenerName: "listener", ListenerPort: 10000, HostSuffix: "lb.local"}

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
	snap, err := c.GetSnapshot(testConf.NodeCluster)
	require.NoError(t, err)
	return snap.GetVersion(resource.ClusterType)
}

// countingCache counts the snapshots set in it.
type countingCache struct {
	cache.SnapshotCache
	sets int
}

func (c *countingCache) SetSnapshot(ctx context.Context, node string, snap cache.ResourceSnapshot) error {
	c.sets++
	return c.SnapshotCache.SetSnapshot(ctx, node, snap)
}

func TestSync(t *testing.T) {
	ctx := context.Background()
	sites := &fakeSites{sites: []route.Site{site("d1", "10.0.0.1")}}
	c := &countingCache{SnapshotCache: cache.NewSnapshotCache(false, ClusterHash{}, nil)}
	s := NewSyncer(testConf, sites, c)

	require.NoError(t, s.Sync(ctx))
	require.NoError(t, s.Sync(ctx))
	assert.Equal(t, 1, c.sets, "unchanged sites do not set the snapshot again")

	sites.sites = []route.Site{site("d1", "10.0.0.2")}
	require.NoError(t, s.Sync(ctx))
	assert.Equal(t, 2, c.sets, "changed sites set a new snapshot")
	changed := version(t, c)

	sites.err = errors.New("db down")
	require.Error(t, s.Sync(ctx))
	assert.Equal(t, 2, c.sets)
	assert.Equal(t, changed, version(t, c), "a failed read keeps the last snapshot")
}

func TestSyncNotReadyWhileFailing(t *testing.T) {
	s := NewSyncer(testConf, &fakeSites{err: errors.New("db down")}, cache.NewSnapshotCache(false, ClusterHash{}, nil))

	require.Error(t, s.Sync(context.Background()))
	select {
	case <-s.Ready():
		t.Fatal("ready without a snapshot")
	default:
	}
}
