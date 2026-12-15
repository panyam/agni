package render

import (
	"math"
	"sort"
	"strings"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	geomath "github.com/panyam/agni/internal/geomath"
)

// placedLabel is one piece of schematic text positioned in world (sheet, Y-up) coordinates,
// with the color the SVG backend would draw it in. Height is in world units; the text
// overlay scales it to pixels with the view camera.
type placedLabel struct {
	x, y        int64
	text        string
	height      int64
	rotationDeg int32
	justify     string
	color       string
	maxWidth    int64     // world-space width to condense into (0 = unbounded); see boxTextWidth
	runs        []textRun // the text split by markup, nil when it draws as one plain run
	font        string    // the text's own font family (geom.Field.font), "" for the sheet's
	refDes      string    // the part a placement field belongs to, "" for any other text
	kind        string    // "cell" for a part's Cell field (geom.PackedLabel.kind), "" otherwise
}

// collectLabels gathers all schematic text for a sheet in world (Y-up) coordinates:
// placement fields (ref-des/value), sheet labels, symbol annotations, pin numbers and names,
// and the synthesized worksheet text (zone-ruler numbers/letters and the title-block fields).
// It is the text counterpart to PackSheet's geometry. The packer rebases these into
// PackedSheet.Labels and the WebGL overlay draws them. Their colors come from the Style palette,
// which the SVG backend also uses.
func collectLabels(g *geom.SchematicGeometry, sheet *geom.SheetGeometry, style Style) []placedLabel {
	syms := indexSymbols(g)
	// World text height for text that carries none, which many readers leave unset. One sheet
	// default keeps such text a consistent, readable size under the page-fitting camera.
	def := defaultTextHeight(g, sheet)
	var out []placedLabel
	mk := g.GetTextMarkup()
	add := func(x, y int64, text, markup string, h int64, rot int32, justify, color string, maxWidth int64) {
		if text == "" {
			return
		}
		// Markup draws on a single line only, as the SVG backend draws it (drawText).
		var runs []textRun
		if !strings.Contains(text, "\n") {
			runs = markupRuns(markup, text)
		}
		text = runsText(runs, text)
		if h <= 0 {
			h = def
		}
		// The overlay draws the height as the font size, the em, and a geom height is the glyph's,
		// as labelFont draws it (agni issue 1389).
		h = geomath.EmOfGlyph(h)
		// Keep text upright like the SVG backend (see readableText). The WebGL overlay applies
		// rotationDeg/justify verbatim, so it must receive already-readable values.
		rot, justify = readableText(rot, justify)
		out = append(out, placedLabel{x: x, y: y, text: text, runs: runs, height: h, rotationDeg: rot, justify: justify, color: color, maxWidth: maxWidth})
	}

	// Placement text fields (ref-des, value, custom), already in sheet coordinates. KiCad rotates
	// a field with its parent symbol, so add the placement rotation to the field's own.
	for _, pl := range sheet.Placements {
		rot := placementRotation(pl.Transform)
		for _, f := range pl.Fields {
			if !f.Visible || f.Origin == nil {
				continue
			}
			n := len(out)
			add(f.Origin.X, f.Origin.Y, f.Value, mk, f.Height, rot+f.RotationDeg, f.Justify, style.Field, 0)
			if len(out) > n {
				out[n].font = f.GetFont()
				out[n].refDes = pl.GetRefDes()
				if f.GetName() == "Cell" {
					out[n].kind = "cell"
				}
			}
		}
	}
	// Sheet labels (net labels, page text). Multi-line free-text columns shrink by the
	// freeTextFit factor, as in the SVG backend (WS7-038), applied to the world text height.
	fit := freeTextFit(g, sheet)
	for _, l := range sheet.Labels {
		if l.Origin == nil {
			continue
		}
		h := l.Height
		if f, ok := fit[l]; ok {
			eff := h
			if eff <= 0 {
				eff = def
			}
			h = int64(float64(eff) * f)
		}
		add(l.Origin.X, l.Origin.Y, l.Text, mk, h, l.RotationDeg, l.Justify, style.Label, 0)
	}
	// Symbol annotations and pin numbers/names are symbol-local; transform to sheet space.
	for _, pl := range sheet.Placements {
		sym := symbolFor(syms, pl)
		if sym == nil {
			continue
		}
		rot := placementRotation(pl.Transform)
		for _, a := range sym.Annotations {
			if a.Origin == nil {
				continue
			}
			wp := geomath.ApplyTransform(pl.Transform, a.Origin)
			add(wp.X, wp.Y, a.Text, mk, a.Height, rot, a.Justify, style.Annotation, captionWidth(sym))
		}
		for _, pin := range sym.Pins {
			if pin.LabelOrigin == nil {
				continue
			}
			lx, ly, lrot, lj := pinTextAt(pl.Transform, pin, pin.LabelOrigin, pin.Justify)
			// Resolved here rather than left to add(), because the number offset below needs it.
			h := pin.Height
			if h <= 0 {
				h = def
			}
			// The number takes its own origin when the source places it apart from the name,
			// otherwise it stacks a line below the name (Y-up, so -h). Mirrors the SVG backend.
			// Without the offset the overlay draws the name over the number.
			nx, ny, nrot, nj := lx, ly-int64(float64(h)*1.4), lrot, lj
			if pin.NumberOrigin != nil {
				nx, ny, nrot, nj = pinTextAt(pl.Transform, pin, pin.NumberOrigin, pin.NumberJustify)
			}
			add(nx, ny, pin.PortRef, "", h, nrot, nj, style.Ruler, 0)
			add(lx, ly, pinName(pl, pin), mk, h, lrot, lj, style.PinName, 0)
		}
	}
	// Worksheet furniture text: zone-ruler numbers/letters and the title-block fields.
	out = append(out, worksheetLabels(g, sheet, def, style)...)
	return out
}

