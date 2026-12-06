package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/authn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/appare45/load-balancer/internal/auth/identity"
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

func bearerSession(id string) *session.Session {
	return &session.Session{ID: id, Scheme: session.SchemeBearer, UserID: "user-1"}
}

func serveBearer(m *mockSessions, r *http.Request) *httptest.ResponseRecorder {
	return serve(newHandler(m), r)
}

func TestRequireSignInBearer(t *testing.T) {
	t.Run("a signed-in API session passes its user on and is extended, without a cookie", func(t *testing.T) {
		m := &mockSessions{}
		s := bearerSession("id")
		m.On("Find", "token").Return(s, nil)
		m.On("Touch", s, browser).Return(nil, nil).Once()

		rec := serveBearer(m, bearerRequest("token"))

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "user-1", rec.Body.String())
		assert.Empty(t, rec.Result().Cookies())
		m.AssertExpectations(t)
	})

	t.Run("a token that names no API session gets 401 and extends nothing", func(t *testing.T) {
		for name, find := range map[string]func(m *mockSessions){
			"unknown or expired": func(m *mockSessions) { m.On("Find", "token").Return(nil, session.ErrNotFound) },
			"a browser session":  func(m *mockSessions) { m.On("Find", "token").Return(signedIn("id"), nil) },
			"not signed in": func(m *mockSessions) {
				m.On("Find", "token").Return(&session.Session{ID: "id", Scheme: session.SchemeBearer}, nil)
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

	t.Run("an API token sent as a cookie gets 401", func(t *testing.T) {
		m := &mockSessions{}
		m.On("Find", "token").Return(bearerSession("id"), nil)

		rec := serveBearer(m, request(http.MethodPost, "/", "token"))

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		m.AssertExpectations(t)
	})
}

func TestStartAPISession(t *testing.T) {
	good := identity.Identity{Issuer: "https://dex", Subject: "sub", Email: "a@example.com", EmailVerified: true}
	verifyAs := func(id identity.Identity) identity.Verifier {
		return func(_ context.Context, raw string) (identity.Identity, error) {
			if raw != "id-token" {
				return identity.Identity{}, identity.Rejection("bad token")
			}
			return id, nil
		}
	}
	// ctxFrom returns the context RecordClient gives a request from browser.
	ctxFrom := func() context.Context {
		var ctx context.Context
		newHandler(&mockSessions{}).RecordClient(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			ctx = r.Context()
		})).ServeHTTP(httptest.NewRecorder(), request(http.MethodPost, "/", ""))
		return ctx
	}

	t.Run("exchanges a verified ID token for an API session issued to the client it came from", func(t *testing.T) {
		m := &mockSessions{}
		m.On("IssueBearer", user.ID("user-1"), browser).Return("api-token", nil)
		m.On("TTL").Return(time.Hour)
		h := newHandler(m)
		h.verify = verifyAs(good)
		h.users = &fakeUsers{}

		token, ttl, err := h.StartAPISession(ctxFrom(), "id-token")

		require.NoError(t, err)
		assert.Equal(t, "api-token", token)
		assert.Equal(t, time.Hour, ttl)
		m.AssertExpectations(t)
	})

	t.Run("an ID token that is not accepted is a rejection and issues nothing", func(t *testing.T) {
		unverified := good
		unverified.EmailVerified = false
		for name, tt := range map[string]struct {
			verify identity.Verifier
			token  string
		}{
			"invalid token":    {verifyAs(good), "other"},
			"unverified email": {verifyAs(unverified), "id-token"},
		} {
			t.Run(name, func(t *testing.T) {
				m := &mockSessions{}
				h := newHandler(m)
				h.verify = tt.verify
				h.users = &fakeUsers{}

				_, _, err := h.StartAPISession(ctxFrom(), tt.token)

				assert.ErrorAs(t, err, new(identity.Rejection))
				m.AssertNotCalled(t, "IssueBearer")
			})
		}
	})
}

func TestEndAPISession(t *testing.T) {
	ctxWith := func(s *session.Session) context.Context {
		return authn.SetInfo(context.Background(), &Principal{UserID: s.UserID, Session: s})
	}

	t.Run("ends the API session of the request", func(t *testing.T) {
		m := &mockSessions{}
		s := bearerSession("id")
		m.On("SignOut", s).Return(nil)

		err := newHandler(m).EndAPISession(ctxWith(s))

		require.NoError(t, err)
		m.AssertExpectations(t)
	})

	t.Run("a browser session is not ended", func(t *testing.T) {
		m := &mockSessions{}

		err := newHandler(m).EndAPISession(ctxWith(signedIn("id")))

		assert.ErrorIs(t, err, ErrNotAPISession)
		m.AssertNotCalled(t, "SignOut")
	})
}
