package review

import (
	"context"
	"github.com/panyam/agni/internal/netgraph"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	"github.com/panyam/agni/core/param"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	_ "github.com/panyam/agni/stdlib/profiles"      // registers the built-in profile rules into DefaultCatalog
	_ "github.com/panyam/agni/stdlib/relations"     // registers the built-in EDB relations the profile/datalog rules read
	_ "github.com/panyam/agni/stdlib/rules/builtin" // registers the built-in EE rules into DefaultCatalog
)

// A profile item whose interface is absent reads not-applicable, not a silent pass (WS3-051). The
// binding resolves to the real CAN rules. The CLI derives the absent/present verdict from
// profiles.Present, and a stub PresenceFunc supplies it here.
//
// A present or unknown interface runs the rules instead. The one-net design has no CAN subject, and
// the CAN rules state their considered set, so they emit no verdict and the item reads computed-n/a
// (agni issue 1974). Before that it read a pass that no subject backed.
func TestProfileAbsentNotApplicable(t *testing.T) {
	man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
		{ID: "x", Title: "CAN bus", Binding: Binding{Profile: "CAN"}},
	}}}}
	out := func(present PresenceFunc) Outcome {
		return runBackground(RunParams{Model: check.NewModel(oneDesign()), Catalog: check.DefaultCatalog(), Manifest: man, Design: "d", Present: present}).Areas[0].Items[0].Outcome
	}
	if got := out(func(string) (Presence, bool) { return IfaceAbsent, true }); got != NotApplicable {
		t.Errorf("absent interface: want not-applicable, got %s", got)
	}
	if got := out(func(string) (Presence, bool) { return IfacePresent, true }); got != ComputedNA {
		t.Errorf("present interface, no CAN subject: want computed-n/a, got %s", got)
	}
	if got := out(nil); got != ComputedNA {
		t.Errorf("nil presence, no CAN subject: want computed-n/a, got %s", got)
	}
}

// Take a profile item whose interface is host-bound. No component declares the host, and its
// convention is not in use. The item reads not-automated, NOT a hollow pass, because the intended
// host check could not evaluate (WS3-090). The gate returns before running the rules, so a
// rule-bearing profile is unaffected.
func TestHostUnsatisfiedNotAutomated(t *testing.T) {
	man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
		{ID: "x", Title: "LIN bus", Binding: Binding{Profile: "CAN"}},
	}}}}
	got := runBackground(RunParams{Model: check.NewModel(oneDesign()), Catalog: check.DefaultCatalog(), Manifest: man, Design: "d",
		Present: func(string) (Presence, bool) { return IfaceHostUnsatisfied, true }}).Areas[0].Items[0]
	if got.Outcome != NotAutomated {
		t.Errorf("host-unsatisfied interface: want not-automated, got %s", got.Outcome)
	}
	if !strings.Contains(got.Note, "host-bound") {
		t.Errorf("want a host-bound reason note, got %q", got.Note)
	}
}

// Take an item bound to an interface with NO shipped rule. The interface is a presence-only
// declaration, meaning a profile with signals but no requirements, so it compiles to zero rules.
// When the interface is KNOWN and absent, the item reads not-applicable, not not-automated
// (WS3-068). "WiFiBT" has no built-in profile, so the binding resolves to zero catalog rules. The CLI
// derives the known/absent verdict from the loaded presence-only profile, and the stub PresenceFunc
// supplies it here.
func TestAbsentInterfaceWithoutRulesNotApplicable(t *testing.T) {
	man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
		{ID: "x", Title: "Wi-Fi present?", Binding: Binding{Profile: "WiFiBT"}},
	}}}}
	out := func(present PresenceFunc) Outcome {
		return runBackground(RunParams{Model: check.NewModel(oneDesign()), Catalog: check.DefaultCatalog(), Manifest: man, Design: "d", Present: present}).Areas[0].Items[0].Outcome
	}
	// known + absent: the module is not on this board -> not-applicable (the WS3-068 fix).
	if got := out(func(string) (Presence, bool) { return IfaceAbsent, true }); got != NotApplicable {
		t.Errorf("known-absent no-rule interface: want not-applicable, got %s", got)
	}
	// known + present but nothing checks it -> not-automated (presence does not manufacture a pass).
	if got := out(func(string) (Presence, bool) { return IfacePresent, true }); got != NotAutomated {
		t.Errorf("present no-rule interface: want not-automated, got %s", got)
	}
	// unknown interface (no profile/declaration) -> not-automated, unchanged.
	if got := out(func(string) (Presence, bool) { return IfaceAbsent, false }); got != NotAutomated {
		t.Errorf("unknown interface: want not-automated, got %s", got)
	}
	// nil presence: unchanged, resolves to zero rules -> not-automated.
	if got := out(nil); got != NotAutomated {
		t.Errorf("nil presence no-rule interface: want not-automated, got %s", got)
	}
}

// oneDesign has a single-pin net (fires the built-in single-pin-net rule) and no board geometry.
func oneDesign() *ir.Design {
	return &ir.Design{
		Components: []*ir.Component{{RefDes: "U1", Prov: &ir.Provenance{SourceFile: "t"}}},
		Nets: []*ir.Net{{
			Name:        "SIG",
			Prov:        &ir.Provenance{SourceFile: "t"},
			Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}},
		}},
	}
}

// TestDatasheetQueryNeedsData covers WS3-097. Take an inline datasheet query, with param_symbol
// set, that matches nothing. When NO component on the design has that symbol seeded, the query could
// not evaluate, so it reads needs-data, not pass. With the symbol seeded, the same query ran clean
// and reads pass. A real firing still reads fail. This is the "deleting a seed makes the review
// greener" proof, since the only variable across the pass/needs-data pair is whether the symbol is
// seeded.
func TestDatasheetQueryNeedsData(t *testing.T) {
	d := &ir.Design{
		Components: []*ir.Component{{RefDes: "U1", Mpn: "ACME-1", Prov: &ir.Provenance{SourceFile: "t"}}},
		Nets:       []*ir.Net{{Name: "N", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}}, Prov: &ir.Provenance{SourceFile: "t"}}},
	}
	// A query that always matches nothing (no net has 10^6 pins), so the outcome turns purely on
	// whether IOUT is seeded.
	clean := &QueryBinding{Match: `net.pin_count(?n, ?c), ?c > 1000000 => ?n`, Subject: "n", Kind: check.KindNet, Message: "x", ParamSymbol: "IOUT"}
	// A query that fires on U1, to prove a real fail is never masked by the needs-data gate.
	fires := &QueryBinding{Match: `component.mpn(?r, ?m) => ?r`, Subject: "r", Message: "x", ParamSymbol: "IOUT"}
	man := func(q *QueryBinding) Manifest {
		return Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{{ID: "23", Title: "UVLO", Binding: Binding{Query: q}}}}}}
	}
	spec := func(sym string) *parampb.PartSpec {
		return &parampb.PartSpec{Mpn: "ACME-1", Parameters: []*parampb.Parameter{{Symbol: sym}}}
	}
	run := func(q *QueryBinding, seededSym string) ItemResult {
		provider := param.ProviderFunc(func(mpn string) *parampb.PartSpec {
			if mpn == "ACME-1" {
				return spec(seededSym)
			}
			return nil
		})
		m := check.NewModel(d, check.WithParamProvider(provider))
		return runBackground(RunParams{Model: m, Catalog: check.DefaultCatalog(), Manifest: man(q), Design: "d"}).Areas[0].Items[0]
	}
	if got := run(clean, "IOUT"); got.Outcome != Pass {
		t.Errorf("symbol seeded, clean query: got %s, want pass", got.Outcome)
	}
	if got := run(clean, "VDD"); got.Outcome != NeedsData || got.Note == "" {
		t.Errorf("symbol unseeded (only VDD present): got (%s, %q), want (needs-data, non-empty reason)", got.Outcome, got.Note)
	}
	if got := run(fires, "VDD"); got.Outcome != Fail {
		t.Errorf("query fires: got %s, want fail (a real finding is never masked as needs-data)", got.Outcome)
	}
}

