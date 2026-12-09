package web

import (
	"context"
	"errors"

	"connectrpc.com/connect/v2"
	"github.com/google/uuid"
	adminv1 "github.com/ultra-coins/load-balancer/gen/admin/v1"
	"github.com/ultra-coins/load-balancer/servers/internal/auth"
	"github.com/ultra-coins/load-balancer/servers/internal/domain"
	"github.com/ultra-coins/load-balancer/servers/internal/route"
	"github.com/ultra-coins/load-balancer/servers/internal/target"
)

// routeService implements adminv1connect.RouteServiceHandler behind RequireSignIn.
type routeService struct {
	routes route.Repository
}

// CreateRoute connects a domain of the signed-in user to a target group of the
// same user. The ids are passed on in the canonical form of a UUID.
func (s routeService) CreateRoute(ctx context.Context, req *adminv1.CreateRouteRequest) (*adminv1.CreateRouteResponse, error) {
	m := req
	domainID, err := uuid.Parse(m.DomainId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, "invalid domain id")
	}
	groupID, err := uuid.Parse(m.TargetGroupId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, "invalid target group id")
	}

	r, err := s.routes.Create(auth.FromContext(ctx).UserID, domain.ID(domainID.String()), target.GroupID(groupID.String()))
	switch {
	case errors.Is(err, route.ErrNotFound):
		return nil, connect.NewError(connect.CodeNotFound, err.Error()).WithCause(err)
	case errors.Is(err, route.ErrDuplicate):
		return nil, connect.NewError(connect.CodeAlreadyExists, err.Error()).WithCause(err)
	case err != nil:
		return nil, err
	}
	return &adminv1.CreateRouteResponse{Route: &adminv1.Route{
		Id:            string(r.ID),
		DomainId:      string(r.DomainID),
		TargetGroupId: string(r.TargetGroupID),
	}}, nil
}
