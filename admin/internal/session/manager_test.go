package session

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/appare45/load-balancer/internal/conf"
)

const (
	ttl        = time.Hour
	pendingTTL = 10 * time.Minute
	// tolerance is the allowed difference between a clock time and its expected value.
	tolerance = 5 * time.Second
)

var (
	browser = Client{IP: "192.0.2.1", UserAgent: "Browser/1"}
	errDB   = errors.New("database is down")
)

func newManager() (*Manager, *mockRepository) {
	repo := &mockRepository{}
	return NewManager(repo, conf.SessionConf{TTL: ttl, PendingTTL: pendingTTL}), repo
}

// near matches a time within tolerance of want.
func near(want time.Time) any {
	return mock.MatchedBy(func(got time.Time) bool { return got.Sub(want).Abs() < tolerance })
}

func TestFind(t *testing.T) {
	t.Run("without a cookie it does not ask the store", func(t *testing.T) {
		m, repo := newManager()

		s, changed, err := m.Find("", browser)

		assert.ErrorIs(t, err, ErrNotFound)
		assert.Nil(t, s)
		assert.Nil(t, changed)
		repo.AssertNotCalled(t, "FindSession", mock.Anything, mock.Anything)
	})

	t.Run("looks the session up by the hash of the cookie, never the cookie", func(t *testing.T) {
		m, repo := newManager()
		repo.On("FindSession", hash("cookie"), mock.Anything).Return(nil, ErrNotFound)

		_, _, err := m.Find("cookie", browser)

		assert.ErrorIs(t, err, ErrNotFound)
		repo.AssertExpectations(t)
	})

	t.Run("an unknown session is not created", func(t *testing.T) {
		m, repo := newManager()
		repo.On("FindSession", mock.Anything, mock.Anything).Return(nil, ErrNotFound)

		_, _, err := m.Find("cookie", browser)

		assert.ErrorIs(t, err, ErrNotFound)
		repo.AssertNotCalled(t, "CreateSession", mock.Anything)
	})

	t.Run("a store failure is returned as is", func(t *testing.T) {
		m, repo := newManager()
		repo.On("FindSession", mock.Anything, mock.Anything).Return(nil, errDB)

		_, _, err := m.Find("cookie", browser)

		assert.ErrorIs(t, err, errDB)
		assert.NotErrorIs(t, err, ErrNotFound)
	})

	t.Run("keeps the session alive for a full TTL", func(t *testing.T) {
		m, repo := newManager()
		found := &Session{ID: hash("cookie"), Client: browser, ExpiresAt: time.Now().Add(time.Minute)}
		repo.On("FindSession", found.ID, mock.Anything).Return(found, nil)
		repo.On("TouchSession", found.ID, near(time.Now().Add(ttl)), browser).Return(nil)

		s, changed, err := m.Find("cookie", browser)

		require.NoError(t, err)
		assert.Nil(t, changed, "the same client is not a change")
		assert.WithinDuration(t, time.Now().Add(ttl), s.ExpiresAt, tolerance)
		repo.AssertExpectations(t)
	})

	t.Run("a different client is reported with the one it replaces", func(t *testing.T) {
		m, repo := newManager()
		other := Client{IP: "198.51.100.2", UserAgent: "Other/2"}
		found := &Session{ID: hash("cookie"), Client: browser}
		repo.On("FindSession", found.ID, mock.Anything).Return(found, nil)
		repo.On("TouchSession", found.ID, mock.Anything, other).Return(nil)

		s, changed, err := m.Find("cookie", other)

		require.NoError(t, err)
		require.NotNil(t, changed)
		assert.Equal(t, browser, *changed, "changed is the client seen before")
		assert.Equal(t, other, s.Client, "the session now remembers the new client")
		repo.AssertExpectations(t)
	})

	t.Run("either part changing is a change", func(t *testing.T) {
		for name, other := range map[string]Client{
			"ip":         {IP: "198.51.100.2", UserAgent: browser.UserAgent},
			"user agent": {IP: browser.IP, UserAgent: "Other/2"},
		} {
			t.Run(name, func(t *testing.T) {
				m, repo := newManager()
				repo.On("FindSession", mock.Anything, mock.Anything).Return(&Session{ID: "id", Client: browser}, nil)
				repo.On("TouchSession", mock.Anything, mock.Anything, mock.Anything).Return(nil)

				_, changed, err := m.Find("cookie", other)

				require.NoError(t, err)
				assert.NotNil(t, changed)
			})
		}
	})
}

