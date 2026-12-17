package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/goapplib/storage/mounts"
	"gopkg.in/yaml.v3"
)

// DesignProposer proposes the designs a mounted folder's files make, as
// WorkspaceService.ProposeDesigns does.
type DesignProposer interface {
	ProposeDesigns(ctx context.Context, req *webapi.ProposeDesignsRequest) (*webapi.ProposeDesignsResponse, error)
	// ListDir lists one folder of a mount, which AddDesigns walks to copy a design's symbol folders.
	ListDir(ctx context.Context, req *webapi.ListDirRequest) (*webapi.ListDirResponse, error)
}

// ProjectPacker keeps the project a mounted design.yaml extends as a library and a rule set, as `agni
// designs push` does from a folder (agni issues 1756, 2451). project is the project.yaml's URI. One
// the server holds with the same hash is left as it is. files reads the project's folder from the
// source as it is now, as IngestMount reads a drop (agni issue 2293). Nil files reads the mount's own
// view.
type ProjectPacker func(ctx context.Context, project mounts.URI, files ProjectFiles) (ProjectPack, error)

// ProjectPack is what a ProjectPacker kept from a project.yaml (agni issues 2451, 2692). ReadConfig
// names the records its reading sections became, and Modules the modules its lib folders became.
// RuleSet names the rule set its checking sections became, "rulesets/{rule_set}". ID is the id the
// project.yaml declares, and Title is its title.
type ProjectPack struct {
	ReadConfig         *webapi.ReadConfig
	Modules            []string
	RuleSet, ID, Title string
}

// pointAt sets rec to read under what pack kept, and reports whether that changed it. A field the
// design's own read config sets keeps its value.
func (pack ProjectPack) pointAt(rec *DesignRecord) bool {
	rc := nilIfEmptyRead(layerReadConfig(pack.ReadConfig, rec.ReadConfig))
	cc := withModules(rec.CheckConfig, pack.Modules)
	changed := !proto.Equal(rc, rec.ReadConfig) || !proto.Equal(cc, rec.CheckConfig)
	rec.ReadConfig, rec.CheckConfig = rc, cc
	return changed
}

// ProjectFiles reads a design's folders from somewhere other than its mount's own view, such as a
// bucket's source as it is now, where a view is pinned when the mount is made (agni issue 2293).
// Holds reports whether it reads u's mount. Walk lists every file under dir, at any depth.
type ProjectFiles interface {
	FileReader
	Holds(u mounts.URI) bool
	Walk(ctx context.Context, dir mounts.URI) ([]mounts.URI, error)
}

// projectFilesFor is files as ProjectFiles when it reads u's mount, and nil otherwise, so a folder
// in another mount is read through that mount's view.
func projectFilesFor(files FileReader, u mounts.URI) ProjectFiles {
	if pf, ok := files.(ProjectFiles); ok && pf.Holds(u) {
		return pf
	}
	return nil
}

// WithProjectPacks lets AddDesigns keep each design's project as a library and a rule set, read the
// design under the library, and check it under the rule set, and returns s. Without it, an added
// design names no libraries.
func (s *DesignService) WithProjectPacks(p ProjectPacker) *DesignService {
	s.packer = p
	return s
}

// WithMountFiles lets AddDesigns make designs from mounted folders, and returns s (agni issue 1736).
// propose groups a folder's files into designs, and read reads one file of a mount. Without it,
// AddDesigns answers FAILED_PRECONDITION.
func (s *DesignService) WithMountFiles(propose DesignProposer, read FileReader) *DesignService {
	s.proposer, s.mountRead = propose, read
	return s
}

// addedDesign is one design AddDesigns makes: its id and record, and the artifacts it writes with
// the contents read for them, by hash.
type addedDesign struct {
	id     string
	record DesignRecord
	// decl is what the folder's design.yaml declares, which an update applies to the kept record.
	decl     declared
	writes   []ArtifactWrite
	contents map[string][]byte
	// project is the project.yaml the design's descriptor extends, zero for none.
	project mounts.URI
	// projectFiles reads project's folder, nil for the mount's own view.
	projectFiles ProjectFiles
	// seriesProject is the project a new series for the design goes in, "" for the global one. It
	// is a project that applies the rule set the design's project.yaml makes (agni issues 2451,
	// 2603).
	seriesProject string
	// uncopied are the symbol folders no_symbol_copy left out.
	uncopied []string
}

