// Package client reads where a request came from: its address and its browser.
package client

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"strings"

	"connectrpc.com/connect/v2"
	"github.com/go-chi/chi/v5/middleware"
)

// maxUserAgent is the longest User-Agent kept.
const maxUserAgent = 256

// Client is the address and browser a request came from.
type Client struct {
	IP        string
	UserAgent string
}

// Middleware finds the client address of each request, for From. With no
// trustedProxies it is the address of the connection. Otherwise it is read from
// header, on connections from a trusted proxy: X-Forwarded-For as a chain from
// the right, skipping trusted proxies; any other header as a single address.
func Middleware(trustedProxies []netip.Prefix, header string) func(http.Handler) http.Handler {
	if len(trustedProxies) == 0 {
		return func(next http.Handler) http.Handler {
			return middleware.ClientIPFromRemoteAddr(next)
		}
	}
	prefixes := make([]string, len(trustedProxies))
	for i, p := range trustedProxies {
		prefixes[i] = p.String()
	}
	if http.CanonicalHeaderKey(header) == "X-Forwarded-For" {
		return middleware.ClientIPFromXFF(prefixes...)
	}
	return middleware.ClientIPFromHeader(header, prefixes...)
}

// From returns where r came from. The address is that of the connection when
// Middleware found none.
func From(r *http.Request) Client {
	ip := middleware.GetClientIP(r.Context())
	if ip == "" {
		ip = peer(r)
	}
	return newClient(ip, r.UserAgent())
}

// FromContext returns where the call ctx belongs to came from, in a Connect
// handler behind Middleware.
func FromContext(ctx context.Context) Client {
	var ua string
	if info, ok := connect.CallInfoForServerContext(ctx); ok {
		ua = info.RequestHeader().Get("User-Agent")
	}
	return newClient(middleware.GetClientIP(ctx), ua)
}

func newClient(ip, ua string) Client {
	if len(ua) > maxUserAgent {
		ua = ua[:maxUserAgent]
	}
	return Client{IP: ip, UserAgent: strings.ToValidUTF8(ua, "")}
}

func peer(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}
