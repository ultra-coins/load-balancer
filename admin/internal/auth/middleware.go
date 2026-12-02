package auth

import (
	"context"
	"fmt"
	"net/http"

	"github.com/appare45/load-balancer/internal/httpx"
	"github.com/appare45/load-balancer/internal/session"
	"github.com/appare45/load-balancer/internal/user"
)

// Principal is the signed-in user as seen by handlers behind RequireSignIn.
type Principal struct {
	UserID user.ID
}

type sessionKey struct{}

// RequireSignIn answers 401 to browsers that are not signed in, and puts the
// Principal in the request's context for FromContext.
func (h *Handler) RequireSignIn(next http.Handler) http.Handler {
	return httpx.Handle(func(w http.ResponseWriter, r *http.Request) error {
		sess, err := h.find(r)
		if err != nil {
			return fmt.Errorf("loading session: %w", err)
		}
		if sess == nil || !sess.SignedIn() {
			return httpx.Errorf(http.StatusUnauthorized, "not signed in")
		}
		if err := h.keepAlive(w, r, sess); err != nil {
			return fmt.Errorf("keeping session alive: %w", err)
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionKey{}, sess)))
		return nil
	})
}

// FromContext returns the Principal that RequireSignIn stored in ctx.
func FromContext(ctx context.Context) *Principal {
	s := sessionFrom(ctx)
	if s == nil {
		return nil
	}
	return &Principal{UserID: s.UserID}
}

// User returns the signed-in user of a request behind RequireSignIn, or
// user.ErrNotFound if it has been deleted.
func (h *Handler) User(ctx context.Context) (*user.User, error) {
	return h.users.FindUser(FromContext(ctx).UserID)
}

func sessionFrom(ctx context.Context) *session.Session {
	s, _ := ctx.Value(sessionKey{}).(*session.Session)
	return s
}