// AddDesigns makes stored designs from the proposals a mounted folder makes that the request names.
// Each proposal gets one result. Without allow_partial, one refused proposal fails the request and
// nothing is kept. A proposal whose design exists follows on_exists (agni issue 1860).
func (s *DesignService) AddDesigns(ctx context.Context, req *webapi.AddDesignsRequest) (*webapi.AddDesignsResponse, error) {
	resp, err := s.addDesigns(ctx, req, addOptions{})
	if err == nil {
		// One name per design in designs' order, and none at all when no design's write started one,
		// as a validate_only request's doesn't.
		var ops []string
		any := false
		for _, d := range resp.GetDesigns() {
			op := s.operationOf(d.GetName())
			ops, any = append(ops, op), any || op != ""
		}
		if any {
			resp.Operations = ops
		}
	}
	return resp, err
}

// addOptions are what ImportDesign changes about addDesigns (agni issues 2036, 2076).
type addOptions struct {
	// stamp runs on each planned design before anything is written. An error from it refuses that
	// proposal as a planning error does. ImportDesign stamps each write with the commit it read.
	stamp func(*addedDesign) error
	// refreshPacks keeps the project an existing design extends as a pack again on an update, before
	// the update compares files, so a commit that changes only the project moves its pack.
	refreshPacks bool
	// proposed and files stand in for the mount's own view, which pins a bucket at the version it
	// had when it was made. IngestMount hands the proposals and the files of the source as it is now
	// (agni issue 2268). Nil reads the mount.
	proposed *webapi.ProposeDesignsResponse
	files    FileReader
}

