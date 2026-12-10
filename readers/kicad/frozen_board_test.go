package kicad

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/core/num"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
)

// The frozen* functions copy the board read as it stood before it converted each item as its list
// closed (agni issue 2338). TestBoardGeometryMatchesTheFrozenRead holds the read to them.

func frozenExtractBoardGeometry(root *node, src string) *geom.BoardGeometry {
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

	g.Outline = frozenBoardOutline(root)
	stacks := newPadstacks(g)
	boardMargins := marginsOf(root.Child("setup"), "pad_to_mask_clearance", "pad_to_paste_clearance", "pad_to_paste_clearance_ratio", false)
	for _, fp := range root.Children("footprint") {
		if p := boardPlacement(fp, src, stacks, boardMargins); p != nil {
			g.Placements = append(g.Placements, p)
		}
	}
	g.Nets = frozenNetCopper(root, netName, boardTenting(root.Child("setup")), boardMargins.mask)
	for _, z := range root.Children("zone") {
		g.Zones = append(g.Zones, frozenZoneOutlines(z, netName)...)
	}
	g.Texts = frozenBoardTexts(root)
	g.Graphics = frozenBoardGraphics(root)
	return g
}

func frozenBoardGraphics(root *node) []*geom.BoardGraphic {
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

func frozenBoardTexts(root *node) []*geom.BoardText {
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

func frozenBoardOutline(root *node) *geom.BoardOutline {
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

func frozenNetCopper(root *node, netName map[string]string, tent tenting, maskMargin int64) []*geom.NetCopper {
	byNet := map[string]*geom.NetCopper{}
	get := func(n *node) *geom.NetCopper {
		name := frozenCopperNet(n.Child("net"), netName)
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

func frozenModelHeights(root *node, g *geom.BoardGeometry, open ModelOpener) {
	type read struct {
		pts            [][3]float64
		footprintFrame bool
		file           string // the candidate that gave the points
		reason         string
	}
	cache := map[string]read{}
	load := func(raw string) read {
		if r, ok := cache[raw]; ok {
			return r
		}
		// The reason a model went unread is the first file that was there and failed to read, or
		// else why the named file was not there.
		var r read
		var missing, broken error
		for _, file := range modelCandidates(raw) {
			pts, inFootprint, err := readModel(open, file, path.Ext(raw))
			if err == nil {
				r.pts, r.footprintFrame, r.file, missing, broken = pts, inFootprint, file, nil, nil
				break
			}
			switch {
			case !errors.Is(err, ErrModelNotFound) && broken == nil:
				broken = err
			case missing == nil:
				missing = err
			}
		}
		if broken != nil {
			r.reason = broken.Error()
		} else if missing != nil {
			r.reason = missing.Error()
		}
		cache[raw] = r
		return r
	}
	byRef := map[string]*geom.ComponentPlacement{}
	for _, p := range g.GetPlacements() {
		byRef[p.GetRefDes()] = p
	}
	unread := map[[2]string]int32{}
	for _, fp := range root.Children("footprint") {
		p := byRef[partRef(fp)]
		if p == nil {
			continue
		}
		top, any := 0.0, false
		for _, m := range fp.Children("model") {
			if modelHidden(m) {
				continue
			}
			raw := atomOf(m.Arg(1))
			r := load(raw)
			if r.reason != "" {
				unread[[2]string{raw, r.reason}]++
				continue
			}
			t := modelTransformOf(m)
			inst := &geom.ModelInstance{Mesh: meshKey(r.file, r.footprintFrame), Transform: t.matrix()}
			if r.footprintFrame {
				// A glTF stand-in is in millimetres, and one a footprint names directly in metres.
				inst.Transform = scaleMatrix(1)
				if e := strings.ToLower(path.Ext(raw)); e != ".step" && e != ".stp" {
					inst.Transform = scaleMatrix(1000)
				}
			}
			if p.GetMirror() {
				halfTurn(inst.Transform)
			}
			p.ModelInstances = append(p.ModelInstances, inst)
			for _, q := range r.pts {
				z := q[2]
				if !r.footprintFrame {
					z = t.z(q)
				}
				if !any || z > top {
					top, any = z, true
				}
			}
		}
		if any && top > 0 {
			h := int64(math.Round(top * 1e6 / float64(g.GetUnitNm())))
			p.Height = &h
		}
	}
	for k, n := range unread {
		g.UnreadModels = append(g.UnreadModels, &geom.UnreadModel{Path: k[0], Reason: k[1], Parts: n})
	}
	sort.Slice(g.UnreadModels, func(i, j int) bool {
		a, b := g.UnreadModels[i], g.UnreadModels[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		return a.Reason < b.Reason
	})
}

// frozenBoard reads a board as ReadBoardGeometry, or ReadBoardGeometryWithModels when open is set, did before agni issue 2338, through the
// frozen passes.
func frozenBoard(t *testing.T, raw []byte, src string, open ModelOpener) *geom.BoardGeometry {
	t.Helper()
	root, unopened, err := parseBoard(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	if root.Head() != "kicad_pcb" {
		t.Fatalf("%s: not a board", src)
	}
	g := frozenExtractBoardGeometry(root, src)
	// ReadBoardGeometryWithModels writes no teardrops note.
	if unopened > 0 && open == nil {
		g.ReadNotes = append(g.ReadNotes, &geom.ReadNote{
			File: src, Field: "teardrops", Value: fmt.Sprint(unopened),
			Reason: "settings written without their '(', as KiCad 9.0 writes filter_ratio, read as KiCad reads them",
		})
	}
	if open != nil {
		frozenModelHeights(root, g, open)
	}
	return g
}

// boardSweepFiles lists every .kicad_pcb the repo's tests hold, plus the sample corpus's when it is
// linked. tools/samples is a symlink in a worktree, and WalkDir does not follow one, so the walk
// starts at its target.
func boardSweepFiles(t *testing.T) []string {
	t.Helper()
	roots := []string{"testdata", filepath.Join("..", "..", "core", "render", "testdata")}
	if s, err := filepath.EvalSymlinks(filepath.Join("..", "..", "tools", "samples")); err == nil {
		roots = append(roots, s)
	}
	var out []string
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.EqualFold(filepath.Ext(p), ".kicad_pcb") {
				out = append(out, p)
			}
			return nil
		})
	}
	return out
}

// noModels answers every model as missing, so a sweep with models exercises modelHeights' unread
// list without reading a model library.
func noModels(string) ([]byte, error) { return nil, ErrModelNotFound }

// TestBoardGeometryMatchesTheFrozenRead reads every .kicad_pcb in the repo with and without models,
// and wants the board the frozen whole-tree passes build (agni issue 2338).
func TestBoardGeometryMatchesTheFrozenRead(t *testing.T) {
	files := boardSweepFiles(t)
	if len(files) < 15 {
		t.Fatalf("found %d .kicad_pcb files, want at least 15", len(files))
	}
	compared := 0
	for _, p := range files {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		src := filepath.Base(p)
		got, err := ReadBoardGeometry(bytes.NewReader(raw), src)
		if err != nil {
			continue // not a board the reader reads; the frozen read fails it too
		}
		if want := frozenBoard(t, raw, src, nil); !proto.Equal(got, want) {
			t.Errorf("%s: the board differs from the frozen read", p)
		}
		got, err = ReadBoardGeometryWithModels(bytes.NewReader(raw), src, noModels)
		if err != nil {
			t.Errorf("%s with models: %v", p, err)
			continue
		}
		if want := frozenBoard(t, raw, src, noModels); !proto.Equal(got, want) {
			t.Errorf("%s with models: the board differs from the frozen read", p)
		}
		compared++
	}
	if compared < 15 {
		t.Errorf("compared %d boards, want at least 15", compared)
	}
	t.Logf("compared %d boards", compared)
}

func frozenZoneOutlines(z *node, netName map[string]string) []*geom.Zone {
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
		net = frozenCopperNet(z.Child("net"), netName)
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

func frozenCopperNet(ref *node, netName map[string]string) string {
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
