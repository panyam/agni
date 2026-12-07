package geda

import (
	"io"
	"math"
	"slices"
	"strings"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
	"github.com/panyam/agni/internal/symread"
)

// This file reads faithful schematic geometry, the drawing (symbol artwork, wires and labels),
// for the WebGL/SVG renderers. read.go reads the netlist. gEDA is Y-up like geom, so coordinates
// pass through unscaled. The placement transform maps directly. An angle is a geom CCW rotation,
// and a mirror is a y-axis mirror. A .sym's L/B/V/A drawing objects become geom Shapes, and an
// embedded G picture becomes a geom.Image. Symbols resolve through the same opener as the
// netlist. An unresolved symbol falls back to a placeholder box.

func gedaPt(x, y float64) *geom.Point {
	return &geom.Point{X: int64(math.Round(x)), Y: int64(math.Round(y))}
}

// ReadSchematicGeometry parses a gEDA schematic into faithful geometry. open resolves the
// referenced .sym files for their artwork.
func ReadSchematicGeometry(r io.Reader, sourceFile string, open SymbolOpener) (*geom.SchematicGeometry, error) {
	lines, err := readLines(r)
	if err != nil {
		return nil, err
	}
	if !IsGeda([]byte(strings.Join(firstN(lines, 3), "\n"))) {
		return nil, errNotGeda
	}
	g, hier := extractGeometry(lines, sourceFile, open)
	if open != nil && len(hier) > 0 {
		expandGeometry(g, g.Sheets[0], hier, open, []string{sourceFile})
	}
	return g, nil
}

func extractGeometry(lines []string, src string, open SymbolOpener) (*geom.SchematicGeometry, []hierInstance) {
	g := &geom.SchematicGeometry{UnitNm: 1, Prov: &geom.Provenance{SourceFile: src}}
	sheet := &geom.SheetGeometry{Id: "root", SuppressWorksheet: true, Prov: &geom.Provenance{SourceFile: src}}

	var hier []hierInstance // placements whose symbol names a sub-sheet (agni issue 134)
	sources := map[string]string{}
	symByRef := map[string]*geom.SymbolDef{}
	resolveSym := func(symref string) *geom.SymbolDef {
		base := symread.SymbolBase(symref)
		if sd, ok := symByRef[base]; ok {
			return sd
		}
		sd := loadSymbol(symref, base, open)
		symByRef[base] = sd
		return sd
	}

	i := 0
	for i < len(lines) {
		f := strings.Fields(lines[i])
		if len(f) == 0 {
			i++
			continue
		}
		switch f[0] {
		case "C":
			cx, _ := atof(field(f, 1))
			cy, _ := atof(field(f, 2))
			angle := atoiInt(field(f, 4))
			mirror := atoiInt(field(f, 5))
			symref := field(f, 6)
			base := symread.SymbolBase(symref)
			attrs, fields, next := attrBlockFields(lines, i+1)
			i = next
			// A .sch writes an attached attribute where it sits on the sheet, at its angle on the
			// sheet. The renderer adds the placement's turn to a field's own, so each field keeps
			// only the part of its angle the placement does not supply (agni issue 1344).
			for _, fl := range fields {
				fl.RotationDeg = int32((((int(fl.RotationDeg) - angle) % 360) + 360) % 360)
			}
			if annotationSymbols[base] && !geomRenderAnnotation[base] {
				continue // clutter annotation, not drawn in geometry (WS7-037)
			}
			resolveSym(symref)
			// A power/ground symbol names the net at its pin rather than being a part, so read.go
			// keeps it out of Components. It spells that name in its instance net= attribute. As a
			// net_anchor the glyph is addressable. A refdes would offer a component that does not
			// exist.
			ref, anchor := attrs["refdes"], ""
			if isPowerSymbol(base) {
				// The netlist side resolves an anchor by the same fallback (resolveAnchors). The
				// instance's net= names it, else the symbol's own, else the conventional supply for
				// that symbol family. Sharing the ladder makes the glyph's key agree with the net it
				// joins. A ground symbol keyed to one name while the solver used another would be
				// worse than one keyed to nothing.
				anchor = netFromNetAttr(attrs["net"])
				if anchor == "" {
					if open != nil {
						if data, err := open(symref); err == nil {
							anchor = symbolNet(splitLines(data))
						}
					}
				}
				if anchor == "" {
					anchor = conventionalSupply(base)
				}
				ref = ""
			}
			pl := &geom.SymbolPlacement{
				RefDes:    ref,
				NetAnchor: anchor,
				CellRef:   base,
				Transform: &geom.Transform{Origin: gedaPt(cx, cy), RotationDeg: int32(angle % 360), MirrorY: mirror == 1},
				Prov:      &geom.Provenance{SourceFile: src, SourceId: attrs["refdes"]},
				Fields:    fields,
			}
			sheet.Placements = append(sheet.Placements, pl)
			if src := sheetSource(attrs, symref, open, sources); src != "" && ref != "" {
				hier = append(hier, hierInstance{ref: ref, symref: symref, source: src})
			}
		case "N", "U":
			x1, _ := atof(field(f, 1))
			y1, _ := atof(field(f, 2))
			x2, _ := atof(field(f, 3))
			y2, _ := atof(field(f, 4))
			attrs, _, next := readAttrBlock(lines, i+1)
			i = next
			pts := []*geom.Point{gedaPt(x1, y1), gedaPt(x2, y2)}
			if field(f, 0) == "U" {
				// A gEDA `U` is a bus segment (WS7-042). It is drawn as a KIND_BUS wire named by its
				// inline netname. The netlist reader flags the same name on ir.BusNotModeled.Label,
				// so the wire styles as a bus and a bus-not-modeled finding highlights it by name
				// (WS7-042b). It is not routed through findWire, so it never merges into the
				// plain-net pool.
				sheet.Wires = append(sheet.Wires, &geom.WireGeometry{
					Kind: geom.WireGeometry_KIND_BUS, Net: attrs["netname"],
					Polylines: []*geom.Polyline{{Points: pts}},
				})
			} else {
				w := findWire(sheet, attrs["netname"])
				w.Polylines = append(w.Polylines, &geom.Polyline{Points: pts})
			}
		case "T":
			text, next := readText(lines, i)
			i = next
			tx, _ := atof(field(f, 1))
			ty, _ := atof(field(f, 2))
			if k, v, ok := splitAttr(text); ok {
				if k == "netname" {
					sheet.Labels = append(sheet.Labels, &geom.Label{Text: v, Origin: gedaPt(tx, ty), Height: geomath.GlyphOfEm(100)})
				}
				continue // other attributes (device=, footprint=) are not drawn
			}
			sheet.Labels = append(sheet.Labels, &geom.Label{Text: firstLine(text), Origin: gedaPt(tx, ty), Height: geomath.GlyphOfEm(100)})
		case "G":
			img, next := readPicture(lines, i, gedaPt)
			i = next
			if img != nil {
				sheet.Images = append(sheet.Images, img)
			}
		case "H":
			_, next := readText(lines, i)
			i = next
		default:
			i++
		}
	}

	for _, sd := range symByRef {
		g.Symbols = append(g.Symbols, sd)
	}
	sheet.Size = gedaSheetBounds(sheet)
	g.Sheets = []*geom.SheetGeometry{sheet}
	return g, hier
}

