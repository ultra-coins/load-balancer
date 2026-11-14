// Package auth runs the OpenID Connect authorization code flow against dex.
package auth

import (
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/session"
)

type Handler struct {
	sessions *session.Manager
	oauth2   oauth2.Config
	verifier *oidc.IDTokenVerifier
	secure   bool
}

// New discovers the provider and returns a handler for its login flow.
func New(ctx context.Context, c conf.Conf, sessions *session.Manager) (*Handler, error) {
	provider, err := oidc.NewProvider(ctx, c.OIDC.Issuer)
	if err != nil {
		return nil, fmt.Errorf("discovering provider: %w", err)
	}
	return &Handler{
		sessions: sessions,
		oauth2: oauth2.Config{
			ClientID:     c.OIDC.ClientID,
			ClientSecret: c.OIDC.ClientSecret,
			RedirectURL:  c.RedirectURL(),
			Endpoint:     provider.Endpoint(),
			Scopes:       []string{oidc.ScopeOpenID, oidc.ScopeProfile, oidc.ScopeEmail},
		},
		verifier: provider.Verifier(&oidc.Config{ClientID: c.OIDC.ClientID}),
		secure:   c.Secure(),
	}, nil
}
