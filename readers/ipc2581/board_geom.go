package ipc2581

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
)

// ReadBoardGeometry parses an IPC-2581 interchange file into the board-geometry sidecar
// (geom.BoardGeometry), the second producer of that contract after KiCad (WS1-006/023).
// sourceFile is recorded in provenance only (C1).
//
// Fidelity: lossy-bounded (C6). This producer emits the board outline (Profile), the layer
// table, the Stackup with each row's thickness and its Spec's material and electrical values (agni
// 1592), and component placements with their pads and their package's height (agni 1352). Pads
// resolve through the padstack def/instance indirection. It also emits routed copper, and a
// track's arc step is kept as an arc through its mid point (agni 1358). Vias are drilled holes with the co-located pad as annular,
// and each records its layer span. Each pin's and via's lands on every copper layer are gathered
// into padstacks by the padstack each land names (agni 1356). A land keeps its offset from the pin,
// which the package pin's primitive carries in its Xform, and a contour primitive keeps its outline
// (agni 1407). A revision C SlotCavity whose shape is an Oval, inline or from the dictionary, is a
// slotted hole. Its pad's or via's drill is the Oval's narrow side, and its DrillSlot the long side
// at the Xform's angle (agni 2084, held to KiCad 10's export). A SlotCavity of any other shape, and
// an Xform's mirror on one, are not read. Revision B's SlotCavity has no Location and draws its edge
// in Line, Arc and Outline elements, and is not read. A PadStackDef is not read, since the
// export that names padstacks on its lands defines none. It emits silkscreen/fab body graphics,
// composing a package's Marking/Outline/AssemblyDrawing per placement. It emits each ASSEMBLY and
// DOCUMENT layer's lines, polylines and contour outlines on a documentation row named by
// boardlayer.DocName (agni issue 2079). Text on those layers is not read. Each pin's mask and paste
// windows come from the pads its mask and paste layers tie to it by PinRef, as margins or openings
// (agni issue 2231), and a via is open on a side whose mask layer holds a padUsage VIA pad at its
// centre. A pin turns its standard primitive by its own Xform, and a RectRound is a roundrect. It emits copper plane and
// pour fills as copper shapes on their net, each cutout a hole (WS1-031, agni 1357). IPC-2581
// states no zone a designer drew, so the read has none. Emitted coordinates are integer
// nanometers (unit_nm=1), matching the KiCad producer so downstream consumers see one frame.
//
// IPC-2581 is Y-up like the geom contract, so coordinates map directly with no Y negation.
// KiCad, by contrast, is Y-down. Sides normalize into the contract's KiCad-style vocabulary
// (TOP->F.Cu, BOTTOM->B.Cu), so the format-neutral renderer classifies them without change.
// Rotation is copied verbatim in degrees, and the renderer applies its own Y-flip.
func ReadBoardGeometry(r io.Reader, sourceFile string) (*geom.BoardGeometry, error) {
	g, _, err := readBoardGeometry(r, sourceFile)
	return g, err
}

// readWholeTree makes the board read keep every LayerFeature whole and draw it at the end, as the
// read did before it drew each one as it decoded. A test sets it to run against both reads (agni
// issue 2338).
var readWholeTree bool

// readBoardGeometry is ReadBoardGeometry, and also returns the decoded file, so a test can see how
// many LayerFeatures were drawn as they decoded.
func readBoardGeometry(r io.Reader, sourceFile string) (*geom.BoardGeometry, *ipcGeomFile, error) {
	f := &ipcGeomFile{}
	f.Stream = featureSink{f: f, draw: !readWholeTree}
	if err := xml.NewDecoder(r).Decode(f); err != nil {
		return nil, nil, fmt.Errorf("ipc2581: %w", err)
	}
	if f.XMLName.Local != "IPC-2581" {
		return nil, nil, fmt.Errorf("ipc2581: not an IPC-2581 file (root %q)", f.XMLName.Local)
	}
	g, err := f.toBoardGeometry(sourceFile)
	return g, f, err
}

