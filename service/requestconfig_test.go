package service

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// recordingResolver is a ConfigResolver that answers from a table instead of a filesystem, and
// records what it was asked. It stands in for the OS adapter so these tests assert the COMPOSITION
// rule rather than re-testing file loading.
type recordingResolver struct {
	// asked is (namespace, uri) for every profile set requested, in order.
	asked  []string
	specs  param.ParamProvider
	failOn string
	// leftOut names the datasheet services this resolver leaves out, as a host with no folder does.
	leftOut []string
}

func (r *recordingResolver) ResolveConfig(_ context.Context, cfg *webapi.AnalysisConfig, namespace string) (ResolvedConfig, error) {
	var out ResolvedConfig
	for _, uri := range cfg.GetProfileUris() {
		if uri == r.failOn {
			return ResolvedConfig{}, errFake
		}
		r.asked = append(r.asked, namespace+" "+uri)
		out.Sources = append(out.Sources, check.NewSource(namespace+"-profiles", nil))
		out.Profiles = true
	}
	for _, uri := range cfg.GetDatasheetUris() {
		if slices.Contains(r.leftOut, uri) {
			out.DatasheetsLeftOut = append(out.DatasheetsLeftOut, uri)
			continue
		}
		out.Specs = r.specs
	}
	return out, nil
}

var errFake = &fakeErr{}

type fakeErr struct{}

func (*fakeErr) Error() string { return "fake resolve failure" }

// TestRequestConfigResolvesRefTiers covers the purpose of this schema. A caller other than the CLI
// can hand the engine profiles, parameters and intent, not only a naming convention.
//
// Before this, OverlayConfig could hold exactly one of five config tiers, so a browser could be given
// a fifth of the configuration a command line could. Nobody could see the gap. A run against less
// config produces fewer findings, and so does a clean board.
func TestRequestConfigResolvesRefTiers(t *testing.T) {
	res := &recordingResolver{specs: someSpecs()}
	req := &webapi.OverlayConfig{Config: &webapi.AnalysisConfig{
		ProfileUris:   []string{"mount://m/profiles"},
		DatasheetUris: []string{"mount://m/params"},
		Intent:        &configpb.DesignIntent{Modules: []*configpb.IntentModule{{Name: "MCU", Class: "ic"}}},
	}}
	ov, err := OverlayFor(context.Background(), res, nil, nil, nil, req, "")
	if err != nil {
		t.Fatalf("OverlayFor: %v", err)
	}
	if ov.Specs == nil {
		t.Error("a request-supplied parameter corpus must reach the run")
	}
	if !ov.Profiles || !ov.Intent {
		t.Errorf("provenance must record the tiers the request supplied, got profiles=%v intent=%v", ov.Profiles, ov.Intent)
	}
	if got := sourceNames(ov); len(got) != 2 {
		t.Errorf("request profiles and intent should both compose, got %v", got)
	}
	// The namespace keeps a request's profiles from colliding with a project's. It is visibly not a
	// resource name, so a catalog snapshot says where the rule came from.
	if len(res.asked) != 1 || !strings.HasPrefix(res.asked[0], requestNamespace+" ") {
		t.Errorf("request config should resolve under the request namespace, got %v", res.asked)
	}
}

// TestRequestConfigLayersOverTheProject checks that a request's profiles ADD to the project's
// rather than replacing them. That is the opposite of how a request CONVENTION behaves, and
// deliberately so. A caller sending profiles is adding a check to the run, where a caller sending a
// convention is answering for the whole naming vocabulary and cannot stack two.
func TestRequestConfigLayersOverTheProject(t *testing.T) {
	res := &recordingResolver{}
	project := &webapi.Project{
		Name:   "projects/acme",
		Config: &webapi.AnalysisConfig{ProfileUris: []string{"mount://m/acme/profiles"}},
	}
	req := &webapi.OverlayConfig{Config: &webapi.AnalysisConfig{ProfileUris: []string{"mount://m/mine"}}}
	ov, err := OverlayFor(context.Background(), res, nil, project, &webapi.Design{}, req, "")
	if err != nil {
		t.Fatalf("OverlayFor: %v", err)
	}
	got := sourceNames(ov)
	if len(got) != 2 {
		t.Fatalf("both the project's and the request's profiles should compose, got %v", got)
	}
	if got[0] == got[1] {
		t.Errorf("the two must land under DIFFERENT source names or the second collides with the first, got %v", got)
	}
	if len(res.asked) != 2 || !strings.HasPrefix(res.asked[0], "projects/acme ") || !strings.HasPrefix(res.asked[1], requestNamespace+" ") {
		t.Errorf("project first, then request; got %v", res.asked)
	}
}

