package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// DesignReader reads designs that stand alone, each by its id (agni issue 1693). A design ties to no
// project. It is its files plus the record its `design.yaml` holds, and a project lists designs by
// reference (agni issue 1694). A mounted folder is a DesignReader and nothing more, so its designs
// stay read-only.
//
// A design's name on the wire is "designs/{design}". Each method returns designs with that name set.
type DesignReader interface {
	// Design returns one design by id. An id naming nothing is ErrNotFound.
	Design(ctx context.Context, id string) (*webapi.Design, error)
	// Designs returns every design, ordered by name. A reader of folders it does not own may return
	// two designs with one name, when two folders declare one id. The catalog reports such a name as
	// unreachable.
	Designs(ctx context.Context) ([]*webapi.Design, error)
}

// DesignStore is a DesignReader that also keeps the designs a server's users create (agni issues
// 1693, 1696). A design is its record, the title and series it carries, plus its artifacts. An
// artifact is one source of the design, such as a schematic with its sheets, a board or a BOM, and it
// arrives as FILES: a manifest of paths and hashes, with blobs supplying the contents. Nothing here
// names a host path. Each adapter decides how it keeps a design. The folder adapter
// (`internal/projects.DirStore`) writes one folder per design and one subfolder per artifact, and a
// database adapter would write rows and blobs.
//
// The store reads each artifact's files to find its type and entry, and from those which artifact
// analysis reads. A write that leaves the design ambiguous is refused, so a stored design always
// reads one way.
//
// Errors:
//   - ErrInvalidArgument: a malformed id, a path that leaves its artifact, a file whose contents do
//     not match its hash, or an artifact whose files make more than one design.
//   - ErrAlreadyExists: a create whose id is taken.
//   - ErrNotFound: a design or an artifact this store does not keep, unless the write allows it
//     missing.
//   - ErrFailedPrecondition: a write leaving two netlists, two schematics and no netlist, or two
//     boards.
//   - *BlobsMissingError: files whose contents blobs does not hold, listing their hashes, so the
//     caller sends them with UploadBlobs and asks again.
//
// Every write changes the design at once, so a reader sees it before the write or after it and never
// a mix.
type DesignStore interface {
	DesignReader
	// CreateDesign makes a design with no artifacts.
	CreateDesign(ctx context.Context, id string, rec DesignRecord) (*webapi.Design, error)
	// UpdateDesign changes a design's record. update edits the record in place. A store shared by
	// several servers runs update again on the newer record when another one wrote it in between
	// (agni issue 1823), so update must keep no side effects.
	UpdateDesign(ctx context.Context, id string, update func(*DesignRecord)) (*webapi.Design, error)
	// DeleteDesign removes a design and its artifacts.
	DeleteDesign(ctx context.Context, id string) error
	// Artifacts returns a design's artifacts, ordered by name.
	Artifacts(ctx context.Context, id string) ([]*webapi.Artifact, error)
	// WriteArtifacts replaces or creates the artifacts writes name, all in one write, and returns them
	// in the order of writes.
	WriteArtifacts(ctx context.Context, id string, writes []ArtifactWrite, blobs BlobSource) ([]*webapi.Artifact, error)
	// DeleteArtifact removes one artifact.
	DeleteArtifact(ctx context.Context, id, artifact string) error
}

