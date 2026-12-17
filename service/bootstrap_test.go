package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/goapplib/storage/connections/fsstore"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/service"
)

// bootWorld is a server's design, rule set and project services over fresh stores, with a keeper
// per kind a plan library's sections become. The mount "board" reads a private repo only alice may
// read, and bootstrap runs with no caller at all. The rules repo's project.yaml holds a rail lexicon
// beside its rules.
type bootWorld struct {
	boot     *service.Bootstrap
	board    *fakeMount
	lexicons *service.KeptService
	designs  *service.DesignService
	// catalog writes the store's records directly, as an older server left them.
	catalog *service.DesignCatalog
	blobs   blobs
}

func bootstrapWorld(t *testing.T) *bootWorld {
	t.Helper()
	b := blobs{}
	board := &fakeMount{b: b, refs: map[string]string{"main": "c1", "rev-a": "c0"}, branches: map[string]bool{"main": true},
		files: map[string]map[string]string{"c1": kicadFolder("(kicad_sch)"), "c0": kicadFolder("(kicad_sch (old))")}}
	folder := rulesFolder(t, "house-naming")
	folder["rules/project.yaml"] += "  lexicon:\n    net:\n      rail:\n        patterns: [\"^VRAIL_\"]\n"
	rules := &fakeMount{b: b, refs: map[string]string{"main": "r1"}, branches: map[string]bool{"main": true},
		files: map[string]map[string]string{"r1": folder}}
	access := &fakeAccess{guarded: map[string]string{"board": "github://acme/board"}, readers: map[string][]string{"alice": {"github://acme/board"}}}
	guard := service.NewAccessGuard(access, "uploads")
	root := t.TempDir()
	store, err := projects.NewDirStore(filepath.Join(root, "records"), filepath.Join(root, "uploads"), "uploads")
	if err != nil {
		t.Fatal(err)
	}
	catalog := service.NewDesignCatalog(store).WithGuard(guard)
	designs := service.NewDesignService(catalog, b.source).WithLinks(func(_ context.Context, name string) (service.MountReader, error) {
		if name == "board" {
			return board, nil
		}
		return nil, service.ErrNotFound
	}, "uploads")
	libs, sets := keepersOver(t, b, map[string]*fakeMount{"rules": rules}, access)
	projectSvc := wireSeries(designs)
	keep := func(dir, prefix, viewsDir string) *projects.DirKept {
		recs, err := records.NewDir(filepath.Join(root, dir))
		if err != nil {
			t.Fatal(err)
		}
		return projects.NewDirKept(recs, store.Blobs(), projects.ViewsRoot(filepath.Join(root, "uploads")), "uploads", prefix, viewsDir)
	}
	sections := service.LibraryConversion{
		Blobs:       b.source,
		Lexicons:    service.NewLexiconKeeper(keep("lexicons", "lexicons/", "@lexicons"), b.source),
		BomMappings: service.NewBomMappingKeeper(keep("bommappings", "bomMappings/", "@bommappings"), b.source),
		PartLists:   service.NewPartListKeeper(keep("partlists", "partLists/", "@partlists"), b.source),
		SymbolPacks: service.NewSymbolPackKeeper(keep("symbolpacks", "symbolPacks/", "@symbolpacks"), b.source),
		Modules:     service.NewModuleKeeper(keep("modules", "modules/", "@modules"), b.source),
		ReadLib:     readLib,
	}
	return &bootWorld{
		boot:  &service.Bootstrap{Designs: designs, Libraries: libs.WithGuard(guard), Sections: sections, RuleSets: sets.WithGuard(guard), Projects: projectSvc},
		board: board, lexicons: sections.Lexicons, designs: designs, catalog: catalog, blobs: b,
	}
}

