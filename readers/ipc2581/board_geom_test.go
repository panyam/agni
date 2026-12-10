package ipc2581

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

func readBoardGeom(t *testing.T, name string) *geom.BoardGeometry {
	t.Helper()
	g, err := ReadBoardGeometry(bytes.NewReader(readFixture(t, name)), "test.xml")
	if err != nil {
		t.Fatalf("ReadBoardGeometry %s: %v", name, err)
	}
	return g
}

// TestBoardGeometryZonesViaSpansUserPads (WS1-031 D/E/F) checks three things. A Set-direct Contour
// becomes a copper shape on its net (agni 1357). A drill layer's Span sets the via's layer span. A pad using
// UserPrimitiveRef resolves to a real size, its user-dictionary bounding box, instead of 0x0.
func TestBoardGeometryZonesViaSpansUserPads(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		g := readBoardGeom(t, "board_geom.xml")

		// D: the GNDPLANE Set's Contour -> a copper shape with the contour's outline.
		var zone *geom.CopperShape
		if s := copperShapes(g)["GNDPLANE"]; len(s) == 1 {
			zone = s[0]
		}
		if zone == nil || zone.Layer != "F.Cu" || zone.Outline == nil || len(zone.Outline.Points) != 5 {
			t.Fatalf("GNDPLANE shape = %+v, want an F.Cu fill with a 5-point outline", zone)
		}
		if p := zone.Outline.Points[0]; p.X != 0 || p.Y != 0 {
			t.Errorf("shape outline[0] = (%d,%d), want (0,0)", p.X, p.Y)
		}

		// E: the via (H1) records the TOP..BOTTOM span from the TOP layer's <Span>.
		var via *geom.Via
		for _, nc := range g.Nets {
			for _, v := range nc.GetVias() {
				via = v
			}
		}
		if via == nil || via.LayerFrom != "F.Cu" || via.LayerTo != "B.Cu" {
			t.Fatalf("via = %+v, want layer span F.Cu..B.Cu", via)
		}

		// F: U1 pin 8 uses UserPrimitiveRef UPRIM_1; its pad resolves to the 0.8x0.5mm user-primitive
		// bounding box, not 0x0.
		u1 := placementByRef(g, "U1")
		pad8 := padByNumber(u1, "8")
		if pad8 == nil || pad8.Size.X != 800_000 || pad8.Size.Y != 500_000 {
			t.Errorf("U1 pad 8 = %+v, want 800e3x500e3 (UserPrimitiveRef bbox), not zero", pad8)
		}
	})
}

// TestBoardGeometrySilkGraphics (WS1-031) checks that a package's Marking silkscreen artwork is
// composed to board coordinates per placement, so it sits on its part. R1 is an R0603 at 3mm,4mm,
// rotation 0, front, and it has the R0603 body Marking. The Marking's first point is local
// (-0.5,-0.3 mm) and composes to (2.5mm, 3.7mm) on F.SilkS. R2 has the same package rotated 90 and
// also emits one, so there are two graphics in total.
func TestBoardGeometrySilkGraphics(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		g := readBoardGeom(t, "board_geom.xml")
		var r1 *geom.BoardGraphic
		n := 0
		for _, gr := range g.Graphics {
			if gr.RefDes == "R1" {
				r1 = gr
			}
			n++
		}
		if n != 2 {
			t.Fatalf("graphics = %d, want 2 (R1 + R2 from the R0603 Marking)", n)
		}
		if r1 == nil || r1.Layer != "F.SilkS" || r1.Shape.GetKind() != geom.Shape_KIND_POLYLINE {
			t.Fatalf("R1 graphic = %+v, want F.SilkS polyline", r1)
		}
		if p := r1.Shape.Points[0]; p.X != 2_500_000 || p.Y != 3_700_000 {
			t.Errorf("R1 first point = (%d,%d), want (2.5mm,3.7mm) composed", p.X, p.Y)
		}
	})
}

func placementByRef(g *geom.BoardGeometry, ref string) *geom.ComponentPlacement {
	for _, p := range g.Placements {
		if p.RefDes == ref {
			return p
		}
	}
	return nil
}

func padByNumber(pl *geom.ComponentPlacement, num string) *geom.Pad {
	if pl == nil {
		return nil
	}
	for _, p := range pl.Pads {
		if p.Number == num {
			return p
		}
	}
	return nil
}

