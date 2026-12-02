package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/appare45/load-balancer/internal/target"
	"github.com/appare45/load-balancer/internal/user"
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

func TestCreateGroupStoresNothingForAnInvalidTarget(t *testing.T) {
	st := openTestDB(t)
	repo := st.Targets()
	owner := newUser(t, st)
	name := id(t, "group")

	_, _, err := repo.CreateGroup(owner, name, []target.Target{{IP: "10.0.0.1", Port: 8080}, {IP: "10.0.0.2", Port: 0}})
	require.ErrorIs(t, err, target.ErrInvalidAddress)

	_, _, err = repo.CreateGroup(owner, name, nil)
	assert.NoError(t, err, "the name is free because the failed call stored no group")
}

func newUser(t *testing.T, st *Store) user.ID {
	t.Helper()
	uid, err := st.Users().UpsertUser(id(t, "iss"), id(t, "sub"), "u@example.com")
	require.NoError(t, err)
	return uid
}
