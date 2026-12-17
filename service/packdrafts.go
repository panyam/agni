package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/panyam/agni/core/classify"
	"github.com/panyam/agni/core/pack"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// StaleDraftAge is how long a draft sits untouched before it is listed as stale (agni issue 2422).
// The server never deletes a draft on its own, and a stale one still counts toward storage.
const StaleDraftAge = 30 * 24 * time.Hour

// DraftStore keeps pack drafts by name. Get and Delete of a draft it does not hold answer an error
// wrapping ErrNotFound. List returns a pack's drafts by name.
type DraftStore interface {
	Get(ctx context.Context, name string) (*webapi.PackDraft, error)
	Put(ctx context.Context, d *webapi.PackDraft) error
	Delete(ctx context.Context, name string) error
	List(ctx context.Context, parent string) ([]*webapi.PackDraft, error)
}

// MemoryDrafts is a DraftStore in memory, for a server with no --store and for tests.
type MemoryDrafts struct {
	mu     sync.Mutex
	drafts map[string]*webapi.PackDraft
}

// NewMemoryDrafts returns an empty MemoryDrafts.
func NewMemoryDrafts() *MemoryDrafts { return &MemoryDrafts{drafts: map[string]*webapi.PackDraft{}} }

// Get implements DraftStore.
func (m *MemoryDrafts) Get(_ context.Context, name string) (*webapi.PackDraft, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.drafts[name]
	if !ok {
		return nil, fmt.Errorf("%w: no draft %q", ErrNotFound, name)
	}
	return proto.Clone(d).(*webapi.PackDraft), nil
}

// Put implements DraftStore.
func (m *MemoryDrafts) Put(_ context.Context, d *webapi.PackDraft) error {
	m.mu.Lock()
	m.drafts[d.GetName()] = proto.Clone(d).(*webapi.PackDraft)
	m.mu.Unlock()
	return nil
}

// Delete implements DraftStore.
func (m *MemoryDrafts) Delete(_ context.Context, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.drafts[name]; !ok {
		return fmt.Errorf("%w: no draft %q", ErrNotFound, name)
	}
	delete(m.drafts, name)
	return nil
}

// List implements DraftStore.
func (m *MemoryDrafts) List(_ context.Context, parent string) ([]*webapi.PackDraft, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []*webapi.PackDraft
	for name, d := range m.drafts {
		if strings.HasPrefix(name, parent+"/drafts/") {
			out = append(out, proto.Clone(d).(*webapi.PackDraft))
		}
	}
	slices.SortFunc(out, func(a, b *webapi.PackDraft) int { return strings.Compare(a.GetName(), b.GetName()) })
	return out, nil
}

// DraftsIn keeps drafts in records, one record per draft under its name, as OperationsIn keeps
// operations.
func DraftsIn(records OperationRecords) DraftStore { return recordDrafts{records} }

type recordDrafts struct{ r OperationRecords }

func (s recordDrafts) Get(ctx context.Context, name string) (*webapi.PackDraft, error) {
	b, err := s.r.Get(ctx, name)
	if err != nil {
		return nil, err
	}
	d := &webapi.PackDraft{}
	return d, proto.Unmarshal(b, d)
}

func (s recordDrafts) Put(ctx context.Context, d *webapi.PackDraft) error {
	b, err := proto.Marshal(d)
	if err != nil {
		return err
	}
	return s.r.Put(ctx, d.GetName(), b)
}

func (s recordDrafts) Delete(ctx context.Context, name string) error { return s.r.Delete(ctx, name) }

