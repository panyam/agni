package render

import (
	"fmt"
	"math"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	geomath "github.com/panyam/agni/internal/geomath"
)

// framePrim is one worksheet-furniture primitive: a GPU draw kind and its world-space
// vertices. All furniture belongs to groupFrame.
type framePrim struct {
	kind uint8
	pts  [][2]int64
}

// frameLayout is the world-space (Y-up) geometry of the drawing-sheet furniture: the frame lines,
// the zone ruler, and the title-block box. worksheetLines, collectLabels and SheetSVG all read it,
// so the furniture lines and their text remain in step.
type frameLayout struct {
	style geom.WorksheetStyle
	// ol, or, ob, ot are the outer frame line's corners, and l, r, b, t the inner line's, inside
	// which the drawing and the title block sit (b = bottom, t = top; Y-up). OrCAD's frame has one
	// line, so its two coincide.
	ol, or, ob, ot int64
	l, r, b, t     int64
	// m is the ruler strip's width. A zone label sits centred across it, m/2 in from the outer line.
	m int64
	// colX are the zone columns' edges from left to right, and rowY the rows' edges from top to
	// bottom, the first and last on the outer line.
	colX, rowY []int64
	// rulerEm is a zone label's font size, in world units. 0 leaves it to the caller (OrCAD's).
	rulerEm  int64
	tbx, tby int64 // title-block box bottom-left corner
	tbw, tbh int64 // title-block box size
	// scale is the drawing pixels per world unit that SheetSVG draws this sheet at (frameSheet), so
	// the title block takes SVG's pixel sizes in world units (titleBlockPx, agni issue 765).
	scale float64
}

// colLabel is zone column i's ruler number: OrCAD numbers from the right, and KiCad from 1 at the
// left.
func (fl frameLayout) colLabel(i int) string {
	n := len(fl.colX) - 1
	if fl.style == geom.WorksheetStyle_WORKSHEET_STYLE_ORCAD {
		return fmt.Sprint(zoneNumber(int64(n), int64(i)))
	}
	return fmt.Sprint(i + 1)
}

// rowLabel is zone row i's ruler letter, A at the top.
func (fl frameLayout) rowLabel(i int) string {
	return string(rune('A' + i)) // #nosec G115 -- a frame's row index, a handful of letters
}

// tickIn is how far a zone tick runs in from the outer line: across the strip to the inner line
// in KiCad's frame, and 0.6 of the margin in from OrCAD's single line.
func (fl frameLayout) tickIn() int64 {
	if fl.style == geom.WorksheetStyle_WORKSHEET_STYLE_ORCAD {
		return fl.m * 3 / 5
	}
	return fl.m
}

// KiCad's default worksheet, as kicad-cli 10.0.6 draws it on A4 (agni issue 1389): lines 10 mm and
// 12 mm in from the page edge, zones 50 mm wide counted from the outer line, and ruler text 1.3 mm
// tall in the strip.
const (
	kicadFrameMM    = 10.0
	kicadStripMM    = 2.0
	kicadZoneMM     = 50.0
	kicadRulerTxtMM = 1.3
)

// unitsPerMM is the sheet's world units per millimetre, from g.unit_nm. When the source states no
// unit, or its page's short side comes out under minPageMM, it takes the page as A4's 210 mm short
// side, so the frame scales with the page and stays on it. A synthetic EDIF test page 10 µm wide
// put KiCad's 10 mm margin a million units off the page.
func unitsPerMM(g *geom.SchematicGeometry, span int64) float64 {
	if n := g.GetUnitNm(); n > 0 {
		if mm := 1e6 / float64(n); float64(span)/mm >= minPageMM {
			return mm
		}
	}
	return float64(span) / 210
}

// minPageMM is the smallest short side, in millimetres, that unitsPerMM takes a page's stated unit
// for. A5's is 148 mm, and nothing a schematic tool prints on is under 100.
const minPageMM = 100

// edges divides from..to into zones of step, from the from end, with the last zone taking what
// is left. A step of 0 divides it into n equal zones instead.
func edges(from, to int64, step float64, n int) []int64 {
	out := []int64{from}
	if step == 0 {
		for i := 1; i < n; i++ {
			out = append(out, from+(to-from)*int64(i)/int64(n))
		}
		return append(out, to)
	}
	dir := 1.0
	if to < from {
		dir = -1
	}
	for i := 1; ; i++ {
		e := from + int64(math.Round(dir*float64(i)*step))
		if (dir > 0 && e >= to) || (dir < 0 && e <= to) {
			break
		}
		out = append(out, e)
	}
	return append(out, to)
}

