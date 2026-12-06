package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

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

// authenticate returns the Principal of the bearer token of r, or else of its
// signed-in session, which it extends.
func (h *Handler) authenticate(ctx context.Context, r *http.Request) (any, error) {
	if raw, ok := bearerToken(r); ok {
		return h.authenticateBearer(ctx, r, raw)
	}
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

// bearerToken returns the token of an Authorization: Bearer header.
func bearerToken(r *http.Request) (string, bool) {
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	token = strings.TrimSpace(token)
	return token, ok && strings.EqualFold(scheme, "Bearer") && token != ""
}

// authenticateBearer returns the Principal of the CLI ID token raw.
func (h *Handler) authenticateBearer(ctx context.Context, r *http.Request, raw string) (any, error) {
	id, err := h.verify(ctx, raw)
	if err != nil {
		return nil, bearerError(r, err)
	}
	userID, err := h.userOf(id)
	if err != nil {
		return nil, bearerError(r, err)
	}
	return &Principal{UserID: userID}, nil
}

// bearerError answers a rejected token as unauthenticated and any other error
// as internal.
func bearerError(r *http.Request, err error) error {
	if rej, ok := errors.AsType[rejection](err); ok {
		return authn.Errorf("%s", string(rej))
	}
	return internalError(r, err)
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
