// Package apiclient talks to admin as a client that is not a browser, such as
// the CLI: it gets an API session and sends its token over gRPC.
package apiclient

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"golang.org/x/oauth2"

	adminv1 "github.com/ultra-coins/load-balancer/gen/admin/v1"
	"github.com/ultra-coins/load-balancer/gen/admin/v1/adminv1connect"
)

// RequireHTTPS returns an error unless rawURL is an https URL.
func RequireHTTPS(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("%q is not an https URL", rawURL)
	}
	return nil
}

// CreateSession trades the ID token for an API session at server and returns
// its bearer token.
func CreateSession(ctx context.Context, server, idToken string) (token string, err error) {
	login := adminv1connect.NewAPILoginServiceClient(connect.NewClient(transport(&http.Client{Transport: h2Transport()}, server)))
	resp, err := login.CreateAPISession(ctx, &adminv1.CreateAPISessionRequest{IdToken: idToken})
	if err != nil {
		return "", fmt.Errorf("exchanging id_token: %w", err)
	}
	return resp.Token, nil
}

// DeleteSession ends the API session that token names at server. A session
// that is already gone is ended.
func DeleteSession(ctx context.Context, server, token string) error {
	sessions := adminv1connect.NewAPISessionServiceClient(connect.NewClient(NewTransport(server, token)))
	_, err := sessions.DeleteAPISession(ctx, &adminv1.DeleteAPISessionRequest{})
	if err != nil && connect.CodeOf(err) != connect.CodeUnauthenticated {
		return fmt.Errorf("revoking the session: %w", err)
	}
	return nil
}

// NewTransport returns the gRPC transport to server that sends token as
// Authorization: Bearer.
func NewTransport(server, token string) connect.Transport {
	base := &oauth2.Transport{
		Source: oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token}),
		Base:   h2Transport(),
	}
	return transport(&http.Client{Transport: base}, server)
}

// transport speaks gRPC to server over httpClient.
func transport(httpClient *http.Client, server string) connect.Transport {
	return connecthttp.NewTransport(httpClient, server, connecthttp.WithGRPC())
}

// h2Transport is the default transport speaking HTTP/2, with TLS for https
// URLs and without for http URLs.
func h2Transport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	var p http.Protocols
	p.SetHTTP2(true)
	p.SetUnencryptedHTTP2(true)
	t.Protocols = &p
	return t
}
