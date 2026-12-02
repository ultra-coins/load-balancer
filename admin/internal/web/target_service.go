package web

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	adminv1 "github.com/appare45/load-balancer/gen/admin/v1"
	"github.com/appare45/load-balancer/internal/auth"
	"github.com/appare45/load-balancer/internal/target"
)

// targetService implements adminv1connect.TargetServiceHandler behind RequireSignIn.
type targetService struct {
	targets target.Repository
}

// CreateTargetGroup creates a target group of the signed-in user with its targets.
func (s targetService) CreateTargetGroup(ctx context.Context, req *connect.Request[adminv1.CreateTargetGroupRequest]) (*connect.Response[adminv1.CreateTargetGroupResponse], error) {
	m := req.Msg
	targets := make([]target.Target, len(m.Targets))
	for i, a := range m.Targets {
		targets[i] = target.Target{IP: a.Ip, Port: int(a.Port)}
	}
	g, created, err := s.targets.CreateGroup(auth.FromContext(ctx).UserID, m.Name, targets)
	switch {
	case errors.Is(err, target.ErrInvalidName), errors.Is(err, target.ErrInvalidAddress):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, target.ErrDuplicateName):
		return nil, connect.NewError(connect.CodeAlreadyExists, err)
	case err != nil:
		return nil, err
	}
	res := &adminv1.TargetGroup{Id: string(g.ID), Name: g.Name}
	for _, t := range created {
		res.Targets = append(res.Targets, &adminv1.Target{Id: string(t.ID), Ip: t.IP, Port: int32(t.Port)})
	}
	return connect.NewResponse(&adminv1.CreateTargetGroupResponse{TargetGroup: res}), nil
}
