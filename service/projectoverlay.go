package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/timing"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	"github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// ProjectResolver holds the two ports a rule-running surface needs to answer "whose config applies
// to this design". The store maps an artifact to its project, and the loader turns that project's
// config into engine inputs.
//
// Every surface that runs rules needs both or neither, so they are one constructor parameter. When
// each surface wired them itself, --conventions once reached `agni check` and not `agni review`
// (WS3-102, WS3-109).
//
// A nil resolver means this deployment resolves no projects, and every design runs as one in no
// project, as on a server started with no descriptors.
type ProjectResolver struct {
	Store  ProjectStore
	Config ConfigResolver
	// SnapshotLimit is how many snapshots the resolver holds before evicting the least recently asked
	// (agni issue 1061). Zero means defaultSnapshots.
	SnapshotLimit int
	// DesignFilesMaxBytes is the most a design's files may add up to, archive members counted
	// unpacked (agni issue 1998). It bounds ListDesignFiles and a design a client sends as files. Zero
	// takes DesignFilesMaxBytes.
	DesignFilesMaxBytes int64
	// Cache is the host's design cache. The cache each sent design reads through shares its byte
	// budget (agni issue 1972). Nil leaves those caches unbounded by bytes.
	Cache *DesignCache
	// Uploads builds the host for reading a design that a client sends as files (see UploadHost).
	// Nil means this host takes no files, and an ingest of one is refused.
	Uploads UploadHost
	// UploadMaxBytes caps the uploaded content the host keeps. Past the cap the host drops the least
	// recently used. Zero means defaultUploadBytes.
	UploadMaxBytes int64
	// Blobs keeps uploaded contents on disk, so they outlive a restart (agni issue 1739). Every
	// upload is written to it as well as to the in-memory cache, and a read the cache misses falls
	// back to it. Nil keeps uploads in memory only.
	Blobs UploadStore
	// Snapshots keeps snapshot definitions, so a question on a snapshot the registry evicted is
	// answered after ingesting it again, and so is one a restart lost when the store outlives the
	// process (agni issue 1639). Nil means an in-memory store.
	Snapshots SnapshotStore
	// Designs looks a design up by its resource name, "designs/{design}", for a snapshot that names
	// its design instead of a URI (agni issue 1695). A DesignCatalog satisfies it. Nil means this host
	// resolves no design names, and such an ingest is refused.
	Designs DesignLookup
	// AttachedPacks lists what a stored design is read and checked under before the rule sets a
	// snapshot names: the design's own libraries, then, when defaults is true, its project's default
	// rule sets (agni issues 2433, 2451). DesignService.AttachedPacks is one. Nil reads a design under
	// its own libraries, from Designs.
	AttachedPacks func(ctx context.Context, design string, defaults bool) ([]string, error)
	// Packs looks a library or a rule set up by its resource name, for a snapshot that reads under
	// either (agni issue 2451). Keepers satisfies it. Nil means this host keeps neither, and an ingest
	// naming one is refused.
	Packs KeptLookup
	// Guard refuses a snapshot whose design or files come from a private source the caller can't
	// read, however the caller names it (agni issue 1728). Nil lets every caller read every snapshot.
	Guard *AccessGuard
	// Routing numbers each snapshot's design for Snapshot.routing_key (agni issue 1827). Nil issues no
	// key.
	Routing *DesignKeys

	snapMu sync.Mutex
	snaps  *snapshotRegistry
	ups    *uploads
	defs   SnapshotStore
	// reload ingests a definition again under its name. The SnapshotService sets it, since only it
	// holds the loader and the parameter provider an ingest reads through.
	reload func(ctx context.Context, name string, def *webapi.Snapshot) (*snapshotEntry, error)
}

// Overlay composes the config for one design, its project's where it has one, and the request's own
// on top. A design in no project gets the request's config alone. The serve flags reach a run
// another way. The services hold the catalog and the datasheet provider, and the process holds the
// lexicon, so an overlay never holds the flags (agni issue 755).
//
// Finding NO descriptor is not an error, since a loose file belongs to no project, and neither is an
// unknown mount. A descriptor that EXISTS and does not parse is
// returned as an error, as ResolveDesign reports it. Swallowing it once ran the design against the
// built-in vocabulary. On one folder that gave 40 findings the project's lexicon would not have
// raised, and missed 95 it would have (#307). A malformed descriptor for an UNRELATED design still
// does not surface here. See docsite/content/architecture/projects-and-designs.md#resolution-is-an-interface-not-a-path-convention.
func (r *ProjectResolver) Overlay(ctx context.Context, uri mounts.URI, req *webapi.OverlayConfig, baseConvention string) (Overlay, error) {
	return r.OverlayUnder(ctx, uri, nil, req, baseConvention)
}

