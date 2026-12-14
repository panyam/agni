package service

import (
	"context"
	"errors"
	"slices"
	"testing"

	gproto "google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"github.com/panyam/agni/core/check"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A design's snapshot id with no packs is the one agni issue 1695 fixed, so a viewer holding it keeps
// working, and each pack set gives the design another id.
func TestDesignSnapshotIDNamesThePacks(t *testing.T) {
	if got := DesignSnapshotID("designs/gw"); got != "d-2312bc1ff3cef818" {
		t.Errorf("DesignSnapshotID(designs/gw) = %s; want d-2312bc1ff3cef818, the id it had before packs", got)
	}
	one := DesignSnapshotID("designs/gw", "packs/a")
	two := DesignSnapshotID("designs/gw", "packs/a", "packs/b")
	swapped := DesignSnapshotID("designs/gw", "packs/b", "packs/a")
	if one == DesignSnapshotID("designs/gw") || one == two || two == swapped {
		t.Errorf("ids = %s, %s, %s; want each pack set, in its order, to give its own id", one, two, swapped)
	}
}

// A pack refuses config it cannot be read under: an extends, a path out of the pack, or a path no
// file of its own sits at.
func TestAPackRefusesConfigItCannotRead(t *testing.T) {
	files := []*webapi.SnapshotFile{{Path: "profiles/can.yaml"}}
	for name, c := range map[string]struct {
		cfg *webapi.AnalysisConfig
		ok  bool
	}{
		"a folder of its files":   {&webapi.AnalysisConfig{ProfileUris: []string{"profiles"}}, true},
		"one of its files":        {&webapi.AnalysisConfig{ProfileUris: []string{"profiles/can.yaml"}}, true},
		"a mount uri":             {&webapi.AnalysisConfig{SymbolPathUris: []string{"mount://team/symbols"}}, true},
		"an extends":              {&webapi.AnalysisConfig{Extends: "projects/base"}, false},
		"a path out of the pack":  {&webapi.AnalysisConfig{ProfileUris: []string{"../profiles"}}, false},
		"a path naming no file":   {&webapi.AnalysisConfig{SymbolPathUris: []string{"symbols"}}, false},
		"a prefix of a file name": {&webapi.AnalysisConfig{ProfileUris: []string{"prof"}}, false},
	} {
		err := checkKeptOf(ruleSetsKind, &storepb.KeptRecord{Config: c.cfg, Files: files})
		if c.ok != (err == nil) || (!c.ok && !errors.Is(err, ErrInvalidArgument)) {
			t.Errorf("%s: checkKept = %v; want ok=%v", name, err, c.ok)
		}
	}
}

// A pack's relative paths become URIs under its own folder, and a mount:// URI stays as written.
func TestAPacksPathsResolveUnderItsFolder(t *testing.T) {
	cfg, err := keptConfigURIs(&storepb.KeptRecord{
		Name:   "packs/house",
		Uri:    "mount://uploads/@packs/house/abc123def456",
		Config: &webapi.AnalysisConfig{ProfileUris: []string{"profiles"}, SymbolPathUris: []string{"mount://team/symbols"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.GetProfileUris(); len(got) != 1 || got[0] != "mount://uploads/@packs/house/abc123def456/profiles" {
		t.Errorf("profile uris = %v; want the folder under the pack's uri", got)
	}
	if got := cfg.GetSymbolPathUris(); len(got) != 1 || got[0] != "mount://team/symbols" {
		t.Errorf("symbol path uris = %v; want the mount uri as written", got)
	}
	if _, err := keptConfigURIs(&storepb.KeptRecord{Name: "packs/x", Config: &webapi.AnalysisConfig{ProfileUris: []string{"profiles"}}}); !errors.Is(err, ErrFailedPrecondition) {
		t.Errorf("a relative path on a pack with no files = %v; want ErrFailedPrecondition", err)
	}
}

type packMap map[string]*storepb.KeptRecord

func (m packMap) Kept(_ context.Context, name string) (*storepb.KeptRecord, error) {
	if p, ok := m[name]; ok {
		return p, nil
	}
	return nil, ErrNotFound
}

func TestResolvePacksRefusesWhatItCannotRead(t *testing.T) {
	ctx := context.Background()
	if _, err := ResolveKept(ctx, nil, []string{"packs/a"}); !errors.Is(err, ErrFailedPrecondition) {
		t.Errorf("a host with no packs = %v; want ErrFailedPrecondition", err)
	}
	m := packMap{"packs/a": {Name: "packs/a"}}
	if _, err := ResolveKept(ctx, m, []string{"packs/a", "packs/a"}); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("a pack named twice = %v; want ErrInvalidArgument", err)
	}
	if _, err := ResolveKept(ctx, m, []string{"packs/none"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("a pack the host lacks = %v; want ErrNotFound", err)
	}
}

// Packs layer over the design in order, and the request layers over them. Each nearer tier's
// convention and intent replace the one before, and the lexicon names which tier supplied it.
func TestPacksLayerBetweenTheDesignAndTheRequest(t *testing.T) {
	ctx := context.Background()
	conv := func(name, pat string) *configpb.NamingConvention {
		return &configpb.NamingConvention{Name: name, Lexicon: &configpb.NamingLexicon{
			Net: &configpb.NetNameVocab{Rail: &configpb.VocabPatterns{Patterns: []string{pat}}}}}
	}
	intentFor := func(domain string) *configpb.DesignIntent {
		return &configpb.DesignIntent{Nets: map[string]*configpb.NetIntent{"VCC": {Domain: domain, Nominal: gproto.Float64(3.3)}}}
	}
	design := &webapi.Design{Name: "designs/gw", Config: &webapi.AnalysisConfig{Conventions: conv("board", "^D$"), Intent: intentFor("design")}}
	a := &storepb.KeptRecord{Name: "packs/a", Config: &webapi.AnalysisConfig{Conventions: conv("a", "^A$"), Intent: intentFor("a")}}
	b := &storepb.KeptRecord{Name: "packs/b", Config: &webapi.AnalysisConfig{Checklists: []*webapi.NamedChecklist{{Name: "b"}}}}
	for _, c := range []struct {
		name   string
		packs  []*storepb.KeptRecord
		req    *webapi.OverlayConfig
		conv   string
		src    webapi.LexiconSource
		domain string
	}{
		{"no packs", nil, nil, "board", webapi.LexiconSource_LEXICON_SOURCE_DESIGN, "design"},
		{"one pack", []*storepb.KeptRecord{a}, nil, "a", webapi.LexiconSource_LEXICON_SOURCE_LIBRARY, "a"},
		{"a later pack with no convention keeps the earlier one's", []*storepb.KeptRecord{a, b}, nil, "a", webapi.LexiconSource_LEXICON_SOURCE_LIBRARY, "a"},
		{"the request over the packs", []*storepb.KeptRecord{a}, &webapi.OverlayConfig{Config: &webapi.AnalysisConfig{Conventions: conv("try", "^R$"), Intent: intentFor("request")}},
			"try", webapi.LexiconSource_LEXICON_SOURCE_REQUEST, "request"},
	} {
		ov, err := overlayFor(ctx, nil, nil, nil, design, c.packs, c.req, "")
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if ov.Convention.GetName() != c.conv || ov.ConventionSource != c.src {
			t.Errorf("%s: convention = %s from %v; want %s from %v", c.name, ov.Convention.GetName(), ov.ConventionSource, c.conv, c.src)
		}
		if got := ov.DesignIntent.GetNets()["VCC"].GetDomain(); got != c.domain {
			t.Errorf("%s: intent domain = %q; want %q", c.name, got, c.domain)
		}
	}
}

// RuleSetService checks ids, masks and names before it reaches the store, and a server with no store
// says which flag it needs. LibraryService runs the same kernel.
func TestRuleSetServiceRefusesBadRequests(t *testing.T) {
	ctx := context.Background()
	none := NewRuleSetService(nil)
	if _, err := none.CreateRuleSet(ctx, &webapi.CreateRuleSetRequest{RuleSetId: "a"}); !errors.Is(err, ErrFailedPrecondition) {
		t.Errorf("create with no store = %v; want ErrFailedPrecondition", err)
	}
	if _, err := none.GetRuleSet(ctx, &webapi.GetRuleSetRequest{Name: "rulesets/a"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("get with no store = %v; want ErrNotFound", err)
	}
	if resp, err := none.ListRuleSets(ctx, &webapi.ListRuleSetsRequest{}); err != nil || len(resp.GetRuleSets()) != 0 {
		t.Errorf("list with no store = %v, %v; want empty", resp, err)
	}
	if _, err := none.ListRuleSets(ctx, &webapi.ListRuleSetsRequest{Filter: `title = "a"`}); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("list with a filter = %v; want ErrInvalidArgument, as none is implemented", err)
	}
	if _, err := none.GetRuleSet(ctx, &webapi.GetRuleSetRequest{Name: "libraries/a"}); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("get libraries/a as a rule set = %v; want ErrInvalidArgument", err)
	}
	svc := NewRuleSetService(NewRuleSetKeeper(&nopPacks{}, nil))
	if _, err := svc.CreateRuleSet(ctx, &webapi.CreateRuleSetRequest{RuleSetId: "Bad Id"}); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("create with a bad id = %v; want ErrInvalidArgument", err)
	}
	if _, err := svc.UpdateRuleSet(ctx, &webapi.UpdateRuleSetRequest{RuleSet: &webapi.RuleSet{Name: "rulesets/a"}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"hash"}}}); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("update of hash = %v; want ErrInvalidArgument", err)
	}
}

