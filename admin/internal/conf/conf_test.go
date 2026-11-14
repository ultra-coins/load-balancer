package conf

import "testing"

func setRequired(t *testing.T) {
	t.Helper()
	t.Setenv("DB_DSN", "x")
	t.Setenv("OIDC_ISSUER", "x")
	t.Setenv("OIDC_CLIENT_ID", "x")
	t.Setenv("OIDC_CLIENT_SECRET", "x")
	t.Setenv("PUBLIC_URL", "http://localhost:4000")
}

func TestPublicURLMustBeHTTPWithAHost(t *testing.T) {
	for name, value := range map[string]string{
		"not http": "ftp://admin.example.com",
		"no host":  "https://",
	} {
		t.Run(name, func(t *testing.T) {
			setRequired(t)
			t.Setenv("PUBLIC_URL", value)

			if _, err := NewConf(); err == nil {
				t.Fatalf("PUBLIC_URL=%q was accepted", value)
			}
		})
	}
}
