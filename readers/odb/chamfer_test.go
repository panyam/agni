package odb

import (
	"math"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
)

// A chamfered rectangle's symbol names its cut and its corners (agni 2095). The cut becomes a ratio
// of the smaller side, as KiCad keeps it. The spec numbers the corners counter-clockwise from the
// top right, so 1 is top_right, 2 top_left, 3 bottom_left and 4 bottom_right, and a symbol with no
// corner list cuts all four. The first two are royalblue54L-feather's J2.1 and J1.3 as kicad-cli's
// export writes them, and the KiCad board gives both a ratio of 0.25.
func TestChamferedRectSymbolsKeepTheirCorners(t *testing.T) {
	for _, c := range []struct {
		name, corners string
		ratio         float64
	}{
		{"rect1700.0x1700.0xc425.0", "top_left top_right bottom_left bottom_right", 0.25},
		{"rect1700.0x1700.0xc425.0x124", "top_left top_right bottom_right", 0.25},
		{"rect100x50xc10x3", "bottom_left", 0.2},
		{"rect100x50xc10x13", "top_right bottom_left", 0.2},
	} {
		got := parseSymbol(symbolRef{name: c.name, nm: 1000})
		if got.shape != "chamfered_rect" || got.chamfer == nil {
			t.Errorf("parseSymbol(%q) = %+v, want a chamfered_rect with a chamfer", c.name, got)
			continue
		}
		if s := strings.Join(got.chamfer.GetCorners(), " "); s != c.corners || math.Abs(got.chamfer.GetRatio()-c.ratio) > 1e-12 {
			t.Errorf("parseSymbol(%q) chamfer = %v, want %v at %q", c.name, got.chamfer, c.ratio, c.corners)
		}
	}
	if got := parseSymbol(symbolRef{name: "rect1200.0x1400.0xr300.0", nm: 1000}); got.chamfer != nil {
		t.Errorf("a rounded rectangle has chamfer %v, want none", got.chamfer)
	}
}

// A pad feature turns its symbol clockwise, and orient 9 then mirrors it in x (the spec's "Rotation
// and Mirroring"). U1's two pads draw rect60x40xc10x2, cut at its top left, each turned 90 degrees
// clockwise. That puts U1.1's cut at the top right of the board, and the mirror puts U1.2's at the
// top left. The contract's corners, placed through PlaceLand, cut those board corners.
func TestAChamferedPadFeatureCutsItsBoardCorner(t *testing.T) {
	fsys := jobWith(t, "testdata/inch-job", map[string]string{
		"steps/pcb/layers/top/features": strings.Join([]string{
			"UNITS=INCH",
			"$0 r10",
			"$1 rect60x40xc10x2",
			"$2 mypad",
			"P 0.5 0.55 1 P 0 8 90",
			"P 0.5 0.45 1 P 0 9 90",
			"L 0.5 0.55 0.8 0.55 0 P 0",
			"A 0.8 0.55 0.9 0.65 0.8 0.65 0 P 0 N",
			"P 0.9 0.65 0 P 0 0",
			"S P 0",
			"OB 1.12 0.17 I",
			"OS 1.18 0.17",
			"OS 1.18 0.23",
			"OS 1.12 0.23",
			"OS 1.12 0.17",
			"OE",
			"SE",
			"P 1.2 0.3 2 P 0 0",
			"",
		}, "\n"),
	})
	_, g := readJob(t, fsys)
	u1 := placement(t, g, "U1")
	const inch = 25_400_000
	for _, c := range []struct {
		pin      string
		cx, cy   float64
		cutRight bool
	}{
		{"1", 0.5, 0.55, true},
		{"2", 0.5, 0.45, false},
	} {
		var pad *geom.Pad
		for _, p := range u1.GetPads() {
			if p.GetNumber() == c.pin {
				pad = p
			}
		}
		if pad == nil {
			t.Fatalf("no U1.%s", c.pin)
		}
		if s := strings.Join(pad.GetChamfer().GetCorners(), " "); pad.GetShape() != "chamfered_rect" || s == "" {
			t.Fatalf("U1.%s is %q with chamfer %v, want a chamfered_rect with one cut corner", c.pin, pad.GetShape(), pad.GetChamfer())
		}
		// Turned a quarter, the 60 by 40 mil pad spans 40 mil across and 60 mil up the board.
		top := [2]float64{(c.cx - 0.02) * inch, (c.cy + 0.03) * inch}
		if c.cutRight {
			top[0] = (c.cx + 0.02) * inch
		}
		var square int
		cutGone := true
		for _, q := range geomath.ChamferOutline(float64(pad.GetSize().GetX()), float64(pad.GetSize().GetY()), pad.GetChamfer(), 0) {
			x, y := geomath.PlaceLand(u1, pad, q[0], q[1])
			if math.Abs(x-top[0]) < 2 && math.Abs(y-top[1]) < 2 {
				cutGone = false
			}
			if math.Abs(math.Abs(x-c.cx*inch)-0.02*inch) < 2 && math.Abs(math.Abs(y-c.cy*inch)-0.03*inch) < 2 {
				square++
			}
		}
		if !cutGone || square != 3 {
			t.Errorf("U1.%s keeps %d square corners and its cut corner at %v is cut = %v, want 3 and the cut at the top %s",
				c.pin, square, top, cutGone, map[bool]string{true: "right", false: "left"}[c.cutRight])
		}
	}
}
