package web

import (
	"context"
	"errors"
	"log/slog"

	"connectrpc.com/connect"
)

// hideInternalErrors logs the errors of a handler that are not *connect.Error,
// and answers them as internal without their cause.
func hideInternalErrors() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			res, err := next(ctx, req)
			if err == nil {
				return res, nil
			}
			if _, ok := errors.AsType[*connect.Error](err); ok {
				return nil, err
			}
			slog.ErrorContext(ctx, "rpc failed", "procedure", req.Spec().Procedure, "err", err)
			return nil, connect.NewError(connect.CodeInternal, errors.New("internal error"))
		}
	}
}
