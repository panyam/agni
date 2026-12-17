package service_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/service"
)

// rulesFolder is a project folder a team keeps its rules in: a project.yaml with one house rule per
// name in rules, and the tutorial's CAN profile.
func rulesFolder(t *testing.T, rules ...string) map[string]string {
	t.Helper()
	can, err := os.ReadFile("../examples/tutorial-project/profiles/can.yaml")
	if err != nil {
		t.Fatal(err)
	}
	y := "name: house\ntitle: House rules\nprofiles: [profiles]\nconventions:\n  name: house\n  rules:\n"
	for _, r := range rules {
		y += "    - name: " + r + "\n      severity: warning\n      allow: [\"^GND\"]\n"
	}
	return map[string]string{"rules/project.yaml": y, "rules/profiles/can.yaml": string(can), "README.md": "the team's rules"}
}

// keepersOver are a library keeper and a rule set keeper over one fresh folder store, linking to the
// mounts in readers. The library keeper reads a bootstrap plan's libraries' folders (agni issue 2692). mountsOf says "rules" reads github://acme/rules.
func keepersOver(t *testing.T, b blobs, readers map[string]*fakeMount, access service.SourceAccess) (libs, sets *service.KeptService) {
	t.Helper()
	root := t.TempDir()
	store, err := projects.NewDirStore(filepath.Join(root, "records"), filepath.Join(root, "uploads"), "uploads")
	if err != nil {
		t.Fatal(err)
	}
	mountsOf := func(_ context.Context, source string) ([]string, error) {
		if source == "github://acme/rules" {
			return []string{"rules"}, nil
		}
		return nil, nil
	}
	links := func(_ context.Context, name string) (service.MountReader, error) {
		if r, ok := readers[name]; ok {
			return r, nil
		}
		if name == "uploads" {
			return nil, service.ErrInvalidArgument
		}
		return nil, service.ErrNotFound
	}
	keep := func(dir, prefix, viewsDir string) *projects.DirKept {
		recs, err := records.NewDir(filepath.Join(root, dir))
		if err != nil {
			t.Fatal(err)
		}
		return projects.NewDirKept(recs, store.Blobs(), projects.ViewsRoot(filepath.Join(root, "uploads")), "uploads", prefix, viewsDir)
	}
	libs = service.NewLibraryKeeper(keep("libraries", "libraries/", "@libraries"), b.source).WithImporter(projects.KeptFromFolder).WithLinks(links, "uploads", access, mountsOf)
	sets = service.NewRuleSetKeeper(keep("rulesets", "rulesets/", "@rulesets"), b.source).WithImporter(projects.KeptFromFolder).WithLinks(links, "uploads", access, mountsOf)
	return libs, sets
}

// ruleSetsOver is the rule set keeper of keepersOver.
func ruleSetsOver(t *testing.T, b blobs, readers map[string]*fakeMount, access service.SourceAccess) *service.KeptService {
	t.Helper()
	_, sets := keepersOver(t, b, readers, access)
	return sets
}

// ruleNames lists a rule set's house rules.
func ruleNames(p *webapi.RuleSet) []string {
	var out []string
	for _, r := range p.GetConfig().GetNamingRules() {
		out = append(out, r.GetName())
	}
	return out
}

