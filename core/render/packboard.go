package render

import (
	"math"
	"sync/atomic"
	"time"

	"github.com/panyam/agni/core/num"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	geomath "github.com/panyam/agni/internal/geomath"
)

// primTriangles is the filled-area primitive kind (WS7-035), a vertex range drawn as a
// triangle list. Boards need it because copper, pads and via barrels are areas and browser GL
// line width is effectively 1px, but nothing in the kind is board-specific.
const primTriangles uint8 = 4

// Board primitive groups (WS7-035). Boards reuse the PackedSheet ENVELOPE unchanged and add
// only these group constants and primTriangles. The TS mirror is web/src/packed.ts, and the
// group-indexed colors come from Style (C12).
const (
	groupBoardEdge        uint8 = 5  // outline (Edge.Cuts)
	groupBoardCopperFront uint8 = 6  // F.Cu segments, front SMD pads, front zone outlines
	groupBoardCopperBack  uint8 = 7  // B.Cu likewise
	groupBoardCopperInner uint8 = 8  // an inner layer past the group limit (maxBoardGroups)
	groupBoardThrough     uint8 = 9  // via barrels + through-hole pad lands
	groupBoardHole        uint8 = 10 // drill fills, page-colored, drawn last so they punch out
	groupBoardSilk        uint8 = 11 // a silkscreen or courtyard layer past the group limit
	groupBoardFab         uint8 = 12 // a fab layer past the group limit (agni issue 1366)
	// groupBoardPickFront and groupBoardPickBack hold each footprint's pick area (footprintBody),
	// keyed by its ref-des and split by the side the part sits on. No renderer draws them and no
	// highlight lights them. A WebGL click reads them, as an SVG click reads BoardSVG's invisible
	// picks-front and picks-back rects, so a click between a part's pads picks the part (agni issue
	// 1332). The outer copper rows name them, so a part hides with its side's copper. They are the
	// last two u8s, and planBoardStrata hands out groups below them (maxBoardGroups).
	groupBoardPickBack  uint8 = 254
	groupBoardPickFront uint8 = 255

	// boardGroupCount is the first group planBoardStrata hands out. Each inner copper layer, each
	// copper layer's zones and each graphics layer gets a group from there up (agni 1351), and
	// BoardLayerRow.groups names them.
	boardGroupCount = 13
)

// viaSegments tessellates round barrels, drills and circle pads. It is fixed in the packer
// rather than the shader so every consumer sees identical geometry.
const viaSegments = 16

// PackBoard projects the board sidecar into the tier-2 packed form (WS7-035), the board
// analogue of PackSheet in the same envelope. Copper is keyed by net and pads by (ref_des, pad
// number, net), so HighlightPacked and the web's resolveHighlights join unchanged. The
// front/back/inner strata are distinct groups, so a renderer hides a layer by skipping its group.
// See docsite/content/architecture/geometry-and-rendering.md#board-geometry-sidecar.
func PackBoard(b *geom.BoardGeometry, opts ...Option) *geom.PackedSheet {
	return packBoard(b, nil, opts)[0]
}

// OtherChunk names the board chunk holding what no layer row hides, such as text on a layer with no
// row (agni issue 2010). A client that draws a board asks for it with its first layers.
const OtherChunk = "(other)"

// PackBoardLayers packs only the named chunks of the board, one PackedSheet each, in the order
// named (agni issue 2010). A chunk is a BoardLayers row's name, or OtherChunk. A primitive goes in
// its layer's chunk when that row hides its group, and in OtherChunk otherwise. A name with
// nothing to draw is left out. Each sheet's runs and label_runs place its primitives and labels in
// PackBoard's order, so merging every chunk by run start gives PackBoard's sheet. A chunk not named
// costs no triangulation.
func PackBoardLayers(b *geom.BoardGeometry, layers []string, opts ...Option) []*geom.PackedSheet {
	want := map[string]bool{}
	for _, l := range layers {
		want[l] = true
	}
	var out []*geom.PackedSheet
	sheets := packBoard(b, want, opts)
	byName := map[string]*geom.PackedSheet{}
	for _, sh := range sheets {
		byName[sh.GetLayer()] = sh
	}
	for _, l := range layers {
		if sh := byName[l]; sh != nil {
			out = append(out, sh)
			delete(byName, l)
		}
	}
	return out
}

