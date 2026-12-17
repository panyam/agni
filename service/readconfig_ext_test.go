package service_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// A read takes each kind from the nearest place that names it: the design, then its project (agni
// issue 2678). A design's symbol packs replace its project's as a whole list, and a design's check
// rule sets replace its project's.
func TestADesignReadsEachKindFromTheNearestPlaceThatNamesIt(t *testing.T) {
	svc, projects, _, _ := seriesDesigns(t)
	ctx := context.Background()
	p, err := projects.CreateProject(ctx, &webapi.CreateProjectRequest{Project: &webapi.Project{
		Title:           "Lab",
		DefaultRuleSets: []string{"rulesets/house"},
		ReadConfig:      &webapi.ReadConfig{Lexicon: "lexicons/house", BomMapping: "bomMappings/team", SymbolPacks: []string{"symbolPacks/a", "symbolPacks/b"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	s, err := projects.CreateSeries(ctx, &webapi.CreateSeriesRequest{Series: &webapi.Series{Title: "DV0", Project: p.GetName()}})
	if err != nil {
		t.Fatal(err)
	}
	bare := save(t, svc, &webapi.Design{Series: s.GetName()})
	own := save(t, svc, &webapi.Design{Series: s.GetName(),
		ReadConfig:  &webapi.ReadConfig{Lexicon: "lexicons/board", PartList: "partLists/approved", SymbolPacks: []string{"symbolPacks/c"}},
		CheckConfig: &webapi.CheckConfig{RuleSets: []string{"rulesets/board"}},
	})
	for _, tc := range []struct {
		what string
		name string
		want []string
	}{
		{"a design naming nothing", bare.GetName(), []string{"symbolPacks/a", "symbolPacks/b", "lexicons/house", "bomMappings/team", "rulesets/house"}},
		{"a design naming its own lexicon, part list, symbol packs and rule sets", own.GetName(), []string{"symbolPacks/c", "lexicons/board", "bomMappings/team", "partLists/approved", "rulesets/board"}},
	} {
		got, err := svc.AttachedPacks(ctx, tc.name, true)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("%s: AttachedPacks = %v, %v; want %v", tc.what, got, err, tc.want)
		}
	}
	if !slices.Equal(own.GetReadConfig().GetSymbolPacks(), []string{"symbolPacks/c"}) || own.GetCheckConfig().GetRuleSets()[0] != "rulesets/board" {
		t.Errorf("CreateDesign kept read_config %v and check_config %v; want what it was given", own.GetReadConfig(), own.GetCheckConfig())
	}
	if _, err := projects.UpdateProject(ctx, &webapi.UpdateProjectRequest{Project: &webapi.Project{Name: p.GetName(), ReadConfig: &webapi.ReadConfig{Lexicon: "lexicons/next"}}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"read_config"}}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := svc.AttachedPacks(ctx, bare.GetName(), false); !slices.Equal(got, []string{"lexicons/next"}) {
		t.Errorf("after the project's read_config changed, AttachedPacks = %v; want [lexicons/next]", got)
	}
	if _, err := svc.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: bare.GetName(), ReadConfig: &webapi.ReadConfig{BomMapping: "bomMappings/board"}}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"read_config"}}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := svc.AttachedPacks(ctx, bare.GetName(), false); !slices.Equal(got, []string{"lexicons/next", "bomMappings/board"}) {
		t.Errorf("after the design named a BOM mapping, AttachedPacks = %v; want the project's lexicon and the design's mapping", got)
	}
}

// A reference must name its field's kind, at any version, wherever it is written.
// A field that neither the design nor its project names comes from the server's default read
// config, so a design in no project reads under lexicons/default (agni issue 2679). A lexicon the
// design names still wins.
func TestAReadFallsBackToTheServersDefaultReadConfig(t *testing.T) {
	svc, _, _, _ := seriesDesigns(t)
	svc.WithDefaultReadConfig(service.DefaultReadConfig())
	ctx := context.Background()
	alone := save(t, svc, &webapi.Design{})
	own := save(t, svc, &webapi.Design{ReadConfig: &webapi.ReadConfig{Lexicon: "lexicons/board", BomMapping: "bomMappings/team"}})
	if got, err := svc.AttachedPacks(ctx, alone.GetName(), false); err != nil || !slices.Equal(got, []string{"lexicons/default"}) {
		t.Errorf("a design in no project: AttachedPacks = %v, %v; want [lexicons/default]", got, err)
	}
	if got, err := svc.AttachedPacks(ctx, own.GetName(), false); err != nil || !slices.Equal(got, []string{"lexicons/board", "bomMappings/team"}) {
		t.Errorf("a design naming its lexicon: AttachedPacks = %v, %v; want its own", got, err)
	}
}

func TestAReadConfigRefusesAReferenceToAnotherKind(t *testing.T) {
	svc, projects, dv0, _ := seriesDesigns(t)
	ctx := context.Background()
	for _, tc := range []struct {
		what string
		read *webapi.ReadConfig
		chk  *webapi.CheckConfig
	}{
		{"a rule set as the lexicon", &webapi.ReadConfig{Lexicon: "rulesets/house"}, nil},
		{"a lexicon as the BOM mapping", &webapi.ReadConfig{BomMapping: "lexicons/house"}, nil},
		{"a library as a symbol pack", &webapi.ReadConfig{SymbolPacks: []string{"libraries/house"}}, nil},
		{"a lexicon as a rule set", nil, &webapi.CheckConfig{RuleSets: []string{"lexicons/house"}}},
		{"a rule set as a module", nil, &webapi.CheckConfig{Modules: []string{"rulesets/house"}}},
	} {
		if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{Design: &webapi.Design{Series: dv0, ReadConfig: tc.read, CheckConfig: tc.chk}}); !errors.Is(err, service.ErrInvalidArgument) {
			t.Errorf("CreateDesign with %s = %v; want INVALID_ARGUMENT", tc.what, err)
		}
		if _, err := projects.CreateProject(ctx, &webapi.CreateProjectRequest{Project: &webapi.Project{Title: "x", ReadConfig: tc.read, CheckConfig: tc.chk}}); !errors.Is(err, service.ErrInvalidArgument) {
			t.Errorf("CreateProject with %s = %v; want INVALID_ARGUMENT", tc.what, err)
		}
	}
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{Design: &webapi.Design{Series: dv0, ReadConfig: &webapi.ReadConfig{Lexicon: "lexicons/house@3f2a9c1b7d0e"}}}); err != nil {
		t.Errorf("CreateDesign with a lexicon at a version = %v; want it kept", err)
	}
}