// A threshold item over a parameter seeded in a unit the engine cannot convert compared nothing, so
// it reads needs-data and names the unit rather than passing (agni issue 1686). The same item over a
// unit that converts still passes or fails on the number.
func TestUnconvertedUnitNeedsData(t *testing.T) {
	d := &ir.Design{
		Components: []*ir.Component{{RefDes: "U1", Mpn: "ACME-1", Prov: &ir.Provenance{SourceFile: "t"}}},
		Nets:       []*ir.Net{{Name: "N", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}}, Prov: &ir.Provenance{SourceFile: "t"}}},
	}
	q := &QueryBinding{Match: `component.mpn(?r, ?m), param.max(?m, "TSD", ?v), ?v < 150 => ?r`, Subject: "r", Message: "thermal shutdown below 150 C", ParamSymbol: "TSD"}
	man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{{ID: "1", Title: "TSD", Binding: Binding{Query: q}}}}}}
	run := func(unit string, max float64) ItemResult {
		spec := &parampb.PartSpec{Mpn: "ACME-1", Parameters: []*parampb.Parameter{{
			Symbol: "TSD", Unit: unit, Value: &parampb.RangeValue{Max: &max},
			LimitKind: parampb.LimitKind_LIMIT_KIND_CHARACTERISTIC,
			Prov:      &parampb.ParamProvenance{DocRef: "ds", Page: 1, Method: "hand", Confidence: 1},
		}}}
		m := check.NewModel(d, check.WithParamProvider(param.ParamSet{"ACME-1": spec}))
		return runBackground(RunParams{Model: m, Catalog: check.DefaultCatalog(), Manifest: man, Design: "d"}).Areas[0].Items[0]
	}
	got := run("degF", 300)
	if got.Outcome != NeedsData {
		t.Fatalf("TSD seeded in degF: got %s, want needs-data", got.Outcome)
	}
	for _, want := range []string{"TSD", "ACME-1", "degF"} {
		if !strings.Contains(got.Note, want) {
			t.Errorf("note %q does not name %q", got.Note, want)
		}
	}
	if got := run("degC", 160); got.Outcome != Pass {
		t.Errorf("TSD 160 degC against < 150: got %s, want pass", got.Outcome)
	}
	if got := run("degC", 140); got.Outcome != Fail {
		t.Errorf("TSD 140 degC against < 150: got %s, want fail", got.Outcome)
	}
}

// TestIntentPrebindNamespaceSafety covers WS3-098 part 1. A pre-bound NOT-YET-SHIPPED intent rule
// name reads not-automated, while a real-but-undeclared intent rule still reads needs-design-intent.
// Both resolve to zero catalog rules, since DefaultCatalog has no intent source without
// --intent-path. IntentRuleKnown tells them apart. A nil predicate keeps the old prefix-only behavior.
func TestIntentPrebindNamespaceSafety(t *testing.T) {
	man := func(rule string) Manifest {
		return Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
			{ID: "x", Title: rule, Binding: Binding{Rule: rule}},
		}}}}
	}
	// mimics intent.Emits for the two names under test (the real predicate is unit-tested in the intent pkg)
	known := func(name string) bool { return name == "intent/module-missing" }
	run := func(rule string, k func(string) bool) Outcome {
		return runBackground(RunParams{Model: check.NewModel(oneDesign()), Catalog: check.DefaultCatalog(),
			Manifest: man(rule), Design: "d", IntentRuleKnown: k}).Areas[0].Items[0].Outcome
	}
	if got := run("intent/power-sequence", known); got != NotAutomated {
		t.Errorf("pre-bound unshipped intent rule: got %s, want not-automated", got)
	}
	if got := run("intent/module-missing", known); got != NeedsDesignIntent {
		t.Errorf("real undeclared intent rule: got %s, want needs-design-intent", got)
	}
	// nil predicate: the unshipped name falls back to the prefix-only behavior (needs-design-intent).
	if got := run("intent/power-sequence", nil); got != NeedsDesignIntent {
		t.Errorf("nil IntentRuleKnown: got %s, want needs-design-intent (unchanged behavior)", got)
	}
}

// TestCapabilityGatedNotApplicable covers WS3-096. Each rule here needs a source-format capability.
// When the design lacks it, the rule reads not-applicable with a reason, not a silent pass. The SAME
// rule on a format that supplies the capability evaluates live, and here it fires.
// power-input-not-driven needs design.types_power_out, and EDIF/IPC record no power_out.
// unconnected-pin needs the no-connect channel, and EDIF has none.
func TestCapabilityGatedNotApplicable(t *testing.T) {
	item := func(rule string) Manifest {
		return Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
			{ID: "x", Title: rule, Binding: Binding{Rule: rule}},
		}}}}
	}
	run := func(man Manifest, d *ir.Design) ItemResult {
		return runBackground(RunParams{Model: check.NewModel(d), Catalog: check.DefaultCatalog(), Manifest: man, Design: "d"}).Areas[0].Items[0]
	}
	cases := []struct {
		rule        string
		edif, kicad *ir.Design
	}{
		{"power-input-not-driven", powerInDesign("edif-2.0.0"), powerInDesign("kicad-sch")},
		{"unconnected-pin", unwiredPinDesign("edif-2.0.0", false), unwiredPinDesign("kicad-sch", true)},
	}
	for _, c := range cases {
		man := item(c.rule)
		if got := run(man, c.edif); got.Outcome != NotApplicable || got.Note == "" {
			t.Errorf("%s on EDIF: got (%s, %q), want (not-applicable, non-empty reason)", c.rule, got.Outcome, got.Note)
		}
		if got := run(man, c.kicad); got.Outcome != Fail {
			t.Errorf("%s on KiCad: got %s, want fail (the rule evaluates live)", c.rule, got.Outcome)
		}
	}
}

