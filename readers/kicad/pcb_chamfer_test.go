package kicad

import (
	"bytes"
	"math"
	"strconv"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
)

// A chamfered pad keeps its ratio and cut corners (agni 2095). KiCad writes it as a roundrect with
// (chamfer_ratio r) and (chamfer corners...), and a padstack layer writes its own pair. J1.1 and
// J2.3 copy royalblue54L-feather's J2.1 and J1.3. J2 is on the back, so its corners swap left and
// right, since the reader un-mirrors a back footprint and the contract's placement mirrors it again.
func TestChamferedPadsKeepTheirCorners(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		const fixture = "board_chamfer.kicad_pcb"
		g, err := ReadBoardGeometry(bytes.NewReader(readFixture(t, fixture)), fixture)
		if err != nil {
			t.Fatal(err)
		}
		pads := map[string]*geom.Pad{}
		places := map[string]*geom.ComponentPlacement{}
		for _, pl := range g.GetPlacements() {
			for _, p := range pl.GetPads() {
				pads[pl.GetRefDes()+"."+p.GetNumber()] = p
				places[pl.GetRefDes()+"."+p.GetNumber()] = pl
			}
		}
		if len(pads) != 3 {
			t.Fatalf("read %d pads, want J1.1, J2.3 and J3.1", len(pads))
		}
		for _, c := range []struct {
			pad, corners string
			ratio        float64
		}{
			{"J1.1", "top_left top_right bottom_left bottom_right", 0.25},
			{"J2.3", "top_left top_right bottom_left", 0.25},
			{"J3.1", "", 0},
		} {
			p := pads[c.pad]
			if got := strings.Join(p.GetChamfer().GetCorners(), " "); got != c.corners || p.GetChamfer().GetRatio() != c.ratio {
				t.Errorf("%s chamfer = %v, want %v at %q", c.pad, p.GetChamfer(), c.ratio, c.corners)
			}
			if c.pad != "J3.1" && p.GetShape() != "roundrect" {
				t.Errorf("%s shape = %q, want the source word roundrect", c.pad, p.GetShape())
			}
		}

		// kicad-cli's Gerber export of this fixture draws J2.3 with its uncut corner at the top left
		// on the board, at (19.15, -9.15) mm. The contract's corners, placed through PlaceLand, put it
		// there too.
		j2, p := places["J2.3"], pads["J2.3"]
		var square [][2]float64
		for _, q := range geomath.ChamferOutline(float64(p.GetSize().GetX()), float64(p.GetSize().GetY()), p.GetChamfer(), 0) {
			x, y := geomath.PlaceLand(j2, p, q[0], q[1])
			for _, corner := range [][2]float64{{19.15e6, -9.15e6}, {20.85e6, -9.15e6}, {19.15e6, -10.85e6}, {20.85e6, -10.85e6}} {
				if math.Abs(x-corner[0]) < 1 && math.Abs(y-corner[1]) < 1 {
					square = append(square, corner)
				}
			}
		}
		if len(square) != 1 || square[0] != [2]float64{19.15e6, -9.15e6} {
			t.Errorf("J2.3's uncut corners on the board = %v, want the top left (19.15, -9.15) mm alone", square)
		}

		// J3.1's In1.Cu land cuts its bottom-left corner at 0.2. The other layers keep the plain rect.
		var land, front *geom.PadShape
		for _, ps := range g.GetPadstacks() {
			if ps.GetId() != pads["J3.1"].GetPadstack() {
				continue
			}
			for _, l := range ps.GetLayers() {
				switch l.GetLayer() {
				case "In1.Cu":
					land = l.GetPad()
				case "F.Cu":
					front = l.GetPad()
				}
			}
		}
		if land == nil || front == nil {
			t.Fatalf("J3.1's padstack has no In1.Cu or F.Cu land")
		}
		if got := strings.Join(land.GetChamfer().GetCorners(), " "); got != "bottom_left" || land.GetChamfer().GetRatio() != 0.2 {
			t.Errorf("J3.1's In1.Cu chamfer = %v, want 0.2 at bottom_left", land.GetChamfer())
		}
		if front.GetChamfer() != nil {
			t.Errorf("J3.1's F.Cu land has chamfer %v, want none", front.GetChamfer())
		}
	})
}

// A pad keeps its (roundrect_rratio) as round_ratio, 0 included (agni 2105). J1.1 states 0 and
// draws square corners, J2.3 states 0.25, and J3.1 is a rect that states none. J3.1's In1.Cu land
// names roundrect with no ratio, so it takes the default too.
func TestRoundrectPadsKeepTheirRoundRatio(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		const fixture = "board_chamfer.kicad_pcb"
		g, err := ReadBoardGeometry(bytes.NewReader(readFixture(t, fixture)), fixture)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]string{}
		for _, pl := range g.GetPlacements() {
			for _, p := range pl.GetPads() {
				got[pl.GetRefDes()+"."+p.GetNumber()] = ratioString(p.RoundRatio)
			}
		}
		want := map[string]string{"J1.1": "0", "J2.3": "0.25", "J3.1": "unset"}
		for k, w := range want {
			if got[k] != w {
				t.Errorf("%s round_ratio = %s, want %s", k, got[k], w)
			}
		}
		if len(g.GetPadstacks()) == 0 {
			t.Fatal("read no padstack for J3.1")
		}
		for _, l := range g.GetPadstacks()[0].GetLayers() {
			if l.GetLayer() == "In1.Cu" && l.GetPad().RoundRatio != nil {
				t.Errorf("J3.1's In1.Cu land round_ratio = %v, want unset", *l.GetPad().RoundRatio)
			}
		}
	})
}

func ratioString(r *float64) string {
	if r == nil {
		return "unset"
	}
	return strconv.FormatFloat(*r, 'g', -1, 64)
}