// bootPlan is a library and a rule set from the rules repo, the design bb from the private board
// repo at ref, read under the library's sections, and a project grouping them that applies the rule
// set.
func bootPlan(t *testing.T, ref string) *service.BootstrapPlan {
	t.Helper()
	p, err := service.ParseBootstrap([]byte(`
libraries:
  - id: house
    link: rules/rules@main
rule_sets:
  - id: house
    link: rules/rules@main
designs:
  - id: bb
    title: Baseboard
    libraries: [house]
    link:
      schematic: board/hw/bb.kicad_sch@` + ref + `
projects:
  - id: team
    designs: [bb]
    rule_sets: [house]
`))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func failures(r *service.BootstrapResult) []string {
	var out []string
	for _, f := range r.Failed {
		out = append(out, f.Name+": "+f.Err.Error())
	}
	return out
}

// A server with nothing in it gets every entry the plan names, links from a private repo with no
// caller to ask about, and a second apply writes nothing (agni issue 1808).
func TestBootstrapAppliesAPlanAndASecondApplyWritesNothing(t *testing.T) {
	w := bootstrapWorld(t)
	ctx := context.Background()
	r := w.boot.Apply(ctx, bootPlan(t, "main"))
	if !r.OK() {
		t.Fatalf("first apply failed: %v", failures(r))
	}
	if want := []string{"libraries/house", "rulesets/house", "designs/bb", "projects/team"}; !slices.Equal(r.Applied, want) {
		t.Errorf("first apply made %v; want %v", r.Applied, want)
	}
	a, err := w.designs.GetArtifact(as("alice"), &webapi.GetArtifactRequest{Name: "designs/bb/artifacts/schematic"})
	if err != nil || len(a.GetFiles()) != 3 || a.GetSource().GetRef() != "main" {
		t.Fatalf("designs/bb's schematic as alice = %v files at %q, %v; want the root sheet, its child and the board at main", len(a.GetFiles()), a.GetSource().GetRef(), err)
	}
	if _, err := w.designs.GetArtifact(as("mallory"), &webapi.GetArtifactRequest{Name: "designs/bb/artifacts/schematic"}); !errors.Is(err, service.ErrPermissionDenied) {
		t.Errorf("designs/bb's schematic as mallory: %v; want permission denied, as for any design linked from the repo", err)
	}
	if lex, err := w.lexicons.Kept(ctx, "lexicons/house"); err != nil || lex.GetSource() != nil {
		t.Errorf("lexicons/house = %v, %v; want the library's lexicon kept as a record of its own, with no link", lex, err)
	}
	if d, err := w.designs.GetDesign(as("alice"), &webapi.GetDesignRequest{Name: "designs/bb"}); err != nil || d.GetReadConfig().GetLexicon() != "lexicons/house" || d.GetTitle() != "Baseboard" {
		t.Errorf("designs/bb = %v, %v; want the title Baseboard, read under lexicons/house", d, err)
	}
	if list, err := w.designs.ListDesigns(as("alice"), &webapi.ListDesignsRequest{Filter: `project = "projects/team"`}); err != nil || len(list.GetDesigns()) != 1 || list.GetDesigns()[0].GetName() != "designs/bb" {
		t.Errorf("projects/team's designs = %v, %v; want designs/bb, whose series the plan put in it", list.GetDesigns(), err)
	}

	fetched := len(w.board.fetches)
	again := w.boot.Apply(ctx, bootPlan(t, "main"))
	if !again.OK() || len(again.Applied) != 0 {
		t.Errorf("second apply = applied %v, failed %v; want nothing applied", again.Applied, failures(again))
	}
	if want := []string{"libraries/house", "rulesets/house", "designs/bb", "projects/team"}; !slices.Equal(again.Unchanged, want) {
		t.Errorf("second apply left %v unchanged; want %v", again.Unchanged, want)
	}
	if len(w.board.fetches) != fetched {
		t.Errorf("second apply fetched %v; want no file read again", w.board.fetches[fetched:])
	}
}

// A design entry's flatten_hierarchy is kept on the design, which has no descriptor to declare it.
// A second apply writes nothing, an entry setting it false turns it off, and an entry without the
// key leaves the design's own (agni issue 1887).
func TestBootstrapKeepsADesignsFlattenHierarchy(t *testing.T) {
	w := bootstrapWorld(t)
	ctx := context.Background()
	plan := func(line string) *service.BootstrapPlan {
		t.Helper()
		p, err := service.ParseBootstrap([]byte("designs:\n  - id: bb\n" + line + "    link:\n      schematic: board/hw/bb.kicad_sch@main\n"))
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	flatten := func() bool {
		t.Helper()
		d, err := w.designs.GetDesign(as("alice"), &webapi.GetDesignRequest{Name: "designs/bb"})
		if err != nil {
			t.Fatal(err)
		}
		return d.GetFlattenHierarchy()
	}
	if r := w.boot.Apply(ctx, plan("    flatten_hierarchy: true\n")); !r.OK() || !flatten() {
		t.Fatalf("an entry setting flatten_hierarchy made designs/bb with it %v, failed %v; want it on", flatten(), failures(r))
	}
	if r := w.boot.Apply(ctx, plan("    flatten_hierarchy: true\n")); !r.OK() || len(r.Applied) != 0 {
		t.Errorf("a second apply = applied %v, failed %v; want nothing applied", r.Applied, failures(r))
	}
	if r := w.boot.Apply(ctx, plan("")); !r.OK() || !flatten() {
		t.Errorf("an entry with no flatten_hierarchy left it %v, failed %v; want the design's own, on", flatten(), failures(r))
	}
	if r := w.boot.Apply(ctx, plan("    flatten_hierarchy: false\n")); !r.OK() || flatten() {
		t.Errorf("an entry setting flatten_hierarchy: false left it %v, failed %v; want it off", flatten(), failures(r))
	}
}

// A design whose link names another ref is linked again at it.
func TestBootstrapLinksAgainWhenTheRefChanges(t *testing.T) {
	w := bootstrapWorld(t)
	ctx := context.Background()
	if r := w.boot.Apply(ctx, bootPlan(t, "main")); !r.OK() {
		t.Fatal(failures(r))
	}
	r := w.boot.Apply(ctx, bootPlan(t, "rev-a"))
	if !r.OK() || !slices.Equal(r.Applied, []string{"designs/bb"}) {
		t.Fatalf("apply at rev-a = applied %v, failed %v; want designs/bb alone", r.Applied, failures(r))
	}
	a, err := w.designs.GetArtifact(as("alice"), &webapi.GetArtifactRequest{Name: "designs/bb/artifacts/schematic"})
	if err != nil || a.GetSource().GetRef() != "rev-a" || a.GetSource().GetVersion() != "c0" {
		t.Errorf("designs/bb's schematic after the plan moved to rev-a = %v at %q (%q), %v; want rev-a at c0", a.GetName(), a.GetSource().GetRef(), a.GetSource().GetVersion(), err)
	}
}

// A design made by hand is reported while the plan doesn't name it, and deleted only when the plan
// says prune.
func TestBootstrapReportsWhatThePlanDoesNotNameAndPrunesOnlyWhenAsked(t *testing.T) {
	w := bootstrapWorld(t)
	ctx := context.Background()
	if _, err := w.designs.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "alice-test"}); err != nil {
		t.Fatal(err)
	}
	plan := bootPlan(t, "main")
	r := w.boot.Apply(ctx, plan)
	if !r.OK() || !slices.Equal(r.Unnamed, []string{"designs/alice-test"}) || len(r.Pruned) != 0 {
		t.Fatalf("apply = unnamed %v, pruned %v, failed %v; want designs/alice-test reported and kept", r.Unnamed, r.Pruned, failures(r))
	}
	if _, err := w.designs.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/alice-test"}); err != nil {
		t.Fatalf("designs/alice-test after an apply without prune: %v", err)
	}
	plan.Prune = true
	r = w.boot.Apply(ctx, plan)
	if !r.OK() || !slices.Equal(r.Pruned, []string{"designs/alice-test"}) {
		t.Fatalf("apply with prune = pruned %v, failed %v; want designs/alice-test", r.Pruned, failures(r))
	}
	if _, err := w.designs.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/alice-test"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("designs/alice-test after prune: %v; want not found", err)
	}
	if _, err := w.designs.GetDesign(as("alice"), &webapi.GetDesignRequest{Name: "designs/bb"}); err != nil {
		t.Errorf("designs/bb after prune: %v; want it kept", err)
	}
}