// powerInDesign is a one-part design with a single POWER_IN pin on an otherwise-empty net, so
// power-input-not-driven fires wherever the source format types power outputs. The source format is the
// only variable. On EDIF the rule is capability-gated, on KiCad it evaluates and fires.
func powerInDesign(format string) *ir.Design {
	return &ir.Design{
		SourceFormat: format,
		Libraries: []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{
			Name: "IC",
			Pins: []*ir.Pin{{Name: "VDD", Designator: "1", Direction: ir.PinDirection_PIN_DIRECTION_POWER_IN}},
		}}}},
		Components: []*ir.Component{{
			RefDes:   "U1",
			Sections: []*ir.ComponentSection{{PartRef: "IC", LibraryRef: "lib"}},
			Prov:     &ir.Provenance{SourceFile: "t"},
		}},
		Nets: []*ir.Net{{
			Name:        "VCC",
			Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}},
			Prov:        &ir.Provenance{SourceFile: "t"},
		}},
	}
}

// unwiredPinDesign is a one-part design whose single INPUT pin is on no net. When channel is set, a
// no-connect-marker net enables the design's no-connect channel, as a KiCad export would. Then
// unconnected-pin evaluates and fires. Without the marker net, as in an EDIF netlist, the channel is
// absent and the rule is capability-gated.
func unwiredPinDesign(format string, channel bool) *ir.Design {
	d := &ir.Design{
		SourceFormat: format,
		Libraries: []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{
			Name: "IC",
			Pins: []*ir.Pin{{Name: "IN", Designator: "1", Direction: ir.PinDirection_PIN_DIRECTION_INPUT}},
		}}}},
		Components: []*ir.Component{{
			RefDes:   "U1",
			Sections: []*ir.ComponentSection{{PartRef: "IC", LibraryRef: "lib"}},
			Prov:     &ir.Provenance{SourceFile: "t"},
		}},
	}
	if channel {
		d.Nets = []*ir.Net{{Name: "unconnected-(U2-Pad1)", Attributes: map[string]string{netgraph.AttrNoConnect: "true"}, Prov: &ir.Provenance{SourceFile: "t"}}}
	}
	return d
}

// debugDesign is oneDesign plus a J-prefixed connector whose description marks it a JTAG/debug
// connector, so ComponentClass classifies it test_connector (WS3-066).
func debugDesign() *ir.Design {
	d := oneDesign()
	d.Components = append(d.Components, &ir.Component{
		RefDes:     "J1",
		Attributes: map[string]string{"Description": "JTAG debug connector"},
		Prov:       &ir.Provenance{SourceFile: "t"},
	})
	return d
}

// TestPresentBinding covers WS3-075, the "a debug connector must be on the board" primitive. A
// present: binding reads pass when a component of the class exists. It reads fail, with one
// design-level finding, when none does. It is never not-applicable, because the component-class tier
// is always available.
func TestPresentBinding(t *testing.T) {
	man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
		{ID: "debug", Title: "debug interface available", Binding: Binding{Present: &PresentBinding{Class: "test_connector"}}},
	}}}}

	// A design carrying a debug connector -> pass, no findings.
	rep := runBackground(RunParams{Model: check.NewModel(debugDesign()), Catalog: check.DefaultCatalog(), Manifest: man, Design: "d"})
	if got := rep.Areas[0].Items[0]; got.Outcome != Pass || len(got.Findings) != 0 {
		t.Fatalf("with a test_connector: want pass/no-findings, got %s / %+v", got.Outcome, got.Findings)
	}

	// A design with no debug connector -> fail with exactly one design-level finding.
	rep = runBackground(RunParams{Model: check.NewModel(oneDesign()), Catalog: check.DefaultCatalog(), Manifest: man, Design: "d"})
	got := rep.Areas[0].Items[0]
	if got.Outcome != Fail || len(got.Findings) != 1 {
		t.Fatalf("without a test_connector: want fail/one-finding, got %s / %+v", got.Outcome, got.Findings)
	}
	if f := got.Findings[0]; f.Rule != "present/test_connector" || check.EntityRef(f.Subject) != "test_connector" {
		t.Errorf("finding = %+v, want rule=present/test_connector subject=test_connector", f)
	}
}

// TestPresentBindingHasClass (WS10-016) pins that present: matches via HasClass, not the
// most-specific keyword class. A family tag (an LED is a diode) and a datasheet-enriched class (a
// smart high-side switch keyword-classes `ic` but its datasheet declares `efuse`, WS10-013) both
// satisfy the item. The datasheet class pass produces the `ic`+`efuse` set. ComponentClass is still
// `ic` (never promoted), so a ComponentClass== test would miss it and the datasheet-seeded efuse
// would be invisible.
func TestPresentBindingHasClass(t *testing.T) {
	d := &ir.Design{
		Components: []*ir.Component{
			// keyword class ic, datasheet-enriched with efuse (efuse is not a most-specific keyword class).
			{RefDes: "U1", DeviceClasses: classify.Tags("ic", "efuse"), Prov: &ir.Provenance{SourceFile: "t"}},
			// most-specific led, family tag diode.
			{RefDes: "D1", DeviceClasses: classify.Tags("led", "diode"), Prov: &ir.Provenance{SourceFile: "t"}},
		},
		Nets: []*ir.Net{{Name: "SIG", Prov: &ir.Provenance{SourceFile: "t"},
			Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}}}},
	}
	for _, cl := range []string{"efuse", "diode"} {
		man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
			{ID: cl, Title: cl + " present", Binding: Binding{Present: &PresentBinding{Class: cl}}},
		}}}}
		got := runBackground(RunParams{Model: check.NewModel(d), Catalog: check.DefaultCatalog(), Manifest: man, Design: "d"}).Areas[0].Items[0]
		if got.Outcome != Pass {
			t.Errorf("present:{class:%s}: want pass (HasClass matches a non-most-specific tag), got %s / %+v", cl, got.Outcome, got.Findings)
		}
	}
	// A class on no component still fails, so present: is not vacuously passing.
	man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
		{ID: "cap", Title: "cap present", Binding: Binding{Present: &PresentBinding{Class: "capacitor"}}},
	}}}}
	if got := runBackground(RunParams{Model: check.NewModel(d), Catalog: check.DefaultCatalog(), Manifest: man, Design: "d"}).Areas[0].Items[0]; got.Outcome != Fail {
		t.Errorf("present:{class:capacitor} on a design with none: want fail, got %s", got.Outcome)
	}
}

// TestRunOutcomes exercises all four outcomes with core rules, so it needs no profile registration.
// A firing rule reads fail. An inline query with no match reads pass. A board rule on a netlist reads
// not applicable. An item with no binding reads not automated, and so does an item naming a rule that
// has not shipped.
func TestRunOutcomes(t *testing.T) {
	man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
		{ID: "fail", Title: "single pin", Binding: Binding{Rule: "single-pin-net"}},
		{ID: "pass", Title: "no forbidden part", Binding: Binding{Query: &QueryBinding{
			Match: `component.mpn(?r, "NOPE") => ?r`, Subject: "r", Message: "{r} forbidden"}}},
		{ID: "na", Title: "track width", Binding: Binding{Rule: "track-width"}},
		{ID: "auto", Title: "manual thing"},
		{ID: "ghost", Title: "future rule", Binding: Binding{Rule: "does-not-exist-yet"}},
	}}}}

	rep := runBackground(RunParams{Model: check.NewModel(oneDesign()), Catalog: check.DefaultCatalog(), Manifest: man, Design: "d"})
	got := map[string]Outcome{}
	for _, a := range rep.Areas {
		for _, it := range a.Items {
			got[it.Item.ID] = it.Outcome
		}
	}
	want := map[string]Outcome{
		"fail": Fail, "pass": Pass, "na": NotApplicable, "auto": NotAutomated, "ghost": NotAutomated,
	}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("item %q: want %s, got %s", id, w, got[id])
		}
	}
	if tl := rep.Tally(); tl.Fail != 1 || tl.Pass != 1 || tl.NotApplicable != 1 || tl.NotAutomated != 2 {
		t.Errorf("tally: %s", tl)
	}
}

