package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/mountset"
)

// servedTutorial serves a copy of the tutorial project as the mount tut, with --store, --uploads and
// the bootstrap from agni issue 2599, which links the folder as a library and a rule set. It returns
// the server's URL and the copy, which a push writes its series into.
func servedTutorial(t *testing.T) (url, tut string) {
	t.Helper()
	dir := t.TempDir()
	tut = filepath.Join(dir, "tut")
	if err := os.CopyFS(tut, os.DirFS("../../examples/tutorial-project")); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "bootstrap.yaml")
	if err := os.WriteFile(file, []byte(`prune: false
libraries:
  - {id: gateway, title: Sample Board review project, link: tut}
rule_sets:
  - {id: gateway, title: Sample Board review project, link: tut}
`), 0o600); err != nil {
		t.Fatal(err)
	}
	plan, err := readBootstrap(file)
	if err != nil {
		t.Fatal(err)
	}
	url = serveViewer(t, viewerOpts{
		store: testStore(t, filepath.Join(dir, "store")), uploadsDir: filepath.Join(dir, "uploads"), apiOnly: true, uploadMaxBytes: 1 << 26,
		extraMounts: []mounts.Mount{mountset.Folder("tut", tut)}, bootstrap: plan,
	})
	if body := waitReadyz(t, url, http.StatusOK); body != "ok\n" {
		t.Fatalf("/readyz = %q; want the bootstrap applied", body)
	}
	return url, tut
}

// checklistsOf lists the checklists of the stored design, as the viewer's Review drawer and the MCP
// checklists tool list them: an ingest of the design by name, then ListChecklists on the snapshot.
func checklistsOf(t *testing.T, url, design string) (project string, names []string) {
	t.Helper()
	ctx := context.Background()
	snap, err := ingestByName(ctx, webapiconnect.NewSnapshotServiceClient(http.DefaultClient, url), design)
	if err != nil {
		t.Fatalf("ingest %s: %v", design, err)
	}
	resp, err := webapiconnect.NewReviewServiceClient(http.DefaultClient, url).ListChecklists(ctx, &webapi.ListChecklistsRequest{Snapshot: snap.GetName()})
	if err != nil {
		t.Fatalf("ListChecklists %s: %v", design, err)
	}
	for _, c := range resp.GetChecklists() {
		names = append(names, c.GetName())
	}
	return resp.GetProject(), names
}

// A board pushed into the project its folder's project.yaml declares gets that folder's checklist,
// because the project applies the rule set the bootstrap links from the folder (agni issue 2599).
func TestAPushIntoAMountedFoldersProjectGetsItsChecklist(t *testing.T) {
	url, tut := servedTutorial(t)
	out, err := runDesigns(t, url, "push", filepath.Join(tut, "boards", "gateway"), "--project", "gateway", "--yes")
	if err != nil {
		t.Fatalf("designs push --project gateway: %v\n%s", err, out)
	}
	p, err := webapiconnect.NewProjectServiceClient(http.DefaultClient, url).GetProject(context.Background(), &webapi.GetProjectRequest{Name: "projects/gateway"})
	if err != nil || !slices.Equal(p.GetDefaultRuleSets(), []string{"rulesets/gateway"}) {
		t.Errorf("projects/gateway default rule sets = %v, %v; want rulesets/gateway, the rule set linked from its folder", p.GetDefaultRuleSets(), err)
	}
	project, names := checklistsOf(t, url, "designs/gateway")
	if len(names) == 0 || names[0] != "review" || !slices.Contains(names, "house") {
		t.Errorf("checklists of designs/gateway = %v in %q; want review first, then house\npush printed:\n%s", names, project, out)
	}
}

// seriesProject is the project the series of the stored design sits in.
func seriesProject(t *testing.T, url, design string) string {
	t.Helper()
	ctx := context.Background()
	d, err := webapiconnect.NewDesignServiceClient(http.DefaultClient, url).GetDesign(ctx, &webapi.GetDesignRequest{Name: design})
	if err != nil {
		t.Fatalf("GetDesign %s: %v", design, err)
	}
	s, err := webapiconnect.NewProjectServiceClient(http.DefaultClient, url).GetSeries(ctx, &webapi.GetSeriesRequest{Name: d.GetSeries()})
	if err != nil {
		t.Fatalf("GetSeries %s: %v", d.GetSeries(), err)
	}
	return s.GetProject()
}

// Two boards from the folder, one pushed with --project and one without, in either order, sit in the
// one project the folder declares, and the server lists one project of its title. Each board gets
// the folder's checklist (agni issue 2599).
func TestPushesWithAndWithoutProjectLeaveOneProject(t *testing.T) {
	for name, order := range map[string][2][]string{
		"--project first": {{"--project", "gateway"}, nil},
		"--project last":  {nil, {"--project", "gateway"}},
	} {
		t.Run(name, func(t *testing.T) {
			url, tut := servedTutorial(t)
			for i, board := range []string{"gateway", "gateway-rev-b"} {
				// gateway-rev-b's design.yaml names gateway's series, so it starts a series of its own.
				args := append([]string{"push", filepath.Join(tut, "boards", board), "--yes", "--new-series"}, order[i]...)
				if out, err := runDesigns(t, url, args...); err != nil {
					t.Fatalf("designs %v: %v\n%s", args, err, out)
				}
			}
			list, err := webapiconnect.NewProjectServiceClient(http.DefaultClient, url).ListProjects(context.Background(), &webapi.ListProjectsRequest{Filter: `title = "Sample Board review project"`})
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, p := range list.GetProjects() {
				names = append(names, p.GetName())
			}
			if !slices.Equal(names, []string{"projects/gateway"}) {
				t.Errorf("projects titled Sample Board review project = %v; want projects/gateway alone", names)
			}
			for _, d := range []string{"designs/gateway", "designs/gateway-rev-b"} {
				if p := seriesProject(t, url, d); p != "projects/gateway" {
					t.Errorf("%s's series sits in %q; want projects/gateway", d, p)
				}
				if _, lists := checklistsOf(t, url, d); len(lists) == 0 || lists[0] != "review" {
					t.Errorf("checklists of %s = %v; want review first", d, lists)
				}
			}
		})
	}
}

// A push with no --project puts a new series in the project whose id its project.yaml declares when
// that project applies the rule set, even when another project applying it is listed first (agni
// issue 2599).
func TestPushPrefersTheProjectItsProjectYAMLDeclares(t *testing.T) {
	url, tut := servedTutorial(t)
	if _, err := webapiconnect.NewProjectServiceClient(http.DefaultClient, url).CreateProject(context.Background(), &webapi.CreateProjectRequest{
		ProjectId: "aaa", Project: &webapi.Project{Title: "Another team", DefaultRuleSets: []string{"rulesets/gateway"}},
	}); err != nil {
		t.Fatal(err)
	}
	if out, err := runDesigns(t, url, "push", filepath.Join(tut, "boards", "gateway"), "--yes"); err != nil {
		t.Fatalf("designs push: %v\n%s", err, out)
	}
	if p := seriesProject(t, url, "designs/gateway"); p != "projects/gateway" {
		t.Errorf("the new series sits in %q; want projects/gateway, which its project.yaml declares, over projects/aaa", p)
	}
}