// addDesigns is AddDesigns with opts.
func (s *DesignService) addDesigns(ctx context.Context, req *webapi.AddDesignsRequest, opts addOptions) (*webapi.AddDesignsResponse, error) {
	files := opts.files
	if files == nil {
		files = s.mountRead
	}
	if files == nil || (opts.proposed == nil && s.proposer == nil) {
		return nil, fmt.Errorf("%w: this server reads no mounted folders into designs", ErrFailedPrecondition)
	}
	u, err := ParseArtifactURI(req.GetUri())
	if err != nil {
		return nil, err
	}
	if err := s.catalog.guard.URI(ctx, u); err != nil {
		return nil, err
	}
	if len(req.GetDesigns()) == 0 {
		return nil, fmt.Errorf("%w: name the proposals to add, each by its folder", ErrInvalidArgument)
	}
	proposed := opts.proposed
	if proposed == nil {
		if proposed, err = s.proposer.ProposeDesigns(ctx, &webapi.ProposeDesignsRequest{Uri: req.GetUri()}); err != nil {
			return nil, err
		}
	}
	resp := &webapi.AddDesignsResponse{}
	// planned is a proposal that passed planning, with its result and whether it updates a design.
	type planned struct {
		add    addedDesign
		result *webapi.AddResult
		update bool
	}
	var plans []planned
	ids := map[string]bool{}
	for _, want := range req.GetDesigns() {
		result := &webapi.AddResult{Folder: want.GetFolder(), Entry: want.GetEntry()}
		resp.Results = append(resp.Results, result)
		add, exists, err := s.planOne(ctx, files, u.Mount, req, proposed.GetDesigns(), want, ids)
		if err == nil && opts.stamp != nil {
			err = opts.stamp(&add)
		}
		if add.id != "" {
			result.Design = StandaloneDesignName(add.id)
		}
		if err != nil {
			if !req.GetAllowPartial() {
				return nil, err
			}
			result.Outcome, result.Reason = webapi.AddOutcome_ADD_OUTCOME_REFUSED, err.Error()
			continue
		}
		if exists {
			switch req.GetOnExists() {
			case webapi.OnExists_ON_EXISTS_SKIP:
				result.Outcome = webapi.AddOutcome_ADD_OUTCOME_SKIPPED
				continue
			case webapi.OnExists_ON_EXISTS_UPDATE:
				if opts.refreshPacks && !req.GetValidateOnly() {
					if err := s.refreshPack(ctx, &add); err != nil {
						return nil, err
					}
				}
				same, err := s.holds(ctx, add)
				if err != nil {
					return nil, err
				}
				if same {
					result.Outcome = webapi.AddOutcome_ADD_OUTCOME_UNCHANGED
					continue
				}
				plans = append(plans, planned{add: add, result: result, update: true})
				continue
			default:
				err := fmt.Errorf("%w: %s", ErrAlreadyExists, StandaloneDesignName(add.id))
				if !req.GetAllowPartial() {
					return nil, err
				}
				result.Outcome, result.Reason = webapi.AddOutcome_ADD_OUTCOME_REFUSED, err.Error()
				continue
			}
		}
		plans = append(plans, planned{add: add, result: result})
	}
	if req.GetValidateOnly() {
		for _, p := range plans {
			p.result.Outcome = webapi.AddOutcome_ADD_OUTCOME_ADDED
			if p.update {
				p.result.Outcome = webapi.AddOutcome_ADD_OUTCOME_UPDATED
			}
			d := &webapi.Design{Name: StandaloneDesignName(p.add.id), Title: p.add.record.Title, Series: p.add.record.Series}
			for _, w := range p.add.writes {
				d.Artifacts = append(d.Artifacts, ArtifactName(p.add.id, w.ID))
			}
			resp.Designs = append(resp.Designs, d)
		}
		return resp, nil
	}
	for i, p := range plans {
		if p.update || p.add.project.IsZero() || s.packer == nil {
			continue
		}
		pack, err := s.packer(ctx, p.add.project, p.add.projectFiles)
		// A design added into a new series checks under its project's rule set, since its series goes
		// in a project that applies that rule set by default, the one push picks (agni issue 2603).
		if err == nil && p.add.record.Series == "" && pack.RuleSet != "" && s.projects != nil {
			plans[i].add.seriesProject, err = s.projects.ProjectApplying(ctx, pack.RuleSet, pack.ID, pack.Title)
		}
		if err != nil {
			err = fmt.Errorf("%s: keeping its project %s as resources and a rule set: %w", StandaloneDesignName(p.add.id), p.add.project, err)
			if !req.GetAllowPartial() {
				return nil, err
			}
			p.result.Outcome, p.result.Reason = webapi.AddOutcome_ADD_OUTCOME_REFUSED, err.Error()
			continue
		}
		pack.pointAt(&plans[i].add.record)
	}
	var written []planned
	for _, p := range plans {
		if p.result.Outcome == webapi.AddOutcome_ADD_OUTCOME_REFUSED {
			continue
		}
		write := s.writeAdded
		outcome := webapi.AddOutcome_ADD_OUTCOME_ADDED
		if p.update {
			write, outcome = s.writeUpdated, webapi.AddOutcome_ADD_OUTCOME_UPDATED
		}
		if err := write(ctx, p.add); err != nil {
			if !req.GetAllowPartial() {
				return nil, err
			}
			p.result.Outcome, p.result.Reason = webapi.AddOutcome_ADD_OUTCOME_REFUSED, err.Error()
			continue
		}
		p.result.Outcome = outcome
		for _, u := range p.add.uncopied {
			resp.UncopiedSymbols = append(resp.UncopiedSymbols, StandaloneDesignName(p.add.id)+": "+u)
		}
		written = append(written, p)
	}
	// Read back once every design is written, so each answer carries its revision and predecessor.
	for _, p := range written {
		d, err := s.catalog.Design(ctx, StandaloneDesignName(p.add.id))
		if err != nil {
			return nil, err
		}
		resp.Designs = append(resp.Designs, s.routed(d))
	}
	return resp, nil
}

