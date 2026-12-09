// Package session holds the app's own state: who is signed in, and which
// authorizations are pending. Storage is behind Repository.
package session

import (
	"errors"
	"time"

	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

// ErrNotFound is returned by a Repository for a missing or expired session.
var ErrNotFound = errors.New("session not found")

// Scheme is how a session is presented to authenticate a request.
type Scheme string

const (
	// SchemeCookie is a session presented as a cookie, as browsers do.
	SchemeCookie Scheme = "cookie"
	// SchemeBearer is a session presented as a bearer token, as the CLI and
	// other API clients do.
	SchemeBearer Scheme = "bearer"
)

// Session is one client's state. ID is the SHA-256 of the cookie value or
// bearer token.
type Session struct {
	ID string `gorm:"primaryKey"`

	Scheme Scheme `gorm:"not null;default:cookie"`

	// UserID is the user who completed a sign-in in this session; empty before.
	UserID user.ID `gorm:"type:uuid;default:null"`

	// Client is the client this session was last used from.
	Client Client `gorm:"embedded;embeddedPrefix:client_"`

	ExpiresAt time.Time `gorm:"index"`
	CreatedAt time.Time
}

// Client is the address and browser a session was used from.
type Client struct {
	IP        string
	UserAgent string
}

// SignedIn reports whether this session has completed a sign-in.
func (s *Session) SignedIn() bool { return s.UserID != "" }

// PendingAuth is an authorization that has been started and not yet completed.
type PendingAuth struct {
	State        string `gorm:"primaryKey"`
	SessionID    string `gorm:"index"`
	Nonce        string
	CodeVerifier string
	CreatedAt    time.Time
}
