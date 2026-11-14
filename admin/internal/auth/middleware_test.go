package auth

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/httpx"
	"github.com/appare45/load-balancer/internal/session"
)

// fakeRepo is an in-memory session.Repository that counts creates and touches.
type fakeRepo struct {
	sessions map[string]*session.Session
	created  int
	touched  int
}

func (f *fakeRepo) FindSession(id string, now time.Time) (*session.Session, error) {
	s, ok := f.sessions[id]
	if !ok || !s.ExpiresAt.After(now) {
		return nil, session.ErrNotFound
	}
	c := *s
	return &c, nil
}

func (f *fakeRepo) CreateSession(s *session.Session) error {
	f.created++
	f.sessions[s.ID] = s
	return nil
}

func (f *fakeRepo) TouchSession(id string, expiresAt time.Time, c session.Client) error {
	f.touched++
	f.sessions[id].ExpiresAt = expiresAt
	f.sessions[id].Client = c
	return nil
}

func (f *fakeRepo) ReplaceSession(old string, next *session.Session) error {
	delete(f.sessions, old)
	f.sessions[next.ID] = next
	return nil
}

func (f *fakeRepo) DeleteSession(id string) error {
	delete(f.sessions, id)
	return nil
}

func (f *fakeRepo) CreatePending(*session.PendingAuth) error { return nil }
func (f *fakeRepo) TakePending(string, string, time.Time) (*session.PendingAuth, bool, error) {
	return nil, false, nil
}
func (f *fakeRepo) DeleteExpired(time.Time, time.Time) error { return nil }

func newTestHandler(repo *fakeRepo) *Handler {
	m := session.NewManager(repo, conf.SessionConf{TTL: time.Hour, PendingTTL: time.Minute})
	return &Handler{sessions: m}
}

func serve(h *Handler, cookie string) *httptest.ResponseRecorder {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(FromContext(r.Context()).Subject))
	})
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: cookieName, Value: cookie})
	}
	rec := httptest.NewRecorder()
	h.RequireSignIn(next).ServeHTTP(rec, req)
	return rec
}

func TestRequireSignInWithoutCookieCreatesNothing(t *testing.T) {
	repo := &fakeRepo{sessions: map[string]*session.Session{}}
	rec := serve(newTestHandler(repo), "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if repo.created != 0 || len(rec.Result().Cookies()) != 0 {
		t.Fatalf("created %d sessions, %d cookies; want none", repo.created, len(rec.Result().Cookies()))
	}
}

func TestRequireSignInRejectsSessionNotSignedIn(t *testing.T) {
	repo := &fakeRepo{sessions: map[string]*session.Session{}}
	h := newTestHandler(repo)
	_, value, err := h.sessions.Create(session.Client{})
	if err != nil {
		t.Fatal(err)
	}

	if rec := serve(h, value); rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestRequireSignInPassesPrincipalAndRefreshesCookie(t *testing.T) {
	repo := &fakeRepo{sessions: map[string]*session.Session{}}
	h := newTestHandler(repo)
	old, _, err := h.sessions.Create(session.Client{})
	if err != nil {
		t.Fatal(err)
	}
	value, err := h.sessions.SignIn(old, session.Claims{Subject: "user-1"}, session.Client{})
	if err != nil {
		t.Fatal(err)
	}

	rec := serve(h, value)
	if repo.touched != 1 {
		t.Fatalf("touched the session %d times, want once", repo.touched)
	}
	if rec.Code != http.StatusOK || rec.Body.String() != "user-1" {
		t.Fatalf("got %d %q, want 200 user-1", rec.Code, rec.Body.String())
	}
	cs := rec.Result().Cookies()
	if len(cs) != 1 || cs[0].Name != cookieName || cs[0].Value != value || cs[0].MaxAge != 3600 {
		t.Fatalf("cookie not refreshed: %+v", cs)
	}
}

func logout(h *Handler, cookie string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: cookieName, Value: cookie})
	}
	rec := httptest.NewRecorder()
	httpx.Handle(h.Logout).ServeHTTP(rec, req)
	return rec
}

func assertClearsCookie(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	cs := rec.Result().Cookies()
	if rec.Code != http.StatusSeeOther || len(cs) != 1 || cs[0].MaxAge != -1 {
		t.Fatalf("got %d with cookies %+v, want a redirect that clears the one session cookie", rec.Code, cs)
	}
}

func TestLogoutEndsTheSessionAndClearsTheCookie(t *testing.T) {
	repo := &fakeRepo{sessions: map[string]*session.Session{}}
	h := newTestHandler(repo)
	old, _, err := h.sessions.Create(session.Client{})
	if err != nil {
		t.Fatal(err)
	}
	value, err := h.sessions.SignIn(old, session.Claims{Subject: "user-1"}, session.Client{})
	if err != nil {
		t.Fatal(err)
	}

	assertClearsCookie(t, logout(h, value))
	if len(repo.sessions) != 0 {
		t.Fatalf("%d sessions left, want none", len(repo.sessions))
	}
	if repo.touched != 0 {
		t.Fatalf("touched the session %d times on logout, want none", repo.touched)
	}
}

func TestLogoutWithoutASessionStillClearsTheCookie(t *testing.T) {
	repo := &fakeRepo{sessions: map[string]*session.Session{}}
	h := newTestHandler(repo)

	assertClearsCookie(t, logout(h, ""))
	assertClearsCookie(t, logout(h, "expired-or-unknown"))
	if repo.created != 0 {
		t.Fatalf("created %d sessions, want none", repo.created)
	}
}

func TestFindLogsWhenClientChangesOnce(t *testing.T) {
	repo := &fakeRepo{sessions: map[string]*session.Session{}}
	h := newTestHandler(repo)
	old, _, err := h.sessions.Create(session.Client{})
	if err != nil {
		t.Fatal(err)
	}
	value, err := h.sessions.SignIn(old, session.Claims{Subject: "user-1"},
		session.Client{IP: "192.0.2.1", UserAgent: "Browser/1"})
	if err != nil {
		t.Fatal(err)
	}

	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	get := func(ua string) {
		req := httptest.NewRequest(http.MethodGet, "/me", nil)
		req.RemoteAddr = "192.0.2.1:1234"
		req.Header.Set("User-Agent", ua)
		req.AddCookie(&http.Cookie{Name: cookieName, Value: value})
		rec := httptest.NewRecorder()
		h.RequireSignIn(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: the session carries on", rec.Code)
		}
	}

	get("Browser/1")
	if logs.Len() != 0 {
		t.Fatalf("same client logged: %q", logs.String())
	}

	get("Other/2\nsession used from a different client: forged")
	if n := strings.Count(logs.String(), "\n"); n != 1 {
		t.Fatalf("want one log line, got %d: %q", n, logs.String())
	}
	if !strings.Contains(logs.String(), "subject=\"user-1\"") || !strings.Contains(logs.String(), `Browser/1`) {
		t.Fatalf("log lacks the session or the previous client: %q", logs.String())
	}

	logs.Reset()
	get("Other/2\nsession used from a different client: forged")
	if logs.Len() != 0 {
		t.Fatalf("a change was reported twice: %q", logs.String())
	}
}
