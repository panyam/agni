package render

import (
	"fmt"
	"math"
	"slices"

	"github.com/panyam/agni/core/svg"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	geomath "github.com/panyam/agni/internal/geomath"
)

// The highlight layer projects a renderer-agnostic selection into a drawable overlay, decoupled
// from the base sheet render. The selection is a geom.HighlightSpec, "these components, nets, and
// pins, in this color/alpha". HighlightPacked joins a PackedSheet by primitive index so a GPU
// renderer redraws just those primitives, and HighlightSVG emits a transparent SVG document in
// SheetSVG's exact frame. Both resolve the same spec semantics, so the same elements light up on
// either backend.

// highlightAlpha normalizes a spec alpha: values outside (0, 1) mean fully opaque (proto3
// cannot distinguish unset from 0, and an invisible highlight is never what a caller means).
func highlightAlpha(a float32) float64 {
	if a <= 0 || a >= 1 {
		return 1
	}
	return float64(a)
}

// highlightPathAlpha normalizes a PATH-style alpha (WS9-040): unset/out-of-range means
// translucent (0.4), not opaque, so the focus highlighter marks a net's path like a marker
// pen and the wire underneath remains visible. An explicit in-range alpha is honored.
func highlightPathAlpha(a float32) float64 {
	if a <= 0 || a >= 1 {
		return 0.4
	}
	return float64(a)
}

// boardNetAlpha is the opacity a net lit on the board repaints its copper at, twinned with
// web/src/highlights.ts boardNetAlpha (agni issue 1543). The default path alpha of 0.4 gives opaque
// copper, and a fainter alpha fades it in proportion.
func boardNetAlpha(a float32) float64 {
	return math.Min(1, highlightPathAlpha(a)/0.4)
}

// highlightColor normalizes a spec color, defaulting an empty one.
func highlightColor(c string) string {
	if c == "" {
		return DefaultHighlightColor
	}
	return c
}

// specMatcher is one spec's target sets, indexed for O(1) membership tests.
type specMatcher struct {
	comps  map[string]bool
	nets   map[string]bool
	netIDs map[string]bool    // per-instance net ids (WS9); a spec targeting one net instance lists it here
	busIDs map[string]bool    // bus NAMES (WS7-042b); a bus has no net, so it joins by name
	pins   map[[2]string]bool // {ref_des, pin}
}

func matcherFor(spec *geom.HighlightSpec) specMatcher {
	m := specMatcher{comps: map[string]bool{}, nets: map[string]bool{}, netIDs: map[string]bool{}, busIDs: map[string]bool{}, pins: map[[2]string]bool{}}
	for _, c := range spec.GetComponents() {
		m.comps[c] = true
	}
	for _, n := range spec.GetNets() {
		m.nets[n] = true
	}
	for _, id := range spec.GetNetIds() {
		m.netIDs[id] = true
	}
	for _, id := range spec.GetBusIds() {
		m.busIDs[id] = true
	}
	for _, p := range spec.GetPins() {
		m.pins[[2]string{p.GetRefDes(), p.GetPin()}] = true
	}
	return m
}

// matchWire reports whether a wire with the given net name and per-instance id falls in the spec,
// by id when the spec lists ids (targeting ONE of two same-named nets) OR by name when it lists
// names. A spec listing only ids never matches by name, so per-instance focus does not bleed onto a
// sibling net that shares the name (WS9).
func (m specMatcher) matchWire(net, netID string) bool {
	if netID != "" && m.netIDs[netID] {
		return true
	}
	return net != "" && m.nets[net]
}

// matchBus reports whether a bus (trunk or entry) with the given name falls in the spec. A bus has
// no net, so its NAME is its only join key (WS7-042b). The name is the range-label identity on
// WireGeometry.Net / PrimitiveKey.bus_id.
func (m specMatcher) matchBus(busID string) bool {
	return busID != "" && m.busIDs[busID]
}

// isBusKind reports whether a wire geometry kind is a bus trunk or entry, so bus matching gates on
// the construct kind. It cannot gate on the name field, because a net wire fills that field too.
func isBusKind(k geom.WireGeometry_Kind) bool {
	return k == geom.WireGeometry_KIND_BUS || k == geom.WireGeometry_KIND_BUS_ENTRY
}

