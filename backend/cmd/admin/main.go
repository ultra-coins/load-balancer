package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/appare45/load-balancer/internal/auth"
	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/db"
	"github.com/appare45/load-balancer/internal/session"
	"github.com/appare45/load-balancer/internal/store"
	"github.com/appare45/load-balancer/internal/web"
)

func main() {
	if err := run(); err != nil {
		slog.Error("admin stopped", "err", err)
		os.Exit(1)
	}
}

// run starts the admin server and returns when it stops.
func run() error {
	c, err := conf.NewConf()
	if err != nil {
		return err
	}

	conn, err := db.Open(c.DB.DSN)
	if err != nil {
		return err
	}
	st, err := store.New(conn)
	if err != nil {
		return err
	}
	sessions := session.NewManager(st.Sessions(), c.Session)
	a, err := auth.New(context.Background(), *c, sessions, st.Users())
	if err != nil {
		return err
	}

	return web.Run(*c, a, st.Targets(), st.Domains(), st.Routes())
}
