// Package auth runs the OpenID Connect authorization code flow against dex.
package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/appare45/load-balancer/internal/auth/identity"
	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/session"
	"github.com/appare45/load-balancer/internal/user"
)

// sessionManager is the part of session.Manager that Handler uses.
type sessionManager interface {
	Find(cookieValue string) (*session.Session, error)
	Touch(s *session.Session, c session.Client) (changed *session.Client, err error)
	Create(c session.Client) (*session.Session, string, error)
	SignIn(old *session.Session, userID user.ID, c session.Client) (cookieValue string, err error)
	SignOut(s *session.Session) error
	IssueCLI(userID user.ID, c session.Client) (token string, err error)
	CLITTL() time.Duration
	StartAuth(s *session.Session) (*session.PendingAuth, error)
	TakeAuth(s *session.Session, state string) (*session.PendingAuth, bool, error)
	TTL() time.Duration
}

type Handler struct {
	sessions sessionManager
	users    user.Repository
	oauth2   oauth2.Config
	// verify checks the ID tokens of browser logins and of CLI token requests.
	verify identity.Verifier
	secure bool
}

// New discovers the provider and returns a handler for its login flow.
func New(ctx context.Context, c conf.Conf, sessions *session.Manager, users user.Repository) (*Handler, error) {
	provider, err := oidc.NewProvider(ctx, c.OIDC.Issuer)
	if err != nil {
		return nil, fmt.Errorf("discovering provider: %w", err)
	}
	return &Handler{
		sessions: sessions,
		users:    users,
		oauth2: oauth2.Config{
			ClientID:    c.OIDC.ClientID,
			RedirectURL: c.RedirectURL(),
			Endpoint:    provider.Endpoint(),
			Scopes:      []string{oidc.ScopeOpenID, oidc.ScopeEmail},
		},
		verify: identity.NewVerifier(provider.Verifier(&oidc.Config{ClientID: c.OIDC.ClientID})),
		secure: c.Secure(),
	}, nil
}
