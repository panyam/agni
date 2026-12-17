package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"github.com/panyam/agni"
	"github.com/panyam/agni/fshost"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/internal/records/sqlrecords"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
	_ "github.com/panyam/agni/stdlib/relations"     // the fact base every datalog rule reads
	_ "github.com/panyam/agni/stdlib/rules/builtin" // the built-in rule catalog a report runs
)

// tour holds the services a server answers designs, projects, lexicons and rule sets with, over a store in a
// temporary folder and the bundled demo project mounted read-only. uploaded is the server's upload
// store, the contents a client sent with UploadBlobs, by hash.
type tour struct {
	designs  *service.DesignService
	projects *service.ProjectService
	// lexicons and ruleSets keep two kinds of record a project folder makes (agni issues 2451, 2677).
	lexicons *service.KeptService
	ruleSets *service.KeptService
	// lexicon answers LexiconService, and drafts holds a lexicon's change until it is committed.
	lexicon  *service.LexiconService
	drafts   *service.PackDraftService
	checks   *service.CheckService
	uploaded map[string][]byte
	root     string
	// kept is the store's own blob folder, which a mount's reader fills when a link reads a file.
	kept *projects.BlobDir
}

// newTour builds the services the way `agni serve --store file://<root> --uploads` does
// (cmd/agni/storeservices.go), keeping each record as a file under root.
func newTour(root, mounted string) (*tour, error) {
	recs, err := records.NewDir(root)
	if err != nil {
		return nil, err
	}
	return newTourOver(recs, root, mounted)
}

// newTourOver builds the services over recs, a folder or a sqlite database, with the uploads under
// root (agni issue 1733). Each kind of record sits under a folder of its own name, as in --store.
func newTourOver(recs records.Store, root, mounted string) (*tour, error) {
	store, err := projects.NewStore(records.Sub(recs, "designs"), filepath.Join(root, "uploads"), "uploads")
	if err != nil {
		return nil, err
	}
	kept := projects.NewProjects(records.Sub(recs, "projects"))
	tree := projects.Tree{Mount: "fixtures", FS: os.DirFS(mounted)}
	t := &tour{uploaded: map[string][]byte{}, root: root, kept: store.Blobs()}
	// Each design is a revision in a series, kept beside the projects (agni issue 2429).
	series := projects.NewSeries(records.Sub(recs, "series"))
	t.projects = service.NewProjectService(projects.NewFSStore(tree)).WithRecords(kept).WithSeries(series)
	catalog := service.NewDesignCatalog(store, projects.NewMountedDesigns(tree))
	t.designs = service.NewDesignService(catalog, t.blob).WithProjects(t.projects).WithSeries(series)
	views := projects.ViewsRoot(filepath.Join(root, "uploads"))
	t.lexicons = service.NewLexiconKeeper(projects.NewDirKept(records.Sub(recs, "lexicons"), store.Blobs(), views, "uploads", "lexicons/", "@lexicons"), t.blob)
	t.ruleSets = service.NewRuleSetKeeper(projects.NewDirKept(records.Sub(recs, "rulesets"), store.Blobs(), views, "uploads", "rulesets/", "@rulesets"), t.blob)
	t.drafts = service.NewPackDraftService(nil, service.NewRuleSetService(t.ruleSets))
	t.lexicon = service.NewLexiconService(nil).WithStore(t.lexicons, t.drafts)
	// A report runs a check, so the tour serves the uploads mount through fshost, the way the lexicon
	// example serves a folder, and checks a stored design by name under its read config (agni issues
	// 1704, 2678).
	reports := projects.NewReports(records.Sub(recs, "reports"))
	eng, err := agni.New()
	if err != nil {
		return nil, err
	}
	up := fshost.Mount{Name: "uploads", FS: os.DirFS(projects.ViewsRoot(filepath.Join(root, "uploads")))}
	host := fshost.New(up)
	resolver := &service.ProjectResolver{
		Store:   projects.NewFSStore(projects.Tree{Mount: up.Name, FS: up.FS}),
		Config:  &fshost.ConfigResolver{Mounts: []fshost.Mount{up}},
		Designs: catalog,
		Packs:   service.Keepers{t.lexicons, t.ruleSets},
	}
	t.checks = service.NewCheckService(host, eng.Catalog(), nil, "", host, resolver)
	t.designs.WithReports(reports, t.checks, service.Keepers{t.lexicons, t.ruleSets})
	return t, nil
}

