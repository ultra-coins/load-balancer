// Package session keeps the app's own state: who is signed in to this
// application, and what it is waiting for from the provider. Where that state
// is stored is a Repository's business, so nothing here depends on a database.
package session

import (
	"errors"
	"time"
)

// CookieName is the app's session cookie. It identifies the browser, not the
// user: a session exists from the first request, before anyone signs in, so
// that a login can be tied to the browser that started it.
const CookieName = "lb_session"

// ErrNotFound is what a Repository returns for a session that does not exist or
// has expired.
var ErrNotFound = errors.New("session not found")

// Session is one browser's state. ID is the SHA-256 of the cookie value, so a
// copy of the stored sessions cannot be replayed as cookies.
type Session struct {
	ID string `gorm:"primaryKey"`

	// The fields below are the result of the last completed sign-in.
	Subject      string
	Name         string
	Email        string
	IDToken      string
	AccessToken  string
	RefreshToken string
	TokenExpiry  time.Time

	ExpiresAt time.Time `gorm:"index"`
	CreatedAt time.Time
}

// SignedIn reports whether this browser has completed a sign-in.
func (s *Session) SignedIn() bool { return s.Subject != "" }

// PendingAuth is one authorization the app has started and not yet finished.
// Everything in it belongs to a single authorization request: reusing any of it
// across requests is what the state and PKCE parameters exist to prevent.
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
