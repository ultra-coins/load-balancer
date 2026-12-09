package auth

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"golang.org/x/oauth2"

	"github.com/ultra-coins/load-balancer/servers/internal/auth/identity"
	"github.com/ultra-coins/load-balancer/servers/internal/httpx"
)

// Callback finishes an authorization this browser started.
func (h *Handler) Callback(w http.ResponseWriter, r *http.Request) error {
	sess, err := h.findCookieSession(r)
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
	id, err := h.verify(ctx, rawIDToken)
	if err != nil {
		return rejectionAs(http.StatusBadRequest, err)
	}
	if id.Nonce != pending.Nonce {
		return httpx.Errorf(http.StatusBadRequest, "nonce does not match the request that started this login")
	}
	userID, err := identity.UserID(h.users, id)
	if err != nil {
		return rejectionAs(http.StatusBadRequest, err)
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

// rejectionAs answers an ID token rejection with status and passes any other
// error on.
func rejectionAs(status int, err error) error {
	if r, ok := errors.AsType[identity.Rejection](err); ok {
		return httpx.Errorf(status, "%s", string(r))
	}
	return err
}