func (s recordDrafts) List(ctx context.Context, parent string) ([]*webapi.PackDraft, error) {
	es, err := s.r.List(ctx, parent+"/drafts")
	if err != nil {
		return nil, err
	}
	var out []*webapi.PackDraft
	for _, e := range es {
		if e.IsDir {
			continue
		}
		d, err := s.Get(ctx, parent+"/drafts/"+e.Name)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

// DraftDesigns finds and reads the stored designs a draft is tried over. DesignService and
// SnapshotService answer it in a server.
type DraftDesigns interface {
	DesignNames(ctx context.Context) ([]string, error)
	AttachedPacks(ctx context.Context, name string, defaults bool) ([]string, error)
}

// DraftSnapshots ingests a stored design by name, as SnapshotService does.
type DraftSnapshots interface {
	Ingest(ctx context.Context, req *webapi.IngestRequest) (*webapi.Snapshot, error)
}

// PackDraftService keeps pack drafts, tries them over the designs that attach the pack, and commits
// them as one version (agni issue 2422).
type PackDraftService struct {
	webapiconnect.UnimplementedPackDraftServiceHandler
	drafts    DraftStore
	libraries *LibraryService
	ruleSets  *RuleSetService
	// symbolPacks and modules join when their services are made over this one (agni issue 2644).
	symbolPacks *SymbolPackService
	modules     *ModuleService
	// lexicons, bomMappings and partLists join when their services are made over this one (agni
	// issue 2677).
	lexicons, bomMappings, partLists *KeptService
	props                            *PropertyService
	designs                          DraftDesigns
	snapshots                        DraftSnapshots
	ops                              OperationStore
	life                             context.Context
	now                              func() time.Time
}

// NewPackDraftService keeps drafts in drafts, of the packs libraries and ruleSets keep. A nil drafts
// keeps them in memory. Try needs WithTry.
func NewPackDraftService(drafts DraftStore, libraries *LibraryService, ruleSets *RuleSetService) *PackDraftService {
	if drafts == nil {
		drafts = NewMemoryDrafts()
	}
	return &PackDraftService{drafts: drafts, libraries: libraries, ruleSets: ruleSets, life: context.Background(), now: time.Now}
}

// WithClock sets the clock the service stamps and ages drafts by, for a test.
func (s *PackDraftService) WithClock(now func() time.Time) *PackDraftService {
	s.now = now
	return s
}

// WithTry lets TryPackDraft read the designs that attach a pack, through designs and snapshots, and
// compare them through props, as operations kept in ops that run until life ends. Without it,
// TryPackDraft is FAILED_PRECONDITION.
func (s *PackDraftService) WithTry(life context.Context, props *PropertyService, designs DraftDesigns, snapshots DraftSnapshots, ops OperationStore) *PackDraftService {
	s.life, s.props, s.designs, s.snapshots, s.ops = life, props, designs, snapshots, ops
	return s
}

// draftKind is one kind of resource that keeps drafts: how a draft reads it, applies operations to
// it, checks it still loads, and writes it back (agni issue 2644). draftKinds lists them, and a
// resource of a new kind takes drafts once it joins the list.
type draftKind struct {
	// prefix starts the kind's resource names, "libraries/".
	prefix string
	// shape is how an error names the kind's resources, "libraries/{library}".
	shape string
	kept  func(s *PackDraftService) *KeptService
	// read returns the resource name names, at its version when name ends in @{version}.
	read func(ctx context.Context, s *PackDraftService, name string) (packConfig, error)
	// apply returns p with ops applied, checked as the resource's load checks it.
	apply func(p packConfig, ops []*webapi.PackOperation) (packConfig, error)
	// commit writes next as the resource's next version and returns its hash.
	commit func(ctx context.Context, s *PackDraftService, name string, next packConfig) (string, error)
	// render returns p as yaml, for a linked resource's commit to hand back.
	render func(ctx context.Context, s *PackDraftService, p packConfig) (*webapi.RenderedPack, error)
	// tries says whether Try reads the designs under the resource. A kind whose change no read
	// shows yet has nothing to try.
	tries bool
}

var draftKinds = []*draftKind{
	{
		prefix: "libraries/",
		shape:  "libraries/{library}",
		kept:   func(s *PackDraftService) *KeptService { return s.libraries.k },
		read: func(ctx context.Context, s *PackDraftService, name string) (packConfig, error) {
			p, err := s.libraries.k.Kept(ctx, name)
			if err != nil {
				return packConfig{}, err
			}
			lib := libraryOf(p)
			return packConfig{name: name, hash: p.GetHash(), linked: keptLinked(p), title: lib.GetTitle(), library: lib.GetConfig()}, nil
		},
		apply: applyLibrary,
		commit: func(ctx context.Context, s *PackDraftService, name string, next packConfig) (string, error) {
			lib, err := s.libraries.UpdateLibrary(ctx, &webapi.UpdateLibraryRequest{Library: &webapi.Library{Name: name, Config: next.library}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"config"}}})
			return lib.GetHash(), err
		},
		render: func(ctx context.Context, s *PackDraftService, p packConfig) (*webapi.RenderedPack, error) {
			return s.libraries.RenderLibrary(ctx, &webapi.RenderLibraryRequest{Config: p.library, Title: p.title})
		},
		tries: true,
	},
	{
		prefix: "rulesets/",
		shape:  "rulesets/{rule_set}",
		kept:   func(s *PackDraftService) *KeptService { return s.ruleSets.k },
		read: func(ctx context.Context, s *PackDraftService, name string) (packConfig, error) {
			p, err := s.ruleSets.k.Kept(ctx, name)
			if err != nil {
				return packConfig{}, err
			}
			rs := ruleSetOf(p)
			return packConfig{name: name, hash: p.GetHash(), linked: keptLinked(p), title: rs.GetTitle(), ruleSet: rs.GetConfig()}, nil
		},
		apply: applyRuleSet,
		commit: func(ctx context.Context, s *PackDraftService, name string, next packConfig) (string, error) {
			rs, err := s.ruleSets.UpdateRuleSet(ctx, &webapi.UpdateRuleSetRequest{RuleSet: &webapi.RuleSet{Name: name, Config: next.ruleSet}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"config"}}})
			return rs.GetHash(), err
		},
		render: func(ctx context.Context, s *PackDraftService, p packConfig) (*webapi.RenderedPack, error) {
			return s.ruleSets.RenderRuleSet(ctx, &webapi.RenderRuleSetRequest{Config: p.ruleSet, Title: p.title})
		},
		// A rule set's edge classes, group kinds and asserts are not evaluated yet, so its draft
		// changes nothing a read shows.
		tries: false,
	},
}

