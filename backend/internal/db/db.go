// Package db opens the database connection shared by the stores.
package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Open connects to postgres with the given DSN. The files the DSN names, such as
// a client certificate that is renewed while the process runs, are read again
// for every new connection.
func Open(dsn string) (*gorm.DB, error) {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse DSN: %w", err)
	}
	conn := stdlib.OpenDB(*cfg, stdlib.OptionBeforeConnect(reload(dsn)))
	return gorm.Open(postgres.New(postgres.Config{Conn: conn}), &gorm.Config{TranslateError: true})
}

// reload returns a hook that replaces the config of a new connection with one
// parsed from dsn at that time.
func reload(dsn string) func(context.Context, *pgx.ConnConfig) error {
	return func(_ context.Context, c *pgx.ConnConfig) error {
		fresh, err := pgx.ParseConfig(dsn)
		if err != nil {
			return fmt.Errorf("reload DSN: %w", err)
		}
		*c = *fresh
		return nil
	}
}
