//lint:file-ignore SA1019 a config stored before agni issue 2523 may name params folders, which pass through here so the resolver refuses them by name.

package projects

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gopkg.in/yaml.v3"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/internal/yamlpb"
	"github.com/panyam/agni/service"
	"github.com/panyam/agni/stdlib/rules/intent"
	"github.com/panyam/goapplib/storage/blobs"
	"github.com/panyam/goapplib/storage/mounts"
)

// DirStore is the folder adapter of service.DesignStore (agni issues 1693, 1696, 1739). It keeps a
// design's record apart from its files.
//
// The record is one YAML record per design, `<id>.yaml`, in a records.Store: a folder for `--store
// file://`, or sqlite rows for `--store sqlite://` (agni issue 1733). It holds the
// design's title, series and flatten_hierarchy, and each artifact's type, entry and manifest of paths
// and hashes. It holds no file bytes.
//
// The files live in the uploads mount. Each file's contents sit once in a BlobDir, by hash. A design
// reads through a view, `<id>/<rev>/<artifact>/<path>` under the mount, whose files are hard links to
// the blobs. The view also holds a `design.yaml` written from the record, so the engine finds the
// design's entry and companions beside its files, as it does in any folder. The record stays the only
// source, and the view is rebuilt from it and the blobs.
//
// A view is never changed once built. A write builds a new revision's view beside the old one, then
// renames the record over its old version, so a reader sees the old design or the new one. An old
// view stays until Sweep finds nothing pointing at it, so a snapshot read from it keeps answering.
// One mutex serialises every write, since a write is rare beside reads.
type DirStore struct {
	recs  records.Store // one <id>.yaml per design, and revisions/<id>/<rev>.yaml
	views string        // the uploads mount's root, "" when the server keeps no files
	blobs *BlobDir      // nil when the server keeps no files
	mount string
	mu    sync.Mutex
	now   func() time.Time // the clock writes are stamped with; time.Now when nil
	// pins names the revisions of a design something still refers to, such as a report, so a prune
	// keeps them (agni issue 1774). Set by WithRevisionPins; nil pins none.
	pins func(ctx context.Context, id string) (map[string]bool, error)
}

func (s *DirStore) clock() time.Time {
	if s.now != nil {
		return s.now().UTC().Truncate(time.Second)
	}
	return time.Now().UTC().Truncate(time.Second)
}

// draftDescriptor names nothing on disk now. It stays an artifact id the store refuses, since a
// folder store once kept a design with no readable artifact under that name.
const draftDescriptor = "design.draft.yaml"

// viewsDir is the folder under the uploads folder that a server serves as the uploads mount.
const viewsDir = "designs"

// NewDirStore returns a store keeping records as files in the folder recordsDir and files in uploads,
// each created if absent. It is NewStore over a records.Dir.
func NewDirStore(recordsDir, uploads, mount string) (*DirStore, error) {
	d, err := records.NewDir(recordsDir)
	if err != nil {
		return nil, err
	}
	return NewStore(d, uploads, mount)
}

// NewStore returns a store keeping records in recs and files in uploads, created if absent. mount
// names the mount a server serves the views under, and each design's URIs are written against it.
// With uploads empty the store keeps records only, and a write of an artifact's files is
// FAILED_PRECONDITION. The views are folders on this server's disk whatever recs is, since the
// engine reads a design through a folder.
func NewStore(recs records.Store, uploads, mount string) (*DirStore, error) {
	return NewStoreOver(recs, uploads, mount, nil)
}

// NewStoreOver is NewStore with the uploads' blob store b, such as a bucket behind the local folder
// (agni issue 1730). A nil b opens the folder's own blobs.
func NewStoreOver(recs records.Store, uploads, mount string, b *BlobDir) (*DirStore, error) {
	s := &DirStore{recs: recs, mount: mount}
	if uploads == "" {
		return s, nil
	}
	up, err := filepath.Abs(uploads)
	if err != nil {
		return nil, err
	}
	if s.blobs = b; s.blobs == nil {
		if s.blobs, err = NewBlobDir(up); err != nil {
			return nil, err
		}
	}
	s.views = filepath.Join(up, viewsDir)
	if err := os.MkdirAll(s.views, 0o750); err != nil {
		return nil, err
	}
	return s, nil
}

// ViewsRoot is the folder a server serves as the uploads mount, or "" for a store with no uploads.
func ViewsRoot(uploads string) string {
	if uploads == "" {
		return ""
	}
	return filepath.Join(uploads, viewsDir)
}

// Blobs is the store's blob folder, or nil for a store with no uploads. A server reads and writes
// uploaded contents through it, so an upload outlives a restart.
func (s *DirStore) Blobs() *BlobDir { return s.blobs }

// KeepsFiles reports whether the store writes a design's files, which it does only with --uploads.
// ServerInfo names the design_files feature from it (agni issue 2202).
func (s *DirStore) KeepsFiles() bool { return s.blobs != nil }

var _ service.DesignStore = (*DirStore)(nil)

// recordYAML is a design's record as the store writes it.
type recordYAML struct {
	Title  string `yaml:"title,omitempty"`
	Series string `yaml:"series,omitempty"`
	// Revision, Predecessor and Related are service.DesignRecord's (agni issue 2430).
	Revision    int32         `yaml:"revision,omitempty"`
	Predecessor string        `yaml:"predecessor,omitempty"`
	Related     []relatedYAML `yaml:"related,omitempty"`
	// ArchiveTime is service.DesignRecord's (agni issue 2431).
	ArchiveTime time.Time `yaml:"archive_time,omitempty"`
	// RemovedPredecessor and RemovedRelated are service.DesignRecord's (agni issue 2431).
	RemovedPredecessor *removedYAML  `yaml:"removed_predecessor,omitempty"`
	RemovedRelated     []removedYAML `yaml:"removed_related,omitempty"`
	FlattenHierarchy   bool          `yaml:"flatten_hierarchy,omitempty"`
	Libraries          []string      `yaml:"libraries,omitempty"`
	// LibrariesUpdateTime is service.DesignRecord's (agni issues 2433, 2451).
	LibrariesUpdateTime time.Time        `yaml:"libraries_update_time,omitempty"`
	Intent              yaml.Node        `yaml:"intent,omitempty"`
	Rev                 string           `yaml:"rev,omitempty"`
	UpdateTime          time.Time        `yaml:"update_time"`
	Artifacts           []artifactRecord `yaml:"artifacts,omitempty"`
	// OnSourceChange is the design's webapi.SourceChange by name, empty for the default (agni issue
	// 1726).
	OnSourceChange string `yaml:"on_source_change,omitempty"`
	// Entry is the id of the artifact a design.yaml named the entry of, as service.DesignRecord's
	// Entry (agni issue 1858).
	Entry string `yaml:"entry_artifact,omitempty"`
	// BomMapping is the design's own bom_mapping, as service.DesignRecord's BomMapping (agni issue
	// 2106). The view's design.yaml carries it beside `bom:`.
	BomMapping yaml.Node `yaml:"bom_mapping,omitempty"`
	// Ship is service.DesignRecord's (agni issue 2434).
	Ship *shipYAML `yaml:"ship,omitempty"`
	// ReadConfig and CheckConfig are service.DesignRecord's (agni issue 2678).
	ReadConfig  *readConfigYAML  `yaml:"read_config,omitempty"`
	CheckConfig *checkConfigYAML `yaml:"check_config,omitempty"`
}

