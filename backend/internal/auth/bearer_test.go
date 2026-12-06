package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/appare45/load-balancer/internal/auth/identity"
	"github.com/appare45/load-balancer/internal/user"
)

type fakeUsers struct {
	user.Repository
	upserts int
}

func (f *fakeUsers) UpsertUser(issuer, subject, email string) (user.ID, error) {
	f.upserts++
	return "user-1", nil
}

func bearerRequest(token string) *http.Request {
	r := request(http.MethodPost, "/", "")
	r.Header.Set("Authorization", "Bearer "+token)
	return r
}

// serveBearer runs RequireSignIn on a handler whose session manager mock
// answers nothing, so any session lookup fails the test.
func serveBearer(verify identity.Verifier, users *fakeUsers, r *http.Request) *httptest.ResponseRecorder {
	h := newHandler(&mockSessions{})
	h.verify = verify
	h.users = users
	return serve(h, r)
}

func TestRequireSignInBearer(t *testing.T) {
	good := identity.Identity{Issuer: "https://dex", Subject: "sub", Email: "a@example.com", EmailVerified: true}
	verifyAs := func(id identity.Identity) identity.Verifier {
		return func(_ context.Context, raw string) (identity.Identity, error) {
			if raw != "token" {
				return identity.Identity{}, identity.Rejection("bad token")
			}
			return id, nil
		}
	}

	t.Run("a verified token passes its user on without a session or cookie", func(t *testing.T) {
		users := &fakeUsers{}

		rec := serveBearer(verifyAs(good), users, bearerRequest("token"))

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "user-1", rec.Body.String())
		assert.Empty(t, rec.Result().Cookies())
		assert.Equal(t, 1, users.upserts)
	})

	t.Run("a token that is not accepted gets 401 and stores no user", func(t *testing.T) {
		unverified := good
		unverified.EmailVerified = false
		tests := map[string]struct {
			verify identity.Verifier
			token  string
		}{
			"invalid token":    {verifyAs(good), "other"},
			"unverified email": {verifyAs(unverified), "token"},
		}
		for name, tt := range tests {
			t.Run(name, func(t *testing.T) {
				users := &fakeUsers{}

				rec := serveBearer(tt.verify, users, bearerRequest(tt.token))

				assert.Equal(t, http.StatusUnauthorized, rec.Code)
				assert.Equal(t, challengeInvalidToken, rec.Header().Get("WWW-Authenticate"))
				assert.Zero(t, users.upserts)
			})
		}
	})

	t.Run("a verification failure that is not a rejection gets internal without the cause", func(t *testing.T) {
		cause := errors.New("jwks unreachable")
		verify := func(context.Context, string) (identity.Identity, error) { return identity.Identity{}, cause }

		rec := serveBearer(verify, &fakeUsers{}, bearerRequest("token"))

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		assert.NotContains(t, rec.Body.String(), cause.Error())
	})
}
