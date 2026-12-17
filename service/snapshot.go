package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/panyam/agni/core/num"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/timing"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/readers/formats"
	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

// A snapshot is a design loaded once and asked many questions (agni issue 1061). Ingest resolves its
// tiers and composes its config, and every analysis rpc names it rather than files, so no question
// resolves a companion, a project or a convention again.
//
// Snapshots are held on the ProjectResolver the services share, so a host that composes its services
// over one resolver has one set of snapshots. Each holds a recorder of every file its questions
// read. If one of those files changes, a later question is refused as stale. It is not answered from
// files the snapshot never read.

var (
	// ErrStale is a snapshot whose files changed since they were read. UpdateSnapshot reads it again.
	ErrStale = errors.New("stale")
	// ErrAlreadyExists is an Ingest naming a snapshot id already in use.
	ErrAlreadyExists = errors.New("already exists")
)

// SnapshotError is why a question's snapshot cannot answer it: the host holds no snapshot by that
// name, or its files changed. It wraps ErrNotFound or ErrStale, and a transport carries it as a
// webapi.SnapshotUnavailable detail so a client can tell it from a design file that is missing.
type SnapshotError struct {
	Name    string
	Stale   bool
	Changed []string
}

func (e *SnapshotError) Error() string {
	if e.Stale {
		return fmt.Sprintf("snapshot %s is stale: %s changed since it was read; update it", e.Name, strings.Join(e.Changed, ", "))
	}
	return fmt.Sprintf("snapshot %s not found", e.Name)
}

func (e *SnapshotError) Unwrap() error {
	if e.Stale {
		return ErrStale
	}
	return ErrNotFound
}

// Detail is the error as the wire carries it.
func (e *SnapshotError) Detail() *webapi.SnapshotUnavailable {
	d := &webapi.SnapshotUnavailable{Name: e.Name, Reason: webapi.SnapshotUnavailable_REASON_MISSING}
	if e.Stale {
		d.Reason, d.Changed = webapi.SnapshotUnavailable_REASON_STALE, e.Changed
	}
	return d
}

// Snap is a snapshot as a service reads it. It holds what its definition resolved to.
type Snap struct {
	Name string
	// Design is the design as the definition names it. A service still needs it to find the files
	// beside it (an expectation sidecar, a project's checklists and query sets).
	Design                   mounts.URI
	Netlist, Board, Geometry mounts.URI
	AsNamed                  bool
	Overlay                  Overlay
	// Config is the overlay config the definition carried, before it was composed with the project's.
	Config *webapi.OverlayConfig
	// Packs are the packs the design was read under, in order, as they were read. ListChecklists
	// offers their checklists (agni issue 1851).
	Packs    []*storepb.KeptRecord
	Revision string
	// Imagine a client sends a design's files. A snapshot of those files reads through Loader and
	// Projects. A snapshot of files the host serves has both nil, and it reads through the service's
	// own (agni issue 1061). They are kept apart from the host's because a cache keys a read on its
	// URI. An upload names its files with the client's own mount, and the host may serve that mount
	// too.
	Loader   *CachingLoader
	Projects *ProjectResolver
}

// LoaderOr returns the loader to read s through. That is its upload's, or else the service's l.
func LoaderOr[L any](s Snap, l L) L {
	if s.Loader != nil {
		if v, ok := any(s.Loader).(L); ok {
			return v
		}
	}
	return l
}

// ProjectsOr returns the resolver for s's project. That is its upload's, or else the service's r.
func (s Snap) ProjectsOr(r *ProjectResolver) *ProjectResolver {
	if s.Projects != nil {
		return s.Projects
	}
	return r
}

// BoardRead returns the artifact to read the board from. That is the board tier, or the netlist's
// own artifact for a format that holds its own copper.
func (s Snap) BoardRead() mounts.URI { return boardReadURI(s.Netlist, s.Board) }

// BoardOnly reports whether the design is drawn by its board alone. It is when no file draws its
// schematic and its board tier holds a board, such as an ODB++ job, an Altium or Allegro board, or an
// IPC-2581 file opened on its own. Such a design lists the Board sheet and no auto-layout, and every
// answer that says where a subject is drawn names the board (agni issue 1466). A grid of a board's
// netlist shows nothing the board does not. A netlist with no board keeps its auto-layout, since that
// is the only drawing it has.
func (s Snap) BoardOnly() bool {
	return !formats.HasFaithful(s.Geometry.Path) && formats.HasBoard(s.BoardRead().Path)
}

type snapshotEntry struct {
	snap Snap
	// def is the definition and its output fields, handed out as a copy.
	mu  sync.Mutex
	def *webapi.Snapshot
	// touched records every file that a question about this snapshot read, each with the stamp of
	// its first read.
	touched *formats.Touched
	// upload is the host of the files a client sent, nil for a snapshot of the host's own files. A
	// snapshot holds its upload, so it is still readable however many uploads come after it.
	upload *uploadHost
	// changedTiers names the tiers a stale snapshot may have read a moved file through, for a stale
	// error. It names tiers rather than the files in touched, since on a server those are host paths
	// (C28).
	changedTiers func(ctx context.Context) []string
	used         uint64
	// packHashes are the hashes of the packs the definition named, as read, in its order (agni issue
	// 1704). A repeat ingest reads the snapshot again when one has moved.
	packHashes []string
}

