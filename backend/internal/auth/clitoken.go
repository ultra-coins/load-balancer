package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"connectrpc.com/authn"

	"github.com/appare45/load-balancer/internal/auth/identity"
	"github.com/appare45/load-balancer/internal/httpx"
	"github.com/appare45/load-balancer/internal/session"
)

// CLITokenResponse is what CLIToken answers.
type CLITokenResponse struct {
	// Token is the bearer token of the new CLI session.
	Token string `json:"token"`
	// ExpiresIn is how many seconds the session is kept while idle.
	ExpiresIn int `json:"expires_in"`
}

// CLIToken exchanges the ID token a CLI got from the provider, sent as a
// bearer token, for the bearer token of a new CLI session.
func (h *Handler) CLIToken(w http.ResponseWriter, r *http.Request) error {
	raw, ok := authn.BearerToken(r)
	if !ok {
		return httpx.Errorf(http.StatusUnauthorized, "no id_token")
	}
	id, err := h.verify(r.Context(), raw)
	if err != nil {
		return rejectionAs(http.StatusUnauthorized, err)
	}
	userID, err := identity.UserID(h.users, id)
	if err != nil {
		return rejectionAs(http.StatusUnauthorized, err)
	}

	token, err := h.sessions.IssueCLI(userID, clientOf(r))
	if err != nil {
		return fmt.Errorf("issuing CLI session: %w", err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	return json.NewEncoder(w).Encode(CLITokenResponse{Token: token, ExpiresIn: int(h.sessions.CLITTL().Seconds())})
}

// CLILogout ends the CLI session the bearer token names, if any.
func (h *Handler) CLILogout(w http.ResponseWriter, r *http.Request) error {
	if token, ok := authn.BearerToken(r); ok {
		sess, err := h.sessions.Find(token)
		if err != nil && !errors.Is(err, session.ErrNotFound) {
			return fmt.Errorf("loading session: %w", err)
		}
		if err == nil && sess.Kind == session.KindCLI {
			if err := h.sessions.SignOut(sess); err != nil {
				return fmt.Errorf("signing out: %w", err)
			}
		}
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
