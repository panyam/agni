package dsservice

import (
	"context"
	"errors"
	"testing"
	"testing/fstest"

	"github.com/panyam/agni/datasheet/folder"
	derivepb "github.com/panyam/agni/datasheet/gen/go/agni/v1/derive"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/service"
)

// gapsOf counts a manifest's gaps by kind, and records each gap's region under its kind.
func gapsOf(m *derivepb.RunManifest) map[string][]string {
	out := map[string][]string{}
	for _, g := range m.GetGaps() {
		out[g.GetKind()] = append(out[g.GetKind()], g.GetRegion())
	}
	return out
}

// A person opens LM1117's datasheet in the workbench. Its page 4 has a thermal table no recipe
// classifies, and the run's gap list says so, naming that table and neither of the two it did read
// (agni issue 1212).
func TestGetDerivationListsWhatTheRunDidNotExtract(t *testing.T) {
	d := lm1117(t)
	d.Pages[0].Tables = append(d.Pages[0].Tables, &docpb.Table{
		Id: "p4.t9", Title: "7.4 Thermal Information", Rows: 1, Cols: 2, Bbox: &docpb.BBox{X: 10, Y: 500, Width: 200, Height: 40}, Confidence: 1,
		Cells: []*docpb.Cell{{Row: 0, Col: 0, Text: "RθJA"}, {Row: 0, Col: 1, Text: "61.5"}},
	})
	svc := newDS(&fakeDocLoader{doc: d}).WithDeriver(derivingStore(t, fstest.MapFS{}))
	resp, err := svc.GetDerivation(context.Background(), &dsapi.GetDerivationRequest{Uri: "mount://ds/ti/LM1117.pdf", Mpn: "LM1117"})
	if err != nil {
		t.Fatal(err)
	}
	if !resp.GetExtracted() || !resp.GetDerives() {
		t.Fatalf("extracted %v, derives %v; want both", resp.GetExtracted(), resp.GetDerives())
	}
	m := resp.GetManifest()
	if m.GetMpn() != "LM1117" || m.GetParametersEmitted() == 0 {
		t.Errorf("manifest for %q emitted %d parameters; want LM1117 with some", m.GetMpn(), m.GetParametersEmitted())
	}
	gaps := gapsOf(m)
	if got := gaps["unclassified-table"]; len(got) != 1 || got[0] != "p4.t9" {
		t.Errorf("unclassified tables %v, want [p4.t9]", got)
	}
}

// The listing's row for the part names the document's number and revision, so the run has no
// unidentified-document gap. A part the listing lacks has one.
func TestGetDerivationNamesTheDocumentFromTheListing(t *testing.T) {
	store := derivingStore(t, fstest.MapFS{})
	store.listing = folder.NewIndexListing(fstest.MapFS{folder.IndexFile: {Data: []byte(
		"documents:\n  - pdf: ti/LM1117.pdf\n    kind: datasheet\n    variants: [LM1117]\n    doc_number: SNOS412Q\n    revised: 2023-01\n",
	)}}, "datasheets")
	svc := newDS(&fakeDocLoader{doc: lm1117(t)}).WithDeriver(store)
	for mpn, want := range map[string]int{"LM1117": 0, "AMS1117": 1} {
		resp, err := svc.GetDerivation(context.Background(), &dsapi.GetDerivationRequest{Uri: "mount://ds/ti/LM1117.pdf", Mpn: mpn})
		if err != nil {
			t.Fatal(err)
		}
		if got := len(gapsOf(resp.GetManifest())["unidentified-document"]); got != want {
			t.Errorf("%s: %d unidentified-document gaps, want %d", mpn, got, want)
		}
	}
}

// recordingDeriver records the part each run was for.
type recordingDeriver struct{ asked []string }

func (r *recordingDeriver) Derivation(_ context.Context, _ *docpb.Document, mpn string) (*derivepb.RunManifest, error) {
	r.asked = append(r.asked, mpn)
	return &derivepb.RunManifest{Mpn: mpn}, nil
}

// A document opened from the folder tree names no part, so the run is for the part the doc-IR's
// title names, else a placeholder, since derive keys its output on a part number.
func TestGetDerivationWithNoPartNamed(t *testing.T) {
	rec := &recordingDeriver{}
	for _, title := range []string{"LM1117", ""} {
		svc := newDS(&fakeDocLoader{doc: &docpb.Document{Title: title}}).WithDeriver(rec)
		if _, err := svc.GetDerivation(context.Background(), &dsapi.GetDerivationRequest{Uri: "mount://ds/x.pdf"}); err != nil {
			t.Fatal(err)
		}
	}
	if len(rec.asked) != 2 || rec.asked[0] != "LM1117" || rec.asked[1] != unnamedPart {
		t.Errorf("runs were for %v, want [LM1117 %s]", rec.asked, unnamedPart)
	}
}

// A datasheet with no doc-IR has nothing to run over, and a server whose corpus runs no recipes says
// so, rather than answering an empty gap list that would read as a clean run.
func TestGetDerivationWithoutADocIROrADeriver(t *testing.T) {
	ctx := context.Background()
	req := &dsapi.GetDerivationRequest{Uri: "mount://ds/x.pdf"}
	resp, err := newDS(&fakeDocLoader{}).WithDeriver(&recordingDeriver{}).GetDerivation(ctx, req)
	if err != nil || resp.GetExtracted() || !resp.GetDerives() || resp.GetManifest() != nil {
		t.Errorf("no doc-IR: %v, %v; want extracted=false, derives=true and no manifest", resp, err)
	}
	resp, err = newDS(&fakeDocLoader{doc: &docpb.Document{Title: "X"}}).GetDerivation(ctx, req)
	if err != nil || !resp.GetExtracted() || resp.GetDerives() || resp.GetManifest() != nil {
		t.Errorf("no deriver: %v, %v; want extracted=true, derives=false and no manifest", resp, err)
	}
	if _, err := newDS(&fakeDocLoader{}).GetDerivation(ctx, &dsapi.GetDerivationRequest{}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("no document named: %v, want an invalid argument", err)
	}
}
