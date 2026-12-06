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

// ErrNotCLISession is returned by EndCLISession for a request that is not
// authenticated by a CLI session.
var ErrNotCLISession = errors.New("not a CLI session")

type clientKey struct{}

// RecordClient keeps where each request came from in its context, for the
// methods here that take only a context.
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

// StartCLISession trades an ID token for a signed-in CLI session. It returns
// the session's bearer token and how long it is kept while idle. It returns an
// identity.Rejection for an ID token that is not acceptable.
func (h *Handler) StartCLISession(ctx context.Context, idToken string) (token string, ttl time.Duration, err error) {
	id, err := h.verify(ctx, idToken)
	if err != nil {
		return "", 0, err
	}
	userID, err := identity.UserID(h.users, id)
	if err != nil {
		return "", 0, err
	}
	token, err = h.sessions.IssueCLI(userID, clientFrom(ctx))
	if err != nil {
		return "", 0, fmt.Errorf("issuing CLI session: %w", err)
	}
	return token, h.sessions.CLITTL(), nil
}

// EndCLISession ends the session of a request behind RequireSignIn, which
// must be a CLI session.
func (h *Handler) EndCLISession(ctx context.Context) error {
	p := FromContext(ctx)
	if p.Session.Kind != session.KindCLI {
		return ErrNotCLISession
	}
	if err := h.sessions.SignOut(p.Session); err != nil {
		return fmt.Errorf("signing out: %w", err)
	}
	return nil
}