// refreshPack keeps the project a's design.yaml extends as resources and a rule set again, and
// points the design's read config at them, so a re-import reads the project as the commit holds it
// (agni issues 2076, 2451, 2692). A design that extends no project, or a service with no
// packer, is left alone.
func (s *DesignService) refreshPack(ctx context.Context, a *addedDesign) error {
	if a.project.IsZero() || s.packer == nil {
		return nil
	}
	name := StandaloneDesignName(a.id)
	pack, err := s.packer(ctx, a.project, a.projectFiles)
	if err != nil {
		return fmt.Errorf("%s: keeping its project %s as resources and a rule set: %w", name, a.project, err)
	}
	pack.pointAt(&a.record)
	d, err := s.catalog.Design(ctx, name)
	if err != nil {
		return err
	}
	probe := DesignRecord{ReadConfig: d.GetReadConfig(), CheckConfig: d.GetCheckConfig()}
	if !pack.pointAt(&probe) {
		return nil
	}
	_, err = s.catalog.UpdateDesign(ctx, name, func(r *DesignRecord) { pack.pointAt(r) })
	return err
}

// planOne plans the proposal want names: its id, its artifacts and its symbol folders. exists says
// whether the server already holds a design with its id. ids holds the ids earlier proposals in the
// request took, and planOne adds this one's.
func (s *DesignService) planOne(ctx context.Context, files FileReader, mount string, req *webapi.AddDesignsRequest, proposed []*webapi.ProposedDesign, want *webapi.DesignToAdd, ids map[string]bool) (addedDesign, bool, error) {
	p, err := pickProposal(req.GetUri(), proposed, want)
	if err != nil {
		return addedDesign{}, false, err
	}
	if want.GetDesignId() == "" {
		want = &webapi.DesignToAdd{Folder: want.GetFolder(), Entry: want.GetEntry(), DesignId: DefaultDesignID(p, proposed), Title: want.GetTitle(), Series: want.GetSeries()}
	}
	add, err := s.planAdd(ctx, files, mount, p, want)
	if err != nil {
		return addedDesign{id: add.id}, false, err
	}
	if err := s.planSymbols(ctx, files, mount, p, &add, req.GetNoSymbolCopy()); err != nil {
		return addedDesign{id: add.id}, false, err
	}
	if ids[add.id] {
		return add, false, fmt.Errorf("%w: two proposals would both be %s", ErrInvalidArgument, StandaloneDesignName(add.id))
	}
	ids[add.id] = true
	if _, err := s.catalog.Design(ctx, StandaloneDesignName(add.id)); err == nil {
		return add, true, nil
	} else if !errors.Is(err, ErrNotFound) {
		return add, false, err
	}
	return add, false, nil
}

// holds reports whether the stored design a's id names already holds each artifact a would write,
// with the same files, and what a's design.yaml declares, so an update can leave it alone. An
// artifact a doesn't write is not compared, as an update leaves it, except a kept BOM a's design.yaml
// no longer names. Nor is an intent or a
// flatten_hierarchy a declares none of, as an update keeps the stored one (agni issues 1864, 1887).
func (s *DesignService) holds(ctx context.Context, a addedDesign) (bool, error) {
	name := StandaloneDesignName(a.id)
	d, err := s.catalog.Design(ctx, name)
	if err != nil {
		return false, err
	}
	if a.record.Intent != nil && !proto.Equal(a.record.Intent, d.GetConfig().GetIntent()) {
		return false, nil
	}
	if a.decl.flatten != nil && *a.decl.flatten != d.GetFlattenHierarchy() {
		return false, nil
	}
	if a.record.Entry != "" && !strings.HasPrefix(d.GetEntryUri(), d.GetUri()+"/"+a.record.Entry+"/") {
		return false, nil
	}
	arts, err := s.catalog.Artifacts(ctx, name)
	if err != nil {
		return false, err
	}
	have := map[string]string{}
	for _, art := range arts {
		_, id, _ := ArtifactID(art.GetName())
		have[id] = fileSet(art.GetFiles())
		if id == BomArtifactID && art.GetType() == webapi.ArtifactType_ARTIFACT_TYPE_BOM && a.decl.dropsBom() {
			return false, nil
		}
	}
	for _, w := range a.writes {
		if got, ok := have[w.ID]; !ok || got != fileSet(w.Files) {
			return false, nil
		}
	}
	return true, nil
}

