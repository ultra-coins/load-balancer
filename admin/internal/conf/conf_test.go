package conf

import (
	"net/netip"
	"testing"
)

func setRequired(t *testing.T) {
	t.Helper()
	t.Setenv("DB_DSN", "x")
	t.Setenv("OIDC_ISSUER", "x")
	t.Setenv("OIDC_CLIENT_ID", "x")
	t.Setenv("OIDC_CLIENT_SECRET", "x")
	t.Setenv("PUBLIC_URL", "http://localhost:4000")
}

func TestPublicURL(t *testing.T) {
	tests := []struct {
		url          string
		wantSecure   bool
		wantRedirect string
	}{
		{"http://localhost:4000", false, "http://localhost:4000/callback"},
		{"https://admin.example.com", true, "https://admin.example.com/callback"},
		{"https://admin.example.com/", true, "https://admin.example.com/callback"},
		{"https://example.com/admin", true, "https://example.com/admin/callback"},
	}
	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			setRequired(t)
			t.Setenv("PUBLIC_URL", tt.url)

			c, err := NewConf()
			if err != nil {
				t.Fatal(err)
			}
			if c.Secure() != tt.wantSecure {
				t.Errorf("Secure() = %v, want %v", c.Secure(), tt.wantSecure)
			}
			if c.RedirectURL() != tt.wantRedirect {
				t.Errorf("RedirectURL() = %q, want %q", c.RedirectURL(), tt.wantRedirect)
			}
		})
	}
}

func TestPublicURLIsRequiredAndMustBeHTTP(t *testing.T) {
	for name, value := range map[string]string{
		"missing":       "",
		"no scheme":     "admin.example.com",
		"not http":      "ftp://admin.example.com",
		"no host":       "https://",
		"relative path": "/callback",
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

func TestProxyConf(t *testing.T) {
	setRequired(t)
	t.Setenv("TRUSTED_PROXIES", "10.0.0.0/8,192.168.0.0/16")
	c, err := NewConf()
	if err != nil {
		t.Fatal(err)
	}
	want := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("192.168.0.0/16")}
	if len(c.Proxy.TrustedProxies) != 2 || c.Proxy.TrustedProxies[0] != want[0] || c.Proxy.TrustedProxies[1] != want[1] {
		t.Fatalf("TrustedProxies = %v, want %v", c.Proxy.TrustedProxies, want)
	}
	if c.Proxy.ClientIPHeader != "X-Forwarded-For" {
		t.Fatalf("ClientIPHeader = %q, want the default", c.Proxy.ClientIPHeader)
	}
}

func TestProxyConfDefaultsToDirect(t *testing.T) {
	setRequired(t)
	c, err := NewConf()
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Proxy.TrustedProxies) != 0 {
		t.Fatalf("TrustedProxies = %v, want none", c.Proxy.TrustedProxies)
	}
}

func TestProxyConfRejectsABadRange(t *testing.T) {
	setRequired(t)
	t.Setenv("TRUSTED_PROXIES", "not-a-range")
	if _, err := NewConf(); err == nil {
		t.Fatal("want an error for a bad range")
	}
}
