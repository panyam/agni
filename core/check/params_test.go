package check

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/panyam/agni/core/classify"
	"github.com/panyam/agni/core/param"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// supplyDesign builds a one-part design, U1 (part LDO, pin 1 = VDD power_in), with its
// VDD pin on the given net, joined to a spec via the given identity channel. The Available
// param-tier gate tests here share it, and the datasheet rule tests in stdlib/rules/builtin use a
// copy.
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

// TestUnitVocabulariesAgree is a drift tripwire between the two layers that own a unit vocabulary.
//
// core/classify parses a component's value TEXT off a design and normalizes it to an SI base unit;
// core/param converts a seeded parameter's printed unit to the same base. They are deliberately
// SEPARATE tables, because IEC 60062's RKM code reads M as mega and is case-insensitive on k and u.
// That is correct for a schematic value field, and it inverts three orders of magnitude on a
// printed unit symbol. The datasheet tier also imports nothing from core (C17), so there is no
// import to hold them together.
//
// They must agree on the CANONICAL SPELLING that each normalizes to. A rule comparing a design-side
// resistance against a datasheet-side one compares two unit strings, so a divergence here would make
// every such comparison silently find nothing. This file guards that failure. This test lives in
// core/check because only that package imports both layers.
func TestUnitVocabulariesAgree(t *testing.T) {
	if param.UnitOhm != classify.UnitOhm {
		t.Errorf("ohm symbol diverged: core/param has %q (%U), core/classify has %q (%U)",
			param.UnitOhm, []rune(param.UnitOhm), classify.UnitOhm, []rune(classify.UnitOhm))
	}
	// classify normalizes a design value to a base unit. Each such unit must survive a round trip
	// through the parameter layer unchanged. Otherwise a datasheet row in that unit could never be
	// compared against a component carrying it.
	for _, unit := range []string{classify.UnitOhm, "F", "H", "A", "V"} {
		base, scale, ok := param.BaseUnit(unit)
		if !ok || base != unit || !scale.Identity() {
			t.Errorf("classify normalizes design values to %q, but param.BaseUnit gives (%q, %+v, %v)",
				unit, base, scale, ok)
		}
	}
}

// SeedsAnySymbol answers "does ANY part seed this". That answer decides the verdict, and nobody can
// act on it. UnseededSymbols keeps what that walk discards, per PART, the unit a datasheet author
// works in.
func TestUnseededSymbols(t *testing.T) {
	d := &ir.Design{Components: []*ir.Component{
		{RefDes: "U1", Mpn: "ACME-1"},
		{RefDes: "U2", Mpn: "ACME-1"}, // same part, second placement
		{RefDes: "U3", Mpn: "ACME-2"}, // no spec at all
		{RefDes: "R9"},                // no MPN: nothing to name
	}}
	provider := param.ProviderFunc(func(mpn string) *parampb.PartSpec {
		if mpn == "ACME-1" {
			return &parampb.PartSpec{
				Mpn: "ACME-1", Manufacturer: "MakerCo", DeviceClass: "ldo",
				Parameters: []*parampb.Parameter{{Symbol: "VIN"}},
			}
		}
		return nil
	})
	m := NewModel(d, WithParamProvider(provider))

	got := UnseededSymbols(m, []string{"VCC"}, nil)
	if len(got) != 2 {
		t.Fatalf("want one dependency per PART, not per placement; got %d: %+v", len(got), got)
	}
	if got[0].MPN != "ACME-1" || got[1].MPN != "ACME-2" {
		t.Errorf("want deterministic order by mpn, got %q then %q", got[0].MPN, got[1].MPN)
	}
	if got[0].SpecAbsent || got[0].Manufacturer != "MakerCo" {
		t.Errorf("ACME-1 has a spec that lacks VCC: %+v", got[0])
	}
	if !got[1].SpecAbsent || got[1].Manufacturer != "" {
		t.Errorf("ACME-2 has no spec, so the next step is extracting one and the maker is unknown: %+v", got[1])
	}
	for _, dep := range got {
		if dep.MPN == "" {
			t.Error("a dependency naming no part cannot be acted on and must not be emitted")
		}
	}

	// A symbol the part already seeds is not a gap.
	if seeded := UnseededSymbols(m, []string{"VIN"}, nil); len(seeded) != 1 || seeded[0].MPN != "ACME-2" {
		t.Errorf("VIN is seeded on ACME-1, so only ACME-2 should want it; got %+v", seeded)
	}
	// Nothing asked, nothing unmet.
	if none := UnseededSymbols(m, nil, nil); none != nil {
		t.Errorf("no symbols asked, got %+v", none)
	}
}

