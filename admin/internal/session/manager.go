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
// ErrNotFound. changed is the client the session last saw, set when this
// request comes from a different one; the session then records the new client.
func (m *Manager) Find(cookieValue string, now Client) (s *Session, changed *Client, err error) {
	if cookieValue == "" {
		return nil, nil, ErrNotFound
	}
	s, err = m.repo.FindSession(hash(cookieValue), time.Now())
	if err != nil {
		return nil, nil, err
	}
	if s.Client != now {
		prev := s.Client
		changed = &prev
	}
	s.ExpiresAt = time.Now().Add(m.conf.TTL)
	s.Client = now
	if err := m.repo.TouchSession(s.ID, s.ExpiresAt, now); err != nil {
		return nil, nil, err
	}
	return s, changed, nil
}

// Create stores a new session for c and returns it with its cookie value.
func (m *Manager) Create(c Client) (*Session, string, error) {
	m.sweep()
	value := randomString()
	now := time.Now()
	s := &Session{ID: hash(value), Client: c, ExpiresAt: now.Add(m.conf.TTL), CreatedAt: now}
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
func (m *Manager) SignIn(old *Session, claims Claims, c Client) (*Session, string, error) {
	value := randomString()
	now := time.Now()
	s := &Session{
		ID:        hash(value),
		Subject:   claims.Subject,
		Name:      claims.Name,
		Email:     claims.Email,
		Client:    c,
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