// TestBoardGeometryPlacementRotationFrame pins the canonical emit contract (WS1-030). IPC-2581
// is Y-up, so the source Xform rotation is copied verbatim and the back side sets Mirror. Pads
// are footprint-local and unmodified. The renderer composes rotation and mirror. The render
// package has a behavioral test that this puts each pin on its copper.
func TestBoardGeometryPlacementRotationFrame(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		g := readBoardGeom(t, "board_geom_rotation.xml")

		// Top: rotation verbatim, not mirrored, pads local.
		at := placementByRef(g, "AT")
		if at == nil || at.Layer != "F.Cu" || at.RotationDeg != 90 || at.Mirror {
			t.Fatalf("AT = %v, want F.Cu rot=90 (verbatim) mirror=false", at)
		}
		if p := padByNumber(at, "1"); p == nil || p.At.X != 1_000_000 || p.At.Y != 0 {
			t.Errorf("AT pad 1 at %v, want local (1e6,0)", p.GetAt())
		}

		// Bottom: rotation verbatim, Mirror set, pads unchanged (the renderer mirrors).
		ab := placementByRef(g, "AB")
		if ab == nil || ab.Layer != "B.Cu" || ab.RotationDeg != 90 || !ab.Mirror {
			t.Fatalf("AB = %v, want B.Cu rot=90 (verbatim) mirror=true", ab)
		}
		if p := padByNumber(ab, "1"); p == nil || p.At.X != 1_000_000 || p.At.Y != 0 {
			t.Errorf("AB pad 1 at %v, want local (1e6,0) unmodified (renderer applies the mirror)", p.GetAt())
		}
	})
}

// TestBoardGeometryPlacements checks that placements are emitted sorted by ref_des, in integer nm
// (unit_nm=1), with side normalized to the contract's KiCad vocabulary and pads resolved
// through the padstack def/instance indirection.
func TestBoardGeometryPlacements(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		g := readBoardGeom(t, "board_geom.xml")
		if g.UnitNm != 1 {
			t.Errorf("unit_nm = %d, want 1 (integer nm frame)", g.UnitNm)
		}
		if len(g.Placements) != 3 {
			t.Fatalf("placements = %d, want 3 (R1, R2, U1)", len(g.Placements))
		}
		if got := []string{g.Placements[0].RefDes, g.Placements[1].RefDes, g.Placements[2].RefDes}; got[0] != "R1" || got[1] != "R2" || got[2] != "U1" {
			t.Errorf("placement order = %v, want [R1 R2 U1] (sorted by ref_des)", got)
		}

		r1 := placementByRef(g, "R1")
		if r1.At.X != 3_000_000 || r1.At.Y != 4_000_000 || r1.RotationDeg != 0 || r1.Layer != "F.Cu" {
			t.Errorf("R1 = at(%d,%d) rot=%v layer=%q, want at(3e6,4e6) rot=0 F.Cu", r1.At.X, r1.At.Y, r1.RotationDeg, r1.Layer)
		}
		pad2 := padByNumber(r1, "2")
		if pad2 == nil || pad2.Shape != "rect" || pad2.Size.X != 800_000 || pad2.Size.Y != 600_000 {
			t.Errorf("R1 pad 2 = %v, want rect 800e3x600e3 (from RECT_1)", pad2)
		}
		if pad2.At.X != 750_000 || pad2.At.Y != 0 {
			t.Errorf("R1 pad 2 at (%d,%d), want footprint-local (750e3,0)", pad2.At.X, pad2.At.Y)
		}
		if len(pad2.Layers) != 1 || pad2.Layers[0] != "F.Cu" {
			t.Errorf("R1 pad 2 layers = %v, want [F.Cu]", pad2.Layers)
		}

		u1 := placementByRef(g, "U1")
		if u1.Layer != "B.Cu" || u1.RotationDeg != 270 {
			t.Errorf("U1 = layer=%q rot=%v, want B.Cu (BOTTOM) rot=270", u1.Layer, u1.RotationDeg)
		}
		pad4 := padByNumber(u1, "4")
		if pad4 == nil || pad4.Shape != "circle" || pad4.Size.X != 500_000 || pad4.Size.Y != 500_000 {
			t.Errorf("U1 pad 4 = %v, want circle 500e3 (from CIRCLE_1)", pad4)
		}
	})
}

