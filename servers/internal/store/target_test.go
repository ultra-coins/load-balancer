package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ultra-coins/load-balancer/servers/internal/target"
	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

func TestCreateGroup(t *testing.T) {
	st := openTestDB(t)
	repo := st.Targets()
	owner := newUser(t, st)
	name := id(t, "group")

	g, created, err := repo.CreateGroup(owner, name, []target.Target{
		{IP: "10.0.0.1", Port: 8080},
		{IP: "10.0.0.2", Port: 8080},
	})
	require.NoError(t, err)
	require.Len(t, created, 2)
	assert.Equal(t, g.ID, created[0].TargetGroupID)
	assert.NotEmpty(t, created[0].ID)

	_, _, err = repo.CreateGroup(owner, name, nil)
	assert.ErrorIs(t, err, target.ErrDuplicateName)

	_, _, err = repo.CreateGroup(newUser(t, st), name, nil)
	assert.NoError(t, err, "another user may use the same name")
}

func TestCreateGroupStoresNothingWhenATargetFails(t *testing.T) {
	st := openTestDB(t)
	repo := st.Targets()
	owner := newUser(t, st)
	name := id(t, "group")
	same := target.Target{IP: "10.0.0.1", Port: 8080}

	_, _, err := repo.CreateGroup(owner, name, []target.Target{same, same})
	require.Error(t, err, "the unique index rejects the same address twice")

	_, _, err = repo.CreateGroup(owner, name, nil)
	assert.NoError(t, err, "the name is free because the failed call stored no group")
}

func TestCreateGroupDoesNotChangeItsInput(t *testing.T) {
	st := openTestDB(t)
	targets := []target.Target{{IP: "10.0.0.1", Port: 8080}}

	_, created, err := st.Targets().CreateGroup(newUser(t, st), id(t, "group"), targets)

	require.NoError(t, err)
	assert.Empty(t, targets[0].ID)
	assert.NotEmpty(t, created[0].ID)
}

func TestCreateGroupForAMissingUser(t *testing.T) {
	st := openTestDB(t)

	_, _, err := st.Targets().CreateGroup("00000000-0000-0000-0000-000000000000", id(t, "group"), nil)

	assert.ErrorIs(t, err, user.ErrNotFound)
}

func newUser(t *testing.T, st *Store) user.ID {
	t.Helper()
	uid, err := st.Users().UpsertUser(id(t, "iss"), id(t, "sub"), "u@example.com")
	require.NoError(t, err)
	return uid
}
