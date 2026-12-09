package apiclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	adminv1 "github.com/ultra-coins/load-balancer/gen/admin/v1"
	"github.com/ultra-coins/load-balancer/gen/admin/v1/adminv1connect"
)

func TestRequireHTTPS(t *testing.T) {
	assert.NoError(t, RequireHTTPS("https://admin.example.com"))
	for _, u := range []string{"http://admin.example.com", "admin.example.com", "https://", ""} {
		assert.Error(t, RequireHTTPS(u), u)
	}
}

// fakeAdmin implements the API session services of admin, and records the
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

func (s loginService) CreateAPISession(context.Context, *adminv1.CreateAPISessionRequest) (*adminv1.CreateAPISessionResponse, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &adminv1.CreateAPISessionResponse{Token: s.token}, nil
}

type sessionService struct{ *fakeAdmin }

func (s sessionService) DeleteAPISession(context.Context, *adminv1.DeleteAPISessionRequest) (*adminv1.DeleteAPISessionResponse, error) {
	s.deleted++
	if s.err != nil {
		return nil, s.err
	}
	return &adminv1.DeleteAPISessionResponse{}, nil
}

// serveAdmin starts admin's API session services and returns their URL.
func serveAdmin(t *testing.T, f *fakeAdmin) string {
	t.Helper()
	server := connect.NewServer()
	adminv1connect.RegisterAPILoginServiceHandler(server, loginService{f})
	adminv1connect.RegisterAPISessionServiceHandler(server, sessionService{f})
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

func TestCreateSession(t *testing.T) {
	t.Run("returns the token admin issued for the ID token", func(t *testing.T) {
		f := &fakeAdmin{token: "api-token"}
		url := serveAdmin(t, f)

		token, err := CreateSession(context.Background(), url, "id-token")

		require.NoError(t, err)
		assert.Equal(t, "api-token", token)
		assert.Equal(t, []string{"HTTP/2.0 application/grpc"}, f.protos, "gRPC over HTTP/2 without TLS")
	})

	t.Run("a refusal is an error", func(t *testing.T) {
		f := &fakeAdmin{err: connect.NewError(connect.CodeUnauthenticated, "bad id_token")}
		url := serveAdmin(t, f)

		_, err := CreateSession(context.Background(), url, "id-token")

		assert.Error(t, err)
	})
}

func TestDeleteSession(t *testing.T) {
	t.Run("sends the token", func(t *testing.T) {
		f := &fakeAdmin{}
		url := serveAdmin(t, f)

		err := DeleteSession(context.Background(), url, "api-token")

		require.NoError(t, err)
		assert.Equal(t, []string{"Bearer api-token"}, f.bearers)
		assert.Equal(t, 1, f.deleted)
	})

	t.Run("a session that is already gone is ended", func(t *testing.T) {
		f := &fakeAdmin{err: connect.NewError(connect.CodeUnauthenticated, "invalid token")}
		url := serveAdmin(t, f)

		assert.NoError(t, DeleteSession(context.Background(), url, "api-token"))
	})

	t.Run("any other refusal is an error", func(t *testing.T) {
		f := &fakeAdmin{err: connect.NewError(connect.CodeInternal, "internal error")}
		url := serveAdmin(t, f)

		assert.Error(t, DeleteSession(context.Background(), url, "api-token"))
	})
}