// expandGeometry adds a sheet for each placement of a sub-sheet, under the sheet that places it (agni
// issue 134). A block placed twice is drawn twice, once per placement, so a part or net inside each
// highlights on its own sheet. A sheet's id is its placement's path, such as X1 or X1/U3, the same
// path the netlist prefixes its parts and nets with, and the one a wire end's sheet names.
func expandGeometry(g *geom.SchematicGeometry, parent *geom.SheetGeometry, hier []hierInstance, open SymbolOpener, stack []string) {
	have := map[string]bool{}
	for _, sd := range g.Symbols {
		have[sd.GetCellRef()] = true
	}
	for _, h := range hier {
		if slices.Contains(stack, h.source) || len(stack) >= maxHierDepth {
			continue
		}
		data, err := open(h.source)
		if err != nil {
			continue
		}
		lines := splitLines(data)
		if !IsGeda([]byte(strings.Join(firstN(lines, 3), "\n"))) {
			continue
		}
		child, childHier := extractGeometry(lines, h.source, open)
		sheet := child.Sheets[0]
		path := h.ref
		if parent.GetId() != "root" {
			path = parent.GetId() + hierSeparator + h.ref
		}
		prefix := path + hierSeparator
		sheet.Id, sheet.Name, sheet.ParentId = path, h.ref+" ("+h.source+")", parent.GetId()
		// A port symbol inside is not a part, as in the netlist, so it draws with no designator, as a
		// power symbol does. Its label still draws.
		ports := map[string]bool{}
		if data, err := open(h.symref); err == nil {
			for _, sp := range symbolPins(splitLines(data)) {
				if sp.name != "" {
					ports[sp.name] = true
				}
			}
		}
		for _, pl := range sheet.Placements {
			switch {
			case ports[pl.RefDes]:
				pl.RefDes = ""
			case pl.RefDes != "":
				pl.RefDes = prefix + pl.RefDes
			}
		}
		for _, w := range sheet.Wires {
			if w.Net != "" {
				w.Net = prefix + w.Net
			}
		}
		for _, sd := range child.Symbols {
			if !have[sd.GetCellRef()] {
				have[sd.GetCellRef()] = true
				g.Symbols = append(g.Symbols, sd)
			}
		}
		g.Sheets = append(g.Sheets, sheet)
		expandGeometry(g, sheet, childHier, open, append(slices.Clone(stack), h.source))
	}
}

