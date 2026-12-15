package service

import (
	"context"
	"slices"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// linkedSet is a rule set linked from mount/folder at ref, as a link records its source.
func linkedSet(id, mount, folder, ref string) *storepb.KeptRecord {
	return &storepb.KeptRecord{Name: "rulesets/" + id, Source: &webapi.ArtifactSource{Mount: mount, Path: folder, Ref: ref, ReadHash: "sha256:x"}}
}

// A project a mounted folder declares applies the rule sets linked from that folder, at any ref and
// whether the link names the folder or its project.yaml, after its own default rule sets. A rule set
// linked from another mount, a sub-folder or a parent folder, or one that was uploaded or unlinked,
// is not applied. Unlinking or removing a rule set drops it at the next read, and the mounted
// project itself is never changed (agni issue 2599).
func TestAMountedProjectAppliesTheRuleSetsLinkedFromItsFolder(t *testing.T) {
	ctx := context.Background()
	store := &memProjects{projects: []*webapi.Project{
		{Name: "projects/gateway", Title: "Gateway", Uri: "mount://boards"},
		{Name: "projects/sensor", Title: "Sensor", Uri: "mount://boards/sensor", DefaultRuleSets: []string{"rulesets/team", "rulesets/pinned"}},
	}}
	sets := []*storepb.KeptRecord{
		linkedSet("root", "boards", "", ""),
		linkedSet("bydescriptor", "boards", "project.yaml", ""),
		linkedSet("pinned", "boards", "sensor", "v2"),
		linkedSet("sensor", "boards", "sensor/project.yaml", "main"),
		linkedSet("deeper", "boards", "sensor/sub", ""),
		linkedSet("elsewhere", "other", "", ""),
		linkedSet("othersensor", "other", "sensor", ""),
		{Name: "rulesets/uploaded"},
		{Name: "rulesets/unlinked", Source: &webapi.ArtifactSource{AccessSource: "github://acme/rules"}},
	}
	svc := NewProjectService(store).WithFolderRuleSets(func(context.Context) ([]*storepb.KeptRecord, error) { return sets, nil })

	want := map[string][]string{
		"projects/gateway": {"rulesets/bydescriptor", "rulesets/root"},
		"projects/sensor":  {"rulesets/team", "rulesets/pinned", "rulesets/sensor"},
	}
	check := func(when string, want map[string][]string) {
		t.Helper()
		got := 0
		for name, w := range want {
			p, err := svc.GetProject(ctx, &webapi.GetProjectRequest{Name: name})
			if err != nil || !slices.Equal(p.GetDefaultRuleSets(), w) {
				t.Errorf("%s: GetProject(%s) default rule sets = %v, %v; want %v", when, name, p.GetDefaultRuleSets(), err, w)
			}
			got++
		}
		list, err := svc.ListProjects(ctx, &webapi.ListProjectsRequest{})
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range list.GetProjects() {
			if !slices.Equal(p.GetDefaultRuleSets(), want[p.GetName()]) {
				t.Errorf("%s: ListProjects %s default rule sets = %v; want %v", when, p.GetName(), p.GetDefaultRuleSets(), want[p.GetName()])
			}
			got++
		}
		if got != 4 {
			t.Fatalf("%s: checked %d answers; want 2 from GetProject and 2 from ListProjects", when, got)
		}
	}
	check("linked", want)

	// The store's own project is unchanged, so a read never writes into the mounted one.
	if d := store.projects[1].GetDefaultRuleSets(); !slices.Equal(d, []string{"rulesets/team", "rulesets/pinned"}) {
		t.Errorf("the mounted project's own default rule sets = %v; want them unchanged", d)
	}

	// Unlinking keeps the rule set and drops its source, and removing it drops the record.
	sets[1].Source = nil
	sets = slices.DeleteFunc(sets, func(r *storepb.KeptRecord) bool { return r.GetName() == "rulesets/sensor" })
	check("after an unlink and a removal", map[string][]string{
		"projects/gateway": {"rulesets/root"},
		"projects/sensor":  {"rulesets/team", "rulesets/pinned"},
	})
}

// A ProjectService given no rule sets serves a mounted project as its folder declares it.
func TestAMountedProjectWithoutRuleSetsIsAsDeclared(t *testing.T) {
	p, err := NewProjectService(fixtureStore()).GetProject(context.Background(), &webapi.GetProjectRequest{Name: "projects/gateway"})
	if err != nil || len(p.GetDefaultRuleSets()) != 0 {
		t.Errorf("GetProject = %v, %v; want no default rule sets", p.GetDefaultRuleSets(), err)
	}
}
