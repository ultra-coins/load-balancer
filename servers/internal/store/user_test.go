package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

func TestUpsertUser(t *testing.T) {
	repo := openTestDB(t).Users()
	issuer, subject := id(t, "iss"), id(t, "sub")

	first, err := repo.UpsertUser(issuer, subject, "old@example.com")
	require.NoError(t, err)

	unchanged, err := repo.UpsertUser(issuer, subject, "old@example.com")
	require.NoError(t, err)
	assert.Equal(t, first, unchanged, "the same issuer and subject with the same email is the same user")

	second, err := repo.UpsertUser(issuer, subject, "new@example.com")
	require.NoError(t, err)
	assert.Equal(t, first, second, "the same issuer and subject is the same user")

	u, err := repo.FindUser(first)
	require.NoError(t, err)
	assert.Equal(t, "new@example.com", u.Email, "the email follows the latest sign-in")
}

func TestFindUserNotFound(t *testing.T) {
	repo := openTestDB(t).Users()

	_, err := repo.FindUser("00000000-0000-0000-0000-000000000000")

	assert.ErrorIs(t, err, user.ErrNotFound)
}
