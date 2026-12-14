package main

import (
	"context"
	"fmt"
	"os"
	"strings"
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
	"github.com/panyam/agni/datasheet/dsservice"
	derivepb "github.com/panyam/agni/datasheet/gen/go/agni/v1/derive"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	_ "github.com/panyam/agni/stdlib/lib"
	_ "github.com/panyam/agni/stdlib/relations"
	_ "github.com/panyam/agni/stdlib/reviewquery"
	_ "github.com/panyam/agni/stdlib/rules/builtin"
	_ "github.com/panyam/agni/stdlib/rules/datalog"
)

// The datasheet module's LM1117 fixture: two tables from TI's SNOS412Q, page 4, as a doc-IR, and
// the recipe that names their rows. The example reads them in place rather than carrying a copy.
const (
	docIRPath  = "../../datasheet/dsservice/testdata/lm1117-docir.textproto"
	recipesDir = "../../datasheet/dsservice/testdata/recipes"
	lm1117Doc  = "mount://datasheets/ti/LM1117.pdf"
)

// confirmedLM1117 is what a person publishes after checking the derived row against page 4: TI's
// printed note judged boilerplate, so the row is unconditional, and the value verified by hand.
const confirmedLM1117 = `
mpn: "LM1117"
manufacturer: "Texas Instruments"
docs { id: "snos412q" title: "SNOS412Q - FEBRUARY 2000 - REVISED JANUARY 2023" }
parameters {
  name: "Input voltage (VIN to GND)" symbol: "VIN" limit_kind: LIMIT_KIND_RECOMMENDED_OPERATING
  value { max: 15 } unit: "V" condition_coverage: CONDITION_COVERAGE_UNCONDITIONAL
  prov { doc_ref: "snos412q" page: 4 table_or_figure: "7.3 Recommended Operating Conditions" method: "hand" confidence: 1 }
}`

// ldoOnRail is one LM1117, U1, with its input pin on rail.
func ldoOnRail(rail string) *ir.Design {
	return &ir.Design{
		Libraries: []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{
			Name: "LDO",
			Pins: []*ir.Pin{{Name: "VIN", Designator: "3", Direction: ir.PinDirection_PIN_DIRECTION_POWER_IN}},
		}}}},
		Components: []*ir.Component{{
			RefDes: "U1", Mpn: "LM1117", Attributes: map[string]string{},
			Sections: []*ir.ComponentSection{{PartRef: "LDO", LibraryRef: "lib"}},
			Prov:     &ir.Provenance{SourceFile: "example"},
		}},
		Nets: []*ir.Net{{
			Name: rail, Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "3"}},
			Prov: &ir.Provenance{SourceFile: "example"},
		}},
	}
}

// docs serves the LM1117 doc-IR for its datasheet URI, as agnids reads it from the corpus store.
type docs struct{ lm1117 *docpb.Document }

func (d docs) Document(_ context.Context, uri mounts.URI) (*docpb.Document, error) {
	if uri.String() == lm1117Doc {
		return d.lm1117, nil
	}
	return nil, nil
}

func loadInputs() (*docpb.Document, []*derivepb.Recipe, error) {
	f, err := os.Open(docIRPath)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	d, err := doc.Load(f)
	if err != nil {
		return nil, nil, err
	}
	recipes, err := derive.LoadRecipes(os.DirFS(recipesDir))
	return d, recipes, err
}

// derivedRows runs derive over the doc-IR, and lists each row with whether a rule may compare it
// unattended.
func derivedRows() ([]string, error) {
	d, recipes, err := loadInputs()
	if err != nil {
		return nil, err
	}
	spec, _, err := derive.Run(d, recipes, nil, derive.Identity{MPN: "LM1117", Locator: lm1117Doc})
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range spec.GetParameters() {
		out = append(out, fmt.Sprintf("%-4s %-36q %-26s max %g %s, comparable unattended: %v",
			p.GetSymbol(), p.GetName(), strings.TrimPrefix(p.GetLimitKind().String(), "LIMIT_KIND_"),
			p.GetValue().GetMax(), p.GetUnit(), param.MachineComparable(p)))
	}
	return out, nil
}