// matchKey reports whether a packed primitive key falls in the spec's selection. A listed
// component matches all its primitives (symbol graphics and pins), a listed net its wire
// polylines, a listed bus its trunk/entry quads, and a listed pin just that pin's primitive.
func (m specMatcher) matchKey(k *geom.PrimitiveKey) bool {
	if k.GetRefDes() != "" && m.comps[k.GetRefDes()] {
		return true
	}
	if m.matchWire(k.GetNet(), k.GetNetId()) {
		return true
	}
	if m.matchBus(k.GetBusId()) {
		return true
	}
	return k.GetPin() != "" && m.pins[[2]string{k.GetRefDes(), k.GetPin()}]
}

// HighlightPacked resolves highlight specs against one packed sheet. For each spec, in the same
// order, it returns the indices of the primitives the spec selects plus the spec's style. The
// caller redraws those primitives above the base geometry. No vertices are duplicated, because the
// group joins PackedSheet.vertices/primitives by index. An element matched by several specs
// belongs to each matching group. The renderer owns paint order, where a later spec wins.
func HighlightPacked(sheet *geom.PackedSheet, specs []*geom.HighlightSpec) *geom.PackedHighlight {
	out := &geom.PackedHighlight{}
	keys := PackedKeys(sheet)
	for _, spec := range specs {
		m := matcherFor(spec)
		g := &geom.PackedHighlight_Group{Color: spec.GetColor(), Alpha: spec.GetAlpha(), Shape: spec.GetShape()}
		for _, k := range keys {
			if m.matchKey(k) && !pickOnly(sheet, k.GetPrimitive()) {
				g.Primitives = append(g.Primitives, k.GetPrimitive())
			}
		}
		out.Groups = append(out.Groups, g)
	}
	return out
}

// pickOnly reports whether a packed primitive is a footprint's pick area (groupBoardPickFront or
// groupBoardPickBack), which a click reads and no highlight lights, since nothing draws it.
func pickOnly(sheet *geom.PackedSheet, primitive uint32) bool {
	i := int(primitive)*primRecordBytes + 1
	if i >= len(sheet.GetPrimitives()) {
		return false
	}
	g := sheet.GetPrimitives()[i]
	return g == groupBoardPickFront || g == groupBoardPickBack
}

// highlightStrokePx is the overlay stroke width, wider than the base render's strokePx so
// the highlight reads as a halo around the element rather than repainting its line.
const highlightStrokePx = strokePx * 3

// pathStrokePx is the PATH highlighter's stroke width (WS9-040), twice the outline halo, so a
// focused net's translucent path reads as a marker stroke.
const pathStrokePx = highlightStrokePx * 2

// highlightEntity is one matched entity resolved to world coordinates. An entity is a component
// with its placed symbol shapes and its pin connect points, a net or bus with every polyline of
// its wires sheet-wide, or a single listed pin. Strategies draw entities, never raw sheet
// elements, so a bounding rect frames one component or one net rather than the union of
// everything matched.
type highlightEntity struct {
	shapes    []*geom.Shape
	polylines []*geom.Polyline
	pins      []*geom.Point
	// part is set on a whole component. Only a part's frame takes the span floor (frameFloor), so a
	// lone pin keeps a frame a few pixels across and does not cover its neighbours (agni issue 1536).
	part bool
}

// highlightStrategy is HighlightSVG's shape dispatch. It decides how one matched entity draws into
// the overlay. outlineStrategy re-strokes the entity's own geometry (WS9-016, the default), and the
// bounding strategies frame its bounds with a translucent fill.
type highlightStrategy interface {
	// normAlpha normalizes the spec's raw alpha for this strategy. Outline treats
	// unset/out-of-range as opaque, the bounding shapes as 0.3 (an opaque box would hide
	// the entity it frames).
	normAlpha(a float32) float64
	// entity draws one matched entity in the spec's style.
	entity(c *svg.Canvas, e *highlightEntity, fr sheetFrame, color string, alpha float64)
}

