package service

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// DesignService serves the design resource, "designs/{design}", over a DesignCatalog (agni issue
// 1694). It does no I/O itself. It validates requests, applies AIP-158 pagination and the supported
// AIP-160 filters, and computes each series' latest design. The catalog decides which store holds a
// design and refuses a write to a mounted one.
type DesignService struct {
	catalog  *DesignCatalog
	blobs    BlobSource
	projects *ProjectService
	// reports, checks and packs serve a design's reports (agni issue 1704). WithReports sets them.
	reports ReportStore
	// libraryPins and ruleSetPins keep the versions a freeze pins (agni issue 2434). WithShipping
	// sets them.
	libraryPins, ruleSetPins Pinner
	// defaultRead is the server's default read config, the last place a read resolves a field from
	// (agni issue 2679). WithDefaultReadConfig sets it.
	defaultRead *webapi.ReadConfig
	checks      *CheckService
	packs       KeptLookup
	// proposer and mountRead read mounted folders into designs (agni issue 1736).
	proposer  DesignProposer
	mountRead FileReader
	// readers read the mounts a linked artifact names, and uploadsMount names the mount uploaded
	// artifacts come from (agni issue 1723). WithLinks sets them.
	readers      MountReaders
	uploadsMount string
	// now stamps a link's read time; time.Now when nil.
	now func() time.Time
	// packer keeps an added design's project as a pack, and is set by WithProjectPacks.
	packer ProjectPacker
	// mountsOf finds the mounts of a source that moved, and is set by WithSourceChanges (agni issue
	// 1726).
	mountsOf MountsOf
	// importer reads a repo for ImportDesign, and connectURL is where a browser connects GitHub
	// (agni issue 2036). WithImports sets them.
	importer   Importer
	connectURL string
	// routing numbers each design for Design.routing_key, and is set by WithRouting (agni issue 1827).
	routing *DesignKeys
	// importMaxFiles and importMaxBytes cap one ImportDesignFiles, and zero lifts a cap.
	// WithImportLimits sets them (agni issue 2204).
	importMaxFiles int
	importMaxBytes int64
	// manifests, prepared and prepareWait serve wait_prepared and GetPartsManifest (agni issue
	// 2240). WithPartsManifests sets them.
	manifests   ManifestStore
	prepared    func(ctx context.Context, name string) error
	prepareWait time.Duration
	// opOf answers the operation a write to a design joined (WithOperationOf).
	opOf func(design string) string
	// partLinks mints the tokens a part's raw_uri carries (WithPartLinks).
	partLinks func(refs []*webapi.PartRef) (map[string]string, error)
	// series numbers a design created into a series (WithSeries, agni issue 2430).
	series SeriesRecords
	// work keeps each prepared design's datasheet work list, and workSpecs is the datasheet tier a
	// listing checks it against (WithDatasheetWork, agni issue 2578).
	work      *DatasheetWorkStore
	workSpecs param.ParamProvider
}

// WithPartsManifests has the service answer GetPartsManifest from manifests, and wait_prepared on a
// write wait through prepared, at most limit, before it answers (agni issue 2240). prepared is
// Preparer.Wait. It returns s.
func (s *DesignService) WithPartsManifests(manifests ManifestStore, prepared func(ctx context.Context, name string) error, limit time.Duration) *DesignService {
	s.manifests, s.prepared, s.prepareWait = manifests, prepared, limit
	return s
}

// waitPrepared waits for design's parts when the request asked, at most the service's limit. A
// preparation that fails or runs past it fails nothing, since the files are written, and
// GetPartsManifest says how it stands.
func (s *DesignService) waitPrepared(ctx context.Context, asked bool, design string) {
	if !asked || s.prepared == nil {
		return
	}
	if s.prepareWait > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.prepareWait)
		defer cancel()
	}
	_ = s.prepared(ctx, design)
}

// Stored answers a stored design's record and artifacts by its name, "designs/{design}", as the
// store keeps them, past the access guard. The Preparer reads the record's config and the artifacts'
// file hashes (agni issue 2240).
func (s *DesignService) Stored(ctx context.Context, name string) (*webapi.Design, []*webapi.Artifact, error) {
	d, err := s.catalog.Design(ctx, name)
	if err != nil {
		return nil, nil, err
	}
	arts, err := s.catalog.Artifacts(ctx, name)
	return d, arts, err
}

// DesignNames lists every design the catalog serves by name, for the parts sweep (agni issue 2240).
func (s *DesignService) DesignNames(ctx context.Context) ([]string, error) {
	ds, _, err := s.catalog.Designs(ctx)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(ds))
	for _, d := range ds {
		names = append(names, d.GetName())
	}
	return names, nil
}

