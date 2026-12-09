package kicad

import (
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/panyam/agni/core/num"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
	"github.com/panyam/agni/internal/refdes"
)

// ReadBoardGeometry parses a KiCad .kicad_pcb board into the board-geometry sidecar
// (geom.BoardGeometry). The sidecar holds the physical layout that the netlist reader (Read)
// drops. That layout is the layer table, the Edge.Cuts outline, per-footprint placement and
// pads, routed copper grouped by net, and zone outlines. It is joined to the netlist IR by ref_des
// (placements) and net name (copper); pad numbers match ir.Connection.pin_ref.
//
// Fidelity: lossy-bounded (render/DRC subset, CONSTRAINTS C6). Silkscreen/legend text and
// silk/fab body graphics (the footprint ref-des and value, free gr_text, and the fp_*/gr_*
// outlines) ARE carried (WS7); zone fill polygons, teardrops, and 3D references are not. An arc
// track is kept as an arc, with the file's own mid point (agni 1358). A pad's (drill oval w h) is
// a slot, its width in drill and its length and angle in drill_slot (agni 2068). A KiCad 9 pad with a
// (padstack) block gets a padstack entry with its shape on each copper layer (agni 1407). A pad's or
// padstack layer's (chamfer_ratio) and (chamfer) are its chamfer (agni 2095), and its
// (roundrect_rratio) is its round_ratio (agni 2105). The
// stackup in (setup (stackup ...)) is carried, one row per ply, with the board thickness from
// (general (thickness ...)) (agni 1592). Outline
// and silk arcs are approximated as polylines. Coordinates are emitted in nanometers (unit_nm=1),
// Y-flipped to the geom contract's Y-up frame. A footprint's angle is kept verbatim. KiCad writes a
// pad's angle on the board, and the contract keeps it in the footprint's frame, so the reader
// subtracts the footprint's (geomath.PadLocalAngle). The caller owns file I/O (C1).
func ReadBoardGeometry(r io.Reader, sourceFile string) (*geom.BoardGeometry, error) {
	root, unopened, err := parseBoard(r)
	if err != nil {
		return nil, err
	}
	g, err := boardFromRoot(root, sourceFile)
	if err == nil && unopened > 0 {
		g.ReadNotes = append(g.ReadNotes, &geom.ReadNote{
			File: sourceFile, Field: "teardrops", Value: fmt.Sprint(unopened),
			Reason: "settings written without their '(', as KiCad 9.0 writes filter_ratio, read as KiCad reads them",
		})
	}
	return g, err
}

func boardFromRoot(root *node, sourceFile string) (*geom.BoardGeometry, error) {
	if root.Head() != "kicad_pcb" {
		return nil, fmt.Errorf("kicad: not a .kicad_pcb file (root is %q)", root.Head())
	}
	return extractBoardGeometry(root, sourceFile), nil
}

func extractBoardGeometry(root *node, src string) *geom.BoardGeometry {
	g := &geom.BoardGeometry{UnitNm: 1, Prov: &geom.Provenance{SourceFile: src}}
	if tb := root.Child("title_block"); tb != nil {
		g.DesignRef = atomOf(tb.Child("title").Arg(1))
	}

	// The layer table also serves as the number->name map that copper items resolve through.
	layerName := map[string]string{}
	tableNames := map[string]bool{}
	if lt := root.Child("layers"); lt != nil {
		for _, l := range lt.Kids[1:] { // Kids[0] is the "layers" head atom
			name := atomOf(l.Arg(1))
			g.Layers = append(g.Layers, &geom.BoardLayer{
				Number: num.Int32(atoi(l.Head())),
				Name:   name,
				Kind:   atomOf(l.Arg(2)),
			})
			layerName[l.Head()] = name
			tableNames[name] = true
		}
	}
	g.Stackup = boardStackup(root, tableNames)

	// Nets referenced by copper items carry a number; the top-level net table maps it to
	// the name that the IR keys on. (The netlist reader skips this table because pads carry
	// their names, but segments and vias reference by number only.)
	netName := map[string]string{}
	for _, n := range root.Children("net") {
		netName[atomOf(n.Arg(1))] = atomOf(n.Arg(2))
	}

	g.Outline = boardOutline(root)
	stacks := newPadstacks(g)
	boardMargins := marginsOf(root.Child("setup"), "pad_to_mask_clearance", "pad_to_paste_clearance", "pad_to_paste_clearance_ratio", false)
	for _, fp := range root.Children("footprint") {
		if p := boardPlacement(fp, src, stacks, boardMargins); p != nil {
			g.Placements = append(g.Placements, p)
		}
	}
	g.Nets = netCopper(root, netName, boardTenting(root.Child("setup")), boardMargins.mask)
	for _, z := range root.Children("zone") {
		g.Zones = append(g.Zones, zoneOutlines(z, netName)...)
	}
	g.Texts = boardTexts(root)
	g.Graphics = boardGraphics(root)
	return g
}

// graphicHeads are the KiCad graphic element base names, shared by the footprint (fp_*) and
// free (gr_*) forms.
var graphicHeads = []string{"line", "arc", "circle", "poly", "rect"}

