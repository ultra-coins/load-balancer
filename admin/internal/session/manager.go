package session

import (
	"errors"
	"time"

	"github.com/appare45/load-balancer/internal/conf"
)

// Manager decides how sessions behave on top of a Repository. It knows nothing
// about HTTP: the browser's cookie value comes in as a string and a new one
// goes out as a string, and carrying it is the caller's business.
type Manager struct {
	repo Repository
	conf conf.SessionConf
}

func NewManager(repo Repository, c conf.SessionConf) *Manager {
	return &Manager{repo: repo, conf: c}
}

// TTL is how long a session lives without being used, which is also how long
// its cookie should.
func (m *Manager) TTL() time.Duration { return m.conf.TTL }

// Load returns the session for the cookie value the browser sent, which may be
// empty. If there is no such session, or it has expired, it creates one and
// returns the cookie value the browser must be given for it; otherwise newValue
// is empty.
func (m *Manager) Load(cookieValue string) (s *Session, newValue string, err error) {
	if cookieValue != "" {
		s, err := m.repo.FindSession(hash(cookieValue), time.Now())
		switch {
		case err == nil:
			s.ExpiresAt = time.Now().Add(m.conf.TTL)
			if err := m.repo.ExtendSession(s.ID, s.ExpiresAt); err != nil {
				return nil, "", err
			}
			return s, "", nil
		case !errors.Is(err, ErrNotFound):
			return nil, "", err
		}
	}

	m.sweep()
	return m.create()
}

// create stores a fresh session and returns it with the cookie value that
// points a browser at it.
func (m *Manager) create() (*Session, string, error) {
	value := randomString()
	now := time.Now()
	s := &Session{ID: hash(value), ExpiresAt: now.Add(m.conf.TTL), CreatedAt: now}
	if err := m.repo.CreateSession(s); err != nil {
		return nil, "", err
	}
	return s, value, nil
}

// StartAuth records a new authorization on the session and returns the state,
// nonce and PKCE verifier to send with it.
func (m *Manager) StartAuth(s *Session) (*PendingAuth, error) {
	p := &PendingAuth{
		State:     randomString(),
		SessionID: s.ID,
		Nonce:     randomString(),
		// 32 random bytes, base64url: a valid PKCE verifier (RFC 7636, 43-128
		// unreserved characters).
		CodeVerifier: randomString(),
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
// held up to now must not be the one that carries the signed-in user. It returns
// the new session with the cookie value for it.
func (m *Manager) SignIn(old *Session, claims Claims, tokens Tokens) (*Session, string, error) {
	value := randomString()
	now := time.Now()
	s := &Session{
		ID:           hash(value),
		Subject:      claims.Subject,
		Name:         claims.Name,
		Email:        claims.Email,
		IDToken:      tokens.ID,
		AccessToken:  tokens.Access,
		RefreshToken: tokens.Refresh,
		TokenExpiry:  tokens.Expiry,
		ExpiresAt:    now.Add(m.conf.TTL),
		CreatedAt:    now,
	}
	if err := m.repo.ReplaceSession(old.ID, s); err != nil {
		return nil, "", err
	}
	return s, value, nil
}

// SignOut deletes the session.
func (m *Manager) SignOut(s *Session) error {
	return m.repo.DeleteSession(s.ID)
}

// sweep drops expired sessions and authorizations that never came back. It runs
// when a new session is made, so a table nobody visits is not swept and one
// being visited is. A failed sweep is not the request's problem.
func (m *Manager) sweep() {
	now := time.Now()
	m.repo.DeleteExpired(now, now.Add(-m.conf.PendingTTL))
}