// TestBoardGeometryLayersOutline checks that the stackup table keeps IPC-2581's layerFunction
// verbatim in kind, names its copper layers in the contract's vocabulary (agni 1383), and the
// Profile becomes an outline polyline (Y-up, no negation).
func TestBoardGeometryLayersOutline(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		g := readBoardGeom(t, "board_geom.xml")
		if len(g.Layers) != 2 || g.Layers[0].Name != "F.Cu" || g.Layers[0].Kind != "CONDUCTOR" || g.Layers[1].Name != "B.Cu" {
			t.Errorf("layers = %v, want TOP/BOTTOM as F.Cu/B.Cu kind=CONDUCTOR", g.Layers)
		}
		if g.Outline == nil || len(g.Outline.Paths) != 1 {
			t.Fatalf("outline = %v, want 1 path", g.Outline)
		}
		pts := g.Outline.Paths[0].Points
		if len(pts) != 5 {
			t.Fatalf("outline points = %d, want 5 (closed rect)", len(pts))
		}
		if pts[0].X != 0 || pts[0].Y != 0 || pts[2].X != 10_000_000 || pts[2].Y != 8_000_000 {
			t.Errorf("outline corners = %v..%v, want (0,0)..(10e6,8e6)", pts[0], pts[2])
		}
	})
}

// TestBoardGeometryOutlineArc checks that a Profile arc step (PolyStepCurve) is expanded into chord
// points in document order (WS1-028), so the outline follows the arc bulge instead of cutting
// across it. The fixture's top edge is a semicircle with its apex at (5,9). The apex exists only if
// the curve is emitted. Before the fix the arc was dropped, and the outline stopped at y=4 with 4
// straight points.
func TestBoardGeometryOutlineArc(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		g := readBoardGeom(t, "board_geom_outline_arc.xml")
		if g.Outline == nil || len(g.Outline.Paths) != 1 {
			t.Fatalf("outline = %v, want 1 path", g.Outline)
		}
		pts := g.Outline.Paths[0].Points
		if len(pts) <= 5 {
			t.Fatalf("outline points = %d, want the arc expanded to many chords (>5); a small count means the curve was dropped", len(pts))
		}
		var maxY int64
		var apex bool
		for _, p := range pts {
			if p.Y > maxY {
				maxY = p.Y
			}
			if abs64(p.X-5_000_000) <= 2 && abs64(p.Y-9_000_000) <= 2 {
				apex = true
			}
		}
		if maxY < 8_900_000 {
			t.Errorf("outline max Y = %d, want ~9e6 (the arc apex); a max of ~4e6 means the arc cut straight across", maxY)
		}
		if !apex {
			t.Errorf("outline missing the arc apex point near (5e6,9e6); the semicircle was not expanded")
		}
	})
}

// TestBoardGeometryOutlineArcClockwiseCase guards the Allegro uppercase-casing fix. The arc step
// has clockwise="TRUE", so it must sweep clockwise (the apex dips DOWN to y=-1). A
// case-sensitive =="true" parse would read it as counter-clockwise and bulge UP to y=9 instead.
func TestBoardGeometryOutlineArcClockwiseCase(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		g := readBoardGeom(t, "board_geom_arc_cw.xml")
		if g.Outline == nil || len(g.Outline.Paths) != 1 {
			t.Fatalf("outline = %v, want 1 path", g.Outline)
		}
		pts := g.Outline.Paths[0].Points
		var minY, maxY int64
		var apex bool
		for _, p := range pts {
			if p.Y < minY {
				minY = p.Y
			}
			if p.Y > maxY {
				maxY = p.Y
			}
			if abs64(p.X-5_000_000) <= 2 && abs64(p.Y+1_000_000) <= 2 {
				apex = true
			}
		}
		if minY > -900_000 {
			t.Errorf("outline min Y = %d, want ~-1e6 (clockwise arc dips down); >=0 means it was read as counter-clockwise", minY)
		}
		if maxY > 4_000_100 {
			t.Errorf("outline max Y = %d, want ~4e6 (arc does not bulge up); ~9e6 means the clockwise flag was inverted", maxY)
		}
		if !apex {
			t.Errorf("outline missing the clockwise-arc apex near (5e6,-1e6)")
		}
	})
}