// TestRequestCorpusWinsOverTheProject covers the one place a corpus still replaces rather than
// layers. The caller named a corpus for this run, and so chose it outright (DECISIONS.md, "A
// project's datasheet corpus is layered over a shared one per MPN").
func TestRequestCorpusWinsOverTheProject(t *testing.T) {
	res := &recordingResolver{specs: someSpecs()}
	project := &webapi.Project{Name: "projects/acme", Config: &webapi.AnalysisConfig{}}
	req := &webapi.OverlayConfig{Config: &webapi.AnalysisConfig{DatasheetUris: []string{"mount://m/mine"}}}
	ov, err := OverlayFor(context.Background(), res, nil, project, &webapi.Design{}, req, "")
	if err != nil {
		t.Fatalf("OverlayFor: %v", err)
	}
	if ov.Specs == nil {
		t.Error("the request's corpus should be the one in effect")
	}
}

// TestHostWithoutResolverRefusesRefs is the refusing half of the capability, and the reason this is a
// deployment property rather than a schema one.
//
// A host with no resolver can still honour a config carrying a RESOLVED convention, because that
// composes with no I/O. The engine in WASM is such a host, and so is a service constructed without
// one. C22 protects that no-I/O property, and this change had to preserve it. A config naming a
// directory is a different request. Answering it by silently dropping the tier would report a clean
// run against config that never loaded. So it errors, and the error says what it could not resolve.
func TestHostWithoutResolverRefusesRefs(t *testing.T) {
	ctx := context.Background()
	refs := &webapi.OverlayConfig{Config: &webapi.AnalysisConfig{ProfileUris: []string{"mount://m/profiles"}}}
	_, err := OverlayFor(ctx, nil, nil, nil, nil, refs, "")
	if err == nil {
		t.Fatal("a host that cannot resolve refs must refuse rather than silently drop the tier")
	}
	for _, want := range []string{"cannot resolve", "profiles"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error should name what could not be resolved, missing %q: %v", want, err)
		}
	}

	// The no-I/O path is untouched, so a resolved convention still composes with no resolver at all.
	valueOnly := &webapi.OverlayConfig{Config: &webapi.AnalysisConfig{Conventions: conventionNaming("house", "^H_")}}
	ov, err := OverlayFor(ctx, nil, nil, nil, nil, valueOnly, "")
	if err != nil {
		t.Fatalf("a value-shaped config must still compose with no resolver: %v", err)
	}
	if ov.Lexicon == nil {
		t.Error("the convention's lexicon should have composed")
	}
}

// TestProjectRefsAlsoNeedAResolver applies the same refusal to a PROJECT that declares refs on a host
// that cannot read them. Failing only on the request side would mean a deployment silently ran a
// project's designs against a fraction of that project's config.
func TestProjectRefsAlsoNeedAResolver(t *testing.T) {
	project := &webapi.Project{
		Name:   "projects/acme",
		Config: &webapi.AnalysisConfig{ProfileUris: []string{"mount://m/acme/profiles"}},
	}
	_, err := OverlayFor(context.Background(), nil, nil, project, &webapi.Design{}, nil, "")
	if err == nil {
		t.Fatal("a project declaring refs on a resolver-less host must refuse")
	}
	if !strings.Contains(err.Error(), "projects/acme") {
		t.Errorf("the error should name the project, got %v", err)
	}
}

// TestMergeConfigLayersFieldWise covers a Design setting only intent while a Project sets the rest,
// so merging has to be per field. A whole-message replace would make a design that declares intent
// drop its project's profiles, which reads as the project having none.
func TestMergeConfigLayersFieldWise(t *testing.T) {
	di := &configpb.DesignIntent{Modules: []*configpb.IntentModule{{Name: "MCU", Class: "ic"}}}
	p := &webapi.AnalysisConfig{ProfileUris: []string{"p"}, DatasheetUris: []string{"q"},
		Checklists: []*webapi.NamedChecklist{{Name: "review"}}}
	d := &webapi.AnalysisConfig{Intent: di}
	got := mergeConfig(p, d)
	if len(got.GetProfileUris()) != 1 || len(got.GetDatasheetUris()) != 1 {
		t.Errorf("the project's ref tiers must survive a design that declares intent, got %+v", got)
	}
	if got.GetIntent() != di || len(got.GetChecklists()) != 1 {
		t.Errorf("both scopes' fields should be present, got %+v", got)
	}
}

// A checklist inherited through extends is replaced IN PLACE by one of the same name, so the
// inherited default is still first, and a new name follows the inherited ones.
func TestMergeChecklistsByName(t *testing.T) {
	parent := []*webapi.NamedChecklist{{Name: "review", Manifest: &checkspb.ReviewManifest{Name: "shared"}}, {Name: "dft"}}
	child := []*webapi.NamedChecklist{{Name: "house"}, {Name: "review", Manifest: &checkspb.ReviewManifest{Name: "ours"}}}
	got := mergeChecklists(parent, child)
	var names []string
	for _, c := range got {
		names = append(names, c.GetName())
	}
	if strings.Join(names, ",") != "review,dft,house" {
		t.Errorf("order = %v, want review,dft,house", names)
	}
	if got[0].GetManifest().GetName() != "ours" {
		t.Errorf("the nearer project's review must replace the inherited one, got %q", got[0].GetManifest().GetName())
	}
	if len(parent) != 2 || parent[0].GetManifest().GetName() != "shared" {
		t.Error("merging must not modify the inherited list")
	}
}

