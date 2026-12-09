package web

import (
	"context"
	"errors"

	"connectrpc.com/connect/v2"
	adminv1 "github.com/ultra-coins/load-balancer/gen/admin/v1"
	"github.com/ultra-coins/load-balancer/servers/internal/auth"
	"github.com/ultra-coins/load-balancer/servers/internal/naming"
	"github.com/ultra-coins/load-balancer/servers/internal/target"
	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

// targetService implements adminv1connect.TargetServiceHandler behind RequireSignIn.
type targetService struct {
	targets target.Repository
}

// CreateTargetGroup creates a target group of the signed-in user with its
// targets. The name is stored without the whitespace around it.
func (s targetService) CreateTargetGroup(ctx context.Context, req *adminv1.CreateTargetGroupRequest) (*adminv1.CreateTargetGroupResponse, error) {
	m := req
	name := naming.Normalize(m.Name)
	targets := make([]target.Target, len(m.Targets))
	for i, a := range m.Targets {
		targets[i] = target.Target{IP: a.Ip, Port: int(a.Port)}
	}
	if err := target.ValidateGroup(name, targets); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	g, created, err := s.targets.CreateGroup(auth.FromContext(ctx).UserID, name, targets)
	switch {
	case errors.Is(err, target.ErrDuplicateName):
		return nil, connect.NewError(connect.CodeAlreadyExists, err.Error()).WithCause(err)
	case errors.Is(err, user.ErrNotFound):
		return nil, connect.NewError(connect.CodeUnauthenticated, "not signed in")
	case err != nil:
		return nil, err
	}
	res := &adminv1.TargetGroup{Id: string(g.ID), Name: g.Name}
	for _, t := range created {
		res.Targets = append(res.Targets, &adminv1.Target{Id: string(t.ID), Ip: t.IP, Port: int32(t.Port)})
	}
	return &adminv1.CreateTargetGroupResponse{TargetGroup: res}, nil
}
