package session

import (
	"time"
)

// Repository stores sessions and pending authorizations.
type Repository interface {
	// FindSession returns the session with id that has not expired by now, or
	// ErrNotFound.
	FindSession(id string, now time.Time) (*Session, error)
	CreateSession(s *Session) error
	// TouchSession extends the session to expiresAt and records c as its client.
	TouchSession(id string, expiresAt time.Time, c Client) error
	// ReplaceSession stores next and deletes the session old, with its pending
	// authorizations, as one step.
	ReplaceSession(old string, next *Session) error
	// DeleteSession deletes the session and its pending authorizations.
	DeleteSession(id string) error

	// CreatePending stores p, or returns ErrNotFound if its session does not
	// exist.
	CreatePending(p *PendingAuth) error
	// TakePending removes and returns the authorization the session started
	// under state, if it was created after notBefore. Removal is atomic.
	TakePending(sessionID, state string, notBefore time.Time) (*PendingAuth, bool, error)

	// DeleteExpired drops sessions that expired by now and authorizations
	// created before pendingBefore.
	DeleteExpired(now, pendingBefore time.Time) error
}