// One entry that can't apply leaves the rest applied and prunes nothing, since the failed entry
// might have kept what a prune would delete.
func TestBootstrapKeepsGoingPastAFailedEntryAndThenPrunesNothing(t *testing.T) {
	w := bootstrapWorld(t)
	ctx := context.Background()
	if _, err := w.designs.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "alice-test"}); err != nil {
		t.Fatal(err)
	}
	plan := bootPlan(t, "main")
	plan.Prune = true
	plan.Designs = append(plan.Designs, service.BootstrapDesign{ID: "psu", Link: map[string]string{"schematic": "nowhere/psu.kicad_sch"}})
	r := w.boot.Apply(ctx, plan)
	if len(r.Failed) != 1 || r.Failed[0].Name != "designs/psu" || !errors.Is(r.Failed[0].Err, service.ErrNotFound) {
		t.Errorf("apply = failed %v; want designs/psu alone, not found", failures(r))
	}
	if want := []string{"libraries/house", "rulesets/house", "designs/bb", "projects/team"}; !slices.Equal(r.Applied, want) {
		t.Errorf("apply made %v; want %v despite the failure", r.Applied, want)
	}
	if len(r.Unnamed) != 0 || len(r.Pruned) != 0 {
		t.Errorf("apply with a failure = unnamed %v, pruned %v; want neither looked at", r.Unnamed, r.Pruned)
	}
	if _, err := w.designs.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/alice-test"}); err != nil {
		t.Errorf("designs/alice-test after a failed apply: %v", err)
	}
}

