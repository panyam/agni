package dsservice

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/panyam/agni/datasheet/folder"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni"
	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/review"
	"github.com/panyam/agni/datasheet/derive"
	"github.com/panyam/agni/datasheet/doc"
	derivepb "github.com/panyam/agni/datasheet/gen/go/agni/v1/derive"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	_ "github.com/panyam/agni/stdlib/lib"           // the shipped derived relations
	_ "github.com/panyam/agni/stdlib/relations"     // the built-in fact relations agni.New requires
	_ "github.com/panyam/agni/stdlib/reviewquery"   // review manifests' query bindings
	_ "github.com/panyam/agni/stdlib/rules/builtin" // the rail rules
	_ "github.com/panyam/agni/stdlib/rules/datalog" // the datalog rule source
)

const (
	lm1117Doc  = "mount://datasheets/ti/LM1117.pdf"
	ams1117Doc = "mount://datasheets/ams/AMS1117.pdf"
)

// fixtureDocs serves a doc-IR per document URI, and none for anything else, as a datasheet that has
// not been extracted yet.
type fixtureDocs map[string]*docpb.Document

func (f fixtureDocs) Document(_ context.Context, uri mounts.URI) (*docpb.Document, error) {
	return f[uri.String()], nil
}

// acmeRegDoc is a datasheet whose recommended table states each row's condition in a column, so
// derive can compare its rows unattended.
const acmeRegDoc = "mount://datasheets/acme/REG.pdf"

func acmeRegDocIR() *docpb.Document {
	t := &docpb.Table{
		Id: "p1.t1", Title: "Recommended Operating Conditions",
		Bbox: &docpb.BBox{X: 10, Y: 10, Width: 100, Height: 50}, Rows: 2, Cols: 5, Confidence: 1,
		Cells: []*docpb.Cell{
			{Row: 0, Col: 0, Text: "Symbol", IsHeader: true},
			{Row: 0, Col: 1, Text: "Parameter", IsHeader: true},
			{Row: 0, Col: 2, Text: "Conditions", IsHeader: true},
			{Row: 0, Col: 3, Text: "Max", IsHeader: true},
			{Row: 0, Col: 4, Text: "Unit", IsHeader: true},
			{Row: 1, Col: 0, Text: "VIN"},
			{Row: 1, Col: 1, Text: "Input voltage"},
			{Row: 1, Col: 2, Text: "TA = 25C"},
			{Row: 1, Col: 3, Text: "6"},
			{Row: 1, Col: 4, Text: "V"},
		},
	}
	t.ContentHash = doc.TableHash(t)
	return &docpb.Document{
		ContentHash: "sha256:acme-reg", Producer: "hand", PageCount: 1, Title: "ACME REG",
		Pages: []*docpb.Page{{Number: 1, Width: 612, Height: 792, Tables: []*docpb.Table{t}}},
	}
}

func derivingStore(t *testing.T, published fstest.MapFS) *DerivingStore {
	t.Helper()
	f, err := os.Open("testdata/lm1117-docir.textproto")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d, err := doc.Load(f)
	if err != nil {
		t.Fatal(err)
	}
	recipes, err := derive.LoadRecipes(os.DirFS("testdata/recipes"))
	if err != nil {
		t.Fatal(err)
	}
	store, err := folder.NewDirFetcher(published)
	if err != nil {
		t.Fatal(err)
	}
	recipes = append(recipes, &derivepb.Recipe{
		Name: "acme", DocTitlePattern: "ACME REG",
		Tables: []*derivepb.TableRule{{TitlePattern: "Recommended", LimitKind: "LIMIT_KIND_RECOMMENDED_OPERATING"}},
	})
	listing := listingOf(map[string]string{"LM1117": lm1117Doc, "AMS1117": ams1117Doc, "ACME-REG": acmeRegDoc})
	return NewDerivingStore(store, fixtureDocs{lm1117Doc: d, acmeRegDoc: acmeRegDocIR()}, listing, recipes, nil)
}

