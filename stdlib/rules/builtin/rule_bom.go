package builtin

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/stdlib/relations"
)

// The bom-* rules reconcile a design's bill of materials with its netlist (agni issue 373). The
// netlist establishes which parts exist, and the BOM says what each is ordered as (CONSTRAINTS C21),
// so each disagreement is a finding about one of the two and never a change to either. Each rule
// needs a BOM (check.CapBom), so a design without one reads not-applicable, with the reason, rather
// than every part failing as unordered.

// bomTags are the tags the bom-* rules share.
func bomTags() map[string]string {
	return map[string]string{
		check.KeyCategory:     check.CategoryBOM,
		check.KeyTier:         "P",
		check.KeyDistribution: check.DistOpen,
	}
}

// bomOrders maps each designator the BOM orders to the ids of the lines that order it, in BOM order.
func bomOrders(m check.Model) map[string][]string {
	out := map[string][]string{}
	for i, l := range m.BomLines() {
		id := relations.BomLineID(l, i)
		for _, ref := range l.GetRefDes() {
			if !slices.Contains(out[ref], id) {
				out[ref] = append(out[ref], id)
			}
		}
	}
	return out
}

var bomPartNotOrdered = &check.Rule{
	Name:                "bom-part-not-ordered",
	Severity:            "error",
	Summary:             "A part on the board has no line in the bill of materials, so it is never ordered.",
	Impact:              "A part the BOM does not order is not bought and not placed. The board comes back from assembly with an empty footprint, and the fault looks like a design error until someone compares the BOM by hand.",
	Remedy:              "Add the designator to the BOM line for its part, or add a line for it. If the part is meant to be left off, mark it do-not-populate in the schematic.",
	Primitives:          []string{"select"},
	Reads:               []string{relations.RelBomLine, "component.dnp"},
	RequiresCapability:  []check.Capability{check.CapBom},
	Tags:                bomTags(),
	Detail:              ruleDoc("bom-part-not-ordered"),
	Eval:                bomPartNotOrderedVerdicts,
	StatesConsideredSet: true,
}

// bomPartNotOrderedVerdicts decides each designator on the board. A part marked not fitted is not
// considered, since a BOM leaves it out on purpose.
func bomPartNotOrderedVerdicts(_ context.Context, m check.Model) []check.Verdict {
	if !m.SuppliesDiagnostic(string(check.CapBom)) {
		return nil
	}
	orders := bomOrders(m)
	var out []check.Verdict
	for _, ref := range dedupedRefDes(m) {
		subj := check.Entity{Kind: check.KindComponent, Ref: ref}
		v := check.Verdict{Subjects: []check.Entity{subj}}
		switch lines := orders[ref]; {
		case !m.IsFitted(ref):
			v.Outcome, v.Reason = check.NotConsidered, "the part is marked do-not-populate, so the BOM leaves it out on purpose"
		case len(lines) > 0:
			v.Outcome = check.Pass
			v.Witness = &check.Witness{Statement: fmt.Sprintf("%s orders %s", lines[0], ref)}
		default:
			v.Outcome = check.Fail
			v.Witness = &check.Witness{Statement: fmt.Sprintf("no line of the bill of materials orders %s", ref)}
			v.Finding = &check.Finding{Subject: subj, Message: fmt.Sprintf("%s is on the board and no BOM line orders it", ref)}
		}
		out = append(out, v)
	}
	return out
}

var bomLineNotOnBoard = &check.Rule{
	Name:                "bom-line-not-on-board",
	Severity:            "warning",
	Summary:             "A bill of materials line orders a designator the netlist does not have.",
	Impact:              "The line buys a part nobody places. More often the designator was renumbered in the schematic and not in the BOM, so the part it was meant for is ordered under the wrong name, or not at all.",
	Remedy:              "Find the part the line was meant for and correct its designator, or remove the line if the part left the design.",
	Primitives:          []string{"select"},
	Reads:               []string{relations.RelBomLine},
	RequiresCapability:  []check.Capability{check.CapBom},
	Tags:                bomTags(),
	Detail:              ruleDoc("bom-line-not-on-board"),
	Eval:                bomLineNotOnBoardVerdicts,
	StatesConsideredSet: true,
}

// bomLineNotOnBoardVerdicts decides each designator the BOM orders, in BOM order.
func bomLineNotOnBoardVerdicts(_ context.Context, m check.Model) []check.Verdict {
	if !m.SuppliesDiagnostic(string(check.CapBom)) {
		return nil
	}
	onBoard := map[string]bool{}
	for _, ref := range dedupedRefDes(m) {
		onBoard[ref] = true
	}
	var out []check.Verdict
	seen := map[string]bool{}
	for i, l := range m.BomLines() {
		id := relations.BomLineID(l, i)
		for _, ref := range l.GetRefDes() {
			if seen[ref] {
				continue // bom-designator-twice reports a second line
			}
			seen[ref] = true
			subj := check.Entity{Kind: check.KindComponent, Ref: ref}
			v := check.Verdict{Subjects: []check.Entity{subj}}
			if onBoard[ref] {
				v.Outcome = check.Pass
				v.Witness = &check.Witness{Statement: fmt.Sprintf("%s orders %s, which the board has", id, ref)}
			} else {
				v.Outcome = check.Fail
				v.Witness = &check.Witness{Statement: fmt.Sprintf("%s orders %s, and the netlist has no part by that name", id, ref)}
				v.Finding = &check.Finding{Subject: subj, Message: fmt.Sprintf("%s orders %s, which is not on the board", id, ref), Prov: l.GetProv()}
			}
			out = append(out, v)
		}
	}
	return out
}

