package candidate

import (
	"os"
	"testing"

	"github.com/panyam/agni/datasheet/derive"
	"github.com/panyam/agni/datasheet/doc"
	candpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/candidate"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// LM1117's doc-IR, from TI's SNOS412Q page 4, proposes its two VIN rows, each citing the cell its
// value came from. Both pass the fabrication check, and accepting one gives a row with the value
// and the cell in its provenance (agni issue 261).
func TestDerivedSourceProposesCitedRows(t *testing.T) {
	f, err := os.Open("../dsservice/testdata/lm1117-docir.textproto")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d, err := doc.Load(f)
	if err != nil {
		t.Fatal(err)
	}
	recipes, err := derive.LoadRecipes(os.DirFS("../dsservice/testdata/recipes"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := DerivedSource{Recipes: recipes}.Propose(&candpb.Request{Mpn: "LM1117", Symbol: "V_IN"}, d)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("%d candidates, want the abs-max and the recommended VIN rows", len(got))
	}
	for _, c := range got {
		if err := Validate(c, d); err != nil {
			t.Errorf("%v: %v", c.GetCitation(), err)
		}
	}
	rec := got[1]
	if rec.GetLimitKind() != parampb.LimitKind_LIMIT_KIND_RECOMMENDED_OPERATING || rec.GetValue().GetMax() != 15 ||
		rec.GetCitation().GetQuote() != "15" || rec.GetCitation().GetRegionId() != "p4.t2" {
		t.Errorf("recommended candidate = %v, want max 15 V quoted from p4.t2", rec)
	}
	p, err := Accept(rec, d, "src")
	if err != nil {
		t.Fatal(err)
	}
	if p.GetValue().GetMax() != 15 || p.GetProv().GetPage() != 4 || p.GetProv().GetTableOrFigure() != "p4.t2 r2c2" {
		t.Errorf("accepted row = %v, want max 15 citing p4.t2 r2c2 on page 4", p)
	}
}

// A symbol the document states nowhere proposes nothing, and a request with no part number is
// refused.
func TestDerivedSourceProposesNothingItCannotFind(t *testing.T) {
	d := testDoc()
	if got, err := (DerivedSource{}).Propose(&candpb.Request{Mpn: "X", Symbol: "VIN"}, d); err != nil || len(got) != 0 {
		t.Errorf("no recipe: %v, %v, want none", got, err)
	}
	if _, err := (DerivedSource{}).Propose(&candpb.Request{Symbol: "VIN"}, d); err == nil {
		t.Error("a request with no part number was answered")
	}
}
