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

// A design reads under its project's default libraries before its own, and a project that names none
// reads under the server's default libraries, as does a design in no project (agni issue 2607). A
// design that names one of its project's libraries itself, at any version, reads it at its own place.
func TestADesignReadsUnderItsProjectsLibrariesBeforeItsOwn(t *testing.T) {
	svc, projects, _, _ := seriesDesigns(t)
	ctx := context.Background()
	if _, err := projects.WithDefaultLibraries([]string{"libraries/server"}); err != nil {
		t.Fatal(err)
	}
	p, err := projects.CreateProject(ctx, &webapi.CreateProjectRequest{Project: &webapi.Project{Title: "Lab", DefaultLibraries: []string{"libraries/team", "libraries/house"}, DefaultRuleSets: []string{"rulesets/team"}}})
	if err != nil || !slices.Equal(p.GetDefaultLibraries(), []string{"libraries/team", "libraries/house"}) {
		t.Fatalf("CreateProject = %v, %v; want it to keep its default libraries", p, err)
	}
	s, err := projects.CreateSeries(ctx, &webapi.CreateSeriesRequest{Series: &webapi.Series{Title: "DV0", Project: p.GetName()}})
	if err != nil {
		t.Fatal(err)
	}
	bare := save(t, svc, &webapi.Design{Series: s.GetName()})
	own := save(t, svc, &webapi.Design{Series: s.GetName(), Libraries: []string{"libraries/esd", "libraries/house@3f2a9c1b7d0e"}})
	alone := save(t, svc, &webapi.Design{Libraries: []string{"libraries/esd"}})
	for _, tc := range []struct {
		what     string
		name     string
		defaults bool
		want     []string
	}{
		{"a design naming no libraries", bare.GetName(), true, []string{"libraries/team", "libraries/house", "rulesets/team"}},
		{"a design naming no libraries, without the default rule sets", bare.GetName(), false, []string{"libraries/team", "libraries/house"}},
		{"a design naming a project library at a version", own.GetName(), true, []string{"libraries/team", "libraries/esd", "libraries/house@3f2a9c1b7d0e", "rulesets/team"}},
		{"a design in no project", alone.GetName(), true, []string{"libraries/server", "libraries/esd"}},
	} {
		got, err := svc.AttachedPacks(ctx, tc.name, tc.defaults)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("%s: AttachedPacks = %v, %v; want %v", tc.what, got, err, tc.want)
		}
	}
	if _, err := projects.UpdateProject(ctx, &webapi.UpdateProjectRequest{Project: &webapi.Project{Name: p.GetName()}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"default_libraries"}}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := svc.AttachedPacks(ctx, bare.GetName(), true); !slices.Equal(got, []string{"libraries/server", "rulesets/team"}) {
		t.Errorf("AttachedPacks once the project names no libraries = %v; want the server's, then the project's rule sets", got)
	}
	if _, err := projects.UpdateProject(ctx, &webapi.UpdateProjectRequest{Project: &webapi.Project{Name: p.GetName(), DefaultLibraries: []string{"rulesets/team"}}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"default_libraries"}}}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a rule set named as a default library = %v; want INVALID_ARGUMENT", err)
	}
	if _, err := service.NewProjectService(nil).WithDefaultLibraries([]string{"team"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a server default library named %q = %v; want INVALID_ARGUMENT", "team", err)
	}
}

// A frozen design reads the library versions it was frozen with alone, so a library its project adds
// later leaves it as it shipped. Its next revision reads its project's libraries from the project
// again, rather than naming them itself (agni issues 2434, 2607).
func TestAFrozenDesignReadsItsPinsAloneAndItsNextRevisionFollowsTheProject(t *testing.T) {
	svc, projects, dv0, _ := seriesDesigns(t)
	ctx := context.Background()
	d1 := save(t, svc, &webapi.Design{Series: dv0, Libraries: []string{"libraries/esd"}})
	s, err := projects.GetSeries(ctx, &webapi.GetSeriesRequest{Name: dv0})
	if err != nil {
		t.Fatal(err)
	}
	setLibs := func(libs ...string) {
		t.Helper()
		if _, err := projects.UpdateProject(ctx, &webapi.UpdateProjectRequest{Project: &webapi.Project{Name: s.GetProject(), DefaultLibraries: libs}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"default_libraries"}}}); err != nil {
			t.Fatal(err)
		}
	}
	setLibs("libraries/team")
	if got, _ := svc.AttachedPacks(ctx, d1.GetName(), false); !slices.Equal(got, []string{"libraries/team", "libraries/esd"}) {
		t.Fatalf("before the freeze, AttachedPacks = %v; want the project's library, then the design's", got)
	}
	pins := []string{"libraries/team@3f2a9c1b7d0e", "libraries/esd@0123456789ab"}
	if err := service.MarkFrozen(ctx, svc, d1.GetName(), d1.GetName()+"/reports/ship", pins); err != nil {
		t.Fatal(err)
	}
	setLibs("libraries/team", "libraries/late")
	if got, _ := svc.AttachedPacks(ctx, d1.GetName(), false); !slices.Equal(got, pins) {
		t.Errorf("a frozen design's AttachedPacks = %v; want its pins alone, %v", got, pins)
	}
	d2 := save(t, svc, &webapi.Design{Series: dv0})
	if !slices.Equal(d2.GetLibraries(), []string{"libraries/esd"}) {
		t.Errorf("the next revision's own libraries = %v; want [libraries/esd], with libraries/team left to the project", d2.GetLibraries())
	}
	if got, _ := svc.AttachedPacks(ctx, d2.GetName(), false); !slices.Equal(got, []string{"libraries/team", "libraries/late", "libraries/esd"}) {
		t.Errorf("the next revision's AttachedPacks = %v; want the project's libraries now, then its own", got)
	}
}
