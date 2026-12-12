package relations

import (
	"slices"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// A claim another assignment beats leaves net.property and net.role, and net.overridden_property
// lists it with both producers (agni 2414). 12V_FB matches rail, voltage and feedback, and feedback
// overrides the other two. +12V matches rail and voltage alone.
func TestOverriddenClaimsLeaveNetProperty(t *testing.T) {
	d := &ir.Design{Nets: []*ir.Net{
		{Name: "12V_FB", Prov: &ir.Provenance{SourceFile: "t"}},
		{Name: "+12V", Prov: &ir.Provenance{SourceFile: "t"}},
	}}
	l := classify.DefaultLexicon()
	l.StampNetRoles(d)
	l.StampProperties(d)
	rows := factsByRelation(mustFacts(check.NewModel(d)))
	rowsOf := func(rel, net string) []string {
		var out []string
		for _, r := range rows[rel] {
			if r.Subject == net {
				out = append(out, r.Object+"="+r.Value+" "+r.Tag+" "+r.Qualifier)
			}
		}
		slices.Sort(out)
		return out
	}
	check := func(rel, net string, want ...string) {
		t.Helper()
		if got := rowsOf(rel, net); !slices.Equal(got, want) {
			t.Errorf("%s on %s = %q, want %q", rel, net, got, want)
		}
	}
	check(RelNetProperty, "12V_FB", "role=feedback assign:feedback name")
	check(RelNetOverridden, "12V_FB", "role=rail assign:rail assign:feedback", "volts=12 assign:voltage assign:feedback")
	check(RelNetProperty, "+12V", "role=rail assign:rail name", "volts=12 assign:voltage name")
	check(RelNetOverridden, "+12V")
	var roles []string
	for _, r := range rows[RelNetRole] {
		if r.Subject == "12V_FB" {
			roles = append(roles, r.Value)
		}
	}
	if !slices.Equal(roles, []string{"feedback"}) {
		t.Errorf("net.role on 12V_FB = %v, want feedback alone", roles)
	}
}