// boardChunk gathers one chunk's primitives, the runs that place them, and its labels with their
// numbers, which become its label runs.
type boardChunk struct {
	c      primCollector
	labels []boardLabel
	runs   []*geom.PackedRun
}

type boardLabel struct {
	t   *geom.BoardText
	seq uint32
}

// extendRun adds n elements numbered from seq to a run list, joining the last run when it ends just
// before seq.
func extendRun(runs []*geom.PackedRun, seq, n uint32) []*geom.PackedRun {
	if n == 0 {
		return runs
	}
	if k := len(runs); k > 0 && runs[k-1].Start+runs[k-1].Count == seq {
		runs[k-1].Count += n
		return runs
	}
	return append(runs, &geom.PackedRun{Start: seq, Count: n})
}

// packBoard packs the board in one pass. With want nil it packs every primitive into one sheet,
// PackBoard's. Otherwise it packs one sheet per wanted chunk. Every primitive the pass considers
// takes the next number in one sequence, wanted or not, so a chunk's runs number the same elements
// whichever chunks a request names.
func packBoard(b *geom.BoardGeometry, want map[string]bool, opts []Option) []*geom.PackedSheet {
	style := resolveStyle(opts)
	strata := planBoardStrata(b, style)
	stacks := padstacksOf(b)
	planes := planesOf(b)

	rowGroups := map[string]map[uint8]bool{}
	for _, r := range strata.rows {
		gs := map[uint8]bool{}
		for _, g := range r.GetGroups() {
			gs[uint8(g)] = true // #nosec G115 -- a row's groups are the u8 groups planBoardStrata allocated
		}
		rowGroups[r.GetName()] = gs
	}
	// chunkOf is the chunk of a primitive on layer in group: the layer's row when that row hides the
	// group, and OtherChunk otherwise.
	chunkOf := func(layer string, group uint8) string {
		if rowGroups[layer][group] {
			return layer
		}
		return OtherChunk
	}
	// A footprint's pick area hides with its side's outer copper row.
	pickChunk := map[uint8]string{}
	for _, r := range strata.rows {
		for _, g := range []uint8{groupBoardPickFront, groupBoardPickBack} {
			if _, ok := pickChunk[g]; !ok && rowGroups[r.GetName()][g] {
				pickChunk[g] = r.GetName()
			}
		}
	}
	chunkOfPick := func(group uint8) string {
		if n, ok := pickChunk[group]; ok {
			return n
		}
		return OtherChunk
	}

	var whole boardChunk
	chunks := map[string]*boardChunk{}
	var names []string
	var seq uint32
	// next numbers the element about to be considered, and reports whether its chunk is wanted.
	next := func(chunk string) (uint32, bool) {
		n := seq
		seq++
		return n, want == nil || want[chunk]
	}
	chunkFor := func(chunk string) *boardChunk {
		if want == nil {
			return &whole
		}
		ch := chunks[chunk]
		if ch == nil {
			ch = &boardChunk{}
			chunks[chunk] = ch
			names = append(names, chunk)
		}
		return ch
	}
	// emit runs f against chunk's collector and records the primitives it added at number n.
	emit := func(chunk string, n uint32, f func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64), c *primCollector)) {
		ch := chunkFor(chunk)
		before := len(ch.c.prims)
		f(ch.c.Add, &ch.c)
		ch.runs = extendRun(ch.runs, n, num.Uint32(len(ch.c.prims)-before))
	}

	// The board packs in BoardSVG's paint order, so WebGL stacks the layers as SVG does, and a later
	// primitive is drawn over an earlier one. The canvas picker reads that order to choose between two
	// nets under one click (agni issue 1332). The order is zones, pick areas, each copper layer from
	// the back (pours, tracks, pads, via lands), through copper, the edge, then the artwork.
	front, back, inner := splitByLayer(func(z *geom.Zone) string { return z.GetLayer() }, b.GetZones())
	for _, zones := range [][]*geom.Zone{back, inner, front} {
		for _, z := range zones {
			if z.GetOutline() == nil {
				continue
			}
			group := strata.zoneGroup(z.GetLayer())
			chunk := chunkOf(z.GetLayer(), group)
			n, ok := next(chunk)
			if !ok {
				continue
			}
			emit(chunk, n, func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64), _ *primCollector) {
				// A zone fills as a wash in its own group, as BoardSVG fills it. One that shares its
				// copper's group, past the group limit, keeps its outline.
				if strata.zoneWashed(z.GetLayer()) {
					if tris := polygonTris(z.GetOutline().GetPoints(), nil); len(tris) > 0 {
						add(primTriangles, group, "", z.GetNet(), "", tris)
						return
					}
				}
				add(primLineLoop, group, "", z.GetNet(), "", xy(z.GetOutline().Points))
			})
		}
	}

	// Each footprint's pick area, as BoardSVG's drawFootprintPicks draws it, above the zones and
	// under the copper. A placement with no pads or no ref-des gets none, and its silkscreen names
	// it alone.
	for _, pl := range b.GetPlacements() {
		if pl.GetRefDes() == "" || len(pl.GetPads()) == 0 {
			continue
		}
		group := groupBoardPickFront
		if placementSide(pl) == "back" {
			group = groupBoardPickBack
		}
		chunk := chunkOfPick(group)
		n, ok := next(chunk)
		if !ok {
			continue
		}
		minX, minY, maxX, maxY := footprintBody(pl)
		emit(chunk, n, func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64), _ *primCollector) {
			add(primLineLoop, group, pl.GetRefDes(), "", "", [][2]int64{{minX, minY}, {maxX, minY}, {maxX, maxY}, {minX, maxY}})
		})
	}

	// one packs a primitive or a few in group on layer as one numbered element.
	one := func(layer string, group uint8, f func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64))) {
		chunk := chunkOf(layer, group)
		n, ok := next(chunk)
		if !ok {
			return
		}
		emit(chunk, n, func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64), _ *primCollector) { f(add) })
	}

	for _, ly := range copperLayersBackToFront(b) {
		// Filled copper as triangles, with its holes left out (agni 1357). The packer
		// triangulates once, so every renderer draws the same fill.
		for _, nc := range b.GetNets() {
			for _, sh := range nc.GetShapes() {
				if sh.GetLayer() != ly {
					continue
				}
				one(ly, strata.pourGroup(ly), func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64)) {
					var st geomath.TileStats
					began := time.Now()
					if tris := shapeTrisStats(sh, &st); len(tris) > 0 {
						add(primTriangles, strata.pourGroup(ly), "", nc.GetNet(), "", tris)
					}
					style.reportTiled(ly, nc.GetNet(), st, time.Since(began))
				})
			}
		}
		for _, nc := range b.GetNets() {
			for _, s := range nc.GetSegments() {
				if s.GetLayer() != ly || s.GetA() == nil || s.GetB() == nil {
					continue
				}
				// An arc goes as the quads of its chords, one record, so a pick or highlight on the net
				// takes the whole curve.
				one(ly, strata.copperGroup(ly), func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64)) {
					var tris [][2]int64
					for i, pts := 1, geomath.TrackPath(s); i < len(pts); i++ {
						tris = append(tris, quadPts(pts[i-1].X, pts[i-1].Y, pts[i].X, pts[i].Y, s.GetWidth())...)
					}
					add(primTriangles, strata.copperGroup(ly), "", nc.GetNet(), "", tris)
				})
			}
		}
		// A pad with a padstack packs its land into each layer's group (agni 1356). A pad without
		// one lives on its side's outer layer, and a through-hole pad packs once, below.
		for _, pl := range b.GetPlacements() {
			for _, pad := range pl.GetPads() {
				if st := stacks.of(pad.GetPadstack()); st != nil {
					if l := st.on(ly); l != nil {
						one(ly, strata.copperGroup(ly), func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64)) {
							packStackLayer(add, strata.copperGroup(ly), pl, pad, l, planes.cuts(ly, pad.GetNet()), pl.GetRefDes(), pad.GetNet(), pad.GetNumber())
						})
					}
					continue
				}
				switch side := padSide(pad); {
				case side == "front" && side == layerSide(ly):
					one(ly, groupBoardCopperFront, func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64)) {
						packPad(add, groupBoardCopperFront, pl, pad)
					})
				case side == "back" && side == layerSide(ly):
					one(ly, groupBoardCopperBack, func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64)) {
						packPad(add, groupBoardCopperBack, pl, pad)
					})
				}
			}
		}
		for _, nc := range b.GetNets() {
			for _, v := range nc.GetVias() {
				if st := stacks.of(v.GetPadstack()); st != nil && v.GetAt() != nil {
					if l := st.on(ly); l != nil {
						one(ly, strata.copperGroup(ly), func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64)) {
							packStackLayer(add, strata.copperGroup(ly), &geom.ComponentPlacement{}, &geom.Pad{At: v.GetAt()}, l, planes.cuts(ly, nc.GetNet()), "", nc.GetNet(), "")
						})
					}
				}
			}
		}
	}

	// Through copper, visible from both sides: via barrels, through-hole pads and every drill hole.
	const through = "Through"
	for _, nc := range b.GetNets() {
		for _, v := range nc.GetVias() {
			if v.GetAt() == nil {
				continue
			}
			// A via with a padstack has its lands on their layers, so only its hole is here.
			if stacks.of(v.GetPadstack()) == nil {
				one(through, groupBoardThrough, func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64)) {
					add(primTriangles, groupBoardThrough, "", nc.GetNet(), "", diskPts(v.GetAt().X, v.GetAt().Y, float64(v.GetSize())/2))
				})
			}
			if v.GetDrill() > 0 {
				one(through, groupBoardHole, func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64)) {
					add(primTriangles, groupBoardHole, "", "", "", holePts(v.GetAt().X, v.GetAt().Y, v.GetDrill(), v.GetDrillSlot(), v.GetDrillSlot().GetRotationDeg()))
				})
			}
		}
	}
	for _, pl := range b.GetPlacements() {
		for _, pad := range pl.GetPads() {
			if stacks.of(pad.GetPadstack()) == nil && padSide(pad) == "through" {
				one(through, groupBoardThrough, func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64)) {
					packPad(add, groupBoardThrough, pl, pad)
				})
			}
			if pad.GetDrill() > 0 {
				one(through, groupBoardHole, func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64)) {
					wx, wy := padWorld(pl, pad)
					add(primTriangles, groupBoardHole, "", "", "", holePts(wx, wy, pad.GetDrill(), pad.GetDrillSlot(), geomath.SlotAngle(pl, pad)))
				})
			}
		}
	}

	for _, p := range b.GetOutline().GetPaths() {
		one("Edge", groupBoardEdge, func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64)) {
			add(primLineStrip, groupBoardEdge, "", "", "", xy(p.Points))
		})
	}

	// Each pad's windows on the mask and paste layers, under the artwork (agni issue 2226). A window
	// carries no keys, so it takes no click and no highlight.
	for _, o := range padOpenings(b) {
		group := strata.artGroup(o.layer)
		chunk := chunkOf(o.layer, group)
		n, ok := next(chunk)
		if !ok {
			continue
		}
		emit(chunk, n, func(add func(kind, group uint8, ref, net, pin string, pts [][2]int64), _ *primCollector) {
			packPad(func(kind, group uint8, _, _, _ string, pts [][2]int64) { add(kind, group, "", "", "", pts) }, group, o.pl, o.pad)
		})
	}

	// Silkscreen, fab and courtyard graphics go through the schematic packer's shapeVerts, keyed by
	// ref_des so a component highlight picks them.
	for _, gr := range b.GetGraphics() {
		if gr.GetShape() == nil {
			continue
		}
		group := strata.artGroup(gr.GetLayer())
		chunk := chunkOf(gr.GetLayer(), group)
		n, ok := next(chunk)
		if !ok {
			continue
		}
		emit(chunk, n, func(_ func(kind, group uint8, ref, net, pin string, pts [][2]int64), c *primCollector) {
			if sh := gr.GetShape(); sh.GetKind() == geom.Shape_KIND_POLYLINE && sh.GetFill() != geom.Shape_FILL_UNSPECIFIED {
				// A filled polygon fills as triangles, less its holes, as BoardSVG fills it
				// (agni issue 2105). Its rings are then stroked as its edges.
				var holes [][]*geom.Point
				for _, h := range gr.GetHoles() {
					holes = append(holes, h.GetPoints())
				}
				if tris := polygonTris(sh.GetPoints(), holes); len(tris) > 0 {
					c.Add(primTriangles, group, gr.GetRefDes(), "", "", tris)
				}
				c.AddStroked(primLineLoop, group, gr.GetRefDes(), gr.GetWidth(), xy(sh.GetPoints()))
				for _, h := range holes {
					c.AddStroked(primLineLoop, group, gr.GetRefDes(), gr.GetWidth(), xy(h))
				}
				return
			}
			kind, pts := shapeVerts(gr.GetShape())
			if len(pts) == 0 {
				return
			}
			// A line keeps its source width, which BoardSVG strokes at (agni issue 1486).
			c.AddStroked(kind, group, gr.GetRefDes(), gr.GetWidth(), pts)
		})
	}

	// Silkscreen and legend labels number in a sequence of their own, and go with the chunk their
	// group hides with.
	for i, t := range boardLabels(b) {
		if t.GetAt() == nil {
			continue
		}
		chunk := chunkOf(t.GetLayer(), strata.art[t.GetLayer()])
		if want != nil && !want[chunk] {
			continue
		}
		ch := chunkFor(chunk)
		ch.labels = append(ch.labels, boardLabel{t: t, seq: num.Uint32(i)})
	}

	netID := boardNetIDs(b, style)
	sheetOf := func(ch *boardChunk, layer string) *geom.PackedSheet {
		vertices, records, keys, ox, oy := ch.c.build()
		// A board net keys its schematic id beside its name where the caller gave one (WithNetIDs),
		// so a highlight naming the net by id lights it here as on a schematic (agni issue 1440).
		for _, k := range keys {
			if k.GetNet() != "" {
				k.NetId = netID(k.GetNet())
			}
		}
		// Silkscreen and legend labels arrive in board coordinates from the reader, so they only
		// rebase to the vertex origin here. The overlay draws the glyphs.
		var labels []*geom.PackedLabel
		var labelRuns []*geom.PackedRun
		for _, bl := range ch.labels {
			t := bl.t
			at, justify, width := boardTextRun(t)
			labels = append(labels, &geom.PackedLabel{
				X: num.Int32(at.X - ox), Y: num.Int32(at.Y - oy),
				Text: t.GetText(), Height: num.Int32(boardTextEm(t)), Width: num.Int32(width),
				RotationDeg: int32(math.Round(t.GetRotationDeg())),
				Justify:     justifyWord(justify), Color: boardTextColor(style, t.GetLayer()),
				Group:  uint32(strata.art[t.GetLayer()]),
				Mirror: t.GetMirror(),
				Kind:   t.GetKind(),
			})
			labelRuns = extendRun(labelRuns, bl.seq, 1)
		}
		sh := &geom.PackedSheet{
			SheetId:         "board",
			LayoutVersion:   packLayoutVersion,
			FontFamily:      style.Font,
			GroupColors:     strata.colors,
			GroupAlphas:     strata.alphas,
			BackgroundColor: style.Page,
			OriginX:         ox,
			OriginY:         oy,
			Vertices:        vertices,
			Primitives:      records,
			KeyColumns:      packKeys(keys),
			LabelColumns:    packLabels(labels),
			UnitsPerMm:      boardUnitsPerMm(b),
		}
		if want != nil {
			sh.Layer = layer
			sh.Runs = ch.runs
			sh.LabelRuns = labelRuns
		}
		return sh
	}
	if want == nil {
		return []*geom.PackedSheet{sheetOf(&whole, "")}
	}
	var out []*geom.PackedSheet
	for _, name := range names {
		ch := chunks[name]
		if len(ch.c.prims) == 0 && len(ch.labels) == 0 {
			continue
		}
		out = append(out, sheetOf(ch, name))
	}
	return out
}

