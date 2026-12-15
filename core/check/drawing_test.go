package check

import (
	"testing"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

type sheetsByRef map[string][]string

func (s sheetsByRef) SheetsOf(e Entity) []string { return s[e.Ref] }

// A drawing attaches to a wrapper, never to the model it wraps, so a host can attach one per request
// to a model it shares (agni issue 2591).
func TestWithDrawingLeavesTheSharedModelBare(t *testing.T) {
	m := NewModel(&ir.Design{Components: []*ir.Component{{RefDes: "U1"}}})
	d := sheetsByRef{"U1": {"/Power"}}
	drawn := WithDrawing(m, d)
	if DrawingOf(m) != nil {
		t.Error("the shared model holds a drawing")
	}
	got := DrawingOf(drawn)
	if got == nil || len(got.SheetsOf(ComponentEntity("U1"))) != 1 {
		t.Fatalf("DrawingOf(drawn) = %v, want the attached drawing", got)
	}
	if len(drawn.Components()) != 1 {
		t.Error("the wrapper does not answer the wrapped model's components")
	}
	if WithDrawing(m, nil) != m {
		t.Error("a nil drawing wrapped the model")
	}
	if Memo(drawn, "k", func() any { return 1 }) != 1 || Memo(m, "k", func() any { return 2 }) != 2 {
		t.Error("the wrapper shares its memo with the model it wraps")
	}
	rec := NewRecordingModel(drawn)
	if DrawingOf(rec) == nil || rec.Read()[0] != TierDrawing {
		t.Errorf("a recording model read %v, want the drawing tier", rec.Read())
	}
}

// A rule over the drawing tier is not applicable where the run attaches no drawing, since its
// relations then answer no rows and the rule would pass on nothing.
func TestARuleOverTheDrawingNeedsADrawing(t *testing.T) {
	r := &Rule{Name: "on-power-sheet", Reads: []string{"component.sheet"}}
	m := NewModel(&ir.Design{})
	if ok, reason := Available(r, m); ok || reason != NoDrawingReason {
		t.Errorf("Available without a drawing = %v %q, want not applicable", ok, reason)
	}
	if ok, reason := Available(r, WithDrawing(m, sheetsByRef{})); !ok {
		t.Errorf("Available with a drawing = %v %q, want applicable", ok, reason)
	}
}