func (t *tour) blob(_ context.Context, h string) ([]byte, bool) {
	if b, ok := t.uploaded[h]; ok {
		return b, true
	}
	// A linked rule set's files were read into the store's blobs by the mount's reader, as agni serve's
	// uploads folder holds them.
	return t.kept.Get(h)
}

// manifest is what a client sends first, each file's path, hash and size, and the contents by hash
// for when the server asks for them.
func manifest(files map[string][]byte) ([]*webapi.SnapshotFile, map[string][]byte) {
	var out []*webapi.SnapshotFile
	contents := map[string][]byte{}
	for p, b := range files {
		sum := sha256.Sum256(b)
		h := "sha256:" + hex.EncodeToString(sum[:])
		out = append(out, &webapi.SnapshotFile{Path: p, Sha256: h, Size: int64(len(b))})
		contents[h] = b
	}
	return out, contents
}

// mixerSeries holds the mixer's revisions. The tour gives it the id mixer, as a client may.
const mixerSeries = "series/mixer"

// keep creates a design and puts its netlist artifact the way a client does: it sends the artifact's
// manifest, sends the contents the server says it lacks, and asks again. It returns how many contents
// were asked for.
func (t *tour) keep(ctx context.Context, id, title, netlist string) (*webapi.Design, int, error) {
	b, err := os.ReadFile(netlist) // #nosec G304 -- a bundled fixture the example names
	if err != nil {
		return nil, 0, err
	}
	if _, err := t.projects.GetSeries(ctx, &webapi.GetSeriesRequest{Name: mixerSeries}); errors.Is(err, service.ErrNotFound) {
		if _, err := t.projects.CreateSeries(ctx, &webapi.CreateSeriesRequest{SeriesId: "mixer", Series: &webapi.Series{Title: "Mixer"}}); err != nil {
			return nil, 0, err
		}
	} else if err != nil {
		return nil, 0, err
	}
	if _, err := t.designs.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: id, Design: &webapi.Design{Title: title, Series: mixerSeries}}); err != nil {
		return nil, 0, err
	}
	files, contents := manifest(map[string][]byte{filepath.Base(netlist): b})
	req := &webapi.UpdateArtifactRequest{Artifact: &webapi.Artifact{Name: service.ArtifactName(id, "netlist"), Files: files}, AllowMissing: true}
	asked := 0
	_, err = t.designs.UpdateArtifact(ctx, req)
	var bm *service.BlobsMissingError
	if errors.As(err, &bm) {
		for _, h := range bm.Hashes {
			t.uploaded[h] = contents[h]
		}
		asked = len(bm.Hashes)
		_, err = t.designs.UpdateArtifact(ctx, req)
	}
	if err != nil {
		return nil, asked, err
	}
	d, err := t.designs.GetDesign(ctx, &webapi.GetDesignRequest{Name: service.StandaloneDesignName(id)})
	return d, asked, err
}

// houseNames is the house's lexicon: the house names a rail by its voltage after an underscore.
func houseNames(pattern string) *configpb.NamingLexicon {
	return &configpb.NamingLexicon{Net: &configpb.NetNameVocab{Rail: &configpb.VocabPatterns{Patterns: []string{pattern}}}}
}

// keepLexicon keeps the house's names as lexicons/house, then changes its rail pattern in a draft and
// commits it, and returns the lexicon before and after (agni issues 1704, 2677).
func (t *tour) keepLexicon(ctx context.Context) (before, after *webapi.Lexicon, err error) {
	if before, err = t.lexicon.CreateLexicon(ctx, &webapi.CreateLexiconRequest{LexiconId: "house", Lexicon: &webapi.Lexicon{Title: "House names", Lexicon: houseNames("_[0-9]+V[0-9]$")}}); err != nil {
		return nil, nil, err
	}
	const draft = "lexicons/house/drafts/rails"
	if _, err := t.lexicon.UpdateLexicon(ctx, &webapi.UpdateLexiconRequest{Lexicon: &webapi.Lexicon{Name: "lexicons/house", Lexicon: houseNames("^(VCC|VDD)_")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"lexicon.net"}}, Draft: draft}); err != nil {
		return nil, nil, err
	}
	if _, err := t.drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: draft}); err != nil {
		return nil, nil, err
	}
	after, err = t.lexicon.GetLexicon(ctx, &webapi.GetLexiconRequest{Name: "lexicons/house"})
	return before, after, err
}