// Without the class gate a symbol needed by three parts names every part on the design that lacks
// it, and a work list nobody can act on is not an improvement on prose.
func TestUnseededSymbolsRespectsClassGate(t *testing.T) {
	d := &ir.Design{Components: []*ir.Component{
		{RefDes: "U1", Mpn: "ACME-1"},
		{RefDes: "U2", Mpn: "ACME-2", DeviceClasses: classify.Tags("crystal")},
	}}
	provider := param.ProviderFunc(func(mpn string) *parampb.PartSpec {
		return &parampb.PartSpec{Mpn: mpn, DeviceClass: map[string]string{"ACME-1": "ldo"}[mpn]}
	})
	m := NewModel(d, WithParamProvider(provider))

	all := UnseededSymbols(m, []string{"VCC"}, nil)
	if len(all) != 2 {
		t.Fatalf("ungated wants both parts, got %+v", all)
	}
	gated := UnseededSymbols(m, []string{"VCC"}, []string{"ldo"})
	if len(gated) != 1 || gated[0].MPN != "ACME-1" {
		t.Errorf("gating on ldo must name only the ldo, got %+v", gated)
	}
}

// railSpec types two terminals as a supply input and a ground, the way a vendor pin table does.
// Neither net name below matches any built-in rail vocabulary, so the datasheet is the only
// evidence.
func railSpec(mpn string) *parampb.PartSpec {
	pin := func(id, name string, f parampb.PinFunction) *parampb.Pin {
		return &parampb.Pin{Id: id, Name: name, Function: f,
			Prov: &parampb.ParamProvenance{DocRef: "ds", Page: 3, TableOrFigure: "Pin Functions", Method: "hand", Confidence: 1}}
	}
	return &parampb.PartSpec{
		Mpn: mpn, Docs: []*parampb.SourceDoc{{Id: "ds", Title: mpn + " Rev A"}},
		Pins: []*parampb.Pin{
			pin("vdd", "VDD", parampb.PinFunction_PIN_FUNCTION_POWER_INPUT),
			pin("vss", "VSS", parampb.PinFunction_PIN_FUNCTION_GROUND),
			pin("io", "IO", parampb.PinFunction_PIN_FUNCTION_INPUT),
		},
	}
}

// houseNamedRailDesign uses a function-first naming convention. The built-in start-anchored
// vocabulary (VCC / VDD / +3V3) matches none of its names. That case made a real board show 13
// rails instead of 91 until its project declared a lexicon.
func houseNamedRailDesign(mpn string) *ir.Design {
	return &ir.Design{
		Libraries: []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{Name: "IC", Pins: []*ir.Pin{
			{Name: "VDD", Designator: "1", Direction: ir.PinDirection_PIN_DIRECTION_POWER_IN},
			{Name: "VSS", Designator: "2"},
			{Name: "IO", Designator: "3", Direction: ir.PinDirection_PIN_DIRECTION_INPUT},
		}}}}},
		Components: []*ir.Component{{RefDes: "U1",
			Sections: []*ir.ComponentSection{{PartRef: "IC", LibraryRef: "lib"}},
			Mpn:      mpn, Prov: &ir.Provenance{SourceFile: "t"}}},
		Nets: []*ir.Net{
			{Name: "PMIC_CORE_3V3", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}}, Prov: &ir.Provenance{SourceFile: "t"}},
			{Name: "SYS_RETURN", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "2"}}, Prov: &ir.Provenance{SourceFile: "t"}},
			{Name: "SENSOR_ALERT", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "3"}}, Prov: &ir.Provenance{SourceFile: "t"}},
		},
	}
}