// DesignRecord is what a design says about itself apart from its artifacts. It is the part of
// `design.yaml` a caller sets.
type DesignRecord struct {
	Title  string
	Series string
	// Revision is the design's number in its series, from 1, set when it is created and never
	// changed (agni issue 2430). 0 is a design in no series.
	Revision int32
	// Predecessor names the design this one was made from, "designs/{design}", or "".
	Predecessor string
	// Related lists other designs this one draws on.
	Related []RelatedDesign
	// ArchiveTime is when the design was archived, and zero on a design that is not (agni issue
	// 2431).
	ArchiveTime time.Time
	// RemovedPredecessor and RemovedRelated record the designs a forced delete removed from this
	// one's links (agni issue 2431).
	RemovedPredecessor *RemovedDesign
	RemovedRelated     []RemovedDesign
	FlattenHierarchy   bool
	// Libraries are the libraries every read of the design layers its config over, each
	// "libraries/{library}" (agni issues 1756, 2451).
	Libraries []string
	// LibrariesUpdateTime is when Libraries last changed, by a create, a copy forward from the
	// predecessor or an update (agni issue 2433). Zero on a design whose libraries never changed.
	LibrariesUpdateTime time.Time
	// Intent is the design's declared architecture (agni issue 1704), as `intent:` in a design.yaml.
	// Nil declares none. A pack's intent, or a request's, replaces it for one read.
	Intent *configpb.DesignIntent
	// OnSourceChange is what the server does when a source the design's artifacts follow moves
	// (agni issue 1726).
	OnSourceChange webapi.SourceChange
	// Newer maps a linked artifact's id to a version its source moved to that the design doesn't
	// hold yet. The store keeps it on the artifact's source as newer_version, and drops it when the
	// artifact's files are written again. An id naming no linked artifact is ignored.
	Newer map[string]NewerVersion
	// Entry is the id of the artifact analysis reads, when a design.yaml named the design's entry
	// (agni issue 1858). Empty, or naming no artifact a reader opens, picks the entry by type as
	// CONSTRAINTS C21 orders it, a netlist, then a schematic, then a board.
	Entry string
	// BomMapping is how the design's BOM columns read, when its design.yaml declared its own
	// `bom_mapping:` (agni issue 2106). Nil reads the BOM under its packs' mapping, as a folder's
	// design reads under its project's.
	BomMapping *configpb.BomMapping
	// Ship is how the design was frozen, and nil on a design that is not (agni issue 2434).
	Ship *ShipRecord
	// ReadConfig and CheckConfig name what the design reads and is checked under, each field
	// replacing its project's when set (agni issue 2678). Nil names nothing.
	ReadConfig  *webapi.ReadConfig
	CheckConfig *webapi.CheckConfig
}

// ShipRecord is how FreezeDesign froze a design (agni issue 2434).
type ShipRecord struct {
	// Report is the ship report, "designs/{design}/reports/{report}".
	Report string
	// Time is when the design was frozen.
	Time time.Time
	// PinnedRuleSets are the rule set versions kept when the freeze asked for them, each
	// "rulesets/{rule_set}@{version}".
	PinnedRuleSets []string
}

// RelatedDesign is a link to a design that is not the predecessor, and how this design draws on it
// (agni issue 2430).
type RelatedDesign struct {
	Design string
	Kind   webapi.RelatedKind
}

// RemovedDesign is a design a forced delete removed, as a design that linked to it records it.
type RemovedDesign struct {
	Design      string
	Title       string
	ContentHash string
	Kind        webapi.RelatedKind
	RemoveTime  time.Time
}

// NewerVersion is a version a linked artifact's source moved to, and when the server saw it.
type NewerVersion struct {
	Version string
	Seen    time.Time
}

// ArtifactWrite is one artifact's new files. AllowMissing creates the artifact when the design has
// none of that id (AIP-134). A nil Source writes an uploaded artifact, whose source is the uploads
// mount.
type ArtifactWrite struct {
	ID           string
	Files        []*webapi.SnapshotFile
	AllowMissing bool
	// Source is where in a mount the files were read from, nil for an upload (agni issues 1723, 1736).
	// The store keeps it as given.
	Source *webapi.ArtifactSource
	// Type, when set, is what the artifact holds, and the store keeps it rather than classifying the
	// files. Only ARTIFACT_TYPE_BOM needs it, since a CSV has no format that says it is a BOM (agni
	// issue 2106). UNSPECIFIED classifies the files.
	Type webapi.ArtifactType
	// Expect, when set, is what the caller says the files hold. The store classifies them anyway, and
	// refuses the write with ErrInvalidArgument when they read as another type (agni issue 2205).
	Expect webapi.ArtifactType
}

// BlobSource returns a file's contents by its hash, "sha256:<hex>" as SnapshotFile.sha256 writes it.
// A hash it does not hold answers ok=false, and the store then reports a *BlobsMissingError.
type BlobSource func(ctx context.Context, sha256 string) (b []byte, ok bool)