// report reads mixer-rev-b under lexicons/house, checks it and keeps the run, then replaces its
// netlist with rev A's and reads the report again (agni issues 1704, 2678). It returns the report as
// kept and as read after.
func (t *tour) report(ctx context.Context) (kept, after *webapi.Report, err error) {
	in := &webapi.Design{Name: "designs/mixer-rev-b", ReadConfig: &webapi.ReadConfig{Lexicon: "lexicons/house"}}
	if _, err := t.designs.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: in, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"read_config"}}}); err != nil {
		return nil, nil, err
	}
	kept, err = t.designs.CreateReport(ctx, &webapi.CreateReportRequest{Parent: "designs/mixer-rev-b"})
	if err != nil {
		return nil, nil, err
	}
	b, err := os.ReadFile("../common/boards/rev-a.edn")
	if err != nil {
		return nil, nil, err
	}
	files, contents := manifest(map[string][]byte{"rev-b.edn": b})
	for h, c := range contents {
		t.uploaded[h] = c
	}
	if _, err := t.designs.UpdateArtifact(ctx, &webapi.UpdateArtifactRequest{Artifact: &webapi.Artifact{Name: service.ArtifactName("mixer-rev-b", "netlist"), Files: files}}); err != nil {
		return nil, nil, err
	}
	after, err = t.designs.GetReport(ctx, &webapi.GetReportRequest{Name: kept.GetName()})
	return kept, after, err
}

// follow links a design's netlist to a folder the server mounts, and lets a poll find each change to
// the folder (agni issue 1726). The first change syncs the design. Then the design is set to mark,
// and the next change only notes that the folder moved. It returns the netlist's source as linked,
// and after each change.
func (t *tour) follow(ctx context.Context) (linked, synced, marked *webapi.ArtifactSource, err error) {
	lab := filepath.Join(t.root, "lab")
	if err := os.MkdirAll(lab, 0o750); err != nil {
		return nil, nil, nil, err
	}
	sheet := filepath.Join(lab, "mixer.edn")
	// put writes one revision's netlist into the folder, and moves its time on, since a folder's
	// version is its files' times and a filesystem may round them to the second.
	step := 0
	put := func(rev string) error {
		b, err := os.ReadFile("../common/boards/" + rev + ".edn")
		if err != nil {
			return err
		}
		if err := os.WriteFile(sheet, b, 0o600); err != nil {
			return err
		}
		step++
		when := time.Now().Add(time.Duration(step) * 2 * time.Second)
		return os.Chtimes(sheet, when, when)
	}
	if err := put("rev-a"); err != nil {
		return nil, nil, nil, err
	}
	// The table reads the folder as agni serve reads a --mount, into the same uploads the store keeps.
	table, err := mountset.Open(mountset.Config{Fixed: []mounts.Mount{mountset.Folder("lab", lab)}, Uploads: filepath.Join(t.root, "uploads")})
	if err != nil {
		return nil, nil, nil, err
	}
	t.designs.WithLinks(table.Readers, "uploads").WithSourceChanges(table.MountsOf)
	if _, err := t.designs.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "mixer-live", Design: &webapi.Design{Title: "Mixer, from the lab folder"}}); err != nil {
		return nil, nil, nil, err
	}
	name := service.ArtifactName("mixer-live", "netlist")
	if _, err := t.designs.LinkArtifact(ctx, &webapi.LinkArtifactRequest{Name: name, Source: &webapi.ArtifactSource{Mount: "lab", Path: "mixer.edn"}, AllowMissing: true}); err != nil {
		return nil, nil, nil, err
	}
	source := func() (*webapi.ArtifactSource, error) {
		a, err := t.designs.GetArtifact(ctx, &webapi.GetArtifactRequest{Name: name})
		return a.GetSource(), err
	}
	if linked, err = source(); err != nil {
		return nil, nil, nil, err
	}

	if err := put("rev-b"); err != nil {
		return nil, nil, nil, err
	}
	if _, err := t.designs.PollSources(ctx); err != nil {
		return nil, nil, nil, err
	}
	if synced, err = source(); err != nil {
		return nil, nil, nil, err
	}

	if _, err := t.designs.UpdateDesign(ctx, &webapi.UpdateDesignRequest{
		Design:     &webapi.Design{Name: "designs/mixer-live", OnSourceChange: webapi.SourceChange_SOURCE_CHANGE_MARK},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"on_source_change"}},
	}); err != nil {
		return nil, nil, nil, err
	}
	if err := put("rev-a"); err != nil {
		return nil, nil, nil, err
	}
	if _, err := t.designs.PollSources(ctx); err != nil {
		return nil, nil, nil, err
	}
	marked, err = source()
	return linked, synced, marked, err
}

