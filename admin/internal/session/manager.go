package session

import (
	"time"

	"github.com/appare45/load-balancer/internal/conf"
)

// Manager implements session behaviour on top of a Repository. Cookie values
// enter and leave as strings.
type Manager struct {
	repo Repository
	conf conf.SessionConf
}

func NewManager(repo Repository, c conf.SessionConf) *Manager {
	return &Manager{repo: repo, conf: c}
}

// TTL is the idle lifetime of a session and of its cookie.
func (m *Manager) TTL() time.Duration { return m.conf.TTL }

// Find returns the live session for cookieValue and extends its TTL, or
// ErrNotFound.
func (m *Manager) Find(cookieValue string) (*Session, error) {
	if cookieValue == "" {
		return nil, ErrNotFound
	}
	s, err := m.repo.FindSession(hash(cookieValue), time.Now())
	if err != nil {
		return nil, err
	}
	s.ExpiresAt = time.Now().Add(m.conf.TTL)
	if err := m.repo.ExtendSession(s.ID, s.ExpiresAt); err != nil {
		return nil, err
	}
	return s, nil
}

// Create stores a new session and returns it with its cookie value.
func (m *Manager) Create() (*Session, string, error) {
	m.sweep()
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
		// 32 random bytes, base64url: a PKCE verifier (RFC 7636).
		CodeVerifier: randomString(),
		CreatedAt:    time.Now(),
	}
	if err := m.repo.CreatePending(p); err != nil {
		return nil, err
	}
	return p, nil
}

// TakeAuth removes and returns the authorization this session started under
// state.
func (m *Manager) TakeAuth(s *Session, state string) (*PendingAuth, bool, error) {
	return m.repo.TakePending(s.ID, state, time.Now().Add(-m.conf.PendingTTL))
}

// SignIn records a completed sign-in under a new session ID and returns the
// session with its cookie value.
func (m *Manager) SignIn(old *Session, claims Claims) (*Session, string, error) {
	value := randomString()
	now := time.Now()
	s := &Session{
		ID:        hash(value),
		Subject:   claims.Subject,
		Name:      claims.Name,
		Email:     claims.Email,
		ExpiresAt: now.Add(m.conf.TTL),
		CreatedAt: now,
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

// sweep drops expired sessions and stale authorizations, ignoring errors.
func (m *Manager) sweep() {
	now := time.Now()
	m.repo.DeleteExpired(now, now.Add(-m.conf.PendingTTL))
}
