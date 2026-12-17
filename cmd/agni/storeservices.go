package main

import (
	"context"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/panyam/goapplib/storage/blobs"
	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
)

// sweepGrace is how old an unnamed blob or view must be before a sweep removes it. It spares a file
// a client uploaded a moment ago and has not yet named in a write.
const sweepGrace = time.Hour

// sweepInterval is how often a running server sweeps --uploads (agni issue 1742). A test shortens it.
var sweepInterval = time.Hour

// seriesMoveTTL is how long one server holds the lease to move designs into series. A move writes
// a few records a design, so it ends well inside it.
const seriesMoveTTL = 10 * time.Minute

// moveIntoSeries moves the designs a store kept before series into series (agni issue 2435). One
// of the servers sharing the store does it, under a lease. The others serve meanwhile, and a design
// not yet moved still reads, under its old series label.
func moveIntoSeries(ctx context.Context, st *storeurl.Store, store service.DesignStore, series service.SeriesRecords, projectRecs *projects.DirProjects, log *serveLog) error {
	leases, err := storeRecords(st, storeLeasesDir)
	if err != nil {
		return err
	}
	lease := records.NewLease(leases, "series-move", records.Holder(), seriesMoveTTL)
	held, err := lease.Hold(ctx)
	if err != nil || !held {
		return err
	}
	defer func() { _ = lease.Release(context.WithoutCancel(ctx)) }()
	listed, err := projectRecs.ListedDesigns(ctx)
	if err != nil {
		return err
	}
	m, err := service.MoveIntoSeries(ctx, store, series, projectRecs, listed)
	if err != nil {
		return fmt.Errorf("moving designs into series: %w", err)
	}
	if m.Moved > 0 {
		log.Printf("note: moved %d stored designs into series, making %d (agni issue 2435)", m.Moved, len(m.Made))
	}
	for _, d := range m.Unsure {
		log.Printf("note: several projects list %s, so its series went into %s; move it with UpdateSeries", d, service.GlobalProject)
	}
	return nil
}