// GetPartsManifest answers the design's parts manifest (agni issue 2240). A design not yet prepared
// answers an empty one. A server that keeps no manifests is FAILED_PRECONDITION.
func (s *DesignService) GetPartsManifest(ctx context.Context, req *webapi.GetPartsManifestRequest) (*webapi.PartsManifest, error) {
	design, ok := strings.CutSuffix(req.GetName(), "/partsManifest")
	if _, isDesign := StandaloneDesignID(design); !ok || !isDesign {
		return nil, fmt.Errorf("%w: %q is not a parts manifest name, designs/{design}/partsManifest", ErrInvalidArgument, req.GetName())
	}
	if _, err := s.catalog.Design(ctx, design); err != nil {
		return nil, err
	}
	if s.manifests == nil {
		return nil, fmt.Errorf("%w: this server keeps no parts; start it with --parts", ErrFailedPrecondition)
	}
	m, _, err := s.manifests.Get(ctx, design)
	if err != nil {
		return nil, err
	}
	if m == nil {
		m = &webapi.PartsManifest{}
	}
	m.Name = manifestName(design)
	return m, nil
}

// WithPartLinks has ListParts and GetPart give each part a raw_uri at "/parts/{hash}", with the
// token links mints for its hash when it mints one (agni issue 2265). The token is the one GetParts
// hands out, so a part's link opens the same bytes for the same callers. Without it, a part's
// raw_uri names no token. It returns s.
func (s *DesignService) WithPartLinks(links func(refs []*webapi.PartRef) (map[string]string, error)) *DesignService {
	s.partLinks = links
	return s
}

// partsPageSize is ListParts' page when the request names none, and its most.
const partsPageSize = 500

// ListParts lists a design's parts from its manifest, in the manifest's order: by producer,
// variant and item (agni issue 2265). The page token is the index of the next part. A design the
// server has not prepared lists none.
func (s *DesignService) ListParts(ctx context.Context, req *webapi.ListPartsRequest) (*webapi.ListPartsResponse, error) {
	design := req.GetParent()
	m, err := s.partsOf(ctx, design)
	if err != nil {
		return nil, err
	}
	start := 0
	if t := req.GetPageToken(); t != "" {
		if start, err = strconv.Atoi(t); err != nil || start < 0 || start > len(m.GetParts()) {
			return nil, fmt.Errorf("%w: page_token %q is not one ListParts gave", ErrInvalidArgument, t)
		}
	}
	size := int(req.GetPageSize())
	if size <= 0 || size > partsPageSize {
		size = partsPageSize
	}
	end := min(start+size, len(m.GetParts()))
	parts, err := s.partsAnswer(design, m.GetParts()[start:end])
	if err != nil {
		return nil, err
	}
	resp := &webapi.ListPartsResponse{Parts: parts}
	if end < len(m.GetParts()) {
		resp.NextPageToken = strconv.Itoa(end)
	}
	return resp, nil
}

// GetPart answers one of a design's parts by name, "designs/{design}/parts/{part}".
func (s *DesignService) GetPart(ctx context.Context, req *webapi.GetPartRequest) (*webapi.Part, error) {
	design, id, ok := strings.Cut(req.GetName(), "/parts/")
	if !ok || id == "" || strings.Contains(id, "/") {
		return nil, fmt.Errorf("%w: %q is not a part name, designs/{design}/parts/{part}", ErrInvalidArgument, req.GetName())
	}
	m, err := s.partsOf(ctx, design)
	if err != nil {
		return nil, err
	}
	for _, n := range m.GetParts() {
		if n.GetPart() == id {
			parts, err := s.partsAnswer(design, []*webapi.PartName{n})
			if err != nil {
				return nil, err
			}
			return parts[0], nil
		}
	}
	return nil, fmt.Errorf("%w: %s has no part %q", ErrNotFound, design, id)
}

// partsOf is design's manifest, refusing a name that is no stored design's and a server that keeps
// no parts. A design never prepared answers an empty manifest.
func (s *DesignService) partsOf(ctx context.Context, design string) (*webapi.PartsManifest, error) {
	if _, isDesign := StandaloneDesignID(design); !isDesign {
		return nil, fmt.Errorf("%w: %q is not a design name, designs/{design}", ErrInvalidArgument, design)
	}
	if _, err := s.catalog.Design(ctx, design); err != nil {
		return nil, err
	}
	if s.manifests == nil {
		return nil, fmt.Errorf("%w: this server keeps no parts; start it with --parts", ErrFailedPrecondition)
	}
	m, _, err := s.manifests.Get(ctx, design)
	if err != nil {
		return nil, err
	}
	if m == nil {
		m = &webapi.PartsManifest{}
	}
	return m, nil
}

// partsAnswer is the Part for each of names, under design.
func (s *DesignService) partsAnswer(design string, names []*webapi.PartName) ([]*webapi.Part, error) {
	var tokens map[string]string
	if s.partLinks != nil {
		refs := make([]*webapi.PartRef, 0, len(names))
		for _, n := range names {
			refs = append(refs, n.GetRef())
		}
		var err error
		if tokens, err = s.partLinks(refs); err != nil {
			return nil, err
		}
	}
	out := make([]*webapi.Part, 0, len(names))
	for _, n := range names {
		hash := n.GetRef().GetHash()
		raw := "/parts/" + hash
		if t := tokens[hash]; t != "" {
			raw += "?t=" + url.QueryEscape(t)
		}
		out = append(out, &webapi.Part{
			Name: design + "/parts/" + n.GetPart(), Producer: n.GetProducer(), Variant: n.GetVariant(), Item: n.GetItem(),
			Ref: n.GetRef(), RawUri: raw, Etag: hash, CreateTime: n.GetCreateTime(), UpdateTime: n.GetUpdateTime(),
		})
	}
	return out, nil
}

