package builtin

import (
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	"github.com/panyam/agni/core/param"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// ldoSpec hand-builds a seeded spec for the fake part, abs-max VDD with a structured TA
// condition (machine-comparable by docsite/content/architecture/datasheet-layer.md rules).
func ldoSpec(mpn string, absMax float64) *parampb.PartSpec {
	f := func(v float64) *float64 { return &v }
	return &parampb.PartSpec{
		Mpn:          mpn,
		Manufacturer: "Acme",
		Docs: []*parampb.SourceDoc{{
			Id: "ds", Title: "ACME-33 Rev B", Vendor: "Acme",
		}},
		Parameters: []*parampb.Parameter{{
			Name: "Supply voltage", Symbol: "VDD",
			LimitKind: parampb.LimitKind_LIMIT_KIND_ABSOLUTE_MAX,
			Value:     &parampb.RangeValue{Max: f(absMax)},
			Unit:      "V",
			Conditions: []*parampb.Condition{
				{Symbol: "TA", Eq: f(25), Unit: "C", Raw: "TA = 25C"},
			},
			ConditionCoverage: parampb.ConditionCoverage_CONDITION_COVERAGE_COMPLETE,
			Prov: &parampb.ParamProvenance{
				DocRef: "ds", Page: 4, TableOrFigure: "Absolute Maximum Ratings",
				Method: "hand", Confidence: 1,
			},
		}},
	}
}

// supplyDesign builds a one-part design, U1 (part LDO, pin 1 = VDD power_in) with its
// VDD pin on the given net, joined to a spec via the given identity channel. It is the
// builtin-package copy of the fixture (the check package keeps its own for the Available gate).
func supplyDesign(netName string, viaBomLine bool, mpn string) *ir.Design {
	d := &ir.Design{
		Libraries: []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{
			Name: "LDO",
			Pins: []*ir.Pin{{Name: "VDD", Designator: "1", Direction: ir.PinDirection_PIN_DIRECTION_POWER_IN}},
		}}}},
		Components: []*ir.Component{{
			RefDes:     "U1",
			Sections:   []*ir.ComponentSection{{PartRef: "LDO", LibraryRef: "lib"}},
			Attributes: map[string]string{},
			Prov:       &ir.Provenance{SourceFile: "t"},
		}},
		Nets: []*ir.Net{{
			Name:        netName,
			Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}},
			Prov:        &ir.Provenance{SourceFile: "t"},
		}},
	}
	if mpn != "" {
		if viaBomLine {
			d.Bom = []*ir.BomLine{{RefDes: []string{"U1"}, Mpn: mpn, Manufacturer: "Acme"}}
		} else {
			d.Components[0].Mpn = mpn
		}
	}
	return d
}

func runSupplyRule(t *testing.T, d *ir.Design, set param.ParamSet) []check.Finding {
	t.Helper()
	m := check.NewModel(d, check.WithParamProvider(set))
	return check.RunBackground(m, []*check.Rule{supplyExceedsAbsMax})
}

func TestSupplyExceedsAbsMax(t *testing.T) {
	set := param.ParamSet{"ACME-33": ldoSpec("ACME-33", 4.6)}

	fires := runSupplyRule(t, supplyDesign("+5V", false, "ACME-33"), set)
	if len(fires) != 1 {
		t.Fatalf("5V rail into 4.6V abs-max part: want 1 finding, got %d: %v", len(fires), fires)
	}
	f := fires[0]
	if f.Subject.Kind != check.KindComponent || check.EntityRef(f.Subject) != "U1" {
		t.Errorf("finding subject = %s/%s, want component/U1", f.Subject.Kind, f.Subject)
	}
	for _, want := range []string{"+5V", "4.6", "ACME-33 Rev B", "page 4", "Absolute Maximum Ratings", "confidence 1"} {
		if !strings.Contains(f.Message, want) {
			t.Errorf("finding message missing %q: %s", want, f.Message)
		}
	}
	// The same Citation also travels structured, so a renderer need not parse the message (WS10-012).
	if len(f.DatasheetProv) != 1 {
		t.Fatalf("supply-exceeds-abs-max is a single-part rule: want exactly 1 citation, got %d", len(f.DatasheetProv))
	} else if dp := f.DatasheetProv[0]; dp.Doc != "ACME-33 Rev B" || dp.DocRef != "ds" || dp.Page != 4 ||
		dp.Section != "Absolute Maximum Ratings" || dp.Method != "hand" || dp.Confidence != 1 {
		t.Errorf("DatasheetProv not populated from the spec: %+v", dp)
	}

	if fs := runSupplyRule(t, supplyDesign("+3V3", false, "ACME-33"), set); len(fs) != 0 {
		t.Errorf("3.3V rail within abs-max: want silent, got %v", fs)
	}
}

