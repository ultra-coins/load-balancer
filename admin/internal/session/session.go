// Package session holds the app's own state: who is signed in, and which
// authorizations are pending. Storage is behind Repository.
package session

import (
	"errors"
	"time"
)

// ErrNotFound is returned by a Repository for a missing or expired session.
var ErrNotFound = errors.New("session not found")

// Session is one browser's state. ID is the SHA-256 of the cookie value.
type Session struct {
	ID string `gorm:"primaryKey"`

	// Identity from the last completed sign-in.
	Subject string
	Name    string
	Email   string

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
func (s *Session) SignedIn() bool { return s.Subject != "" }

// PendingAuth is an authorization that has been started and not yet completed.
type PendingAuth struct {
	State        string `gorm:"primaryKey"`
	SessionID    string `gorm:"index"`
	Nonce        string
	CodeVerifier string
	CreatedAt    time.Time
}

// Claims are the identity claims taken from a verified ID token.
type Claims struct {
	Subject string
	Name    string
	Email   string
}