// reviewRail runs the rail-nominal item on LM1117 at 16 V, over a corpus that publishes what
// published holds and resolves the rest from the doc-IR.
func reviewRail(published fstest.MapFS) (review.ItemResult, error) {
	e, err := agni.New()
	if err != nil {
		return review.ItemResult{}, err
	}
	d, recipes, err := loadInputs()
	if err != nil {
		return review.ItemResult{}, err
	}
	store, err := folder.NewDirFetcher(published)
	if err != nil {
		return review.ItemResult{}, err
	}
	// The corpus's index.yaml names LM1117's datasheet by its ordering code, under the mount that
	// holds the PDFs.
	listing := folder.NewIndexListing(fstest.MapFS{folder.IndexFile: {Data: []byte("documents:\n  - pdf: ti/LM1117.pdf\n    kind: datasheet\n    variants: [LM1117]\n")}}, "datasheets")
	corpus := dsservice.NewDerivingStore(store, docs{d}, listing, recipes, nil)
	// What agni serve --datasheets builds: the engine asks the corpus for every datasheet symbol
	// its rules declare whenever a model build prefetches.
	specs := e.AskingSpecs(param.NewRemote(corpus, time.Minute))
	if err := specs.(param.Prefetcher).Prefetch(context.Background(), []string{"LM1117"}); err != nil {
		return review.ItemResult{}, err
	}
	m := check.NewModel(ldoOnRail("+16V"), check.WithParamProvider(specs))
	man := review.Manifest{Name: "example", Areas: []review.Area{{Name: "Power", Items: []review.Item{
		{ID: "rec", Title: "rails inside each part's recommended range", Binding: review.Binding{Rule: "rail-nominal-out-of-recommended"}},
	}}}}
	rep, err := review.Run(context.Background(), review.RunParams{Model: m, Catalog: e.Catalog(), Manifest: man, Design: "example"})
	if err != nil {
		return review.ItemResult{}, err
	}
	return rep.Areas[0].Items[0], nil
}

// proposals asks DatasheetService what a person sent from the blocked check is offered for LM1117's
// VIN: each derived row, citing the cell its value came from.
func proposals() ([]string, error) {
	d, recipes, err := loadInputs()
	if err != nil {
		return nil, err
	}
	corpus := dsservice.NewDerivingStore(nil, docs{d}, nil, recipes, nil)
	svc := dsservice.NewDatasheetService(docs{d}, nil, nil, nil).WithCandidates(corpus)
	resp, err := svc.ProposeCandidates(context.Background(), &dsapi.ProposeCandidatesRequest{
		Uri: lm1117Doc, Mpn: "LM1117", Symbol: "VIN", DocRef: "snos412q",
	})
	if err != nil {
		return nil, err
	}
	var out []string
	for _, c := range resp.GetCandidates() {
		cit := c.GetCandidate().GetCitation()
		out = append(out, fmt.Sprintf("%s max %g %s, page %d, %s row %d column %d, quoting %q",
			strings.TrimPrefix(c.GetParameter().GetLimitKind().String(), "LIMIT_KIND_"),
			c.GetParameter().GetValue().GetMax(), c.GetParameter().GetUnit(),
			cit.GetPage(), cit.GetRegionId(), cit.GetRow(), cit.GetCol(), cit.GetQuote()))
	}
	return out, nil
}

// itemLines prints an item's outcome, findings and unmet dependencies.
func itemLines(it review.ItemResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "outcome: %s\n", it.Outcome)
	if it.Note != "" {
		fmt.Fprintf(&b, "note:    %s\n", it.Note)
	}
	for _, f := range it.Findings {
		fmt.Fprintf(&b, "finding: %s\n", f.Message)
	}
	for _, u := range it.Unmet {
		fmt.Fprintf(&b, "unmet:   %s needs %s (%s), open %s\n", u.MPN, u.Symbol,
			strings.TrimPrefix(u.Source.String(), "RESOLUTION_SOURCE_"), u.Document)
	}
	return b.String()
}