func netNamed(m Model, name string) *ir.Net {
	for _, n := range m.Nets() {
		if n.GetName() == name {
			return n
		}
	}
	return nil
}

// The tier exists because a datasheet classifies rails that a naming convention cannot reach. None of
// these names matches the built-in vocabulary, so without the params tier the design has no rails
// and no ground at all.
func TestDatasheetEvidenceClassifiesRailsANameCannotReach(t *testing.T) {
	mpn := "ACME-IC"
	bare := NewModel(houseNamedRailDesign(mpn))
	if bare.IsRailNet(netNamed(bare, "PMIC_CORE_3V3")) {
		t.Fatal("precondition: the built-in vocabulary must NOT match this name, else the test proves nothing")
	}

	m := NewModel(houseNamedRailDesign(mpn), WithParamProvider(param.ParamSet{mpn: railSpec(mpn)}))
	if !m.IsRailNet(netNamed(m, "PMIC_CORE_3V3")) {
		t.Error("a net feeding a terminal the vendor types POWER_INPUT is a rail")
	}
	if !m.IsGroundNet(netNamed(m, "SYS_RETURN")) {
		t.Error("a net reaching a terminal the vendor types GROUND is ground")
	}
	if m.IsRailNet(netNamed(m, "SENSOR_ALERT")) {
		t.Error("a signal pin evidences nothing about its net; it must not become a rail")
	}
}

// The evidence is recorded as what it is, so a consumer can weigh it rather than only read it.
func TestDatasheetEvidenceRecordsItsSource(t *testing.T) {
	mpn := "ACME-IC"
	m := NewModel(houseNamedRailDesign(mpn), WithParamProvider(param.ParamSet{mpn: railSpec(mpn)}))

	src, ok := NetRoleSource(netNamed(m, "PMIC_CORE_3V3"), ir.Role_ROLE_RAIL, func(string) bool { return false })
	if !ok || src != ir.RoleSource_ROLE_SOURCE_DATASHEET {
		t.Errorf("got (%v, %v), want (DATASHEET, true)", src, ok)
	}
}

// A role the datasheet tier adds at model build also reaches the net's properties, with the pin
// that justified it (agni 2411). The ingestion pass ran before the tier, so the tier stamps them again.
func TestDatasheetEvidenceReachesTheProperties(t *testing.T) {
	mpn := "ACME-IC"
	m := NewModel(houseNamedRailDesign(mpn), WithParamProvider(param.ParamSet{mpn: railSpec(mpn)}))
	var got *ir.Property
	for _, p := range netNamed(m, "PMIC_CORE_3V3").GetProperties() {
		if p.GetKey() == "role" && p.GetValue() == "rail" {
			got = p
		}
	}
	if got == nil {
		t.Fatal("PMIC_CORE_3V3 has no role=rail property after the datasheet tier")
	}
	if got.GetSource().GetKind() != ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET || !strings.Contains(got.GetSource().GetRule(), "U1 pin 1") {
		t.Errorf("role=rail source %v, want a DATASHEET source naming U1 pin 1", got.GetSource())
	}
	if got.GetSource().GetProducer() != "datasheet:"+mpn {
		t.Errorf("role=rail producer %q, want datasheet:%s", got.GetSource().GetProducer(), mpn)
	}
}

// Degrade-safe (C9). With no params tier the design classifies EXACTLY as it did before this pass
// existed. That property makes admitting an evidence tier safe.
func TestDatasheetEvidenceAbsentChangesNothing(t *testing.T) {
	m := NewModel(houseNamedRailDesign("ACME-IC"))
	for _, name := range []string{"PMIC_CORE_3V3", "SYS_RETURN", "SENSOR_ALERT"} {
		if n := netNamed(m, name); len(n.GetRoles()) != 0 {
			t.Errorf("%s: no params means no datasheet roles, got %v", name, n.GetRoles())
		}
	}
}

