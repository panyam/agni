package service_test

import (
	"context"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/service"
)

// A store written before series holds labels for series, or none. Moving it keeps every id, makes
// one series a label, numbers each in order, and gives a design with no label a series of its own
// (agni issue 2435).
func TestDesignsStoredBeforeSeriesMoveIntoSeries(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	store, err := projects.NewDirStore(filepath.Join(root, "records"), filepath.Join(root, "uploads"), "uploads")
	if err != nil {
		t.Fatal(err)
	}
	for id, rec := range map[string]service.DesignRecord{
		"bb-1.1.2": {Series: "jetson"},
		"bb-1.1.3": {Series: "jetson"},
		"mb-dv0":   {Series: "DV0"},
		"solo":     {Title: "Solo"},
		"shared":   {Series: "lab"},
	} {
		if _, err := store.CreateDesign(ctx, id, rec); err != nil {
			t.Fatal(err)
		}
	}
	projectRecs := service.NewMemProjectRecords()
	for _, id := range []string{"bench", "a", "b"} {
		if err := projectRecs.Create(ctx, id, &webapi.Project{Name: service.ProjectName(id)}); err != nil {
			t.Fatal(err)
		}
	}
	listed := map[string][]string{
		"designs/bb-1.1.2": {"projects/bench"},
		"designs/bb-1.1.3": {"projects/bench"},
		"designs/shared":   {"projects/a", "projects/b"},
	}
	series := service.NewMemSeriesRecords()
	m, err := service.MoveIntoSeries(ctx, store, series, projectRecs, listed)
	if err != nil {
		t.Fatal(err)
	}
	if m.Moved != 5 || len(m.Made) != 4 || !slices.Equal(m.Unsure, []string{"designs/shared"}) {
		t.Errorf("move = %d moved, made %v, unsure %v; want 5 moved into 4 series, and designs/shared unsure", m.Moved, m.Made, m.Unsure)
	}
	design := func(id string) *webapi.Design {
		t.Helper()
		d, err := store.Design(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	b2, b3 := design("bb-1.1.2"), design("bb-1.1.3")
	if b2.GetSeries() != "series/jetson" || b2.GetRevision() != 1 || b2.GetPredecessor() != "" ||
		b3.GetSeries() != "series/jetson" || b3.GetRevision() != 2 || b3.GetPredecessor() != "designs/bb-1.1.2" {
		t.Errorf("bb-1.1.2 = %s@%d after %q, bb-1.1.3 = %s@%d after %q; want series/jetson @1, then @2 after bb-1.1.2",
			b2.GetSeries(), b2.GetRevision(), b2.GetPredecessor(), b3.GetSeries(), b3.GetRevision(), b3.GetPredecessor())
	}
	jetson, err := series.Get(ctx, "jetson")
	if err != nil || jetson.Title != "jetson" || jetson.Project != "projects/bench" || jetson.Latest != 2 {
		t.Errorf("series/jetson = %+v, %v; want titled jetson in projects/bench, at revision 2", jetson, err)
	}
	assigned := regexp.MustCompile(`^series/s[a-z2-7]{7}$`)
	for id, title := range map[string]string{"mb-dv0": "DV0", "solo": "Solo"} {
		d := design(id)
		sid, _ := service.SeriesID(d.GetSeries())
		s, err := series.Get(ctx, sid)
		if !assigned.MatchString(d.GetSeries()) || d.GetRevision() != 1 || err != nil || s.Title != title || s.Project != service.GlobalProject {
			t.Errorf("%s = %s@%d in %+v, %v; want @1 of a fresh series titled %s in %s", id, d.GetSeries(), d.GetRevision(), s, err, title, service.GlobalProject)
		}
	}
	if s, err := series.Get(ctx, "lab"); err != nil || s.Project != service.GlobalProject {
		t.Errorf("series/lab, whose design two projects list = %+v, %v; want it in %s", s, err, service.GlobalProject)
	}
	if _, err := projectRecs.Get(ctx, "global"); err != nil {
		t.Errorf("projects/global = %v; want the move to have made it", err)
	}
	again, err := service.MoveIntoSeries(ctx, store, series, projectRecs, listed)
	if err != nil || again.Moved != 0 || len(again.Made) != 0 {
		t.Errorf("a second move = %+v, %v; want nothing moved or made", again, err)
	}
}

// A move cut short after a design joined its series, and before the design's record said so, numbers
// the design once when it runs again.
func TestAMoveRunAgainNumbersADesignOnce(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	store, err := projects.NewDirStore(filepath.Join(root, "records"), filepath.Join(root, "uploads"), "uploads")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateDesign(ctx, "bb", service.DesignRecord{Series: "jetson"}); err != nil {
		t.Fatal(err)
	}
	series := service.NewMemSeriesRecords()
	if err := series.Create(ctx, "jetson", &service.SeriesRecord{Title: "jetson", Project: service.GlobalProject, Latest: 1,
		Revisions: []service.SeriesRevision{{N: 1, Design: "designs/bb"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.MoveIntoSeries(ctx, store, series, service.NewMemProjectRecords(), nil); err != nil {
		t.Fatal(err)
	}
	s, err := series.Get(ctx, "jetson")
	d, derr := store.Design(ctx, "bb")
	if err != nil || derr != nil || s.Latest != 1 || len(s.Revisions) != 1 || d.GetRevision() != 1 || d.GetSeries() != "series/jetson" {
		t.Errorf("after the move ran again: series %+v, %v; design %s@%d, %v; want bb @1 of series/jetson once", s, err, d.GetSeries(), d.GetRevision(), derr)
	}
}