func init() {
	// The two kinds read their services off PackDraftService, which their own files declare.
	draftKinds = append(draftKinds, symbolDraftKind, moduleDraftKind)
}

// draftKindOf is the kind name's prefix names, or nil.
func draftKindOf(name string) *draftKind {
	for _, k := range draftKinds {
		if strings.HasPrefix(name, k.prefix) {
			return k
		}
	}
	return nil
}

// draftShapes names every kind that keeps drafts, for an error, with suffix after each.
func draftShapes(suffix string) string {
	var out []string
	for _, k := range draftKinds {
		out = append(out, k.shape+suffix)
	}
	return strings.Join(out, " or ")
}

// packOf splits a draft's name into its pack and checks the pack's kind.
func packOf(name string) (packName string, err error) {
	p, id, ok := strings.Cut(name, "/drafts/")
	if !ok || id == "" || strings.Contains(id, "/") || !validDraftParent(p) {
		return "", fmt.Errorf("%w: %q is not %s", ErrInvalidArgument, name, draftShapes("/drafts/{draft}"))
	}
	return p, nil
}

func validDraftParent(p string) bool {
	if k := draftKindOf(p); k != nil {
		id := strings.TrimPrefix(p, k.prefix)
		return id != "" && !strings.ContainsAny(id, "/@")
	}
	return false
}

// packConfig is a pack's config as one of its two kinds, with its hash and whether it is linked.
type packConfig struct {
	name    string
	hash    string
	linked  bool
	title   string
	library *webapi.LibraryConfig
	ruleSet *webapi.RuleSetConfig
	// A symbol pack's config and own files, with the symbols its draft puts and removes by key (agni
	// issue 2644).
	symbolPack *webapi.SymbolPackConfig
	files      []*webapi.SnapshotFile
	puts       map[string][]byte
	removed    []string
	// A module's config (agni issue 2644).
	module *webapi.ModuleConfig
}

func (s *PackDraftService) read(ctx context.Context, name string) (packConfig, error) {
	k := draftKindOf(name)
	if k == nil {
		return packConfig{}, fmt.Errorf("%w: %q is not %s", ErrInvalidArgument, name, draftShapes(""))
	}
	return k.read(ctx, s, name)
}

func (s *PackDraftService) kept(packName string) *KeptService {
	return draftKindOf(packName).kept(s)
}

// CreatePackDraft keeps a new draft based on the pack as it is now, and pins that version so a later
// commit can tell which parts someone else changed.
func (s *PackDraftService) CreatePackDraft(ctx context.Context, req *webapi.CreatePackDraftRequest) (*webapi.PackDraft, error) {
	parent := req.GetParent()
	if !validDraftParent(parent) {
		return nil, fmt.Errorf("%w: %q is not %s", ErrInvalidArgument, parent, draftShapes(""))
	}
	if !newIDPattern.MatchString(req.GetDraftId()) {
		return nil, fmt.Errorf("%w: draft id %q must match %s", ErrInvalidArgument, req.GetDraftId(), newIDPattern)
	}
	name := parent + "/drafts/" + req.GetDraftId()
	if _, err := s.drafts.Get(ctx, name); err == nil {
		return nil, fmt.Errorf("%w: %s exists", ErrAlreadyExists, name)
	} else if !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	base, err := s.read(ctx, parent)
	if err != nil {
		return nil, err
	}
	if _, err := s.kept(parent).Pin(ctx, parent, base.hash); err != nil {
		return nil, err
	}
	d := &webapi.PackDraft{Name: name, Title: req.GetDraft().GetTitle(), BaseHash: base.hash,
		Operations: req.GetDraft().GetOperations(), Owner: CallerFrom(ctx).Subject, UpdateTime: timestamppb.New(s.now())}
	if _, err := apply(base, d.GetOperations()); err != nil {
		return nil, err
	}
	if err := s.drafts.Put(ctx, d); err != nil {
		return nil, err
	}
	return s.shown(d), nil
}