// collectEntities resolves one spec's selection against a sheet into entities in paint order.
// Matched nets and buses come first, each merging its wires into one entity in first-seen order.
// Placements follow, a matched component as one entity holding its shapes and every pin point,
// and an individually listed pin as its own single-point entity.
func collectEntities(syms map[string]*geom.SymbolDef, sheet *geom.SheetGeometry, m specMatcher) []*highlightEntity {
	var out []*highlightEntity
	byNet := map[string]*highlightEntity{}
	for _, w := range sheet.Wires {
		// A bus (WS7-042b) joins by its NAME, and its segments group into one entity so an OUTLINE
		// re-stroke recolors the whole bus. The branch gates on the bus kind, so a net wire with
		// the same name never enters it.
		if isBusKind(w.GetKind()) && m.matchBus(w.GetNet()) {
			key := "bus:" + w.GetNet()
			e := byNet[key]
			if e == nil {
				e = &highlightEntity{}
				byNet[key] = e
				out = append(out, e)
			}
			e.polylines = append(e.polylines, w.Polylines...)
			continue
		}
		if !m.matchWire(w.GetNet(), w.GetNetId()) {
			continue
		}
		// Group wires per net INSTANCE (by id when present, else name), so two same-named nets
		// frame as two entities, not one merged span (WS9).
		key := w.GetNet()
		if w.GetNetId() != "" {
			key = w.GetNetId()
		}
		e := byNet[key]
		if e == nil {
			e = &highlightEntity{}
			byNet[key] = e
			out = append(out, e)
		}
		e.polylines = append(e.polylines, w.Polylines...)
	}
	for _, pl := range sheet.Placements {
		wholeComp := m.comps[pl.GetRefDes()]
		var comp *highlightEntity
		if wholeComp {
			comp = &highlightEntity{shapes: placedShapes(syms, pl), part: true}
			out = append(out, comp)
		}
		sym := symbolFor(syms, pl)
		if sym == nil {
			continue
		}
		for _, pin := range sym.Pins {
			if !wholeComp && !m.pins[[2]string{pl.GetRefDes(), pin.GetPortRef()}] {
				continue
			}
			wp := geomath.PlacePin(pl.Transform, pin)
			if wp == nil {
				continue
			}
			if wholeComp {
				comp.pins = append(comp.pins, wp)
			} else {
				out = append(out, &highlightEntity{pins: []*geom.Point{wp}})
			}
		}
	}
	return out
}

// outlineStrategy re-strokes the entity's own geometry at highlightStrokePx (see strokeEntity).
type outlineStrategy struct{}

func (outlineStrategy) normAlpha(a float32) float64 { return highlightAlpha(a) }

func (outlineStrategy) entity(c *svg.Canvas, e *highlightEntity, fr sheetFrame, color string, alpha float64) {
	strokeEntity(c, e, fr, color, alpha, highlightStrokePx)
}

// pathStrategy is the focus highlighter (WS9-040), the same re-stroke as outlineStrategy but
// wider and translucent by default, so a focused net's path reads like a highlighter pen. The
// web client gives it only to nets (withFocusShape). width is pathStrokePx times the spec's
// stroke_scale (WS9-044).
type pathStrategy struct{ width float64 }

func (pathStrategy) normAlpha(a float32) float64 { return highlightPathAlpha(a) }

func (p pathStrategy) entity(c *svg.Canvas, e *highlightEntity, fr sheetFrame, color string, alpha float64) {
	strokeEntity(c, e, fr, color, alpha, p.width)
}

// hatchStrategy strokes an entity's wires in dashes as wide as PATH, opaque by default, so drawn
// over a coloured path it reads as stripes (agni issue 2425). A dash and a gap are each
// hatchDashFactor widths long. TWINNED with hatchQuads in web/src/highlights.ts.
type hatchStrategy struct{ width float64 }

// hatchDashFactor is a hatch dash's length, and its gap's, in stroke widths.
const hatchDashFactor = 1.5

func (hatchStrategy) normAlpha(a float32) float64 { return highlightAlpha(a) }