// boardGraphics collects the board's non-copper artwork: each footprint's silkscreen and fab
// body graphics (fp_line/arc/circle/poly/rect, composed footprint-local -> board coordinates
// so they sit on the part) and free gr_* graphics that are NOT the board edge. The board
// edge (Edge.Cuts) is boardOutline's job and is excluded here; copper and zone fills are
// their own artifacts. Layer is kept verbatim so the renderer classifies silk vs fab.
func boardGraphics(root *node) []*geom.BoardGraphic {
	var out []*geom.BoardGraphic
	for _, fp := range root.Children("footprint") {
		// A footprint with no designator, such as a logo whose reference is REF**, is no part, but
		// KiCad still draws its artwork. Its graphics go out owned by no part.
		ref := partRef(fp)
		origin := pcbPoint(fp.Child("at"))
		back := atomOf(fp.Child("layer").Arg(1)) == "B.Cu"
		rot := placementAngle(fp.Child("at"), back)
		place := func(p *geom.Point) *geom.Point {
			return geomath.ComposePlacement(origin, rot, back, footprintLocal(p, back))
		}
		for _, base := range graphicHeads {
			for _, n := range fp.Children("fp_" + base) {
				if !footprintLayerDrawn(atomOf(n.Child("layer").Arg(1))) {
					continue
				}
				if gr := boardGraphicOf(n, base, place, ref); gr != nil {
					out = append(out, gr)
				}
			}
		}
	}
	identity := func(p *geom.Point) *geom.Point { return p }
	for _, base := range graphicHeads {
		for _, n := range root.Children("gr_" + base) {
			if atomOf(n.Child("layer").Arg(1)) == "Edge.Cuts" {
				continue // the board edge is BoardOutline, not a graphic
			}
			if gr := boardGraphicOf(n, base, identity, ""); gr != nil {
				out = append(out, gr)
			}
		}
	}
	return out
}

// footprintLayerDrawn reports whether a footprint's graphic on layer belongs in the board drawing.
// The drawing keeps the silkscreen, fab and courtyard outlines that place a part. It leaves out a
// footprint library's own artwork on the user layers (User.1 to User.9, Dwgs.User, Cmts.User,
// Eco1/Eco2.User). One vendor library draws hundreds of lines per passive there. They are 322,600
// of the Jetson seed's 326,626 footprint lines and about 56 of its board file's 85 MB (agni issue
// 946).
func footprintLayerDrawn(layer string) bool {
	switch layer {
	case "F.SilkS", "B.SilkS", "F.Fab", "B.Fab", "F.CrtYd", "B.CrtYd":
		return true
	}
	return false
}

// boardGraphicOf builds one BoardGraphic from a KiCad graphic node. place maps a Y-flipped
// source point into board coordinates. It composes the footprint transform for fp_* graphics,
// and is the identity for free gr_* graphics (already absolute). Returns nil if the node lacks
// the geometry its kind needs.
func boardGraphicOf(n *node, base string, place func(*geom.Point) *geom.Point, ref string) *geom.BoardGraphic {
	shape := graphicShape(n, base, place)
	if shape == nil {
		return nil
	}
	return &geom.BoardGraphic{
		Shape:  shape,
		Layer:  atomOf(n.Child("layer").Arg(1)),
		RefDes: ref,
		Width:  graphicWidth(n),
	}
}

// graphicShape converts a KiCad graphic node into a geom.Shape, mapping each source point
// through place. Arcs are approximated as polylines by the shared arcPolyline (the same C6
// bound that the board outline uses), and circles keep center+radius (radius is rotation- and
// mirror-invariant, so it is measured in the source frame). Returns nil for a malformed node.
func graphicShape(n *node, base string, place func(*geom.Point) *geom.Point) *geom.Shape {
	switch base {
	case "line":
		s, e := n.Child("start"), n.Child("end")
		if s == nil || e == nil {
			return nil
		}
		return &geom.Shape{Kind: geom.Shape_KIND_POLYLINE, Points: []*geom.Point{place(pcbPoint(s)), place(pcbPoint(e))}}
	case "rect":
		s, e := n.Child("start"), n.Child("end")
		if s == nil || e == nil {
			return nil
		}
		return &geom.Shape{Kind: geom.Shape_KIND_RECT, Points: []*geom.Point{place(pcbPoint(s)), place(pcbPoint(e))}, Fill: graphicFill(n)}
	case "circle":
		c, e := n.Child("center"), n.Child("end")
		if c == nil || e == nil {
			return nil
		}
		cp, ep := pcbPoint(c), pcbPoint(e)
		r := int64(math.Round(math.Hypot(float64(ep.X-cp.X), float64(ep.Y-cp.Y))))
		return &geom.Shape{Kind: geom.Shape_KIND_CIRCLE, Points: []*geom.Point{place(cp)}, Radius: r, Fill: graphicFill(n)}
	case "arc":
		s, m, e := n.Child("start"), n.Child("mid"), n.Child("end")
		if s == nil || m == nil || e == nil {
			return nil
		}
		pl := arcPolyline(pcbPoint(s), pcbPoint(m), pcbPoint(e))
		pts := make([]*geom.Point, len(pl.Points))
		for i, p := range pl.Points {
			pts[i] = place(p)
		}
		return &geom.Shape{Kind: geom.Shape_KIND_POLYLINE, Points: pts}
	case "poly":
		pts := n.Child("pts")
		if pts == nil {
			return nil
		}
		var pp []*geom.Point
		for _, xy := range pts.Children("xy") {
			pp = append(pp, place(pcbPoint(xy)))
		}
		if len(pp) == 0 {
			return nil
		}
		fill := graphicFill(n)
		// KiCad always closes a poly. A filled one draws as a polygon, which closes itself, so only an
		// unfilled one repeats its first point to keep its last edge (agni issue 2213).
		if last := pp[len(pp)-1]; fill == geom.Shape_FILL_UNSPECIFIED && len(pp) > 2 && (last.X != pp[0].X || last.Y != pp[0].Y) {
			pp = append(pp, &geom.Point{X: pp[0].X, Y: pp[0].Y})
		}
		return &geom.Shape{Kind: geom.Shape_KIND_POLYLINE, Points: pp, Fill: fill}
	}
	return nil
}