// NewDesignService returns a DesignService over catalog, reading uploaded file contents from blobs.
// A nil catalog serves no designs and refuses every write. A nil blobs holds no contents, so every
// write asks for all of them.
func NewDesignService(catalog *DesignCatalog, blobs BlobSource) *DesignService {
	if catalog == nil {
		catalog = NewDesignCatalog(nil)
	}
	if blobs == nil {
		blobs = func(context.Context, string) ([]byte, bool) { return nil, false }
	}
	s := &DesignService{catalog: catalog, blobs: blobs, importMaxFiles: DefaultImportMaxFiles, importMaxBytes: DefaultImportMaxBytes}
	catalog.revise = s.revisionOf
	return s
}

// WithProjects lets ListDesigns filter by `project = "projects/{p}"`, and returns s.
func (s *DesignService) WithProjects(projects *ProjectService) *DesignService {
	s.projects = projects
	return s
}

// OnChange calls changed with a stored design's name after every write that changes it, through
// DesignCatalog.OnChange, and returns s (agni issue 2045).
func (s *DesignService) OnChange(changed func(name string)) *DesignService {
	s.catalog.OnChange(changed)
	return s
}

// WithRouting has every design this service returns carry its routing key, numbered by keys from its
// name (agni issue 1827). A snapshot naming the design gets the same key. It returns s.
func (s *DesignService) WithRouting(keys *DesignKeys) *DesignService {
	s.routing = keys
	return s
}

// routed sets d's routing key and returns d.
func (s *DesignService) routed(d *webapi.Design) *webapi.Design {
	if d != nil {
		d.RoutingKey = s.routing.Key(d.GetName())
	}
	return d
}

// CreateDesign makes a new design with no artifacts.
func (s *DesignService) CreateDesign(ctx context.Context, req *webapi.CreateDesignRequest) (*webapi.Design, error) {
	given := req.GetDesignId()
	if given != "" && !newIDPattern.MatchString(given) {
		return nil, fmt.Errorf("%w: design id %q must be lowercase letters, digits, '.', '_' or '-', starting with a letter or digit", ErrInvalidArgument, given)
	}
	d := req.GetDesign()
	packs, err := keptNames(librariesKind, d.GetLibraries())
	if err != nil {
		return nil, err
	}
	rec := DesignRecord{Title: d.GetTitle(), Series: d.GetSeries(), FlattenHierarchy: d.GetFlattenHierarchy(), Intent: d.GetConfig().GetIntent(), Libraries: packs, Predecessor: d.GetPredecessor(),
		ReadConfig: nilIfEmptyRead(d.GetReadConfig()), CheckConfig: nilIfEmptyCheck(d.GetCheckConfig())}
	if err := checkDesignConfig(d.GetConfig()); err != nil {
		return nil, err
	}
	if err := checkReadConfig(d.GetReadConfig()); err != nil {
		return nil, err
	}
	if err := checkCheckConfig(d.GetCheckConfig()); err != nil {
		return nil, err
	}
	if rec.Related, err = s.checkLinks(ctx, "", d.GetPredecessor(), d.GetRelated()); err != nil {
		return nil, err
	}
	out, _, err := s.createStored(ctx, given, rec, "")
	if err != nil {
		return nil, err
	}
	return s.routed(out), nil
}

// GetDesign returns one design by resource name.
func (s *DesignService) GetDesign(ctx context.Context, req *webapi.GetDesignRequest) (*webapi.Design, error) {
	d, err := s.catalog.Design(ctx, req.GetName())
	if err != nil {
		return nil, err
	}
	return s.routed(d), nil
}

// ListDesigns returns the designs this server holds, ordered by name. A name two places hold is
// left out and returned in unreachable.
func (s *DesignService) ListDesigns(ctx context.Context, req *webapi.ListDesignsRequest) (*webapi.ListDesignsResponse, error) {
	keep, err := s.parseFilter(ctx, req.GetFilter())
	if err != nil {
		return nil, err
	}
	all, unreachable, err := s.catalog.Designs(ctx)
	if err != nil {
		return nil, err
	}
	var kept []*webapi.Design
	for _, d := range all {
		if keep(d) && (!d.GetArchived() || req.GetShowArchived()) {
			kept = append(kept, d)
		}
	}
	page, next := paginate(len(kept), req.GetPageSize(), req.GetPageToken(), func(i int) string { return kept[i].GetName() })
	resp := &webapi.ListDesignsResponse{NextPageToken: next, Unreachable: unreachable}
	for _, i := range page {
		resp.Designs = append(resp.Designs, s.routed(kept[i]))
	}
	return resp, nil
}