// ipcGeomFile is the geometry subset of the IPC-2581 tree, kept separate from the netlist
// reader's ipcFile, because the netlist IR and the geometry sidecar decode independently (C7/C8).
type ipcGeomFile struct {
	XMLName   xml.Name       `xml:"IPC-2581"`
	Dicts     []dictStd      `xml:"Content>DictionaryStandard"`
	UserDicts []dictUser     `xml:"Content>DictionaryUser"`
	LineDescs []dictLineDesc `xml:"Content>DictionaryLineDesc"`
	Layers    []layerEl      `xml:"Ecad>CadData>Layer"`
	Profile   profileEl      `xml:"Ecad>CadData>Step>Profile"`
	Pkgs      []gPkgEl       `xml:"Ecad>CadData>Step>Package"`
	Comps     []gCompEl      `xml:"Ecad>CadData>Step>Component"`
	// Stream takes each LayerFeature as it decodes, and appends it to Features. Features holds each
	// one's pads, holes and slots, and drawn its tracks, lines and pours (featureSink). A
	// LayerFeature drawn at the end is kept whole in Features until then.
	Stream    featureSink      `xml:"Ecad>CadData>Step>LayerFeature"`
	Features  []layerFeatureEl `xml:"-"`
	drawn     []*drawnLayer
	live      *drawCtx
	Stackup   *gStackupEl `xml:"Ecad>CadData>Stackup"`
	CadHeader struct {
		Units string   `xml:"units,attr"`
		Specs []specEl `xml:"Spec"`
	} `xml:"Ecad>CadHeader"`
}

// dictStd is a standard-primitive dictionary. It holds a units tag and shape definitions, and
// pads reference those definitions by id. The dictionary is the padstack-def half of the
// def/instance split.
type dictStd struct {
	Units   string       `xml:"units,attr"`
	Entries []entryStdEl `xml:"EntryStandard"`
}

type entryStdEl struct {
	ID     string     `xml:"id,attr"`
	Circle *circleEl  `xml:"Circle"`
	Rect   *rectEl    `xml:"RectCenter"`
	Oval   *rectEl    `xml:"Oval"`
	Cont   *contourEl `xml:"Contour"`
	// RectRound is a rect with rounded corners, which KiCad writes for its roundrect pads.
	RectRound *rectRoundEl `xml:"RectRound"`
}

type rectRoundEl struct {
	Width  string `xml:"width,attr"`
	Height string `xml:"height,attr"`
	Radius string `xml:"radius,attr"`
}

// dictUser is a user-primitive dictionary of pad shapes. IPC has no standard element for these
// shapes, such as custom contacts and stroke artwork. Each shape is a UserSpecial of one or more
// Contour polygons, and pads reference them by <UserPrimitiveRef>. The dictionary declares its
// own units, which may differ from the standard dict.
type dictUser struct {
	Units   string        `xml:"units,attr"`
	Entries []entryUserEl `xml:"EntryUser"`
}

type entryUserEl struct {
	ID       string     `xml:"id,attr"`
	Polygons []polyPath `xml:"UserSpecial>Contour>Polygon"`
}

type circleEl struct {
	Diameter string `xml:"diameter,attr"`
}

type rectEl struct {
	Width  string `xml:"width,attr"`
	Height string `xml:"height,attr"`
}

// contourEl is an arbitrary polygon primitive; PR-1 reduces it to its bounding box.
type contourEl struct {
	Polygon polyPath   `xml:"Polygon"`
	Cutouts []polyPath `xml:"Cutout"`
}

type profileEl struct {
	Polygons []polyPath `xml:"Polygon"`
}

type ptEl struct {
	X string `xml:"x,attr"`
	Y string `xml:"y,attr"`
}

type gPkgEl struct {
	Name string   `xml:"name,attr"`
	Pins []gPinEl `xml:"Pin"`
	// Height is the body's height off the board, in the file's units (agni 1352).
	Height string `xml:"height,attr"`
	// Silkscreen and fab artwork, package-local (composed to the board per placement). Outline is
	// the component body (fab), Marking is silkscreen, AssemblyDrawing is the assembly layer (fab).
	Outline  shapeHolderEl   `xml:"Outline"`
	Markings []shapeHolderEl `xml:"Marking"`
	Assembly struct {
		Outline  shapeHolderEl   `xml:"Outline"`
		Markings []shapeHolderEl `xml:"Marking"`
	} `xml:"AssemblyDrawing"`
}

// shapeHolderEl is an IPC element that wraps drawing geometry as either Polyline or Polygon. Silk
// and outline elements use both interchangeably.
type shapeHolderEl struct {
	Polylines []polyPath `xml:"Polyline"`
	Polygons  []polyPath `xml:"Polygon"`
}

// pkgGraphic is one package-local drawing path plus its layer class (fab body/assembly vs
// silkscreen).
type pkgGraphic struct {
	path polyPath
	fab  bool
}