// followRuleSet links a rule set to a project folder the server mounts, and lets a poll find a rule
// added to its project.yaml (agni issues 1801, 2451). It returns the rule set as linked and after the
// poll.
func (t *tour) followRuleSet(ctx context.Context) (linked, moved *webapi.RuleSet, err error) {
	rules := filepath.Join(t.root, "rules")
	if err := os.MkdirAll(rules, 0o750); err != nil {
		return nil, nil, err
	}
	descriptor := filepath.Join(rules, "project.yaml")
	// put writes a project.yaml with one house naming rule per name, and moves its time on, since a
	// folder's version is its files' times.
	step := 0
	put := func(names ...string) error {
		y := "name: house\ntitle: House rules\nconventions:\n  name: house\n  rules:\n"
		for _, n := range names {
			y += "    - name: " + n + "\n      allow: [\"^(GND|VCC|VDD)\"]\n"
		}
		if err := os.WriteFile(descriptor, []byte(y), 0o600); err != nil {
			return err
		}
		step++
		when := time.Now().Add(time.Duration(step) * 2 * time.Second)
		return os.Chtimes(descriptor, when, when)
	}
	if err := put("power-net-naming"); err != nil {
		return nil, nil, err
	}
	table, err := mountset.Open(mountset.Config{Fixed: []mounts.Mount{mountset.Folder("rules", rules)}, Uploads: filepath.Join(t.root, "uploads")})
	if err != nil {
		return nil, nil, err
	}
	t.ruleSets.WithImporter(projects.KeptFromFolder).WithLinks(table.Readers, "uploads", table, table.MountsOf)
	sets := service.NewRuleSetService(t.ruleSets)
	if linked, err = sets.LinkRuleSet(ctx, &webapi.LinkRuleSetRequest{RuleSetId: "house-live", Source: &webapi.ArtifactSource{Mount: "rules"}}); err != nil {
		return nil, nil, err
	}
	if err := put("power-net-naming", "strict-net-naming"); err != nil {
		return nil, nil, err
	}
	if _, err := t.ruleSets.PollSources(ctx); err != nil {
		return nil, nil, err
	}
	moved, err = sets.GetRuleSet(ctx, &webapi.GetRuleSetRequest{Name: "rulesets/house-live"})
	return linked, moved, err
}

// sqliteTour builds a second tour whose records are rows of one sqlite file, root/agni.db, as
// `agni serve --store sqlite://<root>/agni.db --uploads file://<root>/uploads` keeps them (agni issue
// 1733). It returns the tour, the records and a func that closes the database.
func sqliteTour(root, mounted string) (*tour, records.Store, func() error, error) {
	db, err := sqlrecords.OpenSQLite(filepath.Join(root, "agni.db"))
	if err != nil {
		return nil, nil, nil, err
	}
	closeDB := func() error {
		sqlDB, err := db.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	recs, err := sqlrecords.NewSQL(db)
	if err != nil {
		closeDB()
		return nil, nil, nil, err
	}
	t, err := newTourOver(recs, root, mounted)
	if err != nil {
		closeDB()
		return nil, nil, nil, err
	}
	return t, recs, closeDB, nil
}

// keys lists every record key under dir in recs, depth first, for showing what a store holds.
func keys(ctx context.Context, recs records.Store, dir string) ([]string, error) {
	ents, err := recs.List(ctx, dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range ents {
		k := e.Name
		if dir != "" {
			k = dir + "/" + e.Name
		}
		if !e.Dir {
			out = append(out, k)
			continue
		}
		more, err := keys(ctx, recs, k)
		if err != nil {
			return nil, err
		}
		out = append(out, more...)
	}
	return out, nil
}