// checkUpdate resolves an UpdateDesign request's design and checks its update_mask, the values the
// mask names, and that an archived design is only being unarchived. It writes nothing.
func (s *DesignService) checkUpdate(ctx context.Context, req *webapi.UpdateDesignRequest) (*webapi.Design, []string, error) {
	in := proto.CloneOf(req.GetDesign())
	name, err := s.catalog.Resolve(ctx, in.GetName())
	if err != nil {
		return nil, nil, err
	}
	in.Name = name
	paths := req.GetUpdateMask().GetPaths()
	if len(paths) == 0 {
		paths = []string{"title", "flatten_hierarchy"}
	}
	for _, p := range paths {
		if p == "series" {
			return nil, nil, fmt.Errorf("%w: a design's series never changes; save it into another series as a new revision", ErrInvalidArgument)
		}
		if p != "title" && p != "flatten_hierarchy" && p != "config.intent" && p != "libraries" && p != "on_source_change" && p != "predecessor" && p != "related" && p != "archived" && p != "read_config" && p != "check_config" {
			return nil, nil, fmt.Errorf("%w: update_mask path %q; a design's title, flatten_hierarchy, config.intent, libraries, read_config, check_config, on_source_change, predecessor, related and archived can be changed", ErrInvalidArgument, p)
		}
		if p == "read_config" {
			if err := checkReadConfig(in.GetReadConfig()); err != nil {
				return nil, nil, err
			}
		}
		if p == "check_config" {
			if err := checkCheckConfig(in.GetCheckConfig()); err != nil {
				return nil, nil, err
			}
		}
		if p == "libraries" {
			if _, err := keptNames(librariesKind, in.GetLibraries()); err != nil {
				return nil, nil, err
			}
		}
	}
	if slices.Contains(paths, "config.intent") {
		if err := checkDesignConfig(&webapi.AnalysisConfig{Intent: in.GetConfig().GetIntent()}); err != nil {
			return nil, nil, err
		}
	}
	// An archived design changes nothing but being archived (agni issue 2431).
	if !slices.Equal(paths, []string{"archived"}) {
		if err := s.catalog.notArchived(ctx, in.GetName()); err != nil {
			return nil, nil, err
		}
	}
	// A frozen design keeps what it shipped with: only its title, its related designs and being
	// archived change (agni issue 2434).
	for _, p := range paths {
		if p == "title" || p == "related" || p == "archived" {
			continue
		}
		if err := s.catalog.notFrozen(ctx, in.GetName()); err != nil {
			return nil, nil, fmt.Errorf("%w; only title, related and archived change on it", err)
		}
		break
	}
	return in, paths, nil
}

// UpdateDesign changes a stored design's title, series, flatten_hierarchy, intent, packs or
// on_source_change, as update_mask names. The intent's path is `config.intent`, and an empty mask leaves the intent alone.
func (s *DesignService) UpdateDesign(ctx context.Context, req *webapi.UpdateDesignRequest) (*webapi.Design, error) {
	in, paths, err := s.checkUpdate(ctx, req)
	if err != nil {
		return nil, err
	}
	var related []RelatedDesign
	if slices.Contains(paths, "predecessor") || slices.Contains(paths, "related") {
		var pred string
		if slices.Contains(paths, "predecessor") {
			pred = in.GetPredecessor()
		}
		var err error
		if related, err = s.checkLinks(ctx, in.GetName(), pred, in.GetRelated()); err != nil {
			return nil, err
		}
		if err := s.checkNoCycle(ctx, in.GetName(), pred); err != nil {
			return nil, err
		}
	}
	d, err := s.catalog.UpdateDesign(ctx, in.GetName(), func(r *DesignRecord) {
		for _, p := range paths {
			switch p {
			case "title":
				r.Title = in.GetTitle()
			case "flatten_hierarchy":
				r.FlattenHierarchy = in.GetFlattenHierarchy()
			case "config.intent":
				r.Intent = in.GetConfig().GetIntent()
			case "libraries":
				if !slices.Equal(r.Libraries, in.GetLibraries()) {
					r.LibrariesUpdateTime = time.Now().UTC().Truncate(time.Second)
				}
				r.Libraries = in.GetLibraries()
			case "read_config":
				r.ReadConfig = nilIfEmptyRead(in.GetReadConfig())
			case "check_config":
				r.CheckConfig = nilIfEmptyCheck(in.GetCheckConfig())
			case "on_source_change":
				r.OnSourceChange = in.GetOnSourceChange()
			case "predecessor":
				r.Predecessor = in.GetPredecessor()
			case "related":
				r.Related = related
			case "archived":
				switch {
				case !in.GetArchived():
					r.ArchiveTime = time.Time{}
				case r.ArchiveTime.IsZero():
					r.ArchiveTime = time.Now().UTC().Truncate(time.Second)
				}
			}
		}
	})
	if err != nil {
		return nil, err
	}
	if slices.Contains(paths, "archived") {
		if err := s.markArchived(ctx, d.GetSeries(), d.GetName(), d.GetArchived()); err != nil {
			return nil, err
		}
	}
	return s.routed(d), nil
}

