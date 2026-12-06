package auth

import (
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"

	"github.com/appare45/load-balancer/internal/user"
)

// identity is what a verified ID token says about its holder.
type identity struct {
	Issuer        string
	Subject       string
	Nonce         string
	Email         string
	EmailVerified bool
}

// verifyFunc verifies a raw ID token. It returns a rejection for a token that
// is not acceptable.
type verifyFunc func(ctx context.Context, raw string) (identity, error)

// rejection is why an ID token is not accepted, in words fit for the client.
type rejection string

func (r rejection) Error() string { return string(r) }

// verifyWith returns the verifyFunc backed by v.
func verifyWith(v *oidc.IDTokenVerifier) verifyFunc {
	return func(ctx context.Context, raw string) (identity, error) {
		t, err := v.Verify(ctx, raw)
		if err != nil {
			return identity{}, rejection(fmt.Sprintf("verifying id_token: %v", err))
		}
		var claims struct {
			Email         string `json:"email"`
			EmailVerified bool   `json:"email_verified"`
		}
		if err := t.Claims(&claims); err != nil {
			return identity{}, rejection(fmt.Sprintf("reading claims: %v", err))
		}
		return identity{
			Issuer:        t.Issuer,
			Subject:       t.Subject,
			Nonce:         t.Nonce,
			Email:         claims.Email,
			EmailVerified: claims.EmailVerified,
		}, nil
	}
}

// userOf stores the person id names and returns their user id. It returns a
// rejection for an identity without a verified email.
func (h *Handler) userOf(id identity) (user.ID, error) {
	if id.Email == "" {
		return "", rejection("no email in id_token")
	}
	if !id.EmailVerified {
		return "", rejection("email in id_token is not verified")
	}
	userID, err := h.users.UpsertUser(id.Issuer, id.Subject, id.Email)
	if err != nil {
		return "", fmt.Errorf("saving user: %w", err)
	}
	return userID, nil
}
