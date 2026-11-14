package auth

import (
	"context"
	"fmt"
	"net/http"

	"github.com/appare45/load-balancer/internal/httpx"
	"github.com/appare45/load-balancer/internal/session"
)

// Principal is who is signed in, as far as a handler behind RequireSignIn needs
// to know. It is not the session: the session's ID stays inside this package.
type Principal struct {
	Subject string
	Name    string
	Email   string
}

type sessionKey struct{}

// RequireSignIn answers 401 to a browser that is not signed in, and otherwise
// puts its Principal in the request's context for FromContext. It only looks
// for an existing session; it never makes one.
func (h *Handler) RequireSignIn(next http.Handler) http.Handler {
	return httpx.Handle(func(w http.ResponseWriter, r *http.Request) error {
		sess, err := h.find(r)
		if err != nil {
			return fmt.Errorf("loading session: %w", err)
		}
		if sess == nil || !sess.SignedIn() {
			return httpx.Errorf(http.StatusUnauthorized, "not signed in")
		}
		h.refreshCookie(w, r)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionKey{}, sess)))
		return nil
	})
}

// FromContext returns who is signed in. It must only be called behind
// RequireSignIn, which is what makes the result non-nil.
func FromContext(ctx context.Context) *Principal {
	s := sessionFrom(ctx)
	if s == nil {
		return nil
	}
	return &Principal{Subject: s.Subject, Name: s.Name, Email: s.Email}
}

func sessionFrom(ctx context.Context) *session.Session {
	s, _ := ctx.Value(sessionKey{}).(*session.Session)
	return s
}
