package param

import (
	"bytes"
	"context"
	"testing"
	"time"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// A folder answers what its specs state, and names every other part and symbol as unresolved, so a
// run can report what it asked for and did not get (agni issue 1207).
func TestResolveStoredNamesEveryAskedPair(t *testing.T) {
	spec, err := Load(bytes.NewReader(fixtureBytes(t, "lm1117.textproto")))
	if err != nil {
		t.Fatal(err)
	}
	d := setFetcher{ParamSet{MPNKey(spec.Mpn): spec}}
	specs, gen, res, err := ResolveStored(context.Background(), d, []string{"lm1117", "LM1117 ", "AMS1117"}, []string{"V_IN", "IQ"})
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 1 || gen != 1 {
		t.Fatalf("specs = %d at generation %d, want 1 at 1", len(specs), gen)
	}
	want := []string{
		"lm1117/V_IN/CACHE",
		"lm1117/IQ/UNRESOLVED",
		"AMS1117/V_IN/UNRESOLVED",
		"AMS1117/IQ/UNRESOLVED",
	}
	if got := resolutionKeys(res); !equalStrings(got, want) {
		t.Errorf("resolutions = %v, want %v", got, want)
	}
}

// With no symbols each part is asked as a whole, and answered when it has a spec at all.
func TestStoredResolutionsWholePart(t *testing.T) {
	specs := []*parampb.PartSpec{{Mpn: "LM1117"}}
	got := resolutionKeys(StoredResolutions(specs, []string{"LM1117", "AMS1117"}, nil))
	want := []string{"LM1117//CACHE", "AMS1117//UNRESOLVED"}
	if !equalStrings(got, want) {
		t.Errorf("resolutions = %v, want %v", got, want)
	}
}

func resolutionKeys(res []*parampb.Resolution) []string {
	out := make([]string, 0, len(res))
	for _, r := range res {
		src := r.GetSource().String()[len("RESOLUTION_SOURCE_"):]
		out = append(out, r.GetMpn()+"/"+r.GetSymbol()+"/"+src)
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// fakeResolver is a fakeCorpus that also derives: a symbol in derivable is filled on the part's spec
// as a recipe would, a part in documents with anything else asked needs a person, and every other
// pair is unresolved. It counts Resolve calls.
type fakeResolver struct {
	*fakeCorpus
	derivable    map[string]bool
	documents    map[string]string
	resolveCalls int
	askedSymbols [][]string
}

func (f *fakeResolver) Resolve(_ context.Context, mpns, symbols []string) ([]*parampb.PartSpec, uint64, []*parampb.Resolution, error) {
	f.resolveCalls++
	f.askedSymbols = append(f.askedSymbols, symbols)
	var specs []*parampb.PartSpec
	var res []*parampb.Resolution
	for _, m := range mpns {
		spec := f.specs[m]
		doc := f.documents[m]
		var derived *parampb.PartSpec
		for _, sym := range symbols {
			x := &parampb.Resolution{Mpn: m, Symbol: sym, Document: doc}
			switch {
			case StatedSymbols(spec)[SymbolKey(sym)]:
				x.Source = parampb.ResolutionSource_RESOLUTION_SOURCE_CACHE
			case doc != "" && f.derivable[sym]:
				if derived == nil {
					derived = &parampb.PartSpec{Mpn: m}
					if spec != nil {
						derived.Parameters = append(derived.Parameters, spec.GetParameters()...)
					}
				}
				derived.Parameters = append(derived.Parameters, &parampb.Parameter{Symbol: sym})
				x.Source = parampb.ResolutionSource_RESOLUTION_SOURCE_RECIPE
			case doc != "":
				x.Source = parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON
			default:
				x.Source = parampb.ResolutionSource_RESOLUTION_SOURCE_UNRESOLVED
			}
			res = append(res, x)
		}
		if derived != nil {
			spec = derived
		}
		if spec != nil {
			specs = append(specs, spec)
		}
	}
	return specs, f.gen, res, nil
}

func resolverOf() *fakeResolver {
	return &fakeResolver{
		fakeCorpus: corpusOf(),
		derivable:  map[string]bool{"VIN": true},
		documents:  map[string]string{"LM1117": "datasheets://ti/lm1117.pdf"},
	}
}

// A rule reads a symbol no published spec states. The first ask derives it, and a second ask for
// the same part and symbol answers from the cache with no call (agni issue 1207).
func TestRemoteResolvesAMissThenAnswersFromTheCache(t *testing.T) {
	f := resolverOf()
	r, _ := remoteAt(f, time.Minute)
	for range 2 {
		if err := r.PrefetchSymbols(context.Background(), []string{"lm1117"}, []string{"VIN"}); err != nil {
			t.Fatal(err)
		}
	}
	if f.resolveCalls != 1 || f.batchCalls != 0 {
		t.Errorf("Resolve calls = %d and BatchGet calls = %d, want 1 and 0", f.resolveCalls, f.batchCalls)
	}
	if !StatedSymbols(r.Lookup("LM1117"))["VIN"] {
		t.Errorf("Lookup(LM1117) = %v, want the derived VIN", r.Lookup("LM1117"))
	}
	if got := r.Resolution("LM1117", "V_IN", "").GetSource(); got != parampb.ResolutionSource_RESOLUTION_SOURCE_RECIPE {
		t.Errorf("Resolution(LM1117, V_IN) = %v, want RECIPE", got)
	}
}

// A new symbol asks again for the parts that lack it, and a part the recipe cannot answer names its
// document for a person.
func TestRemoteAsksAgainForANewSymbol(t *testing.T) {
	f := resolverOf()
	r, _ := remoteAt(f, time.Minute)
	ctx := context.Background()
	if err := r.PrefetchSymbols(ctx, []string{"LM1117"}, []string{"VIN"}); err != nil {
		t.Fatal(err)
	}
	if err := r.PrefetchSymbols(ctx, []string{"LM1117"}, []string{"VIN", "IQ"}); err != nil {
		t.Fatal(err)
	}
	if f.resolveCalls != 2 {
		t.Fatalf("Resolve calls = %d, want 2", f.resolveCalls)
	}
	x := r.Resolution("LM1117", "IQ", "")
	if x.GetSource() != parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON || x.GetDocument() != "datasheets://ti/lm1117.pdf" {
		t.Errorf("Resolution(LM1117, IQ) = %v, want NEEDS_PERSON naming the document", x)
	}
	if r.Resolution("AMS1117", "VIN", "") != nil {
		t.Error("Resolution for a part never asked is not nil")
	}
}

// A published spec moves the generation, and every derived answer goes with it.
func TestRemoteForgetsResolutionsWhenTheGenerationMoves(t *testing.T) {
	f := resolverOf()
	r, now := remoteAt(f, time.Minute)
	ctx := context.Background()
	if err := r.PrefetchSymbols(ctx, []string{"LM1117"}, []string{"VIN"}); err != nil {
		t.Fatal(err)
	}
	f.gen++
	*now = now.Add(2 * time.Minute)
	if err := r.PrefetchSymbols(ctx, []string{"LM1117"}, []string{"VIN"}); err != nil {
		t.Fatal(err)
	}
	if f.resolveCalls != 2 {
		t.Errorf("Resolve calls = %d, want 2 after the generation moved", f.resolveCalls)
	}
}

// With no symbols there is nothing to resolve, so a Resolver is fetched from as Prefetch always did.
func TestRemoteWithNoSymbolsFetches(t *testing.T) {
	f := resolverOf()
	r, _ := remoteAt(f, time.Minute)
	if err := r.Prefetch(context.Background(), []string{"LM1117"}); err != nil {
		t.Fatal(err)
	}
	if f.resolveCalls != 0 || f.batchCalls != 1 {
		t.Errorf("Resolve calls = %d and BatchGet calls = %d, want 0 and 1", f.resolveCalls, f.batchCalls)
	}
	if got := r.Resolution("LM1117", "VIN", "").GetSource(); got != parampb.ResolutionSource_RESOLUTION_SOURCE_UNRESOLVED {
		t.Errorf("Resolution(LM1117, VIN) = %v, want UNRESOLVED from the unseeded spec", got)
	}
}

// A project's own spec wins the whole part, so its Resolution comes from that spec even when the
// shared corpus below it derived the symbol. A part only the corpus knows answers through it.
func TestLayeredResolutionFollowsLookup(t *testing.T) {
	f := resolverOf()
	f.documents["AMS1117"] = "datasheets://ams/ams1117.pdf"
	remote, _ := remoteAt(f, time.Minute)
	project := ParamSet{"LM1117": {Mpn: "LM1117", Parameters: []*parampb.Parameter{{Symbol: "IQ"}}}}
	l := Layered{{Name: "project", Provider: project}, {Name: "shared", Provider: remote}}
	if err := l.PrefetchSymbols(context.Background(), []string{"LM1117", "AMS1117"}, []string{"VIN"}); err != nil {
		t.Fatal(err)
	}
	if got := l.Resolution("LM1117", "VIN", "").GetSource(); got != parampb.ResolutionSource_RESOLUTION_SOURCE_UNRESOLVED {
		t.Errorf("LM1117 VIN = %v, want UNRESOLVED from the project's spec", got)
	}
	if got := l.Resolution("AMS1117", "VIN", "").GetSource(); got != parampb.ResolutionSource_RESOLUTION_SOURCE_RECIPE {
		t.Errorf("AMS1117 VIN = %v, want RECIPE from the shared corpus", got)
	}
	if (Layered{{Name: "project", Provider: project}}).Resolution("LM1117", "VIN", "") != nil {
		t.Error("a Layered with no SymbolPrefetcher answered a Resolution")
	}
}

// The model build only calls Prefetch. Asking makes that Prefetch ask for the catalog's symbols,
// through a project layer that does not resolve, and a run's own symbols add to them.
func TestAskingMakesPrefetchResolve(t *testing.T) {
	f := resolverOf()
	remote, _ := remoteAt(f, time.Minute)
	project := ParamSet{}
	l := Layered{{Name: CorpusProject, Provider: project}, {Name: CorpusShared, Provider: Asking(remote, []string{"VIN", "VCC"})}}
	if err := l.Prefetch(context.Background(), []string{"LM1117"}); err != nil {
		t.Fatal(err)
	}
	if f.resolveCalls != 1 || !equalStrings(f.askedSymbols[0], []string{"VIN", "VCC"}) {
		t.Fatalf("Resolve calls = %d asking %v, want 1 asking [VIN VCC]", f.resolveCalls, f.askedSymbols)
	}
	if got := l.Resolution("LM1117", "VIN", "").GetSource(); got != parampb.ResolutionSource_RESOLUTION_SOURCE_RECIPE {
		t.Errorf("Resolution(LM1117, VIN) = %v, want RECIPE", got)
	}
	if err := l.PrefetchSymbols(context.Background(), []string{"LM1117"}, []string{"vcc", "IQ"}); err != nil {
		t.Fatal(err)
	}
	if got := f.askedSymbols[len(f.askedSymbols)-1]; !equalStrings(got, []string{"VIN", "VCC", "IQ"}) {
		t.Errorf("a run's own symbols asked %v, want [VIN VCC IQ]", got)
	}
	if p := Asking(project, []string{"VIN"}); p == nil || !isParamSet(p) {
		t.Error("Asking changed a provider that does not resolve")
	}
}

func isParamSet(p ParamProvider) bool { _, ok := p.(ParamSet); return ok }

// A board's class layer keys on VersionOf its corpus, so a corpus the engine wraps to ask for its
// symbols still names the generation it answers at (agni issue 2501).
func TestAskingKeepsTheCorpusVersion(t *testing.T) {
	f := resolverOf()
	remote, _ := remoteAt(f, time.Minute)
	if err := remote.Prefetch(context.Background(), []string{"LM1117"}); err != nil {
		t.Fatal(err)
	}
	if VersionOf(remote) == "" {
		t.Fatal("the bare Remote names no version (the control)")
	}
	if got, want := VersionOf(Asking(remote, []string{"VIN"})), VersionOf(remote); got != want {
		t.Errorf("VersionOf the asking corpus = %q; want the Remote's %q", got, want)
	}
}

// setFetcher answers from a ParamSet at generation 1, matching MPNs as ParamSet.Lookup does, as a
// folder of specs answers.
type setFetcher struct{ set ParamSet }

func (f setFetcher) BatchGet(_ context.Context, mpns []string) ([]*parampb.PartSpec, uint64, error) {
	var out []*parampb.PartSpec
	for _, m := range mpns {
		if s := f.set.Lookup(m); s != nil {
			out = append(out, s)
		}
	}
	return out, 1, nil
}

func (setFetcher) Generation(context.Context) (uint64, error) { return 1, nil }
