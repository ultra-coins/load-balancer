package web

import (
	"context"
	"errors"
	"testing"

	"connectrpc.com/authn"
	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	adminv1 "github.com/appare45/load-balancer/gen/admin/v1"
	"github.com/appare45/load-balancer/internal/auth"
	"github.com/appare45/load-balancer/internal/target"
	"github.com/appare45/load-balancer/internal/user"
)

type fakeTargets struct {
	userID  user.ID
	name    string
	targets []target.Target
	err     error
}

func (f *fakeTargets) CreateGroup(userID user.ID, name string, targets []target.Target) (*target.Group, []target.Target, error) {
	f.userID, f.name, f.targets = userID, name, targets
	if f.err != nil {
		return nil, nil, f.err
	}
	for i := range targets {
		targets[i].ID = target.ID("t")
	}
	return &target.Group{ID: "g", Name: name}, targets, nil
}

func TestCreateTargetGroup(t *testing.T) {
	ctx := authn.SetInfo(context.Background(), &auth.Principal{UserID: "user-1"})
	req := connect.NewRequest(&adminv1.CreateTargetGroupRequest{
		Name:    "web",
		Targets: []*adminv1.TargetAddress{{Ip: "10.0.0.1", Port: 8080}},
	})

	t.Run("stores the group and its targets for the signed-in user and answers them", func(t *testing.T) {
		repo := &fakeTargets{}

		res, err := targetService{targets: repo}.CreateTargetGroup(ctx, req)

		require.NoError(t, err)
		assert.Equal(t, user.ID("user-1"), repo.userID)
		assert.Equal(t, "web", repo.name)
		assert.Equal(t, "g", res.Msg.TargetGroup.Id)
		require.Len(t, res.Msg.TargetGroup.Targets, 1)
		assert.Equal(t, "10.0.0.1", res.Msg.TargetGroup.Targets[0].Ip)
		assert.Equal(t, int32(8080), res.Msg.TargetGroup.Targets[0].Port)
	})

	for name, tt := range map[string]struct {
		err  error
		code connect.Code
	}{
		"an invalid name is invalid argument":    {target.ErrInvalidName, connect.CodeInvalidArgument},
		"an invalid address is invalid argument": {target.ErrInvalidAddress, connect.CodeInvalidArgument},
		"a name already used is already exists":  {target.ErrDuplicateName, connect.CodeAlreadyExists},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := targetService{targets: &fakeTargets{err: tt.err}}.CreateTargetGroup(ctx, req)

			assert.Equal(t, tt.code, connect.CodeOf(err))
		})
	}

	t.Run("another error is left for hideInternalErrors", func(t *testing.T) {
		_, err := targetService{targets: &fakeTargets{err: errors.New("db is down")}}.CreateTargetGroup(ctx, req)

		_, isConnect := errors.AsType[*connect.Error](err)
		assert.False(t, isConnect)
	})
}