const designsNamePrefix = "designs/"

// StandaloneDesignName builds a standalone design's resource name, "designs/{design}". Agni issue
// 1694 moves the wire to this form, and the nested `projects/{p}/designs/{d}` of DesignName goes.
func StandaloneDesignName(id string) string { return designsNamePrefix + id }

const artifactsSegment = "/artifacts/"

// ArtifactName builds an artifact's resource name, "designs/{design}/artifacts/{artifact}".
func ArtifactName(design, artifact string) string {
	return StandaloneDesignName(design) + artifactsSegment + artifact
}

// ArtifactID splits "designs/{design}/artifacts/{artifact}" into its two ids.
func ArtifactID(name string) (design, artifact string, ok bool) {
	parent, a, found := strings.Cut(name, artifactsSegment)
	if !found {
		return "", "", false
	}
	d, ok := StandaloneDesignID(parent)
	if !ok || !validResourceID(a) {
		return "", "", false
	}
	return d, a, true
}

// StandaloneDesignID extracts the id from "designs/{design}", with the containment checks of
// ProjectID.
func StandaloneDesignID(name string) (string, bool) {
	id, ok := strings.CutPrefix(name, designsNamePrefix)
	if !ok {
		return "", false
	}
	return id, validResourceID(id)
}

// DesignCatalog maps each design id to the store that holds it, so one server can keep designs in a
// folder, in object storage and in a database behind one interface. A design id is unique per
// server, and the catalog refuses a create whose id any store already holds.
//
// It writes through one DesignStore and reads through it and every mounted reader. A write naming a
// design that only a reader holds is ErrFailedPrecondition, since a mounted folder is read-only. With
// no store, every write is ErrFailedPrecondition.
//
// Two places holding one id leave that id unreachable. Designs lists it in unreachable rather than
// failing the whole listing, and Design answers ErrFailedPrecondition. Picking either could answer a
// question about one design with another's files.
type DesignCatalog struct {
	store   DesignStore
	mounted []DesignReader
	// guard hides a design read from a private source from a caller who can't read the source
	// (agni issue 1728). Nil shows every design.
	guard *AccessGuard
	// sources names the private source each mount reads, which a write records on its artifacts. It
	// is set by WithSources, or by WithGuard from its guard. Nil records none.
	sources SourceAccess
	// revise reads a stored design at a revision (agni issue 1725). The DesignService over this
	// catalog sets it, since it holds the mounts a revision reads from.
	revise func(ctx context.Context, name, rev string) (*webapi.Design, error)
	// changed hears the name of each stored design a write changed (see OnChange). Nil hears none.
	changed func(name string)
	// series resolves "series/{series}@{n}" to the design holding that revision (WithSeries, agni
	// issue 2430). Nil resolves none.
	series SeriesRecords
}

// WithSeries has the catalog take "series/{series}@{n}" wherever it takes "designs/{design}", and
// returns c.
func (c *DesignCatalog) WithSeries(records SeriesRecords) *DesignCatalog {
	c.series = records
	return c
}

// Resolve returns the design name that name stands for. "series/{series}@{n}" is the design holding
// revision n of the series, and any other name is itself. A series or a number the server lacks is
// ErrNotFound, and a series name with no "@{n}" is ErrInvalidArgument, since a series is a list and
// not a design.
func (c *DesignCatalog) Resolve(ctx context.Context, name string) (string, error) {
	if !strings.HasPrefix(name, seriesNamePrefix) {
		return name, nil
	}
	series, at, ok := strings.Cut(name, "@")
	n, err := strconv.ParseInt(at, 10, 32)
	if !ok || err != nil || n < 1 {
		return "", fmt.Errorf("%w: %q names a series, not a design; name one revision as series/{series}@{n}, from 1", ErrInvalidArgument, name)
	}
	id, ok := SeriesID(series)
	if !ok {
		return "", fmt.Errorf("%w: %q is not a series resource name, series/{series}", ErrInvalidArgument, series)
	}
	if c.series == nil {
		return "", errNoSeriesStore
	}
	r, err := c.series.Get(ctx, id)
	if err != nil {
		return "", err
	}
	for _, v := range r.Revisions {
		if v.N == int32(n) {
			return v.Design, nil
		}
	}
	return "", fmt.Errorf("%w: %s has no revision %d", ErrNotFound, series, n)
}

