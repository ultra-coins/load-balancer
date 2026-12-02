package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/appare45/load-balancer/internal/auth"
	"github.com/appare45/load-balancer/internal/client"
	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/httpx"
	"github.com/appare45/load-balancer/internal/user"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func Run(c conf.Conf, a *auth.Handler) error {
	r := chi.NewRouter()
	r.Use(client.Middleware(c.Proxy.TrustedProxies, c.Proxy.ClientIPHeader))
	r.Use(middleware.Logger)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello World!"))
	})
	r.Get("/login", httpx.Handle(a.Login))
	r.Get("/callback", httpx.Handle(a.Callback))
	r.Post("/logout", httpx.Handle(a.Logout))

	r.Group(func(r chi.Router) {
		r.Use(a.RequireSignIn)
		r.Get("/me", httpx.Handle(me(a)))
	})
	addr := fmt.Sprintf(":%d", c.Port)
	log.Printf("Starting server on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		return err
	}
	return nil
}

// me answers with the signed-in user.
func me(a *auth.Handler) func(w http.ResponseWriter, r *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		u, err := a.User(r.Context())
		if errors.Is(err, user.ErrNotFound) {
			return httpx.Errorf(http.StatusUnauthorized, "not signed in")
		}
		if err != nil {
			return fmt.Errorf("finding user: %w", err)
		}
		return json.NewEncoder(w).Encode(map[string]string{
			"id":    string(u.ID),
			"email": u.Email,
		})
	}
}