// checkDesignConfig refuses config a stored design cannot keep. A stored design keeps its intent,
// and the rest of its config comes from the packs it is read under. An intent that does not compile
// is refused here, so a bad one fails the write rather than every later read.
func checkDesignConfig(cfg *webapi.AnalysisConfig) error {
	if cfg == nil {
		return nil
	}
	rest := proto.Clone(cfg).(*webapi.AnalysisConfig)
	rest.Intent = nil
	if !proto.Equal(rest, &webapi.AnalysisConfig{}) {
		return fmt.Errorf("%w: a stored design keeps its intent alone; put conventions, symbols and the BOM mapping in a library, and checklists, profiles and params in a rule set", ErrInvalidArgument)
	}
	if _, err := intentSource(cfg, "design"); err != nil {
		return err
	}
	return nil
}

// DeleteDesign removes a stored design and its reports, and takes it out of its series. A design
// another names as its predecessor or a related design is refused, naming them, unless the request
// forces it, which unlinks them first (agni issue 2431).
func (s *DesignService) DeleteDesign(ctx context.Context, req *webapi.DeleteDesignRequest) (*emptypb.Empty, error) {
	return emptied(s.deleteDesign(ctx, req))
}

// deleteDesign is DeleteDesign for the service's own callers, which want only the error.
func (s *DesignService) deleteDesign(ctx context.Context, req *webapi.DeleteDesignRequest) error {
	d, err := s.catalog.Design(ctx, req.GetName())
	if err != nil {
		return err
	}
	if !d.GetArchived() {
		if err := s.markArchived(ctx, d.GetSeries(), d.GetName(), true); err != nil {
			return err
		}
	}
	succ, err := s.successorsOf(ctx, d.GetName())
	if err != nil {
		return err
	}
	if !succ.empty() && !req.GetForce() {
		if !d.GetArchived() {
			err = s.markArchived(context.WithoutCancel(ctx), d.GetSeries(), d.GetName(), false)
		}
		return errors.Join(refuseWithSuccessors(d.GetName(), succ), err)
	}
	if err := s.unlink(ctx, d, succ); err != nil {
		return err
	}
	if err := s.catalog.DeleteDesign(ctx, d.GetName()); err != nil {
		return err
	}
	if err := s.dropRevision(ctx, d.GetSeries(), d.GetName()); err != nil {
		return err
	}
	if s.reports == nil {
		return nil
	}
	id, _ := StandaloneDesignID(d.GetName())
	return s.reports.DeleteReports(ctx, id)
}

// GetArtifact returns one artifact of a stored design. Its parent may name the design as a series
// revision, series/{series}@{n}, and the artifact comes back under the design's own name (agni issue
// 2441).
func (s *DesignService) GetArtifact(ctx context.Context, req *webapi.GetArtifactRequest) (*webapi.Artifact, error) {
	name := req.GetName()
	if parent, a, ok := strings.Cut(name, artifactsSegment); ok && strings.HasPrefix(parent, seriesNamePrefix) {
		d, err := s.catalog.Resolve(ctx, parent)
		if err != nil {
			return nil, err
		}
		name = d + artifactsSegment + a
	}
	d, _, ok := ArtifactID(name)
	if !ok {
		return nil, fmt.Errorf("%w: %q is not an artifact resource name, designs/{design}/artifacts/{artifact} or series/{series}@{n}/artifacts/{artifact}", ErrInvalidArgument, req.GetName())
	}
	all, err := s.catalog.Artifacts(ctx, StandaloneDesignName(d))
	if err != nil {
		return nil, err
	}
	for _, a := range all {
		if a.GetName() == name {
			return a, nil
		}
	}
	return nil, fmt.Errorf("%w: no artifact %s", ErrNotFound, req.GetName())
}

// ListArtifacts returns a design's artifacts, ordered by name. A mounted design has none.
func (s *DesignService) ListArtifacts(ctx context.Context, req *webapi.ListArtifactsRequest) (*webapi.ListArtifactsResponse, error) {
	all, err := s.catalog.Artifacts(ctx, req.GetParent())
	if err != nil {
		return nil, err
	}
	page, next := paginate(len(all), req.GetPageSize(), req.GetPageToken(), func(i int) string { return all[i].GetName() })
	resp := &webapi.ListArtifactsResponse{NextPageToken: next}
	for _, i := range page {
		resp.Artifacts = append(resp.Artifacts, all[i])
	}
	return resp, nil
}

// UpdateArtifact replaces an artifact's files, or creates it with allow_missing. The upload is held to
// the import caps, and keeps only the files a reader opens (trimArtifact, agni issue 2212).
func (s *DesignService) UpdateArtifact(ctx context.Context, req *webapi.UpdateArtifactRequest) (*webapi.Artifact, error) {
	d, w, err := artifactWrite(req)
	if err != nil {
		return nil, err
	}
	if err := s.refuseLinked(ctx, StandaloneDesignName(d), []string{w.ID}); err != nil {
		return nil, err
	}
	if err := s.checkImportSize(w.Files); err != nil {
		return nil, err
	}
	if err := s.trimArtifact(ctx, &w); err != nil {
		return nil, err
	}
	out, err := s.catalog.WriteArtifacts(ctx, StandaloneDesignName(d), []ArtifactWrite{w}, s.blobs)
	if err != nil {
		return nil, err
	}
	s.waitPrepared(ctx, req.GetWaitPrepared(), StandaloneDesignName(d))
	return out[0], nil
}

