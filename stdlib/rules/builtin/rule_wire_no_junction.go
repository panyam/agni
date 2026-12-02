package builtin

import (
	"context"
	"fmt"
	"strconv"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// wireNoJunction flags a wire endpoint dropped onto the BODY of another wire with no
// junction dot, the T-tap that looks connected and is not. See Detail.
var wireNoJunction = &check.Rule{
	Name:       "wire-no-junction",
	Severity:   "warning",
	Summary:    "A wire endpoint lands mid-span on another wire with no junction dot.",
	Impact:     "The drawing shows a T-tap; the tool sees two separate nets. The author believes net A and net B are one, every visual review confirms it, and the board ships with the connection missing. It is the most dangerous silent connectivity slip in schematic capture.",
	Remedy:     "Place a junction dot where the wires meet if the connection is intended, or move one wire clear of the other if it is not. Do not leave the crossing to be read by eye.",
	Primitives: []string{"select"},
	Reads:      []string{"wire.endpoint", "wire.junction"},
	Tags: map[string]string{
		check.KeyCategory:     check.CategoryConnectivity,
		check.KeyTier:         "P",
		check.KeyDistribution: check.DistOpen,
		check.KeySite:         check.SiteDiagnostic, // reader detects it from wire geometry (docsite/content/architecture/rules-and-checks.md)
	},
	Detail: ruleDoc("wire-no-junction"),
	// Only the KiCad reader examines wire geometry, so on every other format this rule would find
	// nothing and read as a clean pass. The gate keeps the considered set below from claiming a check
	// three formats never ran (agni issue 309's shape, applied to the diagnostic this rule owns).
	RequiresCapability:  []check.Capability{check.CapJunctionTaps},
	Eval:                wireNoJunctionVerdicts,
	StatesConsideredSet: true,
	// Its subjects are wire ends, which no net or part names, so a run asked about some
	// nets or parts leaves it out (agni issue 897).
	Scoping: check.ScopeDesignWide,
}

// wireNoJunctionVerdicts decides every wire-end-on-wire-body tap, the ones something joins and the
// ones nothing does.
//
// Without the pass half, three cases reported the same nothing. They were a design whose every tap
// carried its dot, a design with no tap in it, and a format that cannot see wire geometry.
//
// `splitWiresAt` runs at every junction dot and mid-span label BEFORE the detection pass. After that
// split, a joined tap is an endpoint of both wires, and nothing can tell it from a point where no
// wire crossed. So the reader runs the same detection once more BEFORE the split to recover the
// joined set (agni issue 420). symbol-unresolved was converted with the same move.
//
// THE PASS NAMES THE CONSTRUCT THAT DID THE JOINING. "The tap is joined" only restates the outcome,
// and it reads the same on a tap held by a junction dot somebody placed and one held by a label that
// happens to sit at the meet. The second is correct in KiCad and far easier to delete by accident, so
// a reviewer checking a T-tap wants to know which they have. The segment count separates an ordinary T
// from a crossing.
func wireNoJunctionVerdicts(ctx context.Context, m check.Model) []check.Verdict {
	var out []check.Verdict
	for _, e := range m.NoJunctionEndpoints() {
		v := check.Verdict{
			Subjects: []check.Entity{check.SheetEndpointEntity(e.GetSheet(), e.GetX(), e.GetY())},
			Outcome:  check.Fail,
			Witness: &check.Witness{
				Statement: "the endpoint lands on another wire's body and nothing joins them there, so the drawing shows one net where the netlist has two",
				Terms:     []check.WitnessTerm{{Label: "joined by", Value: "nothing"}},
			},
		}
		v.Finding = &check.Finding{
			Subject: check.SheetEndpointEntity(e.GetSheet(), e.GetX(), e.GetY()),
			Message: "wire endpoint touches another wire mid-span with no junction dot",
			Prov:    e.GetProv(),
		}
		out = append(out, v)
	}
	for _, t := range m.JoinedTaps() {
		out = append(out, check.Verdict{
			Subjects: []check.Entity{check.SheetEndpointEntity(t.GetSheet(), t.GetX(), t.GetY())},
			Outcome:  check.Pass,
			Witness: &check.Witness{
				Statement: fmt.Sprintf("the endpoint lands on another wire's body and %s joins them, so the %d wire ends meeting here are one net",
					tapJoinPhrase(t), t.GetSegments()),
				Terms: []check.WitnessTerm{
					{Label: "joined by", Value: tapJoinPhrase(t)},
					{Label: "wire ends", Value: strconv.Itoa(int(t.GetSegments()))},
				},
			},
		})
	}
	return out
}

// tapJoinPhrase names the construct holding a tap together. The phrase includes a label's TEXT,
// because that text is the net name the tap resolves to, and a reviewer opens the schematic to
// confirm that name. A junction dot names no net and has nothing to add. An unrecognised kind falls
// back to the kind string rather than to "something", since guessing would blur the one distinction
// the witness exists to draw.
func tapJoinPhrase(t *ir.JoinedTap) string {
	switch t.GetJoinKind() {
	case "junction":
		return "a junction dot"
	case "label":
		if t.GetLabel() != "" {
			return fmt.Sprintf("label %q", t.GetLabel())
		}
		return "a label"
	}
	return t.GetJoinKind()
}

// wireNoJunctionSpec is the rule's declarative twin (WS3-003). The no_junction_endpoints over-set
// is new vocabulary, so the Go Eval is still canonical (twin discipline in
// docsite/content/build/check-rule.md).
var wireNoJunctionSpec = &check.Spec{
	Over:    "no_junction_endpoints",
	Message: "wire endpoint touches another wire mid-span with no junction dot",
}
