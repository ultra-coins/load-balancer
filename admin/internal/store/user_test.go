package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/appare45/load-balancer/internal/user"
)

func TestUpsertUser(t *testing.T) {
	st := openTestDB(t)
	repo := st.Users()
	issuer, subject := id(t, "iss"), id(t, "sub")

	users := func() []user.User {
		var us []user.User
		require.NoError(t, st.db.Where("issuer = ? AND subject = ?", issuer, subject).Find(&us).Error)
		return us
	}

	require.NoError(t, repo.UpsertUser(issuer, subject, "old@example.com"))
	first := users()
	require.Len(t, first, 1)

	require.NoError(t, repo.UpsertUser(issuer, subject, "new@example.com"))
	second := users()
	require.Len(t, second, 1, "the same issuer and subject is the same user")
	assert.Equal(t, first[0].ID, second[0].ID)
	assert.Equal(t, "new@example.com", second[0].Email, "the email follows the latest sign-in")
}