// Additive only. A role that the NAME established keeps its stronger-or-equal source and is never
// downgraded, and a datasheet can only ever add. Here the name already says rail.
func TestDatasheetEvidenceOnlyAdds(t *testing.T) {
	mpn := "ACME-IC"
	d := houseNamedRailDesign(mpn)
	d.Nets[0].Name = "+3V3" // now the built-in vocabulary matches too
	classify.StampNetRoles(d)
	m := NewModel(d, WithParamProvider(param.ParamSet{mpn: railSpec(mpn)}))

	n := netNamed(m, "+3V3")
	if !m.IsRailNet(n) {
		t.Fatal("the net must still be a rail")
	}
	if got := len(n.GetRoles()); got != 1 {
		t.Errorf("one role established by two tiers stays one role, got %d: %v", got, n.GetRoles())
	}
	// Stronger evidence upgrades the record; the role itself was never at risk.
	if src, _ := NetRoleSource(n, ir.Role_ROLE_RAIL, func(string) bool { return false }); src != ir.RoleSource_ROLE_SOURCE_DATASHEET {
		t.Errorf("datasheet outranks convention for the same role, got %v", src)
	}
}

// Idempotence. Two models over one design must not duplicate roles, since the pass mutates the IR.
func TestDatasheetEvidenceIsIdempotent(t *testing.T) {
	mpn := "ACME-IC"
	d := houseNamedRailDesign(mpn)
	set := param.ParamSet{mpn: railSpec(mpn)}
	NewModel(d, WithParamProvider(set))
	m := NewModel(d, WithParamProvider(set))

	if got := len(netNamed(m, "PMIC_CORE_3V3").GetRoles()); got != 1 {
		t.Errorf("re-running the pass merges rather than appending; got %d roles", got)
	}
}

// ldoDesign wires U1, an LDO, from PMIC_CORE_3V3 into a net named for 1.8 V at its VOUT pin.
func ldoDesign(mpn string) *ir.Design {
	return &ir.Design{
		Libraries: []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{Name: "LDO", Pins: []*ir.Pin{
			{Name: "VIN", Designator: "1"}, {Name: "GND", Designator: "2"}, {Name: "VOUT", Designator: "5"},
		}}}}},
		Components: []*ir.Component{{RefDes: "U1", Sections: []*ir.ComponentSection{{PartRef: "LDO", LibraryRef: "lib"}}, Mpn: mpn, Prov: &ir.Provenance{SourceFile: "t"}}},
		Nets: []*ir.Net{
			{Name: "PMIC_CORE_3V3", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}}, Prov: &ir.Provenance{SourceFile: "t"}},
			{Name: "GND", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "2"}}, Prov: &ir.Provenance{SourceFile: "t"}},
			{Name: "IO_1V8", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "5"}}, Prov: &ir.Provenance{SourceFile: "t"}},
		},
	}
}

// ldoSpec is a 3.0 V LDO whose pin table names VOUT the power output. value is its output row.
func ldoSpec(mpn string, value *parampb.RangeValue) *parampb.PartSpec {
	f := func(v float64) *float64 { return &v }
	prov := &parampb.ParamProvenance{DocRef: "ds", Page: 4, TableOrFigure: "Electrical Characteristics", Method: "hand", Confidence: 1}
	pin := func(id, name, num string, fn parampb.PinFunction) *parampb.Pin {
		return &parampb.Pin{Id: id, Name: name, Function: fn, Numbers: []*parampb.PinNumber{{PackageRef: "pkg", Number: num}}, Prov: prov}
	}
	return &parampb.PartSpec{
		Mpn: mpn, Docs: []*parampb.SourceDoc{{Id: "ds", Title: mpn + " Rev A"}},
		Parameters: []*parampb.Parameter{{
			Name: "Output voltage", Symbol: "VOUT", LimitKind: parampb.LimitKind_LIMIT_KIND_RECOMMENDED_OPERATING,
			Value: value, Unit: "V",
			Conditions:        []*parampb.Condition{{Symbol: "TA", Eq: f(25), Unit: "C", Raw: "TA = 25C"}},
			ConditionCoverage: parampb.ConditionCoverage_CONDITION_COVERAGE_COMPLETE, Prov: prov,
		}},
		Pins: []*parampb.Pin{
			pin("vin", "VIN", "1", parampb.PinFunction_PIN_FUNCTION_POWER_INPUT),
			pin("gnd", "GND", "2", parampb.PinFunction_PIN_FUNCTION_GROUND),
			pin("vout", "VOUT", "5", parampb.PinFunction_PIN_FUNCTION_POWER_OUTPUT),
		},
		Packages: []*parampb.Package{{Id: "pkg", Name: "SOT23-5"}},
	}
}