// A not-automated item's Note (why it is not automated) renders in the report; a failing item still
// shows its findings, not its note.
func TestReportRendersNote(t *testing.T) {
	man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
		{ID: "planned", Title: "voltage compat", Note: "needs a datasheet param rule (WS3-036)",
			Binding: Binding{Rule: "rail-nominal-out-of-recommended"}},
		{ID: "fail", Title: "single pin", Note: "should not show for a fail",
			Binding: Binding{Rule: "single-pin-net"}},
	}}}}
	md := RenderMarkdown(runBackground(RunParams{Model: check.NewModel(oneDesign()), Catalog: check.DefaultCatalog(), Manifest: man, Design: "d"}))
	if !strings.Contains(md, "needs a datasheet param rule (WS3-036)") {
		t.Errorf("not-automated note should render:\n%s", md)
	}
	if strings.Contains(md, "should not show for a fail") {
		t.Errorf("a fail row should show findings, not its note:\n%s", md)
	}
}

// The coverage rollup summarizes a run per area. Automated counts the items whose binding resolved
// (pass + fail + n/a), and not-automated counts the rest.
func TestCoverageRollup(t *testing.T) {
	man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
		{ID: "fail", Title: "single pin", Binding: Binding{Rule: "single-pin-net"}},
		{ID: "na", Title: "track width", Binding: Binding{Rule: "track-width"}},
		{ID: "auto", Title: "manual"},
		{ID: "ghost", Title: "future", Binding: Binding{Rule: "nope"}},
	}}}}
	md := RenderCoverageMarkdown(runBackground(RunParams{Model: check.NewModel(oneDesign()), Catalog: check.DefaultCatalog(), Manifest: man, Design: "d"}))
	for _, want := range []string{
		// 2 covered, but only 1 ANSWERED, because the not-applicable item has a rule and no inputs.
		// That is the gap between the two axes.
		"**2 of 4 covered**, **1 answered** (0 pass, 1 fail, 1 n/a; 2 not-automated)",
		"| A | 2/4 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 1 | 2 |",
		"| **Total** | 2/4 | 0 | 1 | 0 | 0 | 0 | 0 | 0 | 1 | 2 |",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("coverage missing %q\n%s", want, md)
		}
	}
}

// A failing item with more than maxDetailFindings findings renders a capped summary, the first few
// findings plus "(+N more)", not the full dump. On the real schematic the esd item fails on 250+ nets,
// which made one unreadable 100KB table cell.
func TestReportCapsFindings(t *testing.T) {
	var fs []check.Finding
	for i := range 10 {
		fs = append(fs, check.Finding{Subject: check.Entity{Kind: check.KindNet, Ref: "NET_" + string(rune('A'+i))}, Rule: "esd-protection", Message: "no ESD device"})
	}
	rep := Report{Manifest: "t", Areas: []AreaResult{{Area: Area{Name: "A"}, Items: []ItemResult{
		{Item: Item{ID: "esd", Title: "ESD"}, Outcome: Fail, Findings: fs},
	}}}}
	md := RenderMarkdown(rep)
	if !strings.Contains(md, "(+7 more)") {
		t.Errorf("capped summary should note the remaining findings:\n%s", md)
	}
	// The first maxDetailFindings show; the rest do not.
	for _, want := range []string{"NET_A", "NET_B", "NET_C"} {
		if !strings.Contains(md, want) {
			t.Errorf("first %d findings should render, missing %q:\n%s", maxDetailFindings, want, md)
		}
	}
	if strings.Contains(md, "NET_D") {
		t.Errorf("findings past the cap should not render:\n%s", md)
	}
}

// A scoped binding (WS3-058) keeps only the bound rule's findings on the named interface's nets. It
// reads not-applicable when EVERY named interface is absent. single-pin-net fires on SIG_A and SIG_B.
// IFACE owns SIG_A, and IFACE2 owns SIG_B. Scoping to one interface leaves its net. Scoping to a span
// of interfaces unions their nets. Scoping to a span where any interface is present still runs.
// Scoping to a span where all are absent reads not-applicable rather than a whole-design fail.
func TestScopedBindingFiltersAndPresence(t *testing.T) {
	d := &ir.Design{
		Components: []*ir.Component{{RefDes: "U1", Prov: &ir.Provenance{SourceFile: "t"}}},
		Nets: []*ir.Net{
			{Name: "SIG_A", Prov: &ir.Provenance{SourceFile: "t"}, Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}}},
			{Name: "SIG_B", Prov: &ir.Provenance{SourceFile: "t"}, Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "2"}}},
		},
	}
	man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
		{ID: "scoped", Title: "iface", Binding: Binding{Rule: "single-pin-net", Scope: ScopeBinding{Profiles: []string{"IFACE"}}}},
		{ID: "absent", Title: "gone", Binding: Binding{Rule: "single-pin-net", Scope: ScopeBinding{Profiles: []string{"GONE"}}}},
		{ID: "span", Title: "both buses", Binding: Binding{Rule: "single-pin-net", Scope: ScopeBinding{Profiles: []string{"IFACE", "IFACE2"}}}},
		{ID: "bothgone", Title: "all absent", Binding: Binding{Rule: "single-pin-net", Scope: ScopeBinding{Profiles: []string{"GONE", "GONE2"}}}},
		{ID: "onepresent", Title: "one present", Binding: Binding{Rule: "single-pin-net", Scope: ScopeBinding{Profiles: []string{"GONE", "IFACE"}}}},
	}}}}
	present := func(name string) (Presence, bool) {
		switch name {
		case "IFACE", "IFACE2":
			return IfacePresent, true
		case "GONE", "GONE2":
			return IfaceAbsent, true
		}
		return IfaceAbsent, false
	}
	scope := func(name string) map[string]bool {
		switch name {
		case "IFACE":
			return map[string]bool{"SIG_A": true}
		case "IFACE2":
			return map[string]bool{"SIG_B": true}
		}
		return map[string]bool{}
	}
	rep := runBackground(RunParams{Model: check.NewModel(d), Catalog: check.DefaultCatalog(), Manifest: man, Design: "d", Present: present, Scope: scope})
	items := map[string]ItemResult{}
	for _, it := range rep.Areas[0].Items {
		items[it.Item.ID] = it
	}
	if got := items["scoped"]; got.Outcome != Fail || len(got.Findings) != 1 || check.EntityRef(got.Findings[0].Subject) != "SIG_A" {
		t.Errorf("scoped item: want Fail on SIG_A only, got %s findings=%+v", got.Outcome, got.Findings)
	}
	if got := items["absent"].Outcome; got != NotApplicable {
		t.Errorf("scoped-to-absent item: want not-applicable, got %s", got)
	}
	if got := items["span"]; got.Outcome != Fail || len(got.Findings) != 2 {
		t.Errorf("span item: want Fail on both nets (union), got %s findings=%+v", got.Outcome, got.Findings)
	}
	if got := items["bothgone"].Outcome; got != NotApplicable {
		t.Errorf("span all-absent: want not-applicable, got %s", got)
	}
	if got := items["onepresent"]; got.Outcome != Fail || len(got.Findings) != 1 || check.EntityRef(got.Findings[0].Subject) != "SIG_A" {
		t.Errorf("span one-present: want Fail on the present bus's net only, got %s findings=%+v", got.Outcome, got.Findings)
	}
}