// storeServices builds the project and design services `agni serve` answers with, and the keepers of
// its rule sets and packs (agni issues 1694, 1704, 1732, 1736, 1739, 2451). Its designs are the records it keeps: with --store, the designs and
// projects its callers create or add from a mounted folder, as records in st. With --uploads it keeps their
// files too, by hash under uploadsDir, and serves each design's view as the mount "uploads". Uploaded
// blobs go to the same folder, so they outlive a restart, and a sweep at startup and every hour
// after removes what nothing names. The sweep stops when ctx ends. With --store it keeps rule sets and packs too, and their files go to --uploads beside the designs'. It converts the libraries an older server kept at start (agni issue 2692).
// With --store and checks, it keeps each design's reports, each run by checks. spawn starts each
// goroutine it leaves running, so the caller can wait for them once ctx ends (agni issue 1869).
func storeServices(ctx context.Context, spawn func(func()), ms *mountset.Table, st *storeurl.Store, uploadsDir string, upBlobs blobs.Linker, projectStore service.ProjectStore, resolver *service.ProjectResolver, checks *service.CheckService, guard *service.AccessGuard, log *serveLog) (*service.ProjectService, *service.DesignService, *keepers, error) {
	projectSvc := service.NewProjectService(projectStore)
	var store service.DesignStore
	var libStore, setStore, packStore, moduleStore, lexiconStore, bomStore, partListStore service.KeptStore
	var reportStore service.ReportStore
	var seriesRecs service.SeriesRecords
	var writes *packWrites
	if st != nil {
		writes = newPackWrites()
		recs := map[string]records.Store{}
		for _, name := range []string{storeDesignsDir, storeProjectsDir, storeSeriesDir, storeLibrariesDir, storeRuleSetsDir, storeSymbolPacksDir, storeModulesDir, storeLexiconsDir, storeBomMappingsDir, storePartListsDir, storeReportsDir, storeSnapshotsDir} {
			r, err := storeRecords(st, name)
			if err != nil {
				return nil, nil, nil, err
			}
			// A write to these changes what a design reads under (agni issue 2476).
			if name == storeProjectsDir || name == storeSeriesDir || name == storeRuleSetsDir {
				r = writes.hearing(r)
			}
			recs[name] = r
		}
		var bd *projects.BlobDir
		if upBlobs != nil {
			bd = projects.NewBlobDirOver(upBlobs)
		}
		dirStore, err := projects.NewStoreOver(recs[storeDesignsDir], uploadsDir, uploadsMount, bd)
		if err != nil {
			return nil, nil, nil, err
		}
		projectRecs := projects.NewProjects(recs[storeProjectsDir])
		libs := projects.NewDirKept(recs[storeLibrariesDir], dirStore.Blobs(), projects.ViewsRoot(uploadsDir), uploadsMount, "libraries/", "@libraries")
		sets := projects.NewDirKept(recs[storeRuleSetsDir], dirStore.Blobs(), projects.ViewsRoot(uploadsDir), uploadsMount, "rulesets/", "@rulesets")
		symbolPacks := projects.NewDirKept(recs[storeSymbolPacksDir], dirStore.Blobs(), projects.ViewsRoot(uploadsDir), uploadsMount, "symbolPacks/", "@symbolpacks")
		modules := projects.NewDirKept(recs[storeModulesDir], dirStore.Blobs(), projects.ViewsRoot(uploadsDir), uploadsMount, "modules/", "@modules")
		// Lexicons, BOM mappings and part lists keep no files of their own (agni issue 2677).
		lexicons := projects.NewDirKept(recs[storeLexiconsDir], dirStore.Blobs(), projects.ViewsRoot(uploadsDir), uploadsMount, "lexicons/", "@lexicons")
		bomMappings := projects.NewDirKept(recs[storeBomMappingsDir], dirStore.Blobs(), projects.ViewsRoot(uploadsDir), uploadsMount, "bomMappings/", "@bommappings")
		partLists := projects.NewDirKept(recs[storePartListsDir], dirStore.Blobs(), projects.ViewsRoot(uploadsDir), uploadsMount, "partLists/", "@partlists")
		reports := projects.NewReports(recs[storeReportsDir])
		// A view the uploads folder lacks, as after a bucket --uploads lost its local copy, is built
		// again from the blobs (agni issue 1730).
		for name, rebuild := range map[string]func(context.Context) (int, error){"design": dirStore.RebuildViews, "library": libs.RebuildViews, "rule set": sets.RebuildViews, "symbol pack": symbolPacks.RebuildViews, "module": modules.RebuildViews} {
			n, err := rebuild(ctx)
			if err != nil {
				return nil, nil, nil, err
			}
			if n > 0 {
				log.Printf("note: rebuilt %d %s views from the blobs in --uploads", n, name)
			}
		}
		snapshots := &osSnapshotStore{recs: recs[storeSnapshotsDir]}
		// A revision a report ran on stays while the report does, so the report keeps naming files the
		// server holds (agni issue 1774).
		dirStore.WithRevisionPins(func(ctx context.Context, id string) (map[string]bool, error) {
			kept, err := reports.Reports(ctx, id)
			if err != nil {
				return nil, err
			}
			pinned := map[string]bool{}
			for _, r := range kept {
				if r.GetRevision() != "" {
					pinned[r.GetRevision()] = true
				}
			}
			return pinned, nil
		})
		store, libStore, setStore, reportStore = dirStore, libs, sets, reports
		packStore, moduleStore = symbolPacks, modules
		lexiconStore, bomStore, partListStore = lexicons, bomMappings, partLists
		// A Datastore store can strand a large record's parts when a server dies mid-write, and sweeps
		// them as the uploads are swept (agni issue 1823).
		if sw, ok := st.Records.(records.Sweeper); ok {
			spawn(func() { sweepRecords(ctx, sw, log) })
		}
		seriesRecs = projects.NewSeries(recs[storeSeriesDir])
		// A mounted folder's project applies the rule sets linked from that folder (agni issue 2599).
		projectSvc.WithRecords(projectRecs).WithSeries(seriesRecs).WithFolderRuleSets(sets.Records)
		// Designs stored before series move into series once (agni issue 2435).
		if err := moveIntoSeries(ctx, st, dirStore, seriesRecs, projectRecs, log); err != nil {
			return nil, nil, nil, err
		}
		if blobs := dirStore.Blobs(); blobs != nil && resolver != nil {
			resolver.Blobs = blobs
			// A pushed datasheet's PDF is named by its blob references (agni issue 2577).
			refs, err := blobRefsIn(st)
			if err != nil {
				return nil, nil, nil, err
			}
			// The sweep runs at startup and then every sweepInterval while the server runs, so a
			// server up for weeks doesn't keep every replaced artifact's files (agni issue 1742).
			sweep := func() error {
				if err := sweepUploads(ms, dirStore, []*projects.DirKept{libs, sets, symbolPacks, modules}, snapshots, refs, log); err != nil {
					return err
				}
				return trimUploads(ctx, dirStore, st.UploadsCacheMax, log)
			}
			if err := sweep(); err != nil {
				return nil, nil, nil, err
			}
			spawn(func() {
				tick := time.NewTicker(sweepInterval)
				defer tick.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-tick.C:
						if err := sweep(); err != nil {
							log.Printf("note: %v", err)
						}
					}
				}
			})
		}
	}
	// The designs are the store's records alone. A folder in a mount becomes a design only when a
	// person adds it (AddDesigns), so its design.yaml makes none (agni issue 1736).
	catalog := service.NewDesignCatalog(store)
	// A link records the private source it read with or without --auth (agni issue 1778).
	if ms != nil {
		catalog.WithSources(ms)
	}
	catalog.WithGuard(guard)
	if resolver != nil {
		// A snapshot may name its design, designs/{d}, and Ingest looks it up here (agni issue 1695).
		resolver.Designs = catalog
	}
	// A linked rule set or pack read from a private source opens only for who can read it (agni
	// issue 1801).
	kept := &keepers{
		libraries: service.NewLibraryKeeper(libStore, resolver.Blob).WithImporter(notingImporter(log)).WithGuard(guard),
		ruleSets:  service.NewRuleSetKeeper(setStore, resolver.Blob).WithImporter(notingImporter(log)).WithGuard(guard),
		// Symbol packs and modules are kept beside them (agni issue 2644).
		symbolPacks: service.NewSymbolPackKeeper(packStore, resolver.Blob).WithGuard(guard),
		modules:     service.NewModuleKeeper(moduleStore, resolver.Blob).WithGuard(guard),
		// Lexicons, BOM mappings and part lists too (agni issue 2677).
		lexicons:    service.NewLexiconKeeper(lexiconStore, resolver.Blob).WithGuard(guard),
		bomMappings: service.NewBomMappingKeeper(bomStore, resolver.Blob).WithGuard(guard),
		partLists:   service.NewPartListKeeper(partListStore, resolver.Blob).WithGuard(guard),
		writes:      writes,
	}
	if resolver != nil {
		// A snapshot reads under its design's read config and the rule sets it names (agni issue 2451).
		resolver.Packs = kept.lookup()
	}
	designSvc := service.NewDesignService(catalog, resolver.Blob).WithProjects(projectSvc)
	projectSvc.WithDesigns(designSvc)
	if resolver != nil {
		// A snapshot naming a design reads under its read config and its project's rule sets first
		// (agni issues 2433, 2451).
		resolver.AttachedPacks = designSvc.AttachedPacks
	}
	if seriesRecs != nil {
		designSvc.WithSeries(seriesRecs)
	}
	if libStore != nil {
		// A library kept every kind a read changes the model with in one record. Each kind is a
		// resource of its own now, so the server converts what it still keeps as libraries and points
		// each design and project at the new records (agni issue 2692).
		n, err := service.ConvertLibraries(ctx, service.LibraryConversion{
			Libraries: libStore, Blobs: resolver.Blob,
			Lexicons: kept.lexicons, BomMappings: kept.bomMappings, PartLists: kept.partLists, SymbolPacks: kept.symbolPacks, Modules: kept.modules,
			Designs: designSvc, Projects: projectSvc,
			Log: log.Printf, ReadLib: readLib,
		})
		if err != nil {
			return nil, nil, nil, fmt.Errorf("converting the stored libraries: %w", err)
		}
		if n > 0 {
			log.Printf("note: converted %d stored libraries into lexicons, BOM mappings, part lists, symbol packs and modules", n)
		}
	}
	if lexiconStore != nil {
		// The built-in vocabulary is lexicons/default (agni issue 2679).
		made, err := service.EnsureDefaultLexicon(ctx, kept.lexicons)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("making %s: %w", service.DefaultLexicon, err)
		}
		if made {
			log.Printf("note: made %s from the built-in vocabulary", service.DefaultLexicon)
		}
		// Every read layers lexicons/default last, after the conversion has pointed each design and
		// project at what its libraries became (agni issue 2679).
		designSvc.WithDefaultReadConfig(service.DefaultReadConfig())
	}
	if reportStore != nil && checks != nil {
		// A report runs a check under rule sets and keeps it under its design (agni issue 1704).
		designSvc.WithReports(reportStore, checks, kept.lookup())
		// A frozen revision pins the records its ship report read, and its rule sets when asked (agni
		// issue 2434).
		designSvc.WithShipping(kept.lookup(), kept.ruleSets)
	}
	// AddDesigns proposes a mounted folder's designs and reads their files (agni issue 1736).
	designSvc.WithMountFiles(service.NewWorkspaceService(osWorkspace(ms)).WithDesignFiles(resolver, osFiles(ms)), osFiles(ms))
	if st != nil && resolver != nil && resolver.Blobs != nil {
		// An added design's project keeps its sections as the records the design reads under, and a
		// rule set its project checks under, as `agni designs push` keeps them (agni issues 1756,
		// 2451, 2692).
		designSvc.WithProjectPacks(projectPacker(ms, kept, kept.sections(resolver.Blob, log.Printf), resolver.Blobs))
	}
	return projectSvc, designSvc, kept, nil
}