// snapshotRegistry holds a host's snapshots. Past max it evicts the least recently asked.
type snapshotRegistry struct {
	mu   sync.Mutex
	m    map[string]*snapshotEntry
	tick uint64
	max  int
}

// defaultSnapshots is how many snapshots a resolver holds when SnapshotLimit is unset. A snapshot is
// small, since what it read is held by the DesignCache beneath it, so this bounds the registry rather
// than memory.
const defaultSnapshots = 256

// orEmptyResolver is r, or a resolver that resolves no projects when r is nil, so a service built
// without one still holds the snapshots its questions name.
func orEmptyResolver(r *ProjectResolver) *ProjectResolver {
	if r == nil {
		return &ProjectResolver{}
	}
	return r
}

func (r *ProjectResolver) registry() *snapshotRegistry {
	r.snapMu.Lock()
	defer r.snapMu.Unlock()
	if r.snaps == nil {
		max := r.SnapshotLimit
		if max <= 0 {
			max = defaultSnapshots
		}
		r.snaps = &snapshotRegistry{m: map[string]*snapshotEntry{}, max: max}
	}
	return r.snaps
}

func (g *snapshotRegistry) get(name string) (*snapshotEntry, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	e, ok := g.m[name]
	if ok {
		g.tick++
		e.used = g.tick
	}
	return e, ok
}

func (g *snapshotRegistry) put(name string, e *snapshotEntry) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.tick++
	e.used = g.tick
	g.m[name] = e
	for len(g.m) > g.max {
		var oldest string
		var at uint64
		for k, v := range g.m {
			if oldest == "" || v.used < at {
				oldest, at = k, v.used
			}
		}
		delete(g.m, oldest)
	}
}

// Snapshot returns the snapshot a question names and a context to answer it under. That context
// records onto the snapshot every file the answer reads.
//
// A snapshot the host no longer holds, evicted or lost to a restart, is ingested again from the
// definition the store kept (agni issue 1639). A snapshot whose files changed since they were read is
// read again when its definition sets refresh, and the context's Refreshes records the tiers that
// changed. Otherwise either is a *SnapshotError, as is a name no store holds.
func (r *ProjectResolver) Snapshot(ctx context.Context, name string) (context.Context, Snap, error) {
	if name == "" {
		return ctx, Snap{}, fmt.Errorf("%w: no snapshot named; ingest the design first", ErrInvalidArgument)
	}
	if r == nil {
		return ctx, Snap{}, &SnapshotError{Name: name}
	}
	e, ok := r.registry().get(name)
	if !ok {
		if e, ok = r.recoverSnapshot(ctx, name); !ok {
			return ctx, Snap{}, &SnapshotError{Name: name}
		}
	}
	if err := r.entryAllowed(ctx, e); err != nil {
		return ctx, Snap{}, err
	}
	if e.touched.Len() > 0 && !e.touched.UnchangedIn(ctx) {
		changed := e.changedTiers(ctx)
		e.mu.Lock()
		def := definitionOf(e.def)
		e.mu.Unlock()
		if !def.GetRefresh() || r.reload == nil {
			return ctx, Snap{}, &SnapshotError{Name: name, Stale: true, Changed: changed}
		}
		fresh, err := r.reload(ctx, name, def)
		if err != nil {
			return ctx, Snap{}, err
		}
		r.registry().put(name, fresh)
		noteRefreshed(ctx, changed)
		e = fresh
	}
	return withTouched(ctx, e.touched), e.snap, nil
}

// allowed returns nil when the caller may read what def reads.
func (r *ProjectResolver) allowed(ctx context.Context, def *webapi.Snapshot) error {
	if r == nil {
		return nil
	}
	return r.Guard.Snapshot(ctx, def)
}

// entryAllowed is allowed for a held snapshot's definition.
func (r *ProjectResolver) entryAllowed(ctx context.Context, e *snapshotEntry) error {
	if r == nil || r.Guard == nil {
		return nil
	}
	e.mu.Lock()
	def := definitionOf(e.def)
	e.mu.Unlock()
	return r.allowed(ctx, def)
}

// recoverSnapshot ingests a snapshot the registry does not hold from the definition the store kept,
// and holds it again. It reports false when no store holds the name, or the definition no longer
// reads, such as an upload whose files went with a restart.
func (r *ProjectResolver) recoverSnapshot(ctx context.Context, name string) (*snapshotEntry, bool) {
	if r.reload == nil {
		return nil, false
	}
	def, err := r.snapshotStore().Get(ctx, name)
	if err != nil {
		return nil, false
	}
	e, err := r.reload(ctx, name, def)
	if err != nil {
		return nil, false
	}
	r.registry().put(name, e)
	return e, true
}

// snapshotStore is the resolver's store of definitions, an in-memory one when none was configured.
func (r *ProjectResolver) snapshotStore() SnapshotStore {
	r.snapMu.Lock()
	defer r.snapMu.Unlock()
	if r.defs == nil {
		r.defs = r.Snapshots
		if r.defs == nil {
			r.defs = NewMemSnapshotStore()
		}
	}
	return r.defs
}