// readConfigYAML is a webapi.ReadConfig as a record keeps it.
type readConfigYAML struct {
	Lexicon     string   `yaml:"lexicon,omitempty"`
	BomMapping  string   `yaml:"bom_mapping,omitempty"`
	PartList    string   `yaml:"part_list,omitempty"`
	SymbolPacks []string `yaml:"symbol_packs,omitempty"`
}

// checkConfigYAML is a webapi.CheckConfig as a record keeps it.
type checkConfigYAML struct {
	RuleSets []string `yaml:"rule_sets,omitempty"`
	Modules  []string `yaml:"modules,omitempty"`
}

func readConfigToYAML(c *webapi.ReadConfig) *readConfigYAML {
	if c == nil {
		return nil
	}
	return &readConfigYAML{Lexicon: c.GetLexicon(), BomMapping: c.GetBomMapping(), PartList: c.GetPartList(), SymbolPacks: c.GetSymbolPacks()}
}

func readConfigFromYAML(y *readConfigYAML) *webapi.ReadConfig {
	if y == nil {
		return nil
	}
	return &webapi.ReadConfig{Lexicon: y.Lexicon, BomMapping: y.BomMapping, PartList: y.PartList, SymbolPacks: y.SymbolPacks}
}

func checkConfigToYAML(c *webapi.CheckConfig) *checkConfigYAML {
	if c == nil {
		return nil
	}
	return &checkConfigYAML{RuleSets: c.GetRuleSets(), Modules: c.GetModules()}
}

func checkConfigFromYAML(y *checkConfigYAML) *webapi.CheckConfig {
	if y == nil {
		return nil
	}
	return &webapi.CheckConfig{RuleSets: y.RuleSets, Modules: y.Modules}
}

type shipYAML struct {
	Report         string    `yaml:"report"`
	Time           time.Time `yaml:"time"`
	PinnedRuleSets []string  `yaml:"pinned_rule_sets,omitempty"`
}

func shipFromYAML(s *shipYAML) *service.ShipRecord {
	if s == nil {
		return nil
	}
	return &service.ShipRecord{Report: s.Report, Time: s.Time, PinnedRuleSets: s.PinnedRuleSets}
}

func shipToYAML(s *service.ShipRecord) *shipYAML {
	if s == nil {
		return nil
	}
	return &shipYAML{Report: s.Report, Time: s.Time, PinnedRuleSets: s.PinnedRuleSets}
}

type artifactRecord struct {
	ID         string       `yaml:"id"`
	Type       string       `yaml:"type"`
	Entry      string       `yaml:"entry,omitempty"`
	Companions []string     `yaml:"companions,omitempty"`
	UpdateTime time.Time    `yaml:"update_time"`
	Files      []fileRecord `yaml:"files"`
	// Source is where in a mount the files were read from, by a link (agni issue 1723) or when a
	// mounted folder's design was added (agni issue 1736). An uploaded artifact has none.
	Source *sourceRecord `yaml:"source,omitempty"`
}

// sourceRecord is an artifact's webapi.ArtifactSource as the record keeps it. An added design's
// artifact has a mount and path alone, and a link fills the rest.
type sourceRecord struct {
	Mount    string    `yaml:"mount"`
	Path     string    `yaml:"path,omitempty"`
	Ref      string    `yaml:"ref,omitempty"`
	Follow   bool      `yaml:"follow,omitempty"`
	Version  string    `yaml:"version,omitempty"`
	ReadTime time.Time `yaml:"read_time,omitempty"`
	ReadHash string    `yaml:"read_hash,omitempty"`
	// AccessSource is the private repo the files came from, kept after an unlink (agni issue 1728).
	AccessSource string `yaml:"access_source,omitempty"`
	// NewerVersion is a version the source moved to that the files aren't at yet, and NewerTime when
	// the server saw it (agni issue 1726). A write of new files makes a new record without them.
	NewerVersion string    `yaml:"newer_version,omitempty"`
	NewerTime    time.Time `yaml:"newer_time,omitempty"`
	// CompanionOf is the id of the entry whose design.yaml declared this artifact as a companion
	// (agni issue 1890).
	CompanionOf string `yaml:"companion_of,omitempty"`
	// Imported is where an import copied the files from (agni issue 2036). An imported artifact is
	// open to every caller.
	Imported *importRecord `yaml:"imported,omitempty"`
}

// importRecord is an artifact's webapi.ArtifactImport as the record keeps it.
type importRecord struct {
	Source   string    `yaml:"source"`
	Ref      string    `yaml:"ref,omitempty"`
	Commit   string    `yaml:"commit"`
	Importer string    `yaml:"importer,omitempty"`
	Time     time.Time `yaml:"time"`
}

func sourceRecordOf(src *webapi.ArtifactSource) *sourceRecord {
	if src == nil {
		return nil
	}
	out := &sourceRecord{Mount: src.GetMount(), Path: src.GetPath(), Ref: src.GetRef(), Follow: src.GetFollow(), Version: src.GetVersion(), ReadHash: src.GetReadHash(), AccessSource: src.GetAccessSource(), CompanionOf: src.GetCompanionOf()}
	if src.GetReadTime() != nil {
		out.ReadTime = src.GetReadTime().AsTime().UTC()
	}
	if imp := src.GetImported(); imp != nil {
		out.Imported = &importRecord{Source: imp.GetSource(), Ref: imp.GetRef(), Commit: imp.GetCommit(), Importer: imp.GetImporter(), Time: imp.GetImportTime().AsTime().UTC()}
	}
	return out
}

// importProto is r's import as the wire gives it, nil for a nil r or one no import wrote.
func (r *sourceRecord) importProto() *webapi.ArtifactImport {
	if r == nil || r.Imported == nil {
		return nil
	}
	i := r.Imported
	return &webapi.ArtifactImport{Source: i.Source, Ref: i.Ref, Commit: i.Commit, Importer: i.Importer, ImportTime: timestamppb.New(i.Time)}
}

