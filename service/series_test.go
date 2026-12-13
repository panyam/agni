package service

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

var assignedSeries = regexp.MustCompile(`^series/s[a-z2-7]{7}$`)

// seriesService is a ProjectService keeping projects and series in memory, over the fixture's
// mounted projects.
func seriesService() *ProjectService {
	return NewProjectService(fixtureStore()).WithRecords(NewMemProjectRecords()).WithSeries(NewMemSeriesRecords())
}

func TestASeriesIsCreatedRenamedListedAndDeleted(t *testing.T) {
	ctx := context.Background()
	svc := seriesService()
	p, err := svc.CreateProject(ctx, &webapi.CreateProjectRequest{Project: &webapi.Project{Title: "MotherBoard"}})
	if err != nil {
		t.Fatal(err)
	}
	dv0, err := svc.CreateSeries(ctx, &webapi.CreateSeriesRequest{Series: &webapi.Series{Title: "DV0", Project: p.GetName()}})
	if err != nil {
		t.Fatal(err)
	}
	if !assignedSeries.MatchString(dv0.GetName()) || dv0.GetTitle() != "DV0" || dv0.GetProject() != p.GetName() || dv0.GetLatestRevision() != 0 {
		t.Errorf("created %+v, want a series/s... name titled DV0 in %s with no revisions", dv0, p.GetName())
	}
	renamed, err := svc.UpdateSeries(ctx, &webapi.UpdateSeriesRequest{Series: &webapi.Series{Name: dv0.GetName(), Title: "DV0 EVT"}})
	if err != nil || renamed.GetName() != dv0.GetName() || renamed.GetTitle() != "DV0 EVT" {
		t.Errorf("UpdateSeries(title) = %+v, %v; want the same name titled DV0 EVT", renamed, err)
	}
	if got, err := svc.GetSeries(ctx, &webapi.GetSeriesRequest{Name: dv0.GetName()}); err != nil || got.GetTitle() != "DV0 EVT" || got.GetProject() != p.GetName() {
		t.Errorf("GetSeries after the rename = %+v, %v", got, err)
	}
	other, err := svc.CreateSeries(ctx, &webapi.CreateSeriesRequest{Series: &webapi.Series{Title: "RAM controller"}})
	if err != nil {
		t.Fatal(err)
	}
	for filter, want := range map[string][]string{
		``:                                  {dv0.GetName(), other.GetName()},
		`project = "` + p.GetName() + `"`:   {dv0.GetName()},
		`title = "DV0 EVT"`:                 {dv0.GetName()},
		`title = "DV0"`:                     nil,
		`project = "` + GlobalProject + `"`: {other.GetName()},
	} {
		list, err := svc.ListSeries(ctx, &webapi.ListSeriesRequest{Filter: filter})
		if err != nil {
			t.Fatalf("ListSeries(%q): %v", filter, err)
		}
		var got []string
		for _, s := range list.GetSeries() {
			got = append(got, s.GetName())
		}
		if !sameSet(got, want) {
			t.Errorf("ListSeries(%q) = %v, want %v", filter, got, want)
		}
	}
	if _, err := svc.DeleteSeries(ctx, &webapi.DeleteSeriesRequest{Name: dv0.GetName()}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetSeries(ctx, &webapi.GetSeriesRequest{Name: dv0.GetName()}); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetSeries after delete = %v, want ErrNotFound", err)
	}
}

func TestASeriesWithNoProjectGoesIntoTheGlobalProject(t *testing.T) {
	ctx := context.Background()
	svc := seriesService()
	s, err := svc.CreateSeries(ctx, &webapi.CreateSeriesRequest{Series: &webapi.Series{Title: "Jetson"}})
	if err != nil {
		t.Fatal(err)
	}
	if s.GetProject() != GlobalProject {
		t.Errorf("project = %q, want %s", s.GetProject(), GlobalProject)
	}
	if g, err := svc.GetProject(ctx, &webapi.GetProjectRequest{Name: GlobalProject}); err != nil || g.GetTitle() != "Global" {
		t.Errorf("GetProject(global) = %+v, %v; want the project the first series made", g, err)
	}
	if _, err := svc.CreateSeries(ctx, &webapi.CreateSeriesRequest{Series: &webapi.Series{Title: "Glasgow"}}); err != nil {
		t.Errorf("a second series in global = %v, want it to join the project the first made", err)
	}
}

