// Package store keeps the app's data in the database. Each domain has its own
// store, named for it, that implements the repository interface the domain
// defines; Migrate makes the tables for all of them.
package store

import (
	"gorm.io/gorm"

	"github.com/appare45/load-balancer/internal/session"
)

// Migrate creates or updates the tables of every store. Call it once at start.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&session.Session{},
		&session.PendingAuth{},
	)
}
