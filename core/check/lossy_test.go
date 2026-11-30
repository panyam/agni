package check

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/core/classify"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// lossyDesign has R1 and C2 lost to an unresolved symbol, so neither has a pin. R2 and C1 kept
// theirs. dnp says whether the reader declares the dnp capability.
func lossyDesign(lost []string, dnp bool) *ir.Design {
	lib := &ir.PartLibrary{Name: "lib"}
	d := &ir.Design{SourceFormat: "kicad-sch", Libraries: []*ir.PartLibrary{lib}}
	for _, ref := range []string{"R1", "R2", "C1", "C2", "U1"} {
		pt := &ir.PartType{Name: ref + "_T"}
		if !slices.Contains(lost, ref) {
			pt.Pins = []*ir.Pin{{Name: "1", Designator: "1"}, {Name: "2", Designator: "2"}}
		}
		lib.Parts = append(lib.Parts, pt)
		d.Components = append(d.Components, &ir.Component{RefDes: ref, Sections: []*ir.ComponentSection{{PartRef: ref + "_T", LibraryRef: "lib"}}})
	}
	conn := func(ref, pin string) *ir.Connection { return &ir.Connection{ComponentRef: ref, PinRef: pin} }
	d.Nets = []*ir.Net{{Name: "A", Connections: nil}}
	for _, ref := range []string{"R1", "R2", "C1", "C2", "U1"} {
		if !slices.Contains(lost, ref) {
			d.Nets[0].Connections = append(d.Nets[0].Connections, conn(ref, "1"))
		}
	}
	d.InputDiagnostics = &ir.InputDiagnostics{
		UnresolvedSymbols: []*ir.UnresolvedSymbol{{Symref: "lib:Missing", RefDes: lost, Prov: &ir.Provenance{SourceFile: "board.kicad_sch"}}},
		Supplied:          []string{"nets_missing_pins"},
		NetsMissingPins:   []string{"Z"},
	}
	if dnp {
		d.InputDiagnostics.Supplied = append(d.InputDiagnostics.Supplied, "dnp")
	}
	classify.Stamp(d)
	return d
}

// pinnedResistors judges each resistor with a pin on a net, the way decoupling-present selects ICs
// by their power pins, so a resistor that lost its pins drops out of what it sees.
func pinnedResistors() *Rule {
	return &Rule{
		Name: "pinned-resistors", Severity: "warning", Reads: []string{"on_net", "component.class"},
		StatesConsideredSet: true, SubjectShape: []string{KindComponent},
		Eval: func(_ context.Context, m Model) []Verdict {
			var vs []Verdict
			for _, n := range m.Nets() {
				for _, c := range n.GetConnections() {
					if m.ComponentClass(c.GetComponentRef()) == ClassResistor {
						vs = append(vs, Verdict{Subjects: []Entity{ComponentEntity(c.GetComponentRef())}, Outcome: Pass, Witness: &Witness{Statement: "fine"}})
					}
				}
			}
			return vs
		},
	}
}

// TestALostPartComesBackInconclusive is agni issue 1944. R1 lost its pins, so the rule never sees it,
// and its verdict would vanish. It comes back inconclusive. C2 lost its pins too, but the rule left
// C1 out though C1 kept its pins, so the rule does not judge capacitors and C2 stays out.
func TestALostPartComesBackInconclusive(t *testing.T) {
	vs, err := RunVerdicts(context.Background(), NewModel(lossyDesign([]string{"R1", "C2"}, true)), []*Rule{pinnedResistors()})
	if err != nil {
		t.Fatal(err)
	}
	got := outcomesBySubject(vs)
	if len(got) != 2 {
		t.Fatalf("verdicts = %v, want R2 and R1 only", got)
	}
	if got["R2"] != Pass || got["R1"] != Inconclusive {
		t.Fatalf("verdicts = %v, want R2 pass and R1 inconclusive", got)
	}

	// With every resistor lost, nothing shows whether the rule judges resistors, so the lost ones
	// come back, and the lost capacitor still stays out because C1 kept its pins.
	vs, err = RunVerdicts(context.Background(), NewModel(lossyDesign([]string{"R1", "R2", "C2"}, true)), []*Rule{pinnedResistors()})
	if err != nil {
		t.Fatal(err)
	}
	got = outcomesBySubject(vs)
	if len(got) != 2 || got["R1"] != Inconclusive || got["R2"] != Inconclusive {
		t.Fatalf("verdicts = %v, want R1 and R2 inconclusive and nothing else", got)
	}
}