// A COMPONENT-subject rule can be scoped per interface (WS3-083). duplicate-ref-des fires on U1 and
// U2. The interface owns U1 only, so a component-scoped binding keeps U1's finding and drops U2's. A
// net-only scope (nil CompScope) would drop BOTH and hollow-pass. An absent interface is still
// not-applicable via presence, before any filtering.
func TestComponentScopedBinding(t *testing.T) {
	collision := func(ref string) *ir.RefDesCollision {
		return &ir.RefDesCollision{RefDes: ref, Instances: []*ir.Provenance{{SourceFile: "t"}, {SourceFile: "t"}}}
	}
	d := &ir.Design{
		Components: []*ir.Component{
			{RefDes: "U1", Prov: &ir.Provenance{SourceFile: "t"}},
			{RefDes: "U2", Prov: &ir.Provenance{SourceFile: "t"}},
		},
		// A real reader records Supplied alongside the result. Without it duplicate-ref-des gates to
		// not-applicable. That gate is the point of agni issue 309.
		InputDiagnostics: &ir.InputDiagnostics{
			RefDesCollisions: []*ir.RefDesCollision{collision("U1"), collision("U2")},
			Supplied:         []string{"ref_des_collisions"},
		},
	}
	man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
		{ID: "scoped", Title: "iface parts", Binding: Binding{Rule: "duplicate-ref-des", Scope: ScopeBinding{Profiles: []string{"IFACE"}}}},
		{ID: "absent", Title: "gone", Binding: Binding{Rule: "duplicate-ref-des", Scope: ScopeBinding{Profiles: []string{"GONE"}}}},
	}}}}
	present := func(name string) (Presence, bool) {
		switch name {
		case "IFACE":
			return IfacePresent, true
		case "GONE":
			return IfaceAbsent, true
		}
		return IfaceAbsent, false
	}
	compScope := func(name string) map[string]bool {
		if name == "IFACE" {
			return map[string]bool{"U1": true}
		}
		return map[string]bool{}
	}
	rep := runBackground(RunParams{Model: check.NewModel(d), Catalog: check.DefaultCatalog(), Manifest: man, Design: "d", Present: present, CompScope: compScope})
	items := map[string]ItemResult{}
	for _, it := range rep.Areas[0].Items {
		items[it.Item.ID] = it
	}
	if got := items["scoped"]; got.Outcome != Fail || len(got.Findings) != 1 || check.EntityRef(got.Findings[0].Subject) != "U1" {
		t.Errorf("component-scoped item: want Fail on U1 only, got %s findings=%+v", got.Outcome, got.Findings)
	}
	if got := items["absent"].Outcome; got != NotApplicable {
		t.Errorf("component-scoped-to-absent item: want not-applicable, got %s", got)
	}
}

// reqRule is a stand-in for one requirement's compiled rule, tagged with the interface and the
// requirement type the way profiles.Compile stamps them, and firing a fixed finding set. review is
// decoupled from stdlib/profiles by design, so its unit tests describe the CONTRACT (these two tags)
// rather than importing the compiler; the CLI test drives the real profile end to end.
func reqRule(profile, requirement string, subjects ...string) *check.Rule {
	return &check.Rule{
		Name:     requirement,
		Severity: "warning",
		Summary:  requirement,
		Tags:     map[string]string{profileTagName: profile, profileTagRequirement: requirement},
		Eval: check.FailuresOnly(func(context.Context, check.Model) []check.Finding {
			var fs []check.Finding
			for _, s := range subjects {
				fs = append(fs, check.Finding{Subject: check.Entity{Kind: check.KindNet, Ref: s}, Rule: requirement, Message: requirement})
			}
			return fs
		}),
	}
}

// TestProfileRequirementSelector covers WS3-115. An item may bind ONE requirement of a profile, so
// adding a requirement to that profile cannot re-score the items already bound to it.
//
// The oracle is the pair of clean requirements. Under union semantics they share the profile's whole
// compiled set, so the moment a THIRD requirement finds a real defect all three items fail and two of
// them report a defect they do not describe. Selected, each is answered by its own rule and nothing
// else, while the unselected item keeps the union verdict byte-for-byte.
func TestProfileRequirementSelector(t *testing.T) {
	cat, err := check.NewCatalog(check.NewSource("iface", []*check.Rule{
		reqRule("BUS", "termination"), // clean
		reqRule("BUS", "signal-dangling"),
		reqRule("BUS", "esd", "BUS_H", "BUS_L"), // the newly added requirement, and it finds a real defect
	}))
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
		{ID: "union", Title: "whole bus", Binding: Binding{Profile: "BUS"}},
		{ID: "term", Title: "termination strategy", Binding: Binding{Profile: "BUS", Requirement: "termination"}},
		{ID: "dangle", Title: "TXD routing", Binding: Binding{Profile: "BUS", Requirement: "signal-dangling"}},
		{ID: "esd", Title: "ESD protection", Binding: Binding{Profile: "BUS", Requirement: "esd"}},
		{ID: "undeclared", Title: "load dump", Binding: Binding{Profile: "BUS", Requirement: "not-a-requirement"}},
		{ID: "absent", Title: "ESD on a bus that is not here", Binding: Binding{Profile: "GONE", Requirement: "esd"}},
		{ID: "unsat", Title: "ESD on an unannotated host", Binding: Binding{Profile: "UNSAT", Requirement: "esd"}},
	}}}}
	present := func(name string) (Presence, bool) {
		switch name {
		case "BUS":
			return IfacePresent, true
		case "GONE":
			return IfaceAbsent, true
		case "UNSAT":
			return IfaceHostUnsatisfied, true
		}
		return IfaceAbsent, false
	}
	rep := runBackground(RunParams{Model: check.NewModel(oneDesign()), Catalog: cat, Manifest: man, Design: "d", Present: present})
	items := map[string]ItemResult{}
	for _, it := range rep.Areas[0].Items {
		items[it.Item.ID] = it
	}
	// Unselected: the union unchanged, which is every rule the profile compiles, including the new one.
	if got := items["union"]; got.Outcome != Fail || len(got.Findings) != 2 {
		t.Errorf("unselected binding: want fail with the esd findings (union semantics), got %s findings=%+v", got.Outcome, got.Findings)
	}
	// Selected: answered by its own requirement only. The union poisons these two.
	for _, id := range []string{"term", "dangle"} {
		if got := items[id]; got.Outcome != Pass {
			t.Errorf("item %q selects a clean requirement: want pass, got %s findings=%+v", id, got.Outcome, got.Findings)
		}
	}
	if got := items["esd"]; got.Outcome != Fail || len(got.Findings) != 2 {
		t.Errorf("item selecting the firing requirement: want fail with 2 findings, got %s findings=%+v", got.Outcome, got.Findings)
	}
	// A requirement the profile does not declare resolves to no rule, so not-automated and never a
	// pass.
	if got := items["undeclared"].Outcome; got != NotAutomated {
		t.Errorf("undeclared requirement: want not-automated, got %s", got)
	}
	// The presence gate is the reason to select a requirement instead of binding its rule by name, so
	// it must still fire ahead of resolution for a selected item.
	if got := items["absent"].Outcome; got != NotApplicable {
		t.Errorf("selected requirement on an absent interface: want not-applicable, got %s", got)
	}
	if got := items["unsat"].Outcome; got != NotAutomated {
		t.Errorf("selected requirement on a host-unsatisfied interface: want not-automated, got %s", got)
	}
}

