// Package cli signs the CLI in with the OAuth 2.0 device authorization
// grant (RFC 8628) and keeps the resulting credentials on disk.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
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

// Credentials are what a login leaves on disk.
type Credentials struct {
	Server   string       `json:"server"`
	Issuer   string       `json:"issuer"`
	ClientID string       `json:"client_id"`
	Token    oauth2.Token `json:"token"`
	IDToken  string       `json:"id_token"`
}

// Login runs the device authorization grant against issuer. It tells the user
// where to enter the code on out, and returns once they have approved it.
func Login(ctx context.Context, out io.Writer, server, issuer, clientID string) (*Credentials, error) {
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, fmt.Errorf("discovering provider: %w", err)
	}
	cfg := oauth2Config(provider.Endpoint(), clientID)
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
	return newCredentials(server, issuer, clientID, tok)
}

// BearerToken returns the ID token to send to the server, refreshing the
// credentials first if it has expired. It saves refreshed credentials to path.
func (c *Credentials) BearerToken(ctx context.Context, path string) (string, error) {
	if c.Token.Valid() {
		return c.IDToken, nil
	}
	provider, err := oidc.NewProvider(ctx, c.Issuer)
	if err != nil {
		return "", fmt.Errorf("discovering provider: %w", err)
	}
	cfg := oauth2Config(provider.Endpoint(), c.ClientID)
	tok, err := cfg.TokenSource(ctx, &c.Token).Token()
	if err != nil {
		return "", fmt.Errorf("refreshing token (run `lbctl login` again): %w", err)
	}
	fresh, err := newCredentials(c.Server, c.Issuer, c.ClientID, tok)
	if err != nil {
		return "", err
	}
	*c = *fresh
	if err := c.Save(path); err != nil {
		return "", err
	}
	return c.IDToken, nil
}

func oauth2Config(endpoint oauth2.Endpoint, clientID string) oauth2.Config {
	return oauth2.Config{
		ClientID: clientID,
		Endpoint: endpoint,
		Scopes:   []string{oidc.ScopeOpenID, oidc.ScopeEmail, oidc.ScopeOfflineAccess},
	}
}

func newCredentials(server, issuer, clientID string, tok *oauth2.Token) (*Credentials, error) {
	rawIDToken, _ := tok.Extra("id_token").(string)
	if rawIDToken == "" {
		return nil, errors.New("no id_token in token response")
	}
	return &Credentials{Server: server, Issuer: issuer, ClientID: clientID, Token: *tok, IDToken: rawIDToken}, nil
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