// NewDesignCatalog returns a catalog writing through store, which may be nil, and reading through
// store and each of mounted.
func NewDesignCatalog(store DesignStore, mounted ...DesignReader) *DesignCatalog {
	return &DesignCatalog{store: store, mounted: mounted}
}

// WithSources makes every write record the private source its mount reads, through src, and
// returns c (agni issue 1778). A server sets it with or without --auth, so files linked before the
// server guarded reads are guarded once it does.
func (c *DesignCatalog) WithSources(src SourceAccess) *DesignCatalog {
	c.sources = src
	return c
}

// WithGuard makes the catalog answer a caller only with the designs g lets them read, and returns c.
// A design g refuses is ErrPermissionDenied from every call that names it, and left out of Designs.
func (c *DesignCatalog) WithGuard(g *AccessGuard) *DesignCatalog {
	c.guard = g
	if g != nil {
		if c.sources == nil {
			c.sources = g.src
		}
		g.design = func(ctx context.Context, name string) error {
			base, _ := SplitRevision(name)
			_, _, err := c.find(ctx, base)
			return err
		}
	}
	return c
}

// OnChange calls changed with a stored design's name, "designs/{design}", after each write that
// changes its record or its files succeeds, and returns c (agni issue 2045). Every rpc that writes a
// design goes through the catalog, an upload, a link, an import, a sync and an add alike, so a host
// that prepares a design when it arrives hooks in here once. changed runs on the writer's goroutine
// and must return at once.
func (c *DesignCatalog) OnChange(changed func(name string)) *DesignCatalog {
	c.changed = changed
	return c
}

// wrote tells OnChange's listener that the stored design id changed.
func (c *DesignCatalog) wrote(id string) {
	if c.changed != nil {
		c.changed(StandaloneDesignName(id))
	}
}

// guarded sets d's access sources from its artifacts, and returns nil when the caller may read them
// all. Only a stored design has artifacts, so a mounted one is never guarded.
func (c *DesignCatalog) guarded(ctx context.Context, d *webapi.Design, stored bool) error {
	if c.guard == nil || !stored {
		return nil
	}
	id, _ := StandaloneDesignID(d.GetName())
	arts, err := c.store.Artifacts(ctx, id)
	if err != nil {
		return err
	}
	d.AccessSources = c.guard.Sources(arts)
	if ctx.Value(unguardedKey{}) != nil {
		return nil
	}
	return c.guard.Check(ctx, d.AccessSources)
}

func (c *DesignCatalog) readers() []DesignReader {
	if c.store == nil {
		return c.mounted
	}
	return append([]DesignReader{c.store}, c.mounted...)
}

// Design returns one design by resource name, "designs/{design}", or a stored design at a revision,
// "designs/{design}@{rev}" (agni issue 1725).
func (c *DesignCatalog) Design(ctx context.Context, name string) (*webapi.Design, error) {
	name, err := c.Resolve(ctx, name)
	if err != nil {
		return nil, err
	}
	base, rev := SplitRevision(name)
	d, stored, err := c.holder(ctx, base)
	if err != nil || rev == "" && !strings.Contains(name, "@") {
		return d, err
	}
	if !stored {
		return nil, fmt.Errorf("%w: %s is declared in a mounted folder, which keeps no revisions", ErrFailedPrecondition, base)
	}
	if c.revise == nil {
		return nil, fmt.Errorf("%w: this host reads no revisions of %s", ErrFailedPrecondition, base)
	}
	return c.revise(ctx, base, rev)
}

