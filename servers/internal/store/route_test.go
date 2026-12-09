package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ultra-coins/load-balancer/servers/internal/route"
	"github.com/ultra-coins/load-balancer/servers/internal/target"
)

func TestCreateRoute(t *testing.T) {
	st := openTestDB(t)
	repo := st.Routes()
	owner := newUser(t, st)
	d, err := st.Domains().Create(owner, "web")
	require.NoError(t, err)
	g, _, err := st.Targets().CreateGroup(owner, id(t, "group"), nil)
	require.NoError(t, err)

	g2, _, err := st.Targets().CreateGroup(owner, id(t, "group"), nil)
	require.NoError(t, err)

	rt, err := repo.Create(owner, d.ID, g.ID)
	require.NoError(t, err)
	assert.NotEmpty(t, rt.ID)

	_, err = repo.Create(owner, d.ID, g.ID)
	assert.ErrorIs(t, err, route.ErrDuplicate)
	_, err = repo.Create(owner, d.ID, g2.ID)
	assert.ErrorIs(t, err, route.ErrDuplicate, "a domain has one route, whichever the target group")
}

func TestCreateRouteOfAnotherUsersResources(t *testing.T) {
	st := openTestDB(t)
	repo := st.Routes()
	owner, other := newUser(t, st), newUser(t, st)
	d, err := st.Domains().Create(owner, "web")
	require.NoError(t, err)
	g, _, err := st.Targets().CreateGroup(owner, id(t, "group"), nil)
	require.NoError(t, err)
	otherD, err := st.Domains().Create(other, "web")
	require.NoError(t, err)
	otherG, _, err := st.Targets().CreateGroup(other, id(t, "group"), nil)
	require.NoError(t, err)

	_, err = repo.Create(owner, d.ID, g.ID)
	require.NoError(t, err)
	_, err = repo.Create(other, d.ID, g.ID)
	assert.ErrorIs(t, err, route.ErrNotFound, "the route of the owner is not reported as a duplicate")

	_, err = repo.Create(owner, otherD.ID, g.ID)
	assert.ErrorIs(t, err, route.ErrNotFound)

	unrouted, err := st.Domains().Create(owner, "unused")
	require.NoError(t, err)
	_, err = repo.Create(owner, unrouted.ID, otherG.ID)
	assert.ErrorIs(t, err, route.ErrNotFound)
}

func TestListSites(t *testing.T) {
	st := openTestDB(t)
	repo := st.Routes()
	owner := newUser(t, st)
	d, err := st.Domains().Create(owner, "web")
	require.NoError(t, err)
	unrouted, err := st.Domains().Create(owner, "unused")
	require.NoError(t, err)
	g, _, err := st.Targets().CreateGroup(owner, id(t, "g"), []target.Target{{IP: "10.0.0.1", Port: 80}, {IP: "10.0.0.2", Port: 80}})
	require.NoError(t, err)
	_, err = repo.Create(owner, d.ID, g.ID)
	require.NoError(t, err)

	sites, err := repo.ListSites(context.Background())
	require.NoError(t, err)

	var got *route.Site
	for i := range sites {
		assert.NotEqual(t, unrouted.ID, sites[i].Domain.ID)
		if sites[i].Domain.ID == d.ID {
			got = &sites[i]
		}
	}
	require.NotNil(t, got)
	assert.Equal(t, g.ID, got.Destination.Group.ID)
	assert.Equal(t, owner, got.Destination.Group.UserID)
	require.Len(t, got.Destination.Targets, 2)
	for i, want := range []target.Target{{IP: "10.0.0.1", Port: 80}, {IP: "10.0.0.2", Port: 80}} {
		assert.Equal(t, g.ID, got.Destination.Targets[i].TargetGroupID)
		assert.Equal(t, want.IP, got.Destination.Targets[i].IP)
		assert.Equal(t, want.Port, got.Destination.Targets[i].Port)
	}
}
