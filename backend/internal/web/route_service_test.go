package web

import (
	"context"
	"errors"
	"strings"
	"testing"

	"connectrpc.com/authn"
	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	adminv1 "github.com/appare45/load-balancer/gen/admin/v1"
	"github.com/appare45/load-balancer/internal/auth"
	"github.com/appare45/load-balancer/internal/domain"
	"github.com/appare45/load-balancer/internal/route"
	"github.com/appare45/load-balancer/internal/target"
	"github.com/appare45/load-balancer/internal/user"
)

const (
	domainID = "11111111-1111-1111-1111-111111111111"
	groupID  = "22222222-2222-2222-2222-222222222222"
)

type fakeRoutes struct {
	called   bool
	userID   user.ID
	domainID domain.ID
	groupID  target.GroupID
	err      error
}

func (f *fakeRoutes) Create(userID user.ID, domainID domain.ID, groupID target.GroupID) (*route.Route, error) {
	f.called = true
	f.userID, f.domainID, f.groupID = userID, domainID, groupID
	if f.err != nil {
		return nil, f.err
	}
	return &route.Route{ID: "r", DomainID: domainID, TargetGroupID: groupID}, nil
}

func TestCreateRoute(t *testing.T) {
	ctx := authn.SetInfo(context.Background(), &auth.Principal{UserID: "user-1"})
	req := connect.NewRequest(&adminv1.CreateRouteRequest{DomainId: domainID, TargetGroupId: groupID})

	t.Run("stores the route for the signed-in user and answers it", func(t *testing.T) {
		repo := &fakeRoutes{}

		res, err := routeService{routes: repo}.CreateRoute(ctx, req)

		require.NoError(t, err)
		assert.Equal(t, user.ID("user-1"), repo.userID)
		assert.Equal(t, domain.ID(domainID), repo.domainID)
		assert.Equal(t, target.GroupID(groupID), repo.groupID)
		assert.Equal(t, "r", res.Msg.Route.Id)
		assert.Equal(t, domainID, res.Msg.Route.DomainId)
		assert.Equal(t, groupID, res.Msg.Route.TargetGroupId)
	})

	t.Run("an id in another UUID notation is passed on in the canonical form", func(t *testing.T) {
		for _, notation := range []string{strings.ToUpper(domainID), "{" + domainID + "}", "urn:uuid:" + domainID} {
			repo := &fakeRoutes{}

			res, err := routeService{routes: repo}.CreateRoute(ctx, connect.NewRequest(&adminv1.CreateRouteRequest{
				DomainId:      notation,
				TargetGroupId: groupID,
			}))

			require.NoError(t, err)
			assert.Equal(t, domain.ID(domainID), repo.domainID)
			assert.Equal(t, domainID, res.Msg.Route.DomainId)
		}
	})

	t.Run("an id that is not a uuid is invalid argument and is not stored", func(t *testing.T) {
		for _, r := range []*adminv1.CreateRouteRequest{
			{DomainId: "x", TargetGroupId: groupID},
			{DomainId: domainID, TargetGroupId: "x"},
		} {
			repo := &fakeRoutes{}

			_, err := routeService{routes: repo}.CreateRoute(ctx, connect.NewRequest(r))

			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
			assert.False(t, repo.called)
		}
	})

	for name, tc := range map[string]struct {
		err  error
		code connect.Code
	}{
		"a missing domain is not found":       {route.ErrDomainNotFound, connect.CodeNotFound},
		"a missing target group is not found": {route.ErrGroupNotFound, connect.CodeNotFound},
		"a duplicate route is AlreadyExists":  {route.ErrDuplicate, connect.CodeAlreadyExists},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := routeService{routes: &fakeRoutes{err: tc.err}}.CreateRoute(ctx, req)

			assert.Equal(t, tc.code, connect.CodeOf(err))
		})
	}

	t.Run("another error is left for hideInternalErrors", func(t *testing.T) {
		_, err := routeService{routes: &fakeRoutes{err: errors.New("db is down")}}.CreateRoute(ctx, req)

		_, isConnect := errors.AsType[*connect.Error](err)
		assert.False(t, isConnect)
	})
}