// graphicFill maps a KiCad (fill ...) node to the shape fill. A filled body fills with the
// silk/outline color (FILL_OUTLINE, since silk is a single color), otherwise outline only.
func graphicFill(n *node) geom.Shape_Fill {
	f := n.Child("fill")
	if f == nil {
		return geom.Shape_FILL_UNSPECIFIED
	}
	switch atomOf(f.Arg(1)) {
	case "yes", "solid":
		return geom.Shape_FILL_OUTLINE
	}
	return geom.Shape_FILL_UNSPECIFIED
}

// graphicWidth reads a graphic's stroke width (source units), across the (stroke (width W))
// form (v7+) and the older bare (width W) child; 0 when absent.
func graphicWidth(n *node) int64 {
	if s := n.Child("stroke"); s != nil {
		if w := s.Child("width"); w != nil {
			return mmToNm(atomOf(w.Arg(1)))
		}
	}
	if w := n.Child("width"); w != nil {
		return mmToNm(atomOf(w.Arg(1)))
	}
	return 0
}

// boardTexts collects the board's placed text: each footprint's ref-des and value, its user
// text, and free graphic text (gr_text, including the title block, authored absolute). Footprint
// text is composed from footprint-local to board coordinates so it pins to the pads. Hidden source
// text is dropped. A footprint that is no part, such as a logo, gives no designator or value, and
// its user text belongs to no part. Silk and fab graphics are boardGraphics' job.
func boardTexts(root *node) []*geom.BoardText {
	var out []*geom.BoardText
	for _, fp := range root.Children("footprint") {
		ref := partRef(fp)
		fpAt := fp.Child("at")
		back := atomOf(fp.Child("layer").Arg(1)) == "B.Cu"
		for _, u := range fp.Children("fp_text") {
			if atomOf(u.Arg(1)) != "user" || !footprintLayerDrawn(atomOf(u.Child("layer").Arg(1))) {
				continue
			}
			if t := footprintText(u, userText(fp, atomOf(u.Arg(2))), "user", ref, fpAt, back); t != nil {
				out = append(out, t)
			}
		}
		if ref == "" {
			continue
		}
		for _, p := range fp.Children("property") {
			var kind string
			switch atomOf(p.Arg(1)) {
			case "Reference":
				kind = "reference"
			case "Value":
				kind = "value"
			default:
				continue
			}
			if t := footprintText(p, atomOf(p.Arg(2)), kind, ref, fpAt, back); t != nil {
				out = append(out, t)
			}
		}
	}
	for _, g := range root.Children("gr_text") {
		if t := freeText(g); t != nil {
			out = append(out, t)
		}
	}
	return out
}

// partRef is a footprint's designator, or "" for a footprint that is no part: one with no
// Reference, or a placeholder such as REF** that a logo or a panel tab keeps.
func partRef(fp *node) string {
	ref := propValue(fp, "Reference")
	if refdes.IsPlaceholder(ref) {
		return ""
	}
	return ref
}

// userText fills the two text variables a footprint's user text most often names, ${REFERENCE}
// and ${VALUE}, from the footprint's own fields, as KiCad draws them. A fab-layer ${REFERENCE}
// is how most libraries put the designator inside a part's outline. Other variables stay as
// written.
func userText(fp *node, text string) string {
	return strings.NewReplacer("${REFERENCE}", propValue(fp, "Reference"), "${VALUE}", propValue(fp, "Value")).Replace(text)
}

// footprintText composes one footprint-owned text (a Reference or Value property) into a
// board-frame BoardText. Its position is the footprint-local offset rotated by the footprint
// orientation and mirrored on the back via geomath.ComposePlacement, the SAME composer that
// padWorld uses, so text ends up on its part. Glyph rotation is the angle in the text's (at).
// KiCad saves that angle as drawn rather than relative to its footprint, so the footprint's own
// angle does not enter it (agni issue 1272). Returns nil for empty or hidden text, or a text with
// no local (at).
func footprintText(n *node, text, kind, ref string, fpAt *node, back bool) *geom.BoardText {
	local := n.Child("at")
	if text == "" || local == nil || isHidden(n) {
		return nil
	}
	height, justify, mirror := effectsOf(n)
	font, pen := strokeOf(n)
	if height == 0 {
		height = fieldDefaultHeight
	}
	angle := rotOf(local)
	if !isUnlocked(n, local) {
		angle = keepUpright(angle)
	}
	return &geom.BoardText{
		Text:        text,
		At:          geomath.ComposePlacement(pcbPoint(fpAt), placementAngle(fpAt, back), back, footprintLocal(pcbPoint(local), back)),
		RotationDeg: angle,
		Height:      height,
		Layer:       fieldLayer(atomOf(n.Child("layer").Arg(1)), kind),
		Mirror:      mirror,
		Justify:     justify,
		Font:        font,
		Thickness:   pen,
		RefDes:      ref,
		Kind:        kind,
	}
}

// freeText converts a top-level gr_text (authored in absolute board coordinates) into a
// BoardText. KiCad's angle is counter-clockwise as drawn, and flipping Y keeps the picture, so the
// reader keeps the angle unchanged, as placementAngle does for a footprint. Returns nil for empty
// or hidden text.
func freeText(n *node) *geom.BoardText {
	text := atomOf(n.Arg(1))
	if text == "" || isHidden(n) {
		return nil
	}
	at := n.Child("at")
	height, justify, mirror := effectsOf(n)
	font, pen := strokeOf(n)
	return &geom.BoardText{
		Text:        text,
		At:          pcbPoint(at),
		RotationDeg: rotOf(at),
		Height:      height,
		Layer:       atomOf(n.Child("layer").Arg(1)),
		Mirror:      mirror,
		Justify:     justify,
		Font:        font,
		Thickness:   pen,
		Kind:        "gr",
	}
}