// listingOf is a corpus listing whose rows give each part, by ordering code, its document under the
// datasheets mount.
func listingOf(docs map[string]string) param.Listing {
	var b strings.Builder
	b.WriteString("documents:\n")
	for mpn, doc := range docs {
		fmt.Fprintf(&b, "  - pdf: %s\n    kind: datasheet\n    variants: [%s]\n", strings.TrimPrefix(doc, "mount://datasheets/"), mpn)
	}
	return folder.NewIndexListing(fstest.MapFS{folder.IndexFile: {Data: []byte(b.String())}}, "datasheets")
}

func resolutionsByKey(res []*parampb.Resolution) map[string]*parampb.Resolution {
	out := map[string]*parampb.Resolution{}
	for _, r := range res {
		out[param.MPNKey(r.GetMpn())+"/"+r.GetSymbol()] = r
	}
	return out
}

// With nothing published, LM1117's VIN is found in its doc-IR, under TI's printed note, which derive
// keeps as raw text. So the row waits for a person, its resolution names the document, and the row
// travels in the spec as the candidate. A row derive can prove the conditions of resolves by recipe.
// A symbol the doc-IR lacks needs a person, a part whose datasheet is not extracted needs a person,
// and a part with no datasheet is unresolved (agni issue 1207).
func TestDerivingStoreResolvesFromTheDocIR(t *testing.T) {
	s := derivingStore(t, fstest.MapFS{})
	specs, _, res, err := s.Resolve(context.Background(), []string{"LM1117", "AMS1117", "ACME-1", "ACME-REG"}, []string{"VIN", "IQ"})
	if err != nil {
		t.Fatal(err)
	}
	by := resolutionsByKey(res)
	for key, want := range map[string]struct {
		src parampb.ResolutionSource
		doc string
	}{
		"LM1117/VIN":   {parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON, lm1117Doc},
		"LM1117/IQ":    {parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON, lm1117Doc},
		"AMS1117/VIN":  {parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON, ams1117Doc},
		"ACME-1/VIN":   {parampb.ResolutionSource_RESOLUTION_SOURCE_UNRESOLVED, ""},
		"ACME-REG/VIN": {parampb.ResolutionSource_RESOLUTION_SOURCE_RECIPE, acmeRegDoc},
		"ACME-REG/IQ":  {parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON, acmeRegDoc},
	} {
		if got := by[key]; got.GetSource() != want.src || got.GetDocument() != want.doc {
			t.Errorf("%s = %v, want %v naming %q", key, got, want.src, want.doc)
		}
	}
	if len(res) != 8 {
		t.Errorf("%d resolutions, want 8 (4 parts by 2 symbols)", len(res))
	}
	byMPN := map[string]*parampb.PartSpec{}
	for _, sp := range specs {
		byMPN[sp.GetMpn()] = sp
	}
	if len(specs) != 2 || byMPN["LM1117"] == nil || byMPN["ACME-REG"] == nil {
		t.Fatalf("specs = %v, want the derived LM1117 and ACME-REG", specs)
	}
	var rec *parampb.Parameter
	for _, p := range byMPN["LM1117"].GetParameters() {
		if p.GetSymbol() == "VIN" && p.GetLimitKind() == parampb.LimitKind_LIMIT_KIND_RECOMMENDED_OPERATING {
			rec = p
		}
	}
	if rec.GetValue().GetMax() != 15 || rec.GetProv().GetConfidence() >= 1 || rec.GetProv().GetPage() != 4 || param.MachineComparable(rec) {
		t.Errorf("derived recommended VIN = %v, want the 15 V candidate from page 4, below confidence 1, not comparable", rec)
	}
}

