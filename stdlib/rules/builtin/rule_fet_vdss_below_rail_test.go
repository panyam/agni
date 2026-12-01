package builtin

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// fetSpec hand-builds a MOSFET spec with a drain-source breakdown row. A real FET datasheet prints
// that row as an absolute maximum, unlike a regulator's output.
func fetSpec(mpn string, vdss float64) *parampb.PartSpec {
	f := func(v float64) *float64 { return &v }
	return &parampb.PartSpec{
		Mpn: mpn, Manufacturer: "Acme",
		Docs: []*parampb.SourceDoc{{Id: "ds", Title: "ACME-FET Rev D", Vendor: "Acme"}},
		Parameters: []*parampb.Parameter{{
			Name: "Drain-Source Voltage", Symbol: "VDSS",
			LimitKind:         parampb.LimitKind_LIMIT_KIND_ABSOLUTE_MAX,
			Value:             &parampb.RangeValue{Max: f(vdss)},
			Unit:              "V",
			Conditions:        []*parampb.Condition{{Symbol: "TA", Eq: f(25), Unit: "C", Raw: "TA = 25C"}},
			ConditionCoverage: parampb.ConditionCoverage_CONDITION_COVERAGE_COMPLETE,
			Prov: &parampb.ParamProvenance{
				DocRef: "ds", Page: 1, TableOrFigure: "Absolute Maximum Ratings",
				Method: "hand", Confidence: 1,
			},
		}},
	}
}

// fetDesign puts Q1 (a FET) on the named rail. When regRef is non-empty a regulator of that ref-des
// also sits on the rail, so the rail's voltage has DATASHEET evidence rather than only its name.
func fetDesign(railName, regRef string) *ir.Design {
	d := &ir.Design{
		Components: []*ir.Component{{
			RefDes: "Q1", Mpn: "ACME-FET",
			Prov: &ir.Provenance{SourceFile: "t"},
		}},
		Nets: []*ir.Net{{
			Name: railName, Prov: &ir.Provenance{SourceFile: "t"},
			Connections: []*ir.Connection{{ComponentRef: "Q1", PinRef: "1"}},
		}},
	}
	if regRef != "" {
		d.Components = append(d.Components, &ir.Component{
			RefDes: regRef, Mpn: "ACME-REG",
			Prov: &ir.Provenance{SourceFile: "t"},
		})
		d.Nets[0].Connections = append(d.Nets[0].Connections,
			&ir.Connection{ComponentRef: regRef, PinRef: "1"})
	}
	return d
}

// TestFetVdssBelowRailFromNetName covers the name-derived path. A 50V FET on a +60V rail is over its
// breakdown. With no driving part on the rail, the net name is the only evidence. So the finding has
// exactly ONE citation, the FET's, because a naming convention is not a document.
func TestFetVdssBelowRailFromNetName(t *testing.T) {
	m := check.NewModel(fetDesign("+60V", ""), check.WithParamProvider(param.ParamSet{"ACME-FET": fetSpec("ACME-FET", 50)}))
	fs := fetVdssBelowRail.Findings(context.Background(), m)
	if len(fs) != 1 {
		t.Fatalf("want 1 finding (50V FET on a 60V rail), got %d: %+v", len(fs), fs)
	}
	f := fs[0]
	if check.EntityRef(f.Subject) != "Q1" {
		t.Errorf("subject = %q, want Q1", f.Subject)
	}
	if !strings.Contains(f.Message, "from the net name") {
		t.Errorf("message must say the rail voltage came from the name: %s", f.Message)
	}
	if len(f.DatasheetProv) != 1 {
		t.Errorf("a name-derived rail earns no citation: want 1, got %d", len(f.DatasheetProv))
	}
}

// TestFetVdssBelowRailFromDatasheet puts a regulator on the rail, and the regulator declares its
// output. The voltage is then a VENDOR value. So it gets a second citation, and the message names
// the part it came from. This is the WS3-028 evidence upgrade applied to a second rule.
func TestFetVdssBelowRailFromDatasheet(t *testing.T) {
	m := check.NewModel(fetDesign("VBUS", "U1"), check.WithParamProvider(param.ParamSet{
		"ACME-FET": fetSpec("ACME-FET", 50),
		"ACME-REG": regSpec("ACME-REG", 60, "hand", 1),
	}))
	fs := fetVdssBelowRail.Findings(context.Background(), m)
	if len(fs) != 1 {
		t.Fatalf("want 1 finding, got %d: %+v", len(fs), fs)
	}
	f := fs[0]
	if !strings.Contains(f.Message, "U1 datasheet output") {
		t.Errorf("message must name the part the rail voltage came from: %s", f.Message)
	}
	// Two citations, the FET's breakdown and the regulator's output. VBUS is a rail by name but has
	// no voltage TOKEN, so this finding exists ONLY because of the datasheet path.
	if len(f.DatasheetProv) != 2 {
		t.Fatalf("want 2 citations (FET and the driving regulator), got %d: %+v", len(f.DatasheetProv), f.DatasheetProv)
	}
	if f.DatasheetProv[0].Doc != "ACME-FET Rev D" || f.DatasheetProv[1].Doc != "ACME-REG Rev A" {
		t.Errorf("citations = %+v, want the FET's doc then the regulator's", f.DatasheetProv)
	}
}

