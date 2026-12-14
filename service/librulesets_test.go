package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/service"
)

// libraryAndRuleSets are a LibraryService and a RuleSetService over one fresh folder store, as
// `agni serve` builds them, reading a project folder through projects.KeptFromFolder.
func libraryAndRuleSets(t *testing.T, b blobs) (*service.LibraryService, *service.RuleSetService) {
	t.Helper()
	root := t.TempDir()
	store, err := projects.NewDirStore(filepath.Join(root, "records"), filepath.Join(root, "uploads"), "uploads")
	if err != nil {
		t.Fatal(err)
	}
	views := projects.ViewsRoot(filepath.Join(root, "uploads"))
	keep := func(dir, prefix, viewsDir string) *projects.DirKept {
		recs, err := records.NewDir(filepath.Join(root, dir))
		if err != nil {
			t.Fatal(err)
		}
		return projects.NewDirKept(recs, store.Blobs(), views, "uploads", prefix, viewsDir)
	}
	libs := service.NewLibraryKeeper(keep("libraries", "libraries/", "@libraries"), b.source).WithImporter(projects.KeptFromFolder)
	sets := service.NewRuleSetKeeper(keep("rulesets", "rulesets/", "@rulesets"), b.source).WithImporter(projects.KeptFromFolder)
	return service.NewLibraryService(libs), service.NewRuleSetService(sets)
}

// teamFolder is a project folder holding both halves: symbols and a rail lexicon to read a design
// by, and a CAN profile and a naming rule to check it against.
func teamFolder(t *testing.T) map[string]string {
	t.Helper()
	f := rulesFolder(t)
	delete(f, "rules/project.yaml")
	f["rules/project.yaml"] = "name: team\ntitle: Team\nsymbols: [symbols]\nprofiles: [profiles]\nconventions:\n  name: team\n" +
		"  lexicon:\n    net:\n      rail:\n        patterns: [\"^VRAIL_\"]\n" +
		"  rules:\n    - name: gnd-first\n      allow: [\"^GND\"]\n" +
		"checklists:\n  split:\n    name: Power\n    items_dir: checklist\n"
	f["rules/symbols/team.kicad_sym"] = "(kicad_symbol_lib)"
	f["rules/checklist/01-power/p1.md"] = "---\nid: P1\ntitle: every rail carries a bulk capacitor\nrule: bulk-cap\n---\n"
	return f
}

// One project folder makes a library and a rule set. The library keeps the symbols and the lexicon,
// the rule set keeps the profile, the naming rule and a checklist's item files, and each keeps only
// the files that are its own, so a changed profile moves the rule set's hash and leaves the library's alone.
func TestAProjectFolderSplitsIntoALibraryAndARuleSet(t *testing.T) {
	ctx := context.Background()
	b := blobs{}
	libs, sets := libraryAndRuleSets(t, b)
	files := func(f map[string]string) []*webapi.SnapshotFile {
		var out []*webapi.SnapshotFile
		for _, sf := range b.files(f) {
			if rel, ok := strings.CutPrefix(sf.GetPath(), "rules/"); ok {
				sf.Path = rel
				out = append(out, sf)
			}
		}
		return out
	}
	folder := teamFolder(t)
	lib, err := libs.ImportLibraryFiles(ctx, &webapi.ImportLibraryFilesRequest{Files: files(folder)})
	if err != nil {
		t.Fatal(err)
	}
	set, err := sets.ImportRuleSetFiles(ctx, &webapi.ImportRuleSetFilesRequest{Files: files(folder)})
	if err != nil {
		t.Fatal(err)
	}
	if lib.GetName() != "libraries/team" || set.GetName() != "rulesets/team" {
		t.Fatalf("names = %s, %s; want libraries/team and rulesets/team", lib.GetName(), set.GetName())
	}
	paths := func(fs []*webapi.SnapshotFile) []string {
		var out []string
		for _, f := range fs {
			out = append(out, f.GetPath())
		}
		slices.Sort(out)
		return out
	}
	if got := paths(lib.GetFiles()); !slices.Equal(got, []string{"symbols/team.kicad_sym"}) {
		t.Errorf("library files = %v; want the symbols alone", got)
	}
	if got := paths(set.GetFiles()); !slices.Equal(got, []string{"checklist/01-power/p1.md", "profiles/can.yaml"}) {
		t.Errorf("rule set files = %v; want the checklist's item file and the profile", got)
	}
	lc, rc := lib.GetConfig(), set.GetConfig()
	if !slices.Equal(lc.GetSymbolPathUris(), []string{"symbols"}) || len(lc.GetLexicon().GetNet().GetRail().GetPatterns()) != 1 {
		t.Errorf("library config = %v; want its symbols and its rail lexicon", lc)
	}
	if !slices.Equal(rc.GetProfileUris(), []string{"profiles"}) || rc.GetNamingNamespace() != "team" || len(rc.GetNamingRules()) != 1 {
		t.Errorf("rule set config = %v; want its profile and its one naming rule under team", rc)
	}
	folder["rules/profiles/can.yaml"] += "\n# changed\n"
	lib2, err := libs.ImportLibraryFiles(ctx, &webapi.ImportLibraryFilesRequest{Files: files(folder)})
	if err != nil {
		t.Fatal(err)
	}
	set2, err := sets.ImportRuleSetFiles(ctx, &webapi.ImportRuleSetFilesRequest{Files: files(folder)})
	if err != nil {
		t.Fatal(err)
	}
	if lib2.GetHash() != lib.GetHash() {
		t.Errorf("a changed profile moved the library's hash")
	}
	if set2.GetHash() == set.GetHash() {
		t.Errorf("a changed profile left the rule set's hash as it was")
	}
}