// sweepRecords sweeps a store's stranded records now and every sweepInterval until ctx ends.
func sweepRecords(ctx context.Context, sw records.Sweeper, log *serveLog) {
	sweep := func() {
		if n, err := sw.Sweep(ctx, sweepGrace); err != nil {
			log.Printf("note: sweeping --store: %v", err)
		} else if n > 0 {
			log.Printf("note: swept %d stranded parts of large records from --store", n)
		}
	}
	sweep()
	tick := time.NewTicker(sweepInterval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			sweep()
		}
	}
}

// partsGrace is how long a part no manifest names stays in the parts store. A part a read made for a
// design in a mounted folder is named by no manifest, so it goes after this and the next read that
// needs it makes it again.
const partsGrace = 24 * time.Hour

// sweepParts sweeps the parts store now and every sweepInterval until ctx ends, keeping what
// referrer names (agni issue 2240).
func sweepParts(ctx context.Context, parts blobs.Store, referrers []blobs.Referrer, log *serveLog) {
	sweep := func() {
		if n, err := parts.Sweep(ctx, partsGrace, referrers...); err != nil {
			log.Printf("note: sweeping the parts store: %v", err)
		} else if n > 0 {
			log.Printf("note: swept %d parts no design's manifest or blob reference names", n)
		}
	}
	sweep()
	tick := time.NewTicker(sweepInterval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			sweep()
		}
	}
}

