package client

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
