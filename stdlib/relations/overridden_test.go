package relations

import (
	"slices"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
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

// A project's rail-prefix and the pack's feedback contradict each other on 3V3_FB. Both claims leave
// net.property and net.role, and net.conflicting_property lists each with the other's producer (agni
// 2415). On 3V3_CORE, rail-prefix and the pack's rail agree, so both claims count.
func TestConflictingClaimsLeaveNetProperty(t *testing.T) {
	v, err := classify.BuildRoleVocab(&configpb.NamingLexicon{Assign: []*configpb.Assignment{
		{Name: "rail-prefix", Match: []string{`^[0-9]+V[0-9]*_`}, Sets: map[string]string{"role": "rail"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	l := &classify.Lexicon{Role: v}
	d := &ir.Design{Nets: []*ir.Net{
		{Name: "3V3_FB", Prov: &ir.Provenance{SourceFile: "t"}},
		{Name: "3V3_CORE", Prov: &ir.Provenance{SourceFile: "t"}},
	}}
	l.StampNetRoles(d)
	l.StampProperties(d)
	rows := factsByRelation(mustFacts(check.NewModel(d, check.WithLexicon(l))))
	rowsOf := func(rel, net string) []string {
		var out []string
		for _, r := range rows[rel] {
			if r.Subject == net && r.Object == "role" {
				out = append(out, r.Value+" "+r.Tag+" "+r.Qualifier)
			}
		}
		slices.Sort(out)
		return out
	}
	for _, c := range []struct {
		rel, net string
		want     []string
	}{
		{RelNetConflicting, "3V3_FB", []string{"feedback assign:feedback assign:rail-prefix", "rail assign:rail-prefix assign:feedback"}},
		{RelNetProperty, "3V3_FB", nil},
		{RelNetConflicting, "3V3_CORE", nil},
		{RelNetProperty, "3V3_CORE", []string{"rail assign:rail name", "rail assign:rail-prefix name"}},
	} {
		if got := rowsOf(c.rel, c.net); !slices.Equal(got, c.want) {
			t.Errorf("%s role rows on %s = %q, want %q", c.rel, c.net, got, c.want)
		}
	}
	for _, r := range rows[RelNetRole] {
		if r.Subject == "3V3_FB" {
			t.Errorf("net.role(3V3_FB, %s), want no role while the overlap stands", r.Value)
		}
	}
}
