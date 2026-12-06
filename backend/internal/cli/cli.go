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

	"github.com/appare45/load-balancer/internal/apiclient"
)

// Login runs the device authorization grant against issuer and exchanges the
// ID token it yields at server for an API session. It tells the user where to
// enter the code on out, and returns once they have approved it.
func Login(ctx context.Context, out io.Writer, server, issuer, clientID string) (*Credentials, error) {
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, fmt.Errorf("discovering provider: %w", err)
	}
	cfg := oauth2.Config{
		ClientID: clientID,
		Endpoint: provider.Endpoint(),
		Scopes:   []string{oidc.ScopeOpenID, oidc.ScopeEmail},
	}
	if cfg.Endpoint.DeviceAuthURL == "" {
		return nil, errors.New("the provider does not support the device authorization grant")
	}

	auth, err := cfg.DeviceAuth(ctx)
	if err != nil {
		return nil, fmt.Errorf("requesting device code: %w", err)
	}
	fmt.Fprintf(out, "Open %s and enter the code: %s\n", auth.VerificationURI, auth.UserCode)
	if auth.VerificationURIComplete != "" {
		fmt.Fprintf(out, "Or open %s directly.\n", auth.VerificationURIComplete)
	}

	tok, err := cfg.DeviceAccessToken(ctx, auth)
	if err != nil {
		return nil, fmt.Errorf("waiting for approval: %w", err)
	}
	idToken, _ := tok.Extra("id_token").(string)
	if idToken == "" {
		return nil, errors.New("no id_token in token response")
	}
	token, err := apiclient.CreateSession(ctx, server, idToken)
	if err != nil {
		return nil, err
	}
	return &Credentials{Server: server, Token: token}, nil
}