func (h hatchStrategy) entity(c *svg.Canvas, e *highlightEntity, fr sheetFrame, color string, alpha float64) {
	dash := math.Round(h.width*hatchDashFactor*100) / 100
	for _, pl := range e.polylines {
		c.El("polyline", svg.A("fill", "none"), svg.A("stroke", color),
			svg.F("stroke-opacity", alpha), svg.F("stroke-width", h.width),
			svg.A("stroke-dasharray", fmt.Sprintf("%g %g", dash, dash)),
			svg.A("points", points(pl.Points, fr.tx, fr.ty)))
	}
}

// strokeScaleOr1 normalizes a spec's stroke_scale: 0/unset or a non-positive value means 1
// (the default width), matching the proto3 "cannot tell unset from 0" convention.
func strokeScaleOr1(s float32) float64 {
	if s <= 0 {
		return 1
	}
	return float64(s)
}

// strokeEntity re-strokes one matched entity at the given width, wires and symbol outlines as
// strokes and pins as a filled dot at the connect point. The outline and path strategies share
// it and differ only in stroke width and default alpha.
func strokeEntity(c *svg.Canvas, e *highlightEntity, fr sheetFrame, color string, alpha, width float64) {
	for _, pl := range e.polylines {
		c.El("polyline", svg.A("fill", "none"), svg.A("stroke", color),
			svg.F("stroke-opacity", alpha), svg.F("stroke-width", width),
			svg.A("points", points(pl.Points, fr.tx, fr.ty)))
	}
	for _, s := range e.shapes {
		writeHighlightShape(c, s, fr, color, alpha, width)
	}
	for _, p := range e.pins {
		c.El("circle", svg.F("cx", fr.tx(p.X)), svg.F("cy", fr.ty(p.Y)),
			svg.F("r", pinRPx*1.6), svg.A("fill", color), svg.F("fill-opacity", alpha))
	}
}

// HighlightSVG resolves highlight specs against one tier-1 sheet and returns a standalone
// transparent SVG overlay with the exact size, viewBox, and world->pixel mapping of SheetSVG
// (both use frameSheet), so it stacks or composites onto the base document. Specs paint in
// order, so a later spec wins where selections overlap. Each spec's shape picks the strategy
// that draws its entities (outline when unset).
func HighlightSVG(g *geom.SchematicGeometry, sheet *geom.SheetGeometry, specs []*geom.HighlightSpec) string {
	syms := indexSymbols(g)
	fr := frameSheet(sheet, syms)
	c := svg.Open(fr.pxW, fr.pxH) // no background rect, the overlay is transparent
	drawHighlights(c, syms, sheet, fr, specs)
	return c.String()
}

// drawHighlights paints the highlight specs onto an already-framed canvas. HighlightSVG returns it
// as a transparent overlay and SheetSVGHighlighted bakes it over the base render, and both use
// frameSheet, so an entity draws on the same pixels either way.
func drawHighlights(c *svg.Canvas, syms map[string]*geom.SymbolDef, sheet *geom.SheetGeometry, fr sheetFrame, specs []*geom.HighlightSpec) {
	for _, spec := range specs {
		m := matcherFor(spec)
		strat := strategyFor(spec.GetShape(), spec.GetStrokeScale())
		color := highlightColor(spec.GetColor())
		alpha := strat.normAlpha(spec.GetAlpha())
		for _, e := range collectEntities(syms, sheet, m) {
			strat.entity(c, e, fr, color, alpha)
		}
	}
}

// HasHighlights reports whether any spec matches at least one entity drawn on this sheet. A caller
// rendering per sheet can then skip a sheet that no finding touches, instead of writing an
// unannotated copy. A review report does this, and annotates only the sheets that show its
// findings. HasHighlights reuses collectEntities, so "would highlight" agrees with what
// SheetSVGHighlighted draws.
func HasHighlights(g *geom.SchematicGeometry, sheet *geom.SheetGeometry, specs []*geom.HighlightSpec) bool {
	return slices.Contains(MatchedSpecs(g, sheet, specs), true)
}

// MatchedSpecs reports, for each spec in order, whether it draws anything on sheet. A spec whose net,
// part or pin the sheet does not draw is false, so a caller can say which of the highlights it was
// asked for it drew (agni issue 1225). It reuses collectEntities, so it agrees with what
// SheetSVGHighlighted draws.
func MatchedSpecs(g *geom.SchematicGeometry, sheet *geom.SheetGeometry, specs []*geom.HighlightSpec) []bool {
	syms := indexSymbols(g)
	out := make([]bool, len(specs))
	for i, spec := range specs {
		out[i] = len(collectEntities(syms, sheet, matcherFor(spec))) > 0
	}
	return out
}

