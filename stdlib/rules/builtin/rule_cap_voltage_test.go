package builtin

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"google.golang.org/protobuf/proto"
)

// capSpec hand-builds a seeded cap with its rated voltage as a machine-comparable
// recommended-operating row (the shape a cap datasheet's ratings table yields).
func capSpec(mpn string, rated float64) *parampb.PartSpec {
	f := func(v float64) *float64 { return &v }
	return &parampb.PartSpec{
		Mpn:          mpn,
		Manufacturer: "Acme",
		Docs: []*parampb.SourceDoc{{
			Id: "ds", Title: "ACME-CAP Rev C", Vendor: "Acme",
		}},
		Parameters: []*parampb.Parameter{{
			Name: "Rated Voltage", Symbol: "VDC",
			LimitKind: parampb.LimitKind_LIMIT_KIND_RECOMMENDED_OPERATING,
			Value:     &parampb.RangeValue{Max: f(rated)},
			Unit:      "V",
			Conditions: []*parampb.Condition{
				{Symbol: "TA", Eq: f(25), Unit: "C", Raw: "TA = 25C"},
			},
			ConditionCoverage: parampb.ConditionCoverage_CONDITION_COVERAGE_COMPLETE,
			Prov: &parampb.ParamProvenance{
				DocRef: "ds", Page: 2, TableOrFigure: "Ratings",
				Method: "hand", Confidence: 1,
			},
		}},
	}
}

// capDesign places one capacitor C1 (pins 1/2 passive) with pin 1 on railNet and
// pin 2 on GND, joined via the MPN attribute.
func capDesign(railNet, mpn string) *ir.Design {
	d := &ir.Design{
		Libraries: []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{
			Name: "C",
			Pins: []*ir.Pin{
				{Name: "~", Designator: "1", Direction: ir.PinDirection_PIN_DIRECTION_PASSIVE},
				{Name: "~", Designator: "2", Direction: ir.PinDirection_PIN_DIRECTION_PASSIVE},
			},
		}}}},
		Components: []*ir.Component{{
			RefDes:     "C1",
			Sections:   []*ir.ComponentSection{{PartRef: "C", LibraryRef: "lib"}},
			Attributes: map[string]string{},
			Prov:       &ir.Provenance{SourceFile: "t"},
		}},
		Nets: []*ir.Net{
			{Name: railNet, Connections: []*ir.Connection{{ComponentRef: "C1", PinRef: "1"}}, Prov: &ir.Provenance{SourceFile: "t"}},
			{Name: "GND", Connections: []*ir.Connection{{ComponentRef: "C1", PinRef: "2"}}, Prov: &ir.Provenance{SourceFile: "t"}},
		},
	}
	if mpn != "" {
		d.Components[0].Mpn = mpn
	}
	return d
}

func runCapRule(t *testing.T, d *ir.Design, set param.ParamSet) []check.Finding {
	t.Helper()
	return check.RunBackground(check.NewModel(d, check.WithParamProvider(set)), []*check.Rule{capVoltage})
}

func TestCapVoltageFires(t *testing.T) {
	set := param.ParamSet{"DEMO-CAP-6V3": capSpec("DEMO-CAP-6V3", 6.3)}
	fs := runCapRule(t, capDesign("+10V", "DEMO-CAP-6V3"), set)
	if len(fs) != 1 {
		t.Fatalf("6.3V-rated cap on a 10V rail: want 1 finding, got %v", fs)
	}
	f := fs[0]
	if f.Subject.Kind != check.KindComponent || check.EntityRef(f.Subject) != "C1" {
		t.Errorf("subject = %s/%s, want component/C1", f.Subject.Kind, f.Subject)
	}
	for _, want := range []string{"DEMO-CAP-6V3", "+10V", "10V", "6.3V", "1.25", "12.5V",
		"ACME-CAP Rev C", "page 2", "Ratings", "confidence 1"} {
		if !strings.Contains(f.Message, want) {
			t.Errorf("message missing %q: %s", want, f.Message)
		}
	}
}

