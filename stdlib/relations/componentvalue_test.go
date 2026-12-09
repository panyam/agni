package relations

import (
	"testing"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// component.value gives a part's value as a number in its SI base unit, so a project rule can sum
// capacitance on a rail (agni issue 1713). A value with no unit is left out.
func TestComponentValueIsANumberInItsBaseUnit(t *testing.T) {
	d := &ir.Design{
		Components: []*ir.Component{
			{RefDes: "C1", Value: &ir.Quantity{Input: "22uF", Value: num(22e-6), Unit: "F"}},
			{RefDes: "R1", Value: &ir.Quantity{Input: "4k7", Value: num(4700), Unit: check.UnitOhm}},
			{RefDes: "U1", Value: &ir.Quantity{Input: "12", Value: num(12)}},
			{RefDes: "U2", Value: &ir.Quantity{Input: "MCU"}},
		},
		Nets: []*ir.Net{{Name: "N", Connections: []*ir.Connection{{ComponentRef: "C1", PinRef: "1"}, {ComponentRef: "R1", PinRef: "1"}, {ComponentRef: "U1", PinRef: "1"}}}},
	}
	got := map[string]valueRow{}
	for _, r := range mustFacts(check.NewModel(d)) {
		if r.Relation == RelComponentValue {
			got[r.Subject] = valueRow{*r.Num, r.BaseUnit}
		}
	}
	if c := got["C1"]; c.unit != "F" || c.num < 2.19e-5 || c.num > 2.21e-5 {
		t.Errorf("C1 = %+v, want 2.2e-05 F", c)
	}
	if r := got["R1"]; r.unit != check.UnitOhm || r.num != 4700 {
		t.Errorf("R1 = %+v, want 4700 Ω", r)
	}
	if len(got) != 2 {
		t.Errorf("rows = %+v, want C1 and R1 only, since U1 has no unit and U2 no number", got)
	}
}

func num(f float64) *float64 { return &f }

type valueRow struct {
	num  float64
	unit string
}
