package session

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ultra-coins/load-balancer/servers/internal/conf"
	"github.com/ultra-coins/load-balancer/servers/internal/user"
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
	t.Run("without a cookie there is no session, and the store is not asked", func(t *testing.T) {
		m, _ := newManager()

		s, err := m.Find("", SchemeCookie)

		assert.ErrorIs(t, err, ErrNotFound)
		assert.Nil(t, s)
	})

	t.Run("looks the session up by the hash of the cookie, never the cookie", func(t *testing.T) {
		m, repo := newManager()
		found := &Session{ID: hash("cookie"), Scheme: SchemeCookie}
		repo.On("FindSession", hash("cookie"), mock.Anything).Return(found, nil)

		s, err := m.Find("cookie", SchemeCookie)

		require.NoError(t, err)
		assert.Same(t, found, s)
		repo.AssertExpectations(t)
	})

	t.Run("a session presented the other way is not found", func(t *testing.T) {
		m, repo := newManager()
		repo.On("FindSession", hash("token"), mock.Anything).Return(&Session{ID: hash("token"), Scheme: SchemeBearer}, nil)

		s, err := m.Find("token", SchemeCookie)

		assert.ErrorIs(t, err, ErrNotFound)
		assert.Nil(t, s)
	})

	t.Run("a store failure is not taken for a missing session", func(t *testing.T) {
		m, repo := newManager()
		repo.On("FindSession", mock.Anything, mock.Anything).Return(nil, errDB)

		_, err := m.Find("cookie", SchemeCookie)

		assert.ErrorIs(t, err, errDB)
		assert.NotErrorIs(t, err, ErrNotFound)
	})
}

func TestTouch(t *testing.T) {
	t.Run("extends the session by a full TTL and records the client", func(t *testing.T) {
		m, repo := newManager()
		s := &Session{ID: "id", Client: browser, ExpiresAt: time.Now().Add(time.Minute)}
		repo.On("TouchSession", "id", near(time.Now().Add(ttl)), browser).Return(nil)

		changed, err := m.Touch(s, browser)

		require.NoError(t, err)
		assert.Nil(t, changed, "the same client is not a change")
		assert.WithinDuration(t, time.Now().Add(ttl), s.ExpiresAt, tolerance)
		repo.AssertExpectations(t)
	})

	t.Run("a different client is reported with the one it replaces", func(t *testing.T) {
		m, repo := newManager()
		other := Client{IP: "198.51.100.2", UserAgent: "Other/2"}
		s := &Session{ID: "id", Client: browser}
		repo.On("TouchSession", "id", mock.Anything, other).Return(nil)

		changed, err := m.Touch(s, other)

		require.NoError(t, err)
		require.NotNil(t, changed)
		assert.Equal(t, browser, *changed, "changed is the client seen before")
		assert.Equal(t, other, s.Client, "the session now remembers the new client")
		repo.AssertExpectations(t)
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
	old := &Session{ID: "old-id"}

	m, repo := newManager()
	var stored *Session
	repo.On("ReplaceSession", "old-id", mock.Anything).
		Run(func(args mock.Arguments) { stored = args.Get(1).(*Session) }).
		Return(nil)

	value, err := m.SignIn(old, "user-1", browser)

	require.NoError(t, err)
	require.NotNil(t, stored, "the new session was handed to the store")
	assert.NotEqual(t, old.ID, stored.ID, "the id the browser held before signing in must not carry the user")
	assert.Equal(t, hash(value), stored.ID, "the store has the hash of the cookie value")
	assert.True(t, stored.SignedIn())
	assert.Equal(t, user.ID("user-1"), stored.UserID)
	assert.Equal(t, browser, stored.Client)
	assert.WithinDuration(t, time.Now().Add(ttl), stored.ExpiresAt, tolerance)
}

func TestIssueBearer(t *testing.T) {
	m, repo := newManager()
	repo.On("DeleteExpired", mock.Anything, mock.Anything).Return(nil)
	var stored *Session
	repo.On("CreateSession", mock.Anything).
		Run(func(args mock.Arguments) { stored = args.Get(0).(*Session) }).
		Return(nil)

	token, err := m.IssueBearer("user-1", browser)

	require.NoError(t, err)
	require.NotNil(t, stored)
	assert.Equal(t, hash(token), stored.ID, "the store has the hash of the token")
	assert.Equal(t, SchemeBearer, stored.Scheme)
	assert.Equal(t, user.ID("user-1"), stored.UserID)
	assert.WithinDuration(t, time.Now().Add(ttl), stored.ExpiresAt, tolerance)
}
