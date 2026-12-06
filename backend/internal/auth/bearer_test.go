package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/appare45/load-balancer/internal/auth/identity"
	"github.com/appare45/load-balancer/internal/cliproto"
	"github.com/appare45/load-balancer/internal/httpx"
	"github.com/appare45/load-balancer/internal/session"
	"github.com/appare45/load-balancer/internal/user"
)

type fakeUsers struct{ user.Repository }

func (fakeUsers) UpsertUser(issuer, subject, email string) (user.ID, error) { return "user-1", nil }

func bearerRequest(token string) *http.Request {
	r := request(http.MethodPost, "/", "")
	r.Header.Set("Authorization", "Bearer "+token)
	return r
}

func cliSession(id string) *session.Session {
	return &session.Session{ID: id, Kind: session.KindCLI, UserID: "user-1"}
}

func serveBearer(m *mockSessions, r *http.Request) *httptest.ResponseRecorder {
	return serve(newHandler(m), r)
}

func TestRequireSignInBearer(t *testing.T) {
	t.Run("a signed-in CLI session passes its user on and is extended, without a cookie", func(t *testing.T) {
		m := &mockSessions{}
		s := cliSession("id")
		m.On("Find", "token").Return(s, nil)
		m.On("Touch", s, browser).Return(nil, nil).Once()

		rec := serveBearer(m, bearerRequest("token"))

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "user-1", rec.Body.String())
		assert.Empty(t, rec.Result().Cookies())
		m.AssertExpectations(t)
	})

	t.Run("a token that names no CLI session gets 401 and extends nothing", func(t *testing.T) {
		for name, find := range map[string]func(m *mockSessions){
			"unknown or expired": func(m *mockSessions) { m.On("Find", "token").Return(nil, session.ErrNotFound) },
			"a browser session":  func(m *mockSessions) { m.On("Find", "token").Return(signedIn("id"), nil) },
			"not signed in": func(m *mockSessions) {
				m.On("Find", "token").Return(&session.Session{ID: "id", Kind: session.KindCLI}, nil)
			},
		} {
			t.Run(name, func(t *testing.T) {
				m := &mockSessions{}
				find(m)

				rec := serveBearer(m, bearerRequest("token"))

				assert.Equal(t, http.StatusUnauthorized, rec.Code)
				assert.Equal(t, challengeInvalidToken, rec.Header().Get("WWW-Authenticate"))
				m.AssertExpectations(t)
			})
		}
	})

	t.Run("a session that cannot be loaded gets internal without the cause", func(t *testing.T) {
		cause := errors.New("db is down")
		m := &mockSessions{}
		m.On("Find", "token").Return(nil, cause)

		rec := serveBearer(m, bearerRequest("token"))

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		assert.NotContains(t, rec.Body.String(), cause.Error())
	})

	t.Run("a CLI token sent as a cookie gets 401", func(t *testing.T) {
		m := &mockSessions{}
		m.On("Find", "token").Return(cliSession("id"), nil)

		rec := serveBearer(m, request(http.MethodPost, "/", "token"))

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		m.AssertExpectations(t)
	})
}

func TestCLIToken(t *testing.T) {
	good := identity.Identity{Issuer: "https://dex", Subject: "sub", Email: "a@example.com", EmailVerified: true}
	verifyAs := func(id identity.Identity) identity.Verifier {
		return func(_ context.Context, raw string) (identity.Identity, error) {
			if raw != "id-token" {
				return identity.Identity{}, identity.Rejection("bad token")
			}
			return id, nil
		}
	}
	post := func(h *Handler, token string) *httptest.ResponseRecorder {
		r := request(http.MethodPost, "/cli/token", "")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		httpx.Handle(h.CLIToken).ServeHTTP(rec, r)
		return rec
	}

	t.Run("exchanges a verified ID token for a CLI session token", func(t *testing.T) {
		m := &mockSessions{}
		m.On("IssueCLI", user.ID("user-1"), browser).Return("cli-token", nil)
		m.On("CLITTL").Return(time.Hour)
		h := newHandler(m)
		h.verify = verifyAs(good)
		h.users = &fakeUsers{}

		rec := post(h, "id-token")

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
		var got cliproto.TokenResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
		assert.Equal(t, cliproto.TokenResponse{Token: "cli-token", ExpiresIn: 3600}, got)
		m.AssertExpectations(t)
	})

	t.Run("an ID token that is not accepted gets 401 and issues nothing", func(t *testing.T) {
		unverified := good
		unverified.EmailVerified = false
		for name, tt := range map[string]struct {
			verify identity.Verifier
			token  string
		}{
			"no token":         {verifyAs(good), ""},
			"invalid token":    {verifyAs(good), "other"},
			"unverified email": {verifyAs(unverified), "id-token"},
		} {
			t.Run(name, func(t *testing.T) {
				m := &mockSessions{}
				h := newHandler(m)
				h.verify = tt.verify
				h.users = &fakeUsers{}

				rec := post(h, tt.token)

				assert.Equal(t, http.StatusUnauthorized, rec.Code)
				m.AssertNotCalled(t, "IssueCLI")
			})
		}
	})
}

func TestCLILogout(t *testing.T) {
	logoutWith := func(m *mockSessions, token string) *httptest.ResponseRecorder {
		r := request(http.MethodPost, "/cli/logout", "")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		httpx.Handle(newHandler(m).CLILogout).ServeHTTP(rec, r)
		return rec
	}

	t.Run("ends the CLI session the token names", func(t *testing.T) {
		m := &mockSessions{}
		s := cliSession("id")
		m.On("Find", "token").Return(s, nil)
		m.On("SignOut", s).Return(nil)

		rec := logoutWith(m, "token")

		assert.Equal(t, http.StatusNoContent, rec.Code)
		m.AssertExpectations(t)
	})

	t.Run("ends nothing for a token that is no CLI session, and still answers 204", func(t *testing.T) {
		for name, setup := range map[string]func(m *mockSessions){
			"unknown":           func(m *mockSessions) { m.On("Find", "token").Return(nil, session.ErrNotFound) },
			"a browser session": func(m *mockSessions) { m.On("Find", "token").Return(signedIn("id"), nil) },
		} {
			t.Run(name, func(t *testing.T) {
				m := &mockSessions{}
				setup(m)

				rec := logoutWith(m, "token")

				assert.Equal(t, http.StatusNoContent, rec.Code)
				m.AssertNotCalled(t, "SignOut")
			})
		}
	})
}