// A pack linked on a branch moves when a push names the branch, or a poll finds it moved, and a pack
// pinned at a tag stays where it was (agni issue 1801).
func TestARuleSetLinkedOnABranchMovesWithItAndAPinnedOneStays(t *testing.T) {
	b := blobs{}
	rules := &fakeMount{b: b, refs: map[string]string{"main": "c1", "v1": "c1"}, branches: map[string]bool{"main": true},
		files: map[string]map[string]string{"c1": rulesFolder(t, "signal-net-naming")}}
	keep := ruleSetsOver(t, b, map[string]*fakeMount{"rules": rules}, nil)
	svc := service.NewRuleSetService(keep)
	ctx := context.Background()

	house, err := svc.LinkRuleSet(ctx, &webapi.LinkRuleSetRequest{Source: &webapi.ArtifactSource{Mount: "rules", Path: "rules", Ref: "main"}})
	if err != nil {
		t.Fatalf("LinkPack: %v", err)
	}
	if house.GetName() != "rulesets/house" || !house.GetSource().GetFollow() || house.GetSource().GetVersion() != "c1" || house.GetSource().GetReadHash() == "" {
		t.Errorf("LinkPack = %s, source %v; want rulesets/house following main at c1", house.GetName(), house.GetSource())
	}
	if got := ruleNames(house); !slices.Equal(got, []string{"signal-net-naming"}) {
		t.Errorf("the linked pack's rules = %v; want the folder's one", got)
	}
	if !slices.ContainsFunc(house.GetFiles(), func(f *webapi.SnapshotFile) bool { return f.GetPath() == "profiles/can.yaml" }) {
		t.Errorf("the linked pack's files = %v; want the profile project.yaml names", house.GetFiles())
	}
	pinned, err := svc.LinkRuleSet(ctx, &webapi.LinkRuleSetRequest{RuleSetId: "pinned", Source: &webapi.ArtifactSource{Mount: "rules", Path: "rules", Ref: "v1"}})
	if err != nil || pinned.GetSource().GetFollow() {
		t.Fatalf("LinkPack at a tag = %v, %v; want it pinned", pinned.GetSource(), err)
	}

	rules.refs["main"] = "c2"
	rules.files["c2"] = rulesFolder(t, "signal-net-naming", "strict-net-naming")
	moves, err := keep.SourceChanged(ctx, mounts.Change{Source: "github://acme/rules", Ref: "main", RefKind: mounts.RefBranch, Version: "c2"})
	if err != nil || len(moves) != 1 || moves[0].Pack != "rulesets/house" || moves[0].From != "c1" || moves[0].To != "c2" {
		t.Errorf("SourceChanged for main at c2 = %+v, %v; want rulesets/house moved from c1 to c2", moves, err)
	}
	house, _ = svc.GetRuleSet(ctx, &webapi.GetRuleSetRequest{Name: "rulesets/house"})
	if got := ruleNames(house); house.GetSource().GetVersion() != "c2" || !slices.Equal(got, []string{"signal-net-naming", "strict-net-naming"}) {
		t.Errorf("after the push, rulesets/house is at %s with rules %v; want c2 with the new rule", house.GetSource().GetVersion(), got)
	}
	if p, _ := svc.GetRuleSet(ctx, &webapi.GetRuleSetRequest{Name: "rulesets/pinned"}); p.GetSource().GetVersion() != "c1" || len(ruleNames(p)) != 1 {
		t.Errorf("after the push, rulesets/pinned is at %s with %v; want it left at c1", p.GetSource().GetVersion(), ruleNames(p))
	}
	if again, err := keep.SourceChanged(ctx, mounts.Change{Source: "github://acme/rules", Ref: "main", RefKind: mounts.RefBranch, Version: "c2"}); err != nil || len(again) != 0 {
		t.Errorf("a redelivery of the same push = %+v, %v; want nothing moved", again, err)
	}
	if resp, err := svc.SyncRuleSet(ctx, &webapi.SyncRuleSetRequest{Name: "rulesets/house"}); err != nil || resp.GetChanged() || resp.GetToVersion() != "c2" {
		t.Errorf("SyncPack with main unmoved = %v, %v; want unchanged at c2", resp, err)
	}

	rules.refs["main"] = "c3"
	rules.files["c3"] = rulesFolder(t, "strict-net-naming")
	if moves, err := keep.PollSources(ctx); err != nil || len(moves) != 1 || moves[0].To != "c3" {
		t.Errorf("PollSources after main moved to c3 = %+v, %v; want rulesets/house moved", moves, err)
	}
	if got, err := keep.LinkedTo(ctx, "rules"); err != nil || !slices.Equal(got, []string{"rulesets/house", "rulesets/pinned"}) {
		t.Errorf("LinkedTo(rules) = %v, %v; want both packs, so the mount isn't deleted under them", got, err)
	}
}

