package web

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	adminv1 "github.com/appare45/load-balancer/gen/admin/v1"
	"github.com/appare45/load-balancer/internal/auth"
	"github.com/appare45/load-balancer/internal/user"
)

// userService implements adminv1connect.UserServiceHandler behind RequireSignIn.
type userService struct {
	auth *auth.Handler
}

// GetMe answers with the signed-in user.
func (s userService) GetMe(ctx context.Context, _ *connect.Request[adminv1.GetMeRequest]) (*connect.Response[adminv1.GetMeResponse], error) {
	u, err := s.auth.User(ctx)
	if errors.Is(err, user.ErrNotFound) {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("not signed in"))
	}
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("finding user: %w", err))
	}
	return connect.NewResponse(&adminv1.GetMeResponse{Id: u.ID, Email: u.Email}), nil
}