// SheetSVGHighlighted renders one sheet and BAKES the highlight specs into a single SVG document.
// A static render, such as a report image or a shared file, then holds its annotations with no
// separate overlay. SheetSVGHighlighted runs the base render (drawSheetContent) and then
// drawHighlights, the projection the HighlightSheet rpc serves as an overlay. Both share
// frameSheet, so they draw on one canvas. Highlights draw LAST, above the schematic, so the marked
// entity reads through the translucent shapes.
func SheetSVGHighlighted(g *geom.SchematicGeometry, sheet *geom.SheetGeometry, specs []*geom.HighlightSpec, opts ...Option) string {
	style := resolveStyle(opts)
	syms := indexSymbols(g)
	fr := frameSheet(sheet, syms)
	c := svg.Open(fr.pxW, fr.pxH, svg.A("font-family", style.Font))
	c.El("rect", svg.F("x", 0), svg.F("y", 0), svg.F("width", fr.pxW), svg.F("height", fr.pxH), svg.A("fill", style.Page))
	drawSheetContent(c, g, sheet, syms, fr, style)
	drawHighlights(c, syms, sheet, fr, specs)
	return c.String()
}

// strategyFor maps a spec's shape to its strategy; unspecified draws as outline. strokeScale
// tunes the PATH width (WS9-044) and the bounding shapes' stroke (agni issue 1536). Outline
// ignores it.
func strategyFor(shape geom.HighlightShape, strokeScale float32) highlightStrategy {
	switch shape {
	case geom.HighlightShape_HIGHLIGHT_SHAPE_BOUNDING_RECT:
		return boundingRectStrategy{strokeScale: strokeScaleOr1(strokeScale)}
	case geom.HighlightShape_HIGHLIGHT_SHAPE_BOUNDING_CIRCLE:
		return boundingCircleStrategy{strokeScale: strokeScaleOr1(strokeScale)}
	case geom.HighlightShape_HIGHLIGHT_SHAPE_PATH:
		return pathStrategy{width: pathStrokePx * strokeScaleOr1(strokeScale)}
	case geom.HighlightShape_HIGHLIGHT_SHAPE_HATCH:
		return hatchStrategy{width: pathStrokePx * strokeScaleOr1(strokeScale)}
	default:
		return outlineStrategy{}
	}
}

// highlightFillAlpha normalizes a bounding-shape alpha. Unset/out-of-range means 0.3 rather than
// opaque, because an opaque fill would hide the entity the shape frames.
func highlightFillAlpha(a float32) float64 {
	if a <= 0 || a >= 1 {
		return 0.3
	}
	return float64(a)
}

// framedBox is an entity's framing geometry in world coordinates, the raw bbox padded by
// the twinned margin plus the circumscribed framing circle.
type framedBox struct {
	minX, minY, maxX, maxY float64
	cx, cy, r              float64
}

// circle returns the framing circle, centered on the raw bbox with its half-diagonal plus the
// pad as radius, so the circle never clips the entity it frames.
func (b framedBox) circle() (cx, cy, r float64) {
	return b.cx, b.cy, b.r
}