func TestCreate(t *testing.T) {
	t.Run("stores a session under the hash of the cookie it hands out", func(t *testing.T) {
		m, repo := newManager()
		repo.On("DeleteExpired", mock.Anything, mock.Anything).Return(nil)
		repo.On("CreateSession", mock.Anything).Return(nil)

		s, value, err := m.Create(browser)

		require.NoError(t, err)
		assert.NotEmpty(t, value)
		assert.Equal(t, hash(value), s.ID)
		assert.NotEqual(t, value, s.ID, "the cookie value is not what is stored")
		assert.Equal(t, browser, s.Client)
		assert.False(t, s.SignedIn())
		assert.WithinDuration(t, time.Now().Add(ttl), s.ExpiresAt, tolerance)
		repo.AssertCalled(t, "CreateSession", s)
	})

	t.Run("sweeps what has expired, and authorizations that never came back", func(t *testing.T) {
		m, repo := newManager()
		repo.On("DeleteExpired", near(time.Now()), near(time.Now().Add(-pendingTTL))).Return(nil)
		repo.On("CreateSession", mock.Anything).Return(nil)

		_, _, err := m.Create(browser)

		require.NoError(t, err)
		repo.AssertExpectations(t)
	})

	t.Run("a failed sweep is not the caller's problem", func(t *testing.T) {
		m, repo := newManager()
		repo.On("DeleteExpired", mock.Anything, mock.Anything).Return(errDB)
		repo.On("CreateSession", mock.Anything).Return(nil)

		_, _, err := m.Create(browser)

		assert.NoError(t, err)
	})
}

func TestStartAuth(t *testing.T) {
	m, repo := newManager()
	sess := &Session{ID: "session-id"}
	repo.On("CreatePending", mock.Anything).Return(nil)

	p, err := m.StartAuth(sess)

	require.NoError(t, err)
	assert.Equal(t, "session-id", p.SessionID, "the authorization belongs to the session that started it")
	assert.WithinDuration(t, time.Now(), p.CreatedAt, tolerance)
	assert.Len(t, p.CodeVerifier, 43, "RFC 7636: 43 to 128 characters; 32 bytes of base64url is 43")
	assert.Regexp(t, `^[A-Za-z0-9_-]+$`, p.CodeVerifier, "RFC 7636: unreserved characters")
	assert.NotEqual(t, p.State, p.Nonce)
	assert.NotEqual(t, p.State, p.CodeVerifier)
	assert.NotEqual(t, p.Nonce, p.CodeVerifier)
	repo.AssertCalled(t, "CreatePending", p)
}

func TestTakeAuth(t *testing.T) {
	sess := &Session{ID: "session-id"}

	t.Run("asks only for authorizations young enough to still count", func(t *testing.T) {
		m, repo := newManager()
		want := &PendingAuth{State: "state", SessionID: "session-id"}
		repo.On("TakePending", "session-id", "state", near(time.Now().Add(-pendingTTL))).Return(want, true, nil)

		p, ok, err := m.TakeAuth(sess, "state")

		require.NoError(t, err)
		assert.True(t, ok)
		assert.Same(t, want, p)
		repo.AssertExpectations(t)
	})
}

func TestSignIn(t *testing.T) {
	claims := Claims{Subject: "user-1", Name: "Ada", Email: "ada@example.com"}
	old := &Session{ID: "old-id"}

	t.Run("moves to a new session id and carries the identity", func(t *testing.T) {
		m, repo := newManager()
		repo.On("ReplaceSession", "old-id", mock.Anything).Return(nil)

		s, value, err := m.SignIn(old, claims, browser)

		require.NoError(t, err)
		assert.NotEqual(t, old.ID, s.ID, "the id the browser held before signing in must not carry the user")
		assert.Equal(t, hash(value), s.ID)
		assert.True(t, s.SignedIn())
		assert.Equal(t, "user-1", s.Subject)
		assert.Equal(t, "Ada", s.Name)
		assert.Equal(t, "ada@example.com", s.Email)
		assert.Equal(t, browser, s.Client)
		assert.WithinDuration(t, time.Now().Add(ttl), s.ExpiresAt, tolerance)
		repo.AssertCalled(t, "ReplaceSession", "old-id", s)
		repo.AssertNotCalled(t, "CreateSession", mock.Anything)
	})
}