// datasheetVolts lists a net's datasheet volts claims.
func datasheetVolts(m Model, net string) []*ir.Property {
	var out []*ir.Property
	for _, p := range m.NetClaims(netNamed(m, net)) {
		if p.GetKey() == "volts" && p.GetSource().GetKind() == ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET {
			out = append(out, p)
		}
	}
	return out
}

// A seeded LDO's output row lands on the net at its power-output pin as a volts claim with a range,
// and on no other net (agni 2418). Building the model twice still gives one claim.
func TestAnOutputPinGivesADatasheetVoltsClaim(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	d := ldoDesign("SYN-LDO-3V0")
	set := param.ParamSet{"SYN-LDO-3V0": ldoSpec("SYN-LDO-3V0", &parampb.RangeValue{Min: f(2.94), Typ: f(3.0), Max: f(3.06)})}
	NewModel(d, WithParamProvider(set))
	m := NewModel(d, WithParamProvider(set))
	got := datasheetVolts(m, "IO_1V8")
	if len(got) != 1 {
		t.Fatalf("IO_1V8 datasheet volts claims = %v, want one", got)
	}
	p := got[0]
	if p.GetNum() != 3.0 || p.GetMin() != 2.94 || p.GetMax() != 3.06 || p.GetSource().GetProducer() != "datasheet:SYN-LDO-3V0" {
		t.Errorf("IO_1V8 claim = %v, want 3.0 V from 2.94 to 3.06 by datasheet:SYN-LDO-3V0", p)
	}
	if !strings.Contains(p.GetSource().GetRule(), "U1 pin 5") {
		t.Errorf("claim rule %q, want it to name U1 pin 5", p.GetSource().GetRule())
	}
	if in := datasheetVolts(m, "PMIC_CORE_3V3"); len(in) != 0 {
		t.Errorf("the input net got a datasheet volts claim: %v", in)
	}
}

// An output row stating only a maximum bounds the output and gives no claim.
func TestAMaxOnlyOutputRowGivesNoClaim(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	m := NewModel(ldoDesign("ACME-REG"), WithParamProvider(param.ParamSet{"ACME-REG": ldoSpec("ACME-REG", &parampb.RangeValue{Max: f(3.6)})}))
	if got := datasheetVolts(m, "IO_1V8"); len(got) != 0 {
		t.Errorf("a max-only row gave %v, want no claim", got)
	}
}

// switcherDesign places U1, a switching regulator with VIN=1, GND=2, SW=3 and FB=4, plus the two-pin
// parts in parts. Each net lists the pins on it as "REF.PIN".
func switcherDesign(mpn string, parts map[string]string, nets map[string][]string) *ir.Design {
	d := &ir.Design{
		Libraries: []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{
			{Name: "BUCK", Pins: []*ir.Pin{{Name: "VIN", Designator: "1"}, {Name: "GND", Designator: "2"}, {Name: "SW", Designator: "3"}, {Name: "FB", Designator: "4"}}},
			{Name: "TWO", Pins: []*ir.Pin{{Name: "1", Designator: "1"}, {Name: "2", Designator: "2"}}},
		}}},
		Components: []*ir.Component{{RefDes: "U1", Mpn: mpn, Sections: []*ir.ComponentSection{{PartRef: "BUCK", LibraryRef: "lib"}}, Prov: &ir.Provenance{SourceFile: "t"}}},
	}
	refs := make([]string, 0, len(parts))
	for ref := range parts {
		refs = append(refs, ref)
	}
	slices.Sort(refs)
	for _, ref := range refs {
		d.Components = append(d.Components, &ir.Component{RefDes: ref, DeviceClasses: classify.Tags(parts[ref]),
			Sections: []*ir.ComponentSection{{PartRef: "TWO", LibraryRef: "lib"}}, Prov: &ir.Provenance{SourceFile: "t"}})
	}
	names := make([]string, 0, len(nets))
	for name := range nets {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		n := &ir.Net{Name: name, Prov: &ir.Provenance{SourceFile: "t"}}
		for _, p := range nets[name] {
			ref, pin, _ := strings.Cut(p, ".")
			n.Connections = append(n.Connections, &ir.Connection{ComponentRef: ref, PinRef: pin})
		}
		d.Nets = append(d.Nets, n)
	}
	return d
}