// copperShapes lists every copper shape of a read, keyed by its net.
func copperShapes(g *geom.BoardGeometry) map[string][]*geom.CopperShape {
	out := map[string][]*geom.CopperShape{}
	for _, nc := range g.GetNets() {
		out[nc.GetNet()] = append(out[nc.GetNet()], nc.GetShapes()...)
	}
	return out
}

// TestBoardGeometryDocumentLayerNotZone guards the copper gate. A Contour on a copper layer is a
// copper shape, so one on a DOCUMENT (fab) layer must not become one, otherwise off-board
// fabrication-drawing bars leak in as copper and balloon the render bounds.
func TestBoardGeometryDocumentLayerNotZone(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		g := readBoardGeom(t, "board_geom_doc_zone.xml")
		shapes, n := copperShapes(g), 0
		for _, s := range shapes {
			n += len(s)
		}
		if n != 1 || len(g.Zones) != 0 {
			t.Fatalf("copper shapes = %d and zones = %d, want 1 shape (GNDPLANE copper only; the fab DOCUMENT contour excluded) and no zone", n, len(g.Zones))
		}
		if s := shapes["GNDPLANE"]; len(s) != 1 || s[0].Layer != "F.Cu" {
			t.Errorf("GNDPLANE shapes = %+v, want one on F.Cu", s)
		}
	})
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func netCopperByName(g *geom.BoardGeometry, net string) *geom.NetCopper {
	for _, nc := range g.Nets {
		if nc.Net == net {
			return nc
		}
	}
	return nil
}

// TestBoardGeometryCopper checks that a routed track becomes TrackSegments with widths, with its
// arc step kept as one arc through its mid point (agni 1358). It also checks that a drilled VIA hole becomes a
// Via, and the Via's annular is the co-located copper pad minus the drill.
func TestBoardGeometryCopper(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		g := readBoardGeom(t, "board_geom.xml")
		gnd := netCopperByName(g, "GND")
		if gnd == nil {
			t.Fatalf("no GND copper; nets = %v", g.Nets)
		}
		// begin + one straight step + one arc step = one line and one arc.
		if len(gnd.Segments) != 2 {
			t.Fatalf("GND segments = %v, want one straight run and one arc", gnd.Segments)
		}
		if s := gnd.Segments[1]; s.Mid == nil || s.A.X != 4_000_000 || s.A.Y != 1_000_000 || s.B.X != 5_000_000 || s.B.Y != 2_000_000 ||
			math.Abs(float64(s.Mid.X)-(4e6+1e6*math.Sqrt2/2)) > 1 || math.Abs(float64(s.Mid.Y)-(2e6-1e6*math.Sqrt2/2)) > 1 {
			t.Errorf("GND arc = %v, want (4,1)mm to (5,2)mm counter-clockwise about (4,2)mm, mid at -45 degrees", s)
		}
		s0 := gnd.Segments[0]
		if s0.Width != 200_000 || s0.Layer != "F.Cu" {
			t.Errorf("GND seg0 width=%d layer=%q, want 200000 F.Cu", s0.Width, s0.Layer)
		}
		if s0.A.X != 2_000_000 || s0.A.Y != 1_000_000 || s0.B.X != 4_000_000 {
			t.Errorf("GND seg0 = %v..%v, want (2e6,1e6)..(4e6,*)", s0.A, s0.B)
		}
		if len(gnd.Vias) != 1 {
			t.Fatalf("GND vias = %d, want 1", len(gnd.Vias))
		}
		v := gnd.Vias[0]
		if v.Drill != 300_000 || v.Size != 500_000 {
			t.Errorf("GND via drill=%d size=%d, want drill=300000 size=500000 (co-located CIRCLE_1)", v.Drill, v.Size)
		}
		if v.At.X != 4_000_000 || v.At.Y != 1_000_000 {
			t.Errorf("GND via at (%d,%d), want (4e6,1e6)", v.At.X, v.At.Y)
		}
	})
}

