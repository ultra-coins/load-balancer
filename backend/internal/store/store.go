// Package store implements the domains' repository interfaces on the database.
// New returns the stores.
package store

import (
	"gorm.io/gorm"
)

// Store gives out the stores of every domain, on one database.
type Store struct {
	db *gorm.DB
}

// New returns the stores on db. The tables are created by the Atlas
// migrations in admin/migrations, not here.
func New(db *gorm.DB) (*Store, error) {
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

// Domains returns the store of domains.
func (s *Store) Domains() *DomainStore {
	return &DomainStore{db: s.db}
}

// Targets returns the store of target groups and targets.
func (s *Store) Targets() *TargetStore {
	return &TargetStore{db: s.db}
}

// Routes returns the store of routes.
func (s *Store) Routes() *RouteStore {
	return &RouteStore{db: s.db}
}
