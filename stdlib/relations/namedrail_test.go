package relations

import (
	"slices"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/netgraph"
)

// net.named_rail is the queryable twin of check.MarksNamedRail, and design.has_named_rails of the
// named_rails capability (agni issue 1958). A power symbol, a declared role and a global label on a
// rail name each mark a rail. A global label on a signal does not, and a netlist with no mark yields
// no design row, so a gated rule fails closed.
func TestNamedRailFactsTwinTheCapability(t *testing.T) {
	prov := &ir.Provenance{SourceFile: "t"}
	pin := func(ref, p string) *ir.Connection { return &ir.Connection{ComponentRef: ref, PinRef: p} }
	marked := func() *ir.Design {
		return &ir.Design{
			Components: []*ir.Component{{RefDes: "U1", Prov: prov}},
			Nets: []*ir.Net{
				{Name: "MAIN_SUPPLY", Prov: prov, Connections: []*ir.Connection{pin("U1", "1"),
					{ComponentRef: "#PWR01", PinRef: "1", Attributes: map[string]string{"direction": "power_in"}}}},
				{Name: "N$17", Prov: prov, Connections: []*ir.Connection{pin("U1", "2")},
					Attributes: map[string]string{classify.AttrDeclaredRole: classify.RoleToken(ir.Role_ROLE_RAIL)}},
				{Name: "+3V3", Prov: prov, Connections: []*ir.Connection{pin("U1", "3")},
					Attributes: map[string]string{netgraph.AttrGlobal: "true"}},
				{Name: "DATA0", Prov: prov, Connections: []*ir.Connection{pin("U1", "4")},
					Attributes: map[string]string{netgraph.AttrGlobal: "true"}},
				{Name: "SIG", Prov: prov, Connections: []*ir.Connection{pin("U1", "5")}},
			},
		}
	}
	d := marked()
	classify.StampNetRoles(d)
	rows := factsByRelation(mustFacts(check.NewModel(d)))
	var got []string
	for _, f := range rows[RelNetNamedRail] {
		got = append(got, f.Subject)
		if len(f.Cites) == 0 {
			t.Errorf("net.named_rail(%s) has no provenance cite", f.Subject)
		}
	}
	slices.Sort(got)
	if want := []string{"+3V3", "MAIN_SUPPLY", "N$17"}; !slices.Equal(got, want) {
		t.Errorf("net.named_rail = %v, want %v", got, want)
	}
	if n := len(rows[RelHasNamedRails]); n != 1 {
		t.Errorf("design.has_named_rails rows = %d, want 1 on a design that marks rails", n)
	}

	plain := marked()
	plain.Nets = plain.Nets[3:]
	classify.StampNetRoles(plain)
	m := check.NewModel(plain)
	rows = factsByRelation(mustFacts(m))
	if len(rows[RelNetNamedRail]) != 0 || len(rows[RelHasNamedRails]) != 0 {
		t.Errorf("a netlist with no rail mark yields named_rail %v and has_named_rails %v, want none",
			rows[RelNetNamedRail], rows[RelHasNamedRails])
	}
	if check.NamesRails(m) {
		t.Error("check.NamesRails holds on the same netlist, so the twin disagrees with the capability")
	}
}