// filterToScope keeps a net finding whose net is in scope and a component finding whose subject is in
// scope, and drops out-of-scope subjects of either kind. The pin here names no part or net the scope
// holds, so it drops too. TestAScopedItemKeepsAPinOnItsOwnPart covers a pin that is in scope.
func TestFilterToScope(t *testing.T) {
	fs := []check.Finding{
		{Subject: check.Entity{Kind: check.KindNet, Ref: "SIG_A"}},
		{Subject: check.Entity{Kind: check.KindNet, Ref: "SIG_X"}},
		{Subject: check.Entity{Kind: check.KindComponent, Ref: "U1"}},
		{Subject: check.Entity{Kind: check.KindComponent, Ref: "U9"}},
		{Subject: check.Entity{Kind: check.KindPin, Ref: "U1.1"}},
	}
	got := filterToScope(fs, scopeTest(check.NewModel(oneDesign()), map[string]bool{"SIG_A": true}, map[string]bool{"U1": true}))
	if len(got) != 2 {
		t.Fatalf("want 2 kept (SIG_A net + U1 component), got %d: %+v", len(got), got)
	}
	kept := map[string]bool{}
	for _, f := range got {
		kept[string(f.Subject.Kind)+":"+check.EntityRef(f.Subject)] = true
	}
	if !kept["net:SIG_A"] || !kept["component:U1"] {
		t.Errorf("want net:SIG_A and component:U1 kept, got %v", kept)
	}
	for _, drop := range []string{"net:SIG_X", "component:U9", "pin:U1.1"} {
		if kept[drop] {
			t.Errorf("%s should be dropped by the scope", drop)
		}
	}
}

func TestLoadValidation(t *testing.T) {
	cases := map[string]string{
		"missing name":           "areas: [{name: A, items: []}]",
		"no areas":               "name: t",
		"area no name":           "name: t\nareas: [{items: []}]",
		"item no id":             "name: t\nareas: [{name: A, items: [{ask: x}]}]",
		"two bindings":           "name: t\nareas: [{name: A, items: [{id: i, rule: r, profile: P}]}]",
		"present + rule":         "name: t\nareas: [{name: A, items: [{id: i, rule: r, present: {class: test_connector}}]}]",
		"present no class":       "name: t\nareas: [{name: A, items: [{id: i, present: {class: ''}}]}]",
		"query missing vars":     "name: t\nareas: [{name: A, items: [{id: i, query: {match: 'component.mpn(?r,\"X\") => ?r'}}]}]",
		"requirement no profile": "name: t\nareas: [{name: A, items: [{id: i, requirement: esd}]}]",
		"requirement on a rule":  "name: t\nareas: [{name: A, items: [{id: i, rule: r, requirement: esd}]}]",
	}
	for name, y := range cases {
		if _, err := Load(strings.NewReader(y)); err == nil {
			t.Errorf("%s: want error, got nil", name)
		}
	}
}

// TestValidateChecksRequirementsWhenAsked (agni issue 143). With WithRequirementKnown a requirement
// the hook rejects fails the manifest, naming the item. Without it nothing is checked, so a caller
// that wires no hook keeps the old behavior.
func TestValidateChecksRequirementsWhenAsked(t *testing.T) {
	man, err := Load(strings.NewReader("name: t\nareas: [{name: A, items: [{id: i, profile: CAN, requirement: terminaton}]}]"))
	if err != nil {
		t.Fatal(err)
	}
	known := func(profile, req string) bool { return profile == "CAN" && req == "termination" }
	err = Validate(man, WithRequirementKnown(known))
	if err == nil || !strings.Contains(err.Error(), `"i"`) || !strings.Contains(err.Error(), `"terminaton"`) || !strings.Contains(err.Error(), `"CAN"`) {
		t.Errorf("want an error naming the item, profile and requirement, got %v", err)
	}
	if err := Validate(man); err != nil {
		t.Errorf("with no hook the requirement is unchecked, got %v", err)
	}
	man.Areas[0].Items[0].Binding.Requirement = "termination"
	if err := Validate(man, WithRequirementKnown(known)); err != nil {
		t.Errorf("a known requirement should validate, got %v", err)
	}
}

// TestValidateRejectsMalformedValues applies Load's rules to a manifest that never saw YAML
// (WS9-050). Every case here is built as a struct. A manifest arrives that way when it comes as a
// request value. No parser ran, so Load's checks would never have fired. Without this test, the wire
// path would accept an item with two selectors and resolve one of them arbitrarily.
func TestValidateRejectsMalformedValues(t *testing.T) {
	area := func(items ...Item) []Area { return []Area{{Name: "A", Items: items}} }
	cases := map[string]Manifest{
		"missing name":           {Areas: area(Item{ID: "i"})},
		"no areas":               {Name: "t"},
		"area no name":           {Name: "t", Areas: []Area{{Items: []Item{{ID: "i"}}}}},
		"item no id":             {Name: "t", Areas: area(Item{Title: "x"})},
		"two selectors":          {Name: "t", Areas: area(Item{ID: "i", Binding: Binding{Rule: "r", Profile: "P"}})},
		"present plus rule":      {Name: "t", Areas: area(Item{ID: "i", Binding: Binding{Rule: "r", Present: &PresentBinding{Class: "test_connector"}}})},
		"present no class":       {Name: "t", Areas: area(Item{ID: "i", Binding: Binding{Present: &PresentBinding{}}})},
		"unparseable query":      {Name: "t", Areas: area(Item{ID: "i", Binding: Binding{Query: &QueryBinding{Match: "garbage(", Subject: "r", Message: "m"}}})},
		"query missing message":  {Name: "t", Areas: area(Item{ID: "i", Binding: Binding{Query: &QueryBinding{Match: "component.mpn(?r,\"X\") => ?r", Subject: "r"}}})},
		"requirement no profile": {Name: "t", Areas: area(Item{ID: "i", Binding: Binding{Requirement: "esd"}})},
		"scope with no selector": {Name: "t", Areas: area(Item{ID: "i", Binding: Binding{Scope: ScopeBinding{Profiles: []string{"CAN"}}}})},
	}
	for name, m := range cases {
		if err := Validate(m); err == nil {
			t.Errorf("%s: want error, got nil", name)
		}
	}
}