// buckSpec is a 3.3 V switching regulator's output row, with no pin table.
func buckSpec(mpn string) param.ParamSet {
	spec := ldoSpec(mpn, &parampb.RangeValue{Min: ptrTo(3.25), Typ: ptrTo(3.28), Max: ptrTo(3.31)})
	spec.Pins = nil
	return param.ParamSet{mpn: spec}
}

func ptrTo(v float64) *float64 { return &v }

// A buck drives its output from SW through an inductor, and its feedback divider reads that output.
// The output row lands on the far side of the inductor, and the switch node gets none (agni 2462).
// Building the model twice still gives one claim.
func TestABuckOutputPastItsInductorGetsTheClaim(t *testing.T) {
	d := switcherDesign("SYN-BUCK", map[string]string{"L1": "inductor", "R1": "resistor", "R2": "resistor"}, map[string][]string{
		"VIN_12V": {"U1.1"}, "GND": {"U1.2", "R2.2"}, "SW_NODE": {"U1.3", "L1.1"},
		"VOUT_3V3": {"L1.2", "R1.1"}, "FB_NODE": {"U1.4", "R1.2", "R2.1"},
	})
	NewModel(d, WithParamProvider(buckSpec("SYN-BUCK")))
	m := NewModel(d, WithParamProvider(buckSpec("SYN-BUCK")))
	got := datasheetVolts(m, "VOUT_3V3")
	if len(got) != 1 {
		t.Fatalf("VOUT_3V3 datasheet volts claims = %v, want one", got)
	}
	p := got[0]
	if p.GetNum() != 3.28 || p.GetMin() != 3.25 || p.GetMax() != 3.31 || p.GetSource().GetProducer() != "datasheet:SYN-BUCK" {
		t.Errorf("VOUT_3V3 claim = %v, want 3.28 V from 3.25 to 3.31 by datasheet:SYN-BUCK", p)
	}
	for _, want := range []string{"U1", "pin 3", "L1", "FB_NODE"} {
		if !strings.Contains(p.GetSource().GetRule(), want) {
			t.Errorf("claim rule %q, want it to name %s", p.GetSource().GetRule(), want)
		}
	}
	for _, net := range []string{"SW_NODE", "FB_NODE", "VIN_12V"} {
		if other := datasheetVolts(m, net); len(other) != 0 {
			t.Errorf("%s got a datasheet volts claim: %v", net, other)
		}
	}
}

// A fixed-output buck senses its output on the FB pin directly, with no divider.
func TestAFixedBuckSensingItsOutputGetsTheClaim(t *testing.T) {
	d := switcherDesign("SYN-BUCK", map[string]string{"L1": "inductor"}, map[string][]string{
		"VIN_12V": {"U1.1"}, "GND": {"U1.2"}, "SW_NODE": {"U1.3", "L1.1"}, "VOUT_3V3": {"L1.2", "U1.4"},
	})
	m := NewModel(d, WithParamProvider(buckSpec("SYN-BUCK")))
	if got := datasheetVolts(m, "VOUT_3V3"); len(got) != 1 {
		t.Errorf("VOUT_3V3 datasheet volts claims = %v, want one", got)
	}
}