// shown is d as a reader sees it, with stale set from its update time.
func (s *PackDraftService) shown(d *webapi.PackDraft) *webapi.PackDraft {
	d.Stale = s.now().Sub(d.GetUpdateTime().AsTime()) >= StaleDraftAge
	return d
}

// GetPackDraft returns one draft.
func (s *PackDraftService) GetPackDraft(ctx context.Context, req *webapi.GetPackDraftRequest) (*webapi.PackDraft, error) {
	if _, err := packOf(req.GetName()); err != nil {
		return nil, err
	}
	d, err := s.drafts.Get(ctx, req.GetName())
	if err != nil {
		return nil, err
	}
	return s.shown(d), nil
}

// ListPackDrafts lists a pack's drafts by name.
func (s *PackDraftService) ListPackDrafts(ctx context.Context, req *webapi.ListPackDraftsRequest) (*webapi.ListPackDraftsResponse, error) {
	if !validDraftParent(req.GetParent()) {
		return nil, fmt.Errorf("%w: %q is not %s", ErrInvalidArgument, req.GetParent(), draftShapes(""))
	}
	all, err := s.drafts.List(ctx, req.GetParent())
	if err != nil {
		return nil, err
	}
	idx, next := paginate(len(all), req.GetPageSize(), req.GetPageToken(), func(i int) string { return all[i].GetName() })
	out := &webapi.ListPackDraftsResponse{NextPageToken: next}
	for _, i := range idx {
		out.Drafts = append(out.Drafts, s.shown(all[i]))
	}
	return out, nil
}

// UpdatePackDraft changes a draft's title or operations. The operations must apply to its base.
func (s *PackDraftService) UpdatePackDraft(ctx context.Context, req *webapi.UpdatePackDraftRequest) (*webapi.PackDraft, error) {
	packName, err := packOf(req.GetDraft().GetName())
	if err != nil {
		return nil, err
	}
	d, err := s.drafts.Get(ctx, req.GetDraft().GetName())
	if err != nil {
		return nil, err
	}
	paths := req.GetUpdateMask().GetPaths()
	if len(paths) == 0 {
		paths = []string{"title", "operations"}
	}
	for _, p := range paths {
		switch p {
		case "title":
			d.Title = req.GetDraft().GetTitle()
		case "operations":
			base, err := s.base(ctx, packName, d.GetBaseHash())
			if err != nil {
				return nil, err
			}
			if _, err := apply(base, req.GetDraft().GetOperations()); err != nil {
				return nil, err
			}
			d.Operations = req.GetDraft().GetOperations()
		default:
			return nil, fmt.Errorf("%w: update_mask names %q; a draft changes title and operations", ErrInvalidArgument, p)
		}
	}
	d.UpdateTime = timestamppb.New(s.now())
	if err := s.drafts.Put(ctx, d); err != nil {
		return nil, err
	}
	return s.shown(d), nil
}

// base reads the pack at the version a draft was based on, pinned when the draft was made.
func (s *PackDraftService) base(ctx context.Context, packName, hash string) (packConfig, error) {
	return s.read(ctx, packName+"@"+PackVersion(hash))
}

// DeletePackDraft removes a draft.
func (s *PackDraftService) DeletePackDraft(ctx context.Context, req *webapi.DeletePackDraftRequest) (*emptypb.Empty, error) {
	if _, err := packOf(req.GetName()); err != nil {
		return nil, err
	}
	return emptied(s.drafts.Delete(ctx, req.GetName()))
}

// CommitPackDraft writes the pack's next version, or returns it as YAML for a linked pack.
func (s *PackDraftService) CommitPackDraft(ctx context.Context, req *webapi.CommitPackDraftRequest) (*webapi.CommitPackDraftResponse, error) {
	packName, err := packOf(req.GetName())
	if err != nil {
		return nil, err
	}
	d, err := s.drafts.Get(ctx, req.GetName())
	if err != nil {
		return nil, err
	}
	cur, err := s.read(ctx, packName)
	if err != nil {
		return nil, err
	}
	if cur.hash != d.GetBaseHash() {
		base, err := s.base(ctx, packName, d.GetBaseHash())
		if err != nil {
			return nil, err
		}
		for _, op := range d.GetOperations() {
			kind, id := opPart(op)
			if !proto.Equal(partOf(base, kind, id), partOf(cur, kind, id)) {
				return nil, fmt.Errorf("%w: %s %s changed in %s since this draft was made; the draft's change to it would undo that", ErrFailedPrecondition, kind, id, packName)
			}
		}
	}
	next, err := apply(cur, d.GetOperations())
	if err != nil {
		return nil, err
	}
	out := &webapi.CommitPackDraftResponse{Pack: packName}
	if cur.linked {
		out.Rendered, err = s.render(ctx, next)
		return out, err
	}
	if out.Hash, err = draftKindOf(packName).commit(ctx, s, packName, next); err != nil {
		return nil, err
	}
	if err := s.drafts.Delete(ctx, req.GetName()); err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	return out, nil
}

