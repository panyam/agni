package service_test

import (
	"context"
	"slices"
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// A design reads under the records its read config names, then its project's default rule sets
// (agni issues 2433, 2451, 2678). Its project is the one its series names, and without defaults it
// reads under its read config alone.
func TestADesignReadsUnderItsReadConfigThenItsProjectsRuleSets(t *testing.T) {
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
	read := &webapi.ReadConfig{Lexicon: "lexicons/mb", SymbolPacks: []string{"symbolPacks/esd"}}
	d := save(t, svc, &webapi.Design{Series: s.GetName(), ReadConfig: read})
	got, err := svc.AttachedPacks(ctx, s.GetName()+"@1", true)
	if want := []string{"symbolPacks/esd", "lexicons/mb", "rulesets/house", "rulesets/team"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("AttachedPacks(%s@1) = %v, %v; want %v", s.GetName(), got, err, want)
	}
	if got, _ := svc.AttachedPacks(ctx, d.GetName(), false); !slices.Equal(got, []string{"symbolPacks/esd", "lexicons/mb"}) {
		t.Errorf("AttachedPacks without defaults = %v; want the design's read config alone", got)
	}
	if _, err := projects.UpdateProject(ctx, &webapi.UpdateProjectRequest{Project: &webapi.Project{Name: p.GetName(), DefaultRuleSets: []string{"rulesets/house2"}}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"default_rule_sets"}}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := svc.AttachedPacks(ctx, d.GetName(), true); !slices.Equal(got, []string{"symbolPacks/esd", "lexicons/mb", "rulesets/house2"}) {
		t.Errorf("AttachedPacks after the project's rule sets changed = %v; want rulesets/house2 after the read config", got)
	}
	alone := save(t, svc, &webapi.Design{ReadConfig: &webapi.ReadConfig{SymbolPacks: []string{"symbolPacks/esd"}}})
	if got, _ := svc.AttachedPacks(ctx, alone.GetName(), true); !slices.Equal(got, []string{"symbolPacks/esd"}) {
		t.Errorf("AttachedPacks of a design in global = %v; want its own alone, since global names no rule sets", got)
	}
}

// A new revision starts with its predecessor's read config and intent, as it starts with its
// artifacts, across series too (agni issues 2433, 2451, 2678).
func TestANewRevisionCopiesItsPredecessorsReadConfigAndIntent(t *testing.T) {
	svc, _, dv0, dv1 := seriesDesigns(t)
	intent := &configpb.DesignIntent{Components: map[string]*configpb.ComponentIntent{"J1": {Exposure: "internal"}}}
	d1 := save(t, svc, &webapi.Design{Series: dv0, ReadConfig: &webapi.ReadConfig{Lexicon: "lexicons/team"}, Config: &webapi.AnalysisConfig{Intent: intent}})
	d2 := save(t, svc, &webapi.Design{Series: dv0})
	if d2.GetReadConfig().GetLexicon() != "lexicons/team" || d2.GetConfig().GetIntent().GetComponents()["J1"].GetExposure() != "internal" {
		t.Errorf("@2 = read config %v, intent %v; want @1's read config and intent", d2.GetReadConfig(), d2.GetConfig().GetIntent())
	}
	if d3 := save(t, svc, &webapi.Design{Series: dv0, ReadConfig: &webapi.ReadConfig{Lexicon: "lexicons/esd"}}); d3.GetReadConfig().GetLexicon() != "lexicons/esd" {
		t.Errorf("@3 naming its own lexicon = %v; want it, not @2's", d3.GetReadConfig())
	}
	if e1 := save(t, svc, &webapi.Design{Series: dv1, Predecessor: d1.GetName()}); e1.GetReadConfig().GetLexicon() != "lexicons/team" {
		t.Errorf("DV1 @1 after DV0 @1 = read config %v; want DV0 @1's, across series", e1.GetReadConfig())
	}
}

// A frozen design reads the versions it was frozen with alone, so a record its project names later
// leaves it as it shipped (agni issue 2434).
func TestAFrozenDesignReadsItsPinsAloneWhenItsProjectChanges(t *testing.T) {
	svc, projects, dv0, _ := seriesDesigns(t)
	ctx := context.Background()
	s, err := projects.GetSeries(ctx, &webapi.GetSeriesRequest{Name: dv0})
	if err != nil {
		t.Fatal(err)
	}
	setRead := func(rc *webapi.ReadConfig) {
		t.Helper()
		if _, err := projects.UpdateProject(ctx, &webapi.UpdateProjectRequest{Project: &webapi.Project{Name: s.GetProject(), ReadConfig: rc}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"read_config"}}}); err != nil {
			t.Fatal(err)
		}
	}
	setRead(&webapi.ReadConfig{Lexicon: "lexicons/team"})
	pins := &webapi.ReadConfig{Lexicon: "lexicons/team@3f2a9c1b7d0e", SymbolPacks: []string{"symbolPacks/esd@0123456789ab"}}
	d1 := save(t, svc, &webapi.Design{Series: dv0, ReadConfig: pins})
	if err := service.MarkFrozen(ctx, svc, d1.GetName(), d1.GetName()+"/reports/ship"); err != nil {
		t.Fatal(err)
	}
	setRead(&webapi.ReadConfig{Lexicon: "lexicons/team", PartList: "partLists/late"})
	want := []string{"symbolPacks/esd@0123456789ab", "lexicons/team@3f2a9c1b7d0e"}
	if got, _ := svc.AttachedPacks(ctx, d1.GetName(), false); !slices.Equal(got, want) {
		t.Errorf("a frozen design's AttachedPacks = %v; want its pins alone, %v", got, want)
	}
}
