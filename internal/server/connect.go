// Package server serves the transport-neutral service implementations over Connect (CONSTRAINTS
// C13). connect-go generates the handler interfaces with simple=true, so a handler method takes and
// returns the RPC's messages, as a service method does. Each service is therefore its own handler
// (agni issue 2448). This package adds what Connect needs on top: CodedErrors gives the service
// errors their Connect codes, and DesignView marks the board's content-keyed answers immutable. No
// business logic lives here, so another transport (grpc-gateway, a real gRPC server) would be a
// sibling package over the same service/ implementations.
package server

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	"github.com/panyam/agni/connectcode"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// toConnectErr maps the service tier's error sentinels to Connect codes, for every adapter.
func toConnectErr(err error) error { return ConnectError(err) }

// ConnectError converts a service error to its wire form. It maps the service tier's error
// sentinels to Connect codes and adds a query's syntax-error position as a detail. An unclassified
// error is treated as an invalid argument, the service tier's documented default (load/parse
// failures). The CLI writes a failed request through it under --format json, so a script reading
// the CLI and a client reading the API see one error shape.
func ConnectError(err error) *connect.Error {
	// When the host cannot answer from a snapshot, the error tells the client how to recover. The
	// client ingests the snapshot again when it is missing and updates it when it is stale (agni
	// issue 1061).
	var se *service.SnapshotError
	if errors.As(err, &se) {
		code := connect.CodeNotFound
		if se.Stale {
			code = connect.CodeFailedPrecondition
		}
		ce := connect.NewError(code, err)
		if d, derr := connect.NewErrorDetail(se.Detail()); derr == nil {
			ce.AddDetail(d)
		}
		return ce
	}
	// A serve replica's refusal of an unprepared snapshot says which, so the client can offer to
	// prepare it (agni issue 2628).
	var pu *service.PartsUnpreparedError
	if errors.As(err, &pu) {
		ce := connect.NewError(connect.CodeFailedPrecondition, err)
		if d, derr := connect.NewErrorDetail(pu.Detail()); derr == nil {
			ce.AddDetail(d)
		}
		return ce
	}
	// An ingest naming files whose contents were not sent says which, so the client sends those.
	var bm *service.BlobsMissingError
	if errors.As(err, &bm) {
		ce := connect.NewError(connect.CodeFailedPrecondition, err)
		if d, derr := connect.NewErrorDetail(bm.Detail()); derr == nil {
			ce.AddDetail(d)
		}
		return ce
	}
	// A request that needs a GitHub connection says where a browser makes one (agni issue 2036).
	var cg *service.ConnectGitHubError
	if errors.As(err, &cg) {
		ce := connect.NewError(connect.CodeFailedPrecondition, err)
		if d, derr := connect.NewErrorDetail(cg.Detail()); derr == nil {
			ce.AddDetail(d)
		}
		return ce
	}
	// When a question read a file that was held back from its engine, the error names the file, so
	// the client sends it.
	var fw *service.FilesWithheldError
	if errors.As(err, &fw) {
		ce := connect.NewError(connect.CodeFailedPrecondition, err)
		if d, derr := connect.NewErrorDetail(fw.Detail()); derr == nil {
			ce.AddDetail(d)
		}
		return ce
	}
	// A storage error that reached here untranslated, such as a bucket that reset the connection
	// during an import, keeps its meaning rather than reading as the caller's mistake (agni issue
	// 2476).
	err = service.FromMounts(err)
	switch {
	case errors.Is(err, service.ErrNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, service.ErrAlreadyExists):
		return connect.NewError(connect.CodeAlreadyExists, err)
	case errors.Is(err, service.ErrNativeNoTool):
		return connect.NewError(connect.CodeUnimplemented, err)
	case errors.Is(err, service.ErrNativeNotEnabled):
		return connect.NewError(connect.CodeFailedPrecondition, fmt.Errorf("%w; start agni serve with --enable-native", err))
	case errors.Is(err, service.ErrNativeNotFound):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, service.ErrReviewStoreNotConfigured):
		return connect.NewError(connect.CodeFailedPrecondition, fmt.Errorf("%w; start agni serve with --store <url>", err))
	case errors.Is(err, service.ErrFailedPrecondition):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, service.ErrPermissionDenied):
		return connect.NewError(connect.CodePermissionDenied, err)
	case errors.Is(err, service.ErrUnimplemented):
		return connect.NewError(connect.CodeUnimplemented, err)
	case errors.Is(err, service.ErrConflict):
		return connect.NewError(connect.CodeAborted, err)
	case errors.Is(err, service.ErrUnavailable):
		return connect.NewError(connect.CodeUnavailable, err)
	case errors.Is(err, service.ErrInternal):
		return connect.NewError(connect.CodeInternal, err)
	// A request whose caller went away, or whose deadline passed, stopped rather than failed, and a
	// client retrying on INVALID_ARGUMENT would never succeed (agni issues 792, 795).
	case errors.Is(err, context.Canceled):
		return connect.NewError(connect.CodeCanceled, err)
	case errors.Is(err, context.DeadlineExceeded):
		return connect.NewError(connect.CodeDeadlineExceeded, err)
	case errors.Is(err, service.ErrResourceExhausted):
		return connect.NewError(connect.CodeResourceExhausted, err)
	default: // ErrInvalidPath, ErrInvalidArgument, and anything unclassified
		ce := connect.NewError(connect.CodeInvalidArgument, err)
		// A query that would not parse says where, so a client can point at the place in its text.
		if at := service.TextPositionOf(err); at != nil {
			if d, derr := connect.NewErrorDetail(at); derr == nil {
				ce.AddDetail(d)
			}
		}
		return ce
	}
}

