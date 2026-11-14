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
	sess, err := h.findOrCreate(w, r)
	if err != nil {
		return fmt.Errorf("loading session: %w", err)
	}
	return h.startAuth(w, r, sess)
}

// startAuth redirects the browser to the provider with a new state, nonce and
// PKCE challenge recorded against the session.
func (h *Handler) startAuth(w http.ResponseWriter, r *http.Request, sess *session.Session) error {
	pending, err := h.sessions.StartAuth(sess)
	if err != nil {
		return fmt.Errorf("starting authorization: %w", err)
	}

	opts := []oauth2.AuthCodeOption{
		oidc.Nonce(pending.Nonce),
		oauth2.S256ChallengeOption(pending.CodeVerifier),
	}

	http.Redirect(w, r, h.oauth2.AuthCodeURL(pending.State, opts...), http.StatusSeeOther)
	return nil
}
