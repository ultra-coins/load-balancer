package web

import (
	"context"
	"errors"

	"connectrpc.com/connect/v2"
	adminv1 "github.com/appare45/load-balancer/gen/admin/v1"
	"github.com/appare45/load-balancer/internal/auth"
	"github.com/appare45/load-balancer/internal/auth/identity"
)

// cliLoginService implements adminv1connect.CLILoginServiceHandler. It needs no
// sign-in.
type cliLoginService struct {
	auth *auth.Handler
}

// CreateCLISession trades an ID token for a CLI session.
func (s cliLoginService) CreateCLISession(ctx context.Context, req *adminv1.CreateCLISessionRequest) (*adminv1.CreateCLISessionResponse, error) {
	token, ttl, err := s.auth.StartCLISession(ctx, req.IdToken)
	if rej, ok := errors.AsType[identity.Rejection](err); ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, string(rej))
	}
	if err != nil {
		return nil, err
	}
	return &adminv1.CreateCLISessionResponse{Token: token, ExpiresIn: int64(ttl.Seconds())}, nil
}

// cliSessionService implements adminv1connect.CLISessionServiceHandler behind
// RequireSignIn.
type cliSessionService struct {
	auth *auth.Handler
}

// DeleteCLISession ends the CLI session of the request.
func (s cliSessionService) DeleteCLISession(ctx context.Context, _ *adminv1.DeleteCLISessionRequest) (*adminv1.DeleteCLISessionResponse, error) {
	err := s.auth.EndCLISession(ctx)
	if errors.Is(err, auth.ErrNotCLISession) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, err.Error())
	}
	if err != nil {
		return nil, err
	}
	return &adminv1.DeleteCLISessionResponse{}, nil
}