// fileSet is a canonical string of files' paths and hashes, in path order.
func fileSet(files []*webapi.SnapshotFile) string {
	lines := make([]string, 0, len(files))
	for _, f := range files {
		lines = append(lines, f.GetPath()+"\x00"+f.GetSha256())
	}
	slices.Sort(lines)
	return strings.Join(lines, "\n")
}

// pickProposal finds the proposal want names, by its folder and, when set, its entry. A folder holding
// several proposals needs the entry, and a request naming only the folder is refused with each
// entry listed, rather than adding whichever came last.
func pickProposal(uri string, proposed []*webapi.ProposedDesign, want *webapi.DesignToAdd) (*webapi.ProposedDesign, error) {
	var inFolder []*webapi.ProposedDesign
	var folders []string
	for _, p := range proposed {
		folders = append(folders, fmt.Sprintf("%q", p.GetFolder()))
		if p.GetFolder() == want.GetFolder() {
			inFolder = append(inFolder, p)
		}
	}
	if len(inFolder) == 0 {
		return nil, fmt.Errorf("%w: %s proposes no design at %q; it proposes %s", ErrInvalidArgument, uri, want.GetFolder(), strings.Join(slices.Compact(folders), ", "))
	}
	var entries []string
	for _, p := range inFolder {
		if want.GetEntry() == p.GetDesign().GetEntryUri() {
			return p, nil
		}
		entries = append(entries, fmt.Sprintf("%q", p.GetDesign().GetEntryUri()))
	}
	if want.GetEntry() == "" && len(inFolder) == 1 {
		return inFolder[0], nil
	}
	if want.GetEntry() == "" {
		return nil, fmt.Errorf("%w: %s proposes %d designs at %q; name one by its entry: %s", ErrInvalidArgument, uri, len(inFolder), want.GetFolder(), strings.Join(entries, ", "))
	}
	return nil, fmt.Errorf("%w: %s proposes no design at %q with entry %q; its entries there are %s", ErrInvalidArgument, uri, want.GetFolder(), want.GetEntry(), strings.Join(entries, ", "))
}

