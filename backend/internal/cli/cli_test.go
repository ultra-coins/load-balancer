package cli

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	adminv1 "github.com/appare45/load-balancer/gen/admin/v1"
	"github.com/appare45/load-balancer/gen/admin/v1/adminv1connect"
)

func TestRequireHTTPS(t *testing.T) {
	assert.NoError(t, RequireHTTPS("https://admin.example.com"))
	for _, u := range []string{"http://admin.example.com", "admin.example.com", "https://", ""} {
		assert.Error(t, RequireHTTPS(u), u)
	}
}

// fakeAdmin implements the CLI session services of admin, and records the
// Authorization header of each call.
type fakeAdmin struct {
	token   string
	err     error
	bearers []string
	// protos is the HTTP version and content type of each request.
	protos  []string
	deleted int
}

type loginService struct{ *fakeAdmin }

func (s loginService) CreateCLISession(context.Context, *adminv1.CreateCLISessionRequest) (*adminv1.CreateCLISessionResponse, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &adminv1.CreateCLISessionResponse{Token: s.token, ExpiresIn: 60}, nil
}

type sessionService struct{ *fakeAdmin }

func (s sessionService) DeleteCLISession(context.Context, *adminv1.DeleteCLISessionRequest) (*adminv1.DeleteCLISessionResponse, error) {
	s.deleted++
	if s.err != nil {
		return nil, s.err
	}
	return &adminv1.DeleteCLISessionResponse{}, nil
}

// serveAdmin starts admin's CLI session services and returns their URL.
func serveAdmin(t *testing.T, f *fakeAdmin) string {
	t.Helper()
	server := connect.NewServer()
	adminv1connect.RegisterCLILoginServiceHandler(server, loginService{f})
	adminv1connect.RegisterCLISessionServiceHandler(server, sessionService{f})
	mux := http.NewServeMux()
	connecthttp.Mount(mux, server)
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a := r.Header.Get("Authorization"); a != "" {
			f.bearers = append(f.bearers, a)
		}
		f.protos = append(f.protos, r.Proto+" "+r.Header.Get("Content-Type"))
		mux.ServeHTTP(w, r)
	}))
	var p http.Protocols
	p.SetHTTP1(true)
	p.SetUnencryptedHTTP2(true)
	srv.Config.Protocols = &p
	srv.Start()
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestExchange(t *testing.T) {
	t.Run("keeps the token admin issued for the ID token", func(t *testing.T) {
		f := &fakeAdmin{token: "cli-token"}
		url := serveAdmin(t, f)

		creds, err := exchange(context.Background(), url, "id-token")

		require.NoError(t, err)
		assert.Equal(t, &Credentials{Server: url, Token: "cli-token"}, creds)
		assert.Equal(t, []string{"HTTP/2.0 application/grpc"}, f.protos, "gRPC over HTTP/2 without TLS")
	})

	t.Run("a refusal is an error", func(t *testing.T) {
		f := &fakeAdmin{err: connect.NewError(connect.CodeUnauthenticated, "bad id_token")}
		url := serveAdmin(t, f)

		_, err := exchange(context.Background(), url, "id-token")

		assert.Error(t, err)
	})
}

func TestRevoke(t *testing.T) {
	t.Run("sends the CLI token", func(t *testing.T) {
		f := &fakeAdmin{}
		url := serveAdmin(t, f)

		err := (&Credentials{Server: url, Token: "cli-token"}).Revoke(context.Background())

		require.NoError(t, err)
		assert.Equal(t, []string{"Bearer cli-token"}, f.bearers)
		assert.Equal(t, 1, f.deleted)
	})

	t.Run("a refusal is an error", func(t *testing.T) {
		f := &fakeAdmin{err: connect.NewError(connect.CodeUnauthenticated, "invalid token")}
		url := serveAdmin(t, f)

		assert.Error(t, (&Credentials{Server: url, Token: "cli-token"}).Revoke(context.Background()))
	})
}
