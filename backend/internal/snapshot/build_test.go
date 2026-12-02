package snapshot

import (
	"encoding/json"
	"testing"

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
	return routemodel.Destination{Group: target.Group{ID: target.GroupID(id), UserID: userID(owner)}, Targets: targets}
}

func site(id, name, owner string, dests ...routemodel.Destination) routemodel.Site {
	return routemodel.Site{Domain: domain.Domain{ID: domain.ID(id), Name: name, UserID: userID(owner)}, Destinations: dests}
}

func TestBuildSnapshot(t *testing.T) {
	g1 := group("g1", "u1", target.Target{IP: "10.0.0.1", Port: 80}, target.Target{IP: "10.0.0.2", Port: 80})
	g2 := group("g2", "u1", target.Target{IP: "10.0.1.1", Port: 8080})
	empty := group("g3", "u1")

	cases := map[string][]routemodel.Site{
		"no_sites":       nil,
		"single_group":   {site("d1", "web", "u1", g1)},
		"weighted":       {site("d1", "web", "u1", g1, g2)},
		"shared_cluster": {site("d1", "web", "u1", g1), site("d2", "api", "u1", g1, g2)},
		"empty_group":    {site("d1", "web", "u1", empty)},
	}
	for name, sites := range cases {
		t.Run(name, func(t *testing.T) {
			snap, err := BuildSnapshot(testConf, "v1", sites)
			require.NoError(t, err)
			require.NoError(t, snap.Consistent())
			snaps.MatchStandaloneJSON(t, snapshotJSON(t, snap))
		})
	}
}

func TestBuildSnapshotRejectsInvalidSites(t *testing.T) {
	g := group("g1", "u1", target.Target{IP: "10.0.0.1", Port: 80})

	cases := map[string]struct {
		sites []routemodel.Site
		want  error
	}{
		"group of another user": {[]routemodel.Site{site("d1", "web", "u2", g)}, ErrCrossOwner},
		"no group":              {[]routemodel.Site{site("d1", "web", "u1")}, ErrNoDestination},
		"same host twice":       {[]routemodel.Site{site("d1", "web", "u1", g), site("d1", "web", "u1", g)}, ErrDuplicateHost},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := BuildSnapshot(testConf, "v1", tc.sites)
			assert.ErrorIs(t, err, tc.want)
		})
	}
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

func userID(s string) user.ID { return user.ID(s) }