func TestCapVoltagePassesWithMargin(t *testing.T) {
	set := param.ParamSet{"DEMO-CAP-6V3": capSpec("DEMO-CAP-6V3", 6.3)}
	// 3.3 x 1.25 = 4.125 <= 6.3, comfortable.
	if fs := runCapRule(t, capDesign("+3V3", "DEMO-CAP-6V3"), set); len(fs) != 0 {
		t.Errorf("3V3 rail under a 6.3V rating: want silent, got %v", fs)
	}
	// 5 x 1.25 = 6.25 <= 6.3, so the near-miss must still pass (float compare in the FFI).
	if fs := runCapRule(t, capDesign("+5V", "DEMO-CAP-6V3"), set); len(fs) != 0 {
		t.Errorf("5V rail x 1.25 = 6.25 within 6.3 rating: want silent, got %v", fs)
	}
	// Exactly at the derated bound passes (>=, not >): 8 x 1.25 = 10.
	set10 := param.ParamSet{"DEMO-CAP-10V": capSpec("DEMO-CAP-10V", 10)}
	if fs := runCapRule(t, capDesign("+8V", "DEMO-CAP-10V"), set10); len(fs) != 0 {
		t.Errorf("rated exactly rail x derate: want silent, got %v", fs)
	}
}

func TestCapVoltageWorstRailGoverns(t *testing.T) {
	set := param.ParamSet{"DEMO-CAP-6V3": capSpec("DEMO-CAP-6V3", 6.3)}
	d := capDesign("+3V3", "DEMO-CAP-6V3")
	d.Nets[1].Name = "+12V" // pin 2 moves from GND to a hot rail
	fs := runCapRule(t, d, set)
	if len(fs) != 1 || !strings.Contains(fs[0].Message, "+12V") {
		t.Fatalf("the worst connected rail must govern, got %v", fs)
	}
}

func TestCapVoltageNetAttributeBeatsName(t *testing.T) {
	set := param.ParamSet{"DEMO-CAP-6V3": capSpec("DEMO-CAP-6V3", 6.3)}
	d := capDesign("VBOOST", "DEMO-CAP-6V3") // no parseable nominal in the name
	d.Nets[0].Attributes = map[string]string{"max_voltage": "9"}
	fs := runCapRule(t, d, set)
	if len(fs) != 1 || !strings.Contains(fs[0].Message, "VBOOST") {
		t.Fatalf("a declared max_voltage attribute must supply the rail voltage, got %v", fs)
	}
}

func TestCapVoltageSkipsNotFalsePasses(t *testing.T) {
	rated := param.ParamSet{"DEMO-CAP-6V3": capSpec("DEMO-CAP-6V3", 6.3)}
	cases := []struct {
		name string
		d    *ir.Design
		set  param.ParamSet
	}{
		{"no MPN", capDesign("+10V", ""), rated},
		{"unseeded MPN", capDesign("+10V", "OTHER"), rated},
		{"no seeded set", capDesign("+10V", "DEMO-CAP-6V3"), nil},
		{"unknown rail voltage", capDesign("VBOOST", "DEMO-CAP-6V3"), rated},
	}
	for _, tc := range cases {
		if fs := runCapRule(t, tc.d, tc.set); len(fs) != 0 {
			t.Errorf("%s: want skip, got %v", tc.name, fs)
		}
	}

	mut := func(name string, f func(*parampb.PartSpec)) {
		s := capSpec("DEMO-CAP-6V3", 6.3)
		f(s)
		if fs := runCapRule(t, capDesign("+10V", "DEMO-CAP-6V3"), param.ParamSet{"DEMO-CAP-6V3": s}); len(fs) != 0 {
			t.Errorf("%s: want skip, got %v", name, fs)
		}
	}
	mut("no rated-voltage row", func(s *parampb.PartSpec) {
		s.Parameters[0].Symbol, s.Parameters[0].Name = "ESR", "Equivalent Series Resistance"
	})
	mut("under-specified row", func(s *parampb.PartSpec) {
		s.Parameters[0].ConditionCoverage = parampb.ConditionCoverage_CONDITION_COVERAGE_PARTIAL
	})
	mut("text-only condition", func(s *parampb.PartSpec) {
		s.Parameters[0].Conditions = []*parampb.Condition{{Symbol: "TA", Raw: "over operating range"}}
	})
	mut("a unit the parameter layer does not recognize", func(s *parampb.PartSpec) { s.Parameters[0].Unit = "dBm" })

	// A non-capacitor with the same seeded MPN never fires (the class gate).
	d := capDesign("+10V", "DEMO-CAP-6V3")
	d.Components[0].RefDes = "U1"
	d.Nets[0].Connections[0].ComponentRef = "U1"
	d.Nets[1].Connections[0].ComponentRef = "U1"
	if fs := runCapRule(t, d, rated); len(fs) != 0 {
		t.Errorf("non-capacitor component: want skip, got %v", fs)
	}
}

