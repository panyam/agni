// Package connectcode turns a service's plain errors into Connect errors at the handler boundary.
// Services stay transport-neutral (CONSTRAINTS C13), and each Connect server brings its own table
// from error to code. internal/server and the datasheet's dsserver both use it (agni issue 2448).
package connectcode

import (
	"context"
	"errors"

	"connectrpc.com/connect"
)

// Interceptor codes each error a handler returns with code. An error that is already a Connect
// error, such as an Unimplemented handler's, passes through as it is. Pass it last among a
// handler's options: Connect runs a later interceptor inside an earlier one, so every other
// interceptor sees the coded error.
func Interceptor(code func(error) error) connect.HandlerOption {
	return connect.WithInterceptors(connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			resp, err := next(ctx, req)
			if err == nil {
				return resp, nil
			}
			if ce := new(connect.Error); errors.As(err, &ce) {
				return resp, err
			}
			return resp, code(err)
		}
	}))
}