// boardUnitsPerMm is how many of a board's source units make a millimetre.
func boardUnitsPerMm(b *geom.BoardGeometry) float64 { return 1e6 / float64(unitNm(b)) }

// packPad packs a pad that has no padstack, a disk or a turned rectangle with its corners rounded as
// padPts rounds them, keyed as its part's pin.
func packPad(add func(kind, group uint8, refDes, net, pin string, pts [][2]int64), group uint8, pl *geom.ComponentPlacement, pad *geom.Pad) {
	wx, wy := padWorld(pl, pad)
	if pad.GetShape() == "circle" {
		add(primTriangles, group, pl.GetRefDes(), pad.GetNet(), pad.GetNumber(), diskPts(wx, wy, float64(pad.GetSize().GetX())/2))
		return
	}
	if pad.GetChamfer() != nil {
		if _, _, ring := landAt(pl, pad, padLand(pad)); ring != nil {
			add(primTriangles, group, pl.GetRefDes(), pad.GetNet(), pad.GetNumber(), shapeTris(&geom.CopperShape{Outline: &geom.Polyline{Points: ring}}))
			return
		}
	}
	add(primTriangles, group, pl.GetRefDes(), pad.GetNet(), pad.GetNumber(), padPts(wx, wy, pad.GetShape(), pad.GetSize(), pad.RoundRatio, geomath.PadAngle(pl, pad)))
}

