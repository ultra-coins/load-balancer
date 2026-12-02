package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"connectrpc.com/authn"
	"connectrpc.com/connect"
	"github.com/appare45/load-balancer/internal/user"
)

// Principal is the signed-in user as seen by handlers behind RequireSignIn.
type Principal struct {
	UserID user.ID
}

// RequireSignIn answers unauthenticated to browsers that are not signed in, and
// puts the Principal in the request's context for FromContext. It extends the
// session and refreshes its cookie for those that are.
func (h *Handler) RequireSignIn(next http.Handler) http.Handler {
	return authn.NewMiddleware(h.authenticate).Wrap(h.refreshCookieOnSuccess(next))
}

// authenticate returns the Principal of the signed-in session of r and extends
// the session.
func (h *Handler) authenticate(_ context.Context, r *http.Request) (any, error) {
	sess, err := h.find(r)
	if err != nil {
		return nil, internalError(r, fmt.Errorf("loading session: %w", err))
	}
	if sess == nil || !sess.SignedIn() {
		return nil, authn.Errorf("not signed in")
	}
	if err := h.touch(r, sess); err != nil {
		return nil, internalError(r, fmt.Errorf("extending session: %w", err))
	}
	return &Principal{UserID: sess.UserID}, nil
}

// internalError logs err and returns an internal error that does not tell the
// client its cause.
func internalError(r *http.Request, err error) error {
	slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	return connect.NewError(connect.CodeInternal, errors.New("internal error"))
}

// refreshCookieOnSuccess sends the session cookie again for a full TTL.
func (h *Handler) refreshCookieOnSuccess(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.refreshCookie(w, r)
		next.ServeHTTP(w, r)
	})
}

// FromContext returns the Principal that RequireSignIn stored in ctx.
func FromContext(ctx context.Context) *Principal {
	p, _ := authn.GetInfo(ctx).(*Principal)
	return p
}

// User returns the signed-in user of a request behind RequireSignIn, or
// user.ErrNotFound if it has been deleted.
func (h *Handler) User(ctx context.Context) (*user.User, error) {
	return h.users.FindUser(FromContext(ctx).UserID)
}
