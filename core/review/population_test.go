package review

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// populationDesign has two instances of one part number and one of another.
func populationDesign() *ir.Design {
	prov := &ir.Provenance{SourceFile: "t"}
	return &ir.Design{
		Name: "pop",
		Components: []*ir.Component{
			{RefDes: "U1", Mpn: "ACME-1", Prov: prov},
			{RefDes: "U2", Mpn: "ACME-1", Prov: prov},
			{RefDes: "U3", Mpn: "OTHER-2", Prov: prov},
		},
		Nets: []*ir.Net{{Name: "SIG", Prov: prov, Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}}}},
	}
}

// A manifest's inline query asks about the design or a part number, as a rule file does (agni issue
// 2093). A design query names no subject, and a part query's subject binds the part number.
func TestAnInlineQueryAsksAboutTheDesignOrAPart(t *testing.T) {
	load := func(q string) (Manifest, error) {
		return Load(strings.NewReader("name: t\nareas: [{name: A, items: [{id: i, title: t, query: " + q + "}]}]"))
	}
	run := func(man Manifest) ItemResult {
		m := check.NewModel(populationDesign())
		return runBackground(RunParams{Model: m, Catalog: check.DefaultCatalog(), Manifest: man, Design: "d"}).Areas[0].Items[0]
	}

	design, err := load(`{kind: design, match: 'component.mpn(?r, "ACME-1") => ?r', message: "an ACME-1 is placed"}`)
	if err != nil {
		t.Fatalf("a design query with no subject: %v", err)
	}
	got := run(design)
	if got.Outcome != Fail || len(got.Findings) != 1 {
		t.Fatalf("design query matching two rows: got %s with %d findings, want fail with 1", got.Outcome, len(got.Findings))
	}
	if s := got.Findings[0].Subject; s.Kind != check.KindDesign || s.Ref != "pop" {
		t.Errorf("design finding's subject: got %+v, want design pop", s)
	}

	part, err := load(`{kind: part, match: 'component.mpn(?r, ?m) => ?m', subject: m, message: "{m} is placed"}`)
	if err != nil {
		t.Fatalf("a part query: %v", err)
	}
	got = run(part)
	if got.Outcome != Fail || len(got.Findings) != 2 {
		t.Fatalf("part query over two part numbers: got %s with %d findings, want fail with 2", got.Outcome, len(got.Findings))
	}
	instances := map[string]int{}
	for _, f := range got.Findings {
		if f.Subject.Kind != check.KindPart {
			t.Errorf("part finding's subject kind: got %q, want part", f.Subject.Kind)
		}
		for _, c := range f.Context {
			if c.Role == check.RoleInstance {
				instances[f.Subject.Ref]++
			}
		}
	}
	if instances["ACME-1"] != 2 || instances["OTHER-2"] != 1 {
		t.Errorf("instances per part number: got %v, want ACME-1:2 OTHER-2:1", instances)
	}

	for name, q := range map[string]string{
		"design names a subject": `{kind: design, match: 'component.mpn(?r, ?m) => ?r', subject: r, message: x}`,
		"part names no subject":  `{kind: part, match: 'component.mpn(?r, ?m) => ?m', message: x}`,
		"unknown kind":           `{kind: bus, match: 'component.mpn(?r, ?m) => ?r', subject: r, message: x}`,
	} {
		man, err := load(q)
		if err == nil {
			err = Validate(man)
		}
		if err == nil {
			t.Errorf("%s: want a load or validate error, got nil", name)
		}
	}
}

// populationRule states one failing verdict about e, carrying ctx.
func populationRule(name string, e check.Entity, ctx []check.ContextSubject) *check.Rule {
	return &check.Rule{Name: name, Severity: "error", Summary: name, StatesConsideredSet: true,
		Eval: func(context.Context, check.Model) []check.Verdict {
			f := check.Finding{Subject: e, Context: ctx, Message: "bad"}
			return []check.Verdict{{Outcome: check.Fail, Subjects: []check.Entity{e}, Context: ctx, Witness: &check.Witness{Statement: "bad"}, Finding: &f}}
		}}
}

// A scoped item keeps a design verdict whatever its scope, and a part verdict when the scope holds
// one of the part number's instances. A scoped check run does the same (check.Scope, agni issue
// 2093).
func TestAScopedItemKeepsDesignAndPartVerdicts(t *testing.T) {
	compScope := func(ref string) func(string) map[string]bool {
		return func(name string) map[string]bool {
			if name == "BUS" {
				return map[string]bool{ref: true}
			}
			return nil
		}
	}
	item := func(rule string) Item {
		return Item{ID: "1", Title: rule, Binding: Binding{Rule: rule, Scope: ScopeBinding{Profiles: []string{"BUS"}}}}
	}
	design := populationRule("design-rule", check.Entity{Kind: check.KindDesign, Ref: "d"}, nil)
	part := populationRule("part-rule", check.PartEntity("ACME-1"),
		[]check.ContextSubject{check.Ctx(check.ComponentEntity("U1"), check.RoleInstance)})

	for _, ref := range []string{"U1", "U9"} {
		got := runOne(t, item("design-rule"), RunParams{CompScope: compScope(ref)}, design)
		if got.Outcome != Fail || len(got.Verdicts) != 1 {
			t.Errorf("design verdict, scope %s: got %s with %d verdicts, want fail with 1", ref, got.Outcome, len(got.Verdicts))
		}
	}
	got := runOne(t, item("part-rule"), RunParams{CompScope: compScope("U1")}, part)
	if got.Outcome != Fail || len(got.Verdicts) != 1 {
		t.Errorf("part verdict, scope holds its instance U1: got %s with %d verdicts, want fail with 1", got.Outcome, len(got.Verdicts))
	}
	got = runOne(t, item("part-rule"), RunParams{CompScope: compScope("U9")}, part)
	if got.Outcome == Fail || len(got.Verdicts) != 0 {
		t.Errorf("part verdict, scope holds none of its instances: got %s with %d verdicts, want no fail and 0", got.Outcome, len(got.Verdicts))
	}
}