// boardGroupColors extends the schematic group palette with the board strata, indexed by
// the group constants so the mapping cannot drift.
func boardGroupColors(style Style) []string {
	colors := make([]string, boardGroupCount)
	colors[groupSymbol] = style.Symbol
	colors[groupWire] = style.Wire
	colors[groupPin] = style.Pin
	colors[groupFree] = style.Free
	colors[groupFrame] = style.Frame
	colors[groupBoardEdge] = style.BoardOutline
	colors[groupBoardCopperFront] = style.CopperFront
	colors[groupBoardCopperBack] = style.CopperBack
	colors[groupBoardCopperInner] = style.CopperInner
	colors[groupBoardThrough] = style.Via
	colors[groupBoardHole] = style.Page
	colors[groupBoardSilk] = style.SilkFront
	colors[groupBoardFab] = style.FabFront
	return colors
}

// shapeTris triangulates a copper shape, its outline less its holes, by earcut. The vertices are
// relative to the shape's first point while earcut runs, so float64 keeps them exact on a board
// metres across.
func shapeTris(sh *geom.CopperShape) [][2]int64 { return shapeTrisStats(sh, nil) }

// shapeTrisStats is shapeTris, with what tiling did written to st when st is not nil.
func shapeTrisStats(sh *geom.CopperShape, st *geomath.TileStats) [][2]int64 {
	var holes [][]*geom.Point
	for _, h := range sh.GetHoles() {
		holes = append(holes, h.GetPoints())
	}
	return polygonTrisStats(sh.GetOutline().GetPoints(), holes, st)
}

