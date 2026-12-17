package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/panyam/agni/core/num"
	"github.com/panyam/goapplib/storage/mounts"
	"slices"
	"strconv"
	"strings"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/query"
	"github.com/panyam/agni/core/results"
	"github.com/panyam/agni/core/review"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/stdlib/profiles"
	"github.com/panyam/agni/stdlib/rules/intent"
	"google.golang.org/protobuf/types/known/emptypb"
)

// ErrReviewStoreNotConfigured is returned by every review resource method when the server was started
// without a review store. It is its own sentinel, like ErrNativeNotEnabled and ErrExtractNotEnabled,
// so the transport maps it to failed-precondition rather than invalid-argument. The request was
// fine, and the deployment lacks the store.
var ErrReviewStoreNotConfigured = errors.New("no review store configured")

// ReviewLoader is the narrow file surface ReviewService needs, defined at the point of use as a
// subset of service.Loader plus Manifest. It reads the netlist design, an optional separate board
// export (WS3-089) and a stored checklist manifest, each resolved inside a mount by the impl and never
// as a host path (C22).
//
// Manifest is NOT on the run path (WS9-050). CreateReview takes the checklist as a value, so only
// GetReviewManifest calls it.
type ReviewLoader interface {
	Design(ctx context.Context, uri mounts.URI, opts ...ReadOption) (*ir.Design, error)
	Board(ctx context.Context, uri mounts.URI) (*geom.BoardGeometry, error)
	Manifest(ctx context.Context, uri mounts.URI) (review.Manifest, error)
	// DesignHash returns the design's identity, "sha256:<hex>" over every file in the folder that holds
	// its entry (fshost.FileSetHash, agni issue 1498). That hash is the revision identity.
	// A stored run records it so a document is never re-read against a design that has since
	// changed. It is on the loader because hashing reads bytes and this package does no I/O (C13/C22).
	//
	// An unreadable design is NOT an error, since the run already succeeded. Return ("", nil), which
	// DesignRef.content_hash allows.
	DesignHash(ctx context.Context, uri mounts.URI) (string, error)
}

// ReviewEnv holds the deployment-level provenance of a stored run. It names which overlay tiers were
// composed into this service's catalog, and which build produced the document.
//
// It is injected rather than derived because a composed catalog cannot answer "were profiles
// attached", since an overlay profile is just another rule in it. See
// docsite/content/architecture/checks-contract.md#provenance-is-read-off-the-resolved-overlay.
type ReviewEnv struct {
	// ProducerVersion is the engine build identity (version.Version() at the entrypoint).
	ProducerVersion string
	// Profiles reports that --profile-path overlay profiles were composed into the catalog.
	Profiles bool
	// Intent reports that a --intent-path design-intent declaration was composed into the catalog.
	Intent bool
}

// ReviewService runs a review checklist manifest over one or more designs, the transport-neutral
// analogue of `agni review` (WS9-047). The catalog, the profile presence index and the datasheet
// provider are design-INDEPENDENT and injected once, as CheckService receives its catalog and specs.
// Only the Model and its presence/scope closures are per design. It knows no transport (C13).
type ReviewService struct {
	// projects plays the same role as on CheckService; see ProjectResolver.
	projects *ProjectResolver
	// boardParts gives a snapshot's board as parts, nil when the host reads the board itself (agni
	// issue 2302). See WithBoardParts.
	boardParts BoardPartsReader
	// sheetParts places answers on sheets from a snapshot's sheet index part, nil when the host
	// reads the drawing (agni issue 2334). See WithSheetParts.
	sheetParts SheetPartsReader
	loader     ReviewLoader
	catalog    *check.Catalog
	// byName is every profile (built-in + overlay) keyed by Name, for the interface-absence check that
	// marks a profile item not-applicable when its interface is absent from the design.
	byName map[string][]profiles.Profile
	// specs is the datasheet knowledge base. The params join reads it (WS10-003). It is nil without
	// --params.
	specs param.ParamProvider
	// store persists runs (WS9-053). Nil makes the four resource methods refuse up front, rather than
	// a create running the full sweep and dropping the result.
	store ReviewStore
	env   ReviewEnv
	// baseConvention is the catalog source name of the deployment's --conventions default, "" when
	// there is none. A request's own convention replaces it, as on CheckService.
	baseConvention string
}

