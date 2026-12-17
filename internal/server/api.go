package server

import (
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"strings"

	"connectrpc.com/connect"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/version"
	"github.com/panyam/agni/readers/formats"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/immutable"
)

// API is the set of services one host serves over Connect. `agni serve` and the wasm engine both
// register through it, so the two cannot serve different lists of handlers. TableService holds no
// state, so it has no field here and every host serves it.
type API struct {
	Workspace *service.WorkspaceService
	Project   *service.ProjectService
	// Snapshot ingests designs, and every other service answers questions about them (agni issue
	// 1061). It must hold the same ProjectResolver as they do, or a question names a snapshot that
	// none of them holds.
	Snapshot   *service.SnapshotService
	DesignView *service.DesignViewService
	// Design serves the stored designs, "designs/{design}" (agni issue 1694). Nil serves an empty
	// catalog that refuses every write.
	Design *service.DesignService
	// RuleSet serves the stored rule sets, "rulesets/{rule_set}" (agni issue 2451). Nil serves none
	// and refuses every write.
	RuleSet *service.RuleSetService
	// PackDraft keeps the packs' and rule sets' drafts (agni issue 2422). Nil keeps them in memory,
	// over RuleSet, with no Try.
	PackDraft *service.PackDraftService
	// SymbolPack and Module serve "symbolPacks/{pack}" and "modules/{module}" (agni issue 2644). Nil
	// serves none, over PackDraft's drafts.
	SymbolPack *service.SymbolPackService
	Module     *service.ModuleService
	// BomMapping and PartList serve "bomMappings/{mapping}" and "partLists/{list}", and Lexicons keeps
	// "lexicons/{lexicon}" for LexiconService (agni issue 2677). Nil keeps none.
	BomMapping *service.BomMappingService
	PartList   *service.PartListService
	Lexicons   *service.KeptService
	// Operation answers the server's operations, "operations/{operation}" (agni issue 2318). Nil
	// answers an empty store.
	Operation *service.OperationService
	// Connection serves the sign-ins private sources are read through, "connections/{connection}"
	// (agni issue 1724). Nil serves none and refuses a write.
	Connection *service.ConnectionService
	Check      *service.CheckService
	Diff       *service.DiffService
	Query      *service.QueryService
	Review     *service.ReviewService
	// Mark keeps marks and acknowledgements under --store (agni issue 2397). Nil answers every mark
	// method UNIMPLEMENTED, as the browser engine does.
	Mark *service.MarkService
	// Info answers ServerService.GetServerInfo (agni issue 1629). Nil answers this build's version and
	// the snapshot features alone, as the browser engine does.
	Info *service.ServerInfoService
	// Timing times the requests that ask, and logs the slow ones (agni issue 914). Its zero value
	// still answers a request that asks with the Agni-Timing header.
	Timing Timing
	// AnswerCache keeps DesignViewService's immutable answers and their brotli copies. Nil makes one
	// with NewAnswerCache. A host that reports what it holds passes its own (agni issue 2207).
	AnswerCache *immutable.Cache
	// PartTokenKey checks the tokens a fetch of /parts/{hash} carries. It is the key DesignView's
	// WithPartTokens signs them with. Nil refuses every fetch of a part.
	PartTokenKey []byte
	// Hooks run inside Timing around every service's requests, so a host can act on what a request
	// names. `agni serve` warms a design's browser-engine seed this way (agni issue 1572).
	Hooks []connect.Interceptor
}