// sweepKeySnapshots removes the board-key records whose stored design is gone, at start and then
// every sweepInterval until ctx ends, and notes each sweep that removed any (agni issue 2395).
func sweepKeySnapshots(ctx context.Context, snaps service.SnapshotStore, stored func(context.Context, string) (bool, error), log *serveLog) {
	sweep := func() {
		if n, err := service.SweepKeySnapshots(ctx, snaps, stored); err != nil {
			log.Printf("note: sweeping the board-key snapshots: %v", err)
		} else if n > 0 {
			log.Printf("note: swept %d board-key snapshots whose design is gone", n)
		}
	}
	sweep()
	tick := time.NewTicker(sweepInterval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			sweep()
		}
	}
}

// storeRecords is the records of one kind under --store, under the folder name. A file:// store
// makes that folder now, so a path there that is no folder fails at startup. A sqlite store keeps
// them as rows under the name.
func storeRecords(store *storeurl.Store, name string) (records.Store, error) {
	if store.Dir == "" {
		return store.Sub(name), nil
	}
	d, err := records.NewDir(filepath.Join(store.Dir, name))
	if err != nil {
		return nil, fmt.Errorf("--store: %w", err)
	}
	return d, nil
}

// sweepUploads removes the design views, pack views and blobs in --uploads that nothing names and
// that are older than sweepGrace. A blob is named by a design's record, a stored snapshot, a pack,
// or a runtime mount's snapshot manifest through the mounts registry. It logs what it removed.
func sweepUploads(ms *mountset.Table, dirStore *projects.DirStore, kept []*projects.DirKept, snapshots *osSnapshotStore, refs *service.BlobRefStore, log *serveLog) error {
	ctx := context.Background()
	keep, err := snapshots.Hashes(ctx)
	if err != nil {
		return fmt.Errorf("sweeping --uploads: %w", err)
	}
	for _, k := range kept {
		hashes, err := k.Hashes(ctx)
		if err != nil {
			return fmt.Errorf("sweeping --uploads: %w", err)
		}
		maps.Copy(keep, hashes)
	}
	more := uploadsReferrers(ms, refs)
	packViews := 0
	for _, k := range kept {
		n, err := k.Sweep(ctx, sweepGrace)
		if err != nil {
			return fmt.Errorf("sweeping --uploads: %w", err)
		}
		packViews += n
	}
	views, removed, err := dirStore.Sweep(keep, sweepGrace, more...)
	if err != nil {
		return fmt.Errorf("sweeping --uploads: %w", err)
	}
	if views+packViews+removed > 0 {
		log.Printf("note: swept %d old design views, %d old pack and rule set views and %d files nothing names from --uploads", views, packViews, removed)
	}
	return nil
}

