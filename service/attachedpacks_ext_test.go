package service_test

import (
	"context"
	"slices"
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// A design reads under its own libraries, then its project's default rule sets (agni issues 2433,
// 2451). Its project is the one its series names, and without defaults it reads under its libraries
// alone.
func TestADesignReadsUnderItsLibrariesThenItsProjectsRuleSets(t *testing.T) {
	svc, projects, _, _ := seriesDesigns(t)
	ctx := context.Background()
	p, err := projects.CreateProject(ctx, &webapi.CreateProjectRequest{Project: &webapi.Project{Title: "Lab", DefaultRuleSets: []string{"rulesets/house", "rulesets/team"}}})
	if err != nil {
		t.Fatal(err)
	}
	s, err := projects.CreateSeries(ctx, &webapi.CreateSeriesRequest{Series: &webapi.Series{Title: "DV0", Project: p.GetName()}})
	if err != nil {
		t.Fatal(err)
	}
	d := save(t, svc, &webapi.Design{Series: s.GetName(), Libraries: []string{"libraries/mb", "libraries/esd"}})
	got, err := svc.AttachedPacks(ctx, s.GetName()+"@1", true)
	if want := []string{"libraries/mb", "libraries/esd", "rulesets/house", "rulesets/team"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("AttachedPacks(%s@1) = %v, %v; want %v", s.GetName(), got, err, want)
	}
	if got, _ := svc.AttachedPacks(ctx, d.GetName(), false); !slices.Equal(got, []string{"libraries/mb", "libraries/esd"}) {
		t.Errorf("AttachedPacks without defaults = %v; want the design's libraries alone", got)
	}
	if _, err := projects.UpdateProject(ctx, &webapi.UpdateProjectRequest{Project: &webapi.Project{Name: p.GetName(), DefaultRuleSets: []string{"rulesets/house2"}}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"default_rule_sets"}}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := svc.AttachedPacks(ctx, d.GetName(), true); !slices.Equal(got, []string{"libraries/mb", "libraries/esd", "rulesets/house2"}) {
		t.Errorf("AttachedPacks after the project's rule sets changed = %v; want rulesets/house2 after the libraries", got)
	}
	alone := save(t, svc, &webapi.Design{Libraries: []string{"libraries/esd"}})
	if got, _ := svc.AttachedPacks(ctx, alone.GetName(), true); !slices.Equal(got, []string{"libraries/esd"}) {
		t.Errorf("AttachedPacks of a design in global = %v; want its own alone, since global names no rule sets", got)
	}
}

// A new revision starts with its predecessor's libraries and intent, as it starts with its
// artifacts, and records when its libraries changed (agni issues 2433, 2451).
func TestANewRevisionCopiesItsPredecessorsLibrariesAndIntent(t *testing.T) {
	svc, _, dv0, dv1 := seriesDesigns(t)
	ctx := context.Background()
	intent := &configpb.DesignIntent{Components: map[string]*configpb.ComponentIntent{"J1": {Exposure: "internal"}}}
	d1 := save(t, svc, &webapi.Design{Series: dv0, Libraries: []string{"libraries/team"}, Config: &webapi.AnalysisConfig{Intent: intent}})
	if d1.GetLibrariesUpdateTime() == nil {
		t.Errorf("@1 made with libraries has no libraries_update_time")
	}
	d2 := save(t, svc, &webapi.Design{Series: dv0})
	if !slices.Equal(d2.GetLibraries(), []string{"libraries/team"}) || d2.GetConfig().GetIntent().GetComponents()["J1"].GetExposure() != "internal" || d2.GetLibrariesUpdateTime() == nil {
		t.Errorf("@2 = libraries %v, intent %v, libraries time %v; want @1's libraries and intent, and a time", d2.GetLibraries(), d2.GetConfig().GetIntent(), d2.GetLibrariesUpdateTime())
	}
	if d3 := save(t, svc, &webapi.Design{Series: dv0, Libraries: []string{"libraries/esd"}}); !slices.Equal(d3.GetLibraries(), []string{"libraries/esd"}) {
		t.Errorf("@3 naming its own libraries = %v; want them, not @2's", d3.GetLibraries())
	}
	if e1 := save(t, svc, &webapi.Design{Series: dv1, Predecessor: d1.GetName()}); !slices.Equal(e1.GetLibraries(), []string{"libraries/team"}) {
		t.Errorf("DV1 @1 after DV0 @1 = libraries %v; want DV0 @1's, across series", e1.GetLibraries())
	}
	before := d2.GetLibrariesUpdateTime().AsTime()
	up, err := svc.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: d2.GetName(), Title: "renamed"}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}}})
	if err != nil || !up.GetLibrariesUpdateTime().AsTime().Equal(before) {
		t.Errorf("a title change moved libraries_update_time from %v to %v, %v; want it kept", before, up.GetLibrariesUpdateTime(), err)
	}
}