// TestFetVdssWithinRating checks that a 50V FET on a 12V rail is silent. Guards the comparison
// direction, which a sign error would invert while every other assertion still passed.
func TestFetVdssWithinRating(t *testing.T) {
	m := check.NewModel(fetDesign("+12V", ""), check.WithParamProvider(param.ParamSet{"ACME-FET": fetSpec("ACME-FET", 50)}))
	if fs := fetVdssBelowRail.Findings(context.Background(), m); len(fs) != 0 {
		t.Errorf("50V FET on a 12V rail must be silent, got %+v", fs)
	}
}

// TestFetVdssUnknownRailVoltage covers a rail whose name has no voltage token, and no seeded part
// drives it. The rail yields no number, so the rule skips. Silence here is "I could not tell", and
// the rule must not invent a voltage to compare against.
//
// The test uses VBUS. The naming lexicon reads VBUS as a rail, and the name has no voltage token. An
// earlier draft used VSYS, which the lexicon does not read as a rail at all. That test passed because
// the rule skipped one step earlier, so it proved nothing about the unknown-voltage path.
func TestFetVdssUnknownRailVoltage(t *testing.T) {
	m := check.NewModel(fetDesign("VBUS", ""), check.WithParamProvider(param.ParamSet{"ACME-FET": fetSpec("ACME-FET", 50)}))
	if fs := fetVdssBelowRail.Findings(context.Background(), m); len(fs) != 0 {
		t.Errorf("unknown rail voltage must yield no finding, got %+v", fs)
	}
}

// TestFetVdssSilentWithoutParams covers a run with no params. The params tier is a per-run
// injection, so an unseeded design has nothing to compare. Available gates the rule to
// not-applicable rather than letting it read clean.
func TestFetVdssSilentWithoutParams(t *testing.T) {
	m := check.NewModel(fetDesign("+60V", ""))
	if fs := fetVdssBelowRail.Findings(context.Background(), m); len(fs) != 0 {
		t.Errorf("want no findings with no seeded params, got %+v", fs)
	}
	if ok, reason := check.Available(fetVdssBelowRail, m); ok || reason == "" {
		t.Errorf("Available = (%v, %q), want not-applicable with a reason", ok, reason)
	}
}

// TestFetVdssIgnoresGround covers ground. Ground is a rail by the engine's definition, but it has no
// voltage to compare, so the rule excludes it explicitly. Without the guard a FET's ground connection
// would reach the name-derived path and be judged against whatever that returned.
func TestFetVdssIgnoresGround(t *testing.T) {
	d := fetDesign("+60V", "")
	d.Nets = append(d.Nets, &ir.Net{
		Name: "GND", Prov: &ir.Provenance{SourceFile: "t"},
		Connections: []*ir.Connection{{ComponentRef: "Q1", PinRef: "2"}},
	})
	m := check.NewModel(d, check.WithParamProvider(param.ParamSet{"ACME-FET": fetSpec("ACME-FET", 50)}))
	fs := fetVdssBelowRail.Findings(context.Background(), m)
	if len(fs) != 1 {
		t.Fatalf("want exactly 1 finding (the +60V rail, not GND), got %d: %+v", len(fs), fs)
	}
	if strings.Contains(fs[0].Message, "GND") {
		t.Errorf("ground must not be compared: %s", fs[0].Message)
	}
}

