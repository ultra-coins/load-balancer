package identity

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

type fakeUsers struct {
	user.Repository
	upserted []Identity
	err      error
}

func (f *fakeUsers) UpsertUser(issuer, subject, email string) (user.ID, error) {
	f.upserted = append(f.upserted, Identity{Issuer: issuer, Subject: subject, Email: email})
	return "user-1", f.err
}

func TestUserID(t *testing.T) {
	good := Identity{Issuer: "https://dex", Subject: "sub", Email: "a@example.com", EmailVerified: true}

	t.Run("stores the person and returns their user id", func(t *testing.T) {
		users := &fakeUsers{}

		id, err := UserID(users, good)

		require.NoError(t, err)
		assert.Equal(t, user.ID("user-1"), id)
		assert.Equal(t, []Identity{{Issuer: good.Issuer, Subject: good.Subject, Email: good.Email}}, users.upserted)
	})

	t.Run("rejects an identity without a verified email and stores nothing", func(t *testing.T) {
		noEmail, unverified := good, good
		noEmail.Email = ""
		unverified.EmailVerified = false
		for name, id := range map[string]Identity{"no email": noEmail, "unverified email": unverified} {
			t.Run(name, func(t *testing.T) {
				users := &fakeUsers{}

				_, err := UserID(users, id)

				assert.ErrorAs(t, err, new(Rejection))
				assert.Empty(t, users.upserted)
			})
		}
	})

	t.Run("a storage failure is not a rejection", func(t *testing.T) {
		cause := errors.New("db down")

		_, err := UserID(&fakeUsers{err: cause}, good)

		assert.ErrorIs(t, err, cause)
		assert.False(t, errors.As(err, new(Rejection)))
	})
}
