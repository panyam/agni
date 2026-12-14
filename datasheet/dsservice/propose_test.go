package dsservice

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/panyam/agni/datasheet/candidate"
	"github.com/panyam/agni/datasheet/derive"
	"github.com/panyam/agni/datasheet/doc"
	candpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/candidate"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/service"
)

// inventor proposes a value whose quote does not occur in the region it cites.
type inventor struct{}

func (inventor) Propose(req *candpb.Request, _ *docpb.Document) ([]*candpb.Candidate, error) {
	return []*candpb.Candidate{{
		Request:  req,
		Citation: &candpb.Citation{Page: 4, RegionId: "p4.t2", Row: 2, Col: 2, Quote: "12"},
		Source:   "invented", Confidence: 0.5,
	}}, nil
}

func lm1117(t *testing.T) *docpb.Document {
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
	return d
}

// A blocked check asks for LM1117's VIN in its datasheet. The derived rows come back cited, each with
// the row a person would accept, and an invented quote is refused and counted (agni issue 261).
func TestProposeCandidatesOffersOnlyCitedValues(t *testing.T) {
	recipes, err := derive.LoadRecipes(os.DirFS("testdata/recipes"))
	if err != nil {
		t.Fatal(err)
	}
	svc := newDS(&fakeDocLoader{doc: lm1117(t)}).WithCandidates(candidate.DerivedSource{Recipes: recipes}, inventor{})
	resp, err := svc.ProposeCandidates(context.Background(), &dsapi.ProposeCandidatesRequest{
		Uri: "mount://ds/ti/LM1117.pdf", Mpn: "LM1117", Symbol: "VIN", DocRef: "snos412q",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !resp.GetExtracted() || len(resp.GetCandidates()) != 2 || resp.GetRefused() != 1 {
		t.Fatalf("extracted %v, %d candidates, %d refused; want true, 2, 1", resp.GetExtracted(), len(resp.GetCandidates()), resp.GetRefused())
	}
	for _, c := range resp.GetCandidates() {
		p := c.GetParameter()
		if p.GetSymbol() != "VIN" || p.GetProv().GetDocRef() != "snos412q" || p.GetProv().GetConfidence() >= 1 {
			t.Errorf("row %v: want VIN citing snos412q below confidence 1", p)
		}
	}
}

// A datasheet with no doc-IR has nothing to propose from, and a request missing its symbol is
// refused.
func TestProposeCandidatesWithoutADocIROrASymbol(t *testing.T) {
	svc := newDS(&fakeDocLoader{}).WithCandidates(inventor{})
	resp, err := svc.ProposeCandidates(context.Background(), &dsapi.ProposeCandidatesRequest{Uri: "mount://ds/x.pdf", Mpn: "X", Symbol: "VIN"})
	if err != nil || resp.GetExtracted() || len(resp.GetCandidates()) != 0 {
		t.Errorf("no doc-IR: %v, %v; want extracted=false and none", resp, err)
	}
	if _, err := svc.ProposeCandidates(context.Background(), &dsapi.ProposeCandidatesRequest{Uri: "mount://ds/x.pdf", Mpn: "X"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("no symbol: %v, want an invalid argument", err)
	}
}
