package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/appare45/load-balancer/internal/route"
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
