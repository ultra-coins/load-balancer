package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"connectrpc.com/authn"
	"connectrpc.com/connect"
	"github.com/ultra-coins/load-balancer/servers/internal/session"
	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

// Principal is the signed-in user as seen by handlers behind RequireSignIn.
type Principal struct {
	UserID user.ID
	// SessionID and Scheme are the session the request came with.
	SessionID string
	Scheme    session.Scheme
}

func principalOf(s *session.Session) *Principal {
	return &Principal{UserID: s.UserID, SessionID: s.ID, Scheme: s.Scheme}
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
	if raw, ok := authn.BearerToken(r); ok {
		return h.authenticateBearer(r, raw)
	}
	sess, err := h.findCookieSession(r)
	if err != nil {
		return nil, internalError(r, fmt.Errorf("loading session: %w", err))
	}
	if sess == nil || !sess.SignedIn() {
		return nil, unauthenticated(challengeBearer, "not signed in")
	}
	if err := h.touch(r, sess); err != nil {
		return nil, internalError(r, fmt.Errorf("extending session: %w", err))
	}
	return principalOf(sess), nil
}

// WWW-Authenticate challenges of a 401 (RFC 6750 §3).
const (
	challengeBearer       = "Bearer"
	challengeInvalidToken = `Bearer error="invalid_token"`
)

// unauthenticated returns the error that answers 401, with the challenge that
// tells the client to send a bearer token.
func unauthenticated(challenge, format string, args ...any) error {
	err := authn.Errorf(format, args...)
	err.Meta().Set("WWW-Authenticate", challenge)
	return err
}

// authenticateBearer returns the Principal of the signed-in API session that
// token names, which it extends.
func (h *Handler) authenticateBearer(r *http.Request, token string) (any, error) {
	sess, err := h.sessions.Find(token, session.SchemeBearer)
	if errors.Is(err, session.ErrNotFound) {
		return nil, unauthenticated(challengeInvalidToken, "invalid token")
	}
	if err != nil {
		return nil, internalError(r, fmt.Errorf("loading session: %w", err))
	}
	if !sess.SignedIn() {
		return nil, unauthenticated(challengeInvalidToken, "invalid token")
	}
	if err := h.touch(r, sess); err != nil {
		return nil, internalError(r, fmt.Errorf("extending session: %w", err))
	}
	return principalOf(sess), nil
}

// internalError logs err and returns an internal error that does not tell the
// client its cause.
func internalError(r *http.Request, err error) error {
	slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	return connect.NewError(connect.CodeInternal, errors.New("internal error"))
}

// refreshCookieOnSuccess sends the session cookie again for a full TTL, for
// requests a cookie session authenticated.
func (h *Handler) refreshCookieOnSuccess(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if FromContext(r.Context()).Scheme == session.SchemeCookie {
			h.refreshCookie(w, r)
		}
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