// polygonsTriangulated counts polygonTris calls, so a test can tell that a chunk nobody asked for
// cost no triangulation (agni issue 2010).
var polygonsTriangulated atomic.Int64

// polygonTris triangulates an outline less its holes, for a renderer that fills it. A ring shorter
// than three points fills nothing. A large polygon is cut into cells first (geomath.EarcutTiled,
// agni 2014), and a point a cut adds is rounded to a whole nanometre.
func polygonTris(pts []*geom.Point, holeRings [][]*geom.Point) [][2]int64 {
	return polygonTrisStats(pts, holeRings, nil)
}

// polygonTrisStats is polygonTris, with what tiling did written to st when st is not nil.
func polygonTrisStats(pts []*geom.Point, holeRings [][]*geom.Point, st *geomath.TileStats) [][2]int64 {
	polygonsTriangulated.Add(1)
	if len(pts) < 3 {
		return nil
	}
	ox, oy := pts[0].GetX(), pts[0].GetY()
	var flat []float64
	var all []*geom.Point
	addRing := func(ring []*geom.Point) {
		// A ring that repeats its first point at the end closes on itself, which earcut does not want.
		if n := len(ring); n > 1 && ring[0].GetX() == ring[n-1].GetX() && ring[0].GetY() == ring[n-1].GetY() {
			ring = ring[:n-1]
		}
		for _, p := range ring {
			flat = append(flat, float64(p.GetX()-ox), float64(p.GetY()-oy))
			all = append(all, p)
		}
	}
	addRing(pts)
	var holes []int
	for _, h := range holeRings {
		if len(h) < 3 {
			continue
		}
		holes = append(holes, len(all))
		addRing(h)
	}
	verts, idx := geomath.EarcutTiled(flat, holes, st)
	out := make([][2]int64, 0, len(idx))
	for _, i := range idx {
		if i < len(all) {
			out = append(out, [2]int64{all[i].GetX(), all[i].GetY()})
			continue
		}
		out = append(out, [2]int64{int64(verts[2*i]) + ox, int64(verts[2*i+1]) + oy})
	}
	return out
}

