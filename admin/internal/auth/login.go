package auth

import (
	"fmt"
	"net/http"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/appare45/load-balancer/internal/session"
)

// Login starts the authorization code flow.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) error {
	sess, err := h.sessions.FromRequest(w, r, h.secure)
	if err != nil {
		return fmt.Errorf("loading session: %w", err)
	}
	return h.startAuth(w, r, sess, r.FormValue("connector_id"))
}

// startAuth sends the browser to the provider. Each call gets its own state,
// nonce and PKCE verifier, kept against this browser's session: they are what
// ties the callback back to the request that started it, and reusing them
// across requests would leave nothing to check.
func (h *Handler) startAuth(w http.ResponseWriter, r *http.Request, sess *session.Session, connectorID string) error {
	pending, err := h.sessions.StartAuth(sess)
	if err != nil {
		return fmt.Errorf("starting authorization: %w", err)
	}

	opts := []oauth2.AuthCodeOption{
		oidc.Nonce(pending.Nonce),
		oauth2.S256ChallengeOption(pending.CodeVerifier),
	}
	if connectorID != "" {
		opts = append(opts, oauth2.SetAuthURLParam("connector_id", connectorID))
	}

	http.Redirect(w, r, h.oauth2.AuthCodeURL(pending.State, opts...), http.StatusSeeOther)
	return nil
}