// A new revision starts with its predecessor's read_config. After a freeze, it follows the latest
// versions again, and leaves the fields its project names to the project.
func TestANewRevisionCopiesItsPredecessorsReadConfig(t *testing.T) {
	svc, projects, dv0, _ := seriesDesigns(t)
	ctx := context.Background()
	save(t, svc, &webapi.Design{Series: dv0, ReadConfig: &webapi.ReadConfig{Lexicon: "lexicons/board"}})
	d2 := save(t, svc, &webapi.Design{Series: dv0})
	if d2.GetReadConfig().GetLexicon() != "lexicons/board" {
		t.Errorf("@2's read_config = %v; want @1's lexicon", d2.GetReadConfig())
	}
	s, err := projects.GetSeries(ctx, &webapi.GetSeriesRequest{Name: dv0})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := projects.UpdateProject(ctx, &webapi.UpdateProjectRequest{Project: &webapi.Project{Name: s.GetProject(), ReadConfig: &webapi.ReadConfig{BomMapping: "bomMappings/team"}}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"read_config"}}}); err != nil {
		t.Fatal(err)
	}
	pinned := &webapi.ReadConfig{Lexicon: "lexicons/board@3f2a9c1b7d0e", BomMapping: "bomMappings/team@0123456789ab"}
	if _, err := svc.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: d2.GetName(), ReadConfig: pinned}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"read_config"}}}); err != nil {
		t.Fatal(err)
	}
	if err := service.MarkFrozen(ctx, svc, d2.GetName(), d2.GetName()+"/reports/ship", nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := svc.AttachedPacks(ctx, d2.GetName(), false); !slices.Equal(got, []string{"lexicons/board@3f2a9c1b7d0e", "bomMappings/team@0123456789ab"}) {
		t.Errorf("a frozen design's AttachedPacks = %v; want its pins alone", got)
	}
	d3 := save(t, svc, &webapi.Design{Series: dv0})
	if got := d3.GetReadConfig(); got.GetLexicon() != "lexicons/board" || got.GetBomMapping() != "" {
		t.Errorf("after a frozen @2, @3's read_config = %v; want lexicons/board unpinned and the BOM mapping left to the project", got)
	}
}
