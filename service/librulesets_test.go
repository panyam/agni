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

// ruleSets is a RuleSetService over one fresh folder store, as `agni serve` builds it, reading a
// project folder through projects.KeptFromFolder.
func ruleSets(t *testing.T, b blobs) *service.RuleSetService {
	t.Helper()
	root := t.TempDir()
	store, err := projects.NewDirStore(filepath.Join(root, "records"), filepath.Join(root, "uploads"), "uploads")
	if err != nil {
		t.Fatal(err)
	}
	recs, err := records.NewDir(filepath.Join(root, "rulesets"))
	if err != nil {
		t.Fatal(err)
	}
	kept := projects.NewDirKept(recs, store.Blobs(), projects.ViewsRoot(filepath.Join(root, "uploads")), "uploads", "rulesets/", "@rulesets")
	return service.NewRuleSetService(service.NewRuleSetKeeper(kept, b.source).WithImporter(projects.KeptFromFolder))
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

// A project folder imports as a rule set. The rule set keeps the profile, the naming rule and a
// checklist's item files, and keeps only the files that are its own, so a changed profile moves its
// hash and a changed symbol file leaves it alone. The folder's symbols and lexicon are read config
// kinds, which agni config push keeps apart (agni issue 2692).
func TestAProjectFolderImportsAsARuleSet(t *testing.T) {
	ctx := context.Background()
	b := blobs{}
	sets := ruleSets(t, b)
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
	set, err := sets.ImportRuleSetFiles(ctx, &webapi.ImportRuleSetFilesRequest{Files: files(folder)})
	if err != nil {
		t.Fatal(err)
	}
	if set.GetName() != "rulesets/team" {
		t.Fatalf("name = %s; want rulesets/team", set.GetName())
	}
	paths := func(fs []*webapi.SnapshotFile) []string {
		var out []string
		for _, f := range fs {
			out = append(out, f.GetPath())
		}
		slices.Sort(out)
		return out
	}
	if got := paths(set.GetFiles()); !slices.Equal(got, []string{"checklist/01-power/p1.md", "profiles/can.yaml"}) {
		t.Errorf("rule set files = %v; want the checklist's item file and the profile", got)
	}
	rc := set.GetConfig()
	if !slices.Equal(rc.GetProfileUris(), []string{"profiles"}) || rc.GetNamingNamespace() != "team" || len(rc.GetNamingRules()) != 1 {
		t.Errorf("rule set config = %v; want its profile and its one naming rule under team", rc)
	}
	folder["rules/symbols/team.kicad_sym"] = "(kicad_symbol_lib (version 2))"
	same, err := sets.ImportRuleSetFiles(ctx, &webapi.ImportRuleSetFilesRequest{Files: files(folder)})
	if err != nil {
		t.Fatal(err)
	}
	if same.GetHash() != set.GetHash() {
		t.Errorf("a changed symbol file moved the rule set's hash")
	}
	folder["rules/profiles/can.yaml"] += "\n# changed\n"
	set2, err := sets.ImportRuleSetFiles(ctx, &webapi.ImportRuleSetFilesRequest{Files: files(folder)})
	if err != nil {
		t.Fatal(err)
	}
	if set2.GetHash() == set.GetHash() {
		t.Errorf("a changed profile left the rule set's hash as it was")
	}
}

// A project.yaml that declares intent makes no rule set, and says to move the intent to design.yaml.
func TestAProjectFolderWithIntentMakesNoRuleSet(t *testing.T) {
	ctx := context.Background()
	b := blobs{}
	sets := ruleSets(t, b)
	files := b.files(map[string]string{"project.yaml": "name: team\nintent:\n  nets:\n    VCC: {domain: core}\n"})
	_, err := sets.ImportRuleSetFiles(ctx, &webapi.ImportRuleSetFilesRequest{Files: files})
	if !errors.Is(err, service.ErrInvalidArgument) || !strings.Contains(err.Error(), "design.yaml") {
		t.Errorf("ImportRuleSetFiles = %v; want INVALID_ARGUMENT naming design.yaml", err)
	}
}

// A rule set round-trips through create, get, list, update and delete under its own name, and a name
// of another kind is refused.
func TestRuleSetsKeepTheirOwnNames(t *testing.T) {
	ctx := context.Background()
	sets := ruleSets(t, blobs{})
	if _, err := sets.CreateRuleSet(ctx, &webapi.CreateRuleSetRequest{RuleSetId: "team", RuleSet: &webapi.RuleSet{Config: &webapi.RuleSetConfig{DatasheetUris: []string{"https://ds.example.com"}}}}); err != nil {
		t.Fatal(err)
	}
	got, err := sets.GetRuleSet(ctx, &webapi.GetRuleSetRequest{Name: "rulesets/team"})
	if err != nil || got.GetHash() == "" {
		t.Errorf("GetRuleSet = %v, %v; want rulesets/team with a hash", got, err)
	}
	if _, err := sets.GetRuleSet(ctx, &webapi.GetRuleSetRequest{Name: "lexicons/team"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("GetRuleSet(lexicons/team) = %v; want INVALID_ARGUMENT", err)
	}
	ls, err := sets.ListRuleSets(ctx, &webapi.ListRuleSetsRequest{})
	if err != nil || len(ls.GetRuleSets()) != 1 || ls.GetRuleSets()[0].GetName() != "rulesets/team" {
		t.Errorf("ListRuleSets = %v, %v; want rulesets/team alone", ls, err)
	}
	up, err := sets.UpdateRuleSet(ctx, &webapi.UpdateRuleSetRequest{RuleSet: &webapi.RuleSet{Name: "rulesets/team", Title: "Team rules"}})
	if err != nil || up.GetTitle() != "Team rules" {
		t.Errorf("UpdateRuleSet = %v, %v; want the new title", up, err)
	}
	if _, err := sets.DeleteRuleSet(ctx, &webapi.DeleteRuleSetRequest{Name: "rulesets/team"}); err != nil {
		t.Fatal(err)
	}
	if _, err := sets.GetRuleSet(ctx, &webapi.GetRuleSetRequest{Name: "rulesets/team"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("GetRuleSet after delete = %v; want NOT_FOUND", err)
	}
}