// NewReviewService returns a ReviewService over the given loader, review store, composed rule
// catalog, profile presence index, and optional datasheet provider (nil when no corpus is wired).
//
// store may be nil, which disables the review resource methods; pass a MemReviewStore for a caller
// that wants runs without persisting them, as `agni review` does.
func NewReviewService(loader ReviewLoader, store ReviewStore, catalog *check.Catalog, byName map[string][]profiles.Profile, specs param.ParamProvider, env ReviewEnv, baseConvention string, projects *ProjectResolver) *ReviewService {
	projects = orEmptyResolver(projects)
	return &ReviewService{loader: loader, store: store, catalog: catalog, byName: byName, specs: specs, env: env, baseConvention: baseConvention, projects: projects}
}

// WithBoardParts has the service's reviews read a board from its parts when r serves them (agni
// issue 2302), rather than restoring the parsed board. nil reads the board.
func (s *ReviewService) WithBoardParts(r BoardPartsReader) *ReviewService {
	s.boardParts = r
	return s
}

// WithSheetParts has the service place its reviews' findings on sheets from a snapshot's sheet index part when
// r serves it (agni issue 2334), rather than restoring the drawing. nil reads the drawing.
func (s *ReviewService) WithSheetParts(r SheetPartsReader) *ReviewService {
	s.sheetParts = r
	return s
}

// requirementKnown reports whether req can name a requirement of profile. A profile name byName does
// not hold answers true, since review resolves an unknown profile on its own terms.
//
// A registered requirement TYPE the profile does not declare also answers true. The item then reads
// not-automated, which is accurate, since the profile has no such check. Anything else is a key no
// profile could carry, a typo, and fails the manifest (agni issue 143).
func requirementKnown(byName map[string][]profiles.Profile) func(profile, req string) bool {
	return func(profile, req string) bool {
		ps, ok := byName[profile]
		if !ok || slices.Contains(profiles.RequirementTypes(), req) {
			return true
		}
		for _, p := range ps {
			for _, r := range p.Requirements {
				if r.Key() == req {
					return true
				}
			}
		}
		return false
	}
}

// reviewStore returns the configured store or ErrReviewStoreNotConfigured. Every resource method
// goes through it.
func (s *ReviewService) reviewStore() (ReviewStore, error) {
	if s.store == nil {
		return nil, ErrReviewStoreNotConfigured
	}
	return s.store, nil
}

// CreateReview runs the checklist against the design and persists the result (WS9-053). The run is
// all-or-nothing, so an invalid manifest, an unreadable design, or a board_ref at a file with no board
// geometry is an error and nothing is stored.
//
// The checklist arrives as a VALUE (WS9-050) and is validated here rather than trusted. A manifest
// that never passed through review.Load has had no parser enforce its rules, and an item carrying two
// mutually-exclusive bindings would otherwise score a check its author did not ask for.
//
// The stored document is a self-contained CheckResults, the same one `agni review --results-out`
// writes. It holds the checklist SNAPSHOT rather than its name
// (docsite/content/architecture/web-services.md).
func (s *ReviewService) CreateReview(ctx context.Context, req *webapi.CreateReviewRequest) (*webapi.Review, error) {
	return withPartRun(ctx, func(ctx context.Context) (*webapi.Review, error) { return s.createReview(ctx, req) })
}