// packStackLayer packs a padstack's land on one layer as filled triangles, keyed as the pad or via
// is, and its antipad as an outline where cut says the layer clears around it. A land sits at its
// offset and a custom one fills its outline (agni 1407), placed as landAt places it.
func packStackLayer(add func(kind, group uint8, ref, net, pin string, pts [][2]int64), group uint8, pl *geom.ComponentPlacement, pad *geom.Pad, l *geom.PadstackLayer, cut bool, ref, net, pin string) {
	deg := geomath.PadAngle(pl, pad)
	if a := l.GetAntipad(); cut && a != nil {
		cx, cy, ring := landAt(pl, pad, a)
		if ring == nil {
			ring = outlinePts(cx, cy, a.GetShape(), a.GetSize(), deg)
		}
		add(primLineLoop, group, "", "", "", xy(ring))
	}
	if p := l.GetPad(); p != nil {
		cx, cy, ring := landAt(pl, pad, p)
		switch {
		case ring != nil:
			add(primTriangles, group, ref, net, pin, shapeTris(&geom.CopperShape{Outline: &geom.Polyline{Points: ring}}))
		case p.GetShape() == "circle":
			add(primTriangles, group, ref, net, pin, diskPts(cx, cy, float64(p.GetSize().GetX())/2))
		default:
			add(primTriangles, group, ref, net, pin, padPts(cx, cy, p.GetShape(), p.GetSize(), p.RoundRatio, deg))
		}
	}
}

