package lbctl

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequireHTTPS(t *testing.T) {
	assert.NoError(t, RequireHTTPS("https://admin.example.com"))
	for _, u := range []string{"http://admin.example.com", "admin.example.com", "https://", ""} {
		assert.Error(t, RequireHTTPS(u), u)
	}
}

// adminServer answers /cli/token and /cli/logout like admin does, and records
// the bearer tokens it was sent.
func adminServer(t *testing.T, status int, body string) (url string, bearers *[]string) {
	t.Helper()
	bearers = &[]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*bearers = append(*bearers, r.Header.Get("Authorization"))
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv.URL, bearers
}

func TestExchange(t *testing.T) {
	t.Run("keeps the token admin issued for the ID token", func(t *testing.T) {
		url, bearers := adminServer(t, http.StatusOK, `{"token":"cli-token","expires_in":60}`)

		creds, err := exchange(context.Background(), url, "id-token")

		require.NoError(t, err)
		assert.Equal(t, &Credentials{Server: url, Token: "cli-token"}, creds)
		assert.Equal(t, []string{"Bearer id-token"}, *bearers)
	})

	t.Run("an answer without a token is an error", func(t *testing.T) {
		for name, tt := range map[string]struct {
			status int
			body   string
		}{
			"rejected": {http.StatusUnauthorized, ""},
			"no token": {http.StatusOK, `{}`},
		} {
			t.Run(name, func(t *testing.T) {
				url, _ := adminServer(t, tt.status, tt.body)

				_, err := exchange(context.Background(), url, "id-token")

				assert.Error(t, err)
			})
		}
	})
}

func TestRevoke(t *testing.T) {
	t.Run("sends the CLI token", func(t *testing.T) {
		url, bearers := adminServer(t, http.StatusNoContent, "")

		err := (&Credentials{Server: url, Token: "cli-token"}).Revoke(context.Background())

		require.NoError(t, err)
		assert.Equal(t, []string{"Bearer cli-token"}, *bearers)
	})

	t.Run("a refusal is an error", func(t *testing.T) {
		url, _ := adminServer(t, http.StatusInternalServerError, "")

		assert.Error(t, (&Credentials{Server: url, Token: "cli-token"}).Revoke(context.Background()))
	})
}
