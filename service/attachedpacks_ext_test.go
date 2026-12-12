package service_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// A design's attached packs are its project's default packs, then its own (agni issue 2433). Its
// project is the one its series names, and a pack named twice stays where the project put it.
func TestADesignsAttachedPacksAreItsProjectsThenItsOwn(t *testing.T) {
	svc, projects, _, _ := seriesDesigns(t)
	ctx := context.Background()
	p, err := projects.CreateProject(ctx, &webapi.CreateProjectRequest{Project: &webapi.Project{Title: "Lab", DefaultPacks: []string{"packs/house", "packs/team"}}})
	if err != nil {
		t.Fatal(err)
	}
	s, err := projects.CreateSeries(ctx, &webapi.CreateSeriesRequest{Series: &webapi.Series{Title: "DV0", Project: p.GetName()}})
	if err != nil {
		t.Fatal(err)
	}
	d := save(t, svc, &webapi.Design{Series: s.GetName(), Packs: []string{"packs/team", "packs/esd"}})
	got, err := svc.AttachedPacks(ctx, s.GetName()+"@1")
	if want := []string{"packs/house", "packs/team", "packs/esd"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("AttachedPacks(%s@1) = %v, %v; want %v", s.GetName(), got, err, want)
	}
	if _, err := projects.UpdateProject(ctx, &webapi.UpdateProjectRequest{Project: &webapi.Project{Name: p.GetName(), DefaultPacks: []string{"packs/house2"}}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"default_packs"}}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := svc.AttachedPacks(ctx, d.GetName()); !slices.Equal(got, []string{"packs/house2", "packs/team", "packs/esd"}) {
		t.Errorf("AttachedPacks after the project's packs changed = %v; want packs/house2 first", got)
	}
	alone := save(t, svc, &webapi.Design{Packs: []string{"packs/esd"}})
	if got, _ := svc.AttachedPacks(ctx, alone.GetName()); !slices.Equal(got, []string{"packs/esd"}) {
		t.Errorf("AttachedPacks of a design in global = %v; want its own alone, since global names no packs", got)
	}
}

// A new revision starts with its predecessor's packs and intent, as it starts with its artifacts, and
// records when its packs changed (agni issue 2433).
func TestANewRevisionCopiesItsPredecessorsPacksAndIntent(t *testing.T) {
	svc, _, dv0, dv1 := seriesDesigns(t)
	ctx := context.Background()
	intent := &configpb.DesignIntent{Components: map[string]*configpb.ComponentIntent{"J1": {Exposure: "internal"}}}
	d1 := save(t, svc, &webapi.Design{Series: dv0, Packs: []string{"packs/team"}, Config: &webapi.AnalysisConfig{Intent: intent}})
	if d1.GetPacksUpdateTime() == nil {
		t.Errorf("@1 made with packs has no packs_update_time")
	}
	d2 := save(t, svc, &webapi.Design{Series: dv0})
	if !slices.Equal(d2.GetPacks(), []string{"packs/team"}) || d2.GetConfig().GetIntent().GetComponents()["J1"].GetExposure() != "internal" || d2.GetPacksUpdateTime() == nil {
		t.Errorf("@2 = packs %v, intent %v, packs time %v; want @1's packs and intent, and a time", d2.GetPacks(), d2.GetConfig().GetIntent(), d2.GetPacksUpdateTime())
	}
	if d3 := save(t, svc, &webapi.Design{Series: dv0, Packs: []string{"packs/esd"}}); !slices.Equal(d3.GetPacks(), []string{"packs/esd"}) {
		t.Errorf("@3 naming its own packs = %v; want them, not @2's", d3.GetPacks())
	}
	if e1 := save(t, svc, &webapi.Design{Series: dv1, Predecessor: d1.GetName()}); !slices.Equal(e1.GetPacks(), []string{"packs/team"}) {
		t.Errorf("DV1 @1 after DV0 @1 = packs %v; want DV0 @1's, across series", e1.GetPacks())
	}
	before := d2.GetPacksUpdateTime().AsTime()
	up, err := svc.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: d2.GetName(), Title: "renamed"}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}}})
	if err != nil || !up.GetPacksUpdateTime().AsTime().Equal(before) {
		t.Errorf("a title change moved packs_update_time from %v to %v, %v; want it kept", before, up.GetPacksUpdateTime(), err)
	}
}

// A batch attaches a pack to every revision of a series, and refuses the whole batch when one request
// is wrong, before it writes anything (agni issue 2433).
func TestABatchUpdateAttachesAPackToEveryRevision(t *testing.T) {
	svc, _, dv0, _ := seriesDesigns(t)
	ctx := context.Background()
	var reqs []*webapi.UpdateDesignRequest
	mask := &fieldmaskpb.FieldMask{Paths: []string{"packs"}}
	for range 3 {
		d := save(t, svc, &webapi.Design{Series: dv0})
		reqs = append(reqs, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: d.GetName(), Packs: []string{"packs/esd"}}, UpdateMask: mask})
	}
	bad := append(slices.Clone(reqs), &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: "designs/none", Packs: []string{"packs/esd"}}, UpdateMask: mask})
	if _, err := svc.BatchUpdateDesigns(ctx, &webapi.BatchUpdateDesignsRequest{Requests: bad}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("a batch naming a missing design = %v; want ErrNotFound", err)
	}
	if d, _ := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: dv0 + "@1"}); len(d.GetPacks()) != 0 {
		t.Errorf("@1 after a refused batch = packs %v; want none, since nothing is written until every request checks", d.GetPacks())
	}
	dup := []*webapi.UpdateDesignRequest{reqs[0], reqs[0]}
	if _, err := svc.BatchUpdateDesigns(ctx, &webapi.BatchUpdateDesignsRequest{Requests: dup}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a batch naming one design twice = %v; want ErrInvalidArgument", err)
	}
	resp, err := svc.BatchUpdateDesigns(ctx, &webapi.BatchUpdateDesignsRequest{Requests: reqs})
	if err != nil || len(resp.GetDesigns()) != 3 {
		t.Fatalf("BatchUpdateDesigns = %v, %v; want three designs", resp, err)
	}
	for i, d := range resp.GetDesigns() {
		if !slices.Equal(d.GetPacks(), []string{"packs/esd"}) || d.GetPacksUpdateTime() == nil || d.GetRevision() != int32(i+1) {
			t.Errorf("design %d = @%d packs %v at %v; want @%d with packs/esd and a time, in request order", i, d.GetRevision(), d.GetPacks(), d.GetPacksUpdateTime(), i+1)
		}
	}
}