func (s *PackDraftService) render(ctx context.Context, p packConfig) (*webapi.RenderedPack, error) {
	return draftKindOf(p.name).render(ctx, s, p)
}

// RenderPack writes a pack as the project.yaml that holds it, as its draft leaves it when one is
// named.
func (s *PackDraftService) RenderPack(ctx context.Context, req *webapi.RenderPackRequest) (*webapi.RenderedPack, error) {
	name := req.GetName()
	if !validDraftParent(name) {
		return nil, fmt.Errorf("%w: %q is not %s", ErrInvalidArgument, name, draftShapes(""))
	}
	p, err := newSections(s).readPack(ctx, name, req.GetDraft())
	if err != nil {
		return nil, err
	}
	return s.render(ctx, p)
}

// TryPackDraft starts reading every stored design that attaches the draft's pack, as it is and with
// the draft applied, and keeps what changes on the draft.
func (s *PackDraftService) TryPackDraft(ctx context.Context, req *webapi.TryPackDraftRequest) (*webapi.Operation, error) {
	packName, err := packOf(req.GetName())
	if err != nil {
		return nil, err
	}
	if s.ops == nil {
		return nil, fmt.Errorf("%w: this server reads no stored designs, so a draft cannot be tried over them; try it on one design with CompareAssignments", ErrFailedPrecondition)
	}
	d, err := s.drafts.Get(ctx, req.GetName())
	if err != nil {
		return nil, err
	}
	now := s.now()
	op := &webapi.Operation{Name: newOperationName(now), Kind: "try-draft", Draft: d.GetName(),
		State: webapi.OperationState_OPERATION_STATE_RUNNING, CreateTime: timestamppb.New(now)}
	stamp(op, now)
	if err := s.ops.Put(ctx, op); err != nil {
		return nil, err
	}
	caller := CallerFrom(ctx)
	go s.try(WithCaller(s.life, caller), proto.Clone(op).(*webapi.Operation), packName, d)
	return op, nil
}

func (s *PackDraftService) try(ctx context.Context, op *webapi.Operation, packName string, d *webapi.PackDraft) {
	set := func(state webapi.OperationState, edit func(*webapi.Operation)) {
		op.State = state
		if edit != nil {
			edit(op)
		}
		stamp(op, s.now())
		_ = s.ops.Put(context.WithoutCancel(ctx), op)
	}
	result, err := s.tryDesigns(ctx, packName, d, func(done, total int) {
		set(webapi.OperationState_OPERATION_STATE_RUNNING, func(o *webapi.Operation) {
			o.ProducersDone, o.Producers = int32(min(done, math.MaxInt32)), int32(min(total, math.MaxInt32)) // #nosec G115 -- clamped
		})
	})
	if err == nil {
		err = s.keepTry(ctx, d.GetName(), result)
	}
	if err != nil {
		set(webapi.OperationState_OPERATION_STATE_FAILED, func(o *webapi.Operation) { o.Error = err.Error() })
		return
	}
	set(webapi.OperationState_OPERATION_STATE_DONE, nil)
}

// keepTry stores result on the draft, read again so an edit made while it ran is kept.
func (s *PackDraftService) keepTry(ctx context.Context, name string, result *webapi.DraftTry) error {
	d, err := s.drafts.Get(ctx, name)
	if err != nil {
		return err
	}
	d.LastTry = result
	return s.drafts.Put(ctx, d)
}