func TestSupplyJoinIdentityChannels(t *testing.T) {
	set := param.ParamSet{"ACME-33": ldoSpec("ACME-33", 4.6)}
	if fs := runSupplyRule(t, supplyDesign("+5V", true, "ACME-33"), set); len(fs) != 1 {
		t.Errorf("BomLine identity channel: want 1 finding, got %v", fs)
	}
	if fs := runSupplyRule(t, supplyDesign("+5V", false, "acme-33"), set); len(fs) != 1 {
		t.Errorf("attribute identity is case-insensitive on mpn: want 1 finding, got %v", fs)
	}
}

func TestSupplySkipsNotFalsePasses(t *testing.T) {
	set := param.ParamSet{"ACME-33": ldoSpec("ACME-33", 4.6)}

	if fs := runSupplyRule(t, supplyDesign("+5V", false, ""), set); len(fs) != 0 {
		t.Errorf("component with no MPN: skip, got %v", fs)
	}
	if fs := runSupplyRule(t, supplyDesign("+5V", false, "OTHER-1"), set); len(fs) != 0 {
		t.Errorf("unseeded MPN: skip, got %v", fs)
	}
	if fs := runSupplyRule(t, supplyDesign("+5V", false, "ACME-33"), nil); len(fs) != 0 {
		t.Errorf("no seeded set at all: silent by construction, got %v", fs)
	}

	underspec := ldoSpec("ACME-33", 4.6)
	underspec.Parameters[0].ConditionCoverage = parampb.ConditionCoverage_CONDITION_COVERAGE_PARTIAL
	if fs := runSupplyRule(t, supplyDesign("+5V", false, "ACME-33"), param.ParamSet{"ACME-33": underspec}); len(fs) != 0 {
		t.Errorf("under-specified limit row: skip, got %v", fs)
	}

	rawCond := ldoSpec("ACME-33", 4.6)
	rawCond.Parameters[0].Conditions = []*parampb.Condition{{Symbol: "TA", Raw: "over operating range"}}
	if fs := runSupplyRule(t, supplyDesign("+5V", false, "ACME-33"), param.ParamSet{"ACME-33": rawCond}); len(fs) != 0 {
		t.Errorf("machine-incomparable limit row (text-only condition): skip, got %v", fs)
	}

	unknownUnit := ldoSpec("ACME-33", 4.6)
	unknownUnit.Parameters[0].Unit = "dBm"
	if fs := runSupplyRule(t, supplyDesign("+5V", false, "ACME-33"), param.ParamSet{"ACME-33": unknownUnit}); len(fs) != 0 {
		t.Errorf("a unit the parameter layer does not recognize: skip, never a guessed scale, got %v", fs)
	}
}

// TestSupplyReadsMillivoltRows (agni issue 148): 4600 mV and 4.6 V are ONE absolute-maximum row
// written two ways, so a +5V rail violates it either way. The millivolt spelling used to fail the
// extractor's unit gate. That left the rule with nothing to compare, and the item scored a PASS on a
// part the design genuinely over-volts.
//
// Asserted against the volt-spelled run rather than against a hardcoded count, so the test says the
// two spellings of one datasheet row must produce the same verdict.
func TestSupplyReadsMillivoltRows(t *testing.T) {
	d := supplyDesign("+5V", false, "ACME-33")
	volts := runSupplyRule(t, d, param.ParamSet{"ACME-33": ldoSpec("ACME-33", 4.6)})
	if len(volts) == 0 {
		t.Fatal("a 5V rail on a 4.6V absolute maximum must fire; the fixture no longer exercises the rule")
	}

	milli := ldoSpec("ACME-33", 4600)
	milli.Parameters[0].Unit = "mV"
	got := runSupplyRule(t, d, param.ParamSet{"ACME-33": milli})
	if len(got) != len(volts) {
		t.Fatalf("millivolt spelling produced %d findings, want the %d the volt spelling produces", len(got), len(volts))
	}
	if got[0].Message != volts[0].Message {
		t.Errorf("millivolt spelling reports:\n  %s\nwant the volt spelling's:\n  %s", got[0].Message, volts[0].Message)
	}
}

