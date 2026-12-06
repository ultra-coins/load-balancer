package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/appare45/load-balancer/internal/auth/identity"
	"github.com/appare45/load-balancer/internal/session"
)

// ErrNotAPISession is returned by EndAPISession for a request that is not
// authenticated by an API session.
var ErrNotAPISession = errors.New("not an API session")

type clientKey struct{}

// RecordClient keeps where each request came from in its context.
func (h *Handler) RecordClient(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), clientKey{}, clientOf(r))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func clientFrom(ctx context.Context) session.Client {
	c, _ := ctx.Value(clientKey{}).(session.Client)
	return c
}

// StartAPISession trades an ID token for a signed-in API session. It returns
// the session's bearer token and how long it is kept while idle. It returns an
// identity.Rejection for an ID token that is not acceptable.
func (h *Handler) StartAPISession(ctx context.Context, idToken string) (token string, ttl time.Duration, err error) {
	id, err := h.verify(ctx, idToken)
	if err != nil {
		return "", 0, err
	}
	userID, err := identity.UserID(h.users, id)
	if err != nil {
		return "", 0, err
	}
	token, err = h.sessions.IssueBearer(userID, clientFrom(ctx))
	if err != nil {
		return "", 0, fmt.Errorf("issuing API session: %w", err)
	}
	return token, h.sessions.TTL(), nil
}

// EndAPISession ends the session of a request behind RequireSignIn, which
// must be an API session.
func (h *Handler) EndAPISession(ctx context.Context) error {
	p := FromContext(ctx)
	if p.Session.Scheme != session.SchemeBearer {
		return ErrNotAPISession
	}
	if err := h.sessions.SignOut(p.Session); err != nil {
		return fmt.Errorf("signing out: %w", err)
	}
	return nil
}