// titleBlockPx sizes the title block, in drawing pixels, for an inner frame frameW by frameH px
// holding rows of total weight. Both renderers size it here (agni issue 765). Before, SVG used
// 36% of the frame and WebGL 32% with an 18% floor, so the two drew different blocks.
func titleBlockPx(frameW, frameH, total float64) (w, h float64) {
	rowH := math.Max(10, math.Min(frameH/30, 22))
	return math.Min(frameW*0.36, 360), math.Min(total*rowH, frameH*0.6)
}

// titleBlockFontPx is a title-block row's font size in drawing pixels, for a row rowH px tall.
func titleBlockFontPx(rowH float64) float64 {
	return math.Max(6, math.Min(rowH*0.5, 13))
}

// titleBlockIndentPx is how far a cell's text sits from its cell's left edge, in drawing pixels.
const titleBlockIndentPx = 4.0

// worksheetLayout computes the furniture layout from sheet.Size in the frame g.worksheet names,
// returning false when the sheet has no page. OrCAD's zone-ruler column count comes from zoneCols
// (WS7-038).
func worksheetLayout(g *geom.SchematicGeometry, sheet *geom.SheetGeometry) (frameLayout, bool) {
	sz := sheet.Size
	if sz == nil || sz.Min == nil || sz.Max == nil {
		return frameLayout{}, false
	}
	left, right := sz.Min.X, sz.Max.X
	bottom, top := sz.Min.Y, sz.Max.Y // geom is Y-up: Max.Y is the top edge
	span := right - left
	if h := top - bottom; h < span {
		span = h
	}
	fl := frameLayout{style: g.GetWorksheet()}
	if fl.style == geom.WorksheetStyle_WORKSHEET_STYLE_ORCAD {
		m := span / 50 // 2% inset margin, in world units
		fl.l, fl.r, fl.b, fl.t, fl.m = left+m, right-m, bottom+m, top-m, m
		fl.ol, fl.or, fl.ob, fl.ot = fl.l, fl.r, fl.b, fl.t
		fl.colX = edges(fl.l, fl.r, 0, int(zoneCols(g, sheet)))
		fl.rowY = edges(fl.t, fl.b, 0, 4)
	} else {
		mm := unitsPerMM(g, span)
		frame, strip := int64(math.Round(kicadFrameMM*mm)), int64(math.Round(kicadStripMM*mm))
		fl.ol, fl.or, fl.ob, fl.ot = left+frame, right-frame, bottom+frame, top-frame
		fl.l, fl.r, fl.b, fl.t, fl.m = fl.ol+strip, fl.or-strip, fl.ob+strip, fl.ot-strip, strip
		fl.colX = edges(fl.ol, fl.or, kicadZoneMM*mm, 0)
		fl.rowY = edges(fl.ot, fl.ob, kicadZoneMM*mm, 0)
		fl.rulerEm = geomath.EmOfGlyph(int64(math.Round(kicadRulerTxtMM * mm)))
	}
	fl.scale = frameSheet(sheet, indexSymbols(g)).scale
	w, h := titleBlockPx(float64(fl.r-fl.l)*fl.scale, float64(fl.t-fl.b)*fl.scale, gridWeight(titleBlockGrid(g, sheet)))
	fl.tbw = int64(math.Round(w / fl.scale))
	fl.tbh = int64(math.Round(h / fl.scale))
	fl.tbx = fl.r - fl.tbw
	fl.tby = fl.b
	return fl, true
}