// OverlayUnder is Overlay with packs layered between the design's config and the request's, each in
// the order given (agni issue 1704). OverlayFor says how a pack layers.
func (r *ProjectResolver) OverlayUnder(ctx context.Context, uri mounts.URI, packs []*storepb.KeptRecord, req *webapi.OverlayConfig, baseConvention string) (Overlay, error) {
	defer timing.Begin(ctx, "resolve.overlay")()
	var p *webapi.Project
	var d *webapi.Design
	// A caller asking for the built-in catalog is treated as though the design belonged to no
	// project, so resolution is skipped rather than its result filtered out afterwards.
	if req.GetIgnoreProject() {
		// The project's config is skipped, and a pack's still layers, so only a pack resolves refs.
		var resolver ConfigResolver
		if r != nil && len(packs) > 0 {
			resolver = r.Config
		}
		return overlayFor(ctx, resolver, nil, nil, nil, packs, req, baseConvention)
	}
	if r != nil && r.Store != nil {
		design, project, err := r.Store.ResolveDesign(ctx, uri)
		switch {
		case err == nil:
			p, d = project, design
		case errors.Is(err, ErrNotFound):
			// Nothing to resolve against (an unknown mount). Same as having no descriptor.
		default:
			return Overlay{}, err
		}
	}
	var resolver ConfigResolver
	if r != nil {
		resolver = r.Config
	}
	var store ProjectStore
	if r != nil {
		store = r.Store
	}
	ov, err := overlayFor(ctx, resolver, store, p, d, packs, req, baseConvention)
	if err != nil {
		return Overlay{}, err
	}
	// If a design declares that its netlist is read whole, every surface reads it whole, the browser
	// included, with no flag (agni issue 1102).
	return ov.WithFlattenHierarchy(d.GetFlattenHierarchy()), nil
}

// Checklists returns the checklists a design reads and the project's name. The checklists are its
// project's and its own, with inherited ones first in the order ResolveExtends composes them. A
// design in no project still has the checklists it declares itself. A design resolving nothing
// returns (nil, "", nil), and so does a deployment that resolves none. A project whose chain declares
// none returns (nil, name, nil). A caller can then tell an operator which fix applies. A descriptor
// that exists and does not parse is an error, as for Overlay.
func (r *ProjectResolver) Checklists(ctx context.Context, uri mounts.URI) ([]*webapi.NamedChecklist, string, error) {
	cfg, project, err := r.designConfig(ctx, uri)
	if err != nil || cfg == nil {
		return nil, project, err
	}
	return cfg.GetChecklists(), project, nil
}

// QuerySets returns the query sets a design keeps and the project's name. The sets are its project's
// and its own, inherited ones first. An absent project and an empty one answer as they do for
// Checklists. Only the query-set tier is resolved, so a listing reads no profile, corpus or library,
// and a broken one cannot fail it. A set file that does not parse fails the listing, since leaving it
// out would read as the design having no such set.
func (r *ProjectResolver) QuerySets(ctx context.Context, uri mounts.URI) ([]NamedQuerySet, string, error) {
	cfg, project, err := r.designConfig(ctx, uri)
	if err != nil || cfg == nil {
		return nil, project, err
	}
	uris := cfg.GetQuerySetUris()
	if len(uris) == 0 {
		return nil, project, nil
	}
	if r.Config == nil {
		return nil, "", fmt.Errorf("%w: %s names query sets and this host cannot resolve project config", ErrInvalidArgument, uri)
	}
	res, err := r.Config.ResolveConfig(ctx, &webapi.AnalysisConfig{QuerySetUris: uris}, project)
	if err != nil {
		return nil, "", err
	}
	return res.QuerySets, project, nil
}