// planAdd reads one proposal's files from the mount and groups them into artifacts, each with its
// source. Files outside the proposal's folder, such as a project's symbol library, are left out,
// as a dropped folder holds only its own files.
func (s *DesignService) planAdd(ctx context.Context, files FileReader, mount string, p *webapi.ProposedDesign, want *webapi.DesignToAdd) (addedDesign, error) {
	id := want.GetDesignId()
	if !newIDPattern.MatchString(id) {
		return addedDesign{}, fmt.Errorf("%w: design id %q must be lowercase letters, digits, '.', '_' or '-', starting with a letter or digit", ErrInvalidArgument, id)
	}
	title := want.GetTitle()
	if title == "" {
		title = p.GetDesign().GetTitle()
	}
	folder := strings.Trim(p.GetFolder(), "/")
	prefix := ""
	if folder != "" {
		prefix = folder + "/"
	}
	contents := map[string][]byte{}
	var rels []string
	for _, f := range p.GetFiles() {
		// The folder's design.yaml goes to PlanArtifacts too, which reads the entry and companions
		// it declares and keeps it out of every artifact (agni issue 1858).
		rel, ok := strings.CutPrefix(f, prefix)
		if !ok || (path.Base(f) == DesignDescriptorName && rel != DesignDescriptorName) {
			continue
		}
		fu, err := mounts.NewURI(mount, f)
		if err != nil {
			return addedDesign{}, err
		}
		b, err := files.ReadFile(ctx, fu)
		if err != nil {
			return addedDesign{}, ClassifyLoadErr(err)
		}
		contents[rel] = b
		rels = append(rels, rel)
	}
	slices.Sort(rels)
	read := func(r string) ([]byte, error) {
		b, ok := contents[r]
		if !ok {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, r)
		}
		return b, nil
	}
	plan, err := PlanArtifacts(rels, read)
	if err != nil {
		return addedDesign{}, err
	}
	// The folder's design.yaml declares the design's intent and flatten_hierarchy, which a stored
	// design keeps as its own, as push and link keep them (agni issues 1697, 1854, 1864, 1887).
	decl, err := readDeclared(rels, read)
	if err != nil {
		return addedDesign{}, err
	}
	intent, err := decl.Intent()
	if err != nil {
		return addedDesign{}, fmt.Errorf("%s: %w", path.Join(folder, DesignDescriptorName), err)
	}
	bomMapping, err := decl.BomMapping()
	if err != nil {
		return addedDesign{}, fmt.Errorf("%s: %w", path.Join(folder, DesignDescriptorName), err)
	}
	add := addedDesign{id: id, record: DesignRecord{Title: title, Series: want.GetSeries(), Intent: intent, BomMapping: bomMapping}, decl: decl, contents: map[string][]byte{}}
	decl.keep(&add.record, nil, nil)
	if plan.Declared {
		add.record.Entry = plan.IDs[0]
	}
	for _, a := range plan.IDs {
		w := ArtifactWrite{ID: a, AllowMissing: true}
		root, rooted := "", false
		for _, pf := range plan.Files[a] {
			if pf.Folder == decl.bom {
				continue
			}
			b := contents[pf.Folder]
			sum := sha256.Sum256(b)
			h := "sha256:" + hex.EncodeToString(sum[:])
			add.contents[h] = b
			w.Files = append(w.Files, &webapi.SnapshotFile{Path: pf.Rel, Sha256: h, Size: int64(len(b))})
			if !rooted {
				root, rooted = strings.TrimSuffix(strings.TrimSuffix(pf.Folder, pf.Rel), "/"), true
			}
		}
		w.Source = &webapi.ArtifactSource{Mount: mount, Path: strings.Trim(path.Join(folder, root), "/")}
		add.writes = append(add.writes, w)
	}
	// The BOM the design.yaml names is an artifact of its own, so the stored design reads it as the
	// folder does (agni issue 2106). The proposal may not list it, since no reader opens a CSV.
	bw, b, ok, err := decl.bomWrite(func(rel string) ([]byte, error) {
		if b, ok := contents[rel]; ok {
			return b, nil
		}
		u, err := mounts.NewURI(mount, path.Join(folder, rel))
		if err != nil {
			return nil, err
		}
		return files.ReadFile(ctx, u)
	})
	if err != nil {
		return addedDesign{}, fmt.Errorf("%s: %w", path.Join(folder, DesignDescriptorName), err)
	}
	if ok {
		add.contents[bw.Files[0].GetSha256()] = b
		bw.Source = &webapi.ArtifactSource{Mount: mount, Path: path.Join(folder, decl.bom)}
		add.writes = append(add.writes, bw)
	}
	return add, nil
}

// writeUpdated writes an existing design's artifacts from a, and leaves its record as it is. An
// artifact the design holds that a doesn't write stays, except a BOM its design.yaml no longer names.
func (s *DesignService) writeUpdated(ctx context.Context, a addedDesign) error {
	read := func(_ context.Context, h string) ([]byte, bool) {
		b, ok := a.contents[h]
		return b, ok
	}
	if _, err := s.catalog.WriteArtifacts(ctx, StandaloneDesignName(a.id), a.writes, read); err != nil {
		return err
	}
	if a.decl.dropsBom() {
		if _, err := s.dropBom(ctx, StandaloneDesignName(a.id), nil); err != nil {
			return err
		}
	}
	// What the design.yaml declares now replaces what the record kept, as a push does. An intent or
	// flatten_hierarchy it declares none of leaves the stored one, and an entry it names none of reads
	// by type (agni issues 1858, 1864, 1887).
	_, err := s.catalog.UpdateDesign(ctx, StandaloneDesignName(a.id), func(r *DesignRecord) {
		a.decl.keep(r, a.record.Intent, a.record.BomMapping)
		r.Entry = a.record.Entry
	})
	return err
}

