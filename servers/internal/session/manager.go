package session

import (
	"time"

	"golang.org/x/oauth2"

	"github.com/ultra-coins/load-balancer/servers/internal/conf"
	"github.com/ultra-coins/load-balancer/servers/internal/user"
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

// Find returns the live session that value names and that is presented the
// way scheme says, or ErrNotFound. It changes nothing.
func (m *Manager) Find(value string, scheme Scheme) (*Session, error) {
	if value == "" {
		return nil, ErrNotFound
	}
	s, err := m.repo.FindSession(hash(value), time.Now())
	if err != nil {
		return nil, err
	}
	if s.Scheme != scheme {
		return nil, ErrNotFound
	}
	return s, nil
}

// newSession returns a session presented as value in the given way.
func (m *Manager) newSession(value string, scheme Scheme, userID user.ID, c Client) *Session {
	now := time.Now()
	return &Session{ID: hash(value), Scheme: scheme, UserID: userID, Client: c, ExpiresAt: now.Add(m.conf.TTL), CreatedAt: now}
}

// Touch extends s by a TTL and records c as the client it was last used from.
// It returns the client seen before when c differs from it, and nil otherwise.
func (m *Manager) Touch(s *Session, c Client) (changed *Client, err error) {
	if s.Client != c {
		prev := s.Client
		changed = &prev
	}
	expiresAt := time.Now().Add(m.conf.TTL)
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
	s := m.newSession(value, SchemeCookie, "", c)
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
	s := m.newSession(value, SchemeCookie, userID, c)
	if err := m.repo.ReplaceSession(old.ID, s); err != nil {
		return "", err
	}
	return value, nil
}

// IssueBearer stores a signed-in API session for the user and returns its bearer
// token.
func (m *Manager) IssueBearer(userID user.ID, c Client) (token string, err error) {
	m.sweep()
	token = randomString()
	s := m.newSession(token, SchemeBearer, userID, c)
	if err := m.repo.CreateSession(s); err != nil {
		return "", err
	}
	return token, nil
}

// SignOut deletes the session with the ID.
func (m *Manager) SignOut(id string) error {
	return m.repo.DeleteSession(id)
}

// sweep drops expired sessions and stale authorizations, ignoring errors.
func (m *Manager) sweep() {
	now := time.Now()
	m.repo.DeleteExpired(now, now.Add(-m.conf.PendingTTL))
}