// effectsOf reads a text node's (effects (font (size w h)) (justify ...)) into glyph height
// (nanometers, from the font's y size), horizontal justify ("left"/"right"/"" center), and
// whether the justify marks the text mirrored (back-side legend).
func effectsOf(n *node) (height int64, justify string, mirror bool) {
	eff := n.Child("effects")
	if eff == nil {
		return 0, "", false
	}
	if f := eff.Child("font"); f != nil {
		if sz := f.Child("size"); sz != nil {
			height = mmToNm(atomOf(sz.Arg(2)))
		}
	}
	if j := eff.Child("justify"); j != nil {
		for i := 1; j.Arg(i) != nil; i++ {
			switch a := atomOf(j.Arg(i)); a {
			case "mirror":
				mirror = true
			case "left", "right":
				justify = a
			}
		}
	}
	return height, justify, mirror
}

// strokeOf names the font a text draws in and its pen width. KiCad draws in its own stroke font
// unless the effects name a TrueType face, and only the stroke font has a pen.
func strokeOf(n *node) (font string, pen int64) {
	f := n.Child("effects").Child("font")
	if f.Child("face") != nil {
		return "", 0
	}
	if th := f.Child("thickness"); th != nil {
		pen = mmToNm(atomOf(th.Arg(1)))
	}
	return "kicad_stroke", pen
}

// fieldDefaultHeight is the glyph height KiCad draws a footprint field at when its effects give no
// size, 1.27 mm. kicad-cli 10.0.6 draws the fixture's default fields that tall (agni issue 1366).
const fieldDefaultHeight = 1_270_000

// fieldLayer is the layer KiCad draws a footprint field on when the field names none. A Reference
// goes on the front silkscreen and a Value on the front fab layer, even on a back footprint, as
// kicad-cli draws the fixture's J1 (agni issue 1366). A field that names its layer keeps it.
func fieldLayer(layer, kind string) string {
	if layer != "" {
		return layer
	}
	switch kind {
	case "reference":
		return "F.SilkS"
	case "value":
		return "F.Fab"
	}
	return ""
}

// keepUpright folds a footprint text's glyph angle into (-90, 90] by half turns, so text on
// a rotated (e.g. 180°) footprint never renders upside down, matching KiCad's default
// keep_upright behavior for silkscreen fields. Unlocked text and free gr_text are exempt and keep
// their authored angle, since a mirrored back-side title is intentional.
func keepUpright(deg float64) float64 {
	for deg > 90 {
		deg -= 180
	}
	for deg <= -90 {
		deg += 180
	}
	return deg
}

// isHidden reports whether a text node is marked hidden, by KiCad's (hide yes) child (v7+)
// or the bare (hide) form, so dropped text never renders.
func isHidden(n *node) bool {
	return hideFlag(n) || hideFlag(n.Child("effects"))
}

// isUnlocked reports whether a footprint text opts out of keepUpright, by the (unlocked yes) child
// of KiCad 8 and later or the older bare word in its (at x y angle unlocked).
func isUnlocked(n, at *node) bool {
	if u := n.Child("unlocked"); u != nil {
		return u.Arg(1) == nil || atomOf(u.Arg(1)) == "yes"
	}
	return atomOf(at.Arg(4)) == "unlocked"
}

// pcbPoint reads an (xy ...) / (at ...) / (start ...) style node's x,y into the Y-up
// nanometer frame.
func pcbPoint(n *node) *geom.Point {
	return &geom.Point{X: mmToNm(atomOf(n.Arg(1))), Y: -mmToNm(atomOf(n.Arg(2)))}
}

// drillOf reads a pad's (drill d) or slotted (drill oval w h) hole. A slot's diameter is its narrow
// width, the size of the bit that cuts it, and its DrillSlot holds the long side (agni 2068). w runs
// along the pad's own x and h along its y, so a slot taller than it is wide turns 90 degrees in the
// pad's frame. The reader once read the slotted form's "oval" keyword as the size, so every slot
// came through undrilled.
func drillOf(dr *node) (int64, *geom.DrillSlot) {
	if atomOf(dr.Arg(1)) != "oval" {
		return mmToNm(atomOf(dr.Arg(1))), nil
	}
	w, h := mmToNm(atomOf(dr.Arg(2))), mmToNm(atomOf(dr.Arg(3)))
	switch {
	case h > w:
		return w, &geom.DrillSlot{Length: h, RotationDeg: 90}
	case h > 0 && h < w:
		return h, &geom.DrillSlot{Length: w}
	}
	return w, nil
}

// placementAngle is a footprint's angle in the contract's frame. KiCad's angle is counter-clockwise
// as the board is drawn, and flipping Y to reach the canonical Y-up frame keeps the picture, so a
// front footprint's angle is unchanged. A back footprint is the contract's mirror after
// rotation, and mirroring turns an angle round, so its angle is negated. Until agni issue 1261 every
// angle was negated, which put pad 1 of a front part at 90 or 270 degrees where pad 2 is; KiCad's own
// position and ODB++ exports are the evidence (TestODBReadsAsItsKiCadSource).
func placementAngle(at *node, back bool) float64 {
	if back {
		return -rotOf(at)
	}
	return rotOf(at)
}

// footprintLocal turns a point that KiCad stores inside a footprint into the contract's footprint-local
// offset. KiCad stores a flipped footprint's items already mirrored, where the contract wants the
// footprint's own unflipped frame and mirrors it once, at composition, so a back footprint's x is
// negated here. A pad then reads the same offset whichever side its part is on.
func footprintLocal(p *geom.Point, back bool) *geom.Point {
	if back && p != nil {
		return &geom.Point{X: -p.X, Y: p.Y}
	}
	return p
}

// rotOf reads the optional third argument of an (at x y rot) node, verbatim degrees.
func rotOf(n *node) float64 {
	if n == nil || n.Arg(3) == nil {
		return 0
	}
	f, _ := strconv.ParseFloat(atomOf(n.Arg(3)), 64)
	return f
}

