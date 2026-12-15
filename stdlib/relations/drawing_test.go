package relations

import (
	"context"
	"slices"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/facts"
)

// unitSheets draws C1's pin 1 on /A and pin 2 on /B, so C1 is on both, and a net on its pin's sheet.
type unitSheets struct{}

func (unitSheets) SheetsOf(e check.Entity) []string {
	switch {
	case e.Kind == check.KindComponent && e.Ref == "C1":
		return []string{"/A", "/B"}
	case e.Kind == check.KindPin && e.Pin == "1":
		return []string{"/A"}
	case e.Kind == check.KindPin && e.Pin == "2":
		return []string{"/B"}
	case e.Kind == check.KindNet && e.Ref == "GND":
		return []string{"/A", "/B"}
	case e.Kind == check.KindNet:
		return []string{"/A"}
	}
	return nil
}

func drawingRows(t *testing.T, m check.Model) []string {
	t.Helper()
	rows, err := ModelTier(context.Background(), m, facts.KindDrawing)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, r := range rows {
		out = append(out, r.Relation+"("+r.Subject+","+r.Object+","+r.Value+")")
	}
	return out
}

// The drawing tier asks the model's drawing about every component, net and pin, once each (agni
// issue 2591).
func TestTheDrawingTierAsksTheDrawing(t *testing.T) {
	m := check.NewModel(capDesign("+10V", ""))
	if got := drawingRows(t, m); len(got) != 0 {
		t.Errorf("a model with no drawing projects %v, want no rows", got)
	}
	got := drawingRows(t, check.WithDrawing(m, unitSheets{}))
	want := []string{
		"component.sheet(C1,,/A)", "component.sheet(C1,,/B)",
		"net.sheet(+10V,,/A)", "net.sheet(GND,,/A)", "net.sheet(GND,,/B)",
		"pin.sheet(C1,1,/A)", "pin.sheet(C1,2,/B)",
	}
	if !slices.Equal(got, want) {
		t.Errorf("drawing rows = %v, want %v", got, want)
	}
}