// TestValidateAcceptsValidValue is the other half. A well-formed struct passes. That includes the
// narrower fields (scope, requirement), which compose with a selector rather than counting as one.
func TestValidateAcceptsValidValue(t *testing.T) {
	m := Manifest{Name: "t", Areas: []Area{{Name: "CAN", Items: []Item{
		{ID: "1", Title: "termination", Binding: Binding{Rule: "r", Scope: ScopeBinding{Profiles: []string{"CAN"}}}},
		{ID: "2", Title: "esd", Binding: Binding{Profile: "CAN", Requirement: "esd"}},
		{ID: "3", Title: "manual"},
	}}}}
	if err := Validate(m); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestLoadValid(t *testing.T) {
	y := `
name: mini
areas:
  - name: CAN
    items:
      - {id: "1", title: termination, description: "120 ohm across CANH/CANL at both bus ends", rule: profile/can-termination-missing}
      - {id: "2", title: transceiver, }
      - {id: "3", title: ESD protection, profile: CAN, requirement: esd}
`
	m, err := Load(strings.NewReader(y))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if m.Name != "mini" || len(m.Areas) != 1 || len(m.Areas[0].Items) != 3 {
		t.Fatalf("parsed wrong: %+v", m)
	}
	if got := m.Areas[0].Items[0]; got.Title != "termination" || got.Description != "120 ohm across CANH/CANL at both bus ends" {
		t.Errorf("Title/Description round-trip: got %+v", got)
	}
	// A requirement narrows a profile binding rather than being one, so the pair is valid together.
	if got := m.Areas[0].Items[2].Binding; got.Profile != "CAN" || got.Requirement != "esd" {
		t.Errorf("profile+requirement round-trip: got %+v", got)
	}
}

// TestConventionUnmatchedRunsButDoesNotPass covers WS3-099. Take an interface whose signal
// convention is in use and whose completeness anchor is absent. On zero findings it reads
// not-automated, never pass. Unlike the host-unsatisfied verdict, this is NOT a run gate. A
// profile's secondary rules (signal-dangling, missing-pullup) gate on in_use alone. So they DO
// evaluate without the anchor, and a real finding must still read fail. That is the WS3-097
// discipline, where not-automated replaces a would-be pass, never a fail.
func TestConventionUnmatchedRunsButDoesNotPass(t *testing.T) {
	unmatched := func(string) (Presence, bool) { return IfaceConventionUnmatched, true }
	// A clean design: the bound rule finds nothing, so the only verdict available is not-automated.
	clean := &ir.Design{
		Components: []*ir.Component{{RefDes: "U1", Prov: &ir.Provenance{SourceFile: "t"}}},
		Nets: []*ir.Net{{Name: "SIG", Prov: &ir.Provenance{SourceFile: "t"},
			Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}, {ComponentRef: "U1", PinRef: "2"}}}},
	}
	man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
		{ID: "x", Title: "iface", Binding: Binding{Rule: "single-pin-net", Scope: ScopeBinding{Profiles: []string{"IF"}}}},
	}}}}
	run := func(d *ir.Design) ItemResult {
		return runBackground(RunParams{Model: check.NewModel(d), Catalog: check.DefaultCatalog(), Manifest: man,
			Design: "d", Present: unmatched}).Areas[0].Items[0]
	}
	got := run(clean)
	if got.Outcome != NotAutomated {
		t.Errorf("unanchored interface, no findings: want not-automated, got %s", got.Outcome)
	}
	if !strings.Contains(got.Note, "anchor") {
		t.Errorf("want a note naming the missing anchor, got %q", got.Note)
	}
	// oneDesign's SIG net has a single connection, so single-pin-net fires. The verdict must be fail,
	// since gating this case at the top (the host-unsatisfied shape) would have swallowed it.
	if got := run(oneDesign()); got.Outcome != Fail {
		t.Errorf("unanchored interface with a real finding: want fail, got %s", got.Outcome)
	}
}

// TestRuleBoundDatasheetItemNeedsData (WS3-095) closes the rule-side half of the WS3-097 hole.
// Before it, only an INLINE QUERY declared the datasheet symbol it joined on. Imagine a RULE-bound
// datasheet item run WITH --params, with the relevant part unseeded. Its rule could join nothing,
// found nothing, and scored a PASS. check.Available does not catch it, because it gates on the params
// TIER, which is present.
//
// The rule declares its symbols (Rule.ParamSymbols) and the runner reads them, so the item reads
// needs-data instead. The design, the catalog and the binding are identical across the three cases and
// the ONLY variable is which symbol the part seeds.
func TestRuleBoundDatasheetItemNeedsData(t *testing.T) {
	d := &ir.Design{
		Components: []*ir.Component{{RefDes: "U1", Mpn: "ACME-1", Prov: &ir.Provenance{SourceFile: "t"}}},
		Nets:       []*ir.Net{{Name: "N", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}}, Prov: &ir.Provenance{SourceFile: "t"}}},
	}
	// A datasheet rule that never fires, so the outcome turns purely on whether its symbol is seeded.
	silent := &check.Rule{
		Name: "sizing", Severity: "error", Summary: "s",
		Reads: []string{"param.output_current"}, ParamSymbols: []string{"IOUT"},
		Eval: check.FailuresOnly(func(context.Context, check.Model) []check.Finding { return nil }),
	}
	// The same rule, firing, to prove a real defect is never masked as needs-data.
	loud := &check.Rule{
		Name: "sizing", Severity: "error", Summary: "s",
		Reads: []string{"param.output_current"}, ParamSymbols: []string{"IOUT"},
		Eval: check.FailuresOnly(func(context.Context, check.Model) []check.Finding {
			return []check.Finding{{Subject: check.Entity{Kind: check.KindNet, Ref: "N"}, Message: "over budget"}}
		}),
	}
	man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
		{ID: "18", Title: "regulator output ratings", Binding: Binding{Rule: "sz/sizing"}},
	}}}}
	run := func(r *check.Rule, seededSym string) ItemResult {
		provider := param.ProviderFunc(func(mpn string) *parampb.PartSpec {
			if mpn == "ACME-1" {
				return &parampb.PartSpec{Mpn: "ACME-1", Parameters: []*parampb.Parameter{{Symbol: seededSym}}}
			}
			return nil
		})
		m := check.NewModel(d, check.WithParamProvider(provider))
		cat := check.CatalogWith(check.NewSource("sz", []*check.Rule{r}))
		return runBackground(RunParams{Model: m, Catalog: cat, Manifest: man, Design: "d"}).Areas[0].Items[0]
	}
	if got := run(silent, "IOUT"); got.Outcome != Pass {
		t.Errorf("symbol seeded, rule silent: got (%s, %q), want pass", got.Outcome, got.Note)
	}
	if got := run(silent, "VDD"); got.Outcome != NeedsData || got.Note == "" {
		t.Errorf("symbol unseeded (only VDD present): got (%s, %q), want (needs-data, non-empty reason)", got.Outcome, got.Note)
	}
	if got := run(loud, "VDD"); got.Outcome != Fail {
		t.Errorf("rule fires: got %s, want fail (a real finding is never masked as needs-data)", got.Outcome)
	}
	// A rule that declares NO symbols is unaffected, because the gate applies only where a
	// datasheet dependency is declared, so every existing netlist-rule item keeps its behavior.
	plain := &check.Rule{Name: "sizing", Severity: "error", Summary: "s", Eval: check.FailuresOnly(func(context.Context, check.Model) []check.Finding { return nil })}
	if got := run(plain, "VDD"); got.Outcome != Pass {
		t.Errorf("rule with no declared symbols: got %s, want pass (gate must not over-reach)", got.Outcome)
	}
}

