// Package identity verifies OpenID Connect ID tokens and maps what they say to
// users.
package identity

import (
	"context"
	"fmt"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"

	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

// Identity is what a verified ID token says about its holder.
type Identity struct {
	Issuer        string
	Subject       string
	Nonce         string
	IssuedAt      time.Time
	Email         string
	EmailVerified bool
}

// Verifier verifies a raw ID token. It returns a Rejection for a token that is
// not acceptable.
type Verifier func(ctx context.Context, raw string) (Identity, error)

// Rejection is why an ID token is not accepted, in words fit for the client.
type Rejection string

func (r Rejection) Error() string { return string(r) }

// NewVerifier returns the Verifier backed by v.
func NewVerifier(v *oidc.IDTokenVerifier) Verifier {
	return func(ctx context.Context, raw string) (Identity, error) {
		t, err := v.Verify(ctx, raw)
		if err != nil {
			return Identity{}, Rejection(fmt.Sprintf("verifying id_token: %v", err))
		}
		var claims struct {
			Email         string `json:"email"`
			EmailVerified bool   `json:"email_verified"`
		}
		if err := t.Claims(&claims); err != nil {
			return Identity{}, Rejection(fmt.Sprintf("reading claims: %v", err))
		}
		return Identity{
			Issuer:        t.Issuer,
			Subject:       t.Subject,
			Nonce:         t.Nonce,
			IssuedAt:      t.IssuedAt,
			Email:         claims.Email,
			EmailVerified: claims.EmailVerified,
		}, nil
	}
}

// UserID stores the person id names in users and returns their user id. It
// returns a Rejection for an identity without a verified email.
func UserID(users user.Repository, id Identity) (user.ID, error) {
	if id.Email == "" {
		return "", Rejection("no email in id_token")
	}
	if !id.EmailVerified {
		return "", Rejection("email in id_token is not verified")
	}
	userID, err := users.UpsertUser(id.Issuer, id.Subject, id.Email)
	if err != nil {
		return "", fmt.Errorf("saving user: %w", err)
	}
	return userID, nil
}