// batchUpdateArtifacts applies several UpdateArtifact requests to one design in one write.
func (s *DesignService) batchUpdateArtifacts(ctx context.Context, req *webapi.BatchUpdateArtifactsRequest) (*webapi.BatchUpdateArtifactsResponse, error) {
	parent, ok := StandaloneDesignID(req.GetParent())
	if !ok {
		return nil, fmt.Errorf("%w: %q is not a design resource name, designs/{design}", ErrInvalidArgument, req.GetParent())
	}
	if len(req.GetRequests()) == 0 {
		return nil, fmt.Errorf("%w: the batch holds no requests", ErrInvalidArgument)
	}
	seen := map[string]bool{}
	var writes []ArtifactWrite
	for _, r := range req.GetRequests() {
		d, w, err := artifactWrite(r)
		if err != nil {
			return nil, err
		}
		if d != parent {
			return nil, fmt.Errorf("%w: %s is not an artifact of %s", ErrInvalidArgument, r.GetArtifact().GetName(), req.GetParent())
		}
		if seen[w.ID] {
			return nil, fmt.Errorf("%w: %s is named twice in the batch", ErrInvalidArgument, r.GetArtifact().GetName())
		}
		seen[w.ID] = true
		writes = append(writes, w)
	}
	if err := s.refuseLinked(ctx, req.GetParent(), slices.Collect(maps.Keys(seen))); err != nil {
		return nil, err
	}
	// The caps hold across the batch, as one upload, and each artifact keeps what its reader opens.
	var all []*webapi.SnapshotFile
	for _, w := range writes {
		all = append(all, w.Files...)
	}
	if err := s.checkImportSize(all); err != nil {
		return nil, err
	}
	for i := range writes {
		if err := s.trimArtifact(ctx, &writes[i]); err != nil {
			return nil, err
		}
	}
	out, err := s.catalog.WriteArtifacts(ctx, req.GetParent(), writes, s.blobs)
	if err != nil {
		return nil, err
	}
	s.waitPrepared(ctx, req.GetWaitPrepared(), req.GetParent())
	return &webapi.BatchUpdateArtifactsResponse{Artifacts: out}, nil
}