// A boost puts its inductor between its input and SW, and its divider reads the output past a diode.
// The walk from SW through the inductor reaches the input, and the feedback does not, so the input
// gets no claim.
func TestABoostInputGetsNoClaim(t *testing.T) {
	d := switcherDesign("SYN-BOOST", map[string]string{"L1": "inductor", "D1": "diode", "R1": "resistor", "R2": "resistor"}, map[string][]string{
		"VIN_3V3": {"U1.1", "L1.1"}, "GND": {"U1.2", "R2.2"}, "SW_NODE": {"U1.3", "L1.2", "D1.1"},
		"VOUT_12V": {"D1.2", "R1.1"}, "FB_NODE": {"U1.4", "R1.2", "R2.1"},
	})
	m := NewModel(d, WithParamProvider(buckSpec("SYN-BOOST")))
	for _, net := range []string{"VIN_3V3", "SW_NODE", "VOUT_12V"} {
		if got := datasheetVolts(m, net); len(got) != 0 {
			t.Errorf("%s got a datasheet volts claim: %v", net, got)
		}
	}
}

// A switch pin with no inductor on its net names no output.
func TestASwitchPinWithoutAnInductorGivesNoClaim(t *testing.T) {
	d := switcherDesign("SYN-BUCK", map[string]string{"R1": "resistor"}, map[string][]string{
		"VIN_12V": {"U1.1"}, "GND": {"U1.2"}, "SW_NODE": {"U1.3", "R1.1"}, "VOUT_3V3": {"R1.2", "U1.4"},
	})
	m := NewModel(d, WithParamProvider(buckSpec("SYN-BUCK")))
	for _, net := range []string{"SW_NODE", "VOUT_3V3"} {
		if got := datasheetVolts(m, net); len(got) != 0 {
			t.Errorf("%s got a datasheet volts claim: %v", net, got)
		}
	}
}

// A buck whose pin table also names a power output keeps one claim on that net, from the pin table.
func TestABuckWithAPowerOutputPinGetsOneClaim(t *testing.T) {
	d := switcherDesign("SYN-BUCK", map[string]string{"L1": "inductor"}, map[string][]string{
		"VIN_12V": {"U1.1"}, "GND": {"U1.2"}, "SW_NODE": {"U1.3", "L1.1"}, "VOUT_3V3": {"L1.2", "U1.4"},
	})
	set := buckSpec("SYN-BUCK")
	prov := &parampb.ParamProvenance{DocRef: "ds", Page: 4, Method: "hand", Confidence: 1}
	set["SYN-BUCK"].Pins = []*parampb.Pin{{Id: "vos", Name: "VOS", Function: parampb.PinFunction_PIN_FUNCTION_POWER_OUTPUT,
		Numbers: []*parampb.PinNumber{{PackageRef: "pkg", Number: "4"}}, Prov: prov}}
	m := NewModel(d, WithParamProvider(set))
	got := datasheetVolts(m, "VOUT_3V3")
	if len(got) != 1 || !strings.Contains(got[0].GetSource().GetRule(), "power output") {
		t.Errorf("VOUT_3V3 datasheet volts claims = %v, want one from the power-output pin", got)
	}
}

// canDualDesign places U1, a dual CAN transceiver, with one pin per channel's logic and cable side.
func canDualDesign(mpn string) *ir.Design {
	names := []string{"TXD1", "RXD1", "CANH1", "CANL1", "TXD2", "RXD2", "CANH2", "CANL2", "VCC"}
	var pins []*ir.Pin
	var nets []*ir.Net
	for i, n := range names {
		des := strconv.Itoa(i + 1)
		pins = append(pins, &ir.Pin{Name: n, Designator: des})
		nets = append(nets, &ir.Net{Name: "N_" + n, Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: des}}, Prov: &ir.Provenance{SourceFile: "t"}})
	}
	return &ir.Design{
		Libraries:  []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{Name: "CAN2", Pins: pins}}}},
		Components: []*ir.Component{{RefDes: "U1", Mpn: mpn, Sections: []*ir.ComponentSection{{PartRef: "CAN2", LibraryRef: "lib"}}, Prov: &ir.Provenance{SourceFile: "t"}}},
		Nets:       nets,
	}
}

