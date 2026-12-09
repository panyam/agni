package check

import (
	"math"

	"github.com/panyam/agni/core/diff"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
)

// The board tier of the Model (WS3-008) holds net-grouped views over the board-geometry
// sidecar (geom.BoardGeometry, WS1-006). As with the netlist facts, rules read these
// through the Model interface and never the raw sidecar, so a future spatially-indexed
// implementation (WS3-004) can replace this one without touching a rule. A model built
// without a board (no WithBoard) yields an empty set, so geometric rules are silent by
// construction on netlist-only designs. Catalog-level gating is Available's "board."
// read-prefix rule.

// WithBoard attaches the board-geometry tier. A nil bg is the same as omitting the option. The model
// reports HasBoard false and every board rule is not-applicable.
func WithBoard(bg *geom.BoardGeometry) ModelOption {
	return func(m *irModel) { m.board = bg }
}

// attachBoard builds the board tier from the geometry that WithBoard staged. It runs after the
// netlist half of the model is built.
//
// A board net takes the schematic's name for the net with the same pads, as the served board does
// (agni issue 1590). Glasgow revC3's board still names an unlabelled net as KiCad 7 did,
// "Net-(C44-Pad1)", where the schematic says "Net-(U12-Vin-)". Without the rename a board rule names
// a net no schematic finding or query can reach, and netclass-track-width looks up its class under
// the wrong name (agni issue 1946). A net whose pads differ between the two keeps the board's name.
func (m *irModel) attachBoard() {
	bg := m.board
	if bg == nil {
		return
	}
	m.hasBoard = true
	renames := diff.Views(m.d, bg).BoardRenames()
	name := func(n string) string {
		if to, ok := renames[n]; ok {
			return to
		}
		return n
	}
	for _, nc := range bg.Nets {
		bn := BoardNet{Net: name(nc.Net)}
		// An arc track becomes the chords of geomath.TrackPath, so the width and clearance rules,
		// which measure straight runs, see the curve rather than the chord across it.
		for _, s := range nc.Segments {
			pts := geomath.TrackPath(s)
			run := geomath.TrackLength(s) / float64(len(pts)-1)
			for i := 1; i < len(pts); i++ {
				bn.Segments = append(bn.Segments, BoardSeg{Layer: s.Layer, A: pts[i-1], B: pts[i], Width: s.Width, Run: run})
			}
		}
		for _, v := range nc.Vias {
			bn.Vias = append(bn.Vias, BoardVia{At: v.At, Size: v.Size, Drill: v.Drill, LayerFrom: v.LayerFrom, LayerTo: v.LayerTo})
		}
		for _, sh := range nc.Shapes {
			bs := BoardShape{Layer: sh.Layer, Outline: sh.GetOutline().GetPoints()}
			for _, h := range sh.Holes {
				bs.Holes = append(bs.Holes, h.GetPoints())
			}
			bn.Shapes = append(bn.Shapes, bs)
		}
		m.boardNets = append(m.boardNets, bn)
	}
	for _, z := range bg.Zones {
		m.boardZones = append(m.boardZones, BoardZone{Net: name(z.Net), Layer: z.Layer, Outline: z.GetOutline().GetPoints()})
	}
	m.boardView = newEagerBoard(bg, m.boardNets, m.boardZones)
}

// Board returns the board's handles. A model built without a board answers noBoard.
func (m *irModel) Board() Board {
	if m.boardView == nil {
		return noBoard{}
	}
	return m.boardView
}

// RoutedLength is a board net's copper length along its tracks, in the board's units, in all and on
// each layer (agni issue 2028). It adds each segment's Run, so an arc counts along its curve. A
// segment built without a Run counts as the straight line between its ends. board.length and the
// lengths table both read it, so a check and the table cannot drift apart.
func RoutedLength(bn BoardNet) (total float64, byLayer map[string]float64) {
	byLayer = map[string]float64{}
	for _, s := range bn.Segments {
		l := s.Run
		if l == 0 && s.A != nil && s.B != nil {
			l = math.Hypot(float64(s.B.X-s.A.X), float64(s.B.Y-s.A.Y))
		}
		total += l
		byLayer[s.Layer] += l
	}
	return total, byLayer
}
