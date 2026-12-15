// Package dsserver serves the datasheet services over Connect, the transport agnids serves them
// over. connect-go generates the handler interfaces with simple=true, so each service is its own
// handler, and CodedErrors gives its errors their Connect codes (agni issue 2448). It is the datasheet
// module's counterpart of the engine's internal/server, whose error table it does not share (agni
// issue 744).
package dsserver

import (
	"errors"
	"fmt"

	"connectrpc.com/connect"

	"github.com/panyam/agni/connectcode"
	"github.com/panyam/agni/datasheet/dsservice"
	"github.com/panyam/agni/service"
)

// toConnectErr maps the datasheet service's errors to Connect codes. It covers only what this
// service returns: the engine's shared sentinels it reuses, and its own.
func toConnectErr(err error) error {
	// A push naming parts the server lacks says which, so the client sends them (agni issue 2577).
	var missing *dsservice.MissingError
	if errors.As(err, &missing) {
		ce := connect.NewError(connect.CodeFailedPrecondition, err)
		if d, derr := connect.NewErrorDetail(missing.Detail()); derr == nil {
			ce.AddDetail(d)
		}
		return ce
	}
	switch {
	case errors.Is(err, service.ErrNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, dsservice.ErrConflict):
		return connect.NewError(connect.CodeAborted, err)
	case errors.Is(err, dsservice.ErrExtractNotEnabled):
		return connect.NewError(connect.CodeFailedPrecondition, fmt.Errorf("%w; start agnids serve with --pdf2doc", err))
	case errors.Is(err, dsservice.ErrNoCorpus):
		return connect.NewError(connect.CodeFailedPrecondition, fmt.Errorf("%w; start agnids serve with --corpus <dir>", err))
	case errors.Is(err, dsservice.ErrNoDatasheetStore):
		return connect.NewError(connect.CodeFailedPrecondition, fmt.Errorf("%w; start agnids serve with --store and --answers-store", err))
	case errors.Is(err, service.ErrFailedPrecondition):
		return connect.NewError(connect.CodeFailedPrecondition, err)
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
	return connectcode.Interceptor(toConnectErr)
}