func atoi(s string) int {
	v, _ := strconv.Atoi(s)
	return v
}

// boardOutline collects the Edge.Cuts graphics: gr_line as a two-point path, gr_rect as
// its four edges (one closed path), gr_arc approximated by arcPolyline. Paths are kept as
// authored; stitching them into a closed polygon is the consumer's job.
func boardOutline(root *node) *geom.BoardOutline {
	out := &geom.BoardOutline{}
	onEdge := func(n *node) bool { return atomOf(n.Child("layer").Arg(1)) == "Edge.Cuts" }
	for _, l := range root.Children("gr_line") {
		if onEdge(l) {
			out.Paths = append(out.Paths, &geom.Polyline{Points: []*geom.Point{
				pcbPoint(l.Child("start")), pcbPoint(l.Child("end")),
			}})
		}
	}
	for _, r := range root.Children("gr_rect") {
		if onEdge(r) {
			a, b := pcbPoint(r.Child("start")), pcbPoint(r.Child("end"))
			out.Paths = append(out.Paths, &geom.Polyline{Points: []*geom.Point{
				a, {X: b.X, Y: a.Y}, b, {X: a.X, Y: b.Y}, a,
			}})
		}
	}
	for _, a := range root.Children("gr_arc") {
		if onEdge(a) {
			out.Paths = append(out.Paths, arcPolyline(
				pcbPoint(a.Child("start")), pcbPoint(a.Child("mid")), pcbPoint(a.Child("end"))))
		}
	}
	if len(out.Paths) == 0 {
		return nil
	}
	return out
}

// arcPolyline approximates the circular arc through three points with a fixed-step
// polyline (16 segments). A degenerate (collinear) triple falls back to the chord.
func arcPolyline(s, m, e *geom.Point) *geom.Polyline {
	cx, cy, ok := circumcenter(float64(s.X), float64(s.Y), float64(m.X), float64(m.Y), float64(e.X), float64(e.Y))
	if !ok {
		return &geom.Polyline{Points: []*geom.Point{s, m, e}}
	}
	a0 := math.Atan2(float64(s.Y)-cy, float64(s.X)-cx)
	a1 := math.Atan2(float64(m.Y)-cy, float64(m.X)-cx)
	a2 := math.Atan2(float64(e.Y)-cy, float64(e.X)-cx)
	// To sweep from a0 to a2 through a1, normalize both deltas into the same direction,
	// and go CW if the midpoint is not inside the CCW sweep.
	ccw := func(from, to float64) float64 {
		d := to - from
		for d < 0 {
			d += 2 * math.Pi
		}
		return d
	}
	sweep := ccw(a0, a2)
	if ccw(a0, a1) > sweep {
		sweep -= 2 * math.Pi // midpoint outside the CCW span, so sweep clockwise instead
	}
	r := math.Hypot(float64(s.X)-cx, float64(s.Y)-cy)
	const steps = 16
	pl := &geom.Polyline{}
	for i := 0; i <= steps; i++ {
		a := a0 + sweep*float64(i)/steps
		pl.Points = append(pl.Points, &geom.Point{
			X: int64(math.Round(cx + r*math.Cos(a))),
			Y: int64(math.Round(cy + r*math.Sin(a))),
		})
	}
	return pl
}

// circumcenter returns the center of the circle through three points, ok=false when
// they are (near-)collinear.
func circumcenter(ax, ay, bx, by, cx, cy float64) (x, y float64, ok bool) {
	d := 2 * (ax*(by-cy) + bx*(cy-ay) + cx*(ay-by))
	if math.Abs(d) < 1e-9 {
		return 0, 0, false
	}
	a2, b2, c2 := ax*ax+ay*ay, bx*bx+by*by, cx*cx+cy*cy
	x = (a2*(by-cy) + b2*(cy-ay) + c2*(ay-by)) / d
	y = (a2*(cx-bx) + b2*(ax-cx) + c2*(bx-ax)) / d
	return x, y, true
}

// boardPlacement extracts one footprint's placement and pads; a footprint with no Reference
// (a graphic) yields nil, mirroring the netlist reader's skip so the two artifacts agree
// on which components exist.
func boardPlacement(fp *node, src string, stacks *padstacks, board padMargins) *geom.ComponentPlacement {
	ref := propValue(fp, "Reference")
	if ref == "" || refdes.IsPlaceholder(ref) {
		return nil
	}
	at := fp.Child("at")
	layer := atomOf(fp.Child("layer").Arg(1))
	// See placementAngle and footprintLocal for how KiCad's frame maps onto the contract's.
	back := layer == "B.Cu"
	p := &geom.ComponentPlacement{
		RefDes:      ref,
		At:          pcbPoint(at),
		RotationDeg: placementAngle(at, back),
		Layer:       layer,
		Mirror:      back,
		Prov:        &geom.Provenance{SourceFile: src, SourceId: uuidOf(fp)},
	}
	// A footprint's margins stand in for its pads' own, and the board's for its footprint's. KiCad
	// writes a footprint's paste ratio as solder_paste_ratio in some versions.
	own := marginsOf(fp, "solder_mask_margin", "solder_paste_margin", "solder_paste_margin_ratio", true)
	own = own.or(marginsOf(fp, "", "", "solder_paste_ratio", true))
	footprint := own.or(board)
	for _, pad := range fp.Children("pad") {
		pat := pad.Child("at")
		g := &geom.Pad{
			Number:      atomOf(pad.Arg(1)),
			At:          footprintLocal(pcbPoint(pat), back),
			RotationDeg: geomath.PadLocalAngle(p, rotOf(pat)), // KiCad writes a pad's board angle
			Shape:       atomOf(pad.Arg(3)),
		}
		if sz := pad.Child("size"); sz != nil {
			g.Size = &geom.Point{X: mmToNm(atomOf(sz.Arg(1))), Y: mmToNm(atomOf(sz.Arg(2)))}
		}
		if dr := pad.Child("drill"); dr != nil {
			g.Drill, g.DrillSlot = drillOf(dr)
		}
		g.Chamfer = chamferOf(pad, back)
		g.RoundRatio = roundRatioOf(pad)
		if ls := pad.Child("layers"); ls != nil {
			for i := 1; ls.Arg(i) != nil; i++ {
				g.Layers = append(g.Layers, atomOf(ls.Arg(i)))
			}
		}
		// A pad that lists only non-copper layers is a paste or mask window, not a land, and a
		// placement holds only its copper pads. Glasgow's U1 has four (agni issue 133). The window
		// goes in openings at its own size, since KiCad applies no margin to a pad with no copper
		// (agni issue 2226). A pad that lists no layers stays, as before.
		if len(g.Layers) > 0 && !onCopper(g.Layers) {
			if onLayerKind(g.Layers, ".Mask") || onLayerKind(g.Layers, ".Paste") {
				p.Openings = append(p.Openings, g)
			}
			continue
		}
		marginsOf(pad, "solder_mask_margin", "solder_paste_margin", "solder_paste_margin_ratio", true).or(footprint).apply(g)
		if nr := pad.Child("net"); nr != nil {
			g.Net = atomOf(nr.Arg(len(nr.Kids) - 1)) // name is the last argument in both forms
		}
		if ps := pad.Child("padstack"); ps != nil && stacks != nil {
			g.Padstack = stacks.entry(g, ps, back)
		}
		p.Pads = append(p.Pads, g)
	}
	return p
}

