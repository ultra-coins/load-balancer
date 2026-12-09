package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

func TestCreateDomain(t *testing.T) {
	st := openTestDB(t)
	repo := st.Domains()
	owner := newUser(t, st)

	d, err := repo.Create(owner, "web")
	require.NoError(t, err)
	assert.NotEmpty(t, d.ID)
	assert.Equal(t, "web", d.Name)

	_, err = repo.Create(owner, "web")
	assert.NoError(t, err, "a user may have several domains, even of the same name")
}

func TestCreateDomainForAMissingUser(t *testing.T) {
	_, err := openTestDB(t).Domains().Create("00000000-0000-0000-0000-000000000000", "web")

	assert.ErrorIs(t, err, user.ErrNotFound)
}
