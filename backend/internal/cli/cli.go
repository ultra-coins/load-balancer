// Package cli is the client side of the CLI: it signs the CLI in with the OAuth 2.0 device authorization
// grant (RFC 8628) and keeps the resulting credentials on disk.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	adminv1 "github.com/appare45/load-balancer/gen/admin/v1"
	"github.com/appare45/load-balancer/gen/admin/v1/adminv1connect"
)

// RequireHTTPS returns an error unless rawURL is an https URL. Tokens cross
// these URLs (RFC 8628 §3.1 requires TLS).
func RequireHTTPS(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("%q is not an https URL; pass --insecure to allow http", rawURL)
	}
	return nil
}

// ErrNotLoggedIn is returned when there are no stored credentials.
var ErrNotLoggedIn = errors.New("not logged in; run `lbctl login`")

// Credentials are what a login leaves on disk: the bearer token of the CLI
// session admin issued.
type Credentials struct {
	Server string `json:"server"`
	Token  string `json:"token"`
}

// Login runs the device authorization grant against issuer and exchanges the
// ID token it yields at server for a CLI session. It tells the user where to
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
	return exchange(ctx, server, idToken)
}

// exchange trades the ID token for a CLI session at server.
func exchange(ctx context.Context, server, idToken string) (*Credentials, error) {
	login := adminv1connect.NewCLILoginServiceClient(connect.NewClient(transport(&http.Client{Transport: h2Transport()}, server)))
	resp, err := login.CreateCLISession(ctx, &adminv1.CreateCLISessionRequest{IdToken: idToken})
	if err != nil {
		return nil, fmt.Errorf("exchanging id_token: %w", err)
	}
	return &Credentials{Server: server, Token: resp.Token}, nil
}

// Revoke ends the CLI session at the server.
func (c *Credentials) Revoke(ctx context.Context) error {
	sessions := adminv1connect.NewCLISessionServiceClient(connect.NewClient(c.Transport()))
	if _, err := sessions.DeleteCLISession(ctx, &adminv1.DeleteCLISessionRequest{}); err != nil {
		return fmt.Errorf("revoking the session: %w", err)
	}
	return nil
}

// Transport returns the gRPC transport to admin that sends the CLI session
// token as Authorization: Bearer.
func (c *Credentials) Transport() connect.Transport {
	base := &oauth2.Transport{
		Source: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: c.Token}),
		Base:   h2Transport(),
	}
	return transport(&http.Client{Transport: base}, c.Server)
}

// transport speaks gRPC to server over httpClient.
func transport(httpClient *http.Client, server string) connect.Transport {
	return connecthttp.NewTransport(httpClient, server, connecthttp.WithGRPC())
}

// h2Transport is HTTP/2 for https URLs and, as gRPC needs HTTP/2, for http URLs
// too, without TLS.
func h2Transport() *http.Transport {
	var p http.Protocols
	p.SetHTTP2(true)
	p.SetUnencryptedHTTP2(true)
	return &http.Transport{Protocols: &p}
}

// DefaultPath is where credentials are kept.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lbctl", "credentials.json"), nil
}

// Load reads the credentials at path, or returns ErrNotLoggedIn.
func Load(path string) (*Credentials, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotLoggedIn
	}
	if err != nil {
		return nil, err
	}
	var c Credentials
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return &c, nil
}

// Save writes the credentials to path, readable by the user only.
func (c *Credentials) Save(path string) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

// Remove deletes the credentials at path. Missing credentials are not an error.
func Remove(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