// chamferOf reads a pad's or padstack layer's (chamfer_ratio r) and (chamfer corners...), or nil
// when it cuts no corner (agni 2095). KiCad names the corners in the pad's frame as the board shows
// it, so a back footprint's corners swap left and right. The reader un-mirrors that footprint and the
// contract's placement mirrors it again.
func chamferOf(n *node, back bool) *geom.Chamfer {
	c := n.Child("chamfer")
	if c == nil {
		return nil
	}
	set := map[string]bool{}
	for i := 1; c.Arg(i) != nil; i++ {
		set[atomOf(c.Arg(i))] = true
	}
	ch := &geom.Chamfer{Corners: geomath.SortChamferCorners(set)}
	if r := n.Child("chamfer_ratio"); r != nil {
		ch.Ratio, _ = strconv.ParseFloat(atomOf(r.Arg(1)), 64)
	}
	if len(ch.Corners) == 0 || ch.Ratio <= 0 {
		return nil
	}
	if back {
		return geomath.MirrorChamfer(ch)
	}
	return ch
}

// roundRatioOf reads a pad's or padstack layer's (roundrect_rratio r), or nil when it states none
// (agni 2105). A ratio of 0 is kept, since it draws square corners where nil draws the default.
func roundRatioOf(n *node) *float64 {
	r := n.Child("roundrect_rratio")
	if r == nil {
		return nil
	}
	v, err := strconv.ParseFloat(atomOf(r.Arg(1)), 64)
	if err != nil {
		return nil
	}
	return &v
}

// padMargins is how far a pad's solder mask and paste openings reach past its land, as one level of
// KiCad's file sets them: a pad, its footprint, or the board's setup (agni issue 2226). Each has* says
// the level wrote that value, so a level that left it out takes the next one's.
type padMargins struct {
	mask, paste                 int64
	ratio                       float64
	hasMask, hasPaste, hasRatio bool
}

// marginsOf reads one level's margins from the named children of n. An empty name reads nothing.
// zeroInherits makes a value of 0 count as unset, as KiCad reads a pad's or a footprint's: a pad that
// writes (solder_paste_margin_ratio 0) still takes its board's ratio in KiCad's plot. The board's own
// 0 is a value.
func marginsOf(n *node, maskKey, pasteKey, ratioKey string, zeroInherits bool) padMargins {
	var m padMargins
	if n == nil {
		return m
	}
	if c := n.Child(maskKey); maskKey != "" && c != nil {
		m.mask = mmToNm(atomOf(c.Arg(1)))
		m.hasMask = m.mask != 0 || !zeroInherits
	}
	if c := n.Child(pasteKey); pasteKey != "" && c != nil {
		m.paste = mmToNm(atomOf(c.Arg(1)))
		m.hasPaste = m.paste != 0 || !zeroInherits
	}
	if c := n.Child(ratioKey); ratioKey != "" && c != nil {
		if v, err := strconv.ParseFloat(atomOf(c.Arg(1)), 64); err == nil {
			m.ratio, m.hasRatio = v, v != 0 || !zeroInherits
		}
	}
	return m
}

// or fills each value m left unset from base.
func (m padMargins) or(base padMargins) padMargins {
	if !m.hasMask {
		m.mask, m.hasMask = base.mask, base.hasMask
	}
	if !m.hasPaste {
		m.paste, m.hasPaste = base.paste, base.hasPaste
	}
	if !m.hasRatio {
		m.ratio, m.hasRatio = base.ratio, base.hasRatio
	}
	return m
}

// apply sets a copper pad's resolved margins on the layers it opens. The paste ratio adds a
// fraction of the pad's size on each axis, as KiCad's PAD::GetSolderPasteMargin does. A margin of 0
// stays unset.
func (m padMargins) apply(g *geom.Pad) {
	if onLayerKind(g.GetLayers(), ".Mask") && m.mask != 0 {
		g.MaskMargin = &m.mask
	}
	if onLayerKind(g.GetLayers(), ".Paste") {
		x := m.paste + int64(math.Round(float64(g.GetSize().GetX())*m.ratio))
		y := m.paste + int64(math.Round(float64(g.GetSize().GetY())*m.ratio))
		if x != 0 || y != 0 {
			g.PasteMargin = &geom.Point{X: x, Y: y}
		}
	}
}

