// Package cli is what lbctl does on its own: it signs in with the OAuth 2.0
// device authorization grant (RFC 8628) and keeps the resulting credentials.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// Login runs the device authorization grant against issuer and returns the ID
// token it yields. It tells the user where to enter the code on out, and
// returns once they have approved it.
func Login(ctx context.Context, out io.Writer, issuer, clientID string) (idToken string, err error) {
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return "", fmt.Errorf("discovering provider: %w", err)
	}
	cfg := oauth2.Config{
		ClientID: clientID,
		Endpoint: provider.Endpoint(),
		Scopes:   []string{oidc.ScopeOpenID, oidc.ScopeEmail},
	}
	if cfg.Endpoint.DeviceAuthURL == "" {
		return "", errors.New("the provider does not support the device authorization grant")
	}

	auth, err := cfg.DeviceAuth(ctx)
	if err != nil {
		return "", fmt.Errorf("requesting device code: %w", err)
	}
	fmt.Fprintf(out, "Open %s and enter the code: %s\n", auth.VerificationURI, auth.UserCode)
	if auth.VerificationURIComplete != "" {
		fmt.Fprintf(out, "Or open %s directly.\n", auth.VerificationURIComplete)
	}

	tok, err := cfg.DeviceAccessToken(ctx, auth)
	if err != nil {
		return "", fmt.Errorf("waiting for approval: %w", err)
	}
	idToken, _ = tok.Extra("id_token").(string)
	if idToken == "" {
		return "", errors.New("no id_token in token response")
	}
	return idToken, nil
}