// tryDesigns reads each design that attaches packName under the draft and compares the two reads.
func (s *PackDraftService) tryDesigns(ctx context.Context, packName string, d *webapi.PackDraft, progress func(done, total int)) (*webapi.DraftTry, error) {
	names, err := s.designs.DesignNames(ctx)
	if err != nil {
		return nil, err
	}
	var attached []string
	for _, n := range names {
		packs, err := s.designs.AttachedPacks(ctx, n, true)
		if err != nil {
			return nil, err
		}
		if slices.Contains(packs, packName) {
			attached = append(attached, n)
		}
	}
	result := &webapi.DraftTry{Designs: attached, BaseHash: d.GetBaseHash(), TryTime: timestamppb.New(s.now())}
	progress(0, len(attached))
	if !draftKindOf(packName).tries {
		progress(len(attached), len(attached))
		return result, nil
	}
	tables := make([]*webapi.Table, 3, 4)
	mapping, putsMapping := draftBomMapping(d.GetOperations())
	if putsMapping {
		tables = append(tables, &webapi.Table{Name: "bom", Columns: append([]*webapi.TableColumn{{Name: "snapshot"}}, bomTableColumns...)})
	}
	for i, design := range attached {
		snap, err := s.snapshots.Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Design: design}, SnapshotId: DesignSnapshotID(design)})
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", design, err)
		}
		sctx, sn, err := s.props.checks.projects.Snapshot(ctx, snap.GetName())
		if err != nil {
			return nil, err
		}
		conv, _ := conventionOf(sn)
		cand, err := applyLexiconOps(conv, d.GetOperations())
		if err != nil {
			return nil, err
		}
		cmp, err := compareUnder(sctx, s.props.checks, sn, cand)
		if err != nil {
			return nil, fmt.Errorf("comparing %s: %w", design, err)
		}
		for j, t := range []*webapi.Table{cmp.claims, cmp.roles, cmp.findings} {
			tables[j] = underSnapshot(tables[j], t, snap.GetName())
		}
		if putsMapping {
			if bt := compareBom(sctx, LoaderOr(sn, s.props.checks.loader), sn, packName, mapping); bt != nil {
				tables[3] = underSnapshot(tables[3], bt, snap.GetName())
			}
		}
		progress(i+1, len(attached))
	}
	if tables[0] != nil {
		result.Tables = tables
	}
	return result, nil
}

// apply returns the pack with ops applied, checked as its kind's load checks it.
func apply(p packConfig, ops []*webapi.PackOperation) (packConfig, error) {
	k := draftKindOf(p.name)
	if k == nil {
		return packConfig{}, fmt.Errorf("%w: %q is not %s", ErrInvalidArgument, p.name, draftShapes(""))
	}
	return k.apply(p, ops)
}

// applyLibrary applies a library draft's operations: its lexicon must still build.
func applyLibrary(p packConfig, ops []*webapi.PackOperation) (packConfig, error) {
	out := p
	cfg := proto.Clone(orLibrary(p.library)).(*webapi.LibraryConfig)
	conv, err := applyLexiconOps(&configpb.NamingConvention{Lexicon: cfg.GetLexicon()}, ops)
	if err != nil {
		return packConfig{}, err
	}
	cfg.Lexicon = conv.GetLexicon()
	parts, err := applyApprovedPartOps(cfg.GetApprovedParts(), ops)
	if err != nil {
		return packConfig{}, err
	}
	cfg.ApprovedParts = parts
	for _, op := range ops {
		if m := op.GetPutBomMapping(); m != nil {
			// An empty mapping maps no BOM.
			cfg.Bom = nil
			if proto.Size(m) > 0 {
				cfg.Bom = proto.Clone(m).(*configpb.BomMapping)
			}
		}
	}
	if _, err := classify.BuildRoleVocab(cfg.GetLexicon()); err != nil {
		return packConfig{}, fmt.Errorf("%w: with the draft applied, %s does not load: %s", ErrInvalidArgument, p.name, err)
	}
	out.library, out.ruleSet = cfg, nil
	return out, nil
}

// applyRuleSet applies a rule set draft's operations: its parts must still hold together.
func applyRuleSet(p packConfig, ops []*webapi.PackOperation) (packConfig, error) {
	out := p
	cfg := proto.Clone(orRuleSet(p.ruleSet)).(*webapi.RuleSetConfig)
	for _, op := range ops {
		if err := applyRuleSetOp(cfg, op); err != nil {
			return packConfig{}, err
		}
	}
	if err := (pack.Checks{EdgeClasses: cfg.GetEdgeClasses(), GroupKinds: cfg.GetGroupKinds(), Asserts: cfg.GetAsserts()}).Validate(); err != nil {
		return packConfig{}, fmt.Errorf("%w: with the draft applied, %s does not load: %s", ErrInvalidArgument, p.name, err)
	}
	out.ruleSet, out.library = cfg, nil
	return out, nil
}

func orLibrary(c *webapi.LibraryConfig) *webapi.LibraryConfig {
	if c == nil {
		return &webapi.LibraryConfig{}
	}
	return c
}

