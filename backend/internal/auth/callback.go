package auth

import (
	"fmt"
	"log/slog"
	"net/http"

	"golang.org/x/oauth2"

	"github.com/appare45/load-balancer/internal/httpx"
)

// Callback finishes an authorization this browser started.
func (h *Handler) Callback(w http.ResponseWriter, r *http.Request) error {
	sess, err := h.find(r)
	if err != nil {
		return fmt.Errorf("loading session: %w", err)
	}
	if sess == nil {
		return httpx.Errorf(http.StatusBadRequest, "no authorization in progress for this browser")
	}

	pending, ok, err := h.sessions.TakeAuth(sess, r.FormValue("state"))
	if err != nil {
		return fmt.Errorf("taking authorization: %w", err)
	}
	if !ok {
		// No authorization pending: a signed-in browser returns to /.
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
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return httpx.Errorf(http.StatusBadRequest, "reading claims: %v", err)
	}

	if claims.Email == "" {
		return httpx.Errorf(http.StatusBadRequest, "no email in id_token")
	}
	if !claims.EmailVerified {
		return httpx.Errorf(http.StatusBadRequest, "email in id_token is not verified")
	}
	userID, err := h.users.UpsertUser(idToken.Issuer, idToken.Subject, claims.Email)
	if err != nil {
		return fmt.Errorf("saving user: %w", err)
	}

	cl := clientOf(r)
	value, err := h.sessions.SignIn(sess, userID, cl)
	if err != nil {
		return fmt.Errorf("signing in: %w", err)
	}
	slog.Info("session signed in", "user", userID, "ip", cl.IP, "user_agent", cl.UserAgent)
	h.setCookie(w, value)

	http.Redirect(w, r, "/", http.StatusSeeOther)
	return nil
}
