package lib_test

import (
	"context"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	"github.com/panyam/agni/core/ident"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/readers/formats"
	_ "github.com/panyam/agni/stdlib/lib"
)

// The two circuit shapes in net.dl replaced Go helpers in core/check (agni issue 1956). These tests
// hold each member to a copy of the Go helper it replaced, on the two boards the verdict audit reads.
// A shape that drifts from the helper moves an audited verdict, so the copy is the oracle.

var shapeBoards = []struct {
	name, file string
	// The fewest nets each shape must hold on the board, so a member that answers nothing cannot
	// agree with a helper that also answers nothing and pass.
	minUnfitted, minStraps, minNothing, minOffBoard int
}{
	{"glasgow-revC3", "../../tools/samples/boards/glasgow-revC3/glasgow.kicad_sch", 1, 0, 15, 0},
	{"jetson", "../../tools/samples/boards/jetson-agx-thor-baseboard/jetson-agx-thor-baseboard.kicad_sch", 0, 4, 50, 10},
}

func shapeModel(t *testing.T, file string) check.Model {
	t.Helper()
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("sample corpus missing, run `make samples`: %v", err)
	}
	d, err := (&formats.Loader{}).ReadDesign(file)
	if err != nil {
		t.Fatalf("ReadDesign: %v", err)
	}
	return check.NewModel(d)
}

func TestConnectorsUnfittedMatchesTheGoHelper(t *testing.T) {
	for _, b := range shapeBoards {
		t.Run(b.name, func(t *testing.T) {
			m := shapeModel(t, b.file)
			held := 0
			for _, n := range m.Nets() {
				got, err := check.UnfittedConnectors(context.Background(), m, n)
				if err != nil {
					t.Fatal(err)
				}
				want := goUnfittedConnectors(m, n)
				if !slices.Equal(got, want) {
					t.Errorf("%s: net.connectors_unfitted names %v, the Go helper %v", n.Name, got, want)
				}
				if len(want) > 0 {
					held++
				}
			}
			if held < b.minUnfitted {
				t.Errorf("the helper holds on %d nets, want at least %d", held, b.minUnfitted)
			}
		})
	}
}

func TestUnfittedStrapPairMatchesTheGoHelper(t *testing.T) {
	for _, b := range shapeBoards {
		t.Run(b.name, func(t *testing.T) {
			m := shapeModel(t, b.file)
			idx := goResistorNetIndex(m)
			held := 0
			for _, n := range m.Nets() {
				got, err := check.UnfittedStrapPair(context.Background(), m, n)
				if err != nil {
					t.Fatal(err)
				}
				want := goUnfittedStrapPair(m, idx, n)
				if got != want {
					t.Errorf("%s:\n  library: %q\n  Go:      %q", n.Name, got, want)
				}
				if want != "" {
					held++
				}
			}
			if held < b.minStraps {
				t.Errorf("the helper holds on %d nets, want at least %d", held, b.minStraps)
			}
		})
	}
}

// TestNothingToProtectMatchesTheGoWalk holds net.nothing_to_protect to the Go walk it replaced, on
// every net of both boards, and on the external signal nets the ESD rules ask about in particular.
func TestNothingToProtectMatchesTheGoWalk(t *testing.T) {
	for _, b := range shapeBoards {
		t.Run(b.name, func(t *testing.T) {
			m := shapeModel(t, b.file)
			held, external := 0, 0
			for _, n := range m.Nets() {
				got, err := check.NothingToProtect(context.Background(), m, n)
				if err != nil {
					t.Fatal(err)
				}
				want := goNothingToProtect(m, n)
				if got != want {
					t.Errorf("%s: net.nothing_to_protect = %v, the Go walk %v", n.Name, got, want)
				}
				if want && check.ExternalSignalNet(m, n) {
					external++
				}
				if want {
					held++
				}
			}
			if external < b.minNothing {
				t.Errorf("the walk holds on %d external signal nets (%d nets in all), want at least %d", external, held, b.minNothing)
			}
		})
	}
}

// TestPullUpOffBoardMatchesTheGoHelper holds net.pullup_internal_connector and net.pullup_lone_part,
// through check.PullUpOffBoard's reason, to the Go helper they replaced, on every net of both boards.
func TestPullUpOffBoardMatchesTheGoHelper(t *testing.T) {
	for _, b := range shapeBoards {
		t.Run(b.name, func(t *testing.T) {
			m := shapeModel(t, b.file)
			held := 0
			for _, n := range m.Nets() {
				got, err := check.PullUpOffBoard(context.Background(), m, n)
				if err != nil {
					t.Fatal(err)
				}
				want := goPullUpOffBoard(m, n)
				if got != want {
					t.Errorf("%s:\n  library: %q\n  Go:      %q", n.Name, got, want)
				}
				if want != "" && m.IsI2CName(n.Name) {
					held++
				}
			}
			if held < b.minOffBoard {
				t.Errorf("the helper holds on %d I2C nets, want at least %d", held, b.minOffBoard)
			}
		})
	}
}