// A rule's considered set must not include subjects the rule is not ABOUT, and this rule got it wrong
// first. Scoped on nothing, it claimed every part touching a rail. On the tutorial board that was 17
// verdicts about capacitors, diodes and a connector, on a design with no transistor.
//
// Suppose the rule reports a capacitor as a part it could not judge for drain-source breakdown. That
// is a coverage claim in the WRONG DIRECTION. A pass would say the rule checked something it did not.
// A not-considered says the rule tried and failed, and it never tried. Both are false. The second is
// easy to ship, because it reads as caution.
func TestFetVdssClaimsOnlySwitchingParts(t *testing.T) {
	rail := func(conns ...*ir.Connection) *ir.Design {
		return &ir.Design{
			Components: []*ir.Component{
				{RefDes: "C1", Prov: &ir.Provenance{SourceFile: "t"}},
				{RefDes: "Q1", Prov: &ir.Provenance{SourceFile: "t"}},
			},
			Nets: []*ir.Net{{Name: "+12V", Prov: &ir.Provenance{SourceFile: "t"}, Connections: conns}},
		}
	}
	d := rail(&ir.Connection{ComponentRef: "C1", PinRef: "1"}, &ir.Connection{ComponentRef: "Q1", PinRef: "1"})
	vs := fetVdssBelowRail.Eval(context.Background(), check.NewModel(d))

	for _, v := range vs {
		if v.Subjects[0].Ref == "C1" {
			t.Errorf("C1 is a capacitor and no datasheet calls it a switch; it is not a subject of a "+
				"drain-source breakdown rule, yet the rule reports %q about it", v.Outcome)
		}
	}
	// And the scope is not over-narrowed. A part the design DOES class as a transistor is still a
	// subject with no datasheet. "There is a FET on this rail and nothing states what it can stand"
	// is the coverage gap worth reporting.
	var sawQ1 bool
	for _, v := range vs {
		if v.Subjects[0].Ref == "Q1" {
			sawQ1 = true
			if v.Outcome != check.NotConsidered {
				t.Errorf("Q1 has no seeded datasheet, so the rule cannot judge it; got %q", v.Outcome)
			}
		}
	}
	if !sawQ1 {
		t.Error("an unseeded transistor on a rail must still be a subject, or the scope fix went too far")
	}
}

// fetPinnedDesign places Q1, a FET whose pins are named, with its gate, source and drain on the given
// nets. A pin named "1", "2" or "3" resolves no terminal role.
func fetPinnedDesign(names [3]string, nets [3]string) *ir.Design {
	part := &ir.PartType{Name: "FET"}
	d := &ir.Design{
		Libraries: []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{part}}},
		Components: []*ir.Component{{
			RefDes: "Q1", Mpn: "ACME-FET",
			Sections: []*ir.ComponentSection{{PartRef: "FET", LibraryRef: "lib"}},
			Prov:     &ir.Provenance{SourceFile: "t"},
		}},
	}
	for i := range names {
		des := string(rune('1' + i))
		part.Pins = append(part.Pins, &ir.Pin{Name: names[i], Designator: des})
		d.Nets = append(d.Nets, &ir.Net{Name: nets[i], Prov: &ir.Provenance{SourceFile: "t"},
			Connections: []*ir.Connection{{ComponentRef: "Q1", PinRef: des}}})
	}
	return d
}

// VDSS bounds the drain-source pair, so a rail on the gate alone is no subject of this rule, and a
// rail on the drain still is (agni issue 1960).
func TestFetVdssComparesTheDrainAndSourceRailsOnly(t *testing.T) {
	d := fetPinnedDesign([3]string{"G", "S", "D"}, [3]string{"+60V", "GND", "+12V"})
	m := check.NewModel(d, check.WithParamProvider(param.ParamSet{"ACME-FET": fetSpec("ACME-FET", 50)}))
	vs := fetVdssVerdicts(context.Background(), m)
	if len(vs) != 1 {
		t.Fatalf("want 1 verdict (the drain rail), got %d: %+v", len(vs), vs)
	}
	if got := check.EntityRef(vs[0].Subjects[1]); got != "+12V" {
		t.Errorf("subject rail = %q, want +12V", got)
	}
	if vs[0].Outcome != check.Pass {
		t.Errorf("a 50V FET draining a 12V rail = %v, want pass", vs[0].Outcome)
	}
}

// A FET whose pins resolve no drain or source is compared against every rail it touches, as before,
// and the witness says why (agni issue 1960).
func TestFetVdssComparesEveryRailWhenNoTerminalResolves(t *testing.T) {
	d := fetPinnedDesign([3]string{"1", "2", "3"}, [3]string{"+60V", "GND", "+12V"})
	m := check.NewModel(d, check.WithParamProvider(param.ParamSet{"ACME-FET": fetSpec("ACME-FET", 50)}))
	vs := fetVdssVerdicts(context.Background(), m)
	if len(vs) != 2 {
		t.Fatalf("want 2 verdicts (both rails), got %d: %+v", len(vs), vs)
	}
	for _, v := range vs {
		if v.Witness == nil {
			t.Fatalf("%s: no witness", check.EntityRef(v.Subjects[1]))
		}
		found := false
		for _, term := range v.Witness.Terms {
			found = found || term.Label == "terminals"
		}
		if !found {
			t.Errorf("%s: the witness must say no terminal resolved", check.EntityRef(v.Subjects[1]))
		}
	}
}
