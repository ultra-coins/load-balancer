package web

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/appare45/load-balancer/internal/auth"
	"github.com/appare45/load-balancer/internal/client"
	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/httpx"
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
		r.Get("/me", httpx.Handle(me))
	})
	addr := fmt.Sprintf(":%d", c.Port)
	log.Printf("Starting server on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		return err
	}
	return nil
}

func me(w http.ResponseWriter, r *http.Request) error {
	p := auth.FromContext(r.Context())
	return json.NewEncoder(w).Encode(map[string]string{
		"sub":   p.Subject,
		"name":  p.Name,
		"email": p.Email,
	})
}
