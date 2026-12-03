package copperraster

import (
	"math"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

const mil = 25400.0

// grid is a 1-mil bitmap over a 1-inch square with its corner at the origin.
func grid() *Bitmap { return New(0, 0, 1000*25400, 1000*25400, 25400) }

func film(body string) string {
	return "G04 Layer:  ETCH/TOP*\n%FSLAX25Y25*MOIN*%\n%IR0*IPPOS*OFA0.00000B0.00000*MIA0B0*SFA1.00000B1.00000*%\n" + body + "M02*\n"
}

func TestAFilmDrawsItsTracksAndFlashes(t *testing.T) {
	tracks, lands := grid(), grid()
	f, err := DrawGerber(strings.NewReader(film(
		"%ADD10C,.01*%\n%ADD11R,.04X.02*%\nG54D10*\nX10000Y10000D02*\nX50000Y10000D01*\nG54D11*\nX80000Y80000D03*\n")), tracks, lands)
	if err != nil {
		t.Fatal(err)
	}
	if f.Etch != "TOP" || f.Draws != 1 || f.Flashes != 1 {
		t.Errorf("film %+v, want ETCH TOP with one draw and one flash", f)
	}
	// A 0.4 in by 10 mil stroke with round ends, and a 40 by 20 mil flash, at 1 mil a pixel.
	if n := tracks.Count(); n < 4000 || n > 4200 {
		t.Errorf("track drew %d pixels, want about 4,080", n)
	}
	if n := lands.Count(); n < 780 || n > 820 {
		t.Errorf("flash drew %d pixels, want about 800", n)
	}
	if !lands.Get(800, 800) || lands.Get(830, 800) {
		t.Error("the flash is not centred on (0.8, 0.8) in")
	}
}

// A dark region fills its area, and a clear region or a clear draw erases what lies under it, which
// is how Allegro plots a pour and its voids (agni 1357).
func TestARegionFillsAndAClearRegionCutsIt(t *testing.T) {
	b := grid()
	f, err := DrawGerber(strings.NewReader(film(
		"%ADD10C,.01*%\nG54D10*\nG36*\nX0Y0D02*\nX50000Y0D01*\nX50000Y50000D01*\nX0Y50000D01*\nX0Y0D01*\nG37*\n"+
			"%LPC*%\nG36*\nX10000Y10000D02*\nX20000Y10000D01*\nX20000Y20000D01*\nX10000Y20000D01*\nX10000Y10000D01*\nG37*\n"+
			"X30000Y30000D02*\nX40000Y30000D01*\n%LPD*%\n")), b, b)
	if err != nil {
		t.Fatal(err)
	}
	if f.Regions != 2 || f.Clear != 2 {
		t.Errorf("counted %+v, want two regions and two clear operations", f)
	}
	// The grid is a mil a pixel, so the 0.5 in square is 500 pixels a side and the void 100.
	// The clear draw along y = 0.3 in cuts a 10 mil line out of the square too.
	if !b.Get(250, 400) || b.Get(150, 150) || b.Get(350, 300) {
		t.Errorf("the square is copper at (250, 400) %v, the void at (150, 150) %v and the clear draw at (350, 300) %v", b.Get(250, 400), b.Get(150, 150), b.Get(350, 300))
	}
	if n, want := b.Count(), 500*500-100*100-100*10; n < want-2000 || n > want+2000 {
		t.Errorf("drew %d pixels, want about %d", n, want)
	}
}

func TestAnArcFollowsItsCentre(t *testing.T) {
	b := grid()
	// A counter-clockwise half circle of radius 0.2 in about (0.5, 0.5).
	_, err := DrawGerber(strings.NewReader(film(
		"%ADD10C,.01*%\nG54D10*\nG75*\nX70000Y50000D02*\nG03X30000Y50000I-20000J0D01*\n")), b, b)
	if err != nil {
		t.Fatal(err)
	}
	if !b.Get(500, 700) || b.Get(500, 300) {
		t.Error("the arc did not pass over the top of its circle, or passed under it")
	}
}

func TestMacrosDrawTheirShape(t *testing.T) {
	b := grid()
	_, err := DrawGerber(strings.NewReader(film(
		"%AMSQ*\n21,1,.04,.04,0.0,0.0,45.*%\n%ADD10SQ*%\n%AMTRI*\n4,1,3,\n0,0,\n.04,0,\n0,.04,\n0,0,\n0.0*%\n%ADD11TRI*%\n"+
			"G54D10*\nX20000Y20000D03*\nG54D11*\nX60000Y60000D03*\n")), b, b)
	if err != nil {
		t.Fatal(err)
	}
	// A 40 mil square turned 45 degrees reaches 28 mil along each axis from its centre.
	if !b.Get(200, 226) || b.Get(200, 232) {
		t.Error("the turned square's corner is not where 45 degrees puts it")
	}
	// The triangle covers its right-angle corner and not the far side of its hypotenuse.
	if !b.Get(605, 605) || b.Get(635, 635) {
		t.Error("the outline macro did not fill its triangle")
	}
}

func TestAFilmOutsideTheSubsetIsRefused(t *testing.T) {
	for name, body := range map[string]string{
		"step and repeat":  "%SRX2Y2I1J1*%\n",
		"single quadrant":  "G74*\n",
		"other macro":      "%AMX*\n1,1,.01,0,0*%\n",
		"offset image":     "%OFA1B0*%\n",
		"unknown aperture": "%ADD10P,.01X6*%\n",
		"unsupported word": "%ADD10C,.01*%\nG54D10*\nX0Y0K5D01*\n",
		"no end of file":   "",
	} {
		src := film(body)
		if name == "no end of file" {
			src = strings.TrimSuffix(src, "M02*\n")
		}
		if _, err := DrawGerber(strings.NewReader(src), grid(), grid()); err == nil {
			t.Errorf("%s: drew without an error", name)
		}
	}
}

func TestOverlapAndCovered(t *testing.T) {
	a, b := grid(), grid()
	a.Rect(200*mil, 200*mil, 100*mil, 100*mil, 0)
	b.Rect(250*mil, 200*mil, 100*mil, 100*mil, 0)
	if o := Overlap(a, a); o != 1 {
		t.Errorf("a bitmap overlaps itself %.3f, want 1", o)
	}
	if o := Overlap(a, b); o < 0.32 || o > 0.35 {
		t.Errorf("two squares sharing half their width overlap %.3f, want a third", o)
	}
	if c := Covered(a, Union(a, b)); c != 1 {
		t.Errorf("a union covers %.3f of its part, want all", c)
	}
}

// TestABoardArcDrawsAlongTheCurve draws a quarter-circle track of radius 0.5 inch about (0.5, 0.5)
// inch and checks the copper at the arc's mid point, and none at its chord's.
func TestABoardArcDrawsAlongTheCurve(t *testing.T) {
	const in = int64(1000 * mil)
	half := float64(in) / 2
	m := in/2 + int64(math.Round(half*math.Sqrt2/2))
	g := &geom.BoardGeometry{UnitNm: 1, Nets: []*geom.NetCopper{{Net: "N", Segments: []*geom.TrackSegment{{
		A:     &geom.Point{X: in, Y: in / 2},
		Mid:   &geom.Point{X: m, Y: m},
		B:     &geom.Point{X: in / 2, Y: in},
		Width: 10 * mil, Layer: "F.Cu",
	}}}}}
	tracks := grid()
	DrawBoardLayer(g, "F.Cu", []string{"F.Cu"}, tracks, tracks)
	if !tracks.Get(854, 854) {
		t.Error("no copper at the arc's mid point (0.854, 0.854) in")
	}
	if tracks.Get(750, 750) {
		t.Error("copper at the chord's mid point (0.75, 0.75) in, so the arc drew as its chord")
	}
}

// A chamfered land and a roundrect fill their own outlines, not their rectangle extent (agni
// 2105). Each pad is 200 mil square at (500, 500) mil, so a point 3 mil in from a corner is copper
// only on a square corner. A chamfer of 0.25 cuts 50 mil, and the default round_ratio rounds by 50
// mil. A padstack land takes the same path as a pad's own shape.
func TestAChamferedOrRoundedLandFillsItsOutline(t *testing.T) {
	const side = int64(200 * mil)
	zero := 0.0
	all := &geom.Chamfer{Ratio: 0.25, Corners: []string{"top_left", "top_right", "bottom_left", "bottom_right"}}
	for _, c := range []struct {
		name   string
		land   *geom.PadShape
		corner bool
	}{
		{"rect", &geom.PadShape{Shape: "rect"}, true},
		{"chamfered rect", &geom.PadShape{Shape: "rect", Chamfer: all}, false},
		{"roundrect at the default ratio", &geom.PadShape{Shape: "roundrect"}, false},
		{"roundrect at ratio 0", &geom.PadShape{Shape: "roundrect", RoundRatio: &zero}, true},
	} {
		for _, stack := range []bool{false, true} {
			sh := c.land
			sh.Size = &geom.Point{X: side, Y: side}
			pad := &geom.Pad{Number: "1", At: &geom.Point{}, Shape: sh.Shape, Size: sh.Size, Chamfer: sh.Chamfer, RoundRatio: sh.RoundRatio, Layers: []string{"F.Cu"}}
			g := &geom.BoardGeometry{UnitNm: 1, Placements: []*geom.ComponentPlacement{{RefDes: "U1", At: &geom.Point{X: int64(500 * mil), Y: int64(500 * mil)}, Pads: []*geom.Pad{pad}}}}
			if stack {
				pad.Padstack = "ps"
				g.Padstacks = []*geom.Padstack{{Id: "ps", Layers: []*geom.PadstackLayer{{Layer: "F.Cu", Pad: sh}}}}
			}
			lands := grid()
			DrawBoardLayer(g, "F.Cu", []string{"F.Cu"}, lands, lands)
			if !lands.Get(500, 500) || !lands.Get(597, 500) {
				t.Errorf("%s (padstack %v): no copper at its centre or its right edge", c.name, stack)
			}
			for _, p := range [][2]int{{597, 597}, {403, 403}, {597, 403}, {403, 597}} {
				if got := lands.Get(p[0], p[1]); got != c.corner {
					t.Errorf("%s (padstack %v): copper at (%d, %d) mil = %v, want %v", c.name, stack, p[0], p[1], got, c.corner)
				}
			}
		}
	}
}
