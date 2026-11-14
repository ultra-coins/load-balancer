// Package auth runs the OpenID Connect authorization code flow against dex.
package auth

import (
	"context"
	"fmt"
	"net/http"
	"strings"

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
func New(ctx context.Context, c conf.OIDCConf, sessions *session.Manager) (*Handler, error) {
	provider, err := oidc.NewProvider(ctx, c.Issuer)
	if err != nil {
		return nil, fmt.Errorf("discovering provider: %w", err)
	}
	return &Handler{
		sessions: sessions,
		oauth2: oauth2.Config{
			ClientID:     c.ClientID,
			ClientSecret: c.ClientSecret,
			RedirectURL:  c.RedirectURL,
			Endpoint:     provider.Endpoint(),
			Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
		},
		verifier: provider.Verifier(&oidc.Config{ClientID: c.ClientID}),
		secure:   strings.HasPrefix(c.RedirectURL, "https://"),
	}, nil
}

// Session returns the signed-in session for r, or nil if there is none.
func (h *Handler) Session(w http.ResponseWriter, r *http.Request) (*session.Session, error) {
	sess, err := h.sessions.FromRequest(w, r, h.secure)
	if err != nil {
		return nil, err
	}
	if !sess.SignedIn() {
		return nil, nil
	}
	return sess, nil
}
