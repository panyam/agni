package render

import (
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// openingsBoard is a front part with four pads and a paste window. R1 has 0.05 mm of mask margin
// and a paste opening shrunk 0.1 mm on x and 0.05 mm on y. C1 is a circle with no margin, J1 a
// roundrect, H1 a through-hole pad that opens both masks, and W1 a paste-only window.
func openingsBoard() *geom.BoardGeometry {
	mm := func(v float64) int64 { return int64(v * 1e6) }
	m := mm(0.05)
	ratio := 0.25
	pad := func(n, shape string, w, h float64, layers ...string) *geom.Pad {
		return &geom.Pad{Number: n, At: &geom.Point{}, Shape: shape, Size: &geom.Point{X: mm(w), Y: mm(h)}, Layers: layers}
	}
	r1 := pad("1", "rect", 2, 1, "F.Cu", "F.Paste", "F.Mask")
	r1.MaskMargin = &m
	r1.PasteMargin = &geom.Point{X: -mm(0.1), Y: -mm(0.05)}
	j1 := pad("1", "roundrect", 2, 1, "F.Cu", "F.Mask")
	j1.RoundRatio = &ratio
	j1.MaskMargin = &m
	place := func(ref string, x float64, pads []*geom.Pad, openings ...*geom.Pad) *geom.ComponentPlacement {
		return &geom.ComponentPlacement{RefDes: ref, At: &geom.Point{X: mm(x), Y: 0}, Layer: "F.Cu", Pads: pads, Openings: openings}
	}
	return &geom.BoardGeometry{
		UnitNm: 1,
		Placements: []*geom.ComponentPlacement{
			place("R1", 0, []*geom.Pad{r1}),
			place("C1", 10, []*geom.Pad{pad("1", "circle", 1, 1, "F.Cu", "F.Mask")}),
			place("J1", 20, []*geom.Pad{j1}),
			place("H1", 30, []*geom.Pad{pad("1", "circle", 1.5, 1.5, "*.Cu", "*.Mask")}),
			place("W1", 40, nil, pad("", "rect", 1, 1, "F.Paste")),
		},
	}
}

// Each pad opens on the mask and paste layers its layers name, grown or shrunk by its margin, and a
// window with no copper opens at its own size (agni issue 2226).
func TestPadOpeningsTakeTheirMargins(t *testing.T) {
	type want struct {
		w, h  int64
		shape string
		ratio float64
	}
	wants := map[string]want{
		"R1 F.Mask":  {2_100_000, 1_100_000, "roundrect", 0.05 / 1.1},
		"R1 F.Paste": {1_800_000, 900_000, "rect", 0},
		"C1 F.Mask":  {1_000_000, 1_000_000, "circle", 0},
		"J1 F.Mask":  {2_100_000, 1_100_000, "roundrect", (0.25 + 0.05) / 1.1},
		"H1 F.Mask":  {1_500_000, 1_500_000, "circle", 0},
		"H1 B.Mask":  {1_500_000, 1_500_000, "circle", 0},
		"W1 F.Paste": {1_000_000, 1_000_000, "rect", 0},
	}
	got := map[string]want{}
	for _, o := range padOpenings(openingsBoard()) {
		r := 0.0
		if o.pad.RoundRatio != nil {
			r = *o.pad.RoundRatio
		}
		got[o.pl.GetRefDes()+" "+o.layer] = want{o.pad.GetSize().GetX(), o.pad.GetSize().GetY(), o.pad.GetShape(), r}
		if o.pad.GetDrill() != 0 {
			t.Errorf("%s %s keeps its drill", o.pl.GetRefDes(), o.layer)
		}
	}
	if len(got) != len(wants) {
		t.Errorf("%d openings, want %d: %v", len(got), len(wants), got)
	}
	for k, w := range wants {
		g := got[k]
		if g.w != w.w || g.h != w.h || g.shape != w.shape || (g.ratio-w.ratio) > 1e-9 || (w.ratio-g.ratio) > 1e-9 {
			t.Errorf("%s = %+v, want %+v", k, g, w)
		}
	}
}

// A board's mask and paste windows list as rows of their kind, hidden by default, and each packs in
// a chunk of its own, so a viewer fetches them only when a reader shows them (agni issue 2226).
func TestMaskAndPasteWindowsAreHiddenRowsWithChunksOfTheirOwn(t *testing.T) {
	b := openingsBoard()
	kinds := map[string]string{}
	for _, r := range BoardLayers(b) {
		kinds[r.GetName()] = r.GetKind()
		if (r.GetKind() == "mask" || r.GetKind() == "paste") && !r.GetHiddenByDefault() {
			t.Errorf("row %s is not hidden by default", r.GetName())
		}
	}
	for name, kind := range map[string]string{"F.Mask": "mask", "B.Mask": "mask", "F.Paste": "paste"} {
		if kinds[name] != kind {
			t.Errorf("row %s kind %q, want %q", name, kinds[name], kind)
		}
	}
	prims := map[string]int{}
	for _, c := range PackBoardLayers(b, []string{"F.Mask", "B.Mask", "F.Paste"}) {
		prims[c.GetLayer()] = len(c.GetPrimitives()) / primRecordBytes
	}
	// F.Mask has R1, C1, J1 and H1, B.Mask H1, and F.Paste R1 and W1.
	for name, n := range map[string]int{"F.Mask": 4, "B.Mask": 1, "F.Paste": 2} {
		if prims[name] != n {
			t.Errorf("chunk %s has %d primitives, want %d", name, prims[name], n)
		}
	}
}