// A typo in the file is refused with every problem named, and an empty file is an empty plan.
func TestParseBootstrapRefusesWhatThePlanCannotMean(t *testing.T) {
	for _, tc := range []struct{ yaml, want string }{
		{"design:\n  - id: bb\n", "field design not found"},
		{"rule_sets:\n  - id: house\n    link: rules\n  - id: house\n    link: rules\n", "rulesets/house is declared twice"},
		{"libraries:\n  - link: rules\n", "libraries entry 1 has no id"},
		{"packs:\n  - id: house\n    link: rules\n", "field packs not found"},
		{"designs:\n  - id: bb\n    link: {schematic: \"@main\"}\n", "names no mount"},
		{"designs:\n  - id: bb\n", "designs/bb links no artifact"},
		{"connections:\n  - id: hw\n    kind: github-user\n", "kind \"github-user\" must be"},
		{"mounts:\n  - id: board\n", "mounts/board names no source"},
		{"designs:\n  - id: BB\n    link: {schematic: board}\n", "designs/BB: the id must be"},
		{"designs:\n  - id: bb\n    flatten: true\n    link: {schematic: board}\n", "field flatten not found"},
	} {
		_, err := service.ParseBootstrap([]byte(tc.yaml))
		if err == nil || !errors.Is(err, service.ErrInvalidArgument) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("ParseBootstrap(%q) = %v; want invalid argument naming %q", tc.yaml, err, tc.want)
		}
	}
	p, err := service.ParseBootstrap(nil)
	if err != nil || p == nil || len(p.Designs) != 0 {
		t.Errorf("ParseBootstrap of an empty file = %v, %v; want an empty plan", p, err)
	}
}

// A connection the plan names is made once, left alone while it matches, and made again under its
// id when the plan names another secret. A connection made by hand is never pruned.
func TestBootstrapMakesAConnectionAndRemakesItWhenThePlanChangesIt(t *testing.T) {
	store, err := fsstore.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	conns := service.NewConnectionService(store, nil)
	ctx := context.Background()
	if _, err := conns.CreateConnection(ctx, &webapi.CreateConnectionRequest{ConnectionId: "by-hand", Connection: &webapi.Connection{Kind: webapi.ConnectionKind_CONNECTION_KIND_GITHUB_TOKEN, TokenSource: "env:BY_HAND"}}); err != nil {
		t.Fatal(err)
	}
	boot := &service.Bootstrap{Connections: conns}
	plan := func(token string) *service.BootstrapPlan {
		p, err := service.ParseBootstrap([]byte("prune: true\nconnections:\n  - id: hw\n    kind: github-token\n    token: " + token + "\n"))
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	steps := []struct {
		token, applied, unchanged string
	}{
		{"env:HW_TOKEN", "connections/hw", ""},
		{"env:HW_TOKEN", "", "connections/hw"},
		{"file:/run/secrets/hw", "connections/hw", ""},
	}
	for _, s := range steps {
		r := boot.Apply(ctx, plan(s.token))
		if !r.OK() || strings.Join(r.Applied, ",") != s.applied || strings.Join(r.Unchanged, ",") != s.unchanged || len(r.Pruned) != 0 {
			t.Errorf("apply with token %s = applied %v, unchanged %v, pruned %v, failed %v; want applied %q, unchanged %q", s.token, r.Applied, r.Unchanged, r.Pruned, failures(r), s.applied, s.unchanged)
		}
	}
	c, err := conns.GetConnection(ctx, &webapi.GetConnectionRequest{Name: "connections/hw"})
	if err != nil || c.GetTokenSource() != "file:/run/secrets/hw" {
		t.Errorf("connections/hw = %q, %v; want the plan's last token source", c.GetTokenSource(), err)
	}
	if _, err := conns.GetConnection(ctx, &webapi.GetConnectionRequest{Name: "connections/by-hand"}); err != nil {
		t.Errorf("connections/by-hand after a pruning apply: %v; want it kept", err)
	}
}

// A plan's series is an id the server makes the series under, and a design already in another series
// is refused rather than moved, since a design's series never changes (agni issue 2429).
func TestBootstrapPutsADesignInTheSeriesItsPlanNames(t *testing.T) {
	w := bootstrapWorld(t)
	ctx := context.Background()
	plan := func(series string) *service.BootstrapPlan {
		p, err := service.ParseBootstrap([]byte("designs:\n  - id: bb\n    series: " + series + "\n    link:\n      schematic: board/hw/bb.kicad_sch@main\n"))
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	if r := w.boot.Apply(ctx, plan("dv0")); !r.OK() {
		t.Fatalf("apply failed: %v", failures(r))
	}
	d, err := w.designs.GetDesign(as("alice"), &webapi.GetDesignRequest{Name: "series/dv0@1"})
	if err != nil || d.GetName() != "designs/bb" {
		t.Errorf("series/dv0@1 = %v, %v; want designs/bb", d, err)
	}
	if r := w.boot.Apply(ctx, plan("dv1")); r.OK() || !strings.Contains(strings.Join(failures(r), " "), "never changes") {
		t.Errorf("an apply moving bb to dv1 failed with %v; want it refused, since a design's series never changes", failures(r))
	}
}