// TestCapVoltageReadsMillivoltRows (agni issue 148): 6300 mV and 6.3 V are ONE rated-voltage row
// written two ways, and a 6.3V cap on a 10V rail is under-rated either way. The millivolt spelling
// used to fail the extractor's unit gate, so the rule compared nothing. The item scored a PASS, and
// the design will destroy that capacitor.
func TestCapVoltageReadsMillivoltRows(t *testing.T) {
	d := capDesign("+10V", "DEMO-CAP-6V3")
	volts := runCapRule(t, d, param.ParamSet{"DEMO-CAP-6V3": capSpec("DEMO-CAP-6V3", 6.3)})
	if len(volts) == 0 {
		t.Fatal("a 6.3V cap on a 10V rail must fire; the fixture no longer exercises the rule")
	}

	milli := capSpec("DEMO-CAP-6V3", 6.3)
	milli.Parameters[0].Unit = "mV"
	*milli.Parameters[0].Value.Max = 6300
	got := runCapRule(t, d, param.ParamSet{"DEMO-CAP-6V3": milli})
	if len(got) != len(volts) {
		t.Fatalf("millivolt spelling produced %d findings, want the %d the volt spelling produces", len(got), len(volts))
	}
	if got[0].Message != volts[0].Message {
		t.Errorf("millivolt spelling reports:\n  %s\nwant the volt spelling's:\n  %s", got[0].Message, volts[0].Message)
	}
}

// The WS3-004 fact-capture bullet is a tested property. The rule's Reads are DERIVED
// from the spec body plus the FFI's declaration, so the param join and the rail
// voltage appear as named relations without hand-maintained metadata.
func TestCapVoltageDerivedReads(t *testing.T) {
	for _, want := range []string{"param.cap_rated_voltage", "net.max_voltage", "component.mpn", "component.class"} {
		if !slices.Contains(capVoltage.Reads, want) {
			t.Errorf("derived Reads missing %q: %v", want, capVoltage.Reads)
		}
	}
	if !slices.Contains(capVoltage.Primitives, "param-join") {
		t.Errorf("derived Primitives missing param-join: %v", capVoltage.Primitives)
	}
	if ok, reason := check.Available(capVoltage, nil); ok || !strings.Contains(reason, "datasheet parameter set") {
		t.Errorf("cap-voltage must gate on the params layer at catalog level, got %v %q", ok, reason)
	}
}

// capVerdicts runs the rule as a mapper and keys its verdicts by component.
func capVerdicts(t *testing.T, d *ir.Design, set param.ParamSet) map[string]check.Verdict {
	t.Helper()
	out := map[string]check.Verdict{}
	for _, v := range capVoltage.Eval(context.Background(), check.NewModel(d, check.WithParamProvider(set))) {
		out[check.EntityRef(v.Subjects[0])] = v
	}
	return out
}