// writeAdded makes one design and writes its artifacts. A design it made and could not fill is
// deleted, so a failed add leaves nothing behind.
func (s *DesignService) writeAdded(ctx context.Context, a addedDesign) error {
	name := StandaloneDesignName(a.id)
	d, made, err := s.createStored(ctx, a.id, a.record, a.seriesProject)
	if err != nil {
		return err
	}
	read := func(_ context.Context, h string) ([]byte, bool) {
		b, ok := a.contents[h]
		return b, ok
	}
	if _, err := s.catalog.WriteArtifacts(ctx, name, a.writes, read); err != nil {
		return errors.Join(err, s.unmake(ctx, d, made))
	}
	return nil
}

var idRun = regexp.MustCompile(`[^a-z0-9._-]+`)

// DefaultDesignID is the id AddDesigns gives a proposal the request names no id for. It is the
// proposal's folder name, since two releases of one board sit in two folders under one entry name.
// A folder holding several proposals gives each its design's name. When that still leaves two
// proposals with one id, as two folders that each hold boards of the same names do, each id takes
// its folder's path in front (agni issue 1756).
func DefaultDesignID(p *webapi.ProposedDesign, all []*webapi.ProposedDesign) string {
	id := baseDesignID(p, all)
	clash := slices.ContainsFunc(all, func(o *webapi.ProposedDesign) bool { return o != p && baseDesignID(o, all) == id })
	if folder := strings.Trim(p.GetFolder(), "/"); clash && folder != "" {
		return designIDFrom(strings.ReplaceAll(folder, "/", "-") + "-" + id)
	}
	return id
}

// baseDesignID is the id a proposal takes before any clash: its folder's name, or its design's name
// when its folder holds others too or is the mount's root.
func baseDesignID(p *webapi.ProposedDesign, all []*webapi.ProposedDesign) string {
	folder := strings.Trim(p.GetFolder(), "/")
	shared := slices.ContainsFunc(all, func(o *webapi.ProposedDesign) bool { return o != p && strings.Trim(o.GetFolder(), "/") == folder })
	if folder == "" || shared {
		return designIDFrom(p.GetDesign().GetName())
	}
	return designIDFrom(folder)
}

// designIDFrom turns a name into a design id: its last path segment lowercased, each run of other
// characters as one '-', and trimmed of leading punctuation.
func designIDFrom(name string) string {
	id := idRun.ReplaceAllString(strings.ToLower(path.Base(name)), "-")
	return strings.TrimLeft(id, "-._")
}

// SourcedFrom names the stored designs any of whose artifacts were read from mount at dir or below
// it, sorted, each "designs/{design}" (agni issue 1756). A served mounted project lists these as its
// designs. An empty dir is the mount's root.
func (s *DesignService) SourcedFrom(ctx context.Context, mount, dir string) ([]string, error) {
	designs, _, err := s.catalog.Designs(ctx)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, d := range designs {
		arts, err := s.catalog.Artifacts(ctx, d.GetName())
		if err != nil {
			continue
		}
		if slices.ContainsFunc(arts, func(a *webapi.Artifact) bool {
			src := a.GetSource()
			return src.GetMount() == mount && (dir == "" || src.GetPath() == dir || strings.HasPrefix(src.GetPath(), dir+"/"))
		}) {
			out = append(out, d.GetName())
		}
	}
	slices.Sort(out)
	return out, nil
}