// A project.yaml that declares intent makes neither a library nor a rule set, and says to move the
// intent to design.yaml.
func TestAProjectFolderWithIntentMakesNoLibraryOrRuleSet(t *testing.T) {
	ctx := context.Background()
	b := blobs{}
	libs, sets := libraryAndRuleSets(t, b)
	files := b.files(map[string]string{"project.yaml": "name: team\nintent:\n  nets:\n    VCC: {domain: core}\n"})
	_, err := libs.ImportLibraryFiles(ctx, &webapi.ImportLibraryFilesRequest{Files: files})
	if !errors.Is(err, service.ErrInvalidArgument) || !strings.Contains(err.Error(), "design.yaml") {
		t.Errorf("ImportLibraryFiles = %v; want INVALID_ARGUMENT naming design.yaml", err)
	}
	_, err = sets.ImportRuleSetFiles(ctx, &webapi.ImportRuleSetFilesRequest{Files: files})
	if !errors.Is(err, service.ErrInvalidArgument) || !strings.Contains(err.Error(), "design.yaml") {
		t.Errorf("ImportRuleSetFiles = %v; want INVALID_ARGUMENT naming design.yaml", err)
	}
}

// A library and a rule set round-trip through create, get, list, update and delete under their own
// names, and a name of the other kind is refused.
func TestLibrariesAndRuleSetsKeepTheirOwnNames(t *testing.T) {
	ctx := context.Background()
	libs, sets := libraryAndRuleSets(t, blobs{})
	if _, err := libs.CreateLibrary(ctx, &webapi.CreateLibraryRequest{LibraryId: "mb", Library: &webapi.Library{Title: "MotherBoard", Config: &webapi.LibraryConfig{SymbolPathUris: []string{"mount://team/symbols"}}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := sets.CreateRuleSet(ctx, &webapi.CreateRuleSetRequest{RuleSetId: "team", RuleSet: &webapi.RuleSet{Config: &webapi.RuleSetConfig{DatasheetUris: []string{"https://ds.example.com"}}}}); err != nil {
		t.Fatal(err)
	}
	got, err := libs.GetLibrary(ctx, &webapi.GetLibraryRequest{Name: "libraries/mb"})
	if err != nil || got.GetTitle() != "MotherBoard" || got.GetHash() == "" {
		t.Errorf("GetLibrary = %v, %v; want MotherBoard with a hash", got, err)
	}
	if _, err := libs.GetLibrary(ctx, &webapi.GetLibraryRequest{Name: "rulesets/team"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("GetLibrary(rulesets/team) = %v; want INVALID_ARGUMENT", err)
	}
	ls, err := sets.ListRuleSets(ctx, &webapi.ListRuleSetsRequest{})
	if err != nil || len(ls.GetRuleSets()) != 1 || ls.GetRuleSets()[0].GetName() != "rulesets/team" {
		t.Errorf("ListRuleSets = %v, %v; want rulesets/team alone", ls, err)
	}
	up, err := sets.UpdateRuleSet(ctx, &webapi.UpdateRuleSetRequest{RuleSet: &webapi.RuleSet{Name: "rulesets/team", Title: "Team rules"}})
	if err != nil || up.GetTitle() != "Team rules" {
		t.Errorf("UpdateRuleSet = %v, %v; want the new title", up, err)
	}
	if _, err := libs.DeleteLibrary(ctx, &webapi.DeleteLibraryRequest{Name: "libraries/mb"}); err != nil {
		t.Fatal(err)
	}
	if _, err := libs.GetLibrary(ctx, &webapi.GetLibraryRequest{Name: "libraries/mb"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("GetLibrary after delete = %v; want NOT_FOUND", err)
	}
}
