package builtin

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// endsDesign is a read that recorded the wire ends it examined.
func endsDesign(ends ...*ir.WireEndpoint) *ir.Design {
	var dangling []*ir.DanglingEndpoint
	for _, e := range ends {
		if e.GetLandedKind() == "" {
			dangling = append(dangling, &ir.DanglingEndpoint{X: e.GetX(), Y: e.GetY(), Prov: e.GetProv(), Sheet: e.GetSheet()})
		}
	}
	return &ir.Design{InputDiagnostics: &ir.InputDiagnostics{
		Supplied:          []string{"wire_endpoints"},
		WireEndpoints:     ends,
		DanglingEndpoints: dangling,
	}}
}

// TestDanglingEndpointStatesConsideredSet (agni issue 420) checks that every wire end the reader
// examined gets one verdict, and that the failing ones still project to exactly the findings the
// rule reported before.
func TestDanglingEndpointStatesConsideredSet(t *testing.T) {
	if !danglingEndpoint.StatesConsideredSet {
		t.Fatal("the rule must declare a considered set, or a sheet whose ends all land means nothing")
	}
	m := check.NewModel(endsDesign(
		&ir.WireEndpoint{X: 0, Y: 0, Prov: &ir.Provenance{SourceFile: "t", NativeId: "w1"}},
		&ir.WireEndpoint{X: 10, Y: 0, LandedKind: "pin", LandedRef: "U3", LandedPin: "7"},
		&ir.WireEndpoint{X: 20, Y: 0, LandedKind: "junction"},
	))
	vs := danglingEndpoint.Eval(context.Background(), m)
	if len(vs) != 3 {
		t.Fatalf("verdicts = %d, want 3 (one per wire end the reader examined)", len(vs))
	}
	got := map[string]check.Verdict{}
	for _, v := range vs {
		if len(v.Subjects) != 1 || v.Subjects[0].Kind != check.KindEndpoint || v.Witness == nil {
			t.Fatalf("verdict = %+v, want one endpoint subject and a witness", v)
		}
		got[check.EntityRef(v.Subjects[0])] = v
	}
	if got["0,0"].Outcome != check.Fail || got["10,0"].Outcome != check.Pass || got["20,0"].Outcome != check.Pass {
		t.Errorf("outcomes = %s %s %s, want fail pass pass", got["0,0"].Outcome, got["10,0"].Outcome, got["20,0"].Outcome)
	}
	if ctx := got["10,0"].Context; len(ctx) != 1 || ctx[0].Kind != check.KindPin || ctx[0].Ref != "U3" || ctx[0].Pin != "7" {
		t.Errorf("a pass on a pin must name the pin as context, got %+v", ctx)
	}
	fs := danglingEndpoint.Findings(context.Background(), m)
	if len(fs) != 1 || check.EntityRef(fs[0].Subject) != "0,0" || fs[0].Prov.GetNativeId() != "w1" {
		t.Errorf("findings = %+v, want the unlanded end only, with its wire's provenance", fs)
	}
}

// TestDanglingEndpointPassNamesTheLanding is the witness check (build/check-rule.md). Two ends landing
// on different things must read differently, and a pin landing must name the pin.
func TestDanglingEndpointPassNamesTheLanding(t *testing.T) {
	statement := func(e *ir.WireEndpoint) string {
		vs := danglingEndpoint.Eval(context.Background(), check.NewModel(endsDesign(e)))
		if len(vs) != 1 || vs[0].Outcome != check.Pass {
			t.Fatalf("verdicts = %+v, want one pass", vs)
		}
		return vs[0].Witness.Statement
	}
	pin := statement(&ir.WireEndpoint{LandedKind: "pin", LandedRef: "U3", LandedPin: "7"})
	label := statement(&ir.WireEndpoint{LandedKind: "label", LandedRef: "I2C_SCL"})
	dot := statement(&ir.WireEndpoint{LandedKind: "junction"})
	if !strings.Contains(pin, "U3 pin 7") || !strings.Contains(label, "I2C_SCL") || dot == pin || dot == label {
		t.Errorf("statements do not say what each end landed on:\n  %s\n  %s\n  %s", pin, label, dot)
	}
}

// Two sheets can draw an end at the same x,y. The sheet keeps their verdicts apart, and an end on the
// root sheet keeps the bare "x,y" a single-sheet read gives.
func TestDanglingEndpointSubjectNamesTheSheet(t *testing.T) {
	vs := danglingEndpoint.Eval(context.Background(), check.NewModel(endsDesign(
		&ir.WireEndpoint{X: 5, Y: 5, Sheet: "/", LandedKind: "wire"},
		&ir.WireEndpoint{X: 5, Y: 5, Sheet: "/amp1", LandedKind: "wire"},
		&ir.WireEndpoint{X: 5, Y: 5, Sheet: "/amp2", LandedKind: "wire"},
	)))
	ids := map[string]bool{}
	for _, v := range vs {
		ids[check.EntityRef(v.Subjects[0])] = true
	}
	for _, want := range []string{"5,5", "/amp1@5,5", "/amp2@5,5"} {
		if !ids[want] {
			t.Errorf("no verdict about %s, got %v", want, ids)
		}
	}
}

// TestDanglingEndpointGatedWhenNobodyLooked covers the capability gate. A read that recorded no wire
// ends must report not-applicable with a reason, not a considered set of nothing.
func TestDanglingEndpointGatedWhenNobodyLooked(t *testing.T) {
	d := endsDesign()
	d.InputDiagnostics.Supplied = nil
	ok, reason := check.Available(danglingEndpoint, check.NewModel(d))
	if ok {
		t.Fatal("the rule ran on a read that examined no wire end, so its silence would read as a pass")
	}
	if !strings.Contains(reason, "wire end") {
		t.Errorf("reason = %q, does not say why nothing was checked", reason)
	}
	if ok, _ := check.Available(danglingEndpoint, check.NewModel(endsDesign())); !ok {
		t.Error("the rule is gated even on a read that declared it looked")
	}
}
