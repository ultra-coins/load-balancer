// Package store implements the domains' repository interfaces on the database.
// New migrates the tables and returns the stores.
package store

import (
	"fmt"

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
	for _, fk := range foreignKeys {
		if err := addForeignKey(db, fk); err != nil {
			return nil, fmt.Errorf("adding %s: %w", fk.name, err)
		}
	}
	return &Store{db: db}, nil
}

// foreignKey is a foreign key that deletes the referencing rows with the
// referenced one.
type foreignKey struct {
	name, table, column, refTable string
}

var foreignKeys = []foreignKey{
	{name: "fk_sessions_user", table: "sessions", column: "user_id", refTable: "users"},
	{name: "fk_pending_auths_session", table: "pending_auths", column: "session_id", refTable: "sessions"},
}

// addForeignKey adds fk unless the table already has it.
func addForeignKey(db *gorm.DB, fk foreignKey) error {
	if db.Migrator().HasConstraint(fk.table, fk.name) {
		return nil
	}
	return db.Exec(fmt.Sprintf(
		"ALTER TABLE %q ADD CONSTRAINT %q FOREIGN KEY (%q) REFERENCES %q (id) ON DELETE CASCADE",
		fk.table, fk.name, fk.column, fk.refTable,
	)).Error
}

// Sessions returns the store behind session.Manager.
func (s *Store) Sessions() *SessionStore {
	return &SessionStore{db: s.db}
}

// Users returns the store of users.
func (s *Store) Users() *UserStore {
	return &UserStore{db: s.db}
}