func TestSupplyDedupsPerNet(t *testing.T) {
	d := supplyDesign("+5V", false, "ACME-33")
	d.Libraries[0].Parts[0].Pins = append(d.Libraries[0].Parts[0].Pins,
		&ir.Pin{Name: "VDDA", Designator: "2", Direction: ir.PinDirection_PIN_DIRECTION_POWER_IN})
	d.Nets[0].Connections = append(d.Nets[0].Connections, &ir.Connection{ComponentRef: "U1", PinRef: "2"})
	set := param.ParamSet{"ACME-33": ldoSpec("ACME-33", 4.6)}
	if fs := runSupplyRule(t, d, set); len(fs) != 1 {
		t.Errorf("two power-in pins on one rail: one finding per (component, net), got %v", fs)
	}
}

// TestParamProviderMockBackend proves the datasheet source is pluggable behind the
// ParamProvider interface. The model reaches specs through Lookup only, so an in-memory
// ProviderFunc mock drives a datasheet rule exactly as a ParamSet does, with no textproto
// directory. A shared datasheet service can later take its place.
func TestParamProviderMockBackend(t *testing.T) {
	spec := ldoSpec("ACME-33", 4.6)
	var lookups int
	mock := param.ProviderFunc(func(mpn string) *parampb.PartSpec {
		lookups++
		if mpn == "ACME-33" {
			return spec
		}
		return nil
	})
	m := check.NewModel(supplyDesign("+5V", false, "ACME-33"), check.WithParamProvider(mock))
	if fs := check.RunBackground(m, []*check.Rule{supplyExceedsAbsMax}); len(fs) != 1 {
		t.Fatalf("mock ParamProvider backend: want 1 finding, got %v", fs)
	}
	if lookups == 0 {
		t.Error("the model never consulted the provider")
	}
	// A nil provider (a model built without params) is silent, not a panic.
	if fs := check.RunBackground(check.NewModel(supplyDesign("+5V", false, "ACME-33")), []*check.Rule{supplyExceedsAbsMax}); len(fs) != 0 {
		t.Errorf("nil provider: want silent, got %v", fs)
	}
}

// TestSupplyInputPinViaIngestionStamp pins the format-neutral supply-pin detection (WS3-072 PR2).
// Some sources do not classify pin electrical type, and EDIF marks a VDD pin plain INPUT. The
// ingestion stamp (classify.StampPowerInPins) recovers such a source by promoting an under-typed
// supply-named input pin to POWER_IN. So the datasheet rail rules are not silently KiCad-only, and
// they now reach the pin through a plain PinDir == POWER_IN check (the WS3-036 name-role fallback
// is gone). The stamp is gated away from confident directions (OUTPUT) and non-supply names, so
// those are still silent.
func TestSupplyInputPinViaIngestionStamp(t *testing.T) {
	set := param.ParamSet{"ACME-33": ldoSpec("ACME-33", 4.6)}

	// EDIF-style, the VDD pin is typed INPUT (EDIF has no POWER_IN); the ingestion stamp promotes it
	// to POWER_IN, so a +5V rail over the 4.6V abs-max fires.
	edif := supplyDesign("+5V", false, "ACME-33")
	edif.Libraries[0].Parts[0].Pins[0].Direction = ir.PinDirection_PIN_DIRECTION_INPUT
	classify.StampPowerInPins(edif)
	if fs := runSupplyRule(t, edif, set); len(fs) != 1 {
		t.Errorf("INPUT-typed VDD pin (EDIF-style): want 1 finding after the POWER_IN stamp, got %v", fs)
	}

	// The part may SOURCE a rail through a pin typed OUTPUT, even one with a supply-ish name. OUTPUT
	// is a confident direction the stamp never overwrites, so the pin is not a consumed supply pin.
	out := supplyDesign("+5V", false, "ACME-33")
	out.Libraries[0].Parts[0].Pins[0].Direction = ir.PinDirection_PIN_DIRECTION_OUTPUT
	classify.StampPowerInPins(out)
	if fs := runSupplyRule(t, out, set); len(fs) != 0 {
		t.Errorf("OUTPUT-typed power pin: not a consumed rail, want silent, got %v", fs)
	}

	// A non-supply pin name (IO1) is not promoted even when typed INPUT, so it is still a plain input.
	sig := supplyDesign("+5V", false, "ACME-33")
	sig.Libraries[0].Parts[0].Pins[0].Name = "IO1"
	sig.Libraries[0].Parts[0].Pins[0].Direction = ir.PinDirection_PIN_DIRECTION_INPUT
	classify.StampPowerInPins(sig)
	if fs := runSupplyRule(t, sig, set); len(fs) != 0 {
		t.Errorf("INPUT-typed non-supply pin (IO1): not promoted, want silent, got %v", fs)
	}
}