// Designs returns every design in every store the caller may read, ordered by name. Names held
// twice, and designs whose source couldn't say whether the caller may read them, are left out and
// returned in unreachable, ordered.
func (c *DesignCatalog) Designs(ctx context.Context) (designs []*webapi.Design, unreachable []string, err error) {
	count := map[string]int{}
	var all []*webapi.Design
	for _, r := range c.readers() {
		ds, err := r.Designs(ctx)
		if err != nil {
			return nil, nil, err
		}
		for _, d := range ds {
			d.ReadOnly = c.store == nil || r != DesignReader(c.store)
			count[d.GetName()]++
			all = append(all, d)
		}
	}
	for _, d := range all {
		if count[d.GetName()] != 1 {
			continue
		}
		switch err := c.guarded(ctx, d, !d.ReadOnly); {
		case err == nil:
			designs = append(designs, d)
		case errors.Is(err, ErrPermissionDenied):
		default:
			unreachable = append(unreachable, d.GetName())
		}
	}
	for name, n := range count {
		if n > 1 {
			unreachable = append(unreachable, name)
		}
	}
	sort.Slice(designs, func(i, j int) bool { return designs[i].GetName() < designs[j].GetName() })
	sort.Strings(unreachable)
	return designs, unreachable, nil
}

// CreateDesign adds a design with no artifacts to the store, under an id no store holds.
func (c *DesignCatalog) CreateDesign(ctx context.Context, id string, rec DesignRecord) (*webapi.Design, error) {
	if c.store == nil {
		return nil, errNoStore
	}
	name := StandaloneDesignName(id)
	if _, ok := StandaloneDesignID(name); !ok {
		return nil, fmt.Errorf("%w: %q is not a design id", ErrInvalidArgument, id)
	}
	for _, r := range c.mounted {
		if _, err := r.Design(ctx, id); err == nil {
			return nil, fmt.Errorf("%w: %s is declared in a mounted folder", ErrAlreadyExists, name)
		} else if !errors.Is(err, ErrNotFound) {
			return nil, err
		}
	}
	return c.store.CreateDesign(ctx, id, rec)
}

// UpdateDesign changes the record of a design the store holds.
func (c *DesignCatalog) UpdateDesign(ctx context.Context, name string, update func(*DesignRecord)) (*webapi.Design, error) {
	id, err := c.writable(ctx, name)
	if err != nil {
		return nil, err
	}
	d, err := c.store.UpdateDesign(ctx, id, update)
	if err == nil {
		c.wrote(id)
	}
	return d, err
}

// DeleteDesign removes a design the store holds.
func (c *DesignCatalog) DeleteDesign(ctx context.Context, name string) error {
	id, err := c.writable(ctx, name)
	if err != nil {
		return err
	}
	return c.store.DeleteDesign(ctx, id)
}

// Artifacts returns the artifacts of the design named "designs/{design}", or of a kept revision of
// it, "designs/{design}@{rev}" (agni issue 1774). A mounted design has none.
func (c *DesignCatalog) Artifacts(ctx context.Context, name string) ([]*webapi.Artifact, error) {
	name, err := c.Resolve(ctx, name)
	if err != nil {
		return nil, err
	}
	if base, rev := SplitRevision(name); rev != "" {
		if _, _, err := c.find(ctx, base); err != nil {
			return nil, err
		}
		rs := c.revisionStore()
		if rs == nil {
			return nil, fmt.Errorf("%w: this host keeps no revisions of %s", ErrFailedPrecondition, base)
		}
		id, _ := StandaloneDesignID(base)
		return rs.RevisionArtifacts(ctx, id, rev)
	}
	_, r, err := c.find(ctx, name)
	if err != nil {
		return nil, err
	}
	if c.store == nil || r != DesignReader(c.store) {
		return nil, nil
	}
	id, _ := StandaloneDesignID(name)
	return c.store.Artifacts(ctx, id)
}

// WriteArtifacts writes artifacts of a design the store holds, all at once.
func (c *DesignCatalog) WriteArtifacts(ctx context.Context, name string, writes []ArtifactWrite, blobs BlobSource) ([]*webapi.Artifact, error) {
	id, err := c.writable(ctx, name)
	if err != nil {
		return nil, err
	}
	if err := c.notArchived(ctx, name); err != nil {
		return nil, err
	}
	if err := c.notFrozen(ctx, name); err != nil {
		return nil, err
	}
	stampSources(c.sources, writes)
	arts, err := c.store.WriteArtifacts(ctx, id, writes, blobs)
	if err == nil {
		c.wrote(id)
	}
	return arts, err
}

