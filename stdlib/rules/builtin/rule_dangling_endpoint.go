package builtin

import (
	"context"
	"fmt"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// danglingEndpoint flags schematic wire endpoints that terminate on nothing. See Detail for the
// what/why/impact and the query structure.
var danglingEndpoint = &check.Rule{
	Name:       "dangling-endpoint",
	Severity:   "warning",
	Summary:    "A wire endpoint terminates on nothing (no pin, junction, label, or other wire).",
	Impact:     "A wire drawn to nothing is a connection the author intended but did not complete. Unlike a stub net it has no net to show up on: the wire is just there, contributing nothing, and whatever it was meant to reach is left unconnected. It is invisible at capture and only bites at bring-up.",
	Remedy:     "Extend the wire to the pin, junction, or label it was meant to reach, or delete it. A wire that ends in space is never what the author intended.",
	Primitives: []string{"select"},
	Reads:      []string{"wire.endpoint", "wire.junction"},
	Tags: map[string]string{
		check.KeyCategory:     check.CategoryConnectivity,
		check.KeyTier:         "P",
		check.KeyDistribution: check.DistOpen,
		check.KeySite:         check.SiteDiagnostic, // detected by the reader from wire geometry (docsite/content/architecture/rules-and-checks.md)
	},
	Detail: ruleDoc("dangling-endpoint"),
	// Every wire end the reader examined is a subject (agni issue 420). An end that landed on
	// something passes and names what it landed on, and an end on nothing fails. A format with no
	// wire geometry, or an xschem or gEDA read with an unresolved symbol, records no ends, and the
	// capability turns that into not-applicable rather than a clean pass.
	RequiresCapability:  []check.Capability{check.CapWireEndpoints},
	Eval:                danglingEndpointVerdicts,
	StatesConsideredSet: true,
	// Its subjects are wire ends, which no net or part names, so a run asked about some
	// nets or parts leaves it out (agni issue 897).
	Scoping: check.ScopeDesignWide,
}

func danglingEndpointVerdicts(ctx context.Context, m check.Model) []check.Verdict {
	var out []check.Verdict
	for _, e := range m.WireEndpoints() {
		if ctx.Err() != nil {
			return out
		}
		subj := check.SheetEndpointEntity(e.GetSheet(), e.GetX(), e.GetY())
		v := check.Verdict{Subjects: []check.Entity{subj}}
		landed := landingPhrase(e)
		if landed == "" {
			v.Outcome = check.Fail
			v.Witness = &check.Witness{
				Statement: "the wire end shares its point with no pin, label, junction or other wire end",
				Terms:     []check.WitnessTerm{{Label: "lands on", Value: "nothing"}},
			}
			v.Finding = &check.Finding{Subject: subj, Message: "wire endpoint connects to nothing", Prov: e.GetProv()}
		} else {
			v.Outcome = check.Pass
			v.Witness = &check.Witness{
				Statement: "the wire end terminates on " + landed,
				Terms:     []check.WitnessTerm{{Label: "lands on", Value: landed}},
			}
			if e.GetLandedKind() == "pin" {
				v.Context = []check.ContextSubject{check.Ctx(check.PinEntity(e.GetLandedRef(), e.GetLandedPin()), "lands on")}
			}
		}
		out = append(out, v)
	}
	return out
}

// landingPhrase says what a wire end landed on, in a reviewer's words, and "" for nothing.
func landingPhrase(e *ir.WireEndpoint) string {
	switch e.GetLandedKind() {
	case "":
		return ""
	case "pin":
		return fmt.Sprintf("%s pin %s", e.GetLandedRef(), e.GetLandedPin())
	case "label":
		return fmt.Sprintf("label %q", e.GetLandedRef())
	case "power_flag":
		return "a power flag"
	case "junction":
		return "a junction dot"
	case "no_connect":
		return "a no-connect flag"
	case "bus_entry":
		return "a bus entry"
	case "sheet_pin":
		return "a hierarchical sheet pin"
	case "wire_body":
		return "another wire's body, with no junction dot (wire-no-junction reports it)"
	case "wire":
		return "another wire end"
	}
	return "a " + e.GetLandedKind()
}

// danglingEndpointSpec is the rule's declarative twin (WS3-003).
var danglingEndpointSpec = &check.Spec{
	Over:    "dangling_endpoints",
	Message: "wire endpoint connects to nothing",
}
