package formats

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/core/diff"
)

// The markup walk (agni issue 1612) reopens the cut at its next revision and reads each mark's
// state, so the two must differ in the three ways the walk expects and no other. C34 is removed,
// so its two pins leave GND and Net-(U6-SENSE). C38's value changes. UART3_DEBUG.TX is renamed.
func TestTheRevisedCutDiffersFromTheCutInThreeWays(t *testing.T) {
	boards := filepath.Join("..", "..", "examples", "cross-probe-project", "boards")
	l := &Loader{}
	a, err := l.ReadDesign(filepath.Join(boards, "jetson-cut", "jetson-cut.kicad_sch"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := l.ReadDesign(filepath.Join(boards, "jetson-cut-r2", "jetson-cut.kicad_sch"))
	if err != nil {
		t.Fatal(err)
	}
	r := diff.Designs(a, b)
	var got []string
	for _, c := range r.ComponentsAdded {
		got = append(got, "added "+c)
	}
	for _, c := range r.ComponentsRemoved {
		got = append(got, "removed "+c)
	}
	for _, c := range r.ComponentsChanged {
		got = append(got, fmt.Sprintf("changed %s %s %s -> %s", c.RefDes, c.Field, c.Old, c.New))
	}
	for _, n := range r.Nets {
		got = append(got, fmt.Sprintf("net %s %s %s +%v -%v", n.Kind, n.OldName, n.Name, n.Added, n.Removed))
	}
	slices.Sort(got)
	want := []string{
		"changed C38 Value C_100n_0402 -> C_220n_0402",
		"net hard  GND +[] -[C34.1]",
		"net hard  Net-(U6-SENSE) +[] -[C34.2]",
		"net renamed /USB Debug, PD/UART3_DEBUG.TX /USB Debug, PD/UART3_DEBUG_TXD +[] -[]",
		"removed C34",
	}
	if !slices.Equal(got, want) {
		t.Errorf("the cut and its revision differ by\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}

	// The board went through the same edits, so a click on the renamed net or C38 in the walk
	// still finds its copper.
	g, err := l.BoardGeometry(filepath.Join(boards, "jetson-cut-r2", "jetson-cut.kicad_pcb"))
	if err != nil {
		t.Fatal(err)
	}
	netOf := map[[2]string]string{}
	for _, n := range b.Nets {
		for _, c := range n.Connections {
			netOf[[2]string{c.ComponentRef, c.PinRef}] = n.Name
		}
	}
	placed, onTXD := map[string]bool{}, 0
	for _, p := range g.Placements {
		placed[p.RefDes] = true
		for _, pad := range p.Pads {
			want, ok := netOf[[2]string{p.RefDes, pad.Number}]
			if !ok || pad.Net == "" {
				continue
			}
			if pad.Net != want {
				t.Errorf("%s pad %s is on %q on the board and %q on the schematic", p.RefDes, pad.Number, pad.Net, want)
			}
			if strings.HasSuffix(pad.Net, "/UART3_DEBUG_TXD") {
				onTXD++
			}
		}
	}
	if placed["C34"] || !placed["C38"] || onTXD == 0 {
		t.Errorf("the revised board places C34 %v and C38 %v, with %d pads on UART3_DEBUG_TXD; want C38 alone and at least one pad", placed["C34"], placed["C38"], onTXD)
	}
}