func (s *ReviewService) createReview(ctx context.Context, req *webapi.CreateReviewRequest) (*webapi.Review, error) {
	parent, err := reviewParent(req.GetParent())
	if err != nil {
		return nil, err
	}
	if req.GetSnapshot() == "" {
		return nil, fmt.Errorf("%w: CreateReview needs a snapshot", ErrInvalidArgument)
	}
	ctx, snap, err := s.projects.Snapshot(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	designURI := snap.Design
	// A validate_only run is never stored, so it needs no store, and a server started without
	// --store still answers it.
	var store ReviewStore
	if !req.GetValidateOnly() {
		if store, err = s.reviewStore(); err != nil {
			return nil, err
		}
	}
	if req.GetManifest() == nil {
		return nil, fmt.Errorf("%w: CreateReview needs a manifest (resolve a stored one with GetReviewManifest)", ErrInvalidArgument)
	}
	man := ManifestFromProto(req.GetManifest())
	if err := review.ValidateStructure(man); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidArgument, err)
	}
	// The snapshot's overlay was composed when it was ingested, before the design was read, because
	// net roles are resolved at ingestion and its lexicon has to reach the read (WS3-102).
	ov := snap.Overlay
	// The manifest's inline queries compile against the review's own vocabulary. That vocabulary
	// includes the design's project library and any library sent with the request (agni issues 779,
	// 788). So a query naming a house member validates here exactly as it will run.
	vocab, err := ov.Registry()
	if err != nil {
		return nil, err
	}
	// A requirement is checked against the run's own profiles, overlay included, so a typo'd one fails
	// here rather than reading not-automated (agni issue 143).
	if err := review.Validate(man, review.WithVocabulary(vocab), review.WithRequirementKnown(requirementKnown(ov.ProfileIndex(s.byName)))); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidArgument, err)
	}
	// The review reads the snapshot's tiers, as CheckDesign does. So a review in the browser scores
	// against the board the design declares, as the CLI's does (agni issues 646, 656; C32).
	netlistURI, boardURI := snap.Netlist, snap.Board
	// The budget reaches every checklist query through ctx (agni issue 792). An item past it reads
	// inconclusive and names the budget, and the others still answer.
	loader := LoaderOr(snap, s.loader)
	external, err := externalReports(req.GetExternal())
	if err != nil {
		return nil, err
	}
	rep, cat, m, err := s.runOne(query.NarrowBudget(ctx, req.GetWorkBudget()), loader, netlistURI, boardURI, boardPartsFor(s.boardParts, snap), man, req.GetRatifiedFloor(), ov, external)
	if err != nil {
		return nil, err
	}
	// A review whose parts could not fit is refused before it is stored (agni issue 2302).
	if run := partRunOf(ctx); run != nil && run.refusal() != nil {
		return nil, run.refusal()
	}
	unexpanded := m.UnexpandedHierarchy()
	areas := reviewAreaProtos(rep)
	// Each finding names the sheets its subject is drawn on, as CheckDesign's do, so the Review panel
	// opens the right sheet on a click and says why when there is none (agni issue 1132).
	if gl, ok := loader.(GeometryLoader); ok {
		src := sheetsOf(ctx, s.sheetParts, snap, func() (*geom.SchematicGeometry, bool) {
			return snapGeometry(ctx, gl, snap, ov.ReadOptions()...)
		})
		var board *boardIndex
		if bl, ok := loader.(interface {
			Board(context.Context, mounts.URI) (*geom.BoardGeometry, error)
		}); ok {
			board = locateBoard(ctx, bl, snap, m, s.boardParts)
		}
		annotateSheets(reviewFindings(areas), src, m, board)
	}
	// The hash is provenance, not a precondition, so an unreadable source records no hash. It is taken
	// from the NETLIST tier the run scored, not the request's URI, because a design folder does not hash.
	hash, err := LoaderOr(snap, s.loader).DesignHash(ctx, netlistURI)
	if err != nil {
		hash = ""
	}
	doc := &checkspb.CheckResults{
		Meta: &checkspb.ResultsMeta{
			Schema:          results.Schema,
			Producer:        results.Producer,
			ProducerVersion: s.env.ProducerVersion,
			// A native run records what it could NOT check as well as what it found. See
			// docsite/content/architecture/checks-contract.md#the-outcome-vocabulary-names-every-way-a-question-went-unanswered.
			CoverageAxis: true,
			// Who asked, when the server authenticates its callers (agni issue 1627).
			CreatedBy: CallerFrom(ctx).Subject,
		},
		// The design records what the read left out, so the checklist page rendered from this
		// document says so (agni issue 717).
		Design: &checkspb.DesignRef{Source: designURI.String(), ContentHash: hash, UnexpandedHierarchy: unexpanded},
		// Provenance is read off this run's RESOLVED overlay, not this service's startup config. The
		// startup config describes the deployment rather than the run. See
		// docsite/content/architecture/checks-contract.md#provenance-is-read-off-the-resolved-overlay.
		Run: RunConfigProto(ov.Provenance(RunProvenance{
			Params:      s.specs != nil,
			Profiles:    s.env.Profiles,
			Intent:      s.env.Intent,
			Conventions: snap.Config.GetConfig().GetConventions().GetName(),
		}), req.GetRatifiedFloor()),
		// This catalog snapshot was composed for THIS run, overlay included, not the service's base.
		Catalog:          results.RuleRecords(cat.Rules()),
		Manifest:         man.Name,
		ManifestSnapshot: req.GetManifest(),
		Areas:            areas,
	}
	if store == nil {
		return ReviewOf("", doc), nil
	}
	name, createdAt, err := store.Create(ctx, parent, doc)
	if err != nil {
		return nil, err
	}
	doc.Meta.CreatedAt = createdAt
	return ReviewOf(name, doc), nil
}