// regOutSpec is a regulator whose pin table names VOUT, pin 2, the power output, with one output row.
func regOutSpec(mpn string, lo, typ, hi float64) *parampb.PartSpec {
	prov := &parampb.ParamProvenance{DocRef: "ds", Page: 5, TableOrFigure: "Electrical Characteristics", Method: "hand", Confidence: 1}
	twentyFive := 25.0
	return &parampb.PartSpec{
		Mpn: mpn, Docs: []*parampb.SourceDoc{{Id: "ds", Title: mpn + " Rev A"}},
		Parameters: []*parampb.Parameter{{
			Name: "Output voltage", Symbol: "VOUT", LimitKind: parampb.LimitKind_LIMIT_KIND_RECOMMENDED_OPERATING,
			Value: &parampb.RangeValue{Min: &lo, Typ: &typ, Max: &hi}, Unit: "V",
			Conditions:        []*parampb.Condition{{Symbol: "TA", Eq: &twentyFive, Unit: "C", Raw: "TA = 25C"}},
			ConditionCoverage: parampb.ConditionCoverage_CONDITION_COVERAGE_COMPLETE, Prov: prov,
		}},
		Pins: []*parampb.Pin{
			{Id: "vin", Name: "VIN", Function: parampb.PinFunction_PIN_FUNCTION_POWER_INPUT, Numbers: []*parampb.PinNumber{{PackageRef: "pkg", Number: "1"}}, Prov: prov},
			{Id: "vout", Name: "VOUT", Function: parampb.PinFunction_PIN_FUNCTION_POWER_OUTPUT, Numbers: []*parampb.PinNumber{{PackageRef: "pkg", Number: "2"}}, Prov: prov},
		},
		Packages: []*parampb.Package{{Id: "pkg", Name: "SOT23"}},
	}
}

// supply-exceeds-abs-max reads volts.max (agni 2418). +3V3's name says 3.3 V, under the load's 3.6 V
// absolute maximum, and the regulator feeding it states 3.2 to 3.7 V. The top of that range breaches
// the rating, and the finding names the datasheet claim it read.
func TestSupplyAbsMaxReadsTheHighestClaim(t *testing.T) {
	d := supplyDesign("+3V3", false, "ACME-33")
	d.Libraries[0].Parts = append(d.Libraries[0].Parts, &ir.PartType{Name: "REG", Pins: []*ir.Pin{{Name: "VIN", Designator: "1"}, {Name: "VOUT", Designator: "2"}}})
	d.Components = append(d.Components, &ir.Component{RefDes: "U2", Mpn: "ACME-REG", Sections: []*ir.ComponentSection{{PartRef: "REG", LibraryRef: "lib"}}, Prov: &ir.Provenance{SourceFile: "t"}})
	d.Nets[0].Connections = append(d.Nets[0].Connections, &ir.Connection{ComponentRef: "U2", PinRef: "2"})
	set := param.ParamSet{"ACME-33": ldoSpec("ACME-33", 3.6), "ACME-REG": regOutSpec("ACME-REG", 3.2, 3.4, 3.7)}
	var fires []check.Finding
	for _, f := range runSupplyRule(t, d, set) {
		if check.EntityRef(f.Subject) == "U1" {
			fires = append(fires, f)
		}
	}
	if len(fires) != 1 {
		t.Fatalf("+3V3 at up to 3.7 V into a 3.6 V abs-max part: want 1 finding on U1, got %v", fires)
	}
	for _, want := range []string{"3.7V is the rail's highest volts claim, where the datasheet says 3.2 to 3.7 V (datasheet:ACME-REG"} {
		if !strings.Contains(fires[0].Message, want) {
			t.Errorf("finding %q does not say %q", fires[0].Message, want)
		}
	}
}
