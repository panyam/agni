package check

import (
	"context"
	"slices"
	"testing"

	"github.com/panyam/agni/core/classify"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// lostNetsDesign has U1, an IC with an input pin, and two lost parts. Resistor R1 shared net SIG
// with U1's input, and IC U2 shared net BUS with R2. Both nets kept one pin, and the reader says a
// lost pin may have joined each.
func lostNetsDesign() *ir.Design {
	lib := &ir.PartLibrary{Name: "lib"}
	d := &ir.Design{SourceFormat: "kicad-sch", Libraries: []*ir.PartLibrary{lib}}
	pin := func(dir ir.PinDirection) []*ir.Pin {
		return []*ir.Pin{{Name: "1", Designator: "1", Direction: dir}}
	}
	parts := []struct {
		ref  string
		pins []*ir.Pin
	}{
		{"U1", pin(ir.PinDirection_PIN_DIRECTION_INPUT)},
		{"R2", pin(ir.PinDirection_PIN_DIRECTION_PASSIVE)},
		{"R1", nil},
		{"U2", nil},
	}
	for _, p := range parts {
		lib.Parts = append(lib.Parts, &ir.PartType{Name: p.ref + "_T", Pins: p.pins})
		d.Components = append(d.Components, &ir.Component{RefDes: p.ref, Sections: []*ir.ComponentSection{{PartRef: p.ref + "_T", LibraryRef: "lib"}}})
	}
	d.Nets = []*ir.Net{
		{Name: "SIG", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}}},
		{Name: "BUS", Connections: []*ir.Connection{{ComponentRef: "R2", PinRef: "1"}}},
	}
	d.InputDiagnostics = &ir.InputDiagnostics{
		UnresolvedSymbols: []*ir.UnresolvedSymbol{{Symref: "lib:Missing", RefDes: []string{"R1", "U2"}, Prov: &ir.Provenance{SourceFile: "board.kicad_sch"}}},
		Supplied:          []string{"nets_missing_pins"},
		NetsMissingPins:   []string{"SIG", "BUS"},
	}
	classify.Stamp(d)
	return d
}

// twoPinInputNets judges each net with an input pin and two pins or more, as floating-input does,
// and declares sel as its selection.
func twoPinInputNets(sel *LostSelection) *Rule {
	return &Rule{
		Name: "two-pin-inputs", Severity: "warning", Reads: []string{"on_net", "pin.electrical_type"},
		StatesConsideredSet: true, LostSelection: sel,
		Eval: func(_ context.Context, m Model) []Verdict {
			var vs []Verdict
			for _, n := range m.Nets() {
				input := slices.ContainsFunc(n.GetConnections(), func(c *ir.Connection) bool {
					return ConnDir(m, c) == ir.PinDirection_PIN_DIRECTION_INPUT
				})
				if input && len(n.GetConnections()) >= 2 {
					vs = append(vs, Verdict{Subjects: []Entity{{Kind: KindNet, Ref: n.GetName()}}, Outcome: Pass, Witness: &Witness{Statement: "driven"}})
				}
			}
			return vs
		},
	}
}

// TestALostPinsNetComesBackInconclusive is agni issue 1981. SIG kept U1's input but lost R1's pin,
// so it has one pin and the rule stops stating it. A lost pin counts toward the two pins, so SIG
// comes back inconclusive. BUS kept only a resistor. Its lost IC pin could have been an input, so it
// comes back when the selection lets a lost part's class carry the role, and stays out when the
// role must sit on a kept pin. A rule that declares no selection restates nothing.
func TestALostPinsNetComesBackInconclusive(t *testing.T) {
	in := []ir.PinDirection{ir.PinDirection_PIN_DIRECTION_INPUT}
	cases := []struct {
		name string
		sel  *LostSelection
		want map[string]Outcome
	}{
		{"kept roles", &LostSelection{Roles: in, MinPins: 2, KeptRoles: true}, map[string]Outcome{"SIG": Inconclusive}},
		{"any role", &LostSelection{Roles: in, MinPins: 2}, map[string]Outcome{"SIG": Inconclusive, "BUS": Inconclusive}},
		{"no selection", nil, map[string]Outcome{}},
	}
	for _, tc := range cases {
		vs, err := RunVerdicts(context.Background(), NewModel(lostNetsDesign()), []*Rule{twoPinInputNets(tc.sel)})
		if err != nil {
			t.Fatal(err)
		}
		got := outcomesBySubject(vs)
		if len(got) != len(tc.want) {
			t.Errorf("%s: verdicts = %v, want %v", tc.name, got, tc.want)
			continue
		}
		for subj, o := range tc.want {
			if got[subj] != o {
				t.Errorf("%s: %s = %v, want %v", tc.name, subj, got[subj], o)
			}
		}
	}
}
