package web

import (
	"context"
	"errors"

	"connectrpc.com/connect/v2"
	adminv1 "github.com/ultra-coins/load-balancer/gen/admin/v1"
	"github.com/ultra-coins/load-balancer/servers/internal/auth"
	"github.com/ultra-coins/load-balancer/servers/internal/client"
)

// apiLoginService implements adminv1connect.APILoginServiceHandler. It needs no
// sign-in.
type apiLoginService struct {
	auth *auth.Handler
}

// CreateAPISession trades an ID token for an API session.
func (s apiLoginService) CreateAPISession(ctx context.Context, req *adminv1.CreateAPISessionRequest) (*adminv1.CreateAPISessionResponse, error) {
	token, err := s.auth.StartAPISession(ctx, req.IdToken, client.FromContext(ctx))
	if rej, ok := errors.AsType[auth.Rejection](err); ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, string(rej))
	}
	if err != nil {
		return nil, err
	}
	return &adminv1.CreateAPISessionResponse{Token: token}, nil
}

// apiSessionService implements adminv1connect.APISessionServiceHandler behind
// RequireSignIn.
type apiSessionService struct {
	auth *auth.Handler
}

// DeleteAPISession ends the API session of the request.
func (s apiSessionService) DeleteAPISession(ctx context.Context, _ *adminv1.DeleteAPISessionRequest) (*adminv1.DeleteAPISessionResponse, error) {
	err := s.auth.EndAPISession(ctx)
	if errors.Is(err, auth.ErrNotAPISession) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, err.Error())
	}
	if err != nil {
		return nil, err
	}
	return &adminv1.DeleteAPISessionResponse{}, nil
}
