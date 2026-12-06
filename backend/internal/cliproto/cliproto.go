// Package cliproto is the HTTP contract between admin and lbctl for CLI
// sessions, shared by both sides.
package cliproto

// Endpoints of admin. Both take the bearer token that proves the request: the
// ID token for TokenPath, the CLI session token for LogoutPath.
const (
	// TokenPath exchanges an ID token for a CLI session (POST).
	TokenPath = "/cli/token"
	// LogoutPath ends a CLI session (POST).
	LogoutPath = "/cli/logout"
)

// TokenResponse is what TokenPath answers.
type TokenResponse struct {
	// Token is the bearer token of the new CLI session.
	Token string `json:"token"`
	// ExpiresIn is how many seconds the session is kept while idle.
	ExpiresIn int `json:"expires_in"`
}
