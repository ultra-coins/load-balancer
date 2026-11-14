package auth

import (
	"fmt"
	"net/http"

	"golang.org/x/oauth2"

	"github.com/appare45/load-balancer/internal/httpx"
	"github.com/appare45/load-balancer/internal/session"
)

// Callback finishes an authorization this browser started.
func (h *Handler) Callback(w http.ResponseWriter, r *http.Request) error {
	sess, err := h.load(w, r)
	if err != nil {
		return fmt.Errorf("loading session: %w", err)
	}

	pending, ok, err := h.sessions.TakeAuth(sess, r.FormValue("state"))
	if err != nil {
		return fmt.Errorf("taking authorization: %w", err)
	}
	if !ok {
		// A state is good for one callback, so coming back to this URL — the
		// browser's Back button, a reload, a bookmark — finds nothing pending.
		if sess.SignedIn() {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return nil
		}
		return httpx.Errorf(http.StatusBadRequest, "no authorization in progress for this state")
	}

	if e := r.FormValue("error"); e != "" {
		return httpx.Errorf(http.StatusBadRequest, "authorization failed: %s: %s", e, r.FormValue("error_description"))
	}

	ctx := r.Context()

	token, err := h.oauth2.Exchange(ctx, r.FormValue("code"), oauth2.VerifierOption(pending.CodeVerifier))
	if err != nil {
		return httpx.Errorf(http.StatusBadRequest, "exchanging code: %v", err)
	}

	rawIDToken, _ := token.Extra("id_token").(string)
	if rawIDToken == "" {
		return httpx.Errorf(http.StatusBadRequest, "no id_token in token response")
	}
	idToken, err := h.verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return httpx.Errorf(http.StatusBadRequest, "verifying id_token: %v", err)
	}
	if idToken.Nonce != pending.Nonce {
		return httpx.Errorf(http.StatusBadRequest, "nonce does not match the request that started this login")
	}

	var claims struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return httpx.Errorf(http.StatusBadRequest, "reading claims: %v", err)
	}

	_, value, err := h.sessions.SignIn(sess, session.Claims{
		Subject: idToken.Subject,
		Name:    claims.Name,
		Email:   claims.Email,
	}, session.Tokens{
		ID:      rawIDToken,
		Access:  token.AccessToken,
		Refresh: token.RefreshToken,
		Expiry:  token.Expiry,
	})
	if err != nil {
		return fmt.Errorf("signing in: %w", err)
	}
	h.setCookie(w, value)

	http.Redirect(w, r, "/", http.StatusSeeOther)
	return nil
}