// notArchived refuses a write to an archived design's artifacts (agni issue 2431).
func (c *DesignCatalog) notArchived(ctx context.Context, name string) error {
	d, err := c.Design(ctx, name)
	if err != nil {
		return err
	}
	if d.GetArchived() {
		return fmt.Errorf("%w: %s is archived; unarchive it with UpdateDesign before changing it", ErrFailedPrecondition, d.GetName())
	}
	return nil
}

// notFrozen refuses a write to a frozen design's artifacts (agni issue 2434). A frozen design reads
// as it shipped, so a change goes in its next revision.
func (c *DesignCatalog) notFrozen(ctx context.Context, name string) error {
	d, err := c.Design(ctx, name)
	if err != nil {
		return err
	}
	if d.GetShipReport() != "" {
		return fmt.Errorf("%w: %s is frozen with its ship report %s; save the change as its next revision", ErrFailedPrecondition, d.GetName(), d.GetShipReport())
	}
	return nil
}

// DeleteArtifact removes the artifact named "designs/{design}/artifacts/{artifact}".
func (c *DesignCatalog) DeleteArtifact(ctx context.Context, name string) error {
	d, a, ok := ArtifactID(name)
	if !ok {
		return fmt.Errorf("%w: %q is not an artifact resource name, designs/{design}/artifacts/{artifact}", ErrInvalidArgument, name)
	}
	id, err := c.writable(ctx, StandaloneDesignName(d))
	if err != nil {
		return err
	}
	if err := c.notArchived(ctx, StandaloneDesignName(d)); err != nil {
		return err
	}
	if err := c.notFrozen(ctx, StandaloneDesignName(d)); err != nil {
		return err
	}
	if err := c.store.DeleteArtifact(ctx, id, a); err != nil {
		return err
	}
	c.wrote(id)
	return nil
}

// holder returns a design and whether the store holds it, rather than a mounted reader.
func (c *DesignCatalog) holder(ctx context.Context, name string) (*webapi.Design, bool, error) {
	d, r, err := c.find(ctx, name)
	if err != nil {
		return nil, false, err
	}
	return d, c.store != nil && r == DesignReader(c.store), nil
}

var errNoStore = fmt.Errorf("%w: this server keeps no designs; start it with --store", ErrFailedPrecondition)

// writable returns the id of a design the store holds, refusing one only a mounted reader holds.
func (c *DesignCatalog) writable(ctx context.Context, name string) (string, error) {
	if c.store == nil {
		return "", errNoStore
	}
	name, err := c.Resolve(ctx, name)
	if err != nil {
		return "", err
	}
	_, r, err := c.find(ctx, name)
	if err != nil {
		return "", err
	}
	if r != DesignReader(c.store) {
		return "", fmt.Errorf("%w: %s is declared in a mounted folder, which is read-only", ErrFailedPrecondition, name)
	}
	id, _ := StandaloneDesignID(name)
	return id, nil
}

// find returns a design and the reader holding it. Two readers holding it is an error.
func (c *DesignCatalog) find(ctx context.Context, name string) (*webapi.Design, DesignReader, error) {
	id, ok := StandaloneDesignID(name)
	if !ok {
		return nil, nil, fmt.Errorf("%w: %q is not a design resource name, designs/{design}", ErrInvalidArgument, name)
	}
	var found *webapi.Design
	var holder DesignReader
	for _, r := range c.readers() {
		d, err := r.Design(ctx, id)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		if found != nil {
			return nil, nil, fmt.Errorf("%w: two stores hold %s; a design id is unique per server", ErrFailedPrecondition, name)
		}
		found, holder = d, r
	}
	if found != nil {
		found.ReadOnly = c.store == nil || holder != DesignReader(c.store)
	}
	if found == nil {
		return nil, nil, fmt.Errorf("%w: no design %s", ErrNotFound, name)
	}
	if err := c.guarded(ctx, found, !found.ReadOnly); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", name, err)
	}
	return found, holder, nil
}