// goPullUpOffBoard is check.PullUpOffBoard as Go wrote it before agni issue 1956.
func goPullUpOffBoard(m check.Model, n *ir.Net) string {
	if n == nil {
		return ""
	}
	joined := check.JoinedRail(m, n)
	var internal, parts []string
	tps := 0
	for _, j := range joined {
		for _, c := range j.Net.GetConnections() {
			ref := c.GetComponentRef()
			if check.IsVirtualRef(ref) || !m.IsFitted(ref) || check.ZeroOhmLink(m, ref) {
				continue
			}
			switch {
			case m.HasClass(ref, check.ClassTestPoint):
				tps++
			case m.HasClass(ref, check.ClassConnector) && !m.ExposedConnector(ref):
				internal = goAppendUnique(internal, ref)
				parts = goAppendUnique(parts, ref)
			default:
				parts = goAppendUnique(parts, ref)
			}
		}
	}
	if len(internal) > 0 {
		slices.SortFunc(internal, ident.CompareNatural)
		return fmt.Sprintf("the line leaves the board through %s, which the design declares internal, so the part across it may carry the pull-up", goJoinRefs(internal))
	}
	if len(parts) == 1 && tps > 0 {
		return fmt.Sprintf("only %s and test points sit on the line, so no second device uses the bus", parts[0])
	}
	return ""
}

func goAppendUnique(xs []string, x string) []string {
	if slices.Contains(xs, x) {
		return xs
	}
	return append(xs, x)
}

// joinRefs writes "J1", "J1 and J18", or "J1, J8 and J18".
func goJoinRefs(refs []string) string {
	switch len(refs) {
	case 1:
		return refs[0]
	case 2:
		return refs[0] + " and " + refs[1]
	}
	out := refs[0]
	for _, r := range refs[1 : len(refs)-1] {
		out += ", " + r
	}
	return out + " and " + refs[len(refs)-1]
}

// goNothingToProtect is check.NothingToProtect as Go wrote it before agni issue 1956.
func goNothingToProtect(m check.Model, n *ir.Net) bool {
	if n == nil {
		return false
	}
	// conn holds the one connector the walk allows. A second carries the discharge on to whatever
	// mates with it, which the board cannot see, so it counts as damageable.
	conn := ""
	harmless := func(ref string) bool {
		if check.IsVirtualRef(ref) || !m.IsFitted(ref) || check.IsPassiveClass(m.ComponentClass(ref)) ||
			m.HasClass(ref, check.ClassTVS) || m.HasClass(ref, check.ClassZener) {
			return true
		}
		if !m.HasClass(ref, check.ClassTestConnector) && !m.ExposedConnector(ref) {
			return false
		}
		if conn == "" {
			conn = ref
		}
		return conn == ref
	}
	for _, c := range n.Connections {
		if !harmless(c.ComponentRef) {
			return false
		}
	}
	netsOf := map[string][]*ir.Net{}
	for _, o := range m.Nets() {
		for _, c := range o.Connections {
			if l := netsOf[c.ComponentRef]; len(l) == 0 || l[len(l)-1] != o {
				netsOf[c.ComponentRef] = append(l, o)
			}
		}
	}
	seen := map[string]bool{n.Name: true}
	frontier := []*ir.Net{n}
	for depth := 0; depth < check.ProtectionReachHops && len(frontier) > 0; depth++ {
		var next []*ir.Net
		for _, cur := range frontier {
			for _, c := range cur.Connections {
				ref := c.ComponentRef
				if !m.IsFitted(ref) || len(netsOf[ref]) != 2 {
					continue
				}
				if cls := m.ComponentClass(ref); !check.IsPassiveClass(cls) && cls != check.ClassNetTie || cls == check.ClassTestPoint {
					continue
				}
				for _, o := range netsOf[ref] {
					if seen[o.Name] || check.IsBusLike(m, o) || m.IsRailNet(o) {
						continue
					}
					seen[o.Name] = true
					for _, oc := range o.Connections {
						if !harmless(oc.ComponentRef) {
							return false
						}
					}
					next = append(next, o)
				}
			}
		}
		frontier = next
	}
	return true
}