// designConfig returns the config a design composes and the project's name. The config is its
// project's chain with the design's own descriptor layered on top, as OverlayFor composes it. A uri
// naming no design returns a nil config.
func (r *ProjectResolver) designConfig(ctx context.Context, uri mounts.URI) (*webapi.AnalysisConfig, string, error) {
	if r == nil || r.Store == nil {
		return nil, "", nil
	}
	d, p, err := r.Store.ResolveDesign(ctx, uri)
	switch {
	case errors.Is(err, ErrNotFound):
		return nil, "", nil
	case err != nil:
		return nil, "", err
	case d == nil:
		return nil, "", nil
	}
	inherited, err := ResolveExtends(ctx, r.Store, p)
	if err != nil {
		return nil, "", err
	}
	return mergeConfig(inherited, d.GetConfig()), p.GetName(), nil
}

// PackChecklists returns the checklists that packs declare, and the pack each one came from. Packs
// layer in order, so a later pack's checklist replaces an earlier one's of the same name and keeps
// its place (agni issue 1746). `agni review --pack` and the viewer's Review panel both list them
// this way, so the first is the default in both.
func PackChecklists(packs []*storepb.KeptRecord) ([]*webapi.NamedChecklist, map[string]string) {
	var lists []*webapi.NamedChecklist
	from := map[string]string{}
	for _, p := range packs {
		for _, c := range p.GetConfig().GetChecklists() {
			i := slices.IndexFunc(lists, func(have *webapi.NamedChecklist) bool { return have.GetName() == c.GetName() })
			if i < 0 {
				lists = append(lists, c)
			} else {
				lists[i] = c
			}
			from[c.GetName()] = p.GetName()
		}
	}
	return lists, from
}

// PickChecklist returns the checklist called name, or the first, which is the project's default, when
// name is empty. It returns nil when there is none.
func PickChecklist(lists []*webapi.NamedChecklist, name string) *webapi.NamedChecklist {
	for _, c := range lists {
		if name == "" || c.GetName() == name {
			return c
		}
	}
	return nil
}

// DeclaredChecklists names what a project does declare, for a message saying it lacks the one asked
// for.
func DeclaredChecklists(lists []*webapi.NamedChecklist) string {
	if len(lists) == 0 {
		return "which declares none"
	}
	names := make([]string, 0, len(lists))
	for _, c := range lists {
		names = append(names, c.GetName())
	}
	return "which declares " + strings.Join(names, ", ")
}

// RunProvenance records which config tiers a run actually had attached. A results document's
// RunConfig records the same value.
//
// The answer has two sources. A deployment composes its startup flags into the service's own catalog
// and specs, and a project composes its own onto the request. A document built from only the first
// reports `params: false` for a run scored against a project's seeded corpus.
type RunProvenance struct {
	Params      bool
	Profiles    bool
	Intent      bool
	Conventions string
	// DatasheetsLeftOut names each datasheet service the config named and the host could not open
	// (agni issue 2536).
	DatasheetsLeftOut []string
}

// Provenance reports what a run under this overlay actually had attached, meaning this overlay's own
// tiers unioned with the deployment defaults the caller composed into its catalog and specs.
//
// Union rather than override, because the two stack for every tier except the convention. A server
// started with --profile-path serving a project that also declares profiles runs BOTH. The convention
// is already resolved here, since a request-supplied one replaces whatever was in place (WS3-124), so
// conventionName wins and the deployment's name is only the fallback.
func (o Overlay) Provenance(deployment RunProvenance) RunProvenance {
	p := RunProvenance{
		Params:      o.Specs != nil || deployment.Params,
		Profiles:    o.Profiles || deployment.Profiles,
		Intent:      o.Intent || deployment.Intent,
		Conventions: o.conventionName,
		// A deployment's own datasheet services open at start, or the server does not start, so only
		// the overlay's config can leave one out.
		DatasheetsLeftOut: o.DatasheetsLeftOut,
	}
	if p.Conventions == "" {
		p.Conventions = deployment.Conventions
	}
	return p
}