func (r *sourceRecord) proto() *webapi.ArtifactSource {
	out := &webapi.ArtifactSource{Mount: r.Mount, Path: r.Path, Ref: r.Ref, Follow: r.Follow, Version: r.Version, ReadHash: r.ReadHash, AccessSource: r.AccessSource, CompanionOf: r.CompanionOf}
	if !r.ReadTime.IsZero() {
		out.ReadTime = timestamppb.New(r.ReadTime)
	}
	out.Imported = r.importProto()
	// A mark the files caught up with says nothing more.
	if r.NewerVersion != "" && r.NewerVersion != r.Version {
		out.NewerVersion = r.NewerVersion
		out.NewerTime = timestamppb.New(r.NewerTime)
	}
	return out
}

type fileRecord struct {
	Path   string `yaml:"path"`
	Sha256 string `yaml:"sha256"`
	Size   int64  `yaml:"size"`
}

func (a artifactRecord) role() artifactRole {
	return artifactRole{id: a.ID, typ: webapi.ArtifactType(webapi.ArtifactType_value[a.Type]), entry: a.Entry, companions: a.Companions}
}

// Design reads one stored design from its record, and builds its view first when this server lacks
// it, so its URIs name files that exist.
func (s *DirStore) Design(_ context.Context, id string) (*webapi.Design, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, err := s.load(id)
	if err != nil {
		return nil, err
	}
	if err := s.ensureView(id, rec); err != nil {
		return nil, err
	}
	return s.designOf(id, rec)
}

// ensureView builds rec's view when this server's uploads folder lacks it. Another replica over the
// same records and bucket may have written the design after this one started, so RebuildViews never
// saw it (agni issue 1827). The blobs come from the bucket on demand. Callers hold s.mu.
func (s *DirStore) ensureView(id string, rec recordYAML) error {
	if s.blobs == nil || rec.Rev == "" {
		return nil
	}
	_, _, raw, err := describe(id, rec)
	if err != nil || raw == nil {
		return err
	}
	rev, err := s.buildView(id, rec, raw)
	if err != nil {
		return fmt.Errorf("building the view of %s: %w", service.StandaloneDesignName(id), err)
	}
	// The folder's time says when the view was last read, so a trim drops the views no one reads
	// first (agni issue 2305). A view that can't be marked is only dropped sooner.
	now := s.clock()
	_ = os.Chtimes(filepath.Join(s.views, id, rev), now, now)
	return nil
}

