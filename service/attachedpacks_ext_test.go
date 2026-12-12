package service_test

import (
	"context"
	"slices"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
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