// SnapshotDesign is the stored design, "designs/{design}", whose snapshot is named name, read from
// the definitions store, or "" when the store holds no such snapshot or it names no stored design.
// A replica's diagnostics ask it for a snapshot another replica made (agni issue 2155).
func (r *ProjectResolver) SnapshotDesign(ctx context.Context, name string) string {
	if r == nil {
		return ""
	}
	def, err := r.snapshotStore().Get(ctx, name)
	if err != nil {
		return ""
	}
	return def.GetDesign()
}

// KeepSnapshotAs stores the definition of the snapshot named name under alias too, so a replica
// that never saw name resolves alias to the same snapshot (agni issue 2382). A snapshot this
// resolver can't read is ErrNotFound.
func (r *ProjectResolver) KeepSnapshotAs(ctx context.Context, name, alias string) error {
	if r == nil {
		return fmt.Errorf("%w: no snapshot %s", ErrNotFound, name)
	}
	def, err := r.snapshotStore().Get(ctx, name)
	if err != nil {
		return err
	}
	return r.snapshotStore().Put(ctx, alias, def)
}

// SnapshotsPersist reports whether this resolver's snapshot definitions outlive the process.
func (r *ProjectResolver) SnapshotsPersist() bool {
	return r != nil && r.snapshotStore().Persistent()
}

// Refreshes collects the tiers that refreshed snapshots found changed while answering one request,
// so the transport can say so in a response header (agni issue 1639).
type Refreshes struct {
	mu      sync.Mutex
	changed []string
}

type refreshesKey struct{}

// WithRefreshes returns a context that records refreshes, and the record.
func WithRefreshes(ctx context.Context) (context.Context, *Refreshes) {
	rs := &Refreshes{}
	return context.WithValue(ctx, refreshesKey{}, rs), rs
}

// Changed is every tier a refreshed snapshot found changed, in the order found, each once.
func (rs *Refreshes) Changed() []string {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	return slices.Clone(rs.changed)
}

