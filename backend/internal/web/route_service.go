package web

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	adminv1 "github.com/appare45/load-balancer/gen/admin/v1"
	"github.com/appare45/load-balancer/internal/auth"
	"github.com/appare45/load-balancer/internal/domain"
	"github.com/appare45/load-balancer/internal/route"
	"github.com/appare45/load-balancer/internal/target"
	"github.com/google/uuid"
)

// routeService implements adminv1connect.RouteServiceHandler behind RequireSignIn.
type routeService struct {
	routes route.Repository
}

// CreateRoute connects a domain of the signed-in user to a target group of the
// same user.
func (s routeService) CreateRoute(ctx context.Context, req *connect.Request[adminv1.CreateRouteRequest]) (*connect.Response[adminv1.CreateRouteResponse], error) {
	m := req.Msg
	if _, err := uuid.Parse(m.DomainId); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid domain id"))
	}
	if _, err := uuid.Parse(m.TargetGroupId); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid target group id"))
	}

	r, err := s.routes.Create(auth.FromContext(ctx).UserID, domain.ID(m.DomainId), target.GroupID(m.TargetGroupId))
	switch {
	case errors.Is(err, route.ErrDomainNotFound), errors.Is(err, route.ErrGroupNotFound):
		return nil, connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, route.ErrDuplicate):
		return nil, connect.NewError(connect.CodeAlreadyExists, err)
	case err != nil:
		return nil, err
	}
	return connect.NewResponse(&adminv1.CreateRouteResponse{Route: &adminv1.Route{
		Id:            string(r.ID),
		DomainId:      string(r.DomainID),
		TargetGroupId: string(r.TargetGroupID),
	}}), nil
}