func findWire(sheet *geom.SheetGeometry, net string) *geom.WireGeometry {
	for _, w := range sheet.Wires {
		if w.Net == net {
			return w
		}
	}
	w := &geom.WireGeometry{Net: net}
	sheet.Wires = append(sheet.Wires, w)
	return w
}

// loadSymbol builds a SymbolDef from a resolved .sym, or a placeholder box if it cannot resolve.
func loadSymbol(symref, base string, open SymbolOpener) *geom.SymbolDef {
	sd := &geom.SymbolDef{
		CellRef: base,
		Asset:   &geom.Asset{Kind: geom.Asset_KIND_SYMBOL, Id: base, Prov: &geom.Provenance{SourceFile: symref}},
	}
	var data []byte
	var err error
	if open != nil {
		data, err = open(symref)
	}
	if open == nil || err != nil {
		sd.Shapes = []*geom.Shape{{Kind: geom.Shape_KIND_RECT, Points: []*geom.Point{{X: 0, Y: 0}, {X: 400, Y: 400}}}}
		sd.Bbox = &geom.BBox{Min: &geom.Point{X: 0, Y: 0}, Max: &geom.Point{X: 400, Y: 400}}
		sd.Asset.Placeholder = true
		return sd
	}
	lines := splitLines(data)
	sd.Shapes = symbolShapes(lines)
	for _, sp := range symbolPins(lines) {
		sd.Pins = append(sd.Pins, &geom.PinPoint{PortRef: sp.number, Name: sp.name, Loc: gedaPt(sp.x, sp.y)})
	}
	sd.Bbox = geomath.SymbolBBox(sd)
	return sd
}

// symbolShapes turns a gEDA .sym's drawing objects into geom Shapes. L becomes a polyline, B a
// rect (gEDA boxes are x,y + width,height), V a circle and A an arc. P (pins) are captured as
// PinPoints elsewhere.
func symbolShapes(lines []string) []*geom.Shape {
	var shapes []*geom.Shape
	i := 0
	for i < len(lines) {
		f := strings.Fields(lines[i])
		if len(f) == 0 {
			i++
			continue
		}
		switch f[0] {
		case "L":
			x1, _ := atof(field(f, 1))
			y1, _ := atof(field(f, 2))
			x2, _ := atof(field(f, 3))
			y2, _ := atof(field(f, 4))
			shapes = append(shapes, &geom.Shape{Kind: geom.Shape_KIND_POLYLINE, Points: []*geom.Point{gedaPt(x1, y1), gedaPt(x2, y2)}})
			i++
		case "B":
			x, _ := atof(field(f, 1))
			y, _ := atof(field(f, 2))
			w, _ := atof(field(f, 3))
			h, _ := atof(field(f, 4))
			shapes = append(shapes, &geom.Shape{Kind: geom.Shape_KIND_RECT, Points: []*geom.Point{gedaPt(x, y), gedaPt(x+w, y+h)}})
			i++
		case "V":
			x, _ := atof(field(f, 1))
			y, _ := atof(field(f, 2))
			rad, _ := atof(field(f, 3))
			shapes = append(shapes, &geom.Shape{Kind: geom.Shape_KIND_CIRCLE, Points: []*geom.Point{gedaPt(x, y)}, Radius: int64(math.Round(rad))})
			i++
		case "A":
			cx, _ := atof(field(f, 1))
			cy, _ := atof(field(f, 2))
			rad, _ := atof(field(f, 3))
			a, _ := atof(field(f, 4))
			b, _ := atof(field(f, 5))
			shapes = append(shapes, geomath.ArcShape(cx, cy, rad, a, b, gedaPt))
			i++
		case "P", "H", "T":
			// A pin (captured as PinPoint), path, or text may own an attached block or body; skip it.
			_, next := gedaConsume(lines, i)
			i = next
		default:
			i++
		}
	}
	return shapes
}

// gedaConsume skips an object that may own an attribute block ({...}) or a multi-line text body,
// returning the index of the next object.
func gedaConsume(lines []string, i int) (map[string]string, int) {
	f := strings.Fields(lines[i])
	if len(f) > 0 && f[0] == "T" {
		_, next := readText(lines, i)
		return nil, next
	}
	attrs, _, next := readAttrBlock(lines, i+1)
	return attrs, next
}

func firstLine(s string) string {
	if nl := strings.IndexByte(s, '\n'); nl >= 0 {
		return s[:nl]
	}
	return s
}

func gedaSheetBounds(sheet *geom.SheetGeometry) *geom.BBox {
	var b geomath.Bounds
	for _, w := range sheet.Wires {
		for _, pl := range w.Polylines {
			for _, p := range pl.Points {
				b.Add(p)
			}
		}
	}
	for _, pl := range sheet.Placements {
		if pl.Transform != nil {
			b.Add(pl.Transform.Origin)
		}
	}
	for _, im := range sheet.Images {
		if im.Bbox != nil {
			b.Add(im.Bbox.Min)
			b.Add(im.Bbox.Max)
		}
	}
	return b.BBox()
}