var bomQuantityMismatch = &check.Rule{
	Name:                "bom-quantity-mismatch",
	Severity:            "warning",
	Summary:             "A bill of materials line's quantity differs from the number of designators it lists.",
	Impact:              "A line that orders fewer parts than it has places leaves a footprint empty. One that orders more buys spares someone may fit by mistake. Either way the count purchasing works from is wrong.",
	Remedy:              "Make the quantity equal the number of designators on the line, or move the designators that belong to another part to that part's line.",
	Primitives:          []string{"select", "count"},
	Reads:               []string{relations.RelBomLine, relations.RelBomQuantity},
	RequiresCapability:  []check.Capability{check.CapBom},
	Tags:                bomTags(),
	Detail:              ruleDoc("bom-quantity-mismatch"),
	Eval:                bomQuantityMismatchVerdicts,
	StatesConsideredSet: true,
}

// bomQuantityMismatchVerdicts decides each BOM line by its first designator. A line that states no
// quantity is not considered, since assuming 1 would invent a disagreement.
func bomQuantityMismatchVerdicts(_ context.Context, m check.Model) []check.Verdict {
	if !m.SuppliesDiagnostic(string(check.CapBom)) {
		return nil
	}
	var out []check.Verdict
	seen := map[string]bool{}
	for i, l := range m.BomLines() {
		refs := uniqueRefs(l)
		if len(refs) == 0 || seen[refs[0]] {
			continue
		}
		seen[refs[0]] = true
		id := relations.BomLineID(l, i)
		subj := check.Entity{Kind: check.KindComponent, Ref: refs[0]}
		v := check.Verdict{Subjects: []check.Entity{subj}}
		switch q := int(l.GetQuantity()); {
		case q == 0:
			v.Outcome, v.Reason = check.NotConsidered, fmt.Sprintf("%s states no quantity", id)
		case q == len(refs):
			v.Outcome = check.Pass
			v.Witness = &check.Witness{Statement: fmt.Sprintf("%s orders %d for %d designators", id, q, len(refs))}
		default:
			v.Outcome = check.Fail
			v.Witness = &check.Witness{
				Statement: fmt.Sprintf("%s orders %d for %d designators", id, q, len(refs)),
				Terms:     []check.WitnessTerm{{Label: "quantity", Value: fmt.Sprint(q)}, {Label: "designators", Value: fmt.Sprint(len(refs))}},
			}
			v.Finding = &check.Finding{Subject: subj, Message: fmt.Sprintf("%s orders %d for %d designators (%s)", id, q, len(refs), strings.Join(refs, ", ")), Prov: l.GetProv()}
		}
		out = append(out, v)
	}
	return out
}

// uniqueRefs is a line's designators once each, in order.
func uniqueRefs(l *ir.BomLine) []string {
	var out []string
	for _, r := range l.GetRefDes() {
		if !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	return out
}

var bomDesignatorTwice = &check.Rule{
	Name:                "bom-designator-twice",
	Severity:            "error",
	Summary:             "Two bill of materials lines both order the same designator.",
	Impact:              "One place gets two parts ordered for it, usually two different part numbers. Which one the assembler fits depends on which line they read first.",
	Remedy:              "Keep the designator on the line for the part that belongs there and remove it from the other.",
	Primitives:          []string{"select"},
	Reads:               []string{relations.RelBomLine},
	RequiresCapability:  []check.Capability{check.CapBom},
	Tags:                bomTags(),
	Detail:              ruleDoc("bom-designator-twice"),
	Eval:                bomDesignatorTwiceVerdicts,
	StatesConsideredSet: true,
}

// bomDesignatorTwiceVerdicts decides each designator the BOM orders.
func bomDesignatorTwiceVerdicts(_ context.Context, m check.Model) []check.Verdict {
	if !m.SuppliesDiagnostic(string(check.CapBom)) {
		return nil
	}
	orders := bomOrders(m)
	var out []check.Verdict
	seen := map[string]bool{}
	for _, l := range m.BomLines() {
		for _, ref := range l.GetRefDes() {
			if seen[ref] {
				continue
			}
			seen[ref] = true
			subj := check.Entity{Kind: check.KindComponent, Ref: ref}
			v := check.Verdict{Subjects: []check.Entity{subj}}
			if lines := orders[ref]; len(lines) > 1 {
				v.Outcome = check.Fail
				v.Witness = &check.Witness{Statement: fmt.Sprintf("%d lines order %s: %s", len(lines), ref, strings.Join(lines, ", "))}
				v.Finding = &check.Finding{Subject: subj, Message: fmt.Sprintf("%s is ordered by %d BOM lines (%s)", ref, len(lines), strings.Join(lines, ", ")), Prov: l.GetProv()}
			} else {
				v.Outcome = check.Pass
				v.Witness = &check.Witness{Statement: fmt.Sprintf("only %s orders %s", lines[0], ref)}
			}
			out = append(out, v)
		}
	}
	return out
}
