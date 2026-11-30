package lib_test

import (
	"context"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/ident"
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
	minUnfitted, minStraps int
}{
	{"glasgow-revC3", "../../tools/samples/boards/glasgow-revC3/glasgow.kicad_sch", 1, 0},
	{"jetson", "../../tools/samples/boards/jetson-agx-thor-baseboard/jetson-agx-thor-baseboard.kicad_sch", 0, 4},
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
