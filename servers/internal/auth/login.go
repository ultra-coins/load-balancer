package auth

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/ultra-coins/load-balancer/servers/internal/session"
)

// Login starts the authorization code flow.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) error {
	sess, err := h.findOrCreate(w, r)
	if err != nil {
		return fmt.Errorf("loading session: %w", err)
	}
	err = h.startAuth(w, r, sess)
	if errors.Is(err, session.ErrNotFound) {
		// The session was deleted after it was found.
		if sess, err = h.create(w, r); err != nil {
			return fmt.Errorf("creating session: %w", err)
		}
		err = h.startAuth(w, r, sess)
	}
	return err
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
