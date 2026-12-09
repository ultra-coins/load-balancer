package web

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect/v2"
	adminv1 "github.com/ultra-coins/load-balancer/gen/admin/v1"
	"github.com/ultra-coins/load-balancer/servers/internal/auth"
	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

// userService implements adminv1connect.UserServiceHandler behind RequireSignIn.
type userService struct {
	auth *auth.Handler
}

// GetMe answers with the signed-in user.
func (s userService) GetMe(ctx context.Context, _ *adminv1.GetMeRequest) (*adminv1.GetMeResponse, error) {
	u, err := s.auth.User(ctx)
	if errors.Is(err, user.ErrNotFound) {
		return nil, connect.NewError(connect.CodeUnauthenticated, "not signed in")
	}
	if err != nil {
		return nil, fmt.Errorf("finding user: %w", err)
	}
	return &adminv1.GetMeResponse{Id: string(u.ID), Email: u.Email}, nil
}
