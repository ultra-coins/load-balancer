// Package session holds the app's own state: who is signed in, and which
// authorizations are pending. Storage is behind Repository.
package session

import (
	"errors"
	"time"

	"github.com/appare45/load-balancer/internal/user"
)

// ErrNotFound is returned by a Repository for a missing or expired session.
var ErrNotFound = errors.New("session not found")

// Kind is what a session is held by, and so how it is presented.
type Kind string

const (
	// KindBrowser is a session a browser presents as a cookie.
	KindBrowser Kind = "browser"
	// KindAPI is a session a client that is not a browser, such as the CLI,
	// presents as a bearer token.
	KindAPI Kind = "api"
)

// Session is one client's state. ID is the SHA-256 of the cookie value or
// bearer token.
type Session struct {
	ID string `gorm:"primaryKey"`

	Kind Kind `gorm:"not null;default:browser"`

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
