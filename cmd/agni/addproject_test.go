package main

import (
	"context"
	"net/http"
	"path/filepath"
	"slices"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// projectsTitled lists the names of the projects the server lists with title.
func projectsTitled(t *testing.T, url, title string) []string {
	t.Helper()
	list, err := webapiconnect.NewProjectServiceClient(http.DefaultClient, url).ListProjects(context.Background(), &webapi.ListProjectsRequest{Filter: `title = "` + title + `"`})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range list.GetProjects() {
		names = append(names, p.GetName())
	}
	return names
}

// agni designs add of the tutorial's boards puts their series in the project the mounted folder
// declares, which applies the rule set linked from it, and makes no second project of its title. Each
// added design gets the folder's checklist (agni issue 2603).
func TestDesignsAddLeavesOneProject(t *testing.T) {
	url, _ := servedTutorial(t)
	if out, err := runDesigns(t, url, "add", "tut/boards", "--yes"); err != nil {
		t.Fatalf("designs add tut/boards --yes: %v\n%s", err, out)
	}
	if d, s := countDesignsAndSeries(t, url); d != 2 || s != 2 {
		t.Fatalf("designs add kept %d designs and %d series; want two of each", d, s)
	}
	if names := projectsTitled(t, url, "Sample Board review project"); !slices.Equal(names, []string{"projects/gateway"}) {
		t.Errorf("projects titled Sample Board review project = %v; want projects/gateway alone", names)
	}
	checked := 0
	for _, d := range []string{"designs/gateway", "designs/gateway-rev-b"} {
		if p := seriesProject(t, url, d); p != "projects/gateway" {
			t.Errorf("%s's series sits in %q; want projects/gateway", d, p)
		}
		if _, lists := checklistsOf(t, url, d); len(lists) == 0 || lists[0] != "review" {
			t.Errorf("checklists of %s = %v; want review first", d, lists)
		}
		checked++
	}
	if checked != 2 {
		t.Fatalf("checked %d designs; want 2", checked)
	}
}

// With two projects applying the rule set, agni designs add puts a new series in the one whose id
// the folder's project.yaml declares, even when the other is listed first, as push does (agni issues
// 2599, 2603).
func TestDesignsAddPrefersTheProjectItsProjectYAMLDeclares(t *testing.T) {
	url, _ := servedTutorial(t)
	if _, err := webapiconnect.NewProjectServiceClient(http.DefaultClient, url).CreateProject(context.Background(), &webapi.CreateProjectRequest{
		ProjectId: "aaa", Project: &webapi.Project{Title: "Another team", DefaultRuleSets: []string{"rulesets/gateway"}},
	}); err != nil {
		t.Fatal(err)
	}
	if out, err := runDesigns(t, url, "add", "tut/boards", "--only", "gateway"); err != nil {
		t.Fatalf("designs add --only gateway: %v\n%s", err, out)
	}
	if p := seriesProject(t, url, "designs/gateway"); p != "projects/gateway" {
		t.Errorf("the new series sits in %q; want projects/gateway, which its project.yaml declares, over projects/aaa", p)
	}
}

// A board pushed and another added, in either order, sit in the one project the folder declares, and
// the server lists one project of its title (agni issue 2603).
func TestPushAndDesignsAddLeaveOneProject(t *testing.T) {
	for name, pushFirst := range map[string]bool{"push first": true, "add first": false} {
		t.Run(name, func(t *testing.T) {
			url, tut := servedTutorial(t)
			push := func() {
				// gateway's design.yaml names a series the server lacks, so it starts one of its own.
				if out, err := runDesigns(t, url, "push", filepath.Join(tut, "boards", "gateway"), "--yes", "--new-series"); err != nil {
					t.Fatalf("designs push gateway: %v\n%s", err, out)
				}
			}
			add := func() {
				if out, err := runDesigns(t, url, "add", "tut/boards", "--only", "gateway-rev-b"); err != nil {
					t.Fatalf("designs add --only gateway-rev-b: %v\n%s", err, out)
				}
			}
			if pushFirst {
				push()
				add()
			} else {
				add()
				push()
			}
			if d, s := countDesignsAndSeries(t, url); d != 2 || s != 2 {
				t.Fatalf("the server keeps %d designs and %d series; want two of each", d, s)
			}
			if names := projectsTitled(t, url, "Sample Board review project"); !slices.Equal(names, []string{"projects/gateway"}) {
				t.Errorf("projects titled Sample Board review project = %v; want projects/gateway alone", names)
			}
			for _, d := range []string{"designs/gateway", "designs/gateway-rev-b"} {
				if p := seriesProject(t, url, d); p != "projects/gateway" {
					t.Errorf("%s's series sits in %q; want projects/gateway", d, p)
				}
			}
		})
	}
}
