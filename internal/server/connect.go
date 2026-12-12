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

func (a *Workspace) ListMounts(ctx context.Context, req *webapi.ListMountsRequest) (*webapi.ListMountsResponse, error) {
	resp, err := a.svc.ListMounts(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Workspace) GetMount(ctx context.Context, req *webapi.GetMountRequest) (*webapi.Mount, error) {
	resp, err := a.svc.GetMount(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Workspace) CreateMount(ctx context.Context, req *webapi.CreateMountRequest) (*webapi.Mount, error) {
	resp, err := a.svc.CreateMount(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Workspace) DeleteMount(ctx context.Context, req *webapi.DeleteMountRequest) (*webapi.DeleteMountResponse, error) {
	resp, err := a.svc.DeleteMount(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Workspace) CreateMountWebhook(ctx context.Context, req *webapi.CreateMountWebhookRequest) (*webapi.MountWebhook, error) {
	resp, err := a.svc.CreateMountWebhook(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Workspace) ListDir(ctx context.Context, req *webapi.ListDirRequest) (*webapi.ListDirResponse, error) {
	resp, err := a.svc.ListDir(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Workspace) ListDesignFiles(ctx context.Context, req *webapi.ListDesignFilesRequest) (*webapi.ListDesignFilesResponse, error) {
	resp, err := a.svc.ListDesignFiles(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Workspace) StatMountFiles(ctx context.Context, req *webapi.StatMountFilesRequest) (*webapi.StatMountFilesResponse, error) {
	resp, err := a.svc.StatMountFiles(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Workspace) WriteMountFiles(ctx context.Context, req *webapi.WriteMountFilesRequest) (*webapi.WriteMountFilesResponse, error) {
	resp, err := a.svc.WriteMountFiles(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Workspace) ListMountWrites(ctx context.Context, req *webapi.ListMountWritesRequest) (*webapi.ListMountWritesResponse, error) {
	resp, err := a.svc.ListMountWrites(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Workspace) DeclareCompanion(ctx context.Context, req *webapi.DeclareCompanionRequest) (*webapi.DeclareCompanionResponse, error) {
	resp, err := a.svc.DeclareCompanion(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Workspace) ProposeDesigns(ctx context.Context, req *webapi.ProposeDesignsRequest) (*webapi.ProposeDesignsResponse, error) {
	resp, err := a.svc.ProposeDesigns(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// DesignView adapts service.DesignViewService to the generated Connect handler interface.
type DesignView struct {
	webapiconnect.UnimplementedDesignViewServiceHandler
	svc *service.DesignViewService
}

// NewDesignView wraps svc for Connect.
func NewDesignView(svc *service.DesignViewService) *DesignView { return &DesignView{svc: svc} }

func (a *DesignView) GetSummary(ctx context.Context, req *webapi.GetSummaryRequest) (*webapi.GetSummaryResponse, error) {
	resp, err := a.svc.GetSummary(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *DesignView) GetSheet(ctx context.Context, req *webapi.GetSheetRequest) (*webapi.GetSheetResponse, error) {
	resp, err := a.svc.GetSheet(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *DesignView) GetBoardCatalog(ctx context.Context, req *webapi.GetBoardCatalogRequest) (*webapi.GetBoardCatalogResponse, error) {
	resp, err := a.svc.GetBoardCatalog(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// GetBoardLayers marks its answer immutable for a year. Its URL names the layers' content key, so
// what it names cannot change. The answer is private, so a shared proxy never keeps a board a
// server serves only to people signed in.
func (a *DesignView) GetBoardLayers(ctx context.Context, req *webapi.GetBoardLayersRequest) (*webapi.GetBoardLayersResponse, error) {
	resp, err := a.svc.GetBoardLayers(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	if ci, ok := connect.CallInfoForHandlerContext(ctx); ok {
		ci.ResponseHeader().Set("Cache-Control", "private, max-age=31536000, immutable")
	}
	return resp, nil
}

// GetBoardKeys marks its answer immutable for a year, as GetBoardLayers does. Its URL names the keys'
// content key.
func (a *DesignView) GetBoardKeys(ctx context.Context, req *webapi.GetBoardKeysRequest) (*webapi.GetBoardKeysResponse, error) {
	resp, err := a.svc.GetBoardKeys(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	if ci, ok := connect.CallInfoForHandlerContext(ctx); ok {
		ci.ResponseHeader().Set("Cache-Control", "private, max-age=31536000, immutable")
	}
	return resp, nil
}

// GetBoardFeatures marks its answer immutable for a year, as GetBoardLayers does. Its URL names the
// geometry's content key, which the features share.
func (a *DesignView) GetBoardFeatures(ctx context.Context, req *webapi.GetBoardFeaturesRequest) (*webapi.GetBoardFeaturesResponse, error) {
	resp, err := a.svc.GetBoardFeatures(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	if ci, ok := connect.CallInfoForHandlerContext(ctx); ok {
		ci.ResponseHeader().Set("Cache-Control", "private, max-age=31536000, immutable")
	}
	return resp, nil
}

// GetParts answers a design's catalog of parts of one kind (agni issues 2196 and 2240). The catalog
// names a snapshot's read, so it is not marked immutable. Its parts are, at /parts/{key}.
func (a *DesignView) GetParts(ctx context.Context, req *webapi.GetPartsRequest) (*webapi.GetPartsResponse, error) {
	resp, err := a.svc.GetParts(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *DesignView) HighlightSheet(ctx context.Context, req *webapi.HighlightSheetRequest) (*webapi.HighlightSheetResponse, error) {
	resp, err := a.svc.HighlightSheet(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *DesignView) GetLayoutReport(ctx context.Context, req *webapi.GetLayoutReportRequest) (*webapi.GetLayoutReportResponse, error) {
	resp, err := a.svc.GetLayoutReport(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *DesignView) GetBoardGeometry(ctx context.Context, req *webapi.GetBoardGeometryRequest) (*webapi.GetBoardGeometryResponse, error) {
	resp, err := a.svc.GetBoardGeometry(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *DesignView) GetBoardMeshes(ctx context.Context, req *webapi.GetBoardMeshesRequest) (*webapi.GetBoardMeshesResponse, error) {
	resp, err := a.svc.GetBoardMeshes(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *DesignView) LocateSubjects(ctx context.Context, req *webapi.LocateSubjectsRequest) (*webapi.LocateSubjectsResponse, error) {
	resp, err := a.svc.LocateSubjects(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *DesignView) TraceDesign(ctx context.Context, req *webapi.TraceDesignRequest) (*webapi.TraceDesignResponse, error) {
	resp, err := a.svc.TraceDesign(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *DesignView) ReachablePins(ctx context.Context, req *webapi.ReachablePinsRequest) (*webapi.ReachablePinsResponse, error) {
	resp, err := a.svc.ReachablePins(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *DesignView) WalkDesign(ctx context.Context, req *webapi.WalkDesignRequest) (*webapi.WalkDesignResponse, error) {
	resp, err := a.svc.WalkDesign(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *DesignView) MeasureNetLengths(ctx context.Context, req *webapi.MeasureNetLengthsRequest) (*webapi.MeasureNetLengthsResponse, error) {
	resp, err := a.svc.MeasureNetLengths(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *DesignView) ListWalkKinds(ctx context.Context, req *webapi.ListWalkKindsRequest) (*webapi.ListWalkKindsResponse, error) {
	resp, err := a.svc.ListWalkKinds(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// Check adapts service.CheckService to the generated Connect handler interface.
type Check struct {
	webapiconnect.UnimplementedCheckServiceHandler
	svc *service.CheckService
}

// NewCheck wraps svc for Connect.
func NewCheck(svc *service.CheckService) *Check { return &Check{svc: svc} }

func (a *Check) ListRules(ctx context.Context, req *webapi.ListRulesRequest) (*webapi.ListRulesResponse, error) {
	resp, err := a.svc.ListRules(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Check) CheckDesign(ctx context.Context, req *webapi.CheckDesignRequest) (*webapi.CheckDesignResponse, error) {
	resp, err := a.svc.CheckDesign(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Check) GetExpectations(ctx context.Context, req *webapi.GetExpectationsRequest) (*webapi.GetExpectationsResponse, error) {
	resp, err := a.svc.GetExpectations(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Check) GetCheckReport(ctx context.Context, req *webapi.GetCheckReportRequest) (*webapi.GetCheckReportResponse, error) {
	resp, err := a.svc.GetCheckReport(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Check) RenderCheckReport(ctx context.Context, req *webapi.RenderCheckReportRequest) (*webapi.RenderCheckReportResponse, error) {
	resp, err := a.svc.RenderCheckReport(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Check) GetInterfaceCoverage(ctx context.Context, req *webapi.GetInterfaceCoverageRequest) (*webapi.GetInterfaceCoverageResponse, error) {
	resp, err := a.svc.GetInterfaceCoverage(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Check) GetComponentParams(ctx context.Context, req *webapi.GetComponentParamsRequest) (*webapi.GetComponentParamsResponse, error) {
	resp, err := a.svc.GetComponentParams(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// Diff adapts service.DiffService to the generated Connect handler interface.
type Diff struct {
	webapiconnect.UnimplementedDiffServiceHandler
	svc *service.DiffService
}

// NewDiff wraps svc for Connect.
func NewDiff(svc *service.DiffService) *Diff { return &Diff{svc: svc} }

func (a *Diff) DiffDesigns(ctx context.Context, req *webapi.DiffDesignsRequest) (*webapi.DiffDesignsResponse, error) {
	resp, err := a.svc.DiffDesigns(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// Table adapts service.TableService to the generated Connect handler interface.
type Table struct {
	webapiconnect.UnimplementedTableServiceHandler
	svc service.TableService
}

// NewTable wraps the projection service for Connect. It holds no state, so it takes none.
func NewTable() *Table { return &Table{} }

func (a *Table) Tabulate(ctx context.Context, req *webapi.TabulateRequest) (*webapi.TabulateResponse, error) {
	resp, err := a.svc.Tabulate(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Table) Encode(ctx context.Context, req *webapi.EncodeTablesRequest) (*webapi.EncodeTablesResponse, error) {
	resp, err := a.svc.Encode(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// Query adapts service.QueryService to the generated Connect handler interface.
type Query struct {
	webapiconnect.UnimplementedQueryServiceHandler
	svc *service.QueryService
}

// NewQuery wraps svc for Connect.
func NewQuery(svc *service.QueryService) *Query { return &Query{svc: svc} }

func (a *Query) RunQuery(ctx context.Context, req *webapi.RunQueryRequest) (*webapi.RunQueryResponse, error) {
	resp, err := a.svc.RunQuery(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Query) RunQueries(ctx context.Context, req *webapi.RunQueriesRequest) (*webapi.RunQueriesResponse, error) {
	resp, err := a.svc.RunQueries(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Query) ListRelations(ctx context.Context, req *webapi.ListRelationsRequest) (*webapi.ListRelationsResponse, error) {
	resp, err := a.svc.ListRelations(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Query) ListQuerySets(ctx context.Context, req *webapi.ListQuerySetsRequest) (*webapi.ListQuerySetsResponse, error) {
	resp, err := a.svc.ListQuerySets(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Query) ParseQuerySet(ctx context.Context, req *webapi.ParseQuerySetRequest) (*webapi.ParseQuerySetResponse, error) {
	resp, err := a.svc.ParseQuerySet(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Check) GetNamingConvention(ctx context.Context, req *webapi.GetNamingConventionRequest) (*webapi.GetNamingConventionResponse, error) {
	resp, err := a.svc.GetNamingConvention(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// Review adapts service.ReviewService to the generated Connect handler interface.
type Review struct {
	webapiconnect.UnimplementedReviewServiceHandler
	svc *service.ReviewService
}

// NewReview wraps svc for Connect.
func NewReview(svc *service.ReviewService) *Review { return &Review{svc: svc} }

func (a *Review) CreateReview(ctx context.Context, req *webapi.CreateReviewRequest) (*webapi.Review, error) {
	resp, err := a.svc.CreateReview(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Review) GetReview(ctx context.Context, req *webapi.GetReviewRequest) (*webapi.Review, error) {
	resp, err := a.svc.GetReview(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Review) ListReviews(ctx context.Context, req *webapi.ListReviewsRequest) (*webapi.ListReviewsResponse, error) {
	resp, err := a.svc.ListReviews(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Review) DeleteReview(ctx context.Context, req *webapi.DeleteReviewRequest) (*emptypb.Empty, error) {
	resp, err := a.svc.DeleteReview(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Review) GetReviewManifest(ctx context.Context, req *webapi.GetReviewManifestRequest) (*webapi.GetReviewManifestResponse, error) {
	resp, err := a.svc.GetReviewManifest(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Review) ListChecklists(ctx context.Context, req *webapi.ListChecklistsRequest) (*webapi.ListChecklistsResponse, error) {
	resp, err := a.svc.ListChecklists(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Review) RenderReviewReport(ctx context.Context, req *webapi.RenderReviewReportRequest) (*webapi.RenderReviewReportResponse, error) {
	resp, err := a.svc.RenderReviewReport(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// Project adapts service.ProjectService to the generated Connect handler interface.
type Project struct {
	webapiconnect.UnimplementedProjectServiceHandler
	svc *service.ProjectService
}

// NewProject wraps svc for Connect.
func NewProject(svc *service.ProjectService) *Project { return &Project{svc: svc} }

func (a *Project) GetProject(ctx context.Context, req *webapi.GetProjectRequest) (*webapi.Project, error) {
	resp, err := a.svc.GetProject(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Project) ListProjects(ctx context.Context, req *webapi.ListProjectsRequest) (*webapi.ListProjectsResponse, error) {
	resp, err := a.svc.ListProjects(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Project) CreateProject(ctx context.Context, req *webapi.CreateProjectRequest) (*webapi.Project, error) {
	resp, err := a.svc.CreateProject(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Project) UpdateProject(ctx context.Context, req *webapi.UpdateProjectRequest) (*webapi.Project, error) {
	resp, err := a.svc.UpdateProject(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Project) DeleteProject(ctx context.Context, req *webapi.DeleteProjectRequest) (*emptypb.Empty, error) {
	resp, err := a.svc.DeleteProject(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Project) CreateSeries(ctx context.Context, req *webapi.CreateSeriesRequest) (*webapi.Series, error) {
	resp, err := a.svc.CreateSeries(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Project) GetSeries(ctx context.Context, req *webapi.GetSeriesRequest) (*webapi.Series, error) {
	resp, err := a.svc.GetSeries(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Project) ListSeries(ctx context.Context, req *webapi.ListSeriesRequest) (*webapi.ListSeriesResponse, error) {
	resp, err := a.svc.ListSeries(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Project) UpdateSeries(ctx context.Context, req *webapi.UpdateSeriesRequest) (*webapi.Series, error) {
	resp, err := a.svc.UpdateSeries(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Project) DeleteSeries(ctx context.Context, req *webapi.DeleteSeriesRequest) (*emptypb.Empty, error) {
	resp, err := a.svc.DeleteSeries(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Project) ResolveDesign(ctx context.Context, req *webapi.ResolveDesignRequest) (*webapi.ResolveDesignResponse, error) {
	resp, err := a.svc.ResolveDesign(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// Design adapts service.DesignService to the generated Connect handler interface.
type Design struct {
	webapiconnect.UnimplementedDesignServiceHandler
	svc *service.DesignService
}

// NewDesign wraps svc for Connect.
func NewDesign(svc *service.DesignService) *Design { return &Design{svc: svc} }

func (a *Design) CreateDesign(ctx context.Context, req *webapi.CreateDesignRequest) (*webapi.Design, error) {
	resp, err := a.svc.CreateDesign(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) GetDesign(ctx context.Context, req *webapi.GetDesignRequest) (*webapi.Design, error) {
	resp, err := a.svc.GetDesign(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) ListDesigns(ctx context.Context, req *webapi.ListDesignsRequest) (*webapi.ListDesignsResponse, error) {
	resp, err := a.svc.ListDesigns(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) UpdateDesign(ctx context.Context, req *webapi.UpdateDesignRequest) (*webapi.Design, error) {
	resp, err := a.svc.UpdateDesign(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) DeleteDesign(ctx context.Context, req *webapi.DeleteDesignRequest) (*emptypb.Empty, error) {
	resp, err := a.svc.DeleteDesign(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) GetArtifact(ctx context.Context, req *webapi.GetArtifactRequest) (*webapi.Artifact, error) {
	resp, err := a.svc.GetArtifact(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) ListArtifacts(ctx context.Context, req *webapi.ListArtifactsRequest) (*webapi.ListArtifactsResponse, error) {
	resp, err := a.svc.ListArtifacts(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) UpdateArtifact(ctx context.Context, req *webapi.UpdateArtifactRequest) (*webapi.Artifact, error) {
	resp, err := a.svc.UpdateArtifact(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) BatchUpdateArtifacts(ctx context.Context, req *webapi.BatchUpdateArtifactsRequest) (*webapi.BatchUpdateArtifactsResponse, error) {
	resp, err := a.svc.BatchUpdateArtifacts(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) AddDesigns(ctx context.Context, req *webapi.AddDesignsRequest) (*webapi.AddDesignsResponse, error) {
	resp, err := a.svc.AddDesigns(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// GetPartsManifest answers what a design's parts hold (agni issue 2240).
func (a *Design) GetPartsManifest(ctx context.Context, req *webapi.GetPartsManifestRequest) (*webapi.PartsManifest, error) {
	resp, err := a.svc.GetPartsManifest(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// ListParts lists a design's parts (agni issue 2265).
func (a *Design) ListParts(ctx context.Context, req *webapi.ListPartsRequest) (*webapi.ListPartsResponse, error) {
	resp, err := a.svc.ListParts(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// GetPart answers one of a design's parts (agni issue 2265).
func (a *Design) GetPart(ctx context.Context, req *webapi.GetPartRequest) (*webapi.Part, error) {
	resp, err := a.svc.GetPart(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) ImportDesignFiles(ctx context.Context, req *webapi.ImportDesignFilesRequest) (*webapi.ImportDesignFilesResponse, error) {
	resp, err := a.svc.ImportDesignFiles(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) LinkArtifact(ctx context.Context, req *webapi.LinkArtifactRequest) (*webapi.Artifact, error) {
	resp, err := a.svc.LinkArtifact(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) UnlinkArtifact(ctx context.Context, req *webapi.UnlinkArtifactRequest) (*webapi.Artifact, error) {
	resp, err := a.svc.UnlinkArtifact(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// ImportDesign copies one commit of a GitHub repo into a stored design (agni issue 2036).
func (a *Design) ImportDesign(ctx context.Context, req *webapi.ImportDesignRequest) (*webapi.ImportDesignResponse, error) {
	resp, err := a.svc.ImportDesign(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// ListDesignRevisions lists the revisions of a design the server has read (agni issue 1725).
func (a *Design) ListDesignRevisions(ctx context.Context, req *webapi.ListDesignRevisionsRequest) (*webapi.ListDesignRevisionsResponse, error) {
	resp, err := a.svc.ListDesignRevisions(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) SyncDesign(ctx context.Context, req *webapi.SyncDesignRequest) (*webapi.SyncDesignResponse, error) {
	resp, err := a.svc.SyncDesign(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) DeleteArtifact(ctx context.Context, req *webapi.DeleteArtifactRequest) (*emptypb.Empty, error) {
	resp, err := a.svc.DeleteArtifact(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// Snapshot adapts service.SnapshotService to the generated Connect handler interface.
type Snapshot struct {
	webapiconnect.UnimplementedSnapshotServiceHandler
	svc *service.SnapshotService
}

// NewSnapshot wraps svc for Connect.
func NewSnapshot(svc *service.SnapshotService) *Snapshot { return &Snapshot{svc: svc} }

func (a *Snapshot) Ingest(ctx context.Context, req *webapi.IngestRequest) (*webapi.Snapshot, error) {
	resp, err := a.svc.Ingest(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Snapshot) GetSnapshot(ctx context.Context, req *webapi.GetSnapshotRequest) (*webapi.Snapshot, error) {
	resp, err := a.svc.GetSnapshot(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Snapshot) ListSnapshots(ctx context.Context, req *webapi.ListSnapshotsRequest) (*webapi.ListSnapshotsResponse, error) {
	resp, err := a.svc.ListSnapshots(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Snapshot) UpdateSnapshot(ctx context.Context, req *webapi.UpdateSnapshotRequest) (*webapi.Snapshot, error) {
	resp, err := a.svc.UpdateSnapshot(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Snapshot) DeleteSnapshot(ctx context.Context, req *webapi.DeleteSnapshotRequest) (*emptypb.Empty, error) {
	resp, err := a.svc.DeleteSnapshot(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Snapshot) UploadBlobs(ctx context.Context, req *webapi.UploadBlobsRequest) (*webapi.UploadBlobsResponse, error) {
	resp, err := a.svc.UploadBlobs(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// ViewerRoom adapts service.ViewerRoomService to the generated Connect handler interface. `agni
// serve` registers it only under --viewer-rooms (agni issue 1154), so it is not part of API.
type ViewerRoom struct {
	webapiconnect.UnimplementedViewerRoomServiceHandler
	svc *service.ViewerRoomService
}

// NewViewerRoom wraps svc for Connect.
func NewViewerRoom(svc *service.ViewerRoomService) *ViewerRoom { return &ViewerRoom{svc: svc} }

func (a *ViewerRoom) JoinViewerRoom(ctx context.Context, req *webapi.JoinViewerRoomRequest) (*webapi.JoinViewerRoomResponse, error) {
	resp, err := a.svc.JoinViewerRoom(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// Lexicon adapts service.LexiconService to the generated Connect handler interface.
type Lexicon struct {
	webapiconnect.UnimplementedLexiconServiceHandler
	svc *service.LexiconService
}

// NewLexicon wraps svc for Connect.
func NewLexicon(svc *service.LexiconService) *Lexicon { return &Lexicon{svc: svc} }

func (a *Lexicon) GetLexicon(ctx context.Context, req *webapi.GetLexiconRequest) (*webapi.GetLexiconResponse, error) {
	resp, err := a.svc.GetLexicon(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Lexicon) ExplainNet(ctx context.Context, req *webapi.ExplainNetRequest) (*webapi.ExplainNetResponse, error) {
	resp, err := a.svc.ExplainNet(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Lexicon) RenderConvention(ctx context.Context, req *webapi.RenderConventionRequest) (*webapi.RenderConventionResponse, error) {
	resp, err := a.svc.RenderConvention(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Lexicon) CompareLexicons(ctx context.Context, req *webapi.CompareLexiconsRequest) (*webapi.CompareLexiconsResponse, error) {
	resp, err := a.svc.CompareLexicons(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// ServerInfo adapts service.ServerInfoService to the generated Connect handler interface.
type ServerInfo struct {
	webapiconnect.UnimplementedServerServiceHandler
	svc *service.ServerInfoService
}

// NewServerInfo wraps a ServerInfoService.
func NewServerInfo(svc *service.ServerInfoService) *ServerInfo { return &ServerInfo{svc: svc} }

func (a *ServerInfo) GetServerInfo(ctx context.Context, req *webapi.GetServerInfoRequest) (*webapi.ServerInfo, error) {
	resp, err := a.svc.GetServerInfo(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) CreateReport(ctx context.Context, req *webapi.CreateReportRequest) (*webapi.Report, error) {
	resp, err := a.svc.CreateReport(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) GetReport(ctx context.Context, req *webapi.GetReportRequest) (*webapi.Report, error) {
	resp, err := a.svc.GetReport(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) ListReports(ctx context.Context, req *webapi.ListReportsRequest) (*webapi.ListReportsResponse, error) {
	resp, err := a.svc.ListReports(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Design) DeleteReport(ctx context.Context, req *webapi.DeleteReportRequest) (*emptypb.Empty, error) {
	resp, err := a.svc.DeleteReport(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// Pack adapts service.PackService to the generated Connect handler interface (agni issue 1704).
type Pack struct {
	webapiconnect.UnimplementedPackServiceHandler
	svc *service.PackService
}

// NewPack wraps svc for Connect.
func NewPack(svc *service.PackService) *Pack { return &Pack{svc: svc} }

func (a *Pack) CreatePack(ctx context.Context, req *webapi.CreatePackRequest) (*webapi.Pack, error) {
	resp, err := a.svc.CreatePack(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Pack) GetPack(ctx context.Context, req *webapi.GetPackRequest) (*webapi.Pack, error) {
	resp, err := a.svc.GetPack(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Pack) ListPacks(ctx context.Context, req *webapi.ListPacksRequest) (*webapi.ListPacksResponse, error) {
	resp, err := a.svc.ListPacks(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Pack) UpdatePack(ctx context.Context, req *webapi.UpdatePackRequest) (*webapi.Pack, error) {
	resp, err := a.svc.UpdatePack(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Pack) ImportPackFiles(ctx context.Context, req *webapi.ImportPackFilesRequest) (*webapi.Pack, error) {
	resp, err := a.svc.ImportPackFiles(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Pack) LinkPack(ctx context.Context, req *webapi.LinkPackRequest) (*webapi.Pack, error) {
	resp, err := a.svc.LinkPack(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Pack) UnlinkPack(ctx context.Context, req *webapi.UnlinkPackRequest) (*webapi.Pack, error) {
	resp, err := a.svc.UnlinkPack(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Pack) SyncPack(ctx context.Context, req *webapi.SyncPackRequest) (*webapi.SyncPackResponse, error) {
	resp, err := a.svc.SyncPack(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Pack) DeletePack(ctx context.Context, req *webapi.DeletePackRequest) (*emptypb.Empty, error) {
	resp, err := a.svc.DeletePack(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// Connection adapts service.ConnectionService to the generated Connect handler interface (agni issue
// 1724).
type Connection struct {
	webapiconnect.UnimplementedConnectionServiceHandler
	svc *service.ConnectionService
}

// NewConnection wraps svc for Connect.
func NewConnection(svc *service.ConnectionService) *Connection { return &Connection{svc: svc} }

func (a *Connection) CreateConnection(ctx context.Context, req *webapi.CreateConnectionRequest) (*webapi.Connection, error) {
	resp, err := a.svc.CreateConnection(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Connection) GetConnection(ctx context.Context, req *webapi.GetConnectionRequest) (*webapi.Connection, error) {
	resp, err := a.svc.GetConnection(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Connection) ListConnections(ctx context.Context, req *webapi.ListConnectionsRequest) (*webapi.ListConnectionsResponse, error) {
	resp, err := a.svc.ListConnections(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Connection) DeleteConnection(ctx context.Context, req *webapi.DeleteConnectionRequest) (*emptypb.Empty, error) {
	resp, err := a.svc.DeleteConnection(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

// RotateConnection replaces a sealed server connection's secret (agni issue 1802).
func (a *Connection) RotateConnection(ctx context.Context, req *webapi.RotateConnectionRequest) (*webapi.Connection, error) {
	out, err := a.svc.RotateConnection(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return out, nil
}

// Operation adapts service.OperationService to its Connect handler (agni issue 2318).
type Operation struct{ svc *service.OperationService }

// NewOperation wraps svc for Connect.
func NewOperation(svc *service.OperationService) *Operation { return &Operation{svc} }

func (a *Operation) GetOperation(ctx context.Context, req *webapi.GetOperationRequest) (*webapi.Operation, error) {
	resp, err := a.svc.GetOperation(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Operation) ListOperations(ctx context.Context, req *webapi.ListOperationsRequest) (*webapi.ListOperationsResponse, error) {
	resp, err := a.svc.ListOperations(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}

func (a *Operation) WaitOperation(ctx context.Context, req *webapi.WaitOperationRequest) (*webapi.Operation, error) {
	resp, err := a.svc.WaitOperation(ctx, req)
	if err != nil {
		return nil, toConnectErr(err)
	}
	return resp, nil
}