// outlinePts is a pad shape's outline as a closed loop, a circle for a circle and the rectangle of
// its extent, turned deg degrees CCW, otherwise.
func outlinePts(cx, cy int64, shape string, size *geom.Point, deg float64) []*geom.Point {
	if shape == "circle" {
		r := float64(size.GetX()) / 2
		pts := make([]*geom.Point, 0, viaSegments)
		for i := 0; i < viaSegments; i++ {
			a := 2 * math.Pi * float64(i) / viaSegments
			pts = append(pts, &geom.Point{X: cx + int64(r*math.Cos(a)), Y: cy + int64(r*math.Sin(a))})
		}
		return pts
	}
	q := padQuadPts(cx, cy, size, deg)
	if len(q) < 6 {
		return nil
	}
	var out []*geom.Point
	for _, i := range []int{0, 1, 2, 4} {
		out = append(out, &geom.Point{X: q[i][0], Y: q[i][1]})
	}
	return out
}

// quadPts returns a track segment as a filled quad (two triangles) at true width, floored to
// minStrokeNm. The SVG backend's copperStrokePx uses the same floor, so both draw copper alike.
func quadPts(ax, ay, bx, by, width int64) [][2]int64 {
	dx, dy := float64(bx-ax), float64(by-ay)
	l := math.Hypot(dx, dy)
	if l == 0 {
		return nil
	}
	w := math.Max(float64(width), minStrokeNm)
	hx, hy := -dy/l*w/2, dx/l*w/2
	a1 := [2]int64{ax + int64(hx), ay + int64(hy)}
	a2 := [2]int64{ax - int64(hx), ay - int64(hy)}
	b1 := [2]int64{bx + int64(hx), by + int64(hy)}
	b2 := [2]int64{bx - int64(hx), by - int64(hy)}
	return [][2]int64{a1, a2, b1, b1, a2, b2}
}

// roundSegPts is a segment of the given width with round ends, as triangles: the quad between the
// ends and a disc of the width at each end.
func roundSegPts(ax, ay, bx, by, width int64) [][2]int64 {
	q := quadPts(ax, ay, bx, by, width)
	if q == nil {
		return nil
	}
	r := math.Max(float64(width), minStrokeNm) / 2
	return append(append(q, diskPts(ax, ay, r)...), diskPts(bx, by, r)...)
}

