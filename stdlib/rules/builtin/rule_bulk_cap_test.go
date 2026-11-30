package builtin

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/netgraph"
	"github.com/panyam/agni/readers/formats"
)

// declaredRailDesign is an IPC-2581-style netlist. N$17 feeds U1 and its name says nothing, but the
// source declares it a rail, the way LogicalNet/@netClass="POWER" does. capped puts C1 across it.
func declaredRailDesign(capped bool) *ir.Design {
	nets := map[string][]string{"N$17": {"U1.1"}, "GND": {"U1.2"}}
	if capped {
		nets["N$17"] = append(nets["N$17"], "C1.1")
		nets["GND"] = append(nets["GND"], "C1.2")
	}
	d := pinDesign(map[string][]supplyPin{
		"U1": {{"VDD", "1", pass}, {"GND", "2", pass}}, "C1": twoPin(),
	}, nets)
	d.SourceFormat = "ipc-2581"
	for _, n := range d.Nets {
		if n.Name == "N$17" {
			n.Attributes = map[string]string{classify.AttrDeclaredRole: classify.RoleToken(ir.Role_ROLE_RAIL)}
		}
	}
	classify.Stamp(d)
	classify.StampNetRoles(d)
	return d
}

// A rail the source declares is a named rail, though no power symbol or global label marks it. IPC-2581
// states the role outright, and it is the only rail-naming channel that format has (agni issue 426).
func TestBulkCapJudgesARailTheSourceDeclares(t *testing.T) {
	for _, tc := range []struct {
		capped bool
		want   check.Outcome
	}{
		{true, check.Pass},
		{false, check.Fail},
	} {
		d := declaredRailDesign(tc.capped)
		if got := verdictOn(t, bulkCap, d, "N$17"); got != string(tc.want) {
			t.Errorf("capped=%v: bulk-cap on N$17 = %q, want %q", tc.capped, got, tc.want)
		}
		specFires := len(bulkCapSpec.Eval(context.Background(), check.NewModel(d))) > 0
		if specFires != (tc.want == check.Fail) {
			t.Errorf("capped=%v: bulk-cap's spec twin fires = %v, want %v", tc.capped, specFires, tc.want == check.Fail)
		}
	}
}

// A plain netlist names no rail by any channel bulk-cap reads, so its empty considered set would claim
// that nothing was in scope. The rule reports not-applicable with a reason instead (agni issue 426).
func TestBulkCapGatedWhenNoNetIsMarkedARail(t *testing.T) {
	plain := func() *ir.Design {
		d := pinDesign(map[string][]supplyPin{"U1": {{"VDD", "1", pass}, {"GND", "2", pass}}},
			map[string][]string{"+3V3": {"U1.1"}, "GND": {"U1.2"}})
		d.SourceFormat = "edif-2.0.0"
		return d
	}
	d := plain()
	classify.Stamp(d)
	ok, reason := check.Available(bulkCap, check.NewModel(d))
	if ok {
		t.Fatal("bulk-cap is available on a netlist that marks no net as a rail")
	}
	if !strings.Contains(reason, "rail") {
		t.Errorf("reason = %q, want it to say no net is marked a rail", reason)
	}

	for _, mark := range []struct {
		name string
		set  func(*ir.Net)
	}{
		{"global", func(n *ir.Net) { n.Attributes = map[string]string{netgraph.AttrGlobal: "true"} }},
		{"external", func(n *ir.Net) { n.Attributes = map[string]string{netgraph.AttrExternal: "true"} }},
		{"power flag", func(n *ir.Net) { n.Attributes = map[string]string{netgraph.AttrPowerDriven: "true"} }},
		{"declared rail", func(n *ir.Net) {
			n.Attributes = map[string]string{classify.AttrDeclaredRole: classify.RoleToken(ir.Role_ROLE_RAIL)}
		}},
		{"power symbol", func(n *ir.Net) {
			n.Connections = append(n.Connections, &ir.Connection{ComponentRef: "#PWR01", PinRef: "1",
				Attributes: map[string]string{"direction": "power_in"}})
		}},
	} {
		d := plain()
		for _, n := range d.Nets {
			if n.Name == "+3V3" {
				mark.set(n)
			}
		}
		classify.Stamp(d)
		classify.StampNetRoles(d)
		if ok, reason := check.Available(bulkCap, check.NewModel(d)); !ok {
			t.Errorf("%s: bulk-cap gated (%q), want available once a net carries the mark", mark.name, reason)
		}
	}
}

// An OrCAD Capture power port named P5V marks a rail the lexicon cannot read from the name. The EDIF
// reader stamps the port and the role pass declares the net a rail, so bulk-cap judges it as it
// judges a KiCad net under a power symbol (agni issue 1958). The off-page SIGOUT stays unjudged.
func TestBulkCapJudgesAnEDIFPowerPortWhateverItsName(t *testing.T) {
	d, err := (&formats.Loader{}).ReadDesign("../../../readers/edif/testdata/power-ports.edf")
	if err != nil {
		t.Fatal(err)
	}
	for net, want := range map[string]bool{"VCC": true, "P5V": true, "SIGOUT": false} {
		if got := verdictOn(t, bulkCap, d, net) != ""; got != want {
			t.Errorf("bulk-cap judges %s = %v, want %v", net, got, want)
		}
	}
}
