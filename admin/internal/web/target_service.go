package web

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	adminv1 "github.com/appare45/load-balancer/gen/admin/v1"
	"github.com/appare45/load-balancer/internal/auth"
	"github.com/appare45/load-balancer/internal/naming"
	"github.com/appare45/load-balancer/internal/target"
	"github.com/appare45/load-balancer/internal/user"
)

// targetService implements adminv1connect.TargetServiceHandler behind RequireSignIn.
type targetService struct {
	targets target.Repository
}

// CreateTargetGroup creates a target group of the signed-in user with its
// targets. The name is stored without the whitespace around it.
func (s targetService) CreateTargetGroup(ctx context.Context, req *connect.Request[adminv1.CreateTargetGroupRequest]) (*connect.Response[adminv1.CreateTargetGroupResponse], error) {
	m := req.Msg
	name := naming.Normalize(m.Name)
	targets := make([]target.Target, len(m.Targets))
	for i, a := range m.Targets {
		targets[i] = target.Target{IP: a.Ip, Port: int(a.Port)}
	}
	if err := target.ValidateGroup(name, targets); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	g, created, err := s.targets.CreateGroup(auth.FromContext(ctx).UserID, name, targets)
	switch {
	case errors.Is(err, target.ErrDuplicateName):
		return nil, connect.NewError(connect.CodeAlreadyExists, err)
	case errors.Is(err, user.ErrNotFound):
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("not signed in"))
	case err != nil:
		return nil, err
	}
	res := &adminv1.TargetGroup{Id: string(g.ID), Name: g.Name}
	for _, t := range created {
		res.Targets = append(res.Targets, &adminv1.Target{Id: string(t.ID), Ip: t.IP, Port: int32(t.Port)})
	}
	return connect.NewResponse(&adminv1.CreateTargetGroupResponse{TargetGroup: res}), nil
}