// diskPts is a filled circle as a triangle fan flattened to a list.
func diskPts(cx, cy int64, r float64) [][2]int64 {
	if r <= 0 {
		return nil
	}
	pts := make([][2]int64, 0, viaSegments*3)
	for i := 0; i < viaSegments; i++ {
		a0 := 2 * math.Pi * float64(i) / viaSegments
		a1 := 2 * math.Pi * float64(i+1) / viaSegments
		pts = append(pts,
			[2]int64{cx, cy},
			[2]int64{cx + int64(r*math.Cos(a0)), cy + int64(r*math.Sin(a0))},
			[2]int64{cx + int64(r*math.Cos(a1)), cy + int64(r*math.Sin(a1))})
	}
	return pts
}

// holePts is a drill hole as triangles: a disk of the drill's diameter, or for a slot a stadium of
// that width, its length long and running at deg degrees CCW on the board (agni 2068). The stadium
// is a disk at each end and the quad between them.
func holePts(cx, cy, drill int64, slot *geom.DrillSlot, deg float64) [][2]int64 {
	if slot.GetLength() <= drill {
		return diskPts(cx, cy, float64(drill)/2)
	}
	ax, ay, bx, by := geomath.SlotEnds(float64(cx), float64(cy), drill, slot.GetLength(), deg)
	a := [2]int64{int64(math.Round(ax)), int64(math.Round(ay))}
	b := [2]int64{int64(math.Round(bx)), int64(math.Round(by))}
	pts := quadPts(a[0], a[1], b[0], b[1], drill)
	pts = append(pts, diskPts(a[0], a[1], float64(drill)/2)...)
	return append(pts, diskPts(b[0], b[1], float64(drill)/2)...)
}

// padArcSegments is how many segments draw each rounded corner of a packed pad. Three keep a 0.25 mm
// corner within 0.01 mm of its arc.
const padArcSegments = 3

// padPts is a pad's land as triangles, turned deg degrees CCW on the board. A roundrect rounds its
// corners by geomath.RoundRadius and an oval by half its short side, as the SVG's rx does (agni
// 2114). Any other shape, or a radius of 0, is padQuadPts' two triangles.
func padPts(cx, cy int64, shape string, size *geom.Point, ratio *float64, deg float64) [][2]int64 {
	w, h := float64(size.GetX()), float64(size.GetY())
	var r float64
	switch shape {
	case "oval":
		r = math.Min(w, h) / 2
	case "roundrect":
		r = geomath.RoundRadius(shape, w, h, ratio)
	}
	if r <= 0 || w <= 0 || h <= 0 {
		return padQuadPts(cx, cy, size, deg)
	}
	sin, cos := math.Sincos(deg * math.Pi / 180)
	hw, hh := w/2-r, h/2-r
	var ring [][2]int64
	for k, c := range [][2]float64{{hw, hh}, {-hw, hh}, {-hw, -hh}, {hw, -hh}} {
		for i := 0; i <= padArcSegments; i++ {
			t := (float64(k) + float64(i)/padArcSegments) * math.Pi / 2
			x, y := c[0]+r*math.Cos(t), c[1]+r*math.Sin(t)
			p := [2]int64{cx + int64(math.Round(cos*x-sin*y)), cy + int64(math.Round(sin*x+cos*y))}
			if n := len(ring); n == 0 || ring[n-1] != p {
				ring = append(ring, p)
			}
		}
	}
	if ring[0] == ring[len(ring)-1] {
		ring = ring[:len(ring)-1]
	}
	// The ring is convex, so a fan from its first point covers it.
	pts := make([][2]int64, 0, 3*(len(ring)-2))
	for i := 1; i+1 < len(ring); i++ {
		pts = append(pts, ring[0], ring[i], ring[i+1])
	}
	return pts
}

// padQuadPts is a rect, roundrect or oval pad's extent as two triangles, turned deg degrees CCW on
// the board (geomath.PadAngle).
func padQuadPts(cx, cy int64, size *geom.Point, deg float64) [][2]int64 {
	w, h := float64(size.GetX())/2, float64(size.GetY())/2
	if w <= 0 || h <= 0 {
		return nil
	}
	sin, cos := math.Sincos(deg * math.Pi / 180)
	rot := func(x, y float64) [2]int64 {
		return [2]int64{cx + int64(math.Round(cos*x-sin*y)), cy + int64(math.Round(sin*x+cos*y))}
	}
	c1, c2, c3, c4 := rot(-w, -h), rot(w, -h), rot(w, h), rot(-w, h)
	return [][2]int64{c1, c2, c3, c3, c4, c1}
}
