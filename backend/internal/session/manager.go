package session

import (
	"time"

	"golang.org/x/oauth2"

	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/user"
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

// TTL is the idle lifetime of a browser session and of its cookie.
func (m *Manager) TTL() time.Duration { return m.ttl(KindBrowser) }

// CLITTL is the idle lifetime of a CLI session.
func (m *Manager) CLITTL() time.Duration { return m.ttl(KindCLI) }

func (m *Manager) ttl(k Kind) time.Duration {
	if k == KindCLI {
		return m.conf.CLITTL
	}
	return m.conf.TTL
}

// Find returns the live session for cookieValue, or ErrNotFound. It changes
// nothing.
func (m *Manager) Find(cookieValue string) (*Session, error) {
	if cookieValue == "" {
		return nil, ErrNotFound
	}
	return m.repo.FindSession(hash(cookieValue), time.Now())
}

// Touch extends s by a TTL and records c as the client it was last used from.
// It returns the client seen before when c differs from it, and nil otherwise.
func (m *Manager) Touch(s *Session, c Client) (changed *Client, err error) {
	if s.Client != c {
		prev := s.Client
		changed = &prev
	}
	expiresAt := time.Now().Add(m.ttl(s.Kind))
	if err := m.repo.TouchSession(s.ID, expiresAt, c); err != nil {
		return nil, err
	}
	s.ExpiresAt = expiresAt
	s.Client = c
	return changed, nil
}

// Create stores a new session for c and returns it with its cookie value.
func (m *Manager) Create(c Client) (*Session, string, error) {
	m.sweep()
	value := randomString()
	now := time.Now()
	s := &Session{ID: hash(value), Kind: KindBrowser, Client: c, ExpiresAt: now.Add(m.conf.TTL), CreatedAt: now}
	if err := m.repo.CreateSession(s); err != nil {
		return nil, "", err
	}
	return s, value, nil
}

// StartAuth records a new authorization on the session and returns the state,
// nonce and PKCE verifier to send with it. It returns ErrNotFound if s has
// been deleted.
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
// state.
func (m *Manager) TakeAuth(s *Session, state string) (*PendingAuth, bool, error) {
	return m.repo.TakePending(s.ID, state, time.Now().Add(-m.conf.PendingTTL))
}

// SignIn records the sign-in of the user under a new session ID and returns
// the cookie value for it.
func (m *Manager) SignIn(old *Session, userID user.ID, c Client) (cookieValue string, err error) {
	value := randomString()
	now := time.Now()
	s := &Session{
		ID:        hash(value),
		Kind:      KindBrowser,
		UserID:    userID,
		Client:    c,
		ExpiresAt: now.Add(m.conf.TTL),
		CreatedAt: now,
	}
	if err := m.repo.ReplaceSession(old.ID, s); err != nil {
		return "", err
	}
	return value, nil
}

// IssueCLI stores a signed-in CLI session for the user and returns its bearer
// token.
func (m *Manager) IssueCLI(userID user.ID, c Client) (token string, err error) {
	m.sweep()
	token = randomString()
	now := time.Now()
	s := &Session{
		ID:        hash(token),
		Kind:      KindCLI,
		UserID:    userID,
		Client:    c,
		ExpiresAt: now.Add(m.conf.CLITTL),
		CreatedAt: now,
	}
	if err := m.repo.CreateSession(s); err != nil {
		return "", err
	}
	return token, nil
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