// importDesignFiles groups a folder's files into artifacts with PlanArtifacts and writes them all in
// one write, creating or replacing each.
func (s *DesignService) importDesignFiles(ctx context.Context, req *webapi.ImportDesignFilesRequest) (*webapi.ImportDesignFilesResponse, error) {
	if _, ok := StandaloneDesignID(req.GetParent()); !ok {
		return nil, fmt.Errorf("%w: %q is not a design resource name, designs/{design}", ErrInvalidArgument, req.GetParent())
	}
	if len(req.GetFiles()) == 0 {
		return nil, fmt.Errorf("%w: the import holds no files", ErrInvalidArgument)
	}
	if err := s.checkImportSize(req.GetFiles()); err != nil {
		return nil, err
	}
	byPath := map[string]*webapi.SnapshotFile{}
	var paths []string
	for _, f := range req.GetFiles() {
		if _, dup := byPath[f.GetPath()]; dup {
			return nil, fmt.Errorf("%w: %q is listed twice", ErrInvalidArgument, f.GetPath())
		}
		byPath[f.GetPath()] = f
		paths = append(paths, f.GetPath())
	}
	// The server asks only for the files the design reads or keeps, so a README or a node_modules
	// never goes up (agni issue 2204). It splits them by the contents it holds, so a client asks again
	// after each upload until nothing it needs is missing.
	needed, unread := importNeeds(paths, func(p string) ([]byte, error) {
		if b, ok := s.blobs(ctx, byPath[p].GetSha256()); ok {
			return b, nil
		}
		return nil, errNotHeld
	})
	var missing []string
	for _, p := range paths {
		if _, ok := s.blobs(ctx, byPath[p].GetSha256()); needed[p] && !ok {
			missing = append(missing, byPath[p].GetSha256())
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return nil, &BlobsMissingError{Hashes: slices.Compact(missing), Unread: unread}
	}
	plan, err := PlanArtifacts(paths, func(p string) ([]byte, error) {
		f, ok := byPath[p]
		if !ok {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, p)
		}
		b, _ := s.blobs(ctx, f.GetSha256())
		return b, nil
	})
	if err != nil {
		return nil, err
	}
	decl, err := readDeclared(paths, func(p string) ([]byte, error) {
		b, _ := s.blobs(ctx, byPath[p].GetSha256())
		return b, nil
	})
	if err != nil {
		return nil, err
	}
	declaredIntent, err := decl.Intent()
	if err != nil {
		return nil, err
	}
	bomMapping, err := decl.BomMapping()
	if err != nil {
		return nil, err
	}
	id, _ := StandaloneDesignID(req.GetParent())
	if err := s.refuseLinked(ctx, req.GetParent(), plan.IDs); err != nil {
		return nil, err
	}
	tiers := append(append([]string{}, decl.symbols...), decl.params...)
	inSymbols := func(f string) bool {
		return f == decl.bom || slices.ContainsFunc(tiers, func(dir string) bool { return strings.HasPrefix(f, dir+"/") })
	}
	var writes []ArtifactWrite
	for _, a := range plan.IDs {
		w := ArtifactWrite{ID: a, AllowMissing: true}
		for _, pf := range plan.Files[a] {
			if inSymbols(pf.Folder) {
				continue
			}
			f := byPath[pf.Folder]
			w.Files = append(w.Files, &webapi.SnapshotFile{Path: pf.Rel, Sha256: f.GetSha256(), Size: f.GetSize()})
		}
		writes = append(writes, w)
	}
	// A symbol folder the design.yaml names is an artifact of its own, as AddDesigns keeps one (agni
	// issue 1756), so a gEDA, Lepton or xschem design reads its parts' pins. A params folder is one
	// too, so a stored design checks with the datasheet facts its folder does (agni issue 1922).
	for _, tier := range []struct {
		word string
		dirs []string
	}{{"symbols", decl.symbols}, {"params", decl.params}} {
		for i, dir := range tier.dirs {
			w := ArtifactWrite{ID: tier.word, AllowMissing: true}
			if i > 0 {
				w.ID = fmt.Sprintf("%s-%d", tier.word, i+1)
			}
			for _, p := range paths {
				if rel, ok := strings.CutPrefix(p, dir+"/"); ok {
					f := byPath[p]
					w.Files = append(w.Files, &webapi.SnapshotFile{Path: rel, Sha256: f.GetSha256(), Size: f.GetSize()})
				}
			}
			if len(w.Files) > 0 {
				writes = append(writes, w)
			}
		}
	}
	// The BOM the design.yaml names is an artifact of its own too (agni issue 2106).
	bw, _, ok, err := decl.bomWrite(func(rel string) ([]byte, error) {
		f, found := byPath[rel]
		if !found {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, rel)
		}
		b, _ := s.blobs(ctx, f.GetSha256())
		return b, nil
	})
	if err != nil {
		return nil, err
	}
	if ok {
		writes = append(writes, bw)
	}
	plan.Unread = slices.DeleteFunc(plan.Unread, inSymbols)
	arts, err := s.catalog.WriteArtifacts(ctx, StandaloneDesignName(id), writes, s.blobs)
	if err != nil {
		return nil, err
	}
	// A design.yaml that names no BOM drops the one an earlier push kept, so the stored design reads
	// none, as the folder does (agni issue 2114). A folder with no design.yaml says nothing about it.
	if decl.dropsBom() {
		if arts, err = s.dropBom(ctx, StandaloneDesignName(id), arts); err != nil {
			return nil, err
		}
	}
	// The folder's design.yaml declares the design's intent and flatten_hierarchy, which a stored
	// design keeps as its own (agni issues 1697, 1887). One with neither leaves the kept ones as they
	// were, as `designs push` does. The entry it names is the artifact analysis reads, and a folder
	// naming none reads by type (agni issue 1858).
	entry := ""
	if plan.Declared {
		entry = plan.IDs[0]
	}
	if _, err := s.catalog.UpdateDesign(ctx, StandaloneDesignName(id), func(r *DesignRecord) {
		decl.keep(r, declaredIntent, bomMapping)
		r.Entry = entry
	}); err != nil {
		return nil, err
	}
	resp := &webapi.ImportDesignFilesResponse{Artifacts: arts, Unread: plan.Unread, ExtendsLeftOut: decl.extendsLeftOut(paths)}
	if req.GetWaitPrepared() {
		s.waitPrepared(ctx, true, req.GetParent())
		if s.manifests != nil {
			if resp.Manifest, err = s.GetPartsManifest(ctx, &webapi.GetPartsManifestRequest{Name: manifestName(req.GetParent())}); err != nil {
				return nil, err
			}
		}
	}
	return resp, nil
}

// dropBom deletes design's BomArtifactID artifact when it holds a BOM, and returns arts without it. A
// design with no such artifact is left alone. Push and add --update call it when the design.yaml
// names no BOM (declared.dropsBom).
func (s *DesignService) dropBom(ctx context.Context, design string, arts []*webapi.Artifact) ([]*webapi.Artifact, error) {
	have, err := s.catalog.Artifacts(ctx, design)
	if err != nil {
		return nil, err
	}
	name := design + "/artifacts/" + BomArtifactID
	if !slices.ContainsFunc(have, func(a *webapi.Artifact) bool {
		return a.GetName() == name && a.GetType() == webapi.ArtifactType_ARTIFACT_TYPE_BOM
	}) {
		return arts, nil
	}
	if err := s.catalog.DeleteArtifact(ctx, name); err != nil {
		return nil, err
	}
	return slices.DeleteFunc(arts, func(a *webapi.Artifact) bool { return a.GetName() == name }), nil
}