// worksheetLabels positions the zone-ruler numbers/letters and the title-block field text. It
// reads the frameLayout that also places the furniture geometry (worksheet.go), so labels sit in
// their cells. It returns nothing when the sheet has no page.
func worksheetLabels(g *geom.SchematicGeometry, sheet *geom.SheetGeometry, textH int64, style Style) []placedLabel {
	if sheet.GetSuppressWorksheet() {
		return nil // no synthetic worksheet, so no ruler/title-block text either (xschem/gEDA); WS7-036
	}
	fl, ok := worksheetLayout(g, sheet)
	if !ok {
		return nil
	}
	var out []placedLabel
	// OrCAD's ruler text takes the sheet's default size as the em, as it always has, and KiCad's is
	// 1.3 mm tall (agni issue 1389).
	rulerH := textH
	if fl.rulerEm > 0 {
		rulerH = fl.rulerEm
	}

	// Column numbers centred in each column across the top and bottom strips, and row letters down
	// the sides, A at the top. Each sits m/2 in from the outer line.
	for i := 0; i+1 < len(fl.colX); i++ {
		cx := (fl.colX[i] + fl.colX[i+1]) / 2
		label := fl.colLabel(i)
		out = append(out, placedLabel{cx, fl.ot - fl.m/2, label, rulerH, 0, "center center", style.Ruler, 0, nil, "", "", ""})
		out = append(out, placedLabel{cx, fl.ob + fl.m/2, label, rulerH, 0, "center center", style.Ruler, 0, nil, "", "", ""})
	}
	for i := 0; i+1 < len(fl.rowY); i++ {
		cy := (fl.rowY[i] + fl.rowY[i+1]) / 2
		label := fl.rowLabel(i)
		out = append(out, placedLabel{fl.ol + fl.m/2, cy, label, rulerH, 0, "center center", style.Ruler, 0, nil, "", "", ""})
		out = append(out, placedLabel{fl.or - fl.m/2, cy, label, rulerH, 0, "center center", style.Ruler, 0, nil, "", "", ""})
	}
	// Title-block field text from the shared grid, each cell at its cell's center-left. Row 0 is
	// the top; geom is Y-up, so weight accumulates downward from the box top edge.
	// The font and indent are SheetSVG's pixel sizes in world units, so both renderers draw one block
	// (agni issue 765).
	rows := titleBlockGrid(g, sheet)
	bx, by, bw, bh := titleBlockBox(fl)
	if total := gridWeight(rows); total > 0 && fl.scale > 0 {
		indent := int64(math.Round(titleBlockIndentPx / fl.scale))
		acc := 0.0
		for _, row := range rows {
			yTop := by + bh - int64(math.Round(acc/total*float64(bh)))
			acc += row.weight
			yBot := by + bh - int64(math.Round(acc/total*float64(bh)))
			cy := (yTop + yBot) / 2
			th := int64(math.Round(titleBlockFontPx(float64(yTop-yBot)*fl.scale) / fl.scale))
			for _, cell := range row.cells {
				if cell.text == "" {
					continue
				}
				out = append(out, placedLabel{bx + int64(cell.x0*float64(bw)) + indent, cy, cell.text, th, 0, "left center", style.Annotation, 0, nil, "", "", ""})
			}
		}
	}
	return out
}

// captionWidth returns the world-space width a symbol's caption may occupy. That is the width of
// its widest BOX figure, and the authoring tool fits a label like "Net Splitter" inside that
// figure. drawText and the WebGL overlay's textLength condense a wider caption to fit. It falls
// back to the symbol bounding box, then 0 (unbounded). The box is symbol-local, so a rotated
// placement is correct too.
func captionWidth(sym *geom.SymbolDef) int64 {
	if sym == nil {
		return 0
	}
	var body int64
	for _, s := range sym.Shapes {
		if s.Kind != geom.Shape_KIND_RECT || s.FigureGroup != "BOX" || len(s.Points) < 2 {
			continue
		}
		if w := absI64(s.Points[1].X - s.Points[0].X); w > body {
			body = w
		}
	}
	if body > 0 {
		return body
	}
	return bboxWidth(sym.Bbox)
}

// bboxWidth is a bounding box's absolute width, or 0 for a nil/empty box.
func bboxWidth(box *geom.BBox) int64 {
	if box == nil || box.Min == nil || box.Max == nil {
		return 0
	}
	return absI64(box.Max.X - box.Min.X)
}

func absI64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// defaultTextHeight returns the world text height for labels that have none, such as pin numbers
// and names. It takes the median of the explicit field/label heights on the sheet, so pin text
// matches the rest. It falls back to the frame margin, then 1.
func defaultTextHeight(g *geom.SchematicGeometry, sheet *geom.SheetGeometry) int64 {
	var hs []int64
	for _, pl := range sheet.Placements {
		for _, f := range pl.Fields {
			if f.Visible && f.Height > 0 {
				hs = append(hs, f.Height)
			}
		}
	}
	for _, l := range sheet.Labels {
		if l.Height > 0 {
			hs = append(hs, l.Height)
		}
	}
	if len(hs) == 0 {
		// ~2% of the page as the em, readable under the page-fitting camera. The default is a glyph
		// height, as a stated one is, so the em comes out at 2% (agni issue 1389).
		if sz := sheet.GetSize(); sz.GetMin() != nil && sz.GetMax() != nil {
			span := min(sz.Max.X-sz.Min.X, sz.Max.Y-sz.Min.Y)
			return max(geomath.GlyphOfEm(float64(span)/50), 1)
		}
		return 1
	}
	sort.Slice(hs, func(i, j int) bool { return hs[i] < hs[j] })
	return hs[len(hs)/2]
}
