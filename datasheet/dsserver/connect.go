// Package dsserver serves the datasheet services over Connect, the transport agnids serves them
// over. connect-go generates the handler interfaces with simple=true, so each service is its own
// handler, and CodedErrors gives its errors their Connect codes (agni issue 2448). It is the datasheet
// module's counterpart of the engine's internal/server, whose error table it does not share (agni
// issue 744).
package dsserver

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	"github.com/panyam/agni/datasheet/dsservice"
	"github.com/panyam/agni/service"
)

// toConnectErr maps the datasheet service's errors to Connect codes. It covers only what this
// service returns: the engine's shared sentinels it reuses, and its own.
func toConnectErr(err error) error {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, dsservice.ErrConflict):
		return connect.NewError(connect.CodeAborted, err)
	case errors.Is(err, dsservice.ErrExtractNotEnabled):
		return connect.NewError(connect.CodeFailedPrecondition, fmt.Errorf("%w; start agnids serve with --pdf2doc", err))
	case errors.Is(err, dsservice.ErrNoCorpus):
		return connect.NewError(connect.CodeFailedPrecondition, fmt.Errorf("%w; start agnids serve with --corpus <dir>", err))
	case errors.Is(err, dsservice.ErrCorpusNotReady):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, service.ErrPermissionDenied):
		return connect.NewError(connect.CodePermissionDenied, err)
	case errors.Is(err, service.ErrUnavailable):
		return connect.NewError(connect.CodeUnavailable, err)
	case errors.Is(err, service.ErrInternal):
		return connect.NewError(connect.CodeInternal, err)
	default: // ErrInvalidPath, ErrInvalidArgument, and anything unclassified
		return connect.NewError(connect.CodeInvalidArgument, err)
	}
}

// CodedErrors maps a datasheet service's errors to Connect codes, with toConnectErr. Pass it last
// among a handler's options, so it runs inside every other interceptor. An error that is already a
// Connect error, such as an Unimplemented handler's, passes through as it is.
func CodedErrors() connect.HandlerOption {
	return connect.WithInterceptors(connect.UnaryInterceptorFunc(func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			resp, err := next(ctx, req)
			if err == nil {
				return resp, nil
			}
			if ce := new(connect.Error); errors.As(err, &ce) {
				return resp, err
			}
			return resp, toConnectErr(err)
		}
	}))
}
