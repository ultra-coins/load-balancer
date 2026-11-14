package session

import (
	"time"

	"github.com/stretchr/testify/mock"
)

// mockRepository is a Repository scripted by the test, for checking the calls
// Manager makes. Tests of stored state use an in-memory fake (see package auth),
// and the real store is tested in package store.
type mockRepository struct {
	mock.Mock
}

var _ Repository = (*mockRepository)(nil)

func (m *mockRepository) FindSession(id string, now time.Time) (*Session, error) {
	args := m.Called(id, now)
	s, _ := args.Get(0).(*Session)
	return s, args.Error(1)
}

func (m *mockRepository) CreateSession(s *Session) error {
	return m.Called(s).Error(0)
}

func (m *mockRepository) TouchSession(id string, expiresAt time.Time, c Client) error {
	return m.Called(id, expiresAt, c).Error(0)
}

func (m *mockRepository) ReplaceSession(old string, next *Session) error {
	return m.Called(old, next).Error(0)
}

func (m *mockRepository) DeleteSession(id string) error {
	return m.Called(id).Error(0)
}

func (m *mockRepository) CreatePending(p *PendingAuth) error {
	return m.Called(p).Error(0)
}

func (m *mockRepository) TakePending(sessionID, state string, notBefore time.Time) (*PendingAuth, bool, error) {
	args := m.Called(sessionID, state, notBefore)
	p, _ := args.Get(0).(*PendingAuth)
	return p, args.Bool(1), args.Error(2)
}

func (m *mockRepository) DeleteExpired(now, pendingBefore time.Time) error {
	return m.Called(now, pendingBefore).Error(0)
}