// canDualSpec is the pin table of a synthetic dual CAN transceiver: each channel's TXD and RXD are
// logic pins and its CANH and CANL the cable pins, all of interface CAN.
func canDualSpec(mpn string) *parampb.PartSpec {
	prov := &parampb.ParamProvenance{DocRef: "ds", Page: 3, TableOrFigure: "Pin Functions", Method: "hand", Confidence: 1}
	pin := func(name string, fn parampb.PinFunction, signal string, ch int32) *parampb.Pin {
		iface := ""
		if signal != "" {
			iface = "CAN"
		}
		return &parampb.Pin{Id: strings.ToLower(name), Name: name, Function: fn, Interface: iface, Signal: signal, Channel: ch, Prov: prov}
	}
	in, out, bi := parampb.PinFunction_PIN_FUNCTION_INPUT, parampb.PinFunction_PIN_FUNCTION_OUTPUT, parampb.PinFunction_PIN_FUNCTION_BIDIRECTIONAL
	return &parampb.PartSpec{Mpn: mpn, Docs: []*parampb.SourceDoc{{Id: "ds", Title: mpn + " Rev A"}}, Pins: []*parampb.Pin{
		pin("TXD1", in, "TXD", 1), pin("RXD1", out, "RXD", 1), pin("CANH1", bi, "CANH", 1), pin("CANL1", bi, "CANL", 1),
		pin("TXD2", in, "TXD", 2), pin("RXD2", out, "RXD", 2), pin("CANH2", bi, "CANH", 2), pin("CANL2", bi, "CANL", 2),
		pin("VCC", parampb.PinFunction_PIN_FUNCTION_POWER_INPUT, "", 0),
	}}
}

// pinClaims lists one pin's datasheet claims as "key=value".
func pinClaims(d *ir.Design, ref, designator string) []string {
	var out []string
	for _, c := range d.GetComponents() {
		if c.GetRefDes() != ref {
			continue
		}
		for _, pp := range c.GetPinProperties() {
			if pp.GetDesignator() != designator {
				continue
			}
			for _, p := range pp.GetProperties() {
				if p.GetSource().GetKind() == ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET {
					out = append(out, p.GetKey()+"="+p.GetValue())
				}
			}
		}
	}
	return out
}

// A dual CAN transceiver's pin table lands on its placed pins as datasheet claims (agni 2417). CANH1
// carries {interface: CAN, signal: CANH, channel: 1}, TXD2 channel 2, so each channel's logic pins
// pair with its cable pins. VCC is power_in and on no bus.
func TestAPinTableBecomesDatasheetPinClaims(t *testing.T) {
	d := canDualDesign("SYN-CAN-DUAL")
	NewModel(d, WithParamProvider(param.ParamSet{"SYN-CAN-DUAL": canDualSpec("SYN-CAN-DUAL")}))
	for _, c := range []struct{ des, want string }{
		{"3", "role=bidirectional interface=CAN signal=CANH channel=1"},
		{"5", "role=input interface=CAN signal=TXD channel=2"},
		{"9", "role=power_in"},
	} {
		if got := strings.Join(pinClaims(d, "U1", c.des), " "); got != c.want {
			t.Errorf("U1 pin %s datasheet claims = %q, want %q", c.des, got, c.want)
		}
	}
}

// Every role a pin table gives is one a pin assignment may set, so an override and a datasheet claim
// compare in one vocabulary.
func TestPinFunctionTokensArePinRoles(t *testing.T) {
	for f, tok := range pinFunctionTokens {
		if !slices.Contains(classify.PinRoles, tok) {
			t.Errorf("%s reads as %q, which classify.PinRoles lacks", f, tok)
		}
	}
	if len(pinFunctionTokens) != len(classify.PinRoles) {
		t.Errorf("%d pin functions and %d pin roles", len(pinFunctionTokens), len(classify.PinRoles))
	}
}