// A linked pack takes its config and files from its source alone until it is unlinked, and
// unlinking keeps them as they are (agni issue 1801).
func TestALinkedRuleSetRefusesAPutUntilUnlinked(t *testing.T) {
	b := blobs{}
	rules := &fakeMount{b: b, refs: map[string]string{"main": "c1"}, branches: map[string]bool{"main": true},
		files: map[string]map[string]string{"c1": rulesFolder(t, "signal-net-naming")}}
	keep := ruleSetsOver(t, b, map[string]*fakeMount{"rules": rules}, nil)
	svc := service.NewRuleSetService(keep)
	ctx := context.Background()
	if _, err := svc.LinkRuleSet(ctx, &webapi.LinkRuleSetRequest{Source: &webapi.ArtifactSource{Mount: "rules", Path: "rules", Ref: "main"}}); err != nil {
		t.Fatal(err)
	}
	upload := b.files(map[string]string{"project.yaml": "name: house\nconventions:\n  name: house\n"})
	if _, err := svc.ImportRuleSetFiles(ctx, &webapi.ImportRuleSetFilesRequest{Files: upload}); !errors.Is(err, service.ErrFailedPrecondition) || !strings.Contains(err.Error(), "UnlinkRuleSet") {
		t.Errorf("ImportPackFiles over a linked pack = %v; want FAILED_PRECONDITION saying to unlink", err)
	}
	if _, err := svc.UpdateRuleSet(ctx, &webapi.UpdateRuleSetRequest{RuleSet: &webapi.RuleSet{Name: "rulesets/house", Config: &webapi.RuleSetConfig{}}}); !errors.Is(err, service.ErrFailedPrecondition) {
		t.Errorf("UpdatePack of a linked pack's config = %v; want FAILED_PRECONDITION", err)
	}
	if _, err := svc.LinkRuleSet(ctx, &webapi.LinkRuleSetRequest{Source: &webapi.ArtifactSource{Mount: "uploads", Path: "x"}}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("LinkPack from the uploads mount = %v; want INVALID_ARGUMENT", err)
	}
	if _, err := svc.LinkRuleSet(ctx, &webapi.LinkRuleSetRequest{Source: &webapi.ArtifactSource{Mount: "rules", Path: "rules", Ref: "nope"}}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("LinkPack at a ref the mount lacks = %v; want NOT_FOUND", err)
	}

	p, err := svc.UnlinkRuleSet(ctx, &webapi.UnlinkRuleSetRequest{Name: "rulesets/house"})
	if err != nil || p.GetSource().GetReadHash() != "" || !slices.Equal(ruleNames(p), []string{"signal-net-naming"}) {
		t.Errorf("UnlinkPack = %v with rules %v, %v; want no link and the same rules", p.GetSource(), ruleNames(p), err)
	}
	rules.refs["main"] = "c2"
	rules.files["c2"] = rulesFolder(t, "strict-net-naming")
	if moves, err := keep.SourceChanged(ctx, mounts.Change{Source: "github://acme/rules", Ref: "main", RefKind: mounts.RefBranch, Version: "c2"}); err != nil || len(moves) != 0 {
		t.Errorf("a push after the unlink = %+v, %v; want nothing moved", moves, err)
	}
	if _, err := svc.SyncRuleSet(ctx, &webapi.SyncRuleSetRequest{Name: "rulesets/house"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("SyncPack of an unlinked pack = %v; want INVALID_ARGUMENT", err)
	}
	if _, err := svc.ImportRuleSetFiles(ctx, &webapi.ImportRuleSetFilesRequest{Files: upload}); err != nil {
		t.Errorf("ImportPackFiles after the unlink: %v", err)
	}
}

// A pack linked from a private repo opens for a caller whose own connection reads the repo, and for
// nobody else, by name, in a listing, through its files, and after it is unlinked (agni issue 1801).
func TestALinkedRuleSetFromAPrivateRepoOpensOnlyForItsReaders(t *testing.T) {
	b := blobs{}
	rules := &fakeMount{b: b, refs: map[string]string{"main": "c1"}, branches: map[string]bool{"main": true},
		files: map[string]map[string]string{"c1": rulesFolder(t, "signal-net-naming")}}
	access := &fakeAccess{guarded: map[string]string{"rules": "github://acme/rules"}, readers: map[string][]string{"alice": {"github://acme/rules"}}}
	guard := service.NewAccessGuard(access, "uploads")
	keep := ruleSetsOver(t, b, map[string]*fakeMount{"rules": rules}, access).WithGuard(guard)
	svc := service.NewRuleSetService(keep)
	alice, bob := as("alice"), as("bob")

	house, err := svc.LinkRuleSet(alice, &webapi.LinkRuleSetRequest{Source: &webapi.ArtifactSource{Mount: "rules", Path: "rules", Ref: "main"}})
	if err != nil {
		t.Fatalf("alice links from a repo she can read: %v", err)
	}
	if got := house.GetSource().GetAccessSource(); got != "github://acme/rules" {
		t.Errorf("the pack's access source = %q; want the repo", got)
	}
	if _, err := svc.GetRuleSet(alice, &webapi.GetRuleSetRequest{Name: "rulesets/house"}); err != nil {
		t.Errorf("alice GetPack: %v", err)
	}
	denied := func(what string, err error) {
		t.Helper()
		if !errors.Is(err, service.ErrPermissionDenied) || !strings.Contains(err.Error(), "github://acme/rules") {
			t.Errorf("bob %s = %v; want permission denied naming github://acme/rules", what, err)
		}
	}
	_, err = svc.GetRuleSet(bob, &webapi.GetRuleSetRequest{Name: "rulesets/house"})
	denied("GetPack", err)
	_, err = service.ResolveKept(bob, keep, []string{"rulesets/house"})
	denied("ResolveKept, as a check under the pack reads it", err)
	_, err = svc.SyncRuleSet(bob, &webapi.SyncRuleSetRequest{Name: "rulesets/house"})
	denied("SyncPack", err)
	denied("DeletePack", second(svc.DeleteRuleSet(bob, &webapi.DeleteRuleSetRequest{Name: "rulesets/house"})))
	_, err = svc.LinkRuleSet(bob, &webapi.LinkRuleSetRequest{RuleSetId: "mine", Source: &webapi.ArtifactSource{Mount: "rules", Path: "rules", Ref: "main"}})
	denied("LinkPack from the repo", err)
	files, err := mounts.ParseURI(house.GetUri() + "/profiles/can.yaml")
	if err != nil {
		t.Fatal(err)
	}
	denied("reading the pack's profile by its URI", guard.URI(bob, files))
	if err := guard.URI(alice, files); err != nil {
		t.Errorf("alice reading the pack's profile by its URI = %v; want it read", err)
	}
	if list, err := svc.ListRuleSets(bob, &webapi.ListRuleSetsRequest{}); err != nil || len(list.GetRuleSets()) != 0 {
		t.Errorf("bob ListPacks = %v, %v; want the pack left out", list.GetRuleSets(), err)
	}
	if list, err := svc.ListRuleSets(alice, &webapi.ListRuleSetsRequest{}); err != nil || len(list.GetRuleSets()) != 1 {
		t.Errorf("alice ListPacks = %v, %v; want the pack", list.GetRuleSets(), err)
	}

	if _, err := svc.UnlinkRuleSet(alice, &webapi.UnlinkRuleSetRequest{Name: "rulesets/house"}); err != nil {
		t.Fatal(err)
	}
	_, err = svc.GetRuleSet(bob, &webapi.GetRuleSetRequest{Name: "rulesets/house"})
	denied("GetPack after alice unlinked it", err)
}