// nopPacks is a KeptStore that holds nothing, for checks that never reach it.
type nopPacks struct{}

func (nopPacks) Record(context.Context, string) (*storepb.KeptRecord, error) { return nil, ErrNotFound }
func (nopPacks) Records(context.Context) ([]*storepb.KeptRecord, error)      { return nil, nil }
func (nopPacks) DeleteRecord(context.Context, string) error                  { return ErrNotFound }
func (nopPacks) Pin(context.Context, string, string) (*storepb.KeptRecord, error) {
	return nil, ErrNotFound
}
func (nopPacks) CreateRecord(context.Context, string, *storepb.KeptRecord, BlobSource) (*storepb.KeptRecord, error) {
	return nil, errors.New("unreached")
}
func (nopPacks) UpdateRecord(context.Context, string, func(*storepb.KeptRecord) error, BlobSource) (*storepb.KeptRecord, error) {
	return nil, errors.New("unreached")
}

// A stored design keeps its intent alone, and an intent that does not compile fails the write.
func TestAStoredDesignKeepsItsIntentAlone(t *testing.T) {
	if err := checkDesignConfig(&webapi.AnalysisConfig{Intent: &configpb.DesignIntent{Nets: map[string]*configpb.NetIntent{"VCC": {Domain: "io", Nominal: gproto.Float64(3.3)}}}}); err != nil {
		t.Errorf("an intent = %v; want it kept", err)
	}
	if err := checkDesignConfig(&webapi.AnalysisConfig{ProfileUris: []string{"mount://x/p"}}); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("profiles on a design = %v; want ErrInvalidArgument naming packs", err)
	}
	if err := checkDesignConfig(&webapi.AnalysisConfig{Intent: &configpb.DesignIntent{}}); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("an intent declaring nothing = %v; want ErrInvalidArgument", err)
	}
}