// Register mounts every service on mux and returns the paths it registered, in a fixed order.
// queryOpts apply to the services that evaluate queries (check, query, review). A deployment's
// query budget attaches to those services.
func (a API) Register(mux *http.ServeMux, queryOpts ...connect.HandlerOption) []string {
	var paths []string
	add := func(p string, h http.Handler) {
		mux.Handle(p, h)
		paths = append(paths, p)
	}
	// Timing wraps every handler, outermost, so a request's total includes the budget's own work.
	timed := connect.WithHandlerOptions(
		connect.WithInterceptors(append([]connect.Interceptor{a.Timing.Interceptor(), refreshedHeader(), stampMemo()}, a.Hooks...)...),
		fastGzip(),
	)
	// CodedErrors goes last, so it runs inside every other interceptor (agni issue 2448).
	queried := append(append([]connect.HandlerOption{timed}, queryOpts...), CodedErrors())
	timed = connect.WithHandlerOptions(timed, CodedErrors())
	// A service the host left nil answers UNIMPLEMENTED, rather than a wrapper calling a nil service
	// and panicking in the handler (agni issue 1753).
	add(pick(a.Workspace == nil, func() (string, http.Handler) {
		return webapiconnect.NewWorkspaceServiceHandler(webapiconnect.UnimplementedWorkspaceServiceHandler{}, timed)
	}, func() (string, http.Handler) {
		return webapiconnect.NewWorkspaceServiceHandler(a.Workspace, timed)
	}))
	add(pick(a.Project == nil, func() (string, http.Handler) {
		return webapiconnect.NewProjectServiceHandler(webapiconnect.UnimplementedProjectServiceHandler{}, timed)
	}, func() (string, http.Handler) {
		return webapiconnect.NewProjectServiceHandler(a.Project, timed)
	}))
	add(pick(a.Snapshot == nil, func() (string, http.Handler) {
		return webapiconnect.NewSnapshotServiceHandler(webapiconnect.UnimplementedSnapshotServiceHandler{}, timed)
	}, func() (string, http.Handler) {
		return webapiconnect.NewSnapshotServiceHandler(a.Snapshot, timed)
	}))
	add(pick(a.DesignView == nil, func() (string, http.Handler) {
		return webapiconnect.NewDesignViewServiceHandler(webapiconnect.UnimplementedDesignViewServiceHandler{}, timed)
	}, func() (string, http.Handler) {
		p, h := webapiconnect.NewDesignViewServiceHandler(NewDesignView(a.DesignView), timed)
		answers := a.AnswerCache
		if answers == nil {
			answers = NewAnswerCache(nil)
		}
		return p, answers.Wrap(h)
	}))
	// A board's parts are fetched by key over plain HTTP, outside Connect, so a part streams from its
	// store rather than being marshalled into an answer (agni issue 2196).
	if a.DesignView != nil {
		mux.Handle(PartsPath, partsHandler(a.DesignView, a.PartTokenKey))
	}
	design := a.Design
	if design == nil {
		design = service.NewDesignService(nil, nil)
	}
	add(webapiconnect.NewDesignServiceHandler(design, timed))
	mux.Handle(RawPartPath, rawPartHandler(design))
	operation := a.Operation
	if operation == nil {
		operation = service.NewOperationService(service.NewMemoryOperations())
	}
	add(webapiconnect.NewOperationServiceHandler(operation, timed))
	ruleSet := a.RuleSet
	if ruleSet == nil {
		ruleSet = service.NewRuleSetService(nil)
	}
	add(webapiconnect.NewRuleSetServiceHandler(ruleSet, timed))
	drafts := a.PackDraft
	if drafts == nil {
		drafts = service.NewPackDraftService(nil, ruleSet)
	}
	add(webapiconnect.NewPackDraftServiceHandler(drafts, timed))
	symbolPacks, modules := a.SymbolPack, a.Module
	if symbolPacks == nil {
		symbolPacks = service.NewSymbolPackService(service.NewSymbolPackKeeper(nil, nil), drafts)
	}
	if modules == nil {
		modules = service.NewModuleService(service.NewModuleKeeper(nil, nil), drafts)
	}
	add(webapiconnect.NewSymbolPackServiceHandler(symbolPacks, timed))
	add(webapiconnect.NewModuleServiceHandler(modules, timed))
	// BOM mappings and part lists are edited through drafts of their own (agni issue 2677).
	bomMappings, partLists, lexicons := a.BomMapping, a.PartList, a.Lexicons
	if bomMappings == nil {
		bomMappings = service.NewBomMappingService(service.NewBomMappingKeeper(nil, nil), drafts)
	}
	if partLists == nil {
		partLists = service.NewPartListService(service.NewPartListKeeper(nil, nil), drafts)
	}
	if lexicons == nil {
		lexicons = service.NewLexiconKeeper(nil, nil)
	}
	add(webapiconnect.NewBomMappingServiceHandler(bomMappings, timed))
	add(webapiconnect.NewPartListServiceHandler(partLists, timed))
	// A rule set's parts are edited through its drafts the same way (agni issue 2647).
	edgeClasses, groupKinds, asserts := service.NewRuleSetPartServices(drafts)
	add(webapiconnect.NewRuleSetEdgeClassServiceHandler(edgeClasses, timed))
	add(webapiconnect.NewRuleSetGroupKindServiceHandler(groupKinds, timed))
	add(webapiconnect.NewRuleSetAssertServiceHandler(asserts, timed))
	conns := a.Connection
	if conns == nil {
		conns = service.NewConnectionService(nil, nil)
	}
	add(webapiconnect.NewConnectionServiceHandler(conns, timed))
	add(pick(a.Check == nil, func() (string, http.Handler) {
		return webapiconnect.NewCheckServiceHandler(webapiconnect.UnimplementedCheckServiceHandler{}, queried...)
	}, func() (string, http.Handler) {
		return webapiconnect.NewCheckServiceHandler(a.Check, queried...)
	}))
	// The lexicon questions run the check service's catalog over its loader, so they are built from
	// the check service. A field would let a host fill in a different catalog (agni issue 1266).
	add(pick(a.Check == nil, func() (string, http.Handler) {
		return webapiconnect.NewLexiconServiceHandler(webapiconnect.UnimplementedLexiconServiceHandler{}, queried...)
	}, func() (string, http.Handler) {
		return webapiconnect.NewLexiconServiceHandler(service.NewLexiconService(a.Check).WithStore(lexicons, drafts), queried...)
	}))
	// The property questions also run the check service's catalog over its loader (agni issue 2420).
	add(pick(a.Check == nil, func() (string, http.Handler) {
		return webapiconnect.NewPropertyServiceHandler(webapiconnect.UnimplementedPropertyServiceHandler{}, queried...)
	}, func() (string, http.Handler) {
		return webapiconnect.NewPropertyServiceHandler(service.NewPropertyService(a.Check), queried...)
	}))
	add(pick(a.Diff == nil, func() (string, http.Handler) {
		return webapiconnect.NewDiffServiceHandler(webapiconnect.UnimplementedDiffServiceHandler{}, timed)
	}, func() (string, http.Handler) { return webapiconnect.NewDiffServiceHandler(a.Diff, timed) }))
	add(webapiconnect.NewTableServiceHandler(service.TableService{}, timed))
	add(pick(a.Query == nil, func() (string, http.Handler) {
		return webapiconnect.NewQueryServiceHandler(webapiconnect.UnimplementedQueryServiceHandler{}, queried...)
	}, func() (string, http.Handler) {
		return webapiconnect.NewQueryServiceHandler(a.Query, queried...)
	}))
	add(pick(a.Review == nil, func() (string, http.Handler) {
		return webapiconnect.NewReviewServiceHandler(webapiconnect.UnimplementedReviewServiceHandler{}, queried...)
	}, func() (string, http.Handler) {
		return webapiconnect.NewReviewServiceHandler(a.Review, queried...)
	}))
	add(pick(a.Mark == nil, func() (string, http.Handler) {
		return webapiconnect.NewMarkServiceHandler(webapiconnect.UnimplementedMarkServiceHandler{}, queried...)
	}, func() (string, http.Handler) {
		return webapiconnect.NewMarkServiceHandler(a.Mark, queried...)
	}))
	info := a.Info
	if info == nil {
		info = &service.ServerInfoService{Version: version.Version()}
	}
	add(webapiconnect.NewServerServiceHandler(info, timed))
	return paths
}