// onLayerKind reports whether a pad's layer list names a layer with suffix, "*.Mask" included.
func onLayerKind(layers []string, suffix string) bool {
	for _, l := range layers {
		if strings.HasSuffix(l, suffix) {
			return true
		}
	}
	return false
}

// onCopper reports whether a pad's layer list names a copper layer. KiCad names every copper layer
// with a ".Cu" suffix in a pad's list, "*.Cu" included, whatever the board renames it to.
func onCopper(layers []string) bool {
	for _, l := range layers {
		if strings.HasSuffix(l, ".Cu") {
			return true
		}
	}
	return false
}

// netCopper groups the board's segments and vias by resolved net name, sorted by name
// for a deterministic artifact. Items on net 0 / an unknown number ("no net") are
// dropped. The IR has no key for that copper, so it cannot join.
func netCopper(root *node, netName map[string]string, tent tenting, maskMargin int64) []*geom.NetCopper {
	byNet := map[string]*geom.NetCopper{}
	get := func(n *node) *geom.NetCopper {
		name := copperNet(n.Child("net"), netName)
		if name == "" {
			return nil
		}
		nc := byNet[name]
		if nc == nil {
			nc = &geom.NetCopper{Net: name}
			byNet[name] = nc
		}
		return nc
	}
	for _, s := range root.Children("segment") {
		nc := get(s)
		if nc == nil {
			continue
		}
		nc.Segments = append(nc.Segments, &geom.TrackSegment{
			A:     pcbPoint(s.Child("start")),
			B:     pcbPoint(s.Child("end")),
			Width: mmToNm(atomOf(s.Child("width").Arg(1))),
			Layer: atomOf(s.Child("layer").Arg(1)),
		})
	}
	// An arc track is a curved run of copper, written as start, mid and end, which is how the
	// contract spells an arc too (agni issue 1358). Until agni issue 1260 arcs were skipped, and the
	// copper rules never saw a curved trace.
	for _, a := range root.Children("arc") {
		nc := get(a)
		if nc == nil {
			continue
		}
		nc.Segments = append(nc.Segments, &geom.TrackSegment{
			A:     pcbPoint(a.Child("start")),
			Mid:   pcbPoint(a.Child("mid")),
			B:     pcbPoint(a.Child("end")),
			Width: mmToNm(atomOf(a.Child("width").Arg(1))),
			Layer: atomOf(a.Child("layer").Arg(1)),
		})
	}
	for _, v := range root.Children("via") {
		nc := get(v)
		if nc == nil {
			continue
		}
		via := &geom.Via{
			At:    pcbPoint(v.Child("at")),
			Size:  mmToNm(atomOf(v.Child("size").Arg(1))),
			Drill: mmToNm(atomOf(v.Child("drill").Arg(1))),
		}
		if ls := v.Child("layers"); ls != nil {
			via.LayerFrom, via.LayerTo = atomOf(ls.Arg(1)), atomOf(ls.Arg(2))
		}
		// A side the via reaches and the mask leaves open is a window, grown by the board's mask
		// clearance as KiCad plots it (agni issue 2231).
		vt := tent.over(v.Child("tenting"))
		for _, side := range []struct {
			cu, mask string
			tented   bool
		}{{"F.Cu", "F.Mask", vt.front}, {"B.Cu", "B.Mask", vt.back}} {
			if !side.tented && (via.LayerFrom == side.cu || via.LayerTo == side.cu) {
				via.MaskLayers = append(via.MaskLayers, side.mask)
			}
		}
		if len(via.MaskLayers) > 0 && maskMargin != 0 {
			via.MaskMargin = &maskMargin
		}
		nc.Vias = append(nc.Vias, via)
	}
	out := make([]*geom.NetCopper, 0, len(byNet))
	for _, nc := range byNet {
		out = append(out, nc)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Net < out[j].Net })
	return out
}

// copperNet resolves a copper item's (net ...) reference to the net name that the IR keys on,
// across the three source forms: (net N "name") carries the name directly; (net N) is the
// pre-KiCad-10 numbered form resolved through the board's net table; (net "name") is the
// KiCad 10 name-only form, recognizable because KiCad 10 also drops the table (and a name
// is not all digits). "" means no net or unresolvable, and the caller drops the copper.
func copperNet(ref *node, netName map[string]string) string {
	if ref == nil || ref.Arg(1) == nil {
		return ""
	}
	if len(ref.Kids) > 2 { // (net N "name") carries the name as its last argument
		return atomOf(ref.Arg(len(ref.Kids) - 1))
	}
	key := atomOf(ref.Arg(1))
	if name, ok := netName[key]; ok {
		return name
	}
	if _, err := strconv.Atoi(key); err != nil || len(netName) == 0 {
		return key // name-only form (KiCad 10)
	}
	return "" // a number the table does not know means no net
}

// zoneOutlines extracts a zone's authored polygon, once for each layer the zone names. A zone can
// sit on several copper layers at once, `(layers "In1.Cu" "In3.Cu")`, and each layer then gets
// the same outline (agni 1357). A zone on no net (a keepout) keeps net="", since it is real
// geometry even though it joins to nothing.
func zoneOutlines(z *node, netName map[string]string) []*geom.Zone {
	poly := z.Child("polygon")
	if poly == nil {
		return nil
	}
	pts := poly.Child("pts")
	if pts == nil {
		return nil
	}
	var net string
	if nn := z.Child("net_name"); nn != nil {
		net = atomOf(nn.Arg(1))
	} else {
		net = copperNet(z.Child("net"), netName)
	}
	var layers []string
	if l := z.Child("layer"); l != nil {
		layers = append(layers, atomOf(l.Arg(1)))
	} else if ls := z.Child("layers"); ls != nil {
		for _, l := range ls.Kids[1:] { // Kids[0] is the "layers" head atom
			layers = append(layers, atomOf(l))
		}
	}
	if len(layers) == 0 {
		layers = []string{""}
	}
	var outline []*geom.Point
	for _, xy := range pts.Children("xy") {
		outline = append(outline, pcbPoint(xy))
	}
	out := make([]*geom.Zone, 0, len(layers))
	for _, ly := range layers {
		out = append(out, &geom.Zone{Net: net, Layer: ly, Outline: &geom.Polyline{Points: outline}})
	}
	return out
}