// uploadsReferrers name the blobs in --uploads that the design views do not: a runtime mount's
// snapshot, and what any owner's blob references name, such as a pushed datasheet's PDF (agni issue
// 2577).
func uploadsReferrers(ms *mountset.Table, refs *service.BlobRefStore) []blobs.Referrer {
	var more []blobs.Referrer
	if ms != nil && ms.Blobs() != nil {
		// A runtime mount's snapshot is files in the blobs too (agni issues 1735, 1759).
		more = append(more, ms.Registry().BlobRefs(ms.Blobs()))
	}
	if refs != nil {
		more = append(more, refs.UploadsReferrer())
	}
	return more
}

// partsReferrers name the parts a sweep of the parts store keeps: those each design's manifest
// names, and those any owner's blob references name, such as a pushed datasheet's pages (agni issue
// 2577). refs is nil for a server with no --store.
func partsReferrers(manifests service.ManifestStore, designs func(context.Context) ([]string, error), parts blobs.Store, refs *service.BlobRefStore) []blobs.Referrer {
	out := []blobs.Referrer{service.PartsReferrer(manifests, designs, parts)}
	if refs != nil {
		out = append(out, refs.PartsReferrer())
	}
	return out
}

// blobRefsIn is the blob references kept in st, under service.BlobRefsKind.
func blobRefsIn(st *storeurl.Store) (*service.BlobRefStore, error) {
	if st == nil {
		return nil, nil
	}
	recs, err := storeRecords(st, service.BlobRefsKind)
	if err != nil {
		return nil, err
	}
	return service.BlobRefsIn(storeurl.ServiceRecords{Store: recs}), nil
}

// trimmer is a blob store whose local copies can be trimmed, as goapplib's blobs.Cached in front of a
// bucket --uploads is.
type trimmer interface {
	Trim(ctx context.Context, maxBytes int64) (removed int, held int64, err error)
}

// viewIdle is how long a design's view goes unread before a trim may drop it, so a view someone has
// open is never pulled from under them.
const viewIdle = time.Hour

// trimUploads keeps --cache-uploads-dir's copies under max bytes (agni issue 2305). It trims the copies
// read longest ago, and when the views still link too many, drops the views of designs no one read
// in viewIdle and trims again. The bucket holds every file, so a read brings back whatever went.
// max 0, or a store whose copies can't be trimmed, trims nothing.
func trimUploads(ctx context.Context, dirStore *projects.DirStore, max int64, log *serveLog) error {
	if max <= 0 || dirStore.Blobs() == nil {
		return nil
	}
	t, ok := dirStore.Blobs().Store().(trimmer)
	if !ok {
		return nil
	}
	removed, held, err := t.Trim(ctx, max)
	if err != nil {
		return fmt.Errorf("trimming --cache-uploads-dir: %w", err)
	}
	views := 0
	if held > max {
		if views, err = dirStore.DropViewsReadBefore(time.Now().Add(-viewIdle)); err != nil {
			return fmt.Errorf("trimming --cache-uploads-dir: %w", err)
		}
		n := 0
		if n, held, err = t.Trim(ctx, max); err != nil {
			return fmt.Errorf("trimming --cache-uploads-dir: %w", err)
		}
		removed += n
	}
	if removed+views > 0 {
		log.Printf("note: trimmed --cache-uploads-dir to %d bytes of %d: %d copies and %d unread design views", held, max, removed, views)
	}
	if held > max {
		log.Printf("warning: --cache-uploads-dir holds %d bytes, past its %d, since views read within %s link the rest", held, max, viewIdle)
	}
	return nil
}

