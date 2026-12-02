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

func TestSync(t *testing.T) {
	ctx := context.Background()
	sites := &fakeSites{sites: []route.Site{site("d1", "10.0.0.1")}}
	c := cache.NewSnapshotCache(false, ClusterHash{}, nil)
	s := NewSyncer(testConf, sites, c)

	select {
	case <-s.Ready():
		t.Fatal("ready before the first snapshot")
	default:
	}
	require.NoError(t, s.Sync(ctx))
	<-s.Ready()
	first := version(t, c)

	sites.sites = []route.Site{site("d1", "10.0.0.2")}
	require.NoError(t, s.Sync(ctx))
	second := version(t, c)
	assert.NotEqual(t, first, second, "changed sites get a new version")

	sites.err = errors.New("db down")
	require.Error(t, s.Sync(ctx))
	assert.Equal(t, second, version(t, c), "a failed read keeps the last snapshot")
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
