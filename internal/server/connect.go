// Package server is the Connect translation layer over the transport-neutral service
// implementations (CONSTRAINTS C13), with one adapter per service and each method a pure
// unwrap/call/wrap plus the sentinel-to-code mapping in toConnectErr. No business logic lives
// here, so another transport (grpc-gateway, a real gRPC server) would be a sibling package wrapping
// the same service/ implementations.
package server

import (
	"context"
	"errors"
	"fmt"

	"connectrpc.com/connect"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/service"
	"google.golang.org/protobuf/types/known/emptypb"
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

// Workspace adapts service.WorkspaceService to the generated Connect handler interface. The
// embedded Unimplemented handler keeps newly generated RPCs returning CodeUnimplemented until
// wired, so adding a proto method never breaks the build.
type Workspace struct {
	webapiconnect.UnimplementedWorkspaceServiceHandler
	svc *service.WorkspaceService
}

// NewWorkspace wraps svc for Connect.
func NewWorkspace(svc *service.WorkspaceService) *Workspace { return &Workspace{svc: svc} }

func (a *Workspace) ListMounts(ctx context.Context, req *connect.Request[webapi.ListMountsRequest]) (*connect.Response[webapi.ListMountsResponse], error) {
	resp, err := a.svc.ListMounts(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Workspace) GetMount(ctx context.Context, req *connect.Request[webapi.GetMountRequest]) (*connect.Response[webapi.Mount], error) {
	resp, err := a.svc.GetMount(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Workspace) CreateMount(ctx context.Context, req *connect.Request[webapi.CreateMountRequest]) (*connect.Response[webapi.Mount], error) {
	resp, err := a.svc.CreateMount(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Workspace) DeleteMount(ctx context.Context, req *connect.Request[webapi.DeleteMountRequest]) (*connect.Response[webapi.DeleteMountResponse], error) {
	resp, err := a.svc.DeleteMount(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Workspace) CreateMountWebhook(ctx context.Context, req *connect.Request[webapi.CreateMountWebhookRequest]) (*connect.Response[webapi.MountWebhook], error) {
	resp, err := a.svc.CreateMountWebhook(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Workspace) ListDir(ctx context.Context, req *connect.Request[webapi.ListDirRequest]) (*connect.Response[webapi.ListDirResponse], error) {
	resp, err := a.svc.ListDir(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Workspace) ListDesignFiles(ctx context.Context, req *connect.Request[webapi.ListDesignFilesRequest]) (*connect.Response[webapi.ListDesignFilesResponse], error) {
	resp, err := a.svc.ListDesignFiles(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Workspace) StatMountFiles(ctx context.Context, req *connect.Request[webapi.StatMountFilesRequest]) (*connect.Response[webapi.StatMountFilesResponse], error) {
	resp, err := a.svc.StatMountFiles(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Workspace) WriteMountFiles(ctx context.Context, req *connect.Request[webapi.WriteMountFilesRequest]) (*connect.Response[webapi.WriteMountFilesResponse], error) {
	resp, err := a.svc.WriteMountFiles(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Workspace) ListMountWrites(ctx context.Context, req *connect.Request[webapi.ListMountWritesRequest]) (*connect.Response[webapi.ListMountWritesResponse], error) {
	resp, err := a.svc.ListMountWrites(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Workspace) DeclareCompanion(ctx context.Context, req *connect.Request[webapi.DeclareCompanionRequest]) (*connect.Response[webapi.DeclareCompanionResponse], error) {
	resp, err := a.svc.DeclareCompanion(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Workspace) ProposeDesigns(ctx context.Context, req *connect.Request[webapi.ProposeDesignsRequest]) (*connect.Response[webapi.ProposeDesignsResponse], error) {
	resp, err := a.svc.ProposeDesigns(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// DesignView adapts service.DesignViewService to the generated Connect handler interface.
type DesignView struct {
	webapiconnect.UnimplementedDesignViewServiceHandler
	svc *service.DesignViewService
}

// NewDesignView wraps svc for Connect.
func NewDesignView(svc *service.DesignViewService) *DesignView { return &DesignView{svc: svc} }

func (a *DesignView) GetSummary(ctx context.Context, req *connect.Request[webapi.GetSummaryRequest]) (*connect.Response[webapi.GetSummaryResponse], error) {
	resp, err := a.svc.GetSummary(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *DesignView) GetSheet(ctx context.Context, req *connect.Request[webapi.GetSheetRequest]) (*connect.Response[webapi.GetSheetResponse], error) {
	resp, err := a.svc.GetSheet(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *DesignView) GetBoardCatalog(ctx context.Context, req *connect.Request[webapi.GetBoardCatalogRequest]) (*connect.Response[webapi.GetBoardCatalogResponse], error) {
	resp, err := a.svc.GetBoardCatalog(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// GetBoardLayers marks its answer immutable for a year. Its URL names the layers' content key, so
// what it names cannot change. The answer is private, so a shared proxy never keeps a board a
// server serves only to people signed in.
func (a *DesignView) GetBoardLayers(ctx context.Context, req *connect.Request[webapi.GetBoardLayersRequest]) (*connect.Response[webapi.GetBoardLayersResponse], error) {
	resp, err := a.svc.GetBoardLayers(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	out := connect.NewResponse(resp)
	out.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	return out, nil
}

// GetBoardKeys marks its answer immutable for a year, as GetBoardLayers does. Its URL names the keys'
// content key.
func (a *DesignView) GetBoardKeys(ctx context.Context, req *connect.Request[webapi.GetBoardKeysRequest]) (*connect.Response[webapi.GetBoardKeysResponse], error) {
	resp, err := a.svc.GetBoardKeys(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	out := connect.NewResponse(resp)
	out.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	return out, nil
}

// GetBoardFeatures marks its answer immutable for a year, as GetBoardLayers does. Its URL names the
// geometry's content key, which the features share.
func (a *DesignView) GetBoardFeatures(ctx context.Context, req *connect.Request[webapi.GetBoardFeaturesRequest]) (*connect.Response[webapi.GetBoardFeaturesResponse], error) {
	resp, err := a.svc.GetBoardFeatures(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	out := connect.NewResponse(resp)
	out.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	return out, nil
}

// GetParts answers a design's catalog of parts of one kind (agni issues 2196 and 2240). The catalog
// names a snapshot's read, so it is not marked immutable. Its parts are, at /parts/{key}.
func (a *DesignView) GetParts(ctx context.Context, req *connect.Request[webapi.GetPartsRequest]) (*connect.Response[webapi.GetPartsResponse], error) {
	resp, err := a.svc.GetParts(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *DesignView) HighlightSheet(ctx context.Context, req *connect.Request[webapi.HighlightSheetRequest]) (*connect.Response[webapi.HighlightSheetResponse], error) {
	resp, err := a.svc.HighlightSheet(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *DesignView) GetLayoutReport(ctx context.Context, req *connect.Request[webapi.GetLayoutReportRequest]) (*connect.Response[webapi.GetLayoutReportResponse], error) {
	resp, err := a.svc.GetLayoutReport(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *DesignView) GetBoardGeometry(ctx context.Context, req *connect.Request[webapi.GetBoardGeometryRequest]) (*connect.Response[webapi.GetBoardGeometryResponse], error) {
	resp, err := a.svc.GetBoardGeometry(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *DesignView) GetBoardMeshes(ctx context.Context, req *connect.Request[webapi.GetBoardMeshesRequest]) (*connect.Response[webapi.GetBoardMeshesResponse], error) {
	resp, err := a.svc.GetBoardMeshes(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *DesignView) LocateSubjects(ctx context.Context, req *connect.Request[webapi.LocateSubjectsRequest]) (*connect.Response[webapi.LocateSubjectsResponse], error) {
	resp, err := a.svc.LocateSubjects(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *DesignView) TraceDesign(ctx context.Context, req *connect.Request[webapi.TraceDesignRequest]) (*connect.Response[webapi.TraceDesignResponse], error) {
	resp, err := a.svc.TraceDesign(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *DesignView) ReachablePins(ctx context.Context, req *connect.Request[webapi.ReachablePinsRequest]) (*connect.Response[webapi.ReachablePinsResponse], error) {
	resp, err := a.svc.ReachablePins(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *DesignView) WalkDesign(ctx context.Context, req *connect.Request[webapi.WalkDesignRequest]) (*connect.Response[webapi.WalkDesignResponse], error) {
	resp, err := a.svc.WalkDesign(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *DesignView) MeasureNetLengths(ctx context.Context, req *connect.Request[webapi.MeasureNetLengthsRequest]) (*connect.Response[webapi.MeasureNetLengthsResponse], error) {
	resp, err := a.svc.MeasureNetLengths(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *DesignView) ListWalkKinds(ctx context.Context, req *connect.Request[webapi.ListWalkKindsRequest]) (*connect.Response[webapi.ListWalkKindsResponse], error) {
	resp, err := a.svc.ListWalkKinds(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// Check adapts service.CheckService to the generated Connect handler interface.
type Check struct {
	webapiconnect.UnimplementedCheckServiceHandler
	svc *service.CheckService
}

// NewCheck wraps svc for Connect.
func NewCheck(svc *service.CheckService) *Check { return &Check{svc: svc} }

func (a *Check) ListRules(ctx context.Context, req *connect.Request[webapi.ListRulesRequest]) (*connect.Response[webapi.ListRulesResponse], error) {
	resp, err := a.svc.ListRules(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Check) CheckDesign(ctx context.Context, req *connect.Request[webapi.CheckDesignRequest]) (*connect.Response[webapi.CheckDesignResponse], error) {
	resp, err := a.svc.CheckDesign(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Check) GetExpectations(ctx context.Context, req *connect.Request[webapi.GetExpectationsRequest]) (*connect.Response[webapi.GetExpectationsResponse], error) {
	resp, err := a.svc.GetExpectations(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Check) GetCheckReport(ctx context.Context, req *connect.Request[webapi.GetCheckReportRequest]) (*connect.Response[webapi.GetCheckReportResponse], error) {
	resp, err := a.svc.GetCheckReport(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Check) RenderCheckReport(ctx context.Context, req *connect.Request[webapi.RenderCheckReportRequest]) (*connect.Response[webapi.RenderCheckReportResponse], error) {
	resp, err := a.svc.RenderCheckReport(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Check) GetInterfaceCoverage(ctx context.Context, req *connect.Request[webapi.GetInterfaceCoverageRequest]) (*connect.Response[webapi.GetInterfaceCoverageResponse], error) {
	resp, err := a.svc.GetInterfaceCoverage(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Check) GetComponentParams(ctx context.Context, req *connect.Request[webapi.GetComponentParamsRequest]) (*connect.Response[webapi.GetComponentParamsResponse], error) {
	resp, err := a.svc.GetComponentParams(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// Diff adapts service.DiffService to the generated Connect handler interface.
type Diff struct {
	webapiconnect.UnimplementedDiffServiceHandler
	svc *service.DiffService
}

// NewDiff wraps svc for Connect.
func NewDiff(svc *service.DiffService) *Diff { return &Diff{svc: svc} }

func (a *Diff) DiffDesigns(ctx context.Context, req *connect.Request[webapi.DiffDesignsRequest]) (*connect.Response[webapi.DiffDesignsResponse], error) {
	resp, err := a.svc.DiffDesigns(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// Table adapts service.TableService to the generated Connect handler interface.
type Table struct {
	webapiconnect.UnimplementedTableServiceHandler
	svc service.TableService
}

// NewTable wraps the projection service for Connect. It holds no state, so it takes none.
func NewTable() *Table { return &Table{} }

func (a *Table) Tabulate(ctx context.Context, req *connect.Request[webapi.TabulateRequest]) (*connect.Response[webapi.TabulateResponse], error) {
	resp, err := a.svc.Tabulate(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Table) Encode(ctx context.Context, req *connect.Request[webapi.EncodeTablesRequest]) (*connect.Response[webapi.EncodeTablesResponse], error) {
	resp, err := a.svc.Encode(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// Query adapts service.QueryService to the generated Connect handler interface.
type Query struct {
	webapiconnect.UnimplementedQueryServiceHandler
	svc *service.QueryService
}

// NewQuery wraps svc for Connect.
func NewQuery(svc *service.QueryService) *Query { return &Query{svc: svc} }

func (a *Query) RunQuery(ctx context.Context, req *connect.Request[webapi.RunQueryRequest]) (*connect.Response[webapi.RunQueryResponse], error) {
	resp, err := a.svc.RunQuery(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Query) RunQueries(ctx context.Context, req *connect.Request[webapi.RunQueriesRequest]) (*connect.Response[webapi.RunQueriesResponse], error) {
	resp, err := a.svc.RunQueries(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Query) ListRelations(ctx context.Context, req *connect.Request[webapi.ListRelationsRequest]) (*connect.Response[webapi.ListRelationsResponse], error) {
	resp, err := a.svc.ListRelations(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Query) ListQuerySets(ctx context.Context, req *connect.Request[webapi.ListQuerySetsRequest]) (*connect.Response[webapi.ListQuerySetsResponse], error) {
	resp, err := a.svc.ListQuerySets(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Query) ParseQuerySet(ctx context.Context, req *connect.Request[webapi.ParseQuerySetRequest]) (*connect.Response[webapi.ParseQuerySetResponse], error) {
	resp, err := a.svc.ParseQuerySet(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Check) GetNamingConvention(ctx context.Context, req *connect.Request[webapi.GetNamingConventionRequest]) (*connect.Response[webapi.GetNamingConventionResponse], error) {
	resp, err := a.svc.GetNamingConvention(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// Review adapts service.ReviewService to the generated Connect handler interface.
type Review struct {
	webapiconnect.UnimplementedReviewServiceHandler
	svc *service.ReviewService
}

// NewReview wraps svc for Connect.
func NewReview(svc *service.ReviewService) *Review { return &Review{svc: svc} }

func (a *Review) CreateReview(ctx context.Context, req *connect.Request[webapi.CreateReviewRequest]) (*connect.Response[webapi.Review], error) {
	resp, err := a.svc.CreateReview(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Review) GetReview(ctx context.Context, req *connect.Request[webapi.GetReviewRequest]) (*connect.Response[webapi.Review], error) {
	resp, err := a.svc.GetReview(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Review) ListReviews(ctx context.Context, req *connect.Request[webapi.ListReviewsRequest]) (*connect.Response[webapi.ListReviewsResponse], error) {
	resp, err := a.svc.ListReviews(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Review) DeleteReview(ctx context.Context, req *connect.Request[webapi.DeleteReviewRequest]) (*connect.Response[emptypb.Empty], error) {
	resp, err := a.svc.DeleteReview(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Review) GetReviewManifest(ctx context.Context, req *connect.Request[webapi.GetReviewManifestRequest]) (*connect.Response[webapi.GetReviewManifestResponse], error) {
	resp, err := a.svc.GetReviewManifest(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Review) ListChecklists(ctx context.Context, req *connect.Request[webapi.ListChecklistsRequest]) (*connect.Response[webapi.ListChecklistsResponse], error) {
	resp, err := a.svc.ListChecklists(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Review) RenderReviewReport(ctx context.Context, req *connect.Request[webapi.RenderReviewReportRequest]) (*connect.Response[webapi.RenderReviewReportResponse], error) {
	resp, err := a.svc.RenderReviewReport(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// Project adapts service.ProjectService to the generated Connect handler interface.
type Project struct {
	webapiconnect.UnimplementedProjectServiceHandler
	svc *service.ProjectService
}

// NewProject wraps svc for Connect.
func NewProject(svc *service.ProjectService) *Project { return &Project{svc: svc} }

func (a *Project) GetProject(ctx context.Context, req *connect.Request[webapi.GetProjectRequest]) (*connect.Response[webapi.Project], error) {
	resp, err := a.svc.GetProject(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Project) ListProjects(ctx context.Context, req *connect.Request[webapi.ListProjectsRequest]) (*connect.Response[webapi.ListProjectsResponse], error) {
	resp, err := a.svc.ListProjects(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Project) CreateProject(ctx context.Context, req *connect.Request[webapi.CreateProjectRequest]) (*connect.Response[webapi.Project], error) {
	resp, err := a.svc.CreateProject(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Project) UpdateProject(ctx context.Context, req *connect.Request[webapi.UpdateProjectRequest]) (*connect.Response[webapi.Project], error) {
	resp, err := a.svc.UpdateProject(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Project) DeleteProject(ctx context.Context, req *connect.Request[webapi.DeleteProjectRequest]) (*connect.Response[emptypb.Empty], error) {
	if err := a.svc.DeleteProject(ctx, req.Msg); err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&emptypb.Empty{}), nil
}

func (a *Project) CreateSeries(ctx context.Context, req *connect.Request[webapi.CreateSeriesRequest]) (*connect.Response[webapi.Series], error) {
	resp, err := a.svc.CreateSeries(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Project) GetSeries(ctx context.Context, req *connect.Request[webapi.GetSeriesRequest]) (*connect.Response[webapi.Series], error) {
	resp, err := a.svc.GetSeries(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Project) ListSeries(ctx context.Context, req *connect.Request[webapi.ListSeriesRequest]) (*connect.Response[webapi.ListSeriesResponse], error) {
	resp, err := a.svc.ListSeries(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Project) UpdateSeries(ctx context.Context, req *connect.Request[webapi.UpdateSeriesRequest]) (*connect.Response[webapi.Series], error) {
	resp, err := a.svc.UpdateSeries(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Project) DeleteSeries(ctx context.Context, req *connect.Request[webapi.DeleteSeriesRequest]) (*connect.Response[emptypb.Empty], error) {
	if err := a.svc.DeleteSeries(ctx, req.Msg); err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&emptypb.Empty{}), nil
}

func (a *Project) ResolveDesign(ctx context.Context, req *connect.Request[webapi.ResolveDesignRequest]) (*connect.Response[webapi.ResolveDesignResponse], error) {
	resp, err := a.svc.ResolveDesign(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// Design adapts service.DesignService to the generated Connect handler interface.
type Design struct {
	webapiconnect.UnimplementedDesignServiceHandler
	svc *service.DesignService
}

// NewDesign wraps svc for Connect.
func NewDesign(svc *service.DesignService) *Design { return &Design{svc: svc} }

func (a *Design) CreateDesign(ctx context.Context, req *connect.Request[webapi.CreateDesignRequest]) (*connect.Response[webapi.Design], error) {
	resp, err := a.svc.CreateDesign(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) GetDesign(ctx context.Context, req *connect.Request[webapi.GetDesignRequest]) (*connect.Response[webapi.Design], error) {
	resp, err := a.svc.GetDesign(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) ListDesigns(ctx context.Context, req *connect.Request[webapi.ListDesignsRequest]) (*connect.Response[webapi.ListDesignsResponse], error) {
	resp, err := a.svc.ListDesigns(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) BatchUpdateDesigns(ctx context.Context, req *connect.Request[webapi.BatchUpdateDesignsRequest]) (*connect.Response[webapi.BatchUpdateDesignsResponse], error) {
	resp, err := a.svc.BatchUpdateDesigns(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) UpdateDesign(ctx context.Context, req *connect.Request[webapi.UpdateDesignRequest]) (*connect.Response[webapi.Design], error) {
	resp, err := a.svc.UpdateDesign(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) DeleteDesign(ctx context.Context, req *connect.Request[webapi.DeleteDesignRequest]) (*connect.Response[emptypb.Empty], error) {
	if err := a.svc.DeleteDesign(ctx, req.Msg); err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&emptypb.Empty{}), nil
}

func (a *Design) GetArtifact(ctx context.Context, req *connect.Request[webapi.GetArtifactRequest]) (*connect.Response[webapi.Artifact], error) {
	resp, err := a.svc.GetArtifact(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) ListArtifacts(ctx context.Context, req *connect.Request[webapi.ListArtifactsRequest]) (*connect.Response[webapi.ListArtifactsResponse], error) {
	resp, err := a.svc.ListArtifacts(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) UpdateArtifact(ctx context.Context, req *connect.Request[webapi.UpdateArtifactRequest]) (*connect.Response[webapi.Artifact], error) {
	resp, err := a.svc.UpdateArtifact(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) BatchUpdateArtifacts(ctx context.Context, req *connect.Request[webapi.BatchUpdateArtifactsRequest]) (*connect.Response[webapi.BatchUpdateArtifactsResponse], error) {
	resp, err := a.svc.BatchUpdateArtifacts(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) AddDesigns(ctx context.Context, req *connect.Request[webapi.AddDesignsRequest]) (*connect.Response[webapi.AddDesignsResponse], error) {
	resp, err := a.svc.AddDesigns(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// GetPartsManifest answers what a design's parts hold (agni issue 2240).
func (a *Design) GetPartsManifest(ctx context.Context, req *connect.Request[webapi.GetPartsManifestRequest]) (*connect.Response[webapi.PartsManifest], error) {
	resp, err := a.svc.GetPartsManifest(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// ListParts lists a design's parts (agni issue 2265).
func (a *Design) ListParts(ctx context.Context, req *connect.Request[webapi.ListPartsRequest]) (*connect.Response[webapi.ListPartsResponse], error) {
	resp, err := a.svc.ListParts(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// GetPart answers one of a design's parts (agni issue 2265).
func (a *Design) GetPart(ctx context.Context, req *connect.Request[webapi.GetPartRequest]) (*connect.Response[webapi.Part], error) {
	resp, err := a.svc.GetPart(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) ImportDesignFiles(ctx context.Context, req *connect.Request[webapi.ImportDesignFilesRequest]) (*connect.Response[webapi.ImportDesignFilesResponse], error) {
	resp, err := a.svc.ImportDesignFiles(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) LinkArtifact(ctx context.Context, req *connect.Request[webapi.LinkArtifactRequest]) (*connect.Response[webapi.Artifact], error) {
	resp, err := a.svc.LinkArtifact(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) UnlinkArtifact(ctx context.Context, req *connect.Request[webapi.UnlinkArtifactRequest]) (*connect.Response[webapi.Artifact], error) {
	resp, err := a.svc.UnlinkArtifact(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// ImportDesign copies one commit of a GitHub repo into a stored design (agni issue 2036).
func (a *Design) ImportDesign(ctx context.Context, req *connect.Request[webapi.ImportDesignRequest]) (*connect.Response[webapi.ImportDesignResponse], error) {
	resp, err := a.svc.ImportDesign(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// ListDesignRevisions lists the revisions of a design the server has read (agni issue 1725).
func (a *Design) ListDesignRevisions(ctx context.Context, req *connect.Request[webapi.ListDesignRevisionsRequest]) (*connect.Response[webapi.ListDesignRevisionsResponse], error) {
	resp, err := a.svc.ListDesignRevisions(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) SyncDesign(ctx context.Context, req *connect.Request[webapi.SyncDesignRequest]) (*connect.Response[webapi.SyncDesignResponse], error) {
	resp, err := a.svc.SyncDesign(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) DeleteArtifact(ctx context.Context, req *connect.Request[webapi.DeleteArtifactRequest]) (*connect.Response[emptypb.Empty], error) {
	if err := a.svc.DeleteArtifact(ctx, req.Msg); err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&emptypb.Empty{}), nil
}

// Snapshot adapts service.SnapshotService to the generated Connect handler interface.
type Snapshot struct {
	webapiconnect.UnimplementedSnapshotServiceHandler
	svc *service.SnapshotService
}

// NewSnapshot wraps svc for Connect.
func NewSnapshot(svc *service.SnapshotService) *Snapshot { return &Snapshot{svc: svc} }

func (a *Snapshot) Ingest(ctx context.Context, req *connect.Request[webapi.IngestRequest]) (*connect.Response[webapi.Snapshot], error) {
	resp, err := a.svc.Ingest(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Snapshot) GetSnapshot(ctx context.Context, req *connect.Request[webapi.GetSnapshotRequest]) (*connect.Response[webapi.Snapshot], error) {
	resp, err := a.svc.GetSnapshot(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Snapshot) ListSnapshots(ctx context.Context, req *connect.Request[webapi.ListSnapshotsRequest]) (*connect.Response[webapi.ListSnapshotsResponse], error) {
	resp, err := a.svc.ListSnapshots(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Snapshot) UpdateSnapshot(ctx context.Context, req *connect.Request[webapi.UpdateSnapshotRequest]) (*connect.Response[webapi.Snapshot], error) {
	resp, err := a.svc.UpdateSnapshot(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Snapshot) DeleteSnapshot(ctx context.Context, req *connect.Request[webapi.DeleteSnapshotRequest]) (*connect.Response[emptypb.Empty], error) {
	resp, err := a.svc.DeleteSnapshot(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Snapshot) UploadBlobs(ctx context.Context, req *connect.Request[webapi.UploadBlobsRequest]) (*connect.Response[webapi.UploadBlobsResponse], error) {
	resp, err := a.svc.UploadBlobs(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// ViewerRoom adapts service.ViewerRoomService to the generated Connect handler interface. `agni
// serve` registers it only under --viewer-rooms (agni issue 1154), so it is not part of API.
type ViewerRoom struct {
	webapiconnect.UnimplementedViewerRoomServiceHandler
	svc *service.ViewerRoomService
}

// NewViewerRoom wraps svc for Connect.
func NewViewerRoom(svc *service.ViewerRoomService) *ViewerRoom { return &ViewerRoom{svc: svc} }

func (a *ViewerRoom) JoinViewerRoom(ctx context.Context, req *connect.Request[webapi.JoinViewerRoomRequest]) (*connect.Response[webapi.JoinViewerRoomResponse], error) {
	resp, err := a.svc.JoinViewerRoom(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// Lexicon adapts service.LexiconService to the generated Connect handler interface.
type Lexicon struct {
	webapiconnect.UnimplementedLexiconServiceHandler
	svc *service.LexiconService
}

// NewLexicon wraps svc for Connect.
func NewLexicon(svc *service.LexiconService) *Lexicon { return &Lexicon{svc: svc} }

func (a *Lexicon) GetLexicon(ctx context.Context, req *connect.Request[webapi.GetLexiconRequest]) (*connect.Response[webapi.GetLexiconResponse], error) {
	resp, err := a.svc.GetLexicon(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Lexicon) ExplainNet(ctx context.Context, req *connect.Request[webapi.ExplainNetRequest]) (*connect.Response[webapi.ExplainNetResponse], error) {
	resp, err := a.svc.ExplainNet(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Lexicon) RenderConvention(ctx context.Context, req *connect.Request[webapi.RenderConventionRequest]) (*connect.Response[webapi.RenderConventionResponse], error) {
	resp, err := a.svc.RenderConvention(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Lexicon) CompareLexicons(ctx context.Context, req *connect.Request[webapi.CompareLexiconsRequest]) (*connect.Response[webapi.CompareLexiconsResponse], error) {
	resp, err := a.svc.CompareLexicons(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

// ServerInfo adapts service.ServerInfoService to the generated Connect handler interface.
type ServerInfo struct {
	webapiconnect.UnimplementedServerServiceHandler
	svc *service.ServerInfoService
}

// NewServerInfo wraps a ServerInfoService.
func NewServerInfo(svc *service.ServerInfoService) *ServerInfo { return &ServerInfo{svc: svc} }

func (a *ServerInfo) GetServerInfo(ctx context.Context, req *connect.Request[webapi.GetServerInfoRequest]) (*connect.Response[webapi.ServerInfo], error) {
	resp, err := a.svc.GetServerInfo(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) CreateReport(ctx context.Context, req *connect.Request[webapi.CreateReportRequest]) (*connect.Response[webapi.Report], error) {
	resp, err := a.svc.CreateReport(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) GetReport(ctx context.Context, req *connect.Request[webapi.GetReportRequest]) (*connect.Response[webapi.Report], error) {
	resp, err := a.svc.GetReport(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) ListReports(ctx context.Context, req *connect.Request[webapi.ListReportsRequest]) (*connect.Response[webapi.ListReportsResponse], error) {
	resp, err := a.svc.ListReports(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Design) DeleteReport(ctx context.Context, req *connect.Request[webapi.DeleteReportRequest]) (*connect.Response[emptypb.Empty], error) {
	if err := a.svc.DeleteReport(ctx, req.Msg); err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&emptypb.Empty{}), nil
}

// Pack adapts service.PackService to the generated Connect handler interface (agni issue 1704).
type Pack struct {
	webapiconnect.UnimplementedPackServiceHandler
	svc *service.PackService
}

// NewPack wraps svc for Connect.
func NewPack(svc *service.PackService) *Pack { return &Pack{svc: svc} }

func (a *Pack) CreatePack(ctx context.Context, req *connect.Request[webapi.CreatePackRequest]) (*connect.Response[webapi.Pack], error) {
	resp, err := a.svc.CreatePack(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Pack) GetPack(ctx context.Context, req *connect.Request[webapi.GetPackRequest]) (*connect.Response[webapi.Pack], error) {
	resp, err := a.svc.GetPack(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Pack) ListPacks(ctx context.Context, req *connect.Request[webapi.ListPacksRequest]) (*connect.Response[webapi.ListPacksResponse], error) {
	resp, err := a.svc.ListPacks(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Pack) UpdatePack(ctx context.Context, req *connect.Request[webapi.UpdatePackRequest]) (*connect.Response[webapi.Pack], error) {
	resp, err := a.svc.UpdatePack(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Pack) ImportPackFiles(ctx context.Context, req *connect.Request[webapi.ImportPackFilesRequest]) (*connect.Response[webapi.Pack], error) {
	resp, err := a.svc.ImportPackFiles(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Pack) LinkPack(ctx context.Context, req *connect.Request[webapi.LinkPackRequest]) (*connect.Response[webapi.Pack], error) {
	resp, err := a.svc.LinkPack(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Pack) UnlinkPack(ctx context.Context, req *connect.Request[webapi.UnlinkPackRequest]) (*connect.Response[webapi.Pack], error) {
	resp, err := a.svc.UnlinkPack(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Pack) SyncPack(ctx context.Context, req *connect.Request[webapi.SyncPackRequest]) (*connect.Response[webapi.SyncPackResponse], error) {
	resp, err := a.svc.SyncPack(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Pack) DeletePack(ctx context.Context, req *connect.Request[webapi.DeletePackRequest]) (*connect.Response[emptypb.Empty], error) {
	if err := a.svc.DeletePack(ctx, req.Msg); err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&emptypb.Empty{}), nil
}

// Connection adapts service.ConnectionService to the generated Connect handler interface (agni issue
// 1724).
type Connection struct {
	webapiconnect.UnimplementedConnectionServiceHandler
	svc *service.ConnectionService
}

// NewConnection wraps svc for Connect.
func NewConnection(svc *service.ConnectionService) *Connection { return &Connection{svc: svc} }

func (a *Connection) CreateConnection(ctx context.Context, req *connect.Request[webapi.CreateConnectionRequest]) (*connect.Response[webapi.Connection], error) {
	resp, err := a.svc.CreateConnection(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Connection) GetConnection(ctx context.Context, req *connect.Request[webapi.GetConnectionRequest]) (*connect.Response[webapi.Connection], error) {
	resp, err := a.svc.GetConnection(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Connection) ListConnections(ctx context.Context, req *connect.Request[webapi.ListConnectionsRequest]) (*connect.Response[webapi.ListConnectionsResponse], error) {
	resp, err := a.svc.ListConnections(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Connection) DeleteConnection(ctx context.Context, req *connect.Request[webapi.DeleteConnectionRequest]) (*connect.Response[emptypb.Empty], error) {
	if err := a.svc.DeleteConnection(ctx, req.Msg); err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(&emptypb.Empty{}), nil
}

// RotateConnection replaces a sealed server connection's secret (agni issue 1802).
func (a *Connection) RotateConnection(ctx context.Context, req *connect.Request[webapi.RotateConnectionRequest]) (*connect.Response[webapi.Connection], error) {
	out, err := a.svc.RotateConnection(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(out), nil
}

// Operation adapts service.OperationService to its Connect handler (agni issue 2318).
type Operation struct{ svc *service.OperationService }

// NewOperation wraps svc for Connect.
func NewOperation(svc *service.OperationService) *Operation { return &Operation{svc} }

func (a *Operation) GetOperation(ctx context.Context, req *connect.Request[webapi.GetOperationRequest]) (*connect.Response[webapi.Operation], error) {
	resp, err := a.svc.GetOperation(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Operation) ListOperations(ctx context.Context, req *connect.Request[webapi.ListOperationsRequest]) (*connect.Response[webapi.ListOperationsResponse], error) {
	resp, err := a.svc.ListOperations(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}

func (a *Operation) WaitOperation(ctx context.Context, req *connect.Request[webapi.WaitOperationRequest]) (*connect.Response[webapi.Operation], error) {
	resp, err := a.svc.WaitOperation(ctx, req.Msg)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return connect.NewResponse(resp), nil
}