// A published spec keeps what it states, and gains only the derived rows of the symbols it lacked,
// under a document reference that cannot collide with its own.
func TestDerivingStoreMergesIntoAPublishedSpec(t *testing.T) {
	published := fstest.MapFS{"lm1117.textproto": {Data: []byte(`
mpn: "LM1117"
manufacturer: "Texas Instruments"
docs { id: "src" title: "SNOS412Q" }
parameters {
  name: "Junction temperature" symbol: "TJ" limit_kind: LIMIT_KIND_ABSOLUTE_MAX
  value { max: 150 } unit: "C" condition_coverage: CONDITION_COVERAGE_UNCONDITIONAL
  prov { doc_ref: "src" page: 4 table_or_figure: "7.1 Absolute Maximum Ratings" method: "hand" confidence: 1 }
}`)}}
	s := derivingStore(t, published)
	specs, _, res, err := s.Resolve(context.Background(), []string{"LM1117"}, []string{"TJ", "VIN"})
	if err != nil {
		t.Fatal(err)
	}
	by := resolutionsByKey(res)
	if by["LM1117/TJ"].GetSource() != parampb.ResolutionSource_RESOLUTION_SOURCE_CACHE ||
		by["LM1117/VIN"].GetSource() != parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON {
		t.Errorf("resolutions = %v, want TJ from the cache and VIN waiting for a person", res)
	}
	if len(specs) != 1 {
		t.Fatalf("specs = %v, want 1", specs)
	}
	var tj, vin int
	for _, p := range specs[0].GetParameters() {
		switch p.GetSymbol() {
		case "TJ":
			tj++
			if p.GetProv().GetMethod() != "hand" {
				t.Errorf("TJ came from %q, want the published hand row only", p.GetProv().GetMethod())
			}
		case "VIN":
			vin++
			if p.GetProv().GetDocRef() == "src" {
				t.Errorf("a derived VIN cites %q, the published spec's own document", p.GetProv().GetDocRef())
			}
		}
	}
	if tj != 1 || vin != 2 {
		t.Errorf("TJ rows = %d and VIN rows = %d, want 1 published and 2 derived", tj, vin)
	}
	if err := param.Validate(specs[0]); err != nil {
		t.Errorf("merged spec fails validation: %v", err)
	}
}

// ldoOnRail is LM1117 with its input pin on rail, and nothing else.
func ldoOnRail(rail string) *ir.Design {
	return &ir.Design{
		Libraries: []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{
			Name: "LDO",
			Pins: []*ir.Pin{{Name: "VIN", Designator: "3", Direction: ir.PinDirection_PIN_DIRECTION_POWER_IN}},
		}}}},
		Components: []*ir.Component{{
			RefDes: "U1", Mpn: "LM1117", Attributes: map[string]string{},
			Sections: []*ir.ComponentSection{{PartRef: "LDO", LibraryRef: "lib"}},
			Prov:     &ir.Provenance{SourceFile: "t"},
		}},
		Nets: []*ir.Net{{
			Name: rail, Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "3"}},
			Prov: &ir.Provenance{SourceFile: "t"},
		}},
	}
}

// confirmedLM1117 is what a person publishes after confirming the derived recommended VIN against
// page 4: the printed note judged boilerplate, so the row is unconditional, and verified.
const confirmedLM1117 = `
mpn: "LM1117"
manufacturer: "Texas Instruments"
docs { id: "snos412q" title: "SNOS412Q - FEBRUARY 2000 - REVISED JANUARY 2023" }
parameters {
  name: "Input voltage (VIN to GND)" symbol: "VIN" limit_kind: LIMIT_KIND_RECOMMENDED_OPERATING
  value { max: 15 } unit: "V" condition_coverage: CONDITION_COVERAGE_UNCONDITIONAL
  prov { doc_ref: "snos412q" page: 4 table_or_figure: "7.3 Recommended Operating Conditions" method: "hand" confidence: 1 }
}`