// CodedErrors gives every service error its Connect code, through ConnectError. Pass it last among a
// handler's options. Connect runs a later interceptor inside an earlier one, so the budget, the
// timing and a host's hooks see the coded error, as they did when each adapter coded its own. An
// error that is already a Connect error, such as an Unimplemented handler's, passes through as it is.
func CodedErrors() connect.HandlerOption {
	return connectcode.Interceptor(toConnectErr)
}

// DesignView serves DesignViewService. The service answers every RPC. DesignView marks the answers
// that a content key names as immutable.
type DesignView struct {
	*service.DesignViewService
}

// NewDesignView wraps svc for Connect.
func NewDesignView(svc *service.DesignViewService) *DesignView { return &DesignView{svc} }

// immutableCacheControl is the Cache-Control of an answer its URL's content key names. What the key
// names cannot change, so the answer keeps for a year. The answer is private, so a shared proxy never
// keeps a board a server serves only to people signed in.
const immutableCacheControl = "private, max-age=31536000, immutable"

// markImmutable marks the answer to the request ctx carries with immutableCacheControl.
func markImmutable(ctx context.Context) {
	if ci, ok := connect.CallInfoForHandlerContext(ctx); ok {
		ci.ResponseHeader().Set("Cache-Control", immutableCacheControl)
	}
}

// GetBoardLayers marks its answer immutable. Its URL names the layers' content key.
func (a *DesignView) GetBoardLayers(ctx context.Context, req *webapi.GetBoardLayersRequest) (*webapi.GetBoardLayersResponse, error) {
	resp, err := a.DesignViewService.GetBoardLayers(ctx, req)
	if err == nil {
		markImmutable(ctx)
	}
	return resp, err
}

// GetBoardKeys marks its answer immutable. Its URL names the keys' content key.
func (a *DesignView) GetBoardKeys(ctx context.Context, req *webapi.GetBoardKeysRequest) (*webapi.GetBoardKeysResponse, error) {
	resp, err := a.DesignViewService.GetBoardKeys(ctx, req)
	if err == nil {
		markImmutable(ctx)
	}
	return resp, err
}

// GetBoardFeatures marks its answer immutable. Its URL names the geometry's content key, which the
// features share.
func (a *DesignView) GetBoardFeatures(ctx context.Context, req *webapi.GetBoardFeaturesRequest) (*webapi.GetBoardFeaturesResponse, error) {
	resp, err := a.DesignViewService.GetBoardFeatures(ctx, req)
	if err == nil {
		markImmutable(ctx)
	}
	return resp, err
}
