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

// Session is one browser's state. ID is the SHA-256 of the cookie value.
type Session struct {
	ID string `gorm:"primaryKey"`

	// UserID is the user who completed a sign-in in this session; empty before.
	UserID string     `gorm:"type:uuid;default:null"`
	User   *user.User `gorm:"constraint:OnDelete:CASCADE"`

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

// SignedIn reports whether this browser has completed a sign-in.
func (s *Session) SignedIn() bool { return s.UserID != "" }

// PendingAuth is an authorization that has been started and not yet completed.
type PendingAuth struct {
	State        string   `gorm:"primaryKey"`
	SessionID    string   `gorm:"index"`
	Session      *Session `gorm:"constraint:OnDelete:CASCADE"`
	Nonce        string
	CodeVerifier string
	CreatedAt    time.Time
}
