// Package db opens the database connection shared by the stores.
package db

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Open connects to postgres with the given DSN.
func Open(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
}