// partlySeeded is capDesign with a second capacitor C2 beside C1 on the same rail. Only mpnC1 is
// meant to be seeded, so one design carries both a checked part and a gap.
func partlySeeded(rail string) *ir.Design {
	d := capDesign(rail, "DEMO-CAP-6V3")
	c2 := proto.Clone(d.Components[0]).(*ir.Component)
	c2.RefDes, c2.Mpn = "C2", "UNSEEDED-CAP"
	d.Components = append(d.Components, c2)
	d.Nets[0].Connections = append(d.Nets[0].Connections, &ir.Connection{ComponentRef: "C2", PinRef: "1"})
	d.Nets[1].Connections = append(d.Nets[1].Connections, &ir.Connection{ComponentRef: "C2", PinRef: "2"})
	return d
}

// TestCapVoltageStatesConsideredSet (agni issue 716) checks that every capacitor gets a verdict, and
// that a capacitor nobody seeded reads NotConsidered rather than a Pass nobody checked.
func TestCapVoltageStatesConsideredSet(t *testing.T) {
	if !capVoltage.StatesConsideredSet {
		t.Fatal("cap-voltage must state a considered set")
	}
	set := param.ParamSet{"DEMO-CAP-6V3": capSpec("DEMO-CAP-6V3", 6.3)}
	vs := capVerdicts(t, partlySeeded("+3V3"), set)
	if len(vs) != 2 {
		t.Fatalf("want one verdict per capacitor, got %d: %+v", len(vs), vs)
	}
	c1 := vs["C1"]
	if c1.Outcome != check.Pass || c1.Witness == nil {
		t.Fatalf("C1 is seeded and within rating: want pass with a witness, got %+v", c1)
	}
	for _, want := range []string{"6.3V", "4.125V", "+3V3", "ACME-CAP Rev C"} {
		if !strings.Contains(c1.Witness.Statement, want) {
			t.Errorf("C1's pass must quote what it compared, missing %q: %s", want, c1.Witness.Statement)
		}
	}
	c2 := vs["C2"]
	if c2.Outcome != check.NotConsidered || c2.Reason == "" || c2.Finding != nil {
		t.Errorf("C2 has no seeded datasheet: want not-considered with a reason, got %+v", c2)
	}

	// The red check. Seeding C2's datasheet moves it out of NotConsidered, to Pass with a 6.3V
	// rating and to Fail with a 3.3V one.
	set["UNSEEDED-CAP"] = capSpec("UNSEEDED-CAP", 6.3)
	if got := capVerdicts(t, partlySeeded("+3V3"), set)["C2"].Outcome; got != check.Pass {
		t.Errorf("seeding C2 within its rating: want pass, got %s", got)
	}
	set["UNSEEDED-CAP"] = capSpec("UNSEEDED-CAP", 3.3)
	if got := capVerdicts(t, partlySeeded("+3V3"), set)["C2"].Outcome; got != check.Fail {
		t.Errorf("seeding C2 under its rating: want fail, got %s", got)
	}
}

// TestCapVoltageNoDataOutcomes pins which gap reads as which outcome. A missing document or row is a
// corpus gap, NotConsidered. A rail with no stated voltage reached the comparison, NoLimit.
func TestCapVoltageNoDataOutcomes(t *testing.T) {
	rated := param.ParamSet{"DEMO-CAP-6V3": capSpec("DEMO-CAP-6V3", 6.3)}
	noRow := capSpec("DEMO-CAP-6V3", 6.3)
	noRow.Parameters[0].Symbol, noRow.Parameters[0].Name = "ESR", "Equivalent Series Resistance"
	for _, tc := range []struct {
		name string
		d    *ir.Design
		set  param.ParamSet
		want check.Outcome
	}{
		{"unseeded MPN", capDesign("+10V", "OTHER"), rated, check.NotConsidered},
		{"no rated-voltage row", capDesign("+10V", "DEMO-CAP-6V3"), param.ParamSet{"DEMO-CAP-6V3": noRow}, check.NotConsidered},
		{"unknown rail voltage", capDesign("VBOOST", "DEMO-CAP-6V3"), rated, check.NoLimit},
	} {
		v := capVerdicts(t, tc.d, tc.set)["C1"]
		if v.Outcome != tc.want || v.Reason == "" {
			t.Errorf("%s: want %s with a reason, got %+v", tc.name, tc.want, v)
		}
	}
}
