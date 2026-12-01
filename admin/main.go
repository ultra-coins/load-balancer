package main

import (
	"context"
	"log"

	"github.com/appare45/load-balancer/internal/auth"
	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/db"
	"github.com/appare45/load-balancer/internal/session"
	"github.com/appare45/load-balancer/internal/store"
	"github.com/appare45/load-balancer/internal/web"
)

func main() {
	c, err := conf.NewConf()
	if err != nil {
		log.Fatal(err)
	}

	conn, err := db.Open(c.DB.DSN)
	if err != nil {
		log.Fatal(err)
	}
	st, err := store.New(conn)
	if err != nil {
		log.Fatal(err)
	}
	sessions := session.NewManager(st.Sessions(), c.Session)
	a, err := auth.New(context.Background(), *c, sessions, st.Users())
	if err != nil {
		log.Fatal(err)
	}

	if err := web.Run(*c, a, st.Users()); err != nil {
		log.Fatal(err)
	}
}
