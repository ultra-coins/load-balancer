package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	"github.com/ultra-coins/load-balancer/servers/internal/httpx"
	"github.com/ultra-coins/load-balancer/servers/internal/session"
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
	return &session.Session{ID: id, Scheme: session.SchemeCookie, UserID: "user-1"}
}

// serve runs RequireSignIn around a handler that answers with the Principal's
// user id, for a Connect unary request.
func serve(h *Handler, r *http.Request) *httptest.ResponseRecorder {
	r.Header.Set("Content-Type", "application/json")
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(FromContext(r.Context()).UserID))
	})
	rec := httptest.NewRecorder()
	h.RequireSignIn(next).ServeHTTP(rec, r)
	return rec
}

func TestRequireSignIn(t *testing.T) {
	t.Run("without a cookie it answers 401 and calls nothing", func(t *testing.T) {
		m := &mockSessions{}

		rec := serve(newHandler(m), request(http.MethodPost, "/", ""))

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Contains(t, rec.Body.String(), `"code":"unauthenticated"`)
		assert.Equal(t, challengeBearer, rec.Header().Get("WWW-Authenticate"))
		assert.Empty(t, rec.Result().Cookies())
	})

	t.Run("an unknown or expired session gets 401 and is not extended", func(t *testing.T) {
		m := &mockSessions{}
		m.On("Find", "cookie", session.SchemeCookie).Return(nil, session.ErrNotFound)

		rec := serve(newHandler(m), request(http.MethodPost, "/", "cookie"))

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("a session that has not signed in gets 401 and is not extended", func(t *testing.T) {
		m := &mockSessions{}
		m.On("Find", "cookie", session.SchemeCookie).Return(&session.Session{ID: "id"}, nil)

		rec := serve(newHandler(m), request(http.MethodPost, "/", "cookie"))

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("a session that cannot be loaded or extended gets internal without the cause", func(t *testing.T) {
		cause := errors.New("db is down")
		for name, setup := range map[string]func(m *mockSessions){
			"load": func(m *mockSessions) {
				m.On("Find", "cookie", session.SchemeCookie).Return(nil, cause)
			},
			"extend": func(m *mockSessions) {
				s := signedIn("id")
				m.On("Find", "cookie", session.SchemeCookie).Return(s, nil)
				m.On("Touch", s, browser).Return(nil, cause)
			},
		} {
			t.Run(name, func(t *testing.T) {
				m := &mockSessions{}
				setup(m)

				rec := serve(newHandler(m), request(http.MethodPost, "/", "cookie"))

				assert.Equal(t, http.StatusInternalServerError, rec.Code)
				assert.Contains(t, rec.Body.String(), `"code":"internal"`)
				assert.NotContains(t, rec.Body.String(), cause.Error())
				assert.Empty(t, rec.Result().Cookies())
			})
		}
	})

	t.Run("a signed-in session passes its Principal on, is extended, and its cookie refreshed", func(t *testing.T) {
		m := &mockSessions{}
		s := signedIn("id")
		m.On("Find", "cookie", session.SchemeCookie).Return(s, nil)
		m.On("Touch", s, browser).Return(nil, nil).Once()

		rec := serve(newHandler(m), request(http.MethodPost, "/", "cookie"))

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
		m.On("Find", "cookie", session.SchemeCookie).Return(s, nil)
		m.On("SignOut", s.ID).Return(nil)

		rec := logout(newHandler(m), request(http.MethodPost, "/logout", "cookie"))

		assertClearsCookie(t, rec)
		m.AssertExpectations(t)
	})

	t.Run("without a session it still clears the cookie", func(t *testing.T) {
		for name, cookie := range map[string]string{"no cookie": "", "unknown cookie": "expired"} {
			t.Run(name, func(t *testing.T) {
				m := &mockSessions{}
				if cookie != "" {
					m.On("Find", cookie, session.SchemeCookie).Return(nil, session.ErrNotFound)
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

// assertAuthRedirect checks that the browser is sent to the provider with the
// state, the nonce and the PKCE challenge of pending.
func assertAuthRedirect(t *testing.T, rec *httptest.ResponseRecorder, pending *session.PendingAuth) {
	t.Helper()
	require.Equal(t, http.StatusSeeOther, rec.Code)
	u, err := url.Parse(rec.Header().Get("Location"))
	require.NoError(t, err)
	q := u.Query()
	assert.Equal(t, pending.State, q.Get("state"))
	assert.Equal(t, pending.Nonce, q.Get("nonce"))
	assert.Equal(t, "S256", q.Get("code_challenge_method"))
	assert.Equal(t, oauth2.S256ChallengeFromVerifier(pending.CodeVerifier), q.Get("code_challenge"))
}

func TestLogin(t *testing.T) {
	pending := &session.PendingAuth{State: "state", Nonce: "nonce", CodeVerifier: "verifier"}

	t.Run("a browser with no session gets one, and its cookie", func(t *testing.T) {
		m := &mockSessions{}
		s := &session.Session{ID: "id"}
		m.On("Create", browser).Return(s, "new-cookie", nil)
		m.On("StartAuth", s).Return(pending, nil)

		rec := login(newHandler(m), request(http.MethodGet, "/login", ""))

		assertAuthRedirect(t, rec, pending)
		cookies := rec.Result().Cookies()
		require.Len(t, cookies, 1)
		assert.Equal(t, "new-cookie", cookies[0].Value)
	})

	t.Run("an existing session is kept, extended, and its cookie refreshed", func(t *testing.T) {
		m := &mockSessions{}
		s := &session.Session{ID: "id"}
		m.On("Find", "cookie", session.SchemeCookie).Return(s, nil)
		m.On("Touch", s, browser).Return(nil, nil)
		m.On("StartAuth", s).Return(pending, nil)

		rec := login(newHandler(m), request(http.MethodGet, "/login", "cookie"))

		assertAuthRedirect(t, rec, pending)
		cookies := rec.Result().Cookies()
		require.Len(t, cookies, 1)
		assert.Equal(t, "cookie", cookies[0].Value)
	})

	t.Run("a session deleted before the authorization starts is replaced", func(t *testing.T) {
		m := &mockSessions{}
		gone := &session.Session{ID: "gone"}
		s := &session.Session{ID: "id"}
		m.On("Find", "cookie", session.SchemeCookie).Return(gone, nil)
		m.On("Touch", gone, browser).Return(nil, nil)
		m.On("StartAuth", gone).Return(nil, session.ErrNotFound)
		m.On("Create", browser).Return(s, "new-cookie", nil)
		m.On("StartAuth", s).Return(pending, nil)

		rec := login(newHandler(m), request(http.MethodGet, "/login", "cookie"))

		assertAuthRedirect(t, rec, pending)
		cookies := rec.Result().Cookies()
		require.NotEmpty(t, cookies)
		assert.Equal(t, "new-cookie", cookies[len(cookies)-1].Value)
	})
}

func callback(h *Handler, r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	httpx.Handle(h.Callback).ServeHTTP(rec, r)
	return rec
}

// The cases here end before the token exchange. None of them signs in or
// extends the session.
func TestCallback(t *testing.T) {
	t.Run("without a session it answers 400", func(t *testing.T) {
		for name, cookie := range map[string]string{"no cookie": "", "unknown cookie": "expired"} {
			t.Run(name, func(t *testing.T) {
				m := &mockSessions{}
				if cookie != "" {
					m.On("Find", cookie, session.SchemeCookie).Return(nil, session.ErrNotFound)
				}

				rec := callback(newHandler(m), request(http.MethodGet, "/callback?state=s&code=x", cookie))

				assert.Equal(t, http.StatusBadRequest, rec.Code)
			})
		}
	})

	t.Run("a state that is not pending", func(t *testing.T) {
		tests := []struct {
			name         string
			session      *session.Session
			wantCode     int
			wantLocation string
		}{
			{"from a signed-in browser goes back to /", signedIn("id"), http.StatusSeeOther, "/"},
			{"from a browser not signed in is a 400", &session.Session{ID: "id"}, http.StatusBadRequest, ""},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				m := &mockSessions{}
				m.On("Find", "cookie", session.SchemeCookie).Return(tt.session, nil)
				m.On("TakeAuth", tt.session, "stale").Return(nil, false, nil)

				rec := callback(newHandler(m), request(http.MethodGet, "/callback?state=stale&code=x", "cookie"))

				assert.Equal(t, tt.wantCode, rec.Code)
				assert.Equal(t, tt.wantLocation, rec.Header().Get("Location"))
			})
		}
	})

	t.Run("an error from the provider is a 400", func(t *testing.T) {
		m := &mockSessions{}
		s := &session.Session{ID: "id"}
		m.On("Find", "cookie", session.SchemeCookie).Return(s, nil)
		m.On("TakeAuth", s, "state").Return(&session.PendingAuth{State: "state"}, true, nil)

		rec := callback(newHandler(m), request(http.MethodGet, "/callback?state=state&error=access_denied", "cookie"))

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), "authorization failed: access_denied")
	})
}
