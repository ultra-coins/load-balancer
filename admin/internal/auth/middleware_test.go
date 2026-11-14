package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	"github.com/appare45/load-balancer/internal/httpx"
	"github.com/appare45/load-balancer/internal/session"
)

const ttl = time.Hour

var browser = session.Client{IP: "192.0.2.1", UserAgent: "Browser/1"}

func newHandler(m *mockSessions) *Handler {
	m.On("TTL").Return(ttl).Maybe()
	return &Handler{
		sessions: m,
		oauth2: oauth2.Config{
			ClientID:    "client",
			RedirectURL: "http://localhost/callback",
			Endpoint:    oauth2.Endpoint{AuthURL: "http://dex/auth"},
		},
	}
}

// request is a request from browser, carrying the session cookie if cookie is set.
func request(method, path, cookie string) *http.Request {
	r := httptest.NewRequest(method, path, nil)
	r.RemoteAddr = browser.IP + ":1234"
	r.Header.Set("User-Agent", browser.UserAgent)
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: cookieName, Value: cookie})
	}
	return r
}

func signedIn(id string) *session.Session {
	return &session.Session{ID: id, Subject: "user-1"}
}

// serve runs RequireSignIn around a handler that answers with the Principal's subject.
func serve(h *Handler, r *http.Request) *httptest.ResponseRecorder {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(FromContext(r.Context()).Subject))
	})
	rec := httptest.NewRecorder()
	h.RequireSignIn(next).ServeHTTP(rec, r)
	return rec
}

func TestRequireSignIn(t *testing.T) {
	t.Run("without a cookie it answers 401 and calls nothing", func(t *testing.T) {
		m := &mockSessions{}

		rec := serve(newHandler(m), request(http.MethodGet, "/me", ""))

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Empty(t, rec.Result().Cookies())
	})

	t.Run("an unknown or expired session gets 401 and is not extended", func(t *testing.T) {
		m := &mockSessions{}
		m.On("Find", "cookie").Return(nil, session.ErrNotFound)

		rec := serve(newHandler(m), request(http.MethodGet, "/me", "cookie"))

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("a session that has not signed in gets 401 and is not extended", func(t *testing.T) {
		m := &mockSessions{}
		m.On("Find", "cookie").Return(&session.Session{ID: "id"}, nil)

		rec := serve(newHandler(m), request(http.MethodGet, "/me", "cookie"))

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("a signed-in session passes its Principal on, is extended, and its cookie refreshed", func(t *testing.T) {
		m := &mockSessions{}
		s := signedIn("id")
		m.On("Find", "cookie").Return(s, nil)
		m.On("Touch", s, browser).Return(nil, nil).Once()

		rec := serve(newHandler(m), request(http.MethodGet, "/me", "cookie"))

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "user-1", rec.Body.String())
		cookies := rec.Result().Cookies()
		require.Len(t, cookies, 1)
		assert.Equal(t, cookieName, cookies[0].Name)
		assert.Equal(t, "cookie", cookies[0].Value)
		assert.Equal(t, int(ttl.Seconds()), cookies[0].MaxAge)
		m.AssertExpectations(t)
	})
}

func logout(h *Handler, r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	httpx.Handle(h.Logout).ServeHTTP(rec, r)
	return rec
}

func assertClearsCookie(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	cookies := rec.Result().Cookies()
	assert.Equal(t, http.StatusSeeOther, rec.Code)
	require.Len(t, cookies, 1)
	assert.Equal(t, -1, cookies[0].MaxAge)
}

func TestLogout(t *testing.T) {
	t.Run("ends the session and clears the cookie without extending it", func(t *testing.T) {
		m := &mockSessions{}
		s := signedIn("id")
		m.On("Find", "cookie").Return(s, nil)
		m.On("SignOut", s).Return(nil)

		rec := logout(newHandler(m), request(http.MethodPost, "/logout", "cookie"))

		assertClearsCookie(t, rec)
		m.AssertExpectations(t)
	})

	t.Run("without a session it still clears the cookie", func(t *testing.T) {
		for name, cookie := range map[string]string{"no cookie": "", "unknown cookie": "expired"} {
			t.Run(name, func(t *testing.T) {
				m := &mockSessions{}
				if cookie != "" {
					m.On("Find", cookie).Return(nil, session.ErrNotFound)
				}

				rec := logout(newHandler(m), request(http.MethodPost, "/logout", cookie))

				assertClearsCookie(t, rec)
			})
		}
	})
}

func login(h *Handler, r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	httpx.Handle(h.Login).ServeHTTP(rec, r)
	return rec
}

func TestLogin(t *testing.T) {
	pending := &session.PendingAuth{State: "state", Nonce: "nonce", CodeVerifier: "verifier"}

	t.Run("a browser with no session gets one, and its cookie", func(t *testing.T) {
		m := &mockSessions{}
		s := &session.Session{ID: "id"}
		m.On("Create", browser).Return(s, "new-cookie", nil)
		m.On("StartAuth", s).Return(pending, nil)

		rec := login(newHandler(m), request(http.MethodGet, "/login", ""))

		assert.Equal(t, http.StatusSeeOther, rec.Code)
		assert.Contains(t, rec.Header().Get("Location"), "state=state")
		cookies := rec.Result().Cookies()
		require.Len(t, cookies, 1)
		assert.Equal(t, "new-cookie", cookies[0].Value)
	})

	t.Run("an existing session is kept, extended, and its cookie refreshed", func(t *testing.T) {
		m := &mockSessions{}
		s := &session.Session{ID: "id"}
		m.On("Find", "cookie").Return(s, nil)
		m.On("Touch", s, browser).Return(nil, nil)
		m.On("StartAuth", s).Return(pending, nil)

		rec := login(newHandler(m), request(http.MethodGet, "/login", "cookie"))

		assert.Equal(t, http.StatusSeeOther, rec.Code)
		cookies := rec.Result().Cookies()
		require.Len(t, cookies, 1)
		assert.Equal(t, "cookie", cookies[0].Value)
	})
}
