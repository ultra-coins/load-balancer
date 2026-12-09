package web

import (
	"context"
	"errors"
	"testing"

	"connectrpc.com/authn"
	"connectrpc.com/connect/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	adminv1 "github.com/ultra-coins/load-balancer/gen/admin/v1"
	"github.com/ultra-coins/load-balancer/servers/internal/auth"
	"github.com/ultra-coins/load-balancer/servers/internal/domain"
	"github.com/ultra-coins/load-balancer/servers/internal/user"
)

type fakeDomains struct {
	userID user.ID
	name   string
	err    error
}

func (f *fakeDomains) Create(userID user.ID, name string) (*domain.Domain, error) {
	f.userID, f.name = userID, name
	if f.err != nil {
		return nil, f.err
	}
	return &domain.Domain{ID: "d", Name: name}, nil
}

func TestCreateDomain(t *testing.T) {
	ctx := authn.SetInfo(context.Background(), &auth.Principal{UserID: "user-1"})
	req := &adminv1.CreateDomainRequest{Name: "web"}

	t.Run("stores the domain for the signed-in user and answers it", func(t *testing.T) {
		repo := &fakeDomains{}

		res, err := domainService{domains: repo}.CreateDomain(ctx, req)

		require.NoError(t, err)
		assert.Equal(t, user.ID("user-1"), repo.userID)
		assert.Equal(t, "web", repo.name)
		assert.Equal(t, "d", res.Domain.Id)
		assert.Equal(t, "web", res.Domain.Name)
	})

	t.Run("an invalid name is invalid argument and is not stored", func(t *testing.T) {
		repo := &fakeDomains{}

		_, err := domainService{domains: repo}.CreateDomain(ctx, &adminv1.CreateDomainRequest{Name: "Web"})

		assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
		assert.Empty(t, repo.name, "the repository is not called")
	})

	t.Run("a user that no longer exists is unauthenticated", func(t *testing.T) {
		_, err := domainService{domains: &fakeDomains{err: user.ErrNotFound}}.CreateDomain(ctx, req)

		assert.Equal(t, connect.CodeUnauthenticated, connect.CodeOf(err))
	})

	t.Run("another error is left for hideInternalErrors", func(t *testing.T) {
		_, err := domainService{domains: &fakeDomains{err: errors.New("db is down")}}.CreateDomain(ctx, req)

		_, isConnect := errors.AsType[*connect.Error](err)
		assert.False(t, isConnect)
	})
}
