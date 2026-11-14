// Package store keeps the app's data in the database. Each domain has its own
// store, named for it, that implements the repository interface the domain
// defines. The only way to get one is through New, which makes the tables
// first, so a store never meets a missing table.
package store

import (
	"gorm.io/gorm"

	"github.com/appare45/load-balancer/internal/session"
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
	); err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

// Sessions returns the store behind session.Manager.
func (s *Store) Sessions() *SessionStore {
	return &SessionStore{db: s.db}
}