// TestAPinNamedNetSaysItsNameMayChange is agni issue 1944. A net named after a pin, which a lost pin
// may have joined, says in its gated verdict that the name may change.
func TestAPinNamedNetSaysItsNameMayChange(t *testing.T) {
	d := lossyDesign([]string{"R1"}, true)
	d.Nets = append(d.Nets, &ir.Net{Name: "Net-(U1-Pad2)", Attributes: map[string]string{"name_from_pin": "true"}, Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "2"}}})
	d.InputDiagnostics.NetsMissingPins = []string{"Net-(U1-Pad2)"}
	r := &Rule{
		Name: "net-rule", Severity: "warning", Reads: []string{"on_net"}, StatesConsideredSet: true,
		Eval: func(context.Context, Model) []Verdict {
			return []Verdict{{Subjects: []Entity{NetNameEntity("Net-(U1-Pad2)")}, Outcome: Pass, Witness: &Witness{Statement: "fine"}}}
		},
	}
	vs, err := RunVerdicts(context.Background(), NewModel(d), []*Rule{r})
	if err != nil {
		t.Fatal(err)
	}
	if len(vs) != 1 || vs[0].Outcome != Inconclusive {
		t.Fatalf("verdicts = %+v, want one inconclusive", vs)
	}
	var said bool
	for _, term := range vs[0].Witness.Terms {
		said = said || (term.Label == "net name" && strings.Contains(term.Value, "may change"))
	}
	if !said {
		t.Errorf("witness terms = %+v, want one saying the net name may change", vs[0].Witness.Terms)
	}
}

// creditRule passes U1 and names C1 as the part its credit rests on, the way decoupling-present
// credits a capacitor.
func creditRule() *Rule {
	return &Rule{
		Name: "credit-rule", Severity: "warning", Reads: []string{"on_net", "component.dnp"}, StatesConsideredSet: true,
		Eval: func(context.Context, Model) []Verdict {
			return []Verdict{{Subjects: []Entity{ComponentEntity("U1")}, Outcome: Pass, Witness: &Witness{Statement: "decoupled"}, Context: []ContextSubject{Ctx(ComponentEntity("C1"), "decoupling")}}}
		},
	}
}

func fittedTerm(v Verdict) string {
	for _, term := range v.Witness.Terms {
		if term.Label == assumedFittedLabel {
			return term.Value
		}
	}
	return ""
}

// TestACreditPassNotesAnAssumedFit is agni issue 1944. On a read with no dnp capability, a pass that
// credits C1 says it assumes C1 is fitted. The outcome stays a pass. With the capability, or on a
// rule that does not read component.dnp, there is no note.
func TestACreditPassNotesAnAssumedFit(t *testing.T) {
	for _, tc := range []struct {
		name  string
		dnp   bool
		reads bool
		want  bool
	}{
		{"no dnp flag", false, true, true},
		{"reader supplies dnp", true, true, false},
		{"rule does not read dnp", false, false, false},
	} {
		r := creditRule()
		if !tc.reads {
			r.Reads = []string{"on_net"}
		}
		vs, err := RunVerdicts(context.Background(), NewModel(lossyDesign(nil, tc.dnp)), []*Rule{r})
		if err != nil {
			t.Fatal(err)
		}
		if len(vs) != 1 || vs[0].Outcome != Pass {
			t.Fatalf("%s: verdicts = %+v, want one pass", tc.name, vs)
		}
		note := fittedTerm(vs[0])
		if got := note != ""; got != tc.want {
			t.Errorf("%s: fitted note = %q, want a note %v", tc.name, note, tc.want)
		}
		if tc.want && !strings.Contains(note, "C1") {
			t.Errorf("%s: note %q does not name C1", tc.name, note)
		}
	}
}