// projectPacker keeps a mounted project.yaml's sections as the records a read config names, and its
// checking sections as a rule set, as `agni designs push` keeps the project a folder's design.yaml
// extends (agni issues 1756, 2451, 2692). It reads the project through its host path, or through
// live, puts the files' contents in the uploads, keeps the sections through conv, and imports the
// rule set when the server lacks it with the same hash.
func projectPacker(ms *mountset.Table, kept *keepers, conv service.LibraryConversion, blobs service.UploadStore) service.ProjectPacker {
	return func(ctx context.Context, project mounts.URI, live service.ProjectFiles) (service.ProjectPack, error) {
		var p localProject
		var err error
		if live != nil {
			p, err = sourceProject(ctx, project, live)
		} else {
			host, rerr := ms.Resolve(project)
			if rerr != nil {
				return service.ProjectPack{}, rerr
			}
			if p, err = readLocalProject(host); err != nil {
				err = fmt.Errorf("%w: %v", service.ErrInvalidArgument, err)
			}
		}
		if err != nil {
			return service.ProjectPack{}, err
		}
		lib, set, err := service.ProjectParts(p.id, p.record)
		if err != nil {
			return service.ProjectPack{}, err
		}
		have, herr := kept.ruleSets.Kept(ctx, set.GetName())
		setKept := herr == nil && have.GetHash() == service.KeptHash(set)
		if len(lib.GetFiles()) > 0 || !setKept {
			for _, b := range p.files.byHash {
				if _, err := blobs.Put(b); err != nil {
					return service.ProjectPack{}, err
				}
			}
		}
		read, mods, err := service.KeepProjectSections(ctx, conv, lib)
		if err != nil {
			return service.ProjectPack{}, err
		}
		if !setKept {
			if _, err := kept.ruleSets.ImportFiles(ctx, p.id, p.title, p.files.files); err != nil {
				return service.ProjectPack{}, err
			}
		}
		return service.ProjectPack{ReadConfig: read, Modules: mods, RuleSet: set.GetName(), ID: p.id, Title: orDefault(p.title, p.id)}, nil
	}
}

// sourceProject is readLocalProject over the project folder files reads, which is the source as it
// is now rather than the mount's own view (agni issue 2293). project is the project.yaml's URI.
func sourceProject(ctx context.Context, project mounts.URI, files service.ProjectFiles) (localProject, error) {
	dir := project
	dir.Path = path.Dir(project.Path)
	if dir.Path == "." {
		dir.Path = ""
	}
	listed, err := files.Walk(ctx, dir)
	if err != nil {
		return localProject{}, err
	}
	rels := make([]string, 0, len(listed))
	for _, u := range listed {
		rels = append(rels, strings.TrimPrefix(strings.TrimPrefix(u.Path, dir.Path), "/"))
	}
	read := func(rel string) ([]byte, error) {
		u := dir
		u.Path = path.Join(dir.Path, rel)
		return files.ReadFile(ctx, u)
	}
	declared, rec, kept, err := projects.KeptFromFiles(rels, read)
	if err != nil {
		return localProject{}, fmt.Errorf("%w: %s: %v", service.ErrInvalidArgument, project, err)
	}
	var set fileSet
	for _, rel := range append([]string{projects.ProjectDescriptor}, kept...) {
		b, err := read(rel)
		if err != nil {
			return localProject{}, err
		}
		set.addBytes(rel, b)
	}
	rec.Files = set.files[1:]
	return localProject{id: declared, title: rec.GetTitle(), record: rec, files: set, descriptor: project.String()}, nil
}

// expireOperations removes the operations past service.OperationRetention as the server starts and
// each sweepInterval after (agni issue 2318).
func expireOperations(ctx context.Context, ops service.OperationStore, log *serveLog) {
	expire := func() {
		if n, err := service.ExpireOperations(ctx, ops, time.Now(), service.OperationRetention); err != nil {
			log.Printf("note: expiring operations: %v", err)
		} else if n > 0 {
			log.Printf("note: expired %d operations finished more than a week ago", n)
		}
	}
	expire()
	tick := time.NewTicker(sweepInterval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			expire()
		}
	}
}
