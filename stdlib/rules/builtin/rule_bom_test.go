package builtin

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// bomDesign is the board and BOM drawn in docs/images/bom-reconcile.svg: C1 to C4, R7 and U1 on the
// board, and four BOM lines, with one disagreement of each kind the bom-* rules report.
func bomDesign(dnp ...string) *ir.Design {
	d := &ir.Design{InputDiagnostics: &ir.InputDiagnostics{Supplied: []string{"bom", "dnp"}}}
	for _, ref := range []string{"C1", "C2", "C3", "C4", "R7", "U1"} {
		c := &ir.Component{RefDes: ref}
		for _, n := range dnp {
			if n == ref {
				c.Attributes = map[string]string{"dnp": "yes"}
			}
		}
		d.Components = append(d.Components, c)
	}
	line := func(n int32, qty int32, mpn string, refs ...string) *ir.BomLine {
		return &ir.BomLine{RefDes: refs, Mpn: mpn, Quantity: qty, Prov: &ir.Provenance{SourceFile: "bom.csv", Span: &ir.Span{Line: n}}}
	}
	d.Bom = []*ir.BomLine{
		line(2, 4, "GRM188R71C104K", "C1", "C2", "C3"),
		line(3, 1, "TPS62130RGTR", "U1"),
		line(4, 2, "RC0603FR-0710K", "R7", "R9"),
		line(5, 1, "TPS62133RGTR", "U1"),
	}
	return d
}

// failing lists a rule's failing findings as "subject: message".
func failing(r *check.Rule, d *ir.Design) []string {
	var out []string
	for _, v := range r.Eval(context.Background(), check.NewModel(d)) {
		if v.Outcome == check.Fail {
			out = append(out, v.Finding.Subject.Ref+": "+v.Finding.Message)
		}
	}
	return out
}

func TestTheBomRulesReportEachDisagreementOnce(t *testing.T) {
	d := bomDesign()
	for _, c := range []struct {
		rule *check.Rule
		want string
	}{
		{bomPartNotOrdered, "C4: C4 is on the board and no BOM line orders it"},
		{bomLineNotOnBoard, "R9: bom.csv:4 orders R9, which is not on the board"},
		{bomQuantityMismatch, "C1: bom.csv:2 orders 4 for 3 designators (C1, C2, C3)"},
		{bomDesignatorTwice, "U1: U1 is ordered by 2 BOM lines (bom.csv:3, bom.csv:5)"},
	} {
		if got := failing(c.rule, d); strings.Join(got, " | ") != c.want {
			t.Errorf("%s failed %v, want [%s]", c.rule.Name, got, c.want)
		}
	}
}

// A part marked do-not-populate is left off a BOM on purpose, so it is not reported as unordered.
func TestAnUnfittedPartNeedsNoBomLine(t *testing.T) {
	if got := verdictOn(t, bomPartNotOrdered, bomDesign("C4"), "C4"); got != string(check.NotConsidered) {
		t.Errorf("an unfitted C4 = %q, want not-considered", got)
	}
	if got := verdictOn(t, bomPartNotOrdered, bomDesign(), "R7"); got != string(check.Pass) {
		t.Errorf("an ordered R7 = %q, want pass", got)
	}
}

// A design with no BOM reads not-applicable, with the reason, rather than every part failing as
// unordered.
func TestADesignWithNoBomIsNotApplicable(t *testing.T) {
	d := bomDesign()
	d.Bom, d.InputDiagnostics.Supplied = nil, nil
	for _, r := range []*check.Rule{bomPartNotOrdered, bomLineNotOnBoard, bomQuantityMismatch, bomDesignatorTwice} {
		ok, reason := check.Available(r, check.NewModel(d))
		if ok || !strings.Contains(reason, "bill of materials") {
			t.Errorf("%s on a design with no BOM: available %v, reason %q", r.Name, ok, reason)
		}
		if got := failing(r, d); len(got) != 0 {
			t.Errorf("%s run anyway failed %v, want nothing", r.Name, got)
		}
	}
}
