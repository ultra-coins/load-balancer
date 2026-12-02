package snapshot

import (
	"encoding/json"
	"testing"

	route "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
	"github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	"github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	"github.com/gkampitakis/go-snaps/snaps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/domain"
	routemodel "github.com/appare45/load-balancer/internal/route"
	"github.com/appare45/load-balancer/internal/target"
	"github.com/appare45/load-balancer/internal/user"
)

var testConf = conf.XDSConf{RouteName: "route", ListenerName: "listener", ListenerPort: 10000, HostSuffix: "lb.local"}

func group(id string, owner string, targets ...target.Target) routemodel.Destination {
	return routemodel.Destination{Group: target.Group{ID: target.GroupID(id), UserID: user.ID(owner)}, Targets: targets}
}

func site(id, name, owner string, dest routemodel.Destination) routemodel.Site {
	return routemodel.Site{Domain: domain.Domain{ID: domain.ID(id), Name: name, UserID: user.ID(owner)}, Destination: dest}
}

func TestBuildSnapshot(t *testing.T) {
	g1 := group("g1", "u1", target.Target{IP: "10.0.0.1", Port: 80}, target.Target{IP: "10.0.0.2", Port: 80})
	empty := group("g2", "u1")

	cases := map[string][]routemodel.Site{
		"no_sites":       nil,
		"single_group":   {site("d1", "web", "u1", g1)},
		"shared_cluster": {site("d1", "web", "u1", g1), site("d2", "api", "u1", g1)},
		"empty_group":    {site("d1", "web", "u1", empty)},
	}
	for name, sites := range cases {
		t.Run(name, func(t *testing.T) {
			snap, rejected, err := BuildSnapshot(testConf, sites)
			require.NoError(t, err)
			require.Empty(t, rejected)
			require.NoError(t, snap.Consistent())
			snaps.MatchStandaloneJSON(t, snapshotJSON(t, snap))
		})
	}
}

func TestBuildSnapshotLeavesOutInvalidSites(t *testing.T) {
	g := group("g1", "u1", target.Target{IP: "10.0.0.1", Port: 80})
	good := site("d1", "web", "u1", g)

	cases := map[string]struct {
		sites    []routemodel.Site
		rejected []domain.ID
		want     error
	}{
		"group of another user": {[]routemodel.Site{good, site("d2", "api", "u2", g)}, []domain.ID{"d2"}, ErrCrossOwner},
		"same host twice":       {[]routemodel.Site{good, good}, []domain.ID{"d1", "d1"}, ErrDuplicateHost},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			snap, rejected, err := BuildSnapshot(testConf, tc.sites)
			require.NoError(t, err)

			require.Len(t, rejected, len(tc.rejected))
			for i, r := range rejected {
				assert.Equal(t, tc.rejected[i], r.Site.Domain.ID)
				assert.ErrorIs(t, r.Err, tc.want)
			}
			rc := snap.GetResources(resource.RouteType)[testConf.RouteName].(*route.RouteConfiguration)
			assert.Len(t, rc.VirtualHosts, len(tc.sites)-len(tc.rejected))
		})
	}
}

func TestBuildSnapshotVersion(t *testing.T) {
	g := group("g1", "u1", target.Target{IP: "10.0.0.1", Port: 80})
	moved := group("g1", "u1", target.Target{IP: "10.0.0.2", Port: 80})

	version := func(sites ...routemodel.Site) string {
		return mustSnapshot(t, sites...).GetVersion(resource.ClusterType)
	}
	assert.Equal(t, version(site("d1", "web", "u1", g)), version(site("d1", "web", "u1", g)))
	assert.NotEqual(t, version(site("d1", "web", "u1", g)), version(site("d1", "web", "u1", moved)))
	assert.Empty(t, mustSnapshot(t, site("d1", "web", "u1", g)).GetVersion(resource.EndpointType), "types that are not served have no version")
}

func mustSnapshot(t *testing.T, sites ...routemodel.Site) *cache.Snapshot {
	t.Helper()
	snap, _, err := BuildSnapshot(testConf, sites)
	require.NoError(t, err)
	return snap
}

// snapshotJSON renders every resource of the snapshot as JSON, keyed by type
// and name. protojson output is not byte-stable; json.Marshal compacts it.
func snapshotJSON(t *testing.T, snap *cache.Snapshot) string {
	t.Helper()
	out := map[string]map[string]json.RawMessage{}
	for _, typ := range []resource.Type{resource.ClusterType, resource.RouteType, resource.ListenerType} {
		out[typ] = map[string]json.RawMessage{}
		for name, r := range snap.GetResources(typ) {
			raw, err := protojson.Marshal(r.(proto.Message))
			require.NoError(t, err)
			out[typ][name] = raw
		}
	}
	b, err := json.Marshal(out)
	require.NoError(t, err)
	return string(b)
}
