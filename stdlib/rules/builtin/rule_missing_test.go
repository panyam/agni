package builtin

import (
	"context"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/review"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// A datasheet rule that can't judge a part for want of a value names the part and the symbols it
// looked for, as the rail rules do, so a review lists it as the item's unmet dependency (agni issue
// 2507).

// missingOf runs rule and answers the verdict on subject ref, which must be NotConsidered.
func missingOf(t *testing.T, rule *check.Rule, m check.Model, ref string) *check.UnmetDependency {
	t.Helper()
	for _, v := range check.RunVerdictsBackground(m, []*check.Rule{rule}) {
		for _, s := range v.Subjects {
			if s.Ref != ref {
				continue
			}
			if v.Outcome != check.NotConsidered {
				t.Fatalf("%s on %s: %v, want NotConsidered", rule.Name, ref, v.Outcome)
			}
			return v.Missing
		}
	}
	t.Fatalf("%s gave %s no verdict", rule.Name, ref)
	return nil
}

func TestCapVoltageNamesTheCapItCouldNotJudge(t *testing.T) {
	// An unseeded cap is a spec to find.
	got := missingOf(t, capVoltage, check.NewModel(capDesign("+10V", "GRM155R61H104KE14D"), check.WithParamProvider(param.ParamSet{})), "C1")
	if got == nil || got.MPN != "GRM155R61H104KE14D" || !got.SpecAbsent || got.Symbol != "VDC/VR/VRATED/WV" {
		t.Errorf("unseeded cap's Missing = %+v; want the part, spec absent, the rated-voltage symbols", got)
	}
	// A seeded cap stating no rated voltage is one fact to find in a datasheet already read.
	s := capSpec("DEMO-CAP-6V3", 6.3)
	s.Parameters[0].Symbol, s.Parameters[0].Name = "ESR", "Equivalent Series Resistance"
	got = missingOf(t, capVoltage, check.NewModel(capDesign("+10V", "DEMO-CAP-6V3"), check.WithParamProvider(param.ParamSet{"DEMO-CAP-6V3": s})), "C1")
	if got == nil || got.SpecAbsent || got.Manufacturer != "Acme" {
		t.Errorf("rowless cap's Missing = %+v; want the seeded spec's maker, spec present", got)
	}
	// The datasheet tier is asked for the rated voltage, so a run can derive it.
	if !hasSymbol(capVoltage.ParamSymbols, "VDC") {
		t.Errorf("cap-voltage declares %v; want the rated-voltage symbols", capVoltage.ParamSymbols)
	}
}

func TestPinRulesNameATerminalWithNoComparableRow(t *testing.T) {
	spec := xlatSpec("ACME-XLAT")
	// VCCB has no rows at all, so neither rule has a limit for it.
	var keep []*parampb.Parameter
	for _, p := range spec.Parameters {
		if p.GetSymbol() != "VCCB" {
			keep = append(keep, p)
		}
	}
	spec.Parameters = keep
	m := check.NewModel(xlatDesign("ACME-XLAT", "+3V3", "+5V"), check.WithParamProvider(param.ParamSet{"ACME-XLAT": spec}))
	for _, rule := range []*check.Rule{pinExceedsAbsMax, pinOutOfRecommended} {
		var got *check.UnmetDependency
		for _, v := range check.RunVerdictsBackground(m, []*check.Rule{rule}) {
			if v.Subjects[0].Pin == "14" {
				got = v.Missing
			}
			if v.Subjects[0].Pin == "1" && v.Missing != nil {
				t.Errorf("%s: the judged VCCA terminal names a missing value %+v", rule.Name, v.Missing)
			}
		}
		if got == nil || got.MPN != "ACME-XLAT" || got.Symbol != "VCCB" || got.SpecAbsent {
			t.Errorf("%s: VCCB's Missing = %+v; want ACME-XLAT's VCCB", rule.Name, got)
		}
	}
}

func TestLoadSwitchNamesAnUnratedPassFET(t *testing.T) {
	set := param.ParamSet{"DEMO-HSS-CTRL": hssCtrlSpec(0.05), "DEMO-NFET-40": passFetSpec(0.02)}
	m := check.NewModel(loadSwitchBoard(0.01), check.WithParamProvider(set))
	vs := check.RunVerdictsBackground(m, []*check.Rule{loadSwitchTripAboveFetRating})
	if len(vs) != 1 || vs[0].Outcome != check.NotConsidered {
		t.Fatalf("verdicts = %+v; want the unrated FET NotConsidered", vs)
	}
	got := vs[0].Missing
	if got == nil || got.MPN != "DEMO-NFET-40" || got.SpecAbsent || got.Symbol != "ID/ID(CONT)/ID(MAX)/IDC/IDCONT/IDMAX" {
		t.Errorf("Missing = %+v; want the FET and its drain-current symbols", got)
	}
	if !hasSymbol(loadSwitchTripAboveFetRating.ParamSymbols, "ID") {
		t.Errorf("the rule declares %v; want the drain-current symbols", loadSwitchTripAboveFetRating.ParamSymbols)
	}
}

func hasSymbol(syms []string, want string) bool {
	for _, s := range syms {
		if s == want {
			return true
		}
	}
	return false
}

// The ticket's acceptance: a review over a design with an unseeded capacitor lists it under
// cap-voltage's item, with the datasheet the tier knows for it, while the seeded cap passes.
func TestACapVoltageItemListsTheUnseededCap(t *testing.T) {
	d := capDesign("+10V", "DEMO-CAP-25V")
	c2 := capDesign("+10V", "GRM155R61H104KE14D")
	c2.Components[0].RefDes = "C2"
	for _, n := range c2.Nets {
		n.Connections[0].ComponentRef = "C2"
		for _, dn := range d.Nets {
			if dn.Name == n.Name {
				dn.Connections = append(dn.Connections, n.Connections...)
			}
		}
	}
	d.Components = append(d.Components, c2.Components[0])
	provider := resolvingSet{
		ParamSet: param.ParamSet{"DEMO-CAP-25V": capSpec("DEMO-CAP-25V", 25)},
		res: map[string]*parampb.Resolution{"GRM155R61H104KE14D": {
			Mpn: "GRM155R61H104KE14D", Source: parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON, Document: "datasheets/" + "ab12",
		}},
	}
	man := review.Manifest{Name: "t", Areas: []review.Area{{Name: "A", Items: []review.Item{
		{ID: "cap", Title: "capacitor voltage ratings", Binding: review.Binding{Rule: "cap-voltage"}},
	}}}}
	rep, err := review.Run(context.Background(), review.RunParams{Model: check.NewModel(d, check.WithParamProvider(provider)), Catalog: check.DefaultCatalog(), Manifest: man, Design: "d"})
	if err != nil {
		t.Fatal(err)
	}
	got := rep.Areas[0].Items[0]
	if got.Outcome != review.Pass {
		t.Fatalf("outcome = %s (%s); want pass from C1", got.Outcome, got.Note)
	}
	if len(got.Unmet) != 1 || got.Unmet[0].MPN != "GRM155R61H104KE14D" || got.Unmet[0].Document != "datasheets/ab12" || !got.Unmet[0].SpecAbsent {
		t.Errorf("unmet = %+v; want the unseeded cap with its datasheet", got.Unmet)
	}
}
