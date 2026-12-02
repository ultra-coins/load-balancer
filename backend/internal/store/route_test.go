package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/appare45/load-balancer/internal/route"
	"github.com/appare45/load-balancer/internal/target"
)

func TestCreateRoute(t *testing.T) {
	st := openTestDB(t)
	repo := st.Routes()
	owner := newUser(t, st)
	d, err := st.Domains().Create(owner, "web")
	require.NoError(t, err)
	g, _, err := st.Targets().CreateGroup(owner, id(t, "group"), nil)
	require.NoError(t, err)

	rt, err := repo.Create(owner, d.ID, g.ID)
	require.NoError(t, err)
	assert.NotEmpty(t, rt.ID)

	_, err = repo.Create(owner, d.ID, g.ID)
	assert.ErrorIs(t, err, route.ErrDuplicate)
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

	_, err = repo.Create(owner, d.ID, otherG.ID)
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
	g1, _, err := st.Targets().CreateGroup(owner, id(t, "g1"), []target.Target{{IP: "10.0.0.1", Port: 80}})
	require.NoError(t, err)
	g2, _, err := st.Targets().CreateGroup(owner, id(t, "g2"), nil)
	require.NoError(t, err)
	_, err = repo.Create(owner, d.ID, g1.ID)
	require.NoError(t, err)
	_, err = repo.Create(owner, d.ID, g2.ID)
	require.NoError(t, err)

	sites, err := repo.ListSites()
	require.NoError(t, err)

	var got *route.Site
	for i := range sites {
		assert.NotEqual(t, unrouted.ID, sites[i].Domain.ID)
		if sites[i].Domain.ID == d.ID {
			got = &sites[i]
		}
	}
	require.NotNil(t, got)
	require.Len(t, got.Destinations, 2)
	assert.Equal(t, g1.ID, got.Destinations[0].Group.ID)
	require.Len(t, got.Destinations[0].Targets, 1)
	assert.Equal(t, 80, got.Destinations[0].Targets[0].Port)
	assert.Empty(t, got.Destinations[1].Targets)
}