// TestBoardGeometryJoinsNetlistIR is the WS1-006/023 cross-artifact acceptance. It reads the same
// file as netlist (Read) and as board geometry (ReadBoardGeometry). The two reads must agree on
// ref_des and on pin<->pad identity, so a board rule can key one against the other.
func TestBoardGeometryJoinsNetlistIR(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		fixture := readFixture(t, "board_geom.xml")
		d, err := Read(bytes.NewReader(fixture), "test.xml")
		if err != nil {
			t.Fatalf("Read: %v", err)
		}
		g := readBoardGeom(t, "board_geom.xml")

		if len(g.Placements) != len(d.Components) {
			t.Errorf("placements = %d, components = %d, want equal", len(g.Placements), len(d.Components))
		}
		for _, pl := range g.Placements {
			if findComponent(d, pl.RefDes) == nil {
				t.Errorf("placement %s has no netlist component", pl.RefDes)
			}
		}
		// Every netlist connection maps to a pad of that component's placement.
		for _, n := range d.Nets {
			for _, c := range n.Connections {
				pl := placementByRef(g, c.ComponentRef)
				if padByNumber(pl, c.PinRef) == nil {
					t.Errorf("connection %s.%s (net %s) has no matching pad", c.ComponentRef, c.PinRef, n.Name)
				}
			}
		}
	})
}

func TestBoardGeometryPlacementHeightIsThePackages(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		g := readBoardGeom(t, "board_geom_height.xml")
		tall := placementByRef(g, "T1")
		if tall == nil || tall.Height == nil || tall.GetHeight() != 2_500_000 {
			t.Errorf("T1 height = %v, want 2500000 nm from its package's height", tall.GetHeight())
		}
		flat := placementByRef(g, "F1")
		if flat == nil || flat.Height != nil {
			t.Errorf("F1 height = %v, want unset since its package states none", flat.GetHeight())
		}
	})
}

// TestBoardGeometryPinWithNoCopperLandIsNoPad reads KiCad's IPC-2581 export of core/render's
// dimension fixture (agni 1679). U1's PAD3 is a paste window, which no layer feature names on copper,
// so it is no pad. J1's NPTH2 sits on an unplated hole, so it stays a hole with no number, as the
// KiCad reader reads it.
func TestBoardGeometryPinWithNoCopperLandIsNoPad(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		b, err := os.ReadFile(filepath.Join("..", "..", "core", "render", "testdata", "dimensions.ipc2581.xml"))
		if err != nil {
			t.Fatal(err)
		}
		g, err := ReadBoardGeometry(bytes.NewReader(b), "dimensions.ipc2581.xml")
		if err != nil {
			t.Fatal(err)
		}
		u1 := placementByRef(g, "U1")
		if len(u1.Pads) != 3 || padByNumber(u1, "PAD3") != nil {
			t.Errorf("U1 has %d pads, PAD3 = %v; want pads 1 to 3 and no paste window", len(u1.Pads), padByNumber(u1, "PAD3"))
		}
		j1 := placementByRef(g, "J1")
		if len(j1.Pads) != 3 || padByNumber(j1, "NPTH2") != nil {
			t.Fatalf("J1 has %d pads, NPTH2 = %v; want pins 1 and 2 and one unnumbered hole", len(j1.Pads), padByNumber(j1, "NPTH2"))
		}
		hole := padByNumber(j1, "")
		if hole == nil || hole.Drill != 1_200_000 {
			t.Errorf("J1 hole = %v, want an unnumbered 1.2 mm drill", hole)
		}
		for _, n := range []string{"1", "2"} {
			if p := padByNumber(j1, n); p == nil || p.Drill != 1_000_000 {
				t.Errorf("J1 pin %s = %v, want a plated pin with its 1 mm drill", n, p)
			}
		}
	})
}

// TestBoardGeometryKeepsEveryPinWhenNoLandNamesOne is the control for the test above. board_geom.xml
// names no pin on a copper land, so the reader cannot tell a land from a window and keeps all of them.
func TestBoardGeometryKeepsEveryPinWhenNoLandNamesOne(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		g := readBoardGeom(t, "board_geom.xml")
		n := 0
		for _, pl := range g.Placements {
			n += len(pl.Pads)
		}
		if n != 7 {
			t.Errorf("board_geom.xml has %d pads, want 7, every package pin of R1, R2 and U1", n)
		}
	})
}