// framedBounds resolves an entity's world geometry to its framing box and circle. The pad
// is 10% of the raw bbox's larger side, and at least minPad and 8 world units. A zero-area
// entity (a single pin) frames by the floor alone, and 8 units of a nanometre sheet draws as
// nothing, so the caller passes minPad scaled to its drawing (agni issue 1374). The formula is TWINNED with
// entityFrame in web/src/highlights.ts, and highlight_test.go and highlights.test.ts assert
// the same numbers on both sides, so change them together. Shapes with a radius (circles, arcs)
// expand each point by it, exact for circles and conservative for arcs. ok is false for an
// entity with no geometry.
func framedBounds(e *highlightEntity, minPad float64) (framedBox, bool) {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	add := func(x, y, r float64) {
		minX = min(minX, x-r)
		minY = min(minY, y-r)
		maxX = max(maxX, x+r)
		maxY = max(maxY, y+r)
	}
	for _, pl := range e.polylines {
		for _, p := range pl.Points {
			add(float64(p.X), float64(p.Y), 0)
		}
	}
	for _, s := range e.shapes {
		for _, p := range s.Points {
			add(float64(p.X), float64(p.Y), float64(s.Radius))
		}
	}
	for _, p := range e.pins {
		add(float64(p.X), float64(p.Y), 0)
	}
	if minX > maxX {
		return framedBox{}, false
	}
	w, h := maxX-minX, maxY-minY
	pad := max(8, minPad, 0.1*max(w, h))
	// Explicit sqrt, not math.Hypot, because mul/add/sqrt are correctly rounded IEEE ops in
	// both Go and JS and JS engines do not guarantee a correctly rounded Math.hypot. The
	// twinned fixtures assert exact equality across backends.
	return framedBox{
		minX: minX - pad, minY: minY - pad, maxX: maxX + pad, maxY: maxY + pad,
		cx: (minX + maxX) / 2, cy: (minY + maxY) / 2, r: math.Sqrt(w/2*(w/2)+h/2*(h/2)) + pad,
	}, true
}

// pointPadPx is the least pad, in pixels, around a framed entity in the SVG, so a picked pin reads
// as a dot a few pixels across rather than a rect with no size (agni issue 1374).
const pointPadPx = 4

// frameFloorFraction and frameStrokeFraction size a part's frame against the drawing it sits on,
// as fractions of the drawing's smaller span. The floor lets a small part, such as a two-pad
// footprint on a dense board, frame at about twice its old width, while a large part keeps its 10%
// pad. The stroke is a few pixels at the fitted zoom (agni issue 1536).
const (
	frameFloorFraction  = 0.015
	frameStrokeFraction = 0.003
)

// frameFloor, frameStroke and frameStrokeAlpha are twinned with the functions of the same names in
// web/src/highlights.ts. highlight_frame_test.go and highlights.test.ts assert the same numbers for
// one fixture, so SVG and WebGL size a frame alike.

// frameFloor is the least world pad around a part on a drawing whose smaller world span is minSpan.
func frameFloor(minSpan float64) float64 {
	return frameFloorFraction * minSpan
}

// frameStroke is a frame's stroke width in world units, scaled by the spec's stroke_scale.
func frameStroke(minSpan, strokeScale float64) float64 {
	return frameStrokeFraction * minSpan * strokeScale
}

// frameStrokeAlpha is a frame stroke's opacity for a normalized fill alpha. The default fill of 0.3
// and anything above it give an opaque stroke, and a fainter fill gives a stroke as faint in
// proportion, so a caller's alpha still sets how loud a frame is.
func frameStrokeAlpha(fill float64) float64 {
	return min(1, fill/0.3)
}

// minSpanWorld is the drawing's smaller side in world units, without the margin.
func (f sheetFrame) minSpanWorld() float64 {
	return max(min(f.pxW, f.pxH)-2*sheetMarginPx, 0) / f.scale
}

// entityFloor is the least world pad for one entity's frame. A part takes the span floor, and
// anything else the pixel floor alone.
func (f sheetFrame) entityFloor(e *highlightEntity) float64 {
	floor := pointPadPx / f.scale
	if e.part {
		floor = max(floor, frameFloor(f.minSpanWorld()))
	}
	return floor
}

// worldToPx maps fractional world coordinates (padded bounds) through the frame's affine
// int64 maps. tx is linear so tx(x) = tx(0) + x*scale, and ty flips Y so
// ty(y) = ty(0) - y*scale.
func worldToPx(fr sheetFrame, x, y float64) (float64, float64) {
	return fr.tx(0) + x*fr.scale, fr.ty(0) - y*fr.scale
}

