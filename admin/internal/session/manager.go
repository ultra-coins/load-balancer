package session

import (
	"errors"
	"net/http"
	"time"

	"golang.org/x/oauth2"

	"github.com/appare45/load-balancer/internal/conf"
)

// Manager decides how sessions behave on top of a Repository.
type Manager struct {
	repo Repository
	conf conf.SessionConf
}

func NewManager(repo Repository, c conf.SessionConf) *Manager {
	return &Manager{repo: repo, conf: c}
}

// FromRequest returns the session for this browser, creating one and setting
// the cookie if the request carries none or the one it carries is unknown or
// expired.
func (m *Manager) FromRequest(w http.ResponseWriter, r *http.Request, secure bool) (*Session, error) {
	if c, err := r.Cookie(CookieName); err == nil {
		s, err := m.repo.FindSession(hash(c.Value), time.Now())
		switch {
		case err == nil:
			s.ExpiresAt = time.Now().Add(m.conf.TTL)
			if err := m.repo.ExtendSession(s.ID, s.ExpiresAt); err != nil {
				return nil, err
			}
			return s, nil
		case !errors.Is(err, ErrNotFound):
			return nil, err
		}
	}

	m.sweep()
	return m.create(w, secure)
}

// create stores a fresh session and points the browser at it.
func (m *Manager) create(w http.ResponseWriter, secure bool) (*Session, error) {
	value := randomString()
	now := time.Now()
	s := &Session{ID: hash(value), ExpiresAt: now.Add(m.conf.TTL), CreatedAt: now}
	if err := m.repo.CreateSession(s); err != nil {
		return nil, err
	}
	m.setCookie(w, value, secure)
	return s, nil
}

// StartAuth records a new authorization on the session and returns the state,
// nonce and PKCE verifier to send with it.
func (m *Manager) StartAuth(s *Session) (*PendingAuth, error) {
	p := &PendingAuth{
		State:        randomString(),
		SessionID:    s.ID,
		Nonce:        randomString(),
		CodeVerifier: oauth2.GenerateVerifier(),
		CreatedAt:    time.Now(),
	}
	if err := m.repo.CreatePending(p); err != nil {
		return nil, err
	}
	return p, nil
}

// TakeAuth removes and returns the authorization this session started under
// state. A state is good for one callback.
func (m *Manager) TakeAuth(s *Session, state string) (*PendingAuth, bool, error) {
	return m.repo.TakePending(s.ID, state, time.Now().Add(-m.conf.PendingTTL))
}

// SignIn records a completed sign-in. It moves to a new session ID first: the
// cookie existed before anyone proved who they were, so whatever ID the browser
// held up to now must not be the one that carries the signed-in user.
func (m *Manager) SignIn(w http.ResponseWriter, old *Session, claims Claims, token *oauth2.Token, rawIDToken string, secure bool) (*Session, error) {
	value := randomString()
	now := time.Now()
	s := &Session{
		ID:           hash(value),
		Subject:      claims.Subject,
		Name:         claims.Name,
		Email:        claims.Email,
		IDToken:      rawIDToken,
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		TokenExpiry:  token.Expiry,
		ExpiresAt:    now.Add(m.conf.TTL),
		CreatedAt:    now,
	}
	if err := m.repo.ReplaceSession(old.ID, s); err != nil {
		return nil, err
	}

	m.setCookie(w, value, secure)
	return s, nil
}

// SignOut deletes the session and clears the cookie.
func (m *Manager) SignOut(w http.ResponseWriter, s *Session, secure bool) error {
	if err := m.repo.DeleteSession(s.ID); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	return nil
}

// sweep drops expired sessions and authorizations that never came back. It runs
// when a new session is made, so a table nobody visits is not swept and one
// being visited is. A failed sweep is not the request's problem.
func (m *Manager) sweep() {
	now := time.Now()
	m.repo.DeleteExpired(now, now.Add(-m.conf.PendingTTL))
}

func (m *Manager) setCookie(w http.ResponseWriter, value string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(m.conf.TTL.Seconds()),
	})
}