// padstacks gathers the per-layer padstacks KiCad 9 pads declare (agni 1407). A pad's (padstack)
// block gives its shape on other copper layers than the front: in front_inner_back mode one
// "Inner" shape for every inner layer and one for B.Cu, in custom mode a shape per named layer. The
// pad's own shape and size are its front layer's, and a layer the block leaves out keeps them.
// KiCad names no padstack, so an entry is a set of lands, numbered in the order the board first
// uses it, and pads with the same lands share one.
type padstacks struct {
	g      *geom.BoardGeometry
	copper []string // the board's copper layers, front to back
	ids    map[string]string
}

func newPadstacks(g *geom.BoardGeometry) *padstacks {
	ps := &padstacks{g: g, ids: map[string]string{}}
	var inner []string
	for _, l := range g.Layers {
		switch {
		case l.Name == "F.Cu" || l.Name == "B.Cu":
		case strings.HasSuffix(l.Name, ".Cu"):
			inner = append(inner, l.Name)
		}
	}
	ps.copper = append(append([]string{"F.Cu"}, inner...), "B.Cu")
	return ps
}

// entry finds or writes the padstack entry for one pad and returns its id. The pad's own shape is
// every layer's until the block names another. A layer that names its shape cuts only the corners
// it names itself. back is whether the pad's footprint is on the back, as chamferOf takes it.
func (ps *padstacks) entry(pad *geom.Pad, block *node, back bool) string {
	own := &geom.PadShape{Shape: pad.Shape, Size: pad.Size, Chamfer: pad.Chamfer, RoundRatio: pad.RoundRatio}
	lands := map[string]*geom.PadShape{}
	for _, l := range ps.copper {
		lands[l] = own
	}
	mode := ""
	if m := block.Child("mode"); m != nil {
		mode = atomOf(m.Arg(1))
	}
	for _, ly := range block.Children("layer") {
		land := &geom.PadShape{Shape: own.Shape, Size: own.Size, Chamfer: own.Chamfer, RoundRatio: own.RoundRatio}
		if sh := ly.Child("shape"); sh != nil {
			land.Shape = atomOf(sh.Arg(1))
			land.Chamfer = chamferOf(ly, back)
			land.RoundRatio = roundRatioOf(ly)
		}
		if sz := ly.Child("size"); sz != nil {
			land.Size = &geom.Point{X: mmToNm(atomOf(sz.Arg(1))), Y: mmToNm(atomOf(sz.Arg(2)))}
		}
		name := atomOf(ly.Arg(1))
		if name == "Inner" && mode == "front_inner_back" {
			for _, l := range ps.copper[1 : len(ps.copper)-1] {
				lands[l] = land
			}
			continue
		}
		if _, ok := lands[name]; ok {
			lands[name] = land
		}
	}
	entry := &geom.Padstack{}
	var sig strings.Builder
	for _, l := range ps.copper {
		land := lands[l]
		entry.Layers = append(entry.Layers, &geom.PadstackLayer{Layer: l, Pad: land})
		fmt.Fprintf(&sig, "%s %s %d %d %v %v;", l, land.Shape, land.Size.GetX(), land.Size.GetY(), land.Chamfer.GetRatio(), land.Chamfer.GetCorners())
	}
	if id, ok := ps.ids[sig.String()]; ok {
		return id
	}
	entry.Id = fmt.Sprintf("padstack-%d", len(ps.ids)+1)
	ps.ids[sig.String()] = entry.Id
	ps.g.Padstacks = append(ps.g.Padstacks, entry)
	return entry.Id
}

// tenting says which sides of a board the solder mask covers its vias on (agni issue 2231).
type tenting struct{ front, back bool }

// boardTenting reads the board's tenting from its setup. KiCad 10 writes (tenting (front yes) (back
// no)), and KiCad 9 lists the tented sides, as (tenting front back). A board from KiCad 8 or before
// has no tenting, and its plot option viasonmask says whether the mask opens over every via, as
// KiCad 10 reads such a file. With neither, both sides are tented, KiCad's default.
func boardTenting(setup *node) tenting {
	both := tenting{true, true}
	if setup == nil {
		return both
	}
	if t := setup.Child("tenting"); t != nil {
		return tenting{}.over(t)
	}
	if p := setup.Child("pcbplotparams"); p != nil && atomOf(p.Child("viasonmask").Arg(1)) == "true" {
		return tenting{}
	}
	return both
}

// over is t with a (tenting ...) node's sides set over it. A side the node writes as (front yes) or
// (front no) takes that value, and a side it leaves out keeps t's. A node that lists bare sides, as
// KiCad 9 writes, tents those sides and no others. A nil node is t.
func (t tenting) over(n *node) tenting {
	if n == nil {
		return t
	}
	bare := false
	for i := 1; n.Arg(i) != nil; i++ {
		a := n.Arg(i)
		if a.IsList {
			on := atomOf(a.Arg(1)) == "yes"
			switch a.Head() {
			case "front":
				t.front = on
			case "back":
				t.back = on
			}
			continue
		}
		if !bare {
			t, bare = tenting{}, true
		}
		switch atomOf(a) {
		case "front":
			t.front = true
		case "back":
			t.back = true
		}
	}
	return t
}