func TestASeriesRefusesWhatItCannotDo(t *testing.T) {
	ctx := context.Background()
	svc := seriesService()
	p, err := svc.CreateProject(ctx, &webapi.CreateProjectRequest{ProjectId: "mb"})
	if err != nil {
		t.Fatal(err)
	}
	s, err := svc.CreateSeries(ctx, &webapi.CreateSeriesRequest{SeriesId: "dv0", Series: &webapi.Series{Project: p.GetName()}})
	if err != nil || s.GetName() != "series/dv0" {
		t.Fatalf("CreateSeries with a given id = %+v, %v", s, err)
	}
	if _, err := svc.series.Update(ctx, "dv0", func(r *SeriesRecord) error {
		r.Latest, r.Revisions = 1, []SeriesRevision{{N: 1, Design: "designs/d1"}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		what string
		err  error
		want error
	}{
		{"a given id taken", second(svc.CreateSeries(ctx, &webapi.CreateSeriesRequest{SeriesId: "dv0"})), ErrAlreadyExists},
		{"a malformed id", second(svc.CreateSeries(ctx, &webapi.CreateSeriesRequest{SeriesId: "DV0"})), ErrInvalidArgument},
		{"a project the server lacks", second(svc.CreateSeries(ctx, &webapi.CreateSeriesRequest{Series: &webapi.Series{Project: "projects/none"}})), ErrNotFound},
		{"a malformed name", second(svc.GetSeries(ctx, &webapi.GetSeriesRequest{Name: "projects/mb/series/dv0"})), ErrInvalidArgument},
		{"a series that holds a design", second(svc.DeleteSeries(ctx, &webapi.DeleteSeriesRequest{Name: "series/dv0"})), ErrFailedPrecondition},
		{"a project a series names", second(svc.DeleteProject(ctx, &webapi.DeleteProjectRequest{Name: "projects/mb"})), ErrFailedPrecondition},
		{"an unsupported filter", second(svc.ListSeries(ctx, &webapi.ListSeriesRequest{Filter: `latest_revision = 1`})), ErrInvalidArgument},
		{"a field that never changes", second(svc.UpdateSeries(ctx, &webapi.UpdateSeriesRequest{Series: &webapi.Series{Name: "series/dv0"}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"latest_revision"}}})), ErrInvalidArgument},
		{"no series store", second(NewProjectService(nil).WithRecords(NewMemProjectRecords()).CreateSeries(ctx, &webapi.CreateSeriesRequest{})), ErrFailedPrecondition},
	} {
		if !errors.Is(tc.err, tc.want) {
			t.Errorf("%s: %v, want %v", tc.what, tc.err, tc.want)
		}
	}
	if _, err := svc.DeleteSeries(ctx, &webapi.DeleteSeriesRequest{Name: "series/dv0"}); err == nil || !strings.Contains(err.Error(), "designs/d1") {
		t.Errorf("the refused delete says %v, want it to name designs/d1", err)
	}
}

func TestListProjectsFindsAProjectByTitle(t *testing.T) {
	ctx := context.Background()
	svc := seriesService()
	p, err := svc.CreateProject(ctx, &webapi.CreateProjectRequest{Project: &webapi.Project{Title: "MotherBoard"}})
	if err != nil {
		t.Fatal(err)
	}
	list, err := svc.ListProjects(ctx, &webapi.ListProjectsRequest{Filter: `title = "MotherBoard"`})
	if err != nil || len(list.GetProjects()) != 1 || list.GetProjects()[0].GetName() != p.GetName() {
		t.Errorf("ListProjects(title) = %v, %v; want only %s", list.GetProjects(), err, p.GetName())
	}
}

func second[T any](_ T, err error) error { return err }

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := map[string]int{}
	for _, s := range a {
		seen[s]++
	}
	for _, s := range b {
		seen[s]--
	}
	for _, n := range seen {
		if n != 0 {
			return false
		}
	}
	return true
}
