package web

import (
	"context"
	"errors"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
)

func TestHideInternalErrors(t *testing.T) {
	call := func(err error) error {
		next := func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) { return nil, err }
		_, got := hideInternalErrors()(next)(t.Context(), connect.NewRequest(&struct{}{}))
		return got
	}

	t.Run("an error that is not a connect.Error becomes internal without its cause", func(t *testing.T) {
		got := call(errors.New("db is down"))

		assert.Equal(t, connect.CodeInternal, connect.CodeOf(got))
		assert.NotContains(t, got.Error(), "db is down")
	})

	t.Run("a connect.Error is answered as it is", func(t *testing.T) {
		want := connect.NewError(connect.CodeUnauthenticated, errors.New("not signed in"))

		assert.Same(t, want, call(want))
	})
}
