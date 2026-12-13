package builtin

import (
	"context"
	"fmt"
	"strings"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// pinClaimsAgree compares a pin's declared claims with its datasheet's (agni 2417). A pack or a design
// overrides what a part's pin table says of one pin with a pin assignment, such as a board that
// drives a CAN transceiver's STB pin from a GPIO. The override is a design choice rather than a
// mistake, so the rule reports it at info severity, naming both claims, and a reviewer sees it.
var pinClaimsAgree = &check.Rule{
	Name:       "pin-claims-agree",
	Severity:   "info",
	Summary:    "A pin assignment overrides what the part's datasheet says of a pin.",
	Impact:     "The design treats the pin differently from its datasheet. That is often deliberate, and a reviewer should know it was, since every rule reading the pin now reads the override.",
	Remedy:     "Confirm the override is meant. Remove the pin assignment if the datasheet is right for this board.",
	Primitives: []string{"select", "compare"},
	Reads:      []string{"pin.property"},
	Tags: map[string]string{
		check.KeyCategory:     check.CategoryDatasheet,
		check.KeyTier:         "R",
		check.KeyDistribution: check.DistOpen,
	},
	Detail:              ruleDoc("pin-claims-agree"),
	SubjectShape:        []string{check.KindPin},
	Eval:                pinClaimsAgreeVerdicts,
	StatesConsideredSet: true,
}

// pinClaimsAgreeVerdicts gives one verdict per pin carrying a declared claim, which is the considered
// set. The pin passes when its datasheet says the same of every key the declaration sets, or says
// nothing of it. It fails on the first key where the two differ.
func pinClaimsAgreeVerdicts(ctx context.Context, m check.Model) []check.Verdict {
	var out []check.Verdict
	for _, c := range m.Components() {
		for _, pp := range c.GetPinProperties() {
			var declared, datasheet []*ir.Property
			for _, p := range pp.GetProperties() {
				switch p.GetSource().GetKind() {
				case ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DECLARED:
					declared = append(declared, p)
				case ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET:
					datasheet = append(datasheet, p)
				}
			}
			if len(declared) == 0 {
				continue
			}
			subject := check.Entity{Kind: check.KindPin, Ref: c.GetRefDes(), Pin: pp.GetDesignator()}
			v := check.Verdict{Subjects: []check.Entity{subject}, Outcome: check.Pass}
			var same []string
			for _, d := range declared {
				for _, s := range datasheet {
					if s.GetKey() != d.GetKey() {
						continue
					}
					if strings.EqualFold(s.GetValue(), d.GetValue()) {
						same = append(same, d.GetKey())
						continue
					}
					if v.Outcome == check.Fail {
						continue
					}
					statement := fmt.Sprintf("%s pin %s: the design declares %s %s (%s), and the datasheet says %s (%s: %s)",
						c.GetRefDes(), pinLabel(m, c.GetRefDes(), pp.GetDesignator()), d.GetKey(), d.GetValue(), d.GetSource().GetProducer(),
						s.GetValue(), s.GetSource().GetProducer(), s.GetSource().GetRule())
					v.Outcome = check.Fail
					v.Witness = &check.Witness{Statement: statement, Terms: []check.WitnessTerm{
						{Label: "declared", Value: d.GetValue()}, {Label: "datasheet", Value: s.GetValue()},
					}}
					v.Finding = &check.Finding{Subject: subject, Message: statement, Prov: c.GetProv()}
				}
			}
			if v.Outcome == check.Pass {
				what := "the datasheet states none of the keys it declares"
				if len(same) > 0 {
					what = "the datasheet says the same of " + strings.Join(same, ", ")
				}
				v.Witness = &check.Witness{Statement: fmt.Sprintf("%s pin %s: %s", c.GetRefDes(), pinLabel(m, c.GetRefDes(), pp.GetDesignator()), what)}
			}
			out = append(out, v)
		}
	}
	return out
}

// pinLabel is a pin's designator with its name, such as "8 (STB)", or the designator alone.
func pinLabel(m check.Model, ref, designator string) string {
	if n := m.PinName(ref, designator); n != "" && n != designator {
		return designator + " (" + n + ")"
	}
	return designator
}
