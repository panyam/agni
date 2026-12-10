package check

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

func TestSplitBoardKeepsEachNetsPiecesInOrder(t *testing.T) {
	p := SplitBoard(viewBoard())
	var names []string
	for _, e := range p.Index.GetNets() {
		names = append(names, e.GetNet()+":"+strings.Join(e.GetLayers(), ","))
	}
	if got := strings.Join(names, " "); got != "VBUS:F.Cu GND:B.Cu CLK:F.Cu,In1.Cu" {
		t.Errorf("index = %q, want each net in board order with the layers it reaches", got)
	}
	var layers []string
	for _, l := range p.Layers {
		layers = append(layers, l.GetLayer())
	}
	if got := strings.Join(layers, " "); got != "F.Cu B.Cu In1.Cu" {
		t.Errorf("layers = %q, want the order the board first reaches them", got)
	}
	in1 := p.Layers[2].GetNets()
	if len(in1) != 1 || in1[0].GetNet() != "CLK" || in1[0].GetSegments()[0].GetSeq() != 1 {
		t.Errorf("In1.Cu = %+v, want CLK's second segment, numbered 1", in1)
	}
	if len(p.Index.GetZones()) != 1 || len(p.Placements.GetPlacements()) != 1 {
		t.Errorf("zones %d, placements %d, want 1 each", len(p.Index.GetZones()), len(p.Placements.GetPlacements()))
	}
}

// countingLayers is a layers kind service that counts the layers it hands out, and fails while err
// is set.
type countingLayers struct {
	inner memParts[*geom.BoardLayerCopper]
	got   []string
	err   error
}

func (c *countingLayers) Get(ctx context.Context, ref string) (*geom.BoardLayerCopper, error) {
	ls, err := c.BatchGet(ctx, []string{ref})
	if err != nil {
		return nil, err
	}
	return ls[0], nil
}

func (c *countingLayers) BatchGet(ctx context.Context, refs []string) ([]*geom.BoardLayerCopper, error) {
	if c.err != nil {
		return nil, c.err
	}
	c.got = append(c.got, refs...)
	return c.inner.BatchGet(ctx, refs)
}

func partsModel(t *testing.T) (Model, *countingLayers, *BoardPartsSource) {
	t.Helper()
	bg := viewBoard()
	src := PartsFromPieces(SplitBoard(bg), nil)
	layers := &countingLayers{inner: src.Layers.(memParts[*geom.BoardLayerCopper])}
	src.Layers = layers
	return NewModel(&ir.Design{}, WithBoardParts(src, 1e6)), layers, &src
}

// A rule that reads one net decodes only the layers that net's copper sits on (agni issue 2302).
func TestAReadOfOneNetFetchesOnlyItsLayers(t *testing.T) {
	m, layers, _ := partsModel(t)
	n, ok, err := m.Board().Net(context.Background(), "GND")
	if err != nil || !ok || len(n.Segments) != 1 || n.Segments[0].Layer != "B.Cu" {
		t.Fatalf("Net(GND) = %+v, %v, %v", n, ok, err)
	}
	if !slices.Equal(layers.got, []string{"B.Cu"}) {
		t.Errorf("fetched layers %v, want B.Cu alone", layers.got)
	}
	layers.got = nil
	if _, err := m.Board().Nets(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(layers.got, []string{"F.Cu", "B.Cu", "In1.Cu"}) {
		t.Errorf("every net fetched layers %v, want each layer once", layers.got)
	}
	if m.BoardUnitsPerMm() != 1e6 || !m.HasBoard() {
		t.Errorf("units %v, has board %v, want the catalog's units and a board", m.BoardUnitsPerMm(), m.HasBoard())
	}
}

// Listing the copper layers decodes none, and reading one layer decodes that layer alone (agni issue
// 2302).
func TestALayerReadDecodesThatLayerAlone(t *testing.T) {
	m, layers, _ := partsModel(t)
	ctx := context.Background()
	names, err := m.Board().CopperLayers(ctx)
	if err != nil || !slices.Equal(names, []string{"F.Cu", "B.Cu", "In1.Cu"}) {
		t.Fatalf("CopperLayers = %v, %v", names, err)
	}
	if len(layers.got) != 0 {
		t.Fatalf("listing the layers decoded %v", layers.got)
	}
	l, ok, err := m.Board().Layer(ctx, "F.Cu")
	if err != nil || !ok {
		t.Fatalf("Layer(F.Cu): ok %v, %v", ok, err)
	}
	if !slices.Equal(layers.got, []string{"F.Cu"}) {
		t.Errorf("decoded %v, want F.Cu alone", layers.got)
	}
	var nets []string
	for _, n := range l.Nets {
		nets = append(nets, n.Net)
	}
	if !slices.Equal(nets, []string{"VBUS", "CLK"}) || l.Nets[1].Rank != 2 {
		t.Errorf("F.Cu holds %v (CLK rank %d), want VBUS and CLK in board order, CLK third", nets, l.Nets[len(l.Nets)-1].Rank)
	}
}

// A failed part read is an error, and the board keeps nothing from it, so the next read tries again.
func TestAFailedPartReadIsNotKept(t *testing.T) {
	boom := errors.New("store unreachable")
	_, layers, src := partsModel(t)
	index := src.Index
	down := true
	src.Index = func(ctx context.Context) (*geom.BoardNetIndex, error) {
		if down {
			return nil, boom
		}
		return index(ctx)
	}
	// The model copied the source when it was built, so rebuild it over the wrapped index.
	m := NewModel(&ir.Design{}, WithBoardParts(*src, 1e6))
	ctx := context.Background()
	if _, err := m.Board().NetNames(ctx); !errors.Is(err, boom) {
		t.Fatalf("NetNames with the index unreachable = %v, want its error", err)
	}
	down = false
	if names, err := m.Board().NetNames(ctx); err != nil || len(names) != 3 {
		t.Fatalf("NetNames once the index is back = %v, %v, want the three nets", names, err)
	}
	layers.err = boom
	if ns, err := m.Board().Nets(ctx); !errors.Is(err, boom) || ns != nil {
		t.Errorf("Nets with the layers unreachable = %v, %v, want no nets and the error", ns, err)
	}
	layers.err = nil
	if ns, err := m.Board().Nets(ctx); err != nil || len(ns) != 3 {
		t.Errorf("Nets once the layers are back = %d, %v, want the three nets", len(ns), err)
	}
}