// goUnfittedConnectors is check.UnfittedConnectors as Go wrote it before agni issue 1956.
func goUnfittedConnectors(m check.Model, n *ir.Net) []string {
	var refs []string
	for _, c := range n.Connections {
		ref := c.ComponentRef
		if !m.ExposedConnector(ref) {
			continue
		}
		if m.IsFitted(ref) {
			return nil
		}
		if !slices.Contains(refs, ref) {
			refs = append(refs, ref)
		}
	}
	slices.SortFunc(refs, ident.CompareNatural)
	return refs
}

// goUnfittedStrapPair is check.UnfittedStrapPair as Go wrote it before agni issue 1956. Go named the
// first pull up and the first pull down in connection order, and the library names the first pair
// in ref-des order, so this copy sorts its candidates the same way to compare the reason text.
func goUnfittedStrapPair(m check.Model, idx map[string][]*ir.Net, n *ir.Net) string {
	var ups, downs []string
	for _, c := range n.Connections {
		ref := c.ComponentRef
		if m.IsFitted(ref) || !m.HasClass(ref, check.ClassResistor) {
			continue
		}
		for _, far := range idx[ref] {
			switch {
			case far.Name == n.Name:
			case m.IsGroundNet(far):
				downs = append(downs, ref)
			case m.IsRailNet(far):
				ups = append(ups, ref)
			}
		}
	}
	if len(ups) == 0 || len(downs) == 0 {
		return ""
	}
	slices.SortFunc(ups, ident.CompareNatural)
	slices.SortFunc(downs, ident.CompareNatural)
	return fmt.Sprintf("unfitted %s pulls the net up and unfitted %s pulls it down, so floating is a strap position the designer chose, and only the part's datasheet says whether the input accepts it", ups[0], downs[0])
}

func goResistorNetIndex(m check.Model) map[string][]*ir.Net {
	idx := map[string][]*ir.Net{}
	for _, n := range m.Nets() {
		for _, c := range n.Connections {
			ref := c.ComponentRef
			if !m.HasClass(ref, check.ClassResistor) || slices.Contains(idx[ref], n) {
				continue
			}
			idx[ref] = append(idx[ref], n)
		}
	}
	return idx
}

// The corpus reads its boards without their design intent, so no connector there is declared
// internal. This control declares J2 a module socket on SDA, joined to it through R0, a zero-ohm
// link. Both shapes agree with the Go helper, and the reason names J2 across the link (agni issues
// 1911, 1956). SCL has U1 alone beside TP1, the lone-part case.
func TestPullUpOffBoardReadsAnInternalConnectorAcrossAZeroOhmLink(t *testing.T) {
	part := func(ref, class, value string) *ir.Component {
		c := &ir.Component{RefDes: ref, DeviceClasses: classify.Tags(class)}
		if value != "" {
			zero := 0.0
			c.Value = &ir.Quantity{Input: value, Value: &zero, Unit: check.UnitOhm}
		}
		return c
	}
	d := &ir.Design{
		Components: []*ir.Component{part("U1", "ic", ""), part("U2", "ic", ""), part("R0", "resistor", "0"), part("J2", "connector", ""), part("TP1", "test_point", "")},
		Nets: []*ir.Net{
			{Name: "SDA", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}, {ComponentRef: "U2", PinRef: "1"}, {ComponentRef: "R0", PinRef: "1"}}},
			{Name: "SDA_MOD", Connections: []*ir.Connection{{ComponentRef: "R0", PinRef: "2"}, {ComponentRef: "J2", PinRef: "1"}}},
			{Name: "SCL", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "2"}, {ComponentRef: "TP1", PinRef: "1"}}},
		},
	}
	m := check.NewModel(d, check.WithIntent(&configpb.DesignIntent{Components: map[string]*configpb.ComponentIntent{"J2": {Exposure: "internal"}}}))
	want := map[string]string{
		"SDA": "the line leaves the board through J2, which the design declares internal, so the part across it may carry the pull-up",
		"SCL": "only U1 and test points sit on the line, so no second device uses the bus",
	}
	for _, n := range m.Nets() {
		got, err := check.PullUpOffBoard(context.Background(), m, n)
		if err != nil {
			t.Fatal(err)
		}
		if got != goPullUpOffBoard(m, n) {
			t.Errorf("%s: library %q, Go %q", n.Name, got, goPullUpOffBoard(m, n))
		}
		if w, ok := want[n.Name]; ok && got != w {
			t.Errorf("%s: %q, want %q", n.Name, got, w)
		}
	}
}
