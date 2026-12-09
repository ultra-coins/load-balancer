package web

import (
	"context"
	"errors"

	"connectrpc.com/connect/v2"
	adminv1 "github.com/ultra-coins/load-balancer/gen/admin/v1"
	"github.com/ultra-coins/load-balancer/servers/internal/auth"
	"github.com/ultra-coins/load-balancer/servers/internal/domain"
	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

// domainService implements adminv1connect.DomainServiceHandler behind RequireSignIn.
type domainService struct {
	domains domain.Repository
}

// CreateDomain creates the domain of the signed-in user.
func (s domainService) CreateDomain(ctx context.Context, req *adminv1.CreateDomainRequest) (*adminv1.CreateDomainResponse, error) {
	name := req.Name
	if err := domain.ValidateName(name); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err.Error()).WithCause(err)
	}

	d, err := s.domains.Create(auth.FromContext(ctx).UserID, name)
	switch {
	case errors.Is(err, user.ErrNotFound):
		return nil, connect.NewError(connect.CodeUnauthenticated, "not signed in")
	case err != nil:
		return nil, err
	}
	return &adminv1.CreateDomainResponse{Domain: &adminv1.Domain{Id: string(d.ID), Name: d.Name}}, nil
}
