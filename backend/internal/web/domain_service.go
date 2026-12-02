package web

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	adminv1 "github.com/appare45/load-balancer/gen/admin/v1"
	"github.com/appare45/load-balancer/internal/auth"
	"github.com/appare45/load-balancer/internal/domain"
	"github.com/appare45/load-balancer/internal/user"
)

// domainService implements adminv1connect.DomainServiceHandler behind RequireSignIn.
type domainService struct {
	domains domain.Repository
}

// CreateDomain creates the domain of the signed-in user.
func (s domainService) CreateDomain(ctx context.Context, req *connect.Request[adminv1.CreateDomainRequest]) (*connect.Response[adminv1.CreateDomainResponse], error) {
	name := req.Msg.Name
	if err := domain.ValidateName(name); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	d, err := s.domains.Create(auth.FromContext(ctx).UserID, name)
	switch {
	case errors.Is(err, user.ErrNotFound):
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("not signed in"))
	case err != nil:
		return nil, err
	}
	return connect.NewResponse(&adminv1.CreateDomainResponse{Domain: &adminv1.Domain{Id: string(d.ID), Name: d.Name}}), nil
}
