package store

import (
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/appare45/load-balancer/internal/session"
)

// openTestStore returns a session store on the postgres named by TEST_DB_DSN.
func openTestStore(t *testing.T) *SessionStore {
	t.Helper()
	return openTestDB(t).Sessions()
}

// openTestDB returns a Store on the postgres named by TEST_DB_DSN. Without it
// the test is skipped, and fails in CI.
func openTestDB(t *testing.T) *Store {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("TEST_DB_DSN is not set")
		}
		t.Skip("TEST_DB_DSN is not set; skipping the test that uses postgres")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	st, err := New(db)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// id returns a unique name for test data.
func id(t *testing.T, name string) string {
	return fmt.Sprintf("%s-%s-%d", t.Name(), name, time.Now().UnixNano())
}

func newSession(t *testing.T, repo *SessionStore, name string) *session.Session {
	t.Helper()
	s := &session.Session{ID: id(t, name), ExpiresAt: time.Now().Add(time.Hour), CreatedAt: time.Now()}
	t.Cleanup(func() { repo.DeleteSession(s.ID) })
	return s
}

// newStoredSession is newSession, stored.
func newStoredSession(t *testing.T, repo *SessionStore) *session.Session {
	t.Helper()
	s := newSession(t, repo, "s")
	if err := repo.CreateSession(s); err != nil {
		t.Fatal(err)
	}
	return s
}

func newPending(t *testing.T, repo *SessionStore, sessionID string, createdAt time.Time) *session.PendingAuth {
	t.Helper()
	p := &session.PendingAuth{State: id(t, "state"), SessionID: sessionID, CreatedAt: createdAt}
	t.Cleanup(func() { repo.db.Delete(p) })
	if err := repo.CreatePending(p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestTouchSessionKeepsTheClient(t *testing.T) {
	repo := openTestStore(t)
	now := time.Now().Truncate(time.Second)
	s := newSession(t, repo, "s")
	s.Client = session.Client{IP: "192.0.2.1", UserAgent: "Browser/1"}
	if err := repo.CreateSession(s); err != nil {
		t.Fatal(err)
	}

	next := session.Client{IP: "198.51.100.2", UserAgent: "Other/2"}
	if err := repo.TouchSession(s.ID, now.Add(2*time.Hour), next); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindSession(s.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.Client != next || !got.ExpiresAt.Equal(now.Add(2*time.Hour)) {
		t.Fatalf("got client %+v expires %v, want %+v and +2h", got.Client, got.ExpiresAt, next)
	}
}

// Of several callers racing for one state, exactly one gets it.
func TestTakePendingGoesToExactlyOneCaller(t *testing.T) {
	repo := openTestStore(t)
	s := newStoredSession(t, repo)
	p := newPending(t, repo, s.ID, time.Now())

	const callers = 8
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		wins  int
		start = make(chan struct{})
	)
	for range callers {
		wg.Go(func() {
			<-start
			_, ok, err := repo.TakePending(s.ID, p.State, time.Now().Add(-time.Minute))
			if err != nil {
				t.Error(err)
				return
			}
			if ok {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		})
	}
	close(start)
	wg.Wait()

	if wins != 1 {
		t.Fatalf("%d of %d callers got the authorization, want exactly 1", wins, callers)
	}
}

func TestTakePendingSkipsWhatItShouldNotTake(t *testing.T) {
	repo := openTestStore(t)
	s := newStoredSession(t, repo)
	p := newPending(t, repo, s.ID, time.Now().Add(-20*time.Minute))

	if _, ok, err := repo.TakePending(s.ID, p.State, time.Now().Add(-10*time.Minute)); err != nil || ok {
		t.Fatalf("took an authorization older than notBefore: ok=%v err=%v", ok, err)
	}
	if _, ok, err := repo.TakePending("another-session", p.State, time.Now().Add(-time.Hour)); err != nil || ok {
		t.Fatalf("took another session's authorization: ok=%v err=%v", ok, err)
	}
	// Neither miss consumed it.
	if got, ok, err := repo.TakePending(s.ID, p.State, time.Now().Add(-time.Hour)); err != nil || !ok || got.State != p.State {
		t.Fatalf("the authorization was gone after two misses: ok=%v err=%v", ok, err)
	}
}

func TestReplaceSessionSwapsOldForNewWithItsPendingAuthorizations(t *testing.T) {
	repo := openTestStore(t)
	old, next := newSession(t, repo, "old"), newSession(t, repo, "next")
	if err := repo.CreateSession(old); err != nil {
		t.Fatal(err)
	}
	p := newPending(t, repo, old.ID, time.Now())

	if err := repo.ReplaceSession(old.ID, next); err != nil {
		t.Fatal(err)
	}

	if _, err := repo.FindSession(old.ID, time.Now()); err != session.ErrNotFound {
		t.Fatalf("old session: err = %v, want ErrNotFound", err)
	}
	if _, err := repo.FindSession(next.ID, time.Now()); err != nil {
		t.Fatalf("new session: %v", err)
	}
	if _, ok, _ := repo.TakePending(old.ID, p.State, time.Now().Add(-time.Hour)); ok {
		t.Fatal("the old session's pending authorization outlived it")
	}
}

// A failed replace leaves the old session in place.
func TestReplaceSessionKeepsOldWhenNewCannotBeStored(t *testing.T) {
	repo := openTestStore(t)
	old, taken := newSession(t, repo, "old"), newSession(t, repo, "taken")
	for _, s := range []*session.Session{old, taken} {
		if err := repo.CreateSession(s); err != nil {
			t.Fatal(err)
		}
	}

	clash := &session.Session{ID: taken.ID, ExpiresAt: time.Now().Add(time.Hour), CreatedAt: time.Now()}
	if err := repo.ReplaceSession(old.ID, clash); err == nil {
		t.Fatal("stored a session under an id that is taken")
	}

	if _, err := repo.FindSession(old.ID, time.Now()); err != nil {
		t.Fatalf("the old session was lost with the failed replace: %v", err)
	}
}

func TestSessionUserID(t *testing.T) {
	st := openTestDB(t)
	repo := st.Sessions()

	t.Run("a session stores the user who signed in", func(t *testing.T) {
		userID, err := st.Users().UpsertUser(id(t, "iss"), id(t, "sub"), "a@example.com")
		require.NoError(t, err)
		s := newSession(t, repo, "s")
		s.UserID = userID
		require.NoError(t, repo.CreateSession(s))

		got, err := repo.FindSession(s.ID, time.Now())

		require.NoError(t, err)
		assert.Equal(t, userID, got.UserID)
	})

	t.Run("a session of a user that does not exist is refused", func(t *testing.T) {
		s := newSession(t, repo, "s")
		s.UserID = "00000000-0000-0000-0000-000000000000"

		assert.Error(t, repo.CreateSession(s))
	})
}