// TestInconclusiveNeverReadsPass (agni issue 74) is the end-to-end proof for the inconclusive
// primitive. A rule that RAN, had everything it needed, and could not decide about a subject must
// not give its bound item a pass.
//
// It is checked here rather than only in the rule package because the damage is invisible one layer
// down. A rule emitting an inconclusive finding looks fine in isolation; the defect is the REPORT
// saying "pass" for a question nothing answered, and only the runner can get that wrong.
//
// The two cases form a pair. The same design and manifest, with only the finding's Inconclusive
// flag differing, must produce two different outcomes and never pass in either. A real defect must
// still read fail, so the new branch cannot be masking failures.
func TestInconclusiveNeverReadsPass(t *testing.T) {
	d := &ir.Design{
		Components: []*ir.Component{{RefDes: "U1", Prov: &ir.Provenance{SourceFile: "t"}}},
		Nets:       []*ir.Net{{Name: "RST", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}}, Prov: &ir.Provenance{SourceFile: "t"}}},
	}
	ruleEmitting := func(f check.Finding) *check.Rule {
		return &check.Rule{
			Name:     "probe",
			Severity: "warning",
			Summary:  "s",
			Eval:     check.FailuresOnly(func(context.Context, check.Model) []check.Finding { return []check.Finding{f} }),
		}
	}
	run := func(r *check.Rule) ItemResult {
		man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{
			{ID: "1", Title: "reset polarity", Binding: Binding{Rule: "probe"}},
		}}}}
		cat, err := check.NewCatalog(check.NewSource("", []*check.Rule{r}))
		if err != nil {
			t.Fatal(err)
		}
		return runBackground(RunParams{Model: check.NewModel(d), Catalog: cat, Manifest: man, Design: "d"}).Areas[0].Items[0]
	}

	undecided := run(ruleEmitting(check.Finding{Subject: check.Entity{Kind: check.KindNet, Ref: "RST"}, Message: "cannot tell", Inconclusive: true}))
	if undecided.Outcome != Inconclusive {
		t.Errorf("an undecided subject: got %s, want inconclusive", undecided.Outcome)
	}
	if undecided.Outcome == Pass {
		t.Error("an unanswered question must never read pass; that is the defect this outcome exists to remove")
	}
	if !strings.Contains(undecided.Note, "RST") {
		t.Errorf("the note must name the subject the check gave up on, got %q", undecided.Note)
	}

	defect := run(ruleEmitting(check.Finding{Subject: check.Entity{Kind: check.KindNet, Ref: "RST"}, Message: "wrong"}))
	if defect.Outcome != Fail {
		t.Errorf("a real defect: got %s, want fail (the new branch must not mask failures)", defect.Outcome)
	}
}

// TestInconclusiveCountsAsCoveredNotPassing pins that an inconclusive item HAS a mechanism, so it
// counts toward Covered() exactly like needs-data and needs-design-intent. Scoring it not-automated
// would understate coverage and hide that a check exists; scoring it pass is the defect. It is
// covered and unresolved.
func TestInconclusiveCountsAsCoveredNotPassing(t *testing.T) {
	var tal Tally
	tal.add(Inconclusive) // add increments Total itself
	if tal.Covered() != 1 {
		t.Errorf("Covered() = %d, want 1 (a mechanism exists and ran)", tal.Covered())
	}
	if tal.Pass != 0 {
		t.Errorf("Pass = %d, want 0", tal.Pass)
	}
	if tal.Inconclusive != 1 {
		t.Errorf("Inconclusive = %d, want 1", tal.Inconclusive)
	}
}

// The needs-data verdict already knew which parts were missing which symbol; it flattened that into
// a sentence and threw the structure away. Keeping the structure makes the outcome actionable.
func TestNeedsDataCarriesUnmetDependencies(t *testing.T) {
	d := &ir.Design{
		Components: []*ir.Component{
			{RefDes: "U1", Mpn: "ACME-1", Prov: &ir.Provenance{SourceFile: "t"}},
			{RefDes: "U2", Mpn: "ACME-1", Prov: &ir.Provenance{SourceFile: "t"}},
		},
		Nets: []*ir.Net{{Name: "N", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}}, Prov: &ir.Provenance{SourceFile: "t"}}},
	}
	q := &QueryBinding{Match: `net.pin_count(?n, ?c), ?c > 1000000 => ?n`, Subject: "n", Kind: check.KindNet, Message: "x", ParamSymbol: "IOUT"}
	man := Manifest{Name: "t", Areas: []Area{{Name: "A", Items: []Item{{ID: "23", Title: "UVLO", Binding: Binding{Query: q}}}}}}
	run := func(seededSym string) ItemResult {
		provider := param.ProviderFunc(func(mpn string) *parampb.PartSpec {
			if mpn == "ACME-1" {
				return &parampb.PartSpec{Mpn: "ACME-1", Manufacturer: "MakerCo", Parameters: []*parampb.Parameter{{Symbol: seededSym}}}
			}
			return nil
		})
		return runBackground(RunParams{Model: check.NewModel(d, check.WithParamProvider(provider)),
			Catalog: check.DefaultCatalog(), Manifest: man, Design: "d"}).Areas[0].Items[0]
	}

	blocked := run("OTHER")
	if blocked.Outcome != NeedsData {
		t.Fatalf("outcome = %q, want needs-data", blocked.Outcome)
	}
	if len(blocked.Unmet) != 1 {
		t.Fatalf("want one dependency for the one unseeded part, got %+v", blocked.Unmet)
	}
	if got := blocked.Unmet[0]; got.MPN != "ACME-1" || got.Symbol != "IOUT" || got.SpecAbsent {
		t.Errorf("dependency = %+v, want ACME-1 / IOUT with a spec present", got)
	}
	if blocked.Note == "" {
		t.Error("the human sentence must survive alongside the structured form, not be replaced by it")
	}

	// Seeding the symbol removes both the verdict and the dependency.
	if seeded := run("IOUT"); seeded.Outcome == NeedsData || len(seeded.Unmet) != 0 {
		t.Errorf("a seeded symbol must leave no gap: outcome %q, unmet %+v", seeded.Outcome, seeded.Unmet)
	}
}

// runBackground is Run for a test, which has no context to cancel and so no error to handle.
func runBackground(p RunParams) Report {
	rep, err := Run(context.Background(), p)
	if err != nil {
		panic(err) // a background context is never done
	}
	return rep
}