// ListChecklists answers which checklists the design's project declares, inherited ones included (agni
// issue 859). It reads the project through the same resolver as CreateReview's overlay, and it opens
// no file. So it serves a host with no filesystem, as CreateReview does. See
// ProjectResolver.Checklists for what an absent project and an empty one each answer.
//
// A snapshot read under packs lists the packs' checklists first, as PackChecklists orders them, so
// its default is the one `agni review --pack` runs. The project's checklists follow, less any a pack
// replaces by name (agni issue 1851).
func (s *ReviewService) ListChecklists(ctx context.Context, req *webapi.ListChecklistsRequest) (*webapi.ListChecklistsResponse, error) {
	ctx, snap, err := s.projects.Snapshot(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	lists, project, err := snap.ProjectsOr(s.projects).Checklists(ctx, snap.Design)
	if err != nil {
		return nil, err
	}
	if packed, _ := PackChecklists(snap.Packs); len(packed) > 0 {
		for _, c := range lists {
			if !slices.ContainsFunc(packed, func(p *webapi.NamedChecklist) bool { return p.GetName() == c.GetName() }) {
				packed = append(packed, c)
			}
		}
		lists = packed
	}
	return &webapi.ListChecklistsResponse{Project: project, Checklists: lists}, nil
}

// ReviewOf is the Review resource for a stored document, with its summary computed from the
// document's item outcomes (agni issue 734). Every rpc returning a review builds it here, so the
// summary is never stored and a document written before the field existed answers with one. The CLI
// uses it too, for a document it read from a file.
func ReviewOf(name string, doc *checkspb.CheckResults) *webapi.Review {
	var outcomes []review.Outcome
	for _, a := range doc.GetAreas() {
		for _, it := range a.GetItems() {
			outcomes = append(outcomes, review.Outcome(it.GetOutcome()))
		}
	}
	t := review.TallyOf(outcomes...)
	return &webapi.Review{Name: name, Results: doc, Summary: &webapi.ReviewSummary{
		Total: num.Int32(t.Total), Covered: num.Int32(t.Covered()), Answered: num.Int32(t.Answered()),
		Pass: num.Int32(t.Pass), Fail: num.Int32(t.Fail), Provisional: num.Int32(t.Provisional),
		CoveredExternally: num.Int32(t.CoveredExternally),
	}}
}

// GetReview returns a stored run. It reads only the store, so neither the design nor the checklist
// it was about needs to still exist.
func (s *ReviewService) GetReview(ctx context.Context, req *webapi.GetReviewRequest) (*webapi.Review, error) {
	store, err := s.reviewStore()
	if err != nil {
		return nil, err
	}
	doc, err := store.Get(ctx, req.GetName())
	if err != nil {
		return nil, err
	}
	return ReviewOf(req.GetName(), doc), nil
}

// ListReviews returns stored runs newest first, paginated, optionally narrowed to one project and to
// one design.
//
// An empty parent lists EVERY run, parented or not.
func (s *ReviewService) ListReviews(ctx context.Context, req *webapi.ListReviewsRequest) (*webapi.ListReviewsResponse, error) {
	store, err := s.reviewStore()
	if err != nil {
		return nil, err
	}
	parent, err := reviewParent(req.GetParent())
	if err != nil {
		return nil, err
	}
	design, err := parseReviewFilter(req.GetFilter())
	if err != nil {
		return nil, err
	}
	docs, names, next, err := store.List(ctx, parent, int(req.GetPageSize()), req.GetPageToken(), design)
	if err != nil {
		return nil, err
	}
	resp := &webapi.ListReviewsResponse{NextPageToken: next}
	for i, doc := range docs {
		resp.Reviews = append(resp.Reviews, ReviewOf(names[i], doc))
	}
	return resp, nil
}

// DeleteReview removes a stored run. Deleting an absent run is ErrNotFound, so a client acting on a
// stale listing is told.
func (s *ReviewService) DeleteReview(ctx context.Context, req *webapi.DeleteReviewRequest) (*emptypb.Empty, error) {
	store, err := s.reviewStore()
	if err != nil {
		return nil, err
	}
	if err := store.Delete(ctx, req.GetName()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

// parseReviewFilter reads the one supported AIP-160 filter, `design="..."`, returning the design or
// "" for an empty filter.
//
// An unsupported filter is an ERROR rather than an ignored argument. A client that believed it had
// narrowed to its own board and got every board's runs would read another team's failures as its own.
func parseReviewFilter(filter string) (string, error) {
	f := strings.TrimSpace(filter)
	if f == "" {
		return "", nil
	}
	value, ok := strings.CutPrefix(f, "design=")
	if !ok {
		return "", fmt.Errorf("%w: filter %q is not supported; the only supported filter is design=\"<ref>\"", ErrInvalidArgument, filter)
	}
	value = strings.TrimSpace(value)
	if unquoted, err := strconv.Unquote(value); err == nil {
		value = unquoted
	}
	if value == "" {
		return "", fmt.Errorf("%w: filter %q names an empty design", ErrInvalidArgument, filter)
	}
	return value, nil
}

// GetReviewManifest resolves a stored checklist into the value CreateReview takes. No other method
// in this service reads a file. So a caller already holding a manifest never triggers it, and a host
// with no filesystem need not serve it.
//
// It validates before returning, so a malformed checklist is reported here with the item that is
// wrong rather than at scoring time.
func (s *ReviewService) GetReviewManifest(ctx context.Context, req *webapi.GetReviewManifestRequest) (*webapi.GetReviewManifestResponse, error) {
	if req.GetUri() == "" {
		return nil, fmt.Errorf("%w: GetReviewManifest needs a uri", ErrInvalidArgument)
	}
	u, err := ParseArtifactURI(req.GetUri())
	if err != nil {
		return nil, err
	}
	man, err := s.loader.Manifest(ctx, u)
	if err != nil {
		return nil, ClassifyLoadErr(err)
	}
	// This checks structure only. A stored manifest is described with no design in view, so there is
	// no run vocabulary to compile its queries against. CreateReview compiles them against its own
	// run's vocabulary.
	if err := review.ValidateStructure(man); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidArgument, err)
	}
	return &webapi.GetReviewManifestResponse{Manifest: ManifestProto(man)}, nil
}

// runOne builds one design's Model (netlist, optional separate board tier, the shared params tier)
// and runs the manifest over it. The board tier is read from board_ref, so a netlist entry can attach
// a separate confidential board export (WS3-089); an override that reads no board is an error.
//
// It returns the per-request catalog, overlay spliced on, because the stored document records the
// rules that ACTUALLY ran.
func (s *ReviewService) runOne(ctx context.Context, loader ReviewLoader, designURI, boardURI mounts.URI, parts modelBoardParts, man review.Manifest, floor float64, ov Overlay, external []review.ExternalReport) (review.Report, *check.Catalog, check.Model, error) {
	m, _, err := buildModelCachedTier(ctx, loader, designURI, boardURI, ov, s.specs, ReadBoard, parts)
	if err != nil {
		return review.Report{}, nil, nil, err
	}
	cat, err := ov.Catalog(s.catalog)
	if err != nil {
		return review.Report{}, nil, nil, err
	}
	vocab, err := ov.Registry()
	if err != nil {
		return review.Report{}, nil, nil, err
	}
	// The gate reads the run's own profiles. So when a project profile re-binds a built-in's signals,
	// the presence gate asks about the project's profile (agni issue 833).
	present, scope, compScope := reviewClosures(m, ov.ProfileIndex(s.byName))
	rep, err := review.Run(ctx, review.RunParams{
		Model: m, Catalog: cat, Manifest: man, Design: designURI.String(),
		Present: present, Scope: scope, CompScope: compScope, RatifiedFloor: floor,
		// intent.Emits narrows the intent/ prefix to the compiler's name space, so a pre-bound intent
		// rule that has not shipped reads not-automated rather than needs-design-intent (WS3-098).
		// Injected to keep `review` decoupled from `intent`.
		IntentRuleKnown: intent.Emits,
		Vocabulary:      vocab,
		External:        external,
		// The run's convention, resolved the way its provenance records it (C25), so an item bound to a
		// convention rule reads needs-config only when no convention reached the run (agni issue 159).
		Conventions: conventionNames(ov.Provenance(RunProvenance{Conventions: s.baseConvention}).Conventions),
	})
	if err != nil {
		return review.Report{}, nil, nil, err
	}
	return rep, cat, m, nil
}

// conventionNames wraps a run's one convention name as the list review.RunParams takes, empty when
// the run loaded none.
func conventionNames(name string) []string {
	if name == "" {
		return nil
	}
	return []string{name}
}

// externalReports converts the request's imported reports for review.Run (agni issue 152). A
// document with no producer is refused, because no external binding could ever match it, and the
// items naming its tool would read needs-data with the report sitting in the request.
func externalReports(docs []*checkspb.CheckResults) ([]review.ExternalReport, error) {
	out := make([]review.ExternalReport, 0, len(docs))
	for i, d := range docs {
		producer := d.GetMeta().GetProducer()
		if producer == "" {
			return nil, fmt.Errorf("%w: external report %d names no producer (write it with `agni import-results`)", ErrInvalidArgument, i+1)
		}
		r := review.ExternalReport{Producer: producer, Version: d.GetMeta().GetProducerVersion()}
		for _, f := range d.GetFindings() {
			r.Findings = append(r.Findings, FindingFromProto(f))
		}
		for _, sk := range d.GetSkipped() {
			if r.Skipped == nil {
				r.Skipped = map[string]string{}
			}
			r.Skipped[sk.GetName()] = sk.GetReason()
		}
		out = append(out, r)
	}
	return out, nil
}

// reviewClosures builds the presence and scope closures a review run needs over a design's Model and
// the profile index. present marks an item bound to a known-but-absent interface not-applicable, and
// scope/compScope filter a scoped binding's findings to the interface's nets/parts (WS3-058/083).
// Keeping them here keeps `review` decoupled from `profiles` (WS9-048).
func reviewClosures(m check.Model, byName map[string][]profiles.Profile) (review.PresenceFunc, review.ScopeFunc, review.CompScopeFunc) {
	present := func(name string) (review.Presence, bool) {
		ps, ok := byName[name]
		if !ok {
			return review.IfaceAbsent, false // unknown interface, so leave the item running
		}
		// The interface evaluates when a component declares its host, or when its signal convention is
		// in use AND the completeness rule can anchor. The profile's rules apply the same preconditions
		// (WS3-090, WS3-099). The host path needs no anchor because hostIncompleteRule anchors on the
		// declared component.
		for _, p := range ps {
			if profiles.HostDeclared(m, p) || (profiles.InUse(m, p) && profiles.Anchored(m, p)) {
				return review.IfacePresent, true
			}
		}
		// In use but unanchored. The interface is named to the convention, yet the completeness rule has
		// nothing to hang on, so it is neither absent nor checkable under this naming (WS3-099).
		for _, p := range ps {
			if profiles.InUse(m, p) {
				return review.IfaceConventionUnmatched, true
			}
		}
		// Not strictly evaluable. Imagine a host-bound interface that IS named on the board, with its
		// host annotated nowhere. That interface is host-unsatisfied, which reads not-automated. With no
		// such evidence it is absent (not-applicable), and an absent host-bound interface must NOT read
		// not-automated.
		for _, p := range ps {
			if p.HasHost() && profiles.Named(m, p) {
				return review.IfaceHostUnsatisfied, true
			}
		}
		return review.IfaceAbsent, true
	}
	scope := func(name string) map[string]bool {
		out := map[string]bool{}
		for _, p := range byName[name] {
			for n := range profiles.Nets(m, p) {
				out[n] = true
			}
		}
		return out
	}
	compScope := func(name string) map[string]bool {
		out := map[string]bool{}
		for _, p := range byName[name] {
			for c := range profiles.Components(m, p) {
				out[c] = true
			}
		}
		return out
	}
	return present, scope, compScope
}

// reviewAreaProtos maps a review.Report's areas to their wire form. Outcome is the review.Outcome
// string as-is, since the CLI and a panel both key on it. The tally is not carried because a consumer
// derives it from the item outcomes, as review.Report.Tally() does.
func reviewAreaProtos(r review.Report) []*checkspb.ReviewArea {
	var out []*checkspb.ReviewArea
	for _, ar := range r.Areas {
		area := &checkspb.ReviewArea{Name: ar.Area.Name}
		for _, it := range ar.Items {
			area.Items = append(area.Items, &checkspb.ReviewItem{
				Id:       it.Item.ID,
				Title:    it.Item.Title,
				Outcome:  string(it.Outcome),
				Note:     review.JoinNonEmpty(it.Note, it.Item.Note),
				Findings: FindingProtos(it.Findings),
				Unmet:    unmetProtos(it.Unmet),
				// Each item's own verdicts, so two review documents can be joined item by item (agni
				// issue 1977).
				VerdictOutcomes: results.VerdictOutcomes(VerdictProtos(it.Verdicts)),
			})
		}
		out = append(out, area)
	}
	return out
}

// reviewFindings flattens every item's findings, the review-shaped counterpart of AnnotateReport's walk.
func reviewFindings(areas []*checkspb.ReviewArea) []*checkspb.Finding {
	var all []*checkspb.Finding
	for _, a := range areas {
		for _, it := range a.GetItems() {
			all = append(all, it.GetFindings()...)
		}
	}
	return all
}

// reviewParent validates an optional parent project name. Empty is legal and means "no project",
// which is the ordinary state of a design on a mounted folder rather than a missing argument.
//
// A malformed parent is an ERROR rather than a fallback to the unparented collection, for the same
// reason parseReviewFilter refuses a bad filter.
func reviewParent(parent string) (string, error) {
	if parent == "" {
		return "", nil
	}
	if _, ok := ProjectID(parent); !ok {
		return "", fmt.Errorf("%w: parent %q is not a project resource name (want \"projects/{project}\")", ErrInvalidArgument, parent)
	}
	return parent, nil
}

// unmetProtos carries an item's unmet dependencies onto the wire. UnseededSymbols sorted
// them, and this keeps that order. The results document's byte-for-byte re-render relies on it.
func unmetProtos(deps []check.UnmetDependency) []*checkspb.UnmetDependency {
	if len(deps) == 0 {
		return nil
	}
	out := make([]*checkspb.UnmetDependency, 0, len(deps))
	for _, d := range deps {
		out = append(out, &checkspb.UnmetDependency{
			Mpn: d.MPN, Manufacturer: d.Manufacturer, Symbol: d.Symbol, SpecAbsent: d.SpecAbsent,
			Source: d.Source, Document: d.Document, PartMaker: d.PartMaker, DatasheetMakers: d.DatasheetMakers,
		})
	}
	return out
}