// graphics collects a package's silkscreen and fab drawing paths, each tagged with its layer class.
func (p gPkgEl) graphics() []pkgGraphic {
	var out []pkgGraphic
	add := func(h shapeHolderEl, fab bool) {
		for _, pp := range h.Polylines {
			out = append(out, pkgGraphic{pp, fab})
		}
		for _, pp := range h.Polygons {
			out = append(out, pkgGraphic{pp, fab})
		}
	}
	add(p.Outline, true) // component body outline -> fab
	for _, m := range p.Markings {
		add(m, false) // silkscreen
	}
	add(p.Assembly.Outline, true)
	for _, m := range p.Assembly.Markings {
		add(m, true) // assembly drawing -> fab
	}
	return out
}

type gPinEl struct {
	Number   string    `xml:"number,attr"`
	Electric string    `xml:"electricalType,attr"`
	Xform    xformEl   `xml:"Xform"`
	Location ptEl      `xml:"Location"`
	PrimRef  primRefEl `xml:"StandardPrimitiveRef"`
	UserRef  primRefEl `xml:"UserPrimitiveRef"`
}

// primID returns the pin's pad primitive id, preferring the standard-dictionary reference and
// falling back to a user-dictionary one.
func (p gPinEl) primID() string {
	if p.PrimRef.ID != "" {
		return p.PrimRef.ID
	}
	return p.UserRef.ID
}

type primRefEl struct {
	ID string `xml:"id,attr"`
}

type gCompEl struct {
	RefDes     string  `xml:"refDes,attr"`
	PackageRef string  `xml:"packageRef,attr"`
	LayerRef   string  `xml:"layerRef,attr"`
	Xform      xformEl `xml:"Xform"`
	Location   ptEl    `xml:"Location"`
}

type xformEl struct {
	Rotation string `xml:"rotation,attr"`
}

// primShape is a resolved standard primitive, a contract shape word plus its size.
type primShape struct {
	shape string
	sizeX int64
	sizeY int64
	// offset and outline describe a contour primitive in its pad's own frame (agni 1407): the
	// contour's points around its centre, and its Xform offset turned back by the Xform's rotation,
	// since an export writes one primitive per pin orientation with the pin's turn folded in.
	offset  *geom.Point
	outline []*geom.Point
	// ratio is a roundrect's corner radius over its shorter side.
	ratio *float64
}

func (f *ipcGeomFile) toBoardGeometry(src string) (*geom.BoardGeometry, error) {
	nmPerUnit := unitToNm(f.units())
	if err := f.resolveDrawn(); err != nil {
		return nil, err
	}
	g := &geom.BoardGeometry{UnitNm: 1, Prov: &geom.Provenance{SourceFile: src}}
	names := f.layerNames()
	docs := f.docLayerNames()

	for i, l := range f.Layers {
		// kind keeps IPC-2581's layerFunction verbatim, same discipline as KiCad's kind word. A
		// dielectric draws nothing, so it is a row of the Stackup alone (agni 1592).
		if k, _ := stackKind(l.Function); k == "dielectric" {
			continue
		}
		name := names.of(l.Name)
		if d, ok := docs[l.Name]; ok {
			name = d
		}
		g.Layers = append(g.Layers, &geom.BoardLayer{Number: int32(i), Name: name, Kind: l.Function})
	}
	g.Stackup = f.stackup(names)

	if o := f.outline(nmPerUnit); o != nil {
		g.Outline = o
	}

	prims := f.primitives(nmPerUnit)
	pkgPins := f.packagePins()
	stacks := f.padstacks(nmPerUnit, prims)
	g.Placements = append(g.Placements, f.placements(src, nmPerUnit, prims, pkgPins, stacks)...)
	g.Nets = f.copperNets(nmPerUnit, prims, stacks)
	g.Padstacks = stacks.entries
	g.Graphics = append(f.graphics(nmPerUnit), f.docGraphics()...)
	return g, nil
}