// worksheetLines synthesizes the drawing-sheet furniture in world (Y-up) coordinates: the frame
// lines, the zone-ruler ticks, and the title-block box
// and dividers. It is the WebGL counterpart to drawWorksheet, in world units so it scales under
// the camera. Returns nil when the sheet has no page. Ruler and title-block text is drawn by the
// text overlay (collectLabels, WS7-002b).
func worksheetLines(g *geom.SchematicGeometry, sheet *geom.SheetGeometry) []framePrim {
	if sheet.GetSuppressWorksheet() {
		return nil // the source format carries its own title block/frame (xschem/gEDA); WS7-036
	}
	fl, ok := worksheetLayout(g, sheet)
	if !ok {
		return nil
	}

	var out []framePrim
	rect := func(x0, y0, x1, y1 int64) {
		out = append(out, framePrim{primLineLoop, [][2]int64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}})
	}
	seg := func(x0, y0, x1, y1 int64) {
		out = append(out, framePrim{primLineStrip, [][2]int64{{x0, y0}, {x1, y1}}})
	}

	// The frame: KiCad's two lines with the ruler strip between them, or OrCAD's one.
	rect(fl.l, fl.b, fl.r, fl.t)
	if fl.ol != fl.l {
		rect(fl.ol, fl.ob, fl.or, fl.ot)
	}

	// Zone ruler ticks at the interior column and row edges, in from the outer line.
	tick := fl.tickIn()
	for _, x := range fl.colX[1 : len(fl.colX)-1] {
		seg(x, fl.ot, x, fl.ot-tick) // in from the top edge (down in Y-up)
		seg(x, fl.ob, x, fl.ob+tick) // in from the bottom edge (up)
	}
	for _, y := range fl.rowY[1 : len(fl.rowY)-1] {
		seg(fl.ol, y, fl.ol+tick, y) // in from the left edge
		seg(fl.or, y, fl.or-tick, y) // in from the right edge
	}

	// Title block: bottom-right box plus the shared grid's row and column dividers.
	rows := titleBlockGrid(g, sheet)
	bx, by, bw, bh := titleBlockBox(fl)
	rect(bx, by, bx+bw, by+bh)
	total := gridWeight(rows)
	// Row 0 is the top; geom is Y-up, so accumulate weight downward from the top edge.
	acc := 0.0
	for i, r := range rows {
		yTop := by + bh - int64(math.Round(acc/total*float64(bh)))
		acc += r.weight
		yBot := by + bh - int64(math.Round(acc/total*float64(bh)))
		if i < len(rows)-1 {
			seg(bx, yBot, bx+bw, yBot) // divider under this row
		}
		for _, c := range r.cells {
			if c.x0 > 0.0001 { // interior column divider (skip the outer left edge)
				x := bx + int64(math.Round(c.x0*float64(bw)))
				seg(x, yBot, x, yTop)
			}
		}
	}
	return out
}

// tbCell is one cell of the title-block grid. text may be empty, drawn as an empty cell. x0/x1
// are the cell's horizontal span as fractions of the block width. bold marks a cell that KiCad
// emphasizes (Title, Rev).
type tbCell struct {
	text   string
	x0, x1 float64
	bold   bool
}

// tbRow is one row of the title-block grid, ordered top to bottom, with a relative height
// weight (the Title row is taller) and its cells (one cell = full width; several = split).
type tbRow struct {
	cells  []tbCell
	weight float64
}

// titleBlockGrid builds KiCad's standard title-block cell layout for a sheet, filled from its
// TitleBlock and its position among g.Sheets (the Id n/m cell). drawTitleBlock, worksheetLines
// and collectLabels all read it. Every field cell is always drawn, empty where the source has no
// value. Order matches Eeschema, top to bottom: comments (highest index on top), extra fields,
// company, sheet path, title, the split Size|Date|Rev row, and the Id row.
func titleBlockGrid(g *geom.SchematicGeometry, sheet *geom.SheetGeometry) []tbRow {
	tb := sheet.TitleBlock
	title := sheet.Name
	if tb.GetTitle() != "" {
		title = tb.GetTitle()
	}
	var rows []tbRow
	full := func(text string, bold bool, weight float64) {
		rows = append(rows, tbRow{cells: []tbCell{{text: text, x0: 0, x1: 1, bold: bold}}, weight: weight})
	}

	// Comments stack highest index on top (KiCad order). Empty ones are skipped so the block
	// does not grow for blanks.
	comments := tb.GetComments()
	for i := len(comments) - 1; i >= 0; i-- {
		if comments[i] != "" {
			full(comments[i], false, 1)
		}
	}
	// Extra fields (Drawing, Designer, Prototype, signatures) with no typed cell render as
	// "KEY: value" rows below the comment stack, keeping their key visible.
	for _, kv := range tb.GetExtraFields() {
		full(kv.GetKey()+": "+kv.GetValue(), false, 1)
	}
	full(tb.GetCompany(), true, 1)       // Company
	full("Sheet: "+sheet.Name, false, 1) // Sheet path
	full("Title: "+title, true, 1.7)     // Title (tall, emphasized)
	rows = append(rows, tbRow{weight: 1, cells: []tbCell{
		{text: "Size: " + paperName(g, sheet), x0: 0, x1: 0.30},
		{text: "Date: " + tb.GetDate(), x0: 0.30, x1: 0.72},
		{text: "Rev: " + tb.GetRev(), x0: 0.72, x1: 1, bold: true},
	}})
	rows = append(rows, tbRow{weight: 1, cells: []tbCell{
		{text: "", x0: 0, x1: 0.72},
		{text: "Id: " + sheetOrdinal(g, sheet), x0: 0.72, x1: 1},
	}})
	return rows
}