// DropViewsReadBefore removes each design view last read before cutoff, current and kept revisions
// alike, and returns how many it removed (agni issue 2305). A view is a folder of links to blobs, so
// its blobs' local copies can then be trimmed. Design builds a dropped view again from the blobs,
// which the bucket refills, the next time someone reads the design.
func (s *DirStore) DropViewsReadBefore(cutoff time.Time) (int, error) {
	if s.blobs == nil {
		return 0, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ids, err := os.ReadDir(s.views)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	dropped := 0
	for _, id := range ids {
		if !id.IsDir() || strings.HasPrefix(id.Name(), ".") {
			continue
		}
		revs, err := os.ReadDir(filepath.Join(s.views, id.Name()))
		if err != nil {
			return dropped, err
		}
		for _, rev := range revs {
			if !rev.IsDir() || strings.HasPrefix(rev.Name(), ".") {
				continue
			}
			fi, err := rev.Info()
			if err != nil || !fi.ModTime().Before(cutoff) {
				continue
			}
			if err := os.RemoveAll(filepath.Join(s.views, id.Name(), rev.Name())); err != nil {
				return dropped, err
			}
			dropped++
		}
	}
	return dropped, nil
}

// relatedYAML is a related link as a record keeps it, its kind by name.
type relatedYAML struct {
	Design string `yaml:"design"`
	Kind   string `yaml:"kind"`
}

func relatedToYAML(in []service.RelatedDesign) []relatedYAML {
	var out []relatedYAML
	for _, r := range in {
		out = append(out, relatedYAML{Design: r.Design, Kind: r.Kind.String()})
	}
	return out
}

func relatedFromYAML(in []relatedYAML) []service.RelatedDesign {
	var out []service.RelatedDesign
	for _, r := range in {
		out = append(out, service.RelatedDesign{Design: r.Design, Kind: webapi.RelatedKind(webapi.RelatedKind_value[r.Kind])})
	}
	return out
}

// removedYAML is a removed design as a record keeps it, its kind by name.
type removedYAML struct {
	Design      string    `yaml:"design"`
	Title       string    `yaml:"title,omitempty"`
	ContentHash string    `yaml:"content_hash,omitempty"`
	Kind        string    `yaml:"kind,omitempty"`
	RemoveTime  time.Time `yaml:"remove_time"`
}

func removedToYAML(r service.RemovedDesign) removedYAML {
	k := ""
	if r.Kind != webapi.RelatedKind_RELATED_KIND_UNSPECIFIED {
		k = r.Kind.String()
	}
	return removedYAML{Design: r.Design, Title: r.Title, ContentHash: r.ContentHash, Kind: k, RemoveTime: r.RemoveTime}
}

func removedFromYAML(r removedYAML) service.RemovedDesign {
	return service.RemovedDesign{Design: r.Design, Title: r.Title, ContentHash: r.ContentHash, Kind: webapi.RelatedKind(webapi.RelatedKind_value[r.Kind]), RemoveTime: r.RemoveTime}
}

func removedListFromYAML(in []removedYAML) []service.RemovedDesign {
	var out []service.RemovedDesign
	for _, r := range in {
		out = append(out, removedFromYAML(r))
	}
	return out
}

func (r removedYAML) proto() *webapi.RemovedDesign {
	return &webapi.RemovedDesign{Design: r.Design, Title: r.Title, ContentHash: r.ContentHash, Kind: webapi.RelatedKind(webapi.RelatedKind_value[r.Kind]), RemoveTime: timestamppb.New(r.RemoveTime)}
}

func (s *DirStore) designOf(id string, rec recordYAML) (*webapi.Design, error) {
	entry, _, raw, err := describe(id, rec)
	if err != nil {
		return nil, err
	}
	var d *webapi.Design
	if entry == "" || rec.Rev == "" {
		base, err := mounts.NewURI(s.mount, id)
		if err != nil {
			return nil, err
		}
		d = &webapi.Design{Title: orName(rec.Title, id), Uri: base.String(), Series: rec.Series, FlattenHierarchy: rec.FlattenHierarchy}
		in, err := decodeIntent(rec.Intent)
		if err != nil {
			return nil, err
		}
		if in != nil {
			d.Config = &webapi.AnalysisConfig{Intent: in}
		}
	} else {
		if _, d, _, err = ParseDesign(bytes.NewReader(raw)); err != nil {
			return nil, err
		}
		d.Series = rec.Series
		base, err := mounts.NewURI(s.mount, path.Join(id, rec.Rev))
		if err != nil {
			return nil, err
		}
		join := func(rel string) (string, error) {
			u, err := base.Join(rel)
			if err != nil {
				return "", err
			}
			return u.String(), nil
		}
		d.Uri = base.String()
		if d.EntryUri, err = join(d.GetEntryUri()); err != nil {
			return nil, err
		}
		for i, c := range d.GetCompanionUris() {
			if d.CompanionUris[i], err = join(c); err != nil {
				return nil, err
			}
		}
		if d.GetBomUri() != "" {
			if d.BomUri, err = join(d.GetBomUri()); err != nil {
				return nil, err
			}
		}
		for _, tier := range []struct {
			typ  webapi.ArtifactType
			uris func(*webapi.AnalysisConfig) *[]string
		}{
			{webapi.ArtifactType_ARTIFACT_TYPE_SYMBOLS, func(c *webapi.AnalysisConfig) *[]string { return &c.SymbolPathUris }},
			// A design stored before agni issue 2523 may hold a params folder. It maps to the
			// deprecated field, so the resolver refuses it naming the fix.
			{webapi.ArtifactType_ARTIFACT_TYPE_PARAMS, func(c *webapi.AnalysisConfig) *[]string { return &c.ParamUris }},
		} {
			for _, dir := range tierDirs(rec, tier.typ) {
				u, err := join(dir)
				if err != nil {
					return nil, err
				}
				if d.Config == nil {
					d.Config = &webapi.AnalysisConfig{}
				}
				*tier.uris(d.Config) = append(*tier.uris(d.Config), u)
			}
		}
	}
	d.Libraries = rec.Libraries
	d.ReadConfig, d.CheckConfig = readConfigFromYAML(rec.ReadConfig), checkConfigFromYAML(rec.CheckConfig)
	d.OnSourceChange = webapi.SourceChange(webapi.SourceChange_value[rec.OnSourceChange])
	d.Name = service.StandaloneDesignName(id)
	d.Revision, d.Predecessor = rec.Revision, rec.Predecessor
	if !rec.LibrariesUpdateTime.IsZero() {
		d.LibrariesUpdateTime = timestamppb.New(rec.LibrariesUpdateTime)
	}
	if !rec.ArchiveTime.IsZero() {
		d.Archived, d.ArchiveTime = true, timestamppb.New(rec.ArchiveTime)
	}
	if rec.Ship != nil {
		d.ShipReport, d.FreezeTime, d.PinnedRuleSets = rec.Ship.Report, timestamppb.New(rec.Ship.Time), rec.Ship.PinnedRuleSets
	}
	if rec.RemovedPredecessor != nil {
		d.RemovedPredecessor = rec.RemovedPredecessor.proto()
	}
	for _, r := range rec.RemovedRelated {
		d.RemovedRelated = append(d.RemovedRelated, r.proto())
	}
	for _, r := range rec.Related {
		d.Related = append(d.Related, &webapi.RelatedDesign{Design: r.Design, Kind: webapi.RelatedKind(webapi.RelatedKind_value[r.Kind])})
	}
	if !rec.UpdateTime.IsZero() {
		d.UpdateTime = timestamppb.New(rec.UpdateTime)
	}
	for _, a := range rec.Artifacts {
		d.Artifacts = append(d.Artifacts, service.ArtifactName(id, a.ID))
	}
	return d, nil
}

// describe composes a record's entry and companions, and writes the descriptor its view holds. A
// record with no artifact a reader opens has an empty entry and no descriptor.
func describe(id string, rec recordYAML) (entry string, companions []string, raw []byte, err error) {
	roles := make([]artifactRole, 0, len(rec.Artifacts))
	for _, a := range rec.Artifacts {
		roles = append(roles, a.role())
	}
	if entry, companions, err = composeDesign(roles, rec.Entry); err != nil || entry == "" {
		return entry, companions, nil, err
	}
	// The view's descriptor holds what reading the board needs. The series stays in the record alone,
	// so moving a design to another series keeps its view.
	y := descriptorYAML{Name: id, Title: rec.Title, Entry: entry, Companions: companions, FlattenHierarchy: rec.FlattenHierarchy, Intent: rec.Intent, Symbols: tierDirs(rec, webapi.ArtifactType_ARTIFACT_TYPE_SYMBOLS), Params: tierDirs(rec, webapi.ArtifactType_ARTIFACT_TYPE_PARAMS), Bom: bomFile(rec), BomMapping: rec.BomMapping}
	if raw, err = yaml.Marshal(&y); err != nil {
		return "", nil, nil, err
	}
	if _, _, _, err := ParseDesign(bytes.NewReader(raw)); err != nil {
		return "", nil, nil, fmt.Errorf("%w: %v", service.ErrInvalidArgument, err)
	}
	return entry, companions, raw, nil
}

// Designs reads every stored design, ordered by name.
func (s *DirStore) Designs(ctx context.Context) ([]*webapi.Design, error) {
	ids, err := s.ids()
	if err != nil {
		return nil, err
	}
	out := make([]*webapi.Design, 0, len(ids))
	for _, id := range ids {
		d, err := s.Design(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

// ids lists the designs the records hold, ordered by id.
func (s *DirStore) ids() ([]string, error) {
	entries, err := s.recs.List(context.Background(), "")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name, ".yaml")
		if ok && !e.Dir && idPattern.MatchString(id) {
			out = append(out, id)
		}
	}
	return out, nil
}

// CreateDesign writes a new design's record, with no artifacts.
func (s *DirStore) CreateDesign(ctx context.Context, id string, rec service.DesignRecord) (*webapi.Design, error) {
	if !idPattern.MatchString(id) {
		return nil, fmt.Errorf("%w: design id %q must be lowercase letters, digits, '.', '_' or '-'", service.ErrInvalidArgument, id)
	}
	intent, err := encodeIntent(rec.Intent)
	if err != nil {
		return nil, err
	}
	bomMapping, err := encodeSection(rec.BomMapping)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, r, err := s.change(ctx, id, true, func(r *recordYAML) error {
		*r = recordYAML{Title: rec.Title, Series: rec.Series, Revision: rec.Revision, Predecessor: rec.Predecessor, Related: relatedToYAML(rec.Related), ArchiveTime: rec.ArchiveTime, LibrariesUpdateTime: rec.LibrariesUpdateTime,
			FlattenHierarchy: rec.FlattenHierarchy, Libraries: rec.Libraries, Intent: intent, Entry: rec.Entry, BomMapping: bomMapping,
			ReadConfig: readConfigToYAML(rec.ReadConfig), CheckConfig: checkConfigToYAML(rec.CheckConfig)}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.designOf(id, r)
}

// UpdateDesign rewrites a design's record and keeps its artifacts.
func (s *DirStore) UpdateDesign(ctx context.Context, id string, update func(*service.DesignRecord)) (*webapi.Design, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, r, err := s.change(ctx, id, false, func(r *recordYAML) error { return applyUpdate(r, update) })
	if err != nil {
		return nil, err
	}
	return s.designOf(id, r)
}

// applyUpdate hands r's caller-set fields to update as a DesignRecord, and writes back what update
// leaves.
func applyUpdate(r *recordYAML, update func(*service.DesignRecord)) error {
	var err error
	rec := service.DesignRecord{Title: r.Title, Series: r.Series, Revision: r.Revision, Predecessor: r.Predecessor, Related: relatedFromYAML(r.Related), ArchiveTime: r.ArchiveTime, LibrariesUpdateTime: r.LibrariesUpdateTime, RemovedRelated: removedListFromYAML(r.RemovedRelated),
		FlattenHierarchy: r.FlattenHierarchy, Libraries: r.Libraries, Entry: r.Entry,
		ReadConfig: readConfigFromYAML(r.ReadConfig), CheckConfig: checkConfigFromYAML(r.CheckConfig),
		OnSourceChange: webapi.SourceChange(webapi.SourceChange_value[r.OnSourceChange]), Newer: map[string]service.NewerVersion{}}
	if rec.BomMapping, err = decodeBomMapping(r.BomMapping); err != nil {
		return err
	}
	if rec.Intent, err = decodeIntent(r.Intent); err != nil {
		return err
	}
	for _, a := range r.Artifacts {
		if a.Source != nil && a.Source.NewerVersion != "" {
			rec.Newer[a.ID] = service.NewerVersion{Version: a.Source.NewerVersion, Seen: a.Source.NewerTime}
		}
	}
	if r.RemovedPredecessor != nil {
		x := removedFromYAML(*r.RemovedPredecessor)
		rec.RemovedPredecessor = &x
	}
	rec.Ship = shipFromYAML(r.Ship)
	update(&rec)
	r.Ship = shipToYAML(rec.Ship)
	r.Title, r.Series, r.FlattenHierarchy, r.Libraries, r.Entry = rec.Title, rec.Series, rec.FlattenHierarchy, rec.Libraries, rec.Entry
	r.Revision, r.Predecessor, r.Related = rec.Revision, rec.Predecessor, relatedToYAML(rec.Related)
	r.ArchiveTime = rec.ArchiveTime
	r.LibrariesUpdateTime = rec.LibrariesUpdateTime
	r.ReadConfig, r.CheckConfig = readConfigToYAML(rec.ReadConfig), checkConfigToYAML(rec.CheckConfig)
	r.RemovedPredecessor, r.RemovedRelated = nil, nil
	if rec.RemovedPredecessor != nil {
		y := removedToYAML(*rec.RemovedPredecessor)
		r.RemovedPredecessor = &y
	}
	for _, x := range rec.RemovedRelated {
		r.RemovedRelated = append(r.RemovedRelated, removedToYAML(x))
	}
	r.OnSourceChange = ""
	if rec.OnSourceChange != webapi.SourceChange_SOURCE_CHANGE_UNSPECIFIED {
		r.OnSourceChange = rec.OnSourceChange.String()
	}
	for i, a := range r.Artifacts {
		if a.Source == nil {
			continue
		}
		src := *a.Source
		n := rec.Newer[a.ID]
		src.NewerVersion, src.NewerTime = n.Version, n.Seen.UTC()
		r.Artifacts[i].Source = &src
	}
	if r.BomMapping, err = encodeSection(rec.BomMapping); err != nil {
		return err
	}
	r.Intent, err = encodeIntent(rec.Intent)
	return err
}

// DeleteDesign removes a design's record. Its views and blobs stay until Sweep, so a snapshot read
// from them keeps answering until then.
func (s *DirStore) DeleteDesign(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.load(id); err != nil {
		return err
	}
	if err := s.recs.Delete(context.Background(), recordKey(id)); err != nil {
		return err
	}
	// Its revisions go with it, and the next sweep removes their views and files.
	return s.recs.DeleteDir(context.Background(), s.revisionsOf(id))
}

// Artifacts reads a design's artifacts from its record, ordered by id.
func (s *DirStore) Artifacts(_ context.Context, id string) ([]*webapi.Artifact, error) {
	rec, err := s.load(id)
	if err != nil {
		return nil, err
	}
	out := make([]*webapi.Artifact, 0, len(rec.Artifacts))
	for _, a := range rec.Artifacts {
		out = append(out, s.artifactOf(id, a))
	}
	return out, nil
}

// artifactOf is a's resource. An uploaded artifact's source is the uploads mount.
func (s *DirStore) artifactOf(id string, a artifactRecord) *webapi.Artifact {
	out := &webapi.Artifact{Name: service.ArtifactName(id, a.ID), Type: webapi.ArtifactType(webapi.ArtifactType_value[a.Type]), Entry: a.Entry}
	if a.Source != nil {
		out.Source = a.Source.proto()
	} else if s.mount != "" {
		out.Source = &webapi.ArtifactSource{Mount: s.mount}
	}
	if !a.UpdateTime.IsZero() {
		out.UpdateTime = timestamppb.New(a.UpdateTime)
	}
	for _, f := range a.Files {
		out.Files = append(out.Files, &webapi.SnapshotFile{Path: f.Path, Sha256: f.Sha256, Size: f.Size})
	}
	return out
}

// WriteArtifacts replaces or creates artifacts in one write of the design's record.
func (s *DirStore) WriteArtifacts(ctx context.Context, id string, writes []service.ArtifactWrite, blobs service.BlobSource) ([]*webapi.Artifact, error) {
	if s.blobs == nil {
		return nil, fmt.Errorf("%w: this server keeps no uploaded files; start it with --uploads", service.ErrFailedPrecondition)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var written map[string]artifactRecord
	rec, next, err := s.change(ctx, id, false, func(r *recordYAML) error {
		applied, w, err := s.apply(ctx, id, *r, writes, blobs)
		if err != nil {
			return err
		}
		*r, written = applied, w
		return nil
	})
	if err != nil {
		return nil, err
	}
	// A link or a sync read a source, so the files it read are kept as a revision (agni issue 1725).
	// The revision is named by the ref every linked artifact is pinned at, when they share one.
	if slices.ContainsFunc(writes, func(w service.ArtifactWrite) bool { return w.Source.GetReadHash() != "" }) && next.Rev != "" {
		if _, err := s.keepRevision(id, next, namedRef(next)); err != nil {
			return nil, err
		}
	}
	// A write that moves the design leaves its unnamed revisions behind for good (agni issue 1774).
	if next.Rev != rec.Rev {
		if err := s.pruneRevisions(ctx, id, next.Rev); err != nil {
			return nil, err
		}
	}
	out := make([]*webapi.Artifact, 0, len(writes))
	for _, w := range writes {
		out = append(out, s.artifactOf(id, written[w.ID]))
	}
	return out, nil
}

// apply returns rec with writes applied, and the artifacts it wrote by id. It stores each write's
// files as blobs and changes nothing on disk else.
func (s *DirStore) apply(ctx context.Context, id string, rec recordYAML, writes []service.ArtifactWrite, blobs service.BlobSource) (recordYAML, map[string]artifactRecord, error) {
	written := map[string]artifactRecord{}
	var missing []string
	now := s.clock()
	for _, w := range writes {
		if !idPattern.MatchString(w.ID) || w.ID == DesignDescriptor || w.ID == draftDescriptor {
			return recordYAML{}, nil, fmt.Errorf("%w: artifact id %q must be lowercase letters, digits, '.', '_' or '-', and not a descriptor's name", service.ErrInvalidArgument, w.ID)
		}
		if !w.AllowMissing && !slices.ContainsFunc(rec.Artifacts, func(a artifactRecord) bool { return a.ID == w.ID }) {
			return recordYAML{}, nil, fmt.Errorf("%w: no artifact %s", service.ErrNotFound, service.ArtifactName(id, w.ID))
		}
		files, lacking, err := s.contents(ctx, w, blobs)
		if err != nil {
			return recordYAML{}, nil, err
		}
		missing = append(missing, lacking...)
		if len(lacking) > 0 {
			continue
		}
		a, err := s.keep(w.ID, w.Type, files, now)
		if err != nil {
			return recordYAML{}, nil, err
		}
		if err := expected(w, a); err != nil {
			return recordYAML{}, nil, err
		}
		a.Source = sourceRecordOf(w.Source)
		written[w.ID] = a
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return recordYAML{}, nil, &service.BlobsMissingError{Hashes: slices.Compact(missing)}
	}
	next := rec
	next.Artifacts = nil
	for _, a := range rec.Artifacts {
		if _, replaced := written[a.ID]; !replaced {
			next.Artifacts = append(next.Artifacts, a)
		}
	}
	for _, a := range written {
		next.Artifacts = append(next.Artifacts, a)
	}
	slices.SortFunc(next.Artifacts, func(a, b artifactRecord) int { return strings.Compare(a.ID, b.ID) })
	return next, written, nil
}

// expected refuses an artifact whose files read as another type than its write expects (agni issue
// 2205). The message names what they read as, and from which file.
func expected(w service.ArtifactWrite, a artifactRecord) error {
	if w.Expect == webapi.ArtifactType_ARTIFACT_TYPE_UNSPECIFIED || a.Type == w.Expect.String() {
		return nil
	}
	want := "a " + typeWord(w.Expect)
	if w.Expect == webapi.ArtifactType_ARTIFACT_TYPE_OTHER {
		want = "files no reader opens"
	}
	if a.Entry == "" {
		return fmt.Errorf("%w: artifact %s's files are not %s, and no reader opens them as a design", service.ErrInvalidArgument, w.ID, want)
	}
	got := typeWord(webapi.ArtifactType(webapi.ArtifactType_value[a.Type]))
	return fmt.Errorf("%w: artifact %s's files read as a %s, from %s, not %s", service.ErrInvalidArgument, w.ID, got, a.Entry, want)
}

// keep stores an artifact's files as blobs and classifies them into its record. A typ other than
// UNSPECIFIED is kept as the artifact's type (agni issue 2106). Its entry and companions still come
// from the files when they read as that type, so a revision that starts from its predecessor's
// artifacts, which names each one's type, reads its netlist rather than the artifact's folder (agni
// issue 2476).
func (s *DirStore) keep(id string, typ webapi.ArtifactType, files map[string][]byte, now time.Time) (artifactRecord, error) {
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	a := artifactRecord{ID: id, UpdateTime: now}
	for _, p := range paths {
		h, err := s.blobs.Put(files[p])
		if err != nil {
			return artifactRecord{}, err
		}
		a.Files = append(a.Files, fileRecord{Path: p, Sha256: h, Size: int64(len(files[p]))})
	}
	role, err := classifyArtifact(id, paths, func(p string) ([]byte, error) {
		if b, ok := files[p]; ok {
			return b, nil
		}
		return nil, fs.ErrNotExist
	})
	if typ != webapi.ArtifactType_ARTIFACT_TYPE_UNSPECIFIED {
		a.Type = typ.String()
		if err == nil && role.typ == typ {
			a.Entry, a.Companions = role.entry, role.companions
		}
		return a, nil
	}
	if err != nil {
		return artifactRecord{}, err
	}
	a.Type, a.Entry, a.Companions = role.typ.String(), role.entry, role.companions
	return a, nil
}

// DeleteArtifact removes one artifact, rewriting the design's record without it.
func (s *DirStore) DeleteArtifact(ctx context.Context, id, artifactID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, _, err := s.change(ctx, id, false, func(rec *recordYAML) error {
		i := slices.IndexFunc(rec.Artifacts, func(a artifactRecord) bool { return a.ID == artifactID })
		if i < 0 {
			return fmt.Errorf("%w: no artifact %s", service.ErrNotFound, service.ArtifactName(id, artifactID))
		}
		rec.Artifacts = slices.Delete(slices.Clone(rec.Artifacts), i, i+1)
		return nil
	})
	return err
}

// change reads design id's record, hands it to edit, builds the view of what edit leaves, and writes
// it as one change of the record (records.Update, agni issue 1823). When another server wrote the
// record in between, the record is read again and edit runs again, so neither write is lost. The
// view goes first, so a reader that reads the new record finds its files, and a view an attempt that
// lost built is left for Sweep. create says the record must not exist yet. It returns the record as
// read and as written.
func (s *DirStore) change(ctx context.Context, id string, create bool, edit func(rec *recordYAML) error) (before, after recordYAML, err error) {
	if !idPattern.MatchString(id) {
		return before, after, fmt.Errorf("%w: no stored design %s", service.ErrNotFound, service.StandaloneDesignName(id))
	}
	err = records.Update(ctx, s.recs, recordKey(id), func(old []byte, exists bool) ([]byte, error) {
		switch {
		case create && exists:
			return nil, fmt.Errorf("%w: %s", service.ErrAlreadyExists, service.StandaloneDesignName(id))
		case !create && !exists:
			return nil, fmt.Errorf("%w: no stored design %s", service.ErrNotFound, service.StandaloneDesignName(id))
		}
		before = recordYAML{}
		if exists {
			if err := yaml.Unmarshal(old, &before); err != nil {
				return nil, fmt.Errorf("%s.yaml: %w", id, err)
			}
		}
		// The edit works on a copy, so a run whose write loses leaves before as it was read.
		var rec recordYAML
		if err := yaml.Unmarshal(old, &rec); err != nil && exists {
			return nil, fmt.Errorf("%s.yaml: %w", id, err)
		}
		if err := edit(&rec); err != nil {
			return nil, err
		}
		_, _, raw, err := describe(id, rec)
		if err != nil {
			return nil, err
		}
		rec.Rev = ""
		if raw != nil {
			if rec.Rev, err = s.buildView(id, rec, raw); err != nil {
				return nil, err
			}
		}
		rec.UpdateTime = s.clock()
		after = rec
		return yaml.Marshal(&rec)
	})
	return before, after, err
}

// revOf names a view by what it holds: its descriptor and every artifact's paths and hashes. Two
// writes that leave a design holding the same files share one view.
func revOf(rec recordYAML, descriptor []byte) string {
	h := sha256.New()
	h.Write(descriptor)
	for _, a := range rec.Artifacts {
		for _, f := range a.Files {
			fmt.Fprintf(h, "\x00%s/%s\x00%s", a.ID, f.Path, f.Sha256)
		}
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}

// buildView writes the view for rec, unless one with its revision already exists, and returns the
// revision. It builds the view in a dot-folder and renames it into place, so no reader sees half of
// one.
func (s *DirStore) buildView(id string, rec recordYAML, descriptor []byte) (string, error) {
	if s.blobs == nil {
		return "", fmt.Errorf("%w: this server keeps no uploaded files; start it with --uploads", service.ErrFailedPrecondition)
	}
	rev := revOf(rec, descriptor)
	dst := filepath.Join(s.views, id, rev)
	if _, err := os.Stat(dst); err == nil {
		return rev, nil
	}
	if err := os.MkdirAll(filepath.Join(s.views, id), 0o750); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(filepath.Join(s.views, id), ".new-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	for _, a := range rec.Artifacts {
		for _, f := range a.Files {
			to := filepath.Join(tmp, a.ID, filepath.FromSlash(f.Path))
			if err := os.MkdirAll(filepath.Dir(to), 0o750); err != nil {
				return "", err
			}
			if err := s.linkBlob(f.Sha256, to); err != nil {
				return "", err
			}
		}
	}
	if err := os.WriteFile(filepath.Join(tmp, DesignDescriptor), descriptor, 0o600); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return "", err
	}
	return rev, nil
}

// linkBlob hard-links a blob to `to`, copying it where the filesystem refuses a link.
func (s *DirStore) linkBlob(hash, to string) error { return s.blobs.Link(hash, to) }

// Sweep removes views no record names and blobs nothing points at, each only once it is older than
// grace. keep adds hashes something else holds, such as a snapshot sent as files, and more adds
// referrers such as the mounts registry's snapshots (agni issue 1759). It returns how many views and
// blobs it removed.
func (s *DirStore) Sweep(keep map[string]bool, grace time.Duration, more ...blobs.Referrer) (views, removed int, err error) {
	if s.blobs == nil {
		return 0, 0, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	refs := map[string]bool{}
	for h := range keep {
		refs[h] = true
	}
	current := map[string]string{}
	ids, err := s.ids()
	if err != nil {
		return 0, 0, err
	}
	for _, id := range ids {
		rec, err := s.load(id)
		if err != nil {
			return 0, 0, err
		}
		current[id] = rec.Rev
		for _, a := range rec.Artifacts {
			for _, f := range a.Files {
				refs[f.Sha256] = true
			}
		}
	}
	// A kept revision keeps its view and its files (agni issue 1725).
	kept, err := s.revisionRefs(ids, refs)
	if err != nil {
		return 0, 0, err
	}
	cutoff := time.Now().Add(-grace)
	designs, err := os.ReadDir(s.views)
	if err != nil {
		return 0, 0, err
	}
	for _, d := range designs {
		// A folder whose name no design id can take, such as the packs' views, belongs to another
		// store, which sweeps it itself.
		if !d.IsDir() || !idPattern.MatchString(d.Name()) {
			continue
		}
		dir := filepath.Join(s.views, d.Name())
		revs, err := os.ReadDir(dir)
		if err != nil {
			return views, 0, err
		}
		left := len(revs)
		for _, r := range revs {
			if r.Name() == current[d.Name()] || kept[d.Name()][r.Name()] {
				continue
			}
			fi, err := r.Info()
			if err != nil || fi.ModTime().After(cutoff) {
				continue
			}
			if err := os.RemoveAll(filepath.Join(dir, r.Name())); err != nil {
				return views, 0, err
			}
			views++
			left--
		}
		if left == 0 {
			_ = os.Remove(dir)
		}
	}
	removed, err = s.blobs.Store().Sweep(context.Background(), grace, append([]blobs.Referrer{keeping(refs)}, more...)...)
	return views, removed, err
}

// recordKey is where design id's record sits in the records.
func recordKey(id string) string { return id + ".yaml" }

// load reads a design's record, and ErrNotFound for an id the store does not hold.
func (s *DirStore) load(id string) (recordYAML, error) {
	if !idPattern.MatchString(id) {
		return recordYAML{}, fmt.Errorf("%w: no stored design %s", service.ErrNotFound, service.StandaloneDesignName(id))
	}
	raw, err := s.recs.Get(context.Background(), recordKey(id))
	if errors.Is(err, fs.ErrNotExist) {
		return recordYAML{}, fmt.Errorf("%w: no stored design %s", service.ErrNotFound, service.StandaloneDesignName(id))
	}
	if err != nil {
		return recordYAML{}, err
	}
	var rec recordYAML
	if err := yaml.Unmarshal(raw, &rec); err != nil {
		return recordYAML{}, fmt.Errorf("%s.yaml: %w", id, err)
	}
	return rec, nil
}

// contents checks one artifact's files and returns each file's bytes by its clean path, and the
// hashes neither blobs nor the store holds.
func (s *DirStore) contents(ctx context.Context, w service.ArtifactWrite, blobs service.BlobSource) (map[string][]byte, []string, error) {
	out := map[string][]byte{}
	var missing []string
	for _, f := range w.Files {
		p, err := storedPath(f.GetPath())
		if err != nil {
			return nil, nil, err
		}
		if b := path.Base(p); b == DesignDescriptor || b == ProjectDescriptor || b == draftDescriptor {
			return nil, nil, fmt.Errorf("%w: artifact %s holds %q; the store writes a design's descriptor itself, and an artifact holds the design's own files", service.ErrInvalidArgument, w.ID, f.GetPath())
		}
		if _, dup := out[p]; dup {
			return nil, nil, fmt.Errorf("%w: %q is listed twice", service.ErrInvalidArgument, f.GetPath())
		}
		b, ok := blobs(ctx, f.GetSha256())
		if !ok {
			b, ok = s.blobs.Get(f.GetSha256())
		}
		if !ok {
			missing = append(missing, f.GetSha256())
			out[p] = nil
			continue
		}
		if hashOf(b) != f.GetSha256() || int64(len(b)) != f.GetSize() {
			return nil, nil, fmt.Errorf("%w: the contents sent for %q do not match its hash and size", service.ErrInvalidArgument, f.GetPath())
		}
		out[p] = b
	}
	return out, missing, nil
}

// encodeIntent writes an intent as the YAML a descriptor's `intent:` section holds, with each key a
// proto field name, so ParseDesign binds it back to the same message. Nil writes no section.
func encodeIntent(in *configpb.DesignIntent) (yaml.Node, error) {
	if in == nil {
		return yaml.Node{}, nil
	}
	return encodeSection(in)
}

// encodeSection writes a config section as block YAML under its proto field names, the zero node for
// a nil one.
func encodeSection[M proto.Message](m M) (yaml.Node, error) {
	if !m.ProtoReflect().IsValid() {
		return yaml.Node{}, nil
	}
	b, err := protojson.MarshalOptions{UseProtoNames: true}.Marshal(m)
	if err != nil {
		return yaml.Node{}, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return yaml.Node{}, err
	}
	if len(doc.Content) != 1 {
		return yaml.Node{}, fmt.Errorf("%s encoded to %d YAML documents", m.ProtoReflect().Descriptor().Name(), len(doc.Content))
	}
	return *styleBlock(doc.Content[0]), nil
}

// decodeBomMapping reads a record's bom_mapping section, nil when it has none.
func decodeBomMapping(n yaml.Node) (*configpb.BomMapping, error) {
	if n.IsZero() || n.Tag == "!!null" {
		return nil, nil
	}
	m := &configpb.BomMapping{}
	if err := yamlpb.Decode(&n, m); err != nil {
		return nil, fmt.Errorf("bom_mapping: %w", err)
	}
	return m, nil
}

// styleBlock clears the flow style JSON parses into, so a record and its view read as block YAML.
func styleBlock(n *yaml.Node) *yaml.Node {
	n.Style &^= yaml.FlowStyle
	for _, c := range n.Content {
		styleBlock(c)
	}
	return n
}

// decodeIntent reads a record's intent section, nil when it has none.
func decodeIntent(n yaml.Node) (*configpb.DesignIntent, error) {
	if n.IsZero() || n.Tag == "!!null" {
		return nil, nil
	}
	return intent.DecodeSection(&n)
}

func hashOf(b []byte) string {
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// storedPath cleans a file's path and refuses one that leaves its artifact or hides in a dot-folder.
// FSStore skips dot-folders, so a file there would be written and never read.
func storedPath(p string) (string, error) {
	if err := validRel("file", p); err != nil {
		return "", fmt.Errorf("%w: %v", service.ErrInvalidArgument, err)
	}
	clean := CleanRel(p)
	for _, seg := range strings.Split(clean, "/") {
		if strings.HasPrefix(seg, ".") {
			return "", fmt.Errorf("%w: file %q is in a hidden folder or is hidden", service.ErrInvalidArgument, p)
		}
	}
	return clean, nil
}

// bomFile names the design's bill of materials in its view, the one file of its ARTIFACT_TYPE_BOM
// artifact, "" when it has none (agni issue 2106). The view's design.yaml names it under `bom:`.
func bomFile(rec recordYAML) string {
	for _, a := range rec.Artifacts {
		if a.Type == webapi.ArtifactType_ARTIFACT_TYPE_BOM.String() && len(a.Files) > 0 {
			return path.Join(a.ID, a.Files[0].Path)
		}
	}
	return ""
}

// tierDirs names the design's folders of one tier type in its view, one per artifact of that type,
// each the artifact's own folder. The view's design.yaml lists ARTIFACT_TYPE_SYMBOLS under
// `symbols:`, so a read searches them for its parts (agni issue 1756), and ARTIFACT_TYPE_PARAMS
// under `params:`, so a check reads their datasheet facts (agni issue 1922).
func tierDirs(rec recordYAML, typ webapi.ArtifactType) []string {
	var out []string
	for _, a := range rec.Artifacts {
		if a.Type == typ.String() {
			out = append(out, a.ID)
		}
	}
	return out
}

// RebuildViews builds every view a record names that the uploads folder lacks: each design's
// current one and each kept revision's (agni issue 1730). Views are hard links to blobs, so a server
// whose local folder was lost, as an s3:// or gs:// --uploads allows, rebuilds them from the blobs,
// which the bucket refills on demand. It returns how many it built. A store with no uploads builds
// none.
func (s *DirStore) RebuildViews(ctx context.Context) (int, error) {
	if s.blobs == nil {
		return 0, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ids, err := s.ids()
	if err != nil {
		return 0, err
	}
	built := 0
	rebuild := func(id string, rec recordYAML) error {
		_, _, raw, err := describe(id, rec)
		if err != nil || raw == nil {
			return err
		}
		if _, err := os.Stat(filepath.Join(s.views, id, revOf(rec, raw))); err == nil {
			return nil
		}
		if _, err := s.buildView(id, rec, raw); err != nil {
			return fmt.Errorf("rebuilding the view of %s: %w", service.StandaloneDesignName(id), err)
		}
		built++
		return nil
	}
	for _, id := range ids {
		rec, err := s.load(id)
		if err != nil {
			return built, err
		}
		if err := rebuild(id, rec); err != nil {
			return built, err
		}
		revs, err := s.loadRevisions(id)
		if err != nil {
			return built, err
		}
		for _, r := range revs {
			if err := rebuild(id, r.Record); err != nil {
				return built, err
			}
		}
	}
	return built, nil
}