func noteRefreshed(ctx context.Context, tiers []string) {
	rs, ok := ctx.Value(refreshesKey{}).(*Refreshes)
	if !ok {
		return
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	for _, t := range tiers {
		if !slices.Contains(rs.changed, t) {
			rs.changed = append(rs.changed, t)
		}
	}
}

// OptionalSnapshot is Snapshot for a request where naming none is allowed, returning ok false then.
func (r *ProjectResolver) OptionalSnapshot(ctx context.Context, name string) (context.Context, Snap, bool, error) {
	if name == "" {
		return ctx, Snap{}, false, nil
	}
	ctx, s, err := r.Snapshot(ctx, name)
	return ctx, s, err == nil, err
}

// SnapshotService creates, reads, updates and deletes snapshots (webapi.SnapshotService). It holds what
// a CheckService does, because ingesting with read_board builds the model a check would.
type SnapshotService struct {
	loader         SnapshotLoader
	projects       *ProjectResolver
	specs          param.ParamProvider
	baseConvention string
	// boardAsParts is set by ReadsBoardAsParts.
	boardAsParts bool
	// prepare makes a design's parts before Ingest answers (PreparesWith).
	prepare func(ctx context.Context, name string) error
	// onRequest runs PrepareSnapshot's work (PreparesOnRequest).
	onRequest *snapshotPrep
}

// PreparesWith has Ingest call prepare with the snapshot's name before it answers, so the design's
// parts are written when the open that follows asks for them (agni issue 2509). `agni serve --parts`
// passes DesignViewService.PrepareSnapshot. A prepare that fails leaves Ingest's answer as it was,
// since the request that needs those parts builds them again and reports the error itself. The
// Preparer ingests under its own marker and makes the parts itself, so Ingest skips the call there.
func (s *SnapshotService) PreparesWith(prepare func(ctx context.Context, name string) error) *SnapshotService {
	s.prepare = prepare
	return s
}

// prepared runs the prepare PreparesWith set for name, then answers out.
func (s *SnapshotService) prepared(ctx context.Context, name string, out *webapi.Snapshot) (*webapi.Snapshot, error) {
	if s.prepare != nil && ctx.Value(preparingKey{}) == nil {
		_ = s.prepare(ctx, name)
	}
	return out, nil
}

// ReadsBoardAsParts makes read_board build no model on a host that serves the board from its parts
// (agni issue 2297). The viewer sends read_board on every open, and a model holds the parsed board,
// about 67 MiB for the exercise's pour board, while the viewer reads only parts. With it, read_board
// says whether the design has a board, and the first check, query or pick reads the board. `agni
// serve --parts` sets it, beside DesignViewService.ServeFromParts.
func (s *SnapshotService) ReadsBoardAsParts(on bool) *SnapshotService {
	s.boardAsParts = on
	return s
}

// SnapshotLoader is the loader that ingesting reads through. Ingest always reads the netlist. With
// read_board it also reads the model and its board, which needs a ModelLoader. Every service's
// loader satisfies it, so a test can ingest through whichever loader the service under test holds.
type SnapshotLoader interface {
	Design(ctx context.Context, uri mounts.URI, opts ...ReadOption) (*ir.Design, error)
}

// NewSnapshotService ingests designs into projects' snapshots. baseConvention is the catalog source
// name of the server's --conventions default, as on NewCheckService.
func NewSnapshotService(loader SnapshotLoader, projects *ProjectResolver, specs param.ParamProvider, baseConvention string) *SnapshotService {
	s := &SnapshotService{loader: loader, projects: projects, specs: specs, baseConvention: baseConvention}
	if projects != nil {
		projects.snapMu.Lock()
		if projects.reload == nil {
			projects.reload = func(ctx context.Context, name string, def *webapi.Snapshot) (*snapshotEntry, error) {
				return s.load(ctx, name, def, false)
			}
		}
		projects.snapMu.Unlock()
	}
	return s
}

// held is the snapshot by name, recovered from the store when the registry no longer holds it.
func (s *SnapshotService) held(ctx context.Context, name string) (*snapshotEntry, bool) {
	if e, ok := s.projects.registry().get(name); ok {
		return e, true
	}
	return s.projects.recoverSnapshot(ctx, name)
}

// keep records a snapshot's definition in the store, so the snapshot can be recovered.
func (s *SnapshotService) keep(ctx context.Context, name string, e *snapshotEntry) error {
	if s.projects == nil {
		return nil
	}
	return s.projects.snapshotStore().Put(ctx, name, definitionOf(e.out()))
}

// Ingest creates a snapshot from its definition and reads its netlist, and its board when read_board
// asks. An ingest may name an id already in use with the same definition. That makes no second
// snapshot. Ingest reads what read_board asks and returns the existing one. So a client may send its
// ingest again without first asking, to a host that may or may not hold it. The same id with a
// different definition is ErrAlreadyExists.
func (s *SnapshotService) Ingest(ctx context.Context, req *webapi.IngestRequest) (*webapi.Snapshot, error) {
	// A warm ingest checks every kept part of the design, and the parts read the same files, so the
	// ingest stamps each file once (agni issue 2724).
	ctx = formats.WithStampMemo(ctx)
	def := s.projects.nameStoredEntry(ctx, definitionOf(req.GetSnapshot()))
	if err := s.projects.allowed(ctx, def); err != nil {
		return nil, err
	}
	name := ""
	if id := req.GetSnapshotId(); id != "" {
		if strings.ContainsAny(id, "/ ") {
			return nil, fmt.Errorf("%w: snapshot id %q may not contain a slash or a space", ErrInvalidArgument, id)
		}
		name = "snapshots/" + id
		if e, ok := s.projects.registry().get(name); ok {
			e.mu.Lock()
			same := proto.Equal(definitionOf(e.def), def)
			e.mu.Unlock()
			if !same {
				return nil, fmt.Errorf("%w: %s holds a different definition; update it instead", ErrAlreadyExists, name)
			}
			if !req.GetReadBoard() && !s.designMoved(ctx, e, def) && !s.packsMoved(ctx, e, def) {
				return s.prepared(ctx, name, e.out())
			}
		}
	} else {
		name = "snapshots/" + newSnapshotID()
	}
	e, err := s.load(ctx, name, def, req.GetReadBoard())
	if err != nil {
		return nil, err
	}
	if err := s.keep(ctx, name, e); err != nil {
		return nil, err
	}
	s.projects.registry().put(name, e)
	return s.prepared(ctx, name, e.out())
}

// GetSnapshot returns a snapshot's definition and what it resolved to.
func (s *SnapshotService) GetSnapshot(ctx context.Context, req *webapi.GetSnapshotRequest) (*webapi.Snapshot, error) {
	e, ok := s.held(ctx, req.GetName())
	if !ok {
		return nil, &SnapshotError{Name: req.GetName()}
	}
	if err := s.projects.entryAllowed(ctx, e); err != nil {
		return nil, err
	}
	return e.out(), nil
}

// ListSnapshots lists the snapshots this host holds, by name. The one filter is `uri="..."`.
func (s *SnapshotService) ListSnapshots(ctx context.Context, req *webapi.ListSnapshotsRequest) (*webapi.ListSnapshotsResponse, error) {
	uri, err := parseSnapshotFilter(req.GetFilter())
	if err != nil {
		return nil, err
	}
	g := s.projects.registry()
	g.mu.Lock()
	var all []*snapshotEntry
	for _, e := range g.m {
		all = append(all, e)
	}
	g.mu.Unlock()
	var outs []*webapi.Snapshot
	for _, e := range all {
		o := e.out()
		if uri != "" && o.GetUri() != uri {
			continue
		}
		if s.projects.entryAllowed(ctx, e) != nil {
			continue
		}
		outs = append(outs, o)
	}
	sort.Slice(outs, func(i, j int) bool { return outs[i].GetName() < outs[j].GetName() })
	start := 0
	if t := req.GetPageToken(); t != "" {
		start = sort.Search(len(outs), func(i int) bool { return outs[i].GetName() > t })
	}
	size := int(req.GetPageSize())
	if size <= 0 || size > 100 {
		size = 100
	}
	resp := &webapi.ListSnapshotsResponse{}
	end := min(start+size, len(outs))
	resp.Snapshots = outs[start:end]
	if end < len(outs) {
		resp.NextPageToken = outs[end-1].GetName()
	}
	return resp, nil
}

// UpdateSnapshot replaces a snapshot's definition, whole or by update_mask, and reads it again under
// the same name. An update that cannot be read leaves the snapshot as it was.
func (s *SnapshotService) UpdateSnapshot(ctx context.Context, req *webapi.UpdateSnapshotRequest) (*webapi.Snapshot, error) {
	name := req.GetSnapshot().GetName()
	old, ok := s.held(ctx, name)
	if !ok {
		return nil, &SnapshotError{Name: name}
	}
	if err := s.projects.entryAllowed(ctx, old); err != nil {
		return nil, err
	}
	old.mu.Lock()
	def := definitionOf(old.def)
	old.mu.Unlock()
	next := definitionOf(req.GetSnapshot())
	if paths := req.GetUpdateMask().GetPaths(); len(paths) == 0 {
		def = next
	} else {
		for _, p := range paths {
			switch p {
			case "uri":
				def.Uri = next.GetUri()
			case "board_uri":
				def.BoardUri = next.GetBoardUri()
			case "geometry_uri":
				def.GeometryUri = next.GetGeometryUri()
			case "as_named":
				def.AsNamed = next.GetAsNamed()
			case "overlay":
				def.Overlay = next.GetOverlay()
			case "files":
				def.Files = next.GetFiles()
			case "flatten_hierarchy":
				def.FlattenHierarchy = next.GetFlattenHierarchy()
			case "refresh":
				def.Refresh = next.GetRefresh()
			case "design":
				def.Design = next.GetDesign()
			case "rule_sets":
				def.RuleSets = next.GetRuleSets()
			case "ignore_default_rule_sets":
				def.IgnoreDefaultRuleSets = next.GetIgnoreDefaultRuleSets()
			default:
				return nil, fmt.Errorf("%w: %q is not a field UpdateSnapshot can change; it can change uri, design, rule_sets, ignore_default_rule_sets, board_uri, geometry_uri, as_named, overlay, files, flatten_hierarchy and refresh", ErrInvalidArgument, p)
			}
		}
	}
	if err := s.projects.allowed(ctx, def); err != nil {
		return nil, err
	}
	e, err := s.load(ctx, name, def, req.GetReadBoard())
	if err != nil {
		return nil, err
	}
	if err := s.keep(ctx, name, e); err != nil {
		return nil, err
	}
	s.projects.registry().put(name, e)
	return e.out(), nil
}

// DeleteSnapshot forgets a snapshot, its kept definition included, so it is not recovered. The
// DesignCache keeps what it read for another snapshot to use.
func (s *SnapshotService) DeleteSnapshot(ctx context.Context, req *webapi.DeleteSnapshotRequest) (*emptypb.Empty, error) {
	if e, ok := s.projects.registry().get(req.GetName()); ok {
		if err := s.projects.entryAllowed(ctx, e); err != nil {
			return nil, err
		}
	} else if def, err := s.projects.snapshotStore().Get(ctx, req.GetName()); err == nil {
		if err := s.projects.allowed(ctx, def); err != nil {
			return nil, err
		}
	}
	g := s.projects.registry()
	g.mu.Lock()
	_, ok := g.m[req.GetName()]
	delete(g.m, req.GetName())
	g.mu.Unlock()
	if err := s.projects.snapshotStore().Delete(ctx, req.GetName()); err != nil {
		return nil, err
	}
	if !ok {
		return nil, &SnapshotError{Name: req.GetName()}
	}
	return &emptypb.Empty{}, nil
}

// load resolves a definition and reads it, into an entry not yet in the registry.
func (s *SnapshotService) load(ctx context.Context, name string, def *webapi.Snapshot, readBoard bool) (*snapshotEntry, error) {
	defer timing.Begin(ctx, "ingest")()
	uri, err := s.designURI(ctx, def)
	if err != nil {
		return nil, err
	}
	u, err := ParseArtifactURI(uri)
	if err != nil {
		return nil, err
	}
	board, err := optionalArtifactURI(def.GetBoardUri())
	if err != nil {
		return nil, err
	}
	geometry, err := optionalArtifactURI(def.GetGeometryUri())
	if err != nil {
		return nil, err
	}
	// A design sent as files is read from them alone, through a host of its own (agni issue 1061).
	res, ld := s.projects, s.loader
	var up *uploadHost
	if len(def.GetFiles()) > 0 {
		if up, err = s.projects.uploaded(u.Mount, def.GetFiles()); err != nil {
			return nil, err
		}
		res, ld = up.resolver, up.loader
	}
	packs, packHashes, err := s.definitionPacks(ctx, def)
	if err != nil {
		return nil, err
	}
	ov, err := res.OverlayUnder(ctx, u, packs, def.GetOverlay(), s.baseConvention)
	if err != nil {
		return nil, err
	}
	ov = ov.WithFlattenHierarchy(def.GetFlattenHierarchy())
	nu, bu, gu, err := res.TierURIs(ctx, u, board, def.GetAsNamed())
	if err != nil {
		return nil, err
	}
	if !geometry.IsZero() {
		gu = geometry
	}
	e := &snapshotEntry{
		snap:       Snap{Name: name, Design: u, Netlist: nu, Board: bu, Geometry: gu, AsNamed: def.GetAsNamed(), Overlay: ov, Config: def.GetOverlay(), Packs: packs},
		upload:     up,
		touched:    formats.NewTouched(),
		packHashes: packHashes,
	}
	rctx := withTouched(ctx, e.touched)
	out := proto.Clone(def).(*webapi.Snapshot)
	out.Name = name
	out.Tiers = &webapi.SnapshotTiers{NetlistUri: nu.String(), GeometryUri: gu.String()}
	out.RoutingKey = s.projects.routingKey(DesignIdentity(def.GetDesign(), nu.String()))
	if !bu.IsZero() {
		out.Tiers.BoardUri = bu.String()
	}
	if up != nil {
		e.snap.Loader, e.snap.Projects = up.loader, up.resolver
	}
	if res.Store != nil {
		if _, p, err := res.Store.ResolveDesign(ctx, u); err == nil && p != nil {
			out.Project = p.GetName()
		}
	}
	// Without read_board nothing is read. Opening a KiCad design draws from its schematic's geometry,
	// and it parses the netlist only for the first check or query. Reading the netlist here added a
	// second of parsing to Jetson's open in the browser. A design that cannot be read fails at its
	// first question, as it did before snapshots. With read_board, Ingest builds and keeps the model a
	// check would build, board included (agni issue 1061), unless the host serves the board from its
	// parts (ReadsBoardAsParts).
	if !readBoard {
	} else if s.boardAsParts {
		if br := boardReadURI(nu, bu); formats.HasBoard(br.Path) {
			out.Tiers.BoardRead = true
			if p, ok := ld.(interface{ BoardPersisted(mounts.URI) bool }); ok {
				out.Tiers.BoardPersisted = p.BoardPersisted(br)
			}
		}
	} else if ml, ok := ld.(ModelLoader); !ok {
		return nil, fmt.Errorf("%w: this host reads no boards, so read_board cannot be honoured", ErrInvalidArgument)
	} else if b, err := buildModelEntry(rctx, ml, nu, bu, ov, s.specs, ReadBoard, nil); err != nil {
		return nil, err
	} else if b.model.HasBoard() {
		out.Tiers.BoardRead = true
		if p, ok := ld.(interface{ BoardPersisted(mounts.URI) bool }); ok {
			out.Tiers.BoardPersisted = p.BoardPersisted(boardReadURI(nu, bu))
		}
		// The comparison only reads the board, so it takes the one the cache keeps (agni issue 2195).
		if bg, _, err := readOnlyBoard(rctx, ml, boardReadURI(nu, bu)); err == nil && bg != nil {
			out.Consistency = consistency(b.model.Components(), bg)
		}
	}
	// The netlist tier's hash covers every file in the design's folder, board and sub-sheets included
	// (agni issue 1498). A host that knows a file's hash, from its stamp or from the server's listing,
	// doesn't read the file for it.
	tiers := []mounts.URI{nu, bu, gu}
	e.snap.Revision = revisionOf(def, tiers, tierHash(rctx, ld, nu))
	e.changedTiers = func(context.Context) []string {
		// A tier whose own file moved is named alone. A touched name is the file's path in a host's
		// tree or on its disk, and either ends with the tier's path in its mount.
		var moved []string
		for _, n := range e.touched.Changed() {
			n = strings.ReplaceAll(n, `\`, "/")
			for _, t := range tiers {
				if !t.IsZero() && strings.HasSuffix(n, "/"+t.Path) && !slices.Contains(moved, t.String()) {
					moved = append(moved, t.String())
				}
			}
		}
		if len(moved) > 0 {
			return moved
		}
		// The file that moved was one a tier read beneath its entry (a sub-sheet, a symbol library),
		// so every tier is named, since any of them may have read it.
		var all []string
		for _, t := range tiers {
			if !t.IsZero() && !slices.Contains(all, t.String()) {
				all = append(all, t.String())
			}
		}
		return all
	}
	out.RevisionId = e.snap.Revision
	e.def = out
	return e, nil
}

// designURI is the URI a definition reads: its uri, or the entry of the design it names.
func (s *SnapshotService) designURI(ctx context.Context, def *webapi.Snapshot) (string, error) {
	name := def.GetDesign()
	if name == "" {
		return def.GetUri(), nil
	}
	if def.GetUri() != "" || len(def.GetFiles()) > 0 {
		return "", fmt.Errorf("%w: a snapshot names its design by design or by uri and files, not both", ErrInvalidArgument)
	}
	if s.projects == nil || s.projects.Designs == nil {
		return "", fmt.Errorf("%w: this host looks up no design names; ingest the design by uri", ErrFailedPrecondition)
	}
	d, err := s.projects.Designs.Design(ctx, name)
	if err != nil {
		return "", err
	}
	if d.GetEntryUri() == "" {
		return "", fmt.Errorf("%w: %s has no artifact a reader opens yet; put its netlist, schematic or board first", ErrFailedPrecondition, name)
	}
	return d.GetEntryUri(), nil
}

// definitionPacks looks up the packs a definition names and returns them with each one's hash, in
// order (agni issue 1704). A definition naming none returns nil.
func (s *SnapshotService) definitionPacks(ctx context.Context, def *webapi.Snapshot) ([]*storepb.KeptRecord, []string, error) {
	names, err := s.packNamesOf(ctx, def)
	if err != nil || len(names) == 0 {
		return nil, nil, err
	}
	var lookup KeptLookup
	if s.projects != nil {
		lookup = s.projects.Packs
	}
	packs, err := ResolveKept(ctx, lookup, names)
	if err != nil {
		return nil, nil, err
	}
	hashes := make([]string, 0, len(packs))
	for _, p := range packs {
		hashes = append(hashes, p.GetHash())
	}
	return packs, hashes, nil
}

// packsMoved reports whether a pack the entry read under has changed or gone since.
func (s *SnapshotService) packsMoved(ctx context.Context, e *snapshotEntry, def *webapi.Snapshot) bool {
	_, now, err := s.definitionPacks(ctx, def)
	return err != nil || !slices.Equal(now, e.packHashes)
}

// packNamesOf is the libraries and rule sets a definition reads under, in the order they layer. A
// definition naming a stored design reads under the design's libraries first, then its project's
// default rule sets, then the rule sets it names (agni issues 1756, 2433, 2451), so a design added
// from a project reads under that project's library and rule set with no --rule-set.
// ignore_default_rule_sets leaves out the project's, and keeps the design's libraries, since without
// them the design reads wrong. A definition naming files reads under the named rule sets alone. A
// name given twice applies once, at its first place.
func (s *SnapshotService) packNamesOf(ctx context.Context, def *webapi.Snapshot) ([]string, error) {
	for _, n := range def.GetRuleSets() {
		if _, ok := ruleSetsKind.id(n); !ok {
			return nil, ruleSetsKind.badName(n)
		}
	}
	if err := checkReadConfig(def.GetReadConfig()); err != nil {
		return nil, err
	}
	if def.GetDesign() == "" || s.projects == nil {
		return appendNew(readConfigRefs(def.GetReadConfig()), def.GetRuleSets()...), nil
	}
	var attached []string
	switch {
	case s.projects.AttachedPacks != nil:
		var err error
		if attached, err = s.projects.AttachedPacks(ctx, def.GetDesign(), !def.GetIgnoreDefaultRuleSets()); err != nil {
			return nil, err
		}
	case s.projects.Designs != nil:
		d, err := s.projects.Designs.Design(ctx, def.GetDesign())
		if err != nil {
			return nil, err
		}
		attached = readConfigRefs(d.GetReadConfig())
	}
	// The request's read_config replaces, kind by kind, what the design and its project name (agni
	// issue 2678).
	return appendNew(withReadConfig(attached, def.GetReadConfig()), def.GetRuleSets()...), nil
}

// appendNew appends each of more that list does not hold yet, in order.
func appendNew(list []string, more ...string) []string {
	out := slices.Clone(list)
	for _, m := range more {
		if !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	return out
}

// designMoved reports whether a snapshot that names its design must be read again on a repeat
// ingest: its files changed since they were read, or the design's entry is another file now. A
// repeat ingest by design name then reads the design as it is, rather than returning a snapshot
// every question would refuse as stale.
func (s *SnapshotService) designMoved(ctx context.Context, e *snapshotEntry, def *webapi.Snapshot) bool {
	if def.GetDesign() == "" {
		return false
	}
	if e.touched.Len() > 0 && !e.touched.UnchangedIn(ctx) {
		return true
	}
	uri, err := s.designURI(ctx, def)
	return err != nil || uri != e.snap.Design.String()
}

// DesignLookup finds a design by its resource name, "designs/{design}". An unknown name is
// ErrNotFound.
type DesignLookup interface {
	Design(ctx context.Context, name string) (*webapi.Design, error)
}

// nameStoredEntry reads a definition that names a stored design's current entry by its uri, and
// nothing else, as a definition naming the design (agni issue 2627). The ingest side prepares a
// stored design by name, so a serve replica holds the design's parts under that read and none under
// a read of its entry's path. The comparison picker's tree, a link and an agent can each name the
// path. A definition that names any other tier, its files or as_named reads as it was written, and
// so does a uri whose first folder names no stored design or whose design has moved on to another
// entry. Without a design lookup, or when the lookup fails, it changes nothing.
func (r *ProjectResolver) nameStoredEntry(ctx context.Context, def *webapi.Snapshot) *webapi.Snapshot {
	if r == nil || r.Designs == nil || def.GetDesign() != "" || def.GetUri() == "" || def.GetBoardUri() != "" || def.GetGeometryUri() != "" || def.GetAsNamed() || len(def.GetFiles()) > 0 {
		return def
	}
	u, err := mounts.ParseURI(def.GetUri())
	if err != nil {
		return def
	}
	id, _, ok := strings.Cut(u.Path, "/")
	if !ok || id == "" {
		return def
	}
	name := StandaloneDesignName(id)
	// A folder that is no design's id, or a lookup that fails, leaves the read by path, which is what
	// the definition asked for.
	if d, err := r.Designs.Design(ctx, name); err != nil || d.GetEntryUri() != def.GetUri() {
		return def
	}
	out := proto.Clone(def).(*webapi.Snapshot)
	out.Uri, out.Design = "", name
	return out
}

// DesignSnapshotID is the snapshot id every client uses for a snapshot that names a design, and
// optionally rule sets, and no other definition (agni issues 1695, 1704, 2451). It is "d-" and the
// first 16 hex digits of a SHA-256. With no rule sets the hash is of the design's name alone. With
// rule sets it is of the name and each rule set's name in order, each after a NUL, so one design
// checked under two lists is two snapshots. Two clients opening one design under the same rule sets
// then ingest once, since Ingest returns the snapshot an id already holds for the same definition.
func DesignSnapshotID(design string, ruleSets ...string) string {
	h := sha256.New()
	h.Write([]byte(design))
	for _, p := range ruleSets {
		h.Write([]byte{0})
		h.Write([]byte(p))
	}
	return "d-" + hex.EncodeToString(h.Sum(nil))[:16]
}

// out is a copy of the entry's definition and outputs.
func (e *snapshotEntry) out() *webapi.Snapshot {
	e.mu.Lock()
	defer e.mu.Unlock()
	return proto.Clone(e.def).(*webapi.Snapshot)
}

// definitionOf is a snapshot's definition fields alone.
func definitionOf(s *webapi.Snapshot) *webapi.Snapshot {
	return &webapi.Snapshot{
		Uri:         s.GetUri(),
		BoardUri:    s.GetBoardUri(),
		GeometryUri: s.GetGeometryUri(),
		AsNamed:     s.GetAsNamed(),
		Overlay:     s.GetOverlay(),
		Files:       s.GetFiles(),
		Refresh:     s.GetRefresh(),
		Design:      s.GetDesign(),
		RuleSets:    s.GetRuleSets(),

		IgnoreDefaultRuleSets: s.GetIgnoreDefaultRuleSets(),
		FlattenHierarchy:      s.GetFlattenHierarchy(),
	}
}

// tierHash is a tier's DesignHash, for a loader that hashes, or "".
func tierHash(ctx context.Context, loader SnapshotLoader, t mounts.URI) string {
	hasher, _ := loader.(interface {
		DesignHash(ctx context.Context, uri mounts.URI) (string, error)
	})
	if hasher == nil || t.IsZero() {
		return ""
	}
	c, _ := hasher.DesignHash(ctx, t)
	return c
}

// revisionOf hashes a definition with the tiers it resolved to and its netlist entry's content, so
// two hosts that read one definition over the same netlist name one revision.
func revisionOf(def *webapi.Snapshot, tiers []mounts.URI, netlistHash string) string {
	h := sha256.New()
	b, _ := proto.MarshalOptions{Deterministic: true}.Marshal(def)
	h.Write(b)
	for _, t := range tiers {
		h.Write([]byte{0})
		h.Write([]byte(t.String()))
	}
	h.Write([]byte{0})
	h.Write([]byte(netlistHash))
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// consistency compares a netlist's reference designators with a board's placements.
func consistency(netlist []*ir.Component, board *geom.BoardGeometry) *webapi.SnapshotConsistency {
	inNetlist := map[string]bool{}
	for _, c := range netlist {
		inNetlist[c.GetRefDes()] = true
	}
	onBoard := map[string]bool{}
	for _, p := range board.GetPlacements() {
		onBoard[p.GetRefDes()] = true
	}
	c := &webapi.SnapshotConsistency{}
	c.BoardOnly, c.BoardOnlyCount = onlyIn(onBoard, inNetlist)
	c.NetlistOnly, c.NetlistOnlyCount = onlyIn(inNetlist, onBoard)
	return c
}

// onlyIn is the names in a and not b, sorted, at most 20, and how many there are.
func onlyIn(a, b map[string]bool) ([]string, int32) {
	var out []string
	for n := range a {
		if n != "" && !b[n] {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	n := num.Int32(len(out))
	if len(out) > 20 {
		out = out[:20]
	}
	return out, n
}

// newSnapshotID is a random id, 16 hex digits.
func newSnapshotID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// parseSnapshotFilter reads the one supported AIP-160 filter, `uri="..."`. Anything else is an error,
// as with parseReviewFilter.
func parseSnapshotFilter(filter string) (string, error) {
	f := strings.TrimSpace(filter)
	if f == "" {
		return "", nil
	}
	v, ok := strings.CutPrefix(f, "uri=")
	if !ok || len(v) < 2 || v[0] != '"' || v[len(v)-1] != '"' {
		return "", fmt.Errorf("%w: filter %q is not supported; the only supported filter is uri=\"<uri>\"", ErrInvalidArgument, filter)
	}
	return v[1 : len(v)-1], nil
}

// Snapshots is the SnapshotService over this service's loader and resolver, which holds the snapshots
// its questions name (agni issue 1061).
func (s *DesignViewService) Snapshots() *SnapshotService {
	return NewSnapshotService(s.loader, s.projects, nil, "")
}

// Snapshots is the SnapshotService over this service's loader, resolver and datasheet corpus.
func (s *QueryService) Snapshots() *SnapshotService {
	return NewSnapshotService(s.loader, s.projects, s.specs, "")
}

// Snapshots is the SnapshotService over this service's loader, resolver, datasheet corpus and base
// convention, as CheckService.Snapshots is.
func (s *ReviewService) Snapshots() *SnapshotService {
	return NewSnapshotService(s.loader, s.projects, s.specs, s.baseConvention)
}

// Snapshots is the SnapshotService over this service's loader and resolver.
func (s *DiffService) Snapshots() *SnapshotService {
	return NewSnapshotService(s.loader, s.projects, nil, "")
}