// gridWeight sums the row weights (the total height the block is divided into).
func gridWeight(rows []tbRow) float64 {
	var total float64
	for _, r := range rows {
		total += r.weight
	}
	return total
}

// titleBlockBox returns the world-space (Y-up) box that the grid fills. x,y is the bottom-left
// corner and w,h the size, as titleBlockPx sizes it for SheetSVG.
func titleBlockBox(fl frameLayout) (x, y, w, h int64) {
	return fl.tbx, fl.tby, fl.tbw, fl.tbh
}

// sheetOrdinal is the "n/m" the Id cell shows: this sheet's 1-based position among the
// design's sheets over the sheet count. Falls back to 1/1 when the sheet is not found.
func sheetOrdinal(g *geom.SchematicGeometry, sheet *geom.SheetGeometry) string {
	n, m := 1, len(g.GetSheets())
	if m == 0 {
		m = 1
	}
	for i, s := range g.GetSheets() {
		if s == sheet || (sheet.GetId() != "" && s.GetId() == sheet.GetId()) {
			n = i + 1
			break
		}
	}
	return fmt.Sprintf("%d/%d", n, m)
}

// isoPaper is the ISO/ANSI sheet-size table in landscape mm. paperName matches page dimensions
// against it.
var isoPaper = []struct {
	name string
	w, h float64
}{
	{"A4", 297, 210}, {"A3", 420, 297}, {"A2", 594, 420}, {"A1", 841, 594}, {"A0", 1189, 841},
	{"A", 279.4, 215.9}, {"B", 431.8, 279.4}, {"C", 558.8, 431.8}, {"D", 863.6, 558.8}, {"E", 1117.6, 863.6},
}

// paperName infers the sheet-size name (A4, A3, ...) from the page bbox scaled by g.unit_nm
// into landscape millimeters, or "" when it matches no standard size or the sidecar carries no
// unit scale. geom.SheetGeometry has no paper-name field, so the Size cell is derived (WS7-021).
func paperName(g *geom.SchematicGeometry, sheet *geom.SheetGeometry) string {
	sz := sheet.GetSize()
	if sz == nil || sz.GetMin() == nil || sz.GetMax() == nil || g.GetUnitNm() == 0 {
		return ""
	}
	mm := func(units int64) float64 { return float64(units) * float64(g.GetUnitNm()) / 1e6 }
	w, h := mm(sz.Max.X-sz.Min.X), mm(sz.Max.Y-sz.Min.Y)
	if h > w {
		w, h = h, w
	}
	for _, p := range isoPaper {
		if math.Abs(w-p.w) <= 3 && math.Abs(h-p.h) <= 3 {
			return p.name
		}
	}
	return ""
}

// zoneCols is the number of horizontal zone divisions in OrCAD's drawing frame. D and E sheets use
// 8, verified against native OrCAD D-size output (WS7-038), and every other or unrecognized size
// uses 6. Vertical divisions are a fixed 4 (rows A..D).
func zoneCols(g *geom.SchematicGeometry, sheet *geom.SheetGeometry) int64 {
	switch paperName(g, sheet) {
	case "D", "E":
		return 8
	default:
		return 6
	}
}

// zoneNumber is the ruler number drawn in column i (0-based, left to right) of a cols-wide zone
// grid. OrCAD's frame numbers zones right-to-left (leftmost = cols, rightmost = 1).
func zoneNumber(cols, i int64) int64 {
	return cols - i
}