// DeleteArtifact removes one artifact of a stored design.
func (s *DesignService) DeleteArtifact(ctx context.Context, req *webapi.DeleteArtifactRequest) (*emptypb.Empty, error) {
	return emptied(s.deleteArtifact(ctx, req))
}

// deleteArtifact is DeleteArtifact for the service's own callers, which want only the error.
func (s *DesignService) deleteArtifact(ctx context.Context, req *webapi.DeleteArtifactRequest) error {
	return s.catalog.DeleteArtifact(ctx, req.GetName())
}

// artifactWrite checks one UpdateArtifact request and returns its design id and the write.
func artifactWrite(req *webapi.UpdateArtifactRequest) (string, ArtifactWrite, error) {
	a := req.GetArtifact()
	d, id, ok := ArtifactID(a.GetName())
	if !ok || !newIDPattern.MatchString(id) {
		return "", ArtifactWrite{}, fmt.Errorf("%w: %q is not an artifact resource name, designs/{design}/artifacts/{artifact}, with an id of lowercase letters, digits, '.', '_' or '-'", ErrInvalidArgument, a.GetName())
	}
	if len(a.GetFiles()) == 0 {
		return "", ArtifactWrite{}, fmt.Errorf("%w: %s lists no files; DeleteArtifact removes an artifact", ErrInvalidArgument, a.GetName())
	}
	if req.GetExpectType() == webapi.ArtifactType_ARTIFACT_TYPE_BOM {
		return "", ArtifactWrite{}, fmt.Errorf("%w: %s expects a BOM, and no format makes a file one; a design.yaml names its BOM under its bom key", ErrInvalidArgument, a.GetName())
	}
	return d, ArtifactWrite{ID: id, Files: a.GetFiles(), AllowMissing: req.GetAllowMissing(), Expect: req.GetExpectType()}, nil
}

var designFilterPattern = regexp.MustCompile(`^\s*(series|project|source)\s*=\s*"([^"]*)"\s*$`)

// parseFilter reads the three supported AIP-160 filters, `series = "..."`, `project = "..."` and
// `source = "mount://m/path"`. The last keeps the designs with an artifact read from that folder of
// a mount, or from a folder under it (agni issue 1736). Any other filter is an error rather than an
// ignored argument, as parseProjectFilter explains.
func (s *DesignService) parseFilter(ctx context.Context, filter string) (func(*webapi.Design) bool, error) {
	if strings.TrimSpace(filter) == "" {
		return func(*webapi.Design) bool { return true }, nil
	}
	m := designFilterPattern.FindStringSubmatch(filter)
	if m == nil {
		return nil, fmt.Errorf(`%w: filter %q is not supported; the supported filters are series = "<series>", project = "projects/<project>" and source = "mount://<mount>/<path>"`, ErrInvalidArgument, filter)
	}
	switch m[1] {
	case "series":
		series := m[2]
		return func(d *webapi.Design) bool { return d.GetSeries() == series }, nil
	case "source":
		u, err := ParseArtifactURI(m[2])
		if err != nil {
			return nil, err
		}
		return func(d *webapi.Design) bool {
			arts, err := s.catalog.Artifacts(ctx, d.GetName())
			if err != nil {
				return false
			}
			return slices.ContainsFunc(arts, func(a *webapi.Artifact) bool {
				src := a.GetSource()
				return src.GetMount() == u.Mount && (u.Path == "" || src.GetPath() == u.Path || strings.HasPrefix(src.GetPath(), u.Path+"/"))
			})
		}, nil
	}
	if s.projects == nil {
		return nil, fmt.Errorf("%w: no project %q", ErrNotFound, m[2])
	}
	return s.projectFilter(ctx, m[2])
}

// projectFilter keeps the designs in a project's series, archived ones included, since a series
// names its project (agni issue 2441). A project declared in a mounted folder also keeps the stored
// designs read from its folder.
func (s *DesignService) projectFilter(ctx context.Context, name string) (func(*webapi.Design) bool, error) {
	p, err := s.projects.GetProject(ctx, &webapi.GetProjectRequest{Name: name})
	if err != nil {
		return nil, err
	}
	sourced := map[string]bool{}
	if u, err := ParseArtifactURI(p.GetUri()); p.GetUri() != "" && err == nil {
		names, err := s.SourcedFrom(ctx, u.Mount, u.Path)
		if err != nil {
			return nil, err
		}
		for _, n := range names {
			sourced[n] = true
		}
	}
	series := map[string]bool{}
	req := &webapi.ListSeriesRequest{Filter: fmt.Sprintf("project = %q", p.GetName()), ShowArchived: true}
	for {
		resp, err := s.projects.ListSeries(ctx, req)
		if errors.Is(err, errNoSeriesStore) {
			break
		}
		if err != nil {
			return nil, err
		}
		for _, sr := range resp.GetSeries() {
			series[sr.GetName()] = true
		}
		if req.PageToken = resp.GetNextPageToken(); req.PageToken == "" {
			break
		}
	}
	return func(d *webapi.Design) bool { return sourced[d.GetName()] || series[d.GetSeries()] }, nil
}
