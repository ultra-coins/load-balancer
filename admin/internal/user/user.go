// Package user holds the people who have signed in. A user is identified by
// the issuer and subject of its ID token; the email address is an attribute
// kept up to date. Storage is behind Repository.
package user

import (
	"errors"
	"time"
)

// ErrNotFound is returned by a Repository for a missing user.
var ErrNotFound = errors.New("user not found")

// ID identifies a User.
type ID string

// User is a person who has completed a sign-in.
type User struct {
	ID ID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`

	// Issuer and Subject together identify the person.
	Issuer  string `gorm:"not null;uniqueIndex:idx_users_identity"`
	Subject string `gorm:"not null;uniqueIndex:idx_users_identity"`

	Email string `gorm:"not null"`

	CreatedAt time.Time
}

// Repository stores users.
type Repository interface {
	// UpsertUser stores the user identified by issuer and subject, or sets the
	// email of the one already stored. It returns the user's id.
	UpsertUser(issuer, subject, email string) (id ID, err error)
	// FindUser returns the user with id, or ErrNotFound.
	FindUser(id ID) (*User, error)
}
