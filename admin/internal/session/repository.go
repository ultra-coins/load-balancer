package session

import "time"

// Repository stores sessions and pending authorizations. It only stores: what
// a session is allowed to do, and for how long, is decided by Manager.
type Repository interface {
	// FindSession returns the session with id that has not expired by now, or
	// ErrNotFound.
	FindSession(id string, now time.Time) (*Session, error)
	CreateSession(s *Session) error
	ExtendSession(id string, expiresAt time.Time) error
	// ReplaceSession stores next and deletes the session old, with its pending
	// authorizations, as one step.
	ReplaceSession(old string, next *Session) error
	// DeleteSession deletes the session and its pending authorizations.
	DeleteSession(id string) error

	CreatePending(p *PendingAuth) error
	// TakePending removes and returns the authorization the session started
	// under state, if it was created after notBefore. The removal is the check:
	// two callers racing for the same state must not both get it.
	TakePending(sessionID, state string, notBefore time.Time) (*PendingAuth, bool, error)

	// DeleteExpired drops sessions that expired by now and authorizations
	// created before pendingBefore.
	DeleteExpired(now, pendingBefore time.Time) error
}
