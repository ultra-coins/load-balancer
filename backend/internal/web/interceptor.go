package web

import (
	"context"
	"errors"
	"log/slog"

	"connectrpc.com/connect/v2"
)

// hideInternalErrors logs the errors of a handler that are not *connect.Error,
// and answers them as internal without their cause.
func hideInternalErrors() connect.ServerInterceptor {
	return func(next connect.ServerFunc) connect.ServerFunc {
		return func(ctx context.Context, spec connect.Spec, stream connect.ServerStream) error {
			err := next(ctx, spec, stream)
			if err == nil {
				return nil
			}
			if _, ok := errors.AsType[*connect.Error](err); ok {
				return err
			}
			slog.ErrorContext(ctx, "rpc failed", "procedure", spec.Procedure, "err", err)
			return connect.NewError(connect.CodeInternal, "internal error")
		}
	}
}
