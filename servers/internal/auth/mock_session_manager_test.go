package auth

import (
	"time"

	"github.com/stretchr/testify/mock"

	"github.com/ultra-coins/load-balancer/servers/internal/session"
	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

// mockSessions is a sessionManager scripted by the test, for checking which
// session operations Handler calls.
type mockSessions struct {
	mock.Mock
}

var _ sessionManager = (*mockSessions)(nil)

func (m *mockSessions) Find(value string, scheme session.Scheme) (*session.Session, error) {
	args := m.Called(value, scheme)
	s, _ := args.Get(0).(*session.Session)
	return s, args.Error(1)
}

func (m *mockSessions) Touch(s *session.Session, c session.Client) (*session.Client, error) {
	args := m.Called(s, c)
	changed, _ := args.Get(0).(*session.Client)
	return changed, args.Error(1)
}

func (m *mockSessions) Create(c session.Client) (*session.Session, string, error) {
	args := m.Called(c)
	s, _ := args.Get(0).(*session.Session)
	return s, args.String(1), args.Error(2)
}

func (m *mockSessions) SignIn(old *session.Session, userID user.ID, c session.Client) (string, error) {
	args := m.Called(old, userID, c)
	return args.String(0), args.Error(1)
}

func (m *mockSessions) SignOut(id string) error {
	return m.Called(id).Error(0)
}

func (m *mockSessions) StartAuth(s *session.Session) (*session.PendingAuth, error) {
	args := m.Called(s)
	p, _ := args.Get(0).(*session.PendingAuth)
	return p, args.Error(1)
}

func (m *mockSessions) TakeAuth(s *session.Session, state string) (*session.PendingAuth, bool, error) {
	args := m.Called(s, state)
	p, _ := args.Get(0).(*session.PendingAuth)
	return p, args.Bool(1), args.Error(2)
}

func (m *mockSessions) IssueBearer(userID user.ID, c session.Client) (string, error) {
	args := m.Called(userID, c)
	return args.String(0), args.Error(1)
}

func (m *mockSessions) TTL() time.Duration {
	return m.Called().Get(0).(time.Duration)
}