// A design's intent arrives as a value and compiles in the service, with no resolver at all, so a
// host with no filesystem still runs the intent tier. An invalid declaration fails the run rather
// than dropping the tier.
func TestIntentValueComposesWithoutAResolver(t *testing.T) {
	d := &webapi.Design{Name: "projects/p/designs/board", Config: &webapi.AnalysisConfig{
		Intent: &configpb.DesignIntent{Modules: []*configpb.IntentModule{{Name: "MCU", Class: "ic"}}},
	}}
	ov, err := OverlayFor(context.Background(), nil, nil, &webapi.Project{Name: "projects/p"}, d, nil, "")
	if err != nil {
		t.Fatalf("OverlayFor: %v", err)
	}
	if !ov.Intent || len(sourceNames(ov)) != 1 || sourceNames(ov)[0] != "intent" {
		t.Errorf("the design's intent must compose as the intent source, got intent=%v sources=%v", ov.Intent, sourceNames(ov))
	}
	d.Config.Intent = &configpb.DesignIntent{Modules: []*configpb.IntentModule{{Name: "MCU"}}}
	_, err = OverlayFor(context.Background(), nil, nil, &webapi.Project{Name: "projects/p"}, d, nil, "")
	if err == nil || !strings.Contains(err.Error(), `module "MCU" needs a "class"`) {
		t.Errorf("an invalid intent must fail the run and say why, got %v", err)
	}
}

// A design's intent reaches the MODEL as well as the catalog, because the exposure rules read which
// connectors are internal through the model (agni issue 831). A request carrying intent
// REPLACES the design's, as a convention does, rather than compiling a second source named intent,
// which the catalog refuses.
func TestRequestIntentReplacesTheDesignsAndReachesTheModel(t *testing.T) {
	internal := func(ref string) *configpb.DesignIntent {
		return &configpb.DesignIntent{Components: map[string]*configpb.ComponentIntent{ref: {Exposure: "internal"}}}
	}
	d := &webapi.Design{Name: "projects/p/designs/board", Config: &webapi.AnalysisConfig{Intent: internal("J1")}}
	p := &webapi.Project{Name: "projects/p"}

	ov, err := OverlayFor(context.Background(), nil, nil, p, d, nil, "")
	if err != nil {
		t.Fatalf("OverlayFor: %v", err)
	}
	if got := ReadOpts(ov.ReadOptions()...).Intent.GetComponents(); got["J1"] == nil {
		t.Errorf("the design's intent did not reach the read options BuildModel reads, got %v", got)
	}

	req := &webapi.OverlayConfig{Config: &webapi.AnalysisConfig{Intent: internal("J2")}}
	ov, err = OverlayFor(context.Background(), nil, nil, p, d, req, "")
	if err != nil {
		t.Fatalf("a request carrying intent for a design that declares its own must replace it, got %v", err)
	}
	if names := sourceNames(ov); len(names) != 1 || names[0] != "intent" {
		t.Errorf("want exactly one intent source, got %v", names)
	}
	if _, err := ov.Catalog(check.DefaultCatalog()); err != nil {
		t.Errorf("the composed catalog must accept the overlay: %v", err)
	}
	got := ReadOpts(ov.ReadOptions()...).Intent.GetComponents()
	if got["J2"] == nil || got["J1"] != nil {
		t.Errorf("the model must read the request's intent alone, got %v", got)
	}
}

// A datasheet service a request names and the host leaves out reaches the run's RunConfig by name,
// so a report says which folder it read no facts from (agni issue 2536).
func TestALeftOutDatasheetServiceIsNamedInTheRunConfig(t *testing.T) {
	res := &recordingResolver{specs: someSpecs(), leftOut: []string{"mount://m/params"}}
	req := &webapi.OverlayConfig{Config: &webapi.AnalysisConfig{DatasheetUris: []string{"mount://m/params"}}}
	ov, err := OverlayFor(context.Background(), res, nil, nil, nil, req, "")
	if err != nil {
		t.Fatalf("OverlayFor: %v", err)
	}
	rc := RunConfigProto(ov.Provenance(RunProvenance{}), 0)
	if rc.GetParams() || !slices.Equal(rc.GetDatasheetsLeftOut(), []string{"mount://m/params"}) {
		t.Errorf("RunConfig = params %v, left out %q; want no params and the folder named", rc.GetParams(), rc.GetDatasheetsLeftOut())
	}
	res.leftOut = nil
	ov, err = OverlayFor(context.Background(), res, nil, nil, nil, req, "")
	if err != nil {
		t.Fatal(err)
	}
	if rc := RunConfigProto(ov.Provenance(RunProvenance{}), 0); !rc.GetParams() || len(rc.GetDatasheetsLeftOut()) != 0 {
		t.Errorf("a service the host opened gives params %v, left out %q; want params and none left out (the control)", rc.GetParams(), rc.GetDatasheetsLeftOut())
	}
}