func orRuleSet(c *webapi.RuleSetConfig) *webapi.RuleSetConfig {
	if c == nil {
		return &webapi.RuleSetConfig{}
	}
	return c
}

// applyLexiconOps returns conv with a library draft's assignment and key operations applied, passing
// over its BOM mapping and approved parts, which the lexicon does not hold. A rule set's operation in a library's draft
// is INVALID_ARGUMENT.
func applyLexiconOps(conv *configpb.NamingConvention, ops []*webapi.PackOperation) (*configpb.NamingConvention, error) {
	var assigns []*webapi.AssignmentOperation
	keyOps := []*webapi.PackOperation{}
	var vocab *configpb.NamingLexicon
	for _, op := range ops {
		switch v := op.GetOp().(type) {
		case *webapi.PackOperation_PutLexiconVocab:
			vocab = v.PutLexiconVocab
		case *webapi.PackOperation_PutAssignment:
			assigns = append(assigns, &webapi.AssignmentOperation{Op: &webapi.AssignmentOperation_Put{Put: v.PutAssignment}})
		case *webapi.PackOperation_RemoveAssignment:
			assigns = append(assigns, &webapi.AssignmentOperation{Op: &webapi.AssignmentOperation_Remove{Remove: v.RemoveAssignment}})
		case *webapi.PackOperation_PutKey, *webapi.PackOperation_RemoveKey:
			keyOps = append(keyOps, op)
		case *webapi.PackOperation_PutBomMapping, *webapi.PackOperation_PutApprovedPart, *webapi.PackOperation_RemoveApprovedPart:
		default:
			kind, id := opPart(op)
			return nil, fmt.Errorf("%w: a library's draft changes assignments and keys, not %s %s", ErrInvalidArgument, kind, id)
		}
	}
	cand := &configpb.NamingConvention{Name: "candidate"}
	if conv != nil {
		cand = proto.Clone(conv).(*configpb.NamingConvention)
	}
	if vocab != nil {
		next := lexiconVocab(vocab)
		next.Assign, next.Keys = cand.GetLexicon().GetAssign(), cand.GetLexicon().GetKeys()
		cand.Lexicon = next
	}
	if len(assigns) > 0 {
		var err error
		if cand, err = applyAssignmentOps(cand, assigns); err != nil {
			return nil, err
		}
	}
	if cand.Lexicon == nil {
		cand.Lexicon = &configpb.NamingLexicon{}
	}
	for _, op := range keyOps {
		if put := op.GetPutKey(); put != nil {
			if put.GetName() == "" {
				return nil, fmt.Errorf("%w: a key operation names no key", ErrInvalidArgument)
			}
			if cand.Lexicon.Keys == nil {
				cand.Lexicon.Keys = map[string]*configpb.KeySpec{}
			}
			cand.Lexicon.Keys[put.GetName()] = put.GetSpec()
			continue
		}
		if _, ok := cand.Lexicon.GetKeys()[op.GetRemoveKey()]; !ok {
			return nil, fmt.Errorf("%w: no key %s to remove", ErrInvalidArgument, op.GetRemoveKey())
		}
		delete(cand.Lexicon.Keys, op.GetRemoveKey())
	}
	return cand, nil
}

// applyRuleSetOp applies one operation of a rule set's draft.
func applyRuleSetOp(cfg *webapi.RuleSetConfig, op *webapi.PackOperation) error {
	kind, id := opPart(op)
	if id == "" {
		return fmt.Errorf("%w: a %s operation names no %s", ErrInvalidArgument, kind, kind)
	}
	missing := fmt.Errorf("%w: no %s %s to remove", ErrInvalidArgument, kind, id)
	switch v := op.GetOp().(type) {
	case *webapi.PackOperation_PutEdgeClass:
		if cfg.EdgeClasses == nil {
			cfg.EdgeClasses = map[string]*configpb.EdgeClass{}
		}
		cfg.EdgeClasses[id] = v.PutEdgeClass.GetEdgeClass()
	case *webapi.PackOperation_RemoveEdgeClass:
		if _, ok := cfg.EdgeClasses[id]; !ok {
			return missing
		}
		delete(cfg.EdgeClasses, id)
	case *webapi.PackOperation_PutGroupKind:
		if cfg.GroupKinds == nil {
			cfg.GroupKinds = map[string]*configpb.GroupKind{}
		}
		cfg.GroupKinds[id] = v.PutGroupKind.GetGroupKind()
	case *webapi.PackOperation_RemoveGroupKind:
		if _, ok := cfg.GroupKinds[id]; !ok {
			return missing
		}
		delete(cfg.GroupKinds, id)
	case *webapi.PackOperation_PutAssert:
		if i := slices.IndexFunc(cfg.Asserts, func(a *configpb.Assert) bool { return a.GetName() == id }); i >= 0 {
			cfg.Asserts[i] = v.PutAssert
		} else {
			cfg.Asserts = append(cfg.Asserts, v.PutAssert)
		}
	case *webapi.PackOperation_RemoveAssert:
		i := slices.IndexFunc(cfg.Asserts, func(a *configpb.Assert) bool { return a.GetName() == id })
		if i < 0 {
			return missing
		}
		cfg.Asserts = slices.Delete(cfg.Asserts, i, i+1)
	default:
		return fmt.Errorf("%w: a rule set's draft changes edge classes, group kinds and asserts, not %s %s", ErrInvalidArgument, kind, id)
	}
	return nil
}