// drawFrame draws one framed entity as a translucent fill at alpha under a stroke in the same
// color. The fill lets the copper or symbol under it show, and the stroke keeps a small part
// visible on a dense board (agni issue 1536). strokeScale multiplies the stroke width, so the
// Highlight menu's width control sizes it.
func drawFrame(c *svg.Canvas, b framedBox, fr sheetFrame, circle bool, color string, alpha, strokeScale float64) {
	paint := []svg.Attr{
		svg.A("fill", color), svg.F("fill-opacity", alpha),
		svg.A("stroke", color), svg.F("stroke-width", frameStroke(fr.minSpanWorld(), strokeScale)*fr.scale),
	}
	if sa := frameStrokeAlpha(alpha); sa < 1 {
		paint = append(paint, svg.F("stroke-opacity", sa))
	}
	if circle {
		cx, cy, r := b.circle()
		px, py := worldToPx(fr, cx, cy)
		c.El("circle", append([]svg.Attr{svg.F("cx", px), svg.F("cy", py), svg.F("r", r*fr.scale)}, paint...)...)
		return
	}
	x, y := worldToPx(fr, b.minX, b.maxY) // world top-left is the px top-left (Y flips)
	c.El("rect", append([]svg.Attr{svg.F("x", x), svg.F("y", y),
		svg.F("width", (b.maxX-b.minX)*fr.scale), svg.F("height", (b.maxY-b.minY)*fr.scale)}, paint...)...)
}

// boundingRectStrategy frames each matched entity with one rect over its padded bbox, for dense
// entities where a re-stroke reads poorly.
type boundingRectStrategy struct{ strokeScale float64 }

func (boundingRectStrategy) normAlpha(a float32) float64 { return highlightFillAlpha(a) }

func (s boundingRectStrategy) entity(c *svg.Canvas, e *highlightEntity, fr sheetFrame, color string, alpha float64) {
	if b, ok := framedBounds(e, fr.entityFloor(e)); ok {
		drawFrame(c, b, fr, false, color, alpha, s.strokeScale)
	}
}

// boundingCircleStrategy frames each matched entity with one circle circumscribing its bbox.
type boundingCircleStrategy struct{ strokeScale float64 }

func (boundingCircleStrategy) normAlpha(a float32) float64 { return highlightFillAlpha(a) }

func (s boundingCircleStrategy) entity(c *svg.Canvas, e *highlightEntity, fr sheetFrame, color string, alpha float64) {
	if b, ok := framedBounds(e, fr.entityFloor(e)); ok {
		drawFrame(c, b, fr, true, color, alpha, s.strokeScale)
	}
}

// writeHighlightShape re-strokes one placed shape in the highlight style, outline only (a DOT
// fills) so the element underneath remains readable, at the given width in the spec color/alpha.
func writeHighlightShape(c *svg.Canvas, s *geom.Shape, fr sheetFrame, color string, alpha, width float64) {
	stroke := []svg.Attr{
		svg.A("fill", "none"), svg.A("stroke", color),
		svg.F("stroke-opacity", alpha), svg.F("stroke-width", width),
	}
	switch s.Kind {
	case geom.Shape_KIND_RECT:
		if len(s.Points) < 2 {
			return
		}
		x0, y0 := fr.tx(s.Points[0].X), fr.ty(s.Points[0].Y)
		x1, y1 := fr.tx(s.Points[1].X), fr.ty(s.Points[1].Y)
		c.El("rect", append(stroke,
			svg.F("x", min(x0, x1)), svg.F("y", min(y0, y1)),
			svg.F("width", abs(x1-x0)), svg.F("height", abs(y1-y0)))...)
	case geom.Shape_KIND_CIRCLE:
		if len(s.Points) < 1 {
			return
		}
		c.El("circle", append(stroke,
			svg.F("cx", fr.tx(s.Points[0].X)), svg.F("cy", fr.ty(s.Points[0].Y)),
			svg.F("r", float64(s.Radius)*fr.scale))...)
	case geom.Shape_KIND_DOT:
		if len(s.Points) < 1 {
			return
		}
		c.El("circle", svg.F("cx", fr.tx(s.Points[0].X)), svg.F("cy", fr.ty(s.Points[0].Y)),
			svg.F("r", width*2), svg.A("fill", color), svg.F("fill-opacity", alpha))
	case geom.Shape_KIND_POLYLINE, geom.Shape_KIND_ARC:
		if len(s.Points) == 0 {
			return
		}
		c.El("polyline", append(stroke, svg.A("points", points(s.Points, fr.tx, fr.ty)))...)
	}
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
