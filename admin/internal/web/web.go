package web

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/appare45/load-balancer/internal/auth"
	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func Run(c conf.Conf, a *auth.Handler) error {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello World!"))
	})
	r.Get("/login", httpx.Handle(a.Login))
	r.Get("/callback", httpx.Handle(a.Callback))
	r.Post("/logout", httpx.Handle(a.Logout))
	r.Get("/me", httpx.Handle(func(w http.ResponseWriter, r *http.Request) error {
		sess, err := a.Session(w, r)
		if err != nil {
			return fmt.Errorf("loading session: %w", err)
		}
		if sess == nil {
			return httpx.Errorf(http.StatusUnauthorized, "not signed in")
		}
		return json.NewEncoder(w).Encode(map[string]string{
			"sub":   sess.Subject,
			"name":  sess.Name,
			"email": sess.Email,
		})
	}))
	addr := fmt.Sprintf(":%d", c.Port)
	log.Printf("Starting server on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		return err
	}
	return nil
}