// planSymbols reads the proposal's design.yaml for the project it extends and the symbol folders
// it names (agni issue 1756). Each symbol folder becomes an artifact of type ARTIFACT_TYPE_SYMBOLS,
// named symbols, symbols-2 and so on, with its files copied by hash and its source in the mount, so
// the design reads alone. A datasheets folder is not copied, since a stored design reads datasheet
// facts from the server's datasheet service (agni issue 2523). A folder may sit outside the design's own folder, as a library a sibling
// design keeps does. With noCopy the folders are listed in add.uncopied instead. A proposal with no
// design.yaml has neither.
func (s *DesignService) planSymbols(ctx context.Context, files FileReader, mount string, p *webapi.ProposedDesign, add *addedDesign, noCopy bool) error {
	descriptor, err := mounts.NewURI(mount, path.Join(strings.Trim(p.GetFolder(), "/"), DesignDescriptorName))
	if err != nil {
		return err
	}
	raw, err := files.ReadFile(ctx, descriptor)
	if err != nil {
		return nil
	}
	var d struct {
		Extends string   `yaml:"extends"`
		Symbols []string `yaml:"symbols"`
	}
	if yaml.Unmarshal(raw, &d) != nil {
		return nil
	}
	if d.Extends != "" {
		if add.project, err = descriptor.Resolve(d.Extends); err != nil {
			return fmt.Errorf("%w: %s extends %q: %v", ErrInvalidArgument, descriptor, d.Extends, err)
		}
		add.projectFiles = projectFilesFor(files, add.project)
	}
	taken := map[string]bool{}
	for _, w := range add.writes {
		taken[w.ID] = true
	}
	type tierRef struct{ word, kind, ref string }
	var refs []tierRef
	for _, ref := range d.Symbols {
		refs = append(refs, tierRef{"symbols", "symbol", ref})
	}
	for _, tr := range refs {
		ref := tr.ref
		dir, err := descriptor.Resolve(ref)
		if err != nil {
			return fmt.Errorf("%w: %s names the %s folder %q: %v", ErrInvalidArgument, descriptor, tr.kind, ref, err)
		}
		// no_symbol_copy leaves symbol folders out.
		if noCopy {
			add.uncopied = append(add.uncopied, dir.String())
			continue
		}
		var listed []mounts.URI
		if pf := projectFilesFor(files, dir); pf != nil {
			listed, err = pf.Walk(ctx, dir)
		} else {
			listed, err = s.walk(ctx, dir)
		}
		if err != nil {
			return fmt.Errorf("%s names the %s folder %s: %w", descriptor, tr.kind, dir, err)
		}
		id := tr.word
		for i := 2; taken[id]; i++ {
			id = fmt.Sprintf("%s-%d", tr.word, i)
		}
		taken[id] = true
		w := ArtifactWrite{ID: id, AllowMissing: true, Source: &webapi.ArtifactSource{Mount: dir.Mount, Path: dir.Path}}
		for _, f := range listed {
			b, err := files.ReadFile(ctx, f)
			if err != nil {
				return ClassifyLoadErr(err)
			}
			sum := sha256.Sum256(b)
			h := "sha256:" + hex.EncodeToString(sum[:])
			add.contents[h] = b
			w.Files = append(w.Files, &webapi.SnapshotFile{Path: strings.TrimPrefix(f.Path, dir.Path+"/"), Sha256: h, Size: int64(len(b))})
		}
		if len(w.Files) == 0 {
			continue
		}
		add.writes = append(add.writes, w)
	}
	return nil
}

// walk lists every file under dir in its mount, through the proposer's ListDir.
func (s *DesignService) walk(ctx context.Context, dir mounts.URI) ([]mounts.URI, error) {
	resp, err := s.proposer.ListDir(ctx, &webapi.ListDirRequest{Uri: dir.String()})
	if err != nil {
		return nil, err
	}
	var out []mounts.URI
	for _, e := range resp.GetEntries() {
		u, err := dir.Join(e.GetName())
		if err != nil {
			return nil, err
		}
		if !e.GetIsDir() {
			out = append(out, u)
			continue
		}
		sub, err := s.walk(ctx, u)
		if err != nil {
			return nil, err
		}
		out = append(out, sub...)
	}
	return out, nil
}