// A pack holding only a lexicon and a later one holding only naming rules both apply: the later
// pack's rules join the earlier one's lexicon rather than replacing the whole convention.
func TestALaterPacksNamingRulesKeepTheEarlierPacksLexicon(t *testing.T) {
	ctx := context.Background()
	lex := &storepb.KeptRecord{Name: "packs/lib", Config: &webapi.AnalysisConfig{Conventions: &configpb.NamingConvention{Lexicon: &configpb.NamingLexicon{
		Net: &configpb.NetNameVocab{Rail: &configpb.VocabPatterns{Patterns: []string{"^VRAIL_"}}}}}}}
	rules := &storepb.KeptRecord{Name: "packs/team", Config: &webapi.AnalysisConfig{Conventions: &configpb.NamingConvention{Name: "team",
		Rules: []*configpb.NamingRule{{Name: "signal-net-naming", Allow: []string{"^[A-Z0-9_]+$"}}}}}}
	ov, err := overlayFor(ctx, nil, nil, nil, &webapi.Design{Name: "designs/gw"}, []*storepb.KeptRecord{lex, rules}, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := ov.Convention.GetLexicon().GetNet().GetRail().GetPatterns(); !slices.Equal(got, []string{"^VRAIL_"}) {
		t.Errorf("rail patterns = %v; want the first pack's [^VRAIL_]", got)
	}
	if ov.Convention.GetName() != "team" || len(ov.Convention.GetRules()) != 1 {
		t.Errorf("convention = %s with %d rules; want team with 1", ov.Convention.GetName(), len(ov.Convention.GetRules()))
	}
	if !slices.ContainsFunc(ov.Sources, func(s check.RuleSource) bool { return s.Name() == "team" }) {
		t.Errorf("sources lack the team's naming rules")
	}
}