// The ticket's acceptance, as #1711 decided it. Nothing about LM1117 is published, so the run
// derives its recommended VIN from the doc-IR on demand, finds TI's printed note on it, and leaves
// the row for a person: the check is blocked, and the review names the part and the document to
// open. Once a person publishes the confirmed row, the same check judges the part and fires on a
// 16 V rail. The engine asks for every symbol its catalog declares, as Engine.RuleServices wires it
// (agni issue 1207).
func TestARailCheckIsBlockedUntilAPersonConfirmsTheDerivedValue(t *testing.T) {
	e, err := agni.New()
	if err != nil {
		t.Fatal(err)
	}
	man := review.Manifest{Name: "t", Areas: []review.Area{{Name: "A", Items: []review.Item{
		{ID: "rec", Title: "recommended", Binding: review.Binding{Rule: "rail-nominal-out-of-recommended"}},
	}}}}
	run := func(published fstest.MapFS) review.ItemResult {
		specs := param.Asking(param.NewRemote(derivingStore(t, published), time.Minute), e.Catalog().ParamSymbols())
		// The model build's prefetch, as service.BuildModel makes it.
		if err := specs.(param.Prefetcher).Prefetch(context.Background(), []string{"LM1117"}); err != nil {
			t.Fatal(err)
		}
		m := check.NewModel(ldoOnRail("+16V"), check.WithParamProvider(specs))
		rep, err := review.Run(context.Background(), review.RunParams{Model: m, Catalog: e.Catalog(), Manifest: man, Design: "d"})
		if err != nil {
			t.Fatal(err)
		}
		return rep.Areas[0].Items[0]
	}

	blocked := run(fstest.MapFS{})
	if blocked.Outcome == review.Pass || blocked.Outcome == review.Fail || len(blocked.Findings) != 0 {
		t.Errorf("derived only: got %s with %d findings, want a blocked outcome and none", blocked.Outcome, len(blocked.Findings))
	}
	if len(blocked.Unmet) != 1 || blocked.Unmet[0].MPN != "LM1117" || blocked.Unmet[0].Document != lm1117Doc ||
		blocked.Unmet[0].Source != parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON {
		t.Errorf("derived only: unmet = %+v, want LM1117 waiting for a person at %s", blocked.Unmet, lm1117Doc)
	}

	judged := run(fstest.MapFS{"lm1117.textproto": {Data: []byte(confirmedLM1117)}})
	if judged.Outcome != review.Fail || len(judged.Findings) != 1 || len(judged.Unmet) != 0 {
		t.Fatalf("confirmed: got %s with %d findings and unmet %+v (%s), want fail with 1 and none", judged.Outcome, len(judged.Findings), judged.Unmet, judged.Note)
	}
	if msg := judged.Findings[0].Message; !strings.Contains(msg, "exceeds recommended maximum 15V") {
		t.Errorf("finding = %q, want it to cite the 15 V maximum", msg)
	}
}

// A part the listing names a literature number and revision for is derived citing them, so a check
// over its derived values names the revision to open (agni issue 290).
func TestADerivedSpecCitesItsListedRevision(t *testing.T) {
	s := derivingStore(t, fstest.MapFS{})
	s.listing = folder.NewIndexListing(fstest.MapFS{folder.IndexFile: {Data: []byte("documents:\n  - pdf: " + strings.TrimPrefix(lm1117Doc, "mount://datasheets/") +
		"\n    kind: datasheet\n    doc_number: SNOS412Q\n    revised: January 2023\n    title: LM1117 800-mA Low-Dropout Linear Regulator\n    variants: [LM1117]\n")}}, "datasheets")
	specs, _, _, err := s.Resolve(context.Background(), []string{"LM1117"}, []string{"VIN"})
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 1 || len(specs[0].GetDocs()) == 0 {
		t.Fatalf("specs = %v, want the derived LM1117", specs)
	}
	if got := specs[0].GetDocs()[0].GetTitle(); got != "SNOS412Q, revised January 2023: LM1117 800-mA Low-Dropout Linear Regulator" {
		t.Errorf("the derived spec cites %q, want the listing's number and revision", got)
	}
}
