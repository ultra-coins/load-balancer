// Package store implements the domains' repository interfaces on the database.
// New migrates the tables and returns the stores.
package store

import (
	"gorm.io/gorm"

	"github.com/appare45/load-balancer/internal/session"
	"github.com/appare45/load-balancer/internal/user"
)

// Store gives out the stores of every domain, on one database.
type Store struct {
	db *gorm.DB
}

// New migrates every table and returns the stores on db.
func New(db *gorm.DB) (*Store, error) {
	if err := db.AutoMigrate(
		&session.Session{},
		&session.PendingAuth{},
		&user.User{},
	); err != nil {
		return nil, err
	}
	if err := dropIdentityColumns(db); err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

// Sessions returns the store behind session.Manager.
func (s *Store) Sessions() *SessionStore {
	return &SessionStore{db: s.db}
}

// Users returns the store of users.
func (s *Store) Users() *UserStore {
	return &UserStore{db: s.db}
}

// dropIdentityColumns removes the identity columns that sessions held before
// they referred to a user.
func dropIdentityColumns(db *gorm.DB) error {
	m := db.Migrator()
	for _, c := range []string{"subject", "name", "email"} {
		if m.HasColumn(&session.Session{}, c) {
			if err := m.DropColumn(&session.Session{}, c); err != nil {
				return err
			}
		}
	}
	return nil
}