// RunConfigProto is the one place a RunProvenance becomes a results document's RunConfig, so the CLI's
// check path and the service's review path cannot describe the same tiers differently.
func RunConfigProto(p RunProvenance, ratifiedFloor float64) *checkspb.RunConfig {
	return &checkspb.RunConfig{
		Params:            p.Params,
		Profiles:          p.Profiles,
		Intent:            p.Intent,
		Conventions:       p.Conventions,
		RatifiedFloor:     ratifiedFloor,
		DatasheetsLeftOut: p.DatasheetsLeftOut,
	}
}

// SpecsOver returns the datasheet corpus this run should use. It layers the project's own corpus over
// the shared one (--params or --params-url) per MPN, so the project decides every part it seeds and
// the shared corpus answers for the rest (agni issue 749). Each citation names its corpus. A limit
// transcribed outside the project now decides some of the project's verdicts, and a reader has to be
// able to see which. DECISIONS.md records the reversal from the project replacing the shared corpus
// outright. It returns nil when neither exists.
func (o Overlay) SpecsOver(shared param.ParamProvider) param.ParamProvider {
	if o.Specs == nil && shared == nil {
		return nil
	}
	return param.Layered{{Name: param.CorpusProject, Provider: o.Specs}, {Name: param.CorpusShared, Provider: shared}}
}

// Sources resolves an artifact ref to the artifact each tier should read, applying the enclosing
// design's declaration when there is one.
//
// This is the served counterpart of what `cmd/agni` does around `ResolveSources`. Without it a
// netlist entry drew an auto-layout on the server while the CLI drew the declared companion's real
// sheets (agni issue 656, C32).
//
// A nil resolver, a resolver with no store, and a ref belonging to no declared design all yield the
// ref in every tier. That is the ordinary case for a mounted folder, not an error.
//
// isDir is derived rather than stat'ed (C13). A design's URI IS its directory, since `fsstore` sets
// it from the descriptor's folder, so only a ref equal to it names the design.
//
// asNamed comes off the request, because the CLI is a client of these services and its --as-named
// asks for the file it named.
func (r *ProjectResolver) Sources(ctx context.Context, uri mounts.URI, asNamed bool) (Resolution, error) {
	ref := uri.String()
	plain := Resolution{DesignSources: DesignSources{NetlistURI: ref, BoardURI: ref, GeometryURI: ref}}
	if r == nil || r.Store == nil {
		return plain, nil
	}
	d, _, err := r.Store.ResolveDesign(ctx, uri)
	if err != nil {
		return plain, err
	}
	return ResolveSources(d, ref, d != nil && ref == d.GetUri(), asNamed), nil
}

// TierURIs returns Sources with the refs parsed back into artifact URIs, the form every read takes.
//
// It is the one call a service makes to learn which artifact each tier should open. Resolving here
// rather than in the loader keeps the loader a reader of what it is handed, so a caller can read a
// companion as a netlist by naming it.
//
// boardOverride is the request's own board_uri and it WINS over the design's declaration, matching
// `--board-path` on the CLI. A zero override, which is nearly every call, leaves the declared board.
func (r *ProjectResolver) TierURIs(ctx context.Context, u mounts.URI, boardOverride mounts.URI, asNamed bool) (netlist, board, geometry mounts.URI, err error) {
	defer timing.Begin(ctx, "resolve.tiers")()
	src, err := r.Sources(ctx, u, asNamed)
	if err != nil {
		return u, boardOverride, u, err
	}
	if netlist, err = ParseArtifactURI(src.NetlistURI); err != nil {
		return u, boardOverride, u, err
	}
	if geometry, err = ParseArtifactURI(src.GeometryURI); err != nil {
		return u, boardOverride, u, err
	}
	board = boardOverride
	if board.IsZero() && src.BoardURI != src.NetlistURI {
		// Only when the design declared a SEPARATE board. Otherwise leave it zero, so BuildModel reads
		// the netlist artifact for copper when it has any, and errors on a non-board override.
		if board, err = ParseArtifactURI(src.BoardURI); err != nil {
			return u, boardOverride, u, err
		}
	}
	return netlist, board, geometry, nil
}

// designFilesMax is r's bound on a design's files, DesignFilesMaxBytes when r sets none.
func (r *ProjectResolver) designFilesMax() int64 {
	if r == nil || r.DesignFilesMaxBytes <= 0 {
		return DesignFilesMaxBytes
	}
	return r.DesignFilesMaxBytes
}