// graphics composes each placed component's package-local silk/fab artwork onto the board. It uses
// the same placement transform as pads (geomath.ComposePlacement), so silk sits on its part. Every
// BoardGraphic is board-frame per the proto contract. The layer word normalizes into the KiCad
// F.SilkS/F.Fab vocabulary, and the renderer classifies on that vocabulary (N producers -> one
// vocabulary).
func (f *ipcGeomFile) graphics(nmPerUnit float64) []*geom.BoardGraphic {
	byPkg := map[string][]pkgGraphic{}
	for _, p := range f.Pkgs {
		byPkg[p.Name] = p.graphics()
	}
	var out []*geom.BoardGraphic
	for _, c := range f.Comps {
		if skipRefDes(c.RefDes) {
			continue
		}
		side := normalizeSide(c.LayerRef)
		at := ptNm(c.Location, nmPerUnit)
		rot := degrees(c.Xform.Rotation)
		back := side == "B.Cu"
		for _, g := range byPkg[c.PackageRef] {
			local := flattenPath(g.path, nmPerUnit)
			if len(local) < 2 {
				continue
			}
			pts := make([]*geom.Point, len(local))
			for i, lp := range local {
				pts[i] = geomath.ComposePlacement(at, rot, back, lp)
			}
			out = append(out, &geom.BoardGraphic{
				Shape:  &geom.Shape{Kind: geom.Shape_KIND_POLYLINE, Points: pts},
				Layer:  silkLayer(g.fab, back),
				RefDes: c.RefDes,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RefDes < out[j].RefDes })
	return out
}

// silkLayer normalizes a package graphic's class + side into the KiCad silk/fab layer vocabulary.
// The renderer keys on that vocabulary.
func silkLayer(fab, back bool) string {
	switch {
	case fab && back:
		return "B.Fab"
	case fab:
		return "F.Fab"
	case back:
		return "B.SilkS"
	default:
		return "F.SilkS"
	}
}

// primitives resolves the standard-primitive dictionaries into a shape lookup keyed by id.
func (f *ipcGeomFile) primitives(nmPerUnit float64) map[string]primShape {
	m := map[string]primShape{}
	for _, d := range f.Dicts {
		for _, e := range d.Entries {
			switch {
			case e.Circle != nil:
				dia := lenNm(e.Circle.Diameter, nmPerUnit)
				m[e.ID] = primShape{shape: "circle", sizeX: dia, sizeY: dia}
			case e.Rect != nil:
				m[e.ID] = primShape{shape: "rect", sizeX: lenNm(e.Rect.Width, nmPerUnit), sizeY: lenNm(e.Rect.Height, nmPerUnit)}
			case e.RectRound != nil:
				w, h := lenNm(e.RectRound.Width, nmPerUnit), lenNm(e.RectRound.Height, nmPerUnit)
				ps := primShape{shape: "rect", sizeX: w, sizeY: h}
				if r := lenNm(e.RectRound.Radius, nmPerUnit); r > 0 && min(w, h) > 0 {
					ratio := float64(r) / float64(min(w, h))
					ps.shape, ps.ratio = "roundrect", &ratio
				}
				m[e.ID] = ps
			case e.Oval != nil:
				m[e.ID] = primShape{shape: "oval", sizeX: lenNm(e.Oval.Width, nmPerUnit), sizeY: lenNm(e.Oval.Height, nmPerUnit)}
			case e.Cont != nil:
				w, h := polyBBox(e.Cont.Polygon, nmPerUnit)
				ps := primShape{shape: "polygon", sizeX: w, sizeY: h, outline: flattenPath(e.Cont.Polygon, nmPerUnit)}
				if pg := e.Cont.Polygon; pg.xOff != 0 || pg.yOff != 0 {
					s, c := math.Sincos(-pg.rot * math.Pi / 180)
					ps.offset = &geom.Point{X: rnd((pg.xOff*c - pg.yOff*s) * nmPerUnit), Y: rnd((pg.xOff*s + pg.yOff*c) * nmPerUnit)}
				}
				m[e.ID] = ps
			}
		}
	}
	// Resolve the user-primitive dictionaries too, or a pad referencing one via UserPrimitiveRef
	// resolves to a zero-size shape. Each entry's extent is the bounding box over all its
	// UserSpecial contours. It is measured in the DICTIONARY's own units, which may differ from the
	// file's.
	for _, d := range f.UserDicts {
		uNm := unitToNm(d.Units)
		for _, e := range d.Entries {
			w, h := polygonsBBox(e.Polygons, uNm)
			m[e.ID] = primShape{shape: "polygon", sizeX: w, sizeY: h}
		}
	}
	return m
}

// polygonsBBox returns the width and height of the bounding box over ALL the given polygons'
// flattened points (arc steps expanded), in nanometers.
func polygonsBBox(polys []polyPath, nmPerUnit float64) (w, h int64) {
	var minX, minY, maxX, maxY int64
	set := false
	for _, p := range polys {
		for _, pt := range flattenPath(p, nmPerUnit) {
			if !set {
				minX, minY, maxX, maxY = pt.X, pt.Y, pt.X, pt.Y
				set = true
				continue
			}
			minX, maxX = minI64(minX, pt.X), maxI64(maxX, pt.X)
			minY, maxY = minI64(minY, pt.Y), maxI64(maxY, pt.Y)
		}
	}
	if !set {
		return 0, 0
	}
	return maxX - minX, maxY - minY
}

// packagePins indexes each package's pins (number -> local location + primitive id) so a
// placement resolves its pads once per component.
func (f *ipcGeomFile) packagePins() map[string][]gPinEl {
	m := map[string][]gPinEl{}
	for _, p := range f.Pkgs {
		m[p.Name] = p.Pins
	}
	return m
}

// packageHeights maps each package that states a height to it in nanometres. A package states
// none when it has no height or one that does not parse to a positive length.
func (f *ipcGeomFile) packageHeights(nmPerUnit float64) map[string]int64 {
	m := map[string]int64{}
	for _, p := range f.Pkgs {
		v, err := strconv.ParseFloat(strings.TrimSpace(p.Height), 64)
		if err != nil || v <= 0 {
			continue
		}
		m[p.Name] = int64(math.Round(v * nmPerUnit))
	}
	return m
}

// placements emits one ComponentPlacement per placed component. It resolves each pin through the
// package's pin list and the primitive dictionary into a flattened Pad. That collapses the
// def/instance split into the contract's inline pad form. Sorted by ref_des for deterministic
// output.
func (f *ipcGeomFile) placements(src string, nmPerUnit float64, prims map[string]primShape, pkgPins map[string][]gPinEl, stacks *padstackIndex) []*geom.ComponentPlacement {
	var out []*geom.ComponentPlacement
	nets, holes, unplated := f.pinNets(), f.pinHoles(nmPerUnit, prims), f.unplatedHoles(nmPerUnit, prims)
	windows := f.pinWindows(nmPerUnit, prims)
	// A file that names its pins on copper lands says which pins are lands (agni 1679). The
	// hand-written fixtures name none, and keep every pin.
	landsNamed := len(nets) > 0
	heights := f.packageHeights(nmPerUnit)
	for _, c := range f.Comps {
		if skipRefDes(c.RefDes) {
			continue
		}
		side := normalizeSide(c.LayerRef)
		// IPC-2581 is Y-up like the canonical geom frame, so the source Xform rotation is
		// copied verbatim. The back side is flagged for the renderer to mirror (WS1-030). Pads
		// are footprint-local and unmodified, since the renderer composes rotation and mirror.
		pl := &geom.ComponentPlacement{
			RefDes:      c.RefDes,
			At:          ptNm(c.Location, nmPerUnit),
			RotationDeg: degrees(c.Xform.Rotation),
			Layer:       side,
			Mirror:      side == "B.Cu",
			Prov:        &geom.Provenance{SourceFile: src},
		}
		if h, ok := heights[c.PackageRef]; ok {
			pl.Height = &h
		}
		for _, pin := range pkgPins[c.PackageRef] {
			p := prims[pin.primID()]
			at := ptNm(pin.Location, nmPerUnit)
			hole := umKey(geomath.ComposePlacement(pl.At, pl.RotationDeg, pl.Mirror, at))
			number := pin.Number
			if _, land := nets[[2]string{c.RefDes, pin.Number}]; landsNamed && !land {
				// KiCad exports a paste window or an unplated hole as a package pin that no copper
				// land names. An unplated hole stays a hole, with no number, as the KiCad reader reads
				// it. Allegro leaves out the land of a mechanical pin such as a fiducial, so that pin
				// stays a pad. Any other pin is a paste window, and no pad.
				switch {
				case unplated[hole]:
					number = ""
				case !strings.EqualFold(pin.Electric, "MECHANICAL"):
					// The pin's windows are openings at their own size, as the KiCad reader keeps a
					// pad with no copper (agni issue 2231).
					pl.Openings = append(pl.Openings, takeWindows(pl, &geom.Pad{Number: pin.Number, At: at}, windows[[2]string{c.RefDes, pin.Number}])...)
					continue
				}
			}
			drill := holes[hole]
			slot := drill.slot()
			if slot != nil {
				// The SlotCavity turns on the board, and a pad's slot turns in the pad's frame. This
				// reader writes no pad angle, so the pad's frame is its placement's.
				slot.RotationDeg = geomath.PadLocalAngle(pl, slot.RotationDeg)
			}
			pad := &geom.Pad{
				Net:        nets[[2]string{c.RefDes, pin.Number}],
				Drill:      drill.drill,
				DrillSlot:  slot,
				Number:     number,
				At:         at,
				Size:       &geom.Point{X: p.sizeX, Y: p.sizeY},
				Shape:      p.shape,
				RoundRatio: p.ratio,
				Layers:     []string{side},
				// The padstack the pin's lands name, when the file names one (agni 1356).
				Padstack: stacks.pin[[2]string{c.RefDes, pin.Number}],
			}
			// A pin turns its standard primitive by its own Xform, in the package's frame. A contour
			// primitive has the pin's turn folded into its outline already (agni 1407).
			if p.shape != "polygon" {
				pad.RotationDeg = geomath.NormDeg(degrees(pin.Xform.Rotation))
			}
			if wins := windows[[2]string{c.RefDes, pin.Number}]; len(wins) > 0 {
				pl.Openings = append(pl.Openings, takeWindows(pl, pad, wins)...)
			}
			pl.Pads = append(pl.Pads, pad)
		}
		out = append(out, pl)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RefDes < out[j].RefDes })
	return out
}

// outline emits the board Profile polygons as BoardOutline paths (one polyline per polygon).
func (f *ipcGeomFile) outline(nmPerUnit float64) *geom.BoardOutline {
	var paths []*geom.Polyline
	for _, poly := range f.Profile.Polygons {
		if pl := polyline(poly, nmPerUnit); pl != nil {
			paths = append(paths, pl)
		}
	}
	if len(paths) == 0 {
		return nil
	}
	return &geom.BoardOutline{Paths: paths}
}

func (f *ipcGeomFile) units() string {
	for _, d := range f.Dicts {
		if d.Units != "" {
			return d.Units
		}
	}
	return ""
}

// polyline converts a closed IPC polygon into a Polyline, expanding arc steps (PolyStepCurve)
// into chord approximations in document order via the shared flattenPath (WS1-028). A polygon
// that interleaves straight and arc steps keeps its edge. Returns nil for a degenerate polygon.
func polyline(p polyPath, nmPerUnit float64) *geom.Polyline {
	pts := flattenPath(p, nmPerUnit)
	if len(pts) < 2 {
		return nil
	}
	return &geom.Polyline{Points: pts}
}

// polyBBox returns the width and height of a polygon's bounding box in nanometers. PR-1 uses
// this C6 reduction for arbitrary Contour pad primitives. Arc steps are flattened first, so the
// box spans the arc bulge, not just its endpoints (WS1-028).
func polyBBox(p polyPath, nmPerUnit float64) (w, h int64) {
	pts := flattenPath(p, nmPerUnit)
	if len(pts) == 0 {
		return 0, 0
	}
	minX, maxX := pts[0].X, pts[0].X
	minY, maxY := pts[0].Y, pts[0].Y
	for _, pt := range pts[1:] {
		if pt.X < minX {
			minX = pt.X
		}
		if pt.X > maxX {
			maxX = pt.X
		}
		if pt.Y < minY {
			minY = pt.Y
		}
		if pt.Y > maxY {
			maxY = pt.Y
		}
	}
	return maxX - minX, maxY - minY
}

// normalizeSide maps an IPC-2581 layer/side reference onto the contract's KiCad-style side
// vocabulary so the format-neutral renderer's front/back classifier works unchanged. An
// unrecognized ref is kept verbatim.
func normalizeSide(ref string) string {
	switch strings.ToUpper(ref) {
	case "TOP", "F.CU", "FRONT":
		return "F.Cu"
	case "BOTTOM", "B.CU", "BACK":
		return "B.Cu"
	default:
		return ref
	}
}

// ptNm converts an IPC coordinate (x,y strings in source units, Y-up) into an integer-nm Point.
func ptNm(p ptEl, nmPerUnit float64) *geom.Point {
	return &geom.Point{
		X: int64(math.Round(parseFloat(p.X) * nmPerUnit)),
		Y: int64(math.Round(parseFloat(p.Y) * nmPerUnit)),
	}
}

// lenNm converts a scalar length string in source units into integer nanometers.
func lenNm(s string, nmPerUnit float64) int64 {
	return int64(math.Round(parseFloat(s) * nmPerUnit))
}

func degrees(s string) float64 {
	return parseFloat(s)
}

func parseFloat(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v
}