// lexiconVocab is a copy of l without its assignments and keys.
func lexiconVocab(l *configpb.NamingLexicon) *configpb.NamingLexicon {
	out := proto.Clone(l).(*configpb.NamingLexicon)
	if out == nil {
		out = &configpb.NamingLexicon{}
	}
	out.Assign, out.Keys = nil, nil
	return out
}

// opPart names the part an operation changes, as "assignment" and its name.
func opPart(op *webapi.PackOperation) (kind, id string) {
	switch v := op.GetOp().(type) {
	case *webapi.PackOperation_PutLexiconVocab:
		return "lexicon vocabularies", "vocabularies"
	case *webapi.PackOperation_PutAssignment:
		return "assignment", v.PutAssignment.GetName()
	case *webapi.PackOperation_RemoveAssignment:
		return "assignment", v.RemoveAssignment
	case *webapi.PackOperation_PutKey:
		return "key", v.PutKey.GetName()
	case *webapi.PackOperation_RemoveKey:
		return "key", v.RemoveKey
	case *webapi.PackOperation_PutEdgeClass:
		return "edge class", v.PutEdgeClass.GetName()
	case *webapi.PackOperation_RemoveEdgeClass:
		return "edge class", v.RemoveEdgeClass
	case *webapi.PackOperation_PutGroupKind:
		return "group kind", v.PutGroupKind.GetName()
	case *webapi.PackOperation_RemoveGroupKind:
		return "group kind", v.RemoveGroupKind
	case *webapi.PackOperation_PutAssert:
		return "assert", v.PutAssert.GetName()
	case *webapi.PackOperation_RemoveAssert:
		return "assert", v.RemoveAssert
	case *webapi.PackOperation_PutBomMapping:
		return "bom mapping", "bomMapping"
	case *webapi.PackOperation_PutSymbolPackConfig:
		return "symbol pack config", "config"
	case *webapi.PackOperation_PutSymbol:
		return "symbol", v.PutSymbol.GetKey()
	case *webapi.PackOperation_RemoveSymbol:
		return "symbol", v.RemoveSymbol
	case *webapi.PackOperation_PutModuleConfig:
		return "module config", "config"
	case *webapi.PackOperation_PutApprovedPart:
		return "approved part", approvedPartID(v.PutApprovedPart)
	case *webapi.PackOperation_RemoveApprovedPart:
		return "approved part", v.RemoveApprovedPart
	}
	return "operation", ""
}

// partOf is the part of p an operation names, or nil when p has none, for telling whether someone
// else changed it.
func partOf(p packConfig, kind, id string) proto.Message {
	lex := p.library.GetLexicon()
	switch kind {
	case "symbol pack config":
		if p.symbolPack != nil {
			return p.symbolPack
		}
	case "symbol":
		files, _ := packedFiles(p)
		for _, f := range files {
			if f.GetPath() == id {
				return f
			}
		}
	case "module config":
		if p.module != nil {
			return p.module
		}
	case "assignment":
		for _, a := range lex.GetAssign() {
			if a.GetName() == id {
				return a
			}
		}
	case "key":
		if k, ok := lex.GetKeys()[id]; ok {
			return k
		}
	case "bom mapping":
		if m := p.library.GetBom(); m != nil {
			return m
		}
	case "approved part":
		if ap := findApprovedPart(p.library, id); ap != nil {
			return ap
		}
	case "edge class":
		if e, ok := p.ruleSet.GetEdgeClasses()[id]; ok {
			return e
		}
	case "group kind":
		if g, ok := p.ruleSet.GetGroupKinds()[id]; ok {
			return g
		}
	case "assert":
		for _, a := range p.ruleSet.GetAsserts() {
			if a.GetName() == id {
				return a
			}
		}
	}
	return nil
}
