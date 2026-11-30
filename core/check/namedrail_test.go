package check

import (
	"testing"

	"github.com/panyam/agni/core/classify"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/netgraph"
)

// A flat netlist such as IPC-2581 marks no rail global, so its only rail mark is the declared role. A
// small declared rail stops the series-reach walk there, as a KiCad power symbol's global net does.
// A power flag alone still does not stop it, since the walk exists to reach the power entry nets
// (agni issue 1958).
func TestADeclaredRailStopsTheReachWalk(t *testing.T) {
	declared := tnet("PWR_A", "R1.2", "U1.1")
	declared.Attributes = map[string]string{classify.AttrDeclaredRole: classify.RoleToken(ir.Role_ROLE_RAIL)}
	flagged := tnet("PWR_B", "R2.2", "U1.2")
	flagged.Attributes = map[string]string{netgraph.AttrPowerDriven: "true"}
	d := &ir.Design{
		Components: []*ir.Component{{RefDes: "J1"}, {RefDes: "R1"}, {RefDes: "R2"}, {RefDes: "U1"}},
		Nets: []*ir.Net{
			tnet("SIG_A", "J1.1", "R1.1"),
			declared,
			tnet("SIG_B", "J1.2", "R2.1"),
			flagged,
		},
	}
	classify.Stamp(d)
	m := NewModel(d)
	for name, want := range map[string]bool{"PWR_A": true, "PWR_B": false} {
		if got := IsBusLike(m, netNamed(m, name)); got != want {
			t.Errorf("IsBusLike(%s) = %v, want %v", name, got, want)
		}
	}
	if got := reachedNets(m, "SIG_A"); got["PWR_A"] || !got["SIG_A"] {
		t.Errorf("Reach from SIG_A = %v, want it to stop before the declared rail PWR_A", got)
	}
	if got := reachedNets(m, "SIG_B"); !got["PWR_B"] {
		t.Errorf("Reach from SIG_B = %v, want it to reach the power-flagged entry net PWR_B", got)
	}
}

// A global label is a named-rail mark only on a net whose name reads as a rail or a ground. A signal
// drawn with one is not (agni issue 1252), and neither is a signal on a sheet the read did not open
// (agni issue 1958).
func TestMarksNamedRailNeedsARailNameBehindAGlobalLabel(t *testing.T) {
	mk := func(name, attr string) *ir.Net {
		n := tnet(name, "U1.1")
		n.Attributes = map[string]string{attr: "true"}
		return n
	}
	d := &ir.Design{Components: []*ir.Component{{RefDes: "U1"}}, Nets: []*ir.Net{
		mk("DATA0", netgraph.AttrGlobal), mk("SCL", netgraph.AttrExternal), mk("+3V3", netgraph.AttrGlobal),
		mk("VCC_IO", netgraph.AttrExternal),
	}}
	m := NewModel(d)
	for name, want := range map[string]bool{"DATA0": false, "SCL": false, "+3V3": true, "VCC_IO": true} {
		if got := MarksNamedRail(m, netNamed(m, name)); got != want {
			t.Errorf("MarksNamedRail(%s) = %v, want %v", name, got, want)
		}
	}
}

func reachedNets(m Model, start string) map[string]bool {
	out := map[string]bool{}
	for _, n := range m.Reach(netNamed(m, start), 2).Nets {
		out[n.Name] = true
	}
	return out
}
