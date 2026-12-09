package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ultra-coins/load-balancer/servers/internal/auth/identity"
	"github.com/ultra-coins/load-balancer/servers/internal/client"
	"github.com/ultra-coins/load-balancer/servers/internal/session"
)

// ErrNotAPISession is returned by EndAPISession for a request that is not
// authenticated by an API session.
var ErrNotAPISession = errors.New("not an API session")

// Rejection is why an ID token is not accepted, in words fit for the client.
type Rejection = identity.Rejection

// maxIDTokenAge is how old an ID token may be when it is traded for an API
// session.
const maxIDTokenAge = 5 * time.Minute

// StartAPISession trades an ID token for a signed-in API session used from c.
// It returns the session's bearer token, or a Rejection for an ID token that
// is not acceptable.
func (h *Handler) StartAPISession(ctx context.Context, idToken string, c client.Client) (token string, err error) {
	id, err := h.verify(ctx, idToken)
	if err != nil {
		return "", err
	}
	if time.Since(id.IssuedAt) > maxIDTokenAge {
		return "", Rejection("id_token is not recent; sign in again")
	}
	userID, err := identity.UserID(h.users, id)
	if err != nil {
		return "", err
	}
	token, err = h.sessions.IssueBearer(userID, session.Client{IP: c.IP, UserAgent: c.UserAgent})
	if err != nil {
		return "", fmt.Errorf("issuing API session: %w", err)
	}
	return token, nil
}

// EndAPISession ends the session of a request behind RequireSignIn, which
// must be an API session.
func (h *Handler) EndAPISession(ctx context.Context) error {
	p := FromContext(ctx)
	if p.Scheme != session.SchemeBearer {
		return ErrNotAPISession
	}
	if err := h.sessions.SignOut(p.SessionID); err != nil {
		return fmt.Errorf("signing out: %w", err)
	}
	return nil
}