// SnapshotRefreshedHeader is the response header naming the tiers a refreshed snapshot found changed,
// comma-separated, when a question read a snapshot again rather than refusing it as stale (agni issue
// 1639). A snapshot refreshes only when its definition sets refresh.
const SnapshotRefreshedHeader = "Agni-Snapshot-Refreshed"

// refreshedHeader records refreshes while a request runs, and names what changed in the response.
func refreshedHeader() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			ctx, rs := service.WithRefreshes(ctx)
			resp, err := next(ctx, req)
			if changed := rs.Changed(); resp != nil && len(changed) > 0 {
				resp.Header().Set(SnapshotRefreshedHeader, strings.Join(changed, ", "))
			}
			return resp, err
		}
	}
}

// stampMemo puts a stamp memo on each request, so every kept read the request checks stamps a file
// once (formats.WithStampMemo, agni issue 2724).
func stampMemo() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			return next(formats.WithStampMemo(ctx), req)
		}
	}
}

// pick builds a service's handler with none when the host left the service nil, and with some
// otherwise.
func pick(nilService bool, none, some func() (string, http.Handler)) (string, http.Handler) {
	if nilService {
		return none()
	}
	return some()
}

// fastGzip compresses answers at gzip's fastest level (agni issue 2044). Connect's default level took
// 71 ms on Jetson's 7.6 MB board answer and level 1 took 38 ms, for 3.1 MB against 2.6 MB. Level 1
// drew Jetson's reload sooner at every network speed measured, from a local socket to 50 Mbps.
func fastGzip() connect.HandlerOption {
	return connect.WithCompression("gzip",
		func() connect.Decompressor { return &gzip.Reader{} },
		func() connect.Compressor {
			w, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
			return w
		})
}
