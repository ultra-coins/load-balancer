package client

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func prefixes(t *testing.T, ss ...string) []netip.Prefix {
	t.Helper()
	var ps []netip.Prefix
	for _, s := range ss {
		ps = append(ps, netip.MustParsePrefix(s))
	}
	return ps
}

func TestMiddlewareFindsTheClientAddress(t *testing.T) {
	proxies := []string{"10.0.0.0/8"}
	tests := []struct {
		name    string
		proxies []string
		header  string
		peer    string
		sent    map[string]string
		want    string
	}{
		{"no proxies uses the connection", nil, "X-Forwarded-For", "192.0.2.1:5555",
			map[string]string{"X-Forwarded-For": "203.0.113.9"}, "192.0.2.1"},
		{"chain from a trusted proxy", proxies, "X-Forwarded-For", "10.0.0.5:5555",
			map[string]string{"X-Forwarded-For": "203.0.113.9"}, "203.0.113.9"},
		{"client-supplied entries left of the proxies are not believed", proxies, "X-Forwarded-For", "10.0.0.5:5555",
			map[string]string{"X-Forwarded-For": "198.51.100.7, 203.0.113.9, 10.0.0.4"}, "203.0.113.9"},
		{"header from an untrusted peer is ignored", proxies, "X-Forwarded-For", "192.0.2.1:5555",
			map[string]string{"X-Forwarded-For": "203.0.113.9"}, "192.0.2.1"},
		{"single-address header from a trusted proxy", proxies, "X-Real-IP", "10.0.0.5:5555",
			map[string]string{"X-Real-IP": "203.0.113.9"}, "203.0.113.9"},
		{"single-address header from an untrusted peer is ignored", proxies, "X-Real-IP", "192.0.2.1:5555",
			map[string]string{"X-Real-IP": "203.0.113.9"}, "192.0.2.1"},
		{"ipv6", proxies, "X-Forwarded-For", "10.0.0.5:5555",
			map[string]string{"X-Forwarded-For": "2001:db8::1"}, "2001:db8::1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = tt.peer
			for k, v := range tt.sent {
				r.Header.Set(k, v)
			}
			var got string
			Middleware(prefixes(t, tt.proxies...), tt.header)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				got = From(r).IP
			})).ServeHTTP(httptest.NewRecorder(), r)
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFromWithoutMiddlewareIsReadFromTheConnection(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "192.0.2.1:5555"
	r.Header.Set("X-Forwarded-For", "203.0.113.9")
	r.Header.Set("User-Agent", "Browser/1")
	if got, want := From(r), (Client{IP: "192.0.2.1", UserAgent: "Browser/1"}); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestUserAgentIsBounded(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("User-Agent", strings.Repeat("a", 1000))
	if got := len(From(r).UserAgent); got != maxUserAgent {
		t.Fatalf("kept %d bytes, want %d", got, maxUserAgent)
	}
}
