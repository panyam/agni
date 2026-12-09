package odb

import (
	"fmt"
	"io/fs"
	"math"
	"path"
	"slices"
	"strings"

	"github.com/panyam/agni/core/num"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/boardlayer"
	"github.com/panyam/agni/internal/geomath"
)

// ReadBoardGeometry parses the board-geometry sidecar out of the ODB++ job rooted at fsys.
//
// Fidelity: lossy-bounded (C6). This producer reads the following.
//   - The board outline, from the step's profile.
//   - The layer table, and the physical stack with each layer's thickness, material and electrical
//     values from its attrlist and the board's thickness (agni 1592). A dielectric is a row of the
//     stack alone.
//   - Component placements with their pads. Each pad's shape and size come from the copper feature
//     eda/data ties to its toeprint, and its drill from the drill layer. A feature's angle is the
//     pad's on the board, so the reader subtracts the part's to keep it in the footprint's frame
//     (geomath.PadLocalAngle, agni 1407). A chamfered_rect symbol's cut and corners are the pad's
//     chamfer (agni 2095).
//   - Routed copper, as lines and arcs, grouped by the net eda/data assigns each feature. An arc
//     keeps its curve as a mid point (agni 1358); a full circle becomes two half arcs.
//   - Vias, each a drill hit and its copper lands. A mask flash the via's subnet names leaves the
//     via open on that side (agni issue 2231).
//   - Each pin's mask and paste windows, from the flashes eda/data ties to its toeprint (agni issue
//     2231). geomath.TakeWindow states a window as the pad's margin where it can, and any other
//     window, and every window of a pin with no copper, is an opening at its own size.
//   - An oval drill symbol as a slot, its width in drill and its length and angle in drill_slot
//     (agni 2068). A slot with no copper is a pad of the slot's own shape.
//   - Each pin's and via's lands on every copper layer, as padstacks (agni 1356). ODB++ names no
//     padstack, so one is a set of lands, and a land the job leaves out, as Allegro leaves out a
//     pad nothing on its layer joins, is not in it.
//   - Copper surfaces on a net, as copper shapes. Each island keeps its outline and its holes
//     (agni 1357). A negative feature, which cuts a surface drawn before it, is dropped.
//   - Silkscreen and fabrication lines and text.
//   - Each DOCUMENT layer's lines and text, in either context, on a documentation row named by
//     boardlayer.DocName (agni issue 2079). ODB++ types an assembly drawing, a drill drawing and a
//     note all DOCUMENT, so the layer's name gives its kind and side. A KiCad-written job's
//     DOCUMENT layers are KiCad's own user, fab and courtyard layers, and stay unread.
//   - Each package's outline, placed on its part as a fab graphic, and each part's .comp_height
//     (agni 1656). A package whose pins miss the part's pads draws no outline.
//
// A pad drawn by a user symbol or as a surface is kept as its extent with the shape "custom", not
// its outline. Negative features and barcodes are dropped. Coordinates are integer nanometres
// (unit_nm=1).
//
// Layers are renamed into the contract's KiCad-style vocabulary. The first copper layer is F.Cu, the
// last B.Cu, and inner ones In1.Cu upward. The silkscreen, mask and paste on each side are F./B.SilkS,
// .Mask and .Paste. So the format-neutral renderer and the board rules read an ODB++ board as they
// read every other one.
func ReadBoardGeometry(fsys fs.FS, sourceFile string) (*geom.BoardGeometry, error) {
	p, err := parseJob(fsys)
	if err != nil {
		return nil, err
	}
	return p.toBoard(sourceFile)
}

// netRef names the net eda/data puts a feature on, and the kind of subnet the feature belongs to.
type netRef struct {
	net string
	typ string
}

type boardBuilder struct {
	p        *parsedJob
	src      string
	names    map[string]string // upper-cased matrix name -> contract layer name
	byUpper  map[string]matrixLayer
	features map[string]*featuresFile // upper-cased matrix name -> parsed features
	featNet  map[string]map[int]netRef
	drills   map[[2]int64]drillHit       // drill hits by micron position, built by drillAt
	pads     map[string]map[[2]int64]int // copper pads by layer and micron position, built by padAt
	users    map[string]symbolShape
	g        *geom.BoardGeometry
	// stackIDs holds each padstack entry's id by its lands, so pins and vias with the same lands
	// share one entry (agni 1356).
	stackIDs map[string]string
}

func (p *parsedJob) toBoard(src string) (*geom.BoardGeometry, error) {
	b := &boardBuilder{
		p: p, src: src,
		names:    layerNames(p.matrix, p.kicadWritten()),
		byUpper:  map[string]matrixLayer{},
		features: map[string]*featuresFile{},
		featNet:  map[string]map[int]netRef{},
		stackIDs: map[string]string{},
		g:        &geom.BoardGeometry{DesignRef: p.jobName(src), UnitNm: 1, ReadNotes: p.notes, Prov: &geom.Provenance{SourceFile: src}},
	}
	for _, l := range p.matrix.layers {
		b.byUpper[strings.ToUpper(l.name)] = l
	}
	b.indexNets()
	for _, l := range p.matrix.layers {
		if l.context != "BOARD" || l.typ == "COMPONENT" || l.typ == "DIELECTRIC" {
			continue
		}
		kind := strings.ToLower(l.typ)
		if l.isCopper() {
			kind = "signal"
		}
		b.g.Layers = append(b.g.Layers, &geom.BoardLayer{Number: num.Int32(l.row), Name: b.names[strings.ToUpper(l.name)], Kind: kind})
	}
	stack, err := b.stackup()
	if err != nil {
		return nil, err
	}
	b.g.Stackup = stack
	if err := b.outline(); err != nil {
		return nil, err
	}
	if err := b.placements(); err != nil {
		return nil, err
	}
	if err := b.copper(); err != nil {
		return nil, err
	}
	if err := b.artwork(); err != nil {
		return nil, err
	}
	return b.g, nil
}

// indexNets records the net of every feature eda/data names.
func (b *boardBuilder) indexNets() {
	for _, n := range b.p.eda.nets {
		name := n.name
		if name == noNet {
			name = ""
		}
		for _, s := range n.subnets {
			for _, f := range s.fids {
				layer := b.edaLayer(f.layer)
				if layer == "" {
					continue
				}
				m := b.featNet[layer]
				if m == nil {
					m = map[int]netRef{}
					b.featNet[layer] = m
				}
				m[f.feat] = netRef{net: name, typ: s.typ}
			}
		}
	}
}

// edaLayer is the upper-cased matrix name of an eda/data LYR entry.
func (b *boardBuilder) edaLayer(i int) string {
	if i < 0 || i >= len(b.p.eda.layers) {
		return ""
	}
	return strings.ToUpper(b.p.eda.layers[i])
}

// layerFeatures parses one layer's features file the first time it is asked for. A layer with no
// file has no features.
func (b *boardBuilder) layerFeatures(upper string) (*featuresFile, error) {
	if ff, ok := b.features[upper]; ok {
		return ff, nil
	}
	if b.p.odx != nil {
		ff := b.p.odx.layers[upper]
		if ff == nil {
			ff = &featuresFile{}
		}
		b.features[upper] = ff
		return ff, nil
	}
	raw, err := b.p.readOptional(b.p.layerFile(upper, "features"))
	if err != nil {
		return nil, err
	}
	ff := &featuresFile{}
	if raw != nil {
		if ff, err = parseFeatures(raw); err != nil {
			return nil, fmt.Errorf("%s: %w", strings.ToLower(upper), err)
		}
	}
	b.features[upper] = ff
	return ff, nil
}

// symbol reads what a feature's symbol says about its copper. If the standard set does not know a
// name, it is a user symbol. The job draws it under symbols/<name>/, and it takes the extent of what
// it draws.
func (b *boardBuilder) symbol(ff *featuresFile, i int) symbolShape {
	if i < 0 || i >= len(ff.symbols) {
		return symbolShape{}
	}
	s := parseSymbol(ff.symbols[i])
	if s.w == 0 && s.h == 0 && s.shape == ff.symbols[i].name {
		return b.userSymbol(ff.symbols[i].name)
	}
	return s
}

// userSymbol reads a job's own symbol and sizes it by the box around everything it draws. That box
// includes a line's or arc's stroke and a pad's symbol. If the job does not define the symbol, it
// keeps its name and no size.
func (b *boardBuilder) userSymbol(name string) symbolShape {
	if s, ok := b.users[name]; ok {
		return s
	}
	if b.users == nil {
		b.users = map[string]symbolShape{}
	}
	out := symbolShape{shape: name}
	if ff := b.userFeatures(name); ff != nil {
		var pts []pt
		for i := range ff.features {
			f := &ff.features[i]
			half := int64(0)
			if f.sym >= 0 && f.sym < len(ff.symbols) {
				if s := parseSymbol(ff.symbols[f.sym]); s.w > 0 || s.h > 0 {
					half = max(s.w, s.h) / 2
				}
			}
			switch f.kind {
			case featLine, featArc:
				for _, p := range []pt{f.a, f.b} {
					pts = append(pts, pt{p.x - half, p.y - half}, pt{p.x + half, p.y + half})
				}
			case featPad:
				pts = append(pts, pt{f.a.x - half, f.a.y - half}, pt{f.a.x + half, f.a.y + half})
			case featSurface:
				for _, isl := range f.islands {
					for _, c := range isl {
						pts = append(pts, c.pts...)
					}
				}
			}
		}
		if w, h := extent(pts); w > 0 || h > 0 {
			out = symbolShape{w: w, h: h, shape: "custom"}
		}
	}
	b.users[name] = out
	return out
}

// userFeatures returns the features a user symbol draws, or nil when the job does not define it.
func (b *boardBuilder) userFeatures(name string) *featuresFile {
	if b.p.odx != nil {
		return b.p.odx.symbols[strings.ToLower(name)]
	}
	raw, err := b.p.readOptional(path.Join("symbols", strings.ToLower(name), "features"))
	if err != nil || raw == nil {
		return nil
	}
	ff, err := parseFeatures(raw)
	if err != nil {
		return nil
	}
	return ff
}

func (b *boardBuilder) outline() error {
	ff := &featuresFile{}
	if b.p.odx != nil {
		if b.p.odx.profile != nil {
			ff = b.p.odx.profile
		}
	} else {
		raw, err := b.p.readOptional(b.p.stepFile("profile"))
		if err != nil || raw == nil {
			return err
		}
		if ff, err = parseFeatures(raw); err != nil {
			return fmt.Errorf("profile: %w", err)
		}
	}
	out := &geom.BoardOutline{}
	for _, f := range ff.features {
		for _, isl := range f.islands {
			for _, c := range isl {
				out.Paths = append(out.Paths, closedPolyline(c.pts))
			}
		}
	}
	if len(out.Paths) > 0 {
		b.g.Outline = out
	}
	return nil
}

// placements builds each component's placement. It reads the pads off the copper eda/data ties to
// each toeprint.
func (b *boardBuilder) placements() error {
	pads := map[string]map[[2]int][]fid{} // side letter -> (component, toeprint) -> features
	for _, n := range b.p.eda.nets {
		for _, s := range n.subnets {
			if s.typ != "TOP" {
				continue
			}
			if pads[s.side] == nil {
				pads[s.side] = map[[2]int][]fid{}
			}
			key := [2]int{s.comp, s.toep}
			pads[s.side][key] = append(pads[s.side][key], s.fids...)
		}
	}
	for si, comps := range b.p.sides {
		letter := "T"
		sideLayer := "F.Cu"
		if !b.p.sideTop[si] {
			letter, sideLayer = "B", "B.Cu"
		}
		for ci := range comps {
			c := &comps[ci]
			if skipRefDes(c.ref) {
				continue
			}
			rot := normDeg(-c.rot)
			pl := &geom.ComponentPlacement{
				RefDes:      c.ref,
				At:          &geom.Point{X: c.at.x, Y: c.at.y},
				RotationDeg: rot,
				Layer:       sideLayer,
				Mirror:      c.back,
				Prov:        &geom.Provenance{SourceFile: b.src, SourceId: c.ref},
			}
			var pkg *edaPkg
			if c.pkg >= 0 && c.pkg < len(b.p.eda.pkgs) {
				pkg = &b.p.eda.pkgs[c.pkg]
			}
			for ti, t := range c.pins {
				pad := &geom.Pad{Number: t.name, At: localOffset(c.at, t.at, rot, c.back), Net: b.p.eda.netName(t.net)}
				through := pkg != nil && t.num >= 0 && t.num < len(pkg.pins) && pkg.pins[t.num].typ == "T"
				lands := map[string]*geom.PadShape{}
				others, windows, err := b.padShape(pad, pads[letter][[2]int{ci, ti}], sideLayer, t.at, &through, lands)
				if err != nil {
					return err
				}
				// The windows are held to the land in the board's frame, before the pad turns into
				// the footprint's.
				opens := b.applyWindows(pad, windows, t.at)
				for _, o := range opens {
					o.At = localOffset(c.at, o.at, rot, c.back)
					o.RotationDeg = geomath.PadLocalAngle(pl, o.RotationDeg)
					pl.Openings = append(pl.Openings, o.Pad)
				}
				// A feature's angle is the pad's on the board, and the contract keeps it in the
				// footprint's frame (agni 1407).
				pad.RotationDeg = geomath.PadLocalAngle(pl, pad.RotationDeg)
				// The features draw the board, and the contract's placement mirrors a back part's
				// pads, so their cut corners swap left and right first (agni 2095).
				if pl.Mirror {
					pad.Chamfer = geomath.MirrorChamfer(pad.Chamfer)
					for _, land := range lands {
						land.Chamfer = geomath.MirrorChamfer(land.Chamfer)
					}
				}
				// A slot's angle is read on the board too, and the contract keeps it in the pad's
				// own frame (agni 2068).
				if sl := pad.GetDrillSlot(); sl != nil {
					sl.RotationDeg = normDeg(geomath.PadLocalAngle(pl, sl.RotationDeg) - pad.RotationDeg)
				}
				pad.Padstack = b.stackEntry(lands)
				switch {
				case through:
					pad.Layers = append([]string{"*.Cu"}, pad.Layers...)
				case pad.Shape != "":
					pad.Layers = append([]string{sideLayer}, pad.Layers...)
				case len(opens) > 0:
					// No copper and no hole. The toeprint's only features are paste or mask
					// openings, which openings holds at their own size, as the KiCad reader does
					// (agni issue 2231).
					continue
				default:
					// No copper, no hole and no window the reader could size. The pad is drawn
					// on the layers its features name.
					pad.Layers = others
				}
				pl.Pads = append(pl.Pads, pad)
			}
			if c.height >= 0 {
				h := c.height
				pl.Height = &h
			}
			if pkg != nil {
				b.packageOutline(pl, c, pkg)
			}
			b.g.Placements = append(b.g.Placements, pl)
		}
	}
	return nil
}

// padShape fills a pad's shape, size, rotation and drill from the features eda/data ties to its
// toeprint. It prefers the land on the component's own side. A land drawn as a surface takes its
// outline's extent, as KiCad's custom pads are. A drill hit makes the pad through-hole whatever the
// package said. eda/data may not tie a drill hit to the pin, as for a non-plated hole on a drill
// layer of its own. For a through-hole or copperless pad, padShape then finds the hit by the pin's
// position.
func (b *boardBuilder) padShape(pad *geom.Pad, fids []fid, sideLayer string, at pt, through *bool, lands map[string]*geom.PadShape) (others []string, windows []padWindow, err error) {
	var best, surface *feature
	var bestFF *featuresFile
	for _, f := range fids {
		upper := b.edaLayer(f.layer)
		ml, ok := b.byUpper[upper]
		if !ok {
			continue
		}
		ff, err := b.layerFeatures(upper)
		if err != nil {
			return nil, nil, err
		}
		if f.feat < 0 || f.feat >= len(ff.features) {
			continue
		}
		feat := &ff.features[f.feat]
		if !ml.isCopper() && ml.typ != "DRILL" && f.typ != 'H' && !slices.Contains(others, b.names[upper]) {
			others = append(others, b.names[upper])
		}
		if (ml.typ == "SOLDER_MASK" || ml.typ == "SOLDER_PASTE") && feat.kind == featPad && feat.positive {
			windows = append(windows, padWindow{layer: b.names[upper], sym: b.symbol(ff, feat.sym).mirrored(feat.mirror), at: feat.a, rot: feat.rot, mirror: feat.mirror})
		}
		switch {
		case ml.typ == "DRILL" || f.typ == 'H':
			pad.Drill, pad.DrillSlot = b.symbol(ff, feat.sym).drill(feat.rot, feat.mirror)
			*through = true
		case ml.isCopper() && feat.kind == featPad:
			if best == nil || b.names[upper] == sideLayer {
				best, bestFF = feat, ff
			}
			b.addLand(lands, b.names[upper], b.symbol(ff, feat.sym).mirrored(feat.mirror))
		case ml.isCopper() && feat.kind == featSurface:
			if surface == nil || b.names[upper] == sideLayer {
				surface = feat
			}
		}
	}
	bare := best == nil && surface == nil
	if bare && len(fids) == 0 {
		// eda/data names nothing for this toeprint. Altium writes that when several pins share a
		// name, as every SH pin of a shield points at the first. The pad takes the land at the
		// pin's position. A toeprint that names only paste or mask features is a stencil or mask
		// opening and takes no copper. Otherwise a paste window over a thermal pad would take the
		// pad's copper.
		f, ff, err := b.padAt(sideLayer, at)
		if err != nil {
			return nil, nil, err
		}
		best, bestFF = f, ff
		if best == nil {
			// eda/data ties this custom land to no pin. KiCad's mounting pads on no net do this,
			// since their subnets name only their paste openings. The pad takes the smallest
			// copper surface on no net around the pin.
			if surface, err = b.surfaceAround(sideLayer, at); err != nil {
				return nil, nil, err
			}
		}
	}
	// A pad takes a drill by position only if the package calls it through-hole, or if it has no
	// copper at all, as a non-plated hole has. Otherwise an SMD land under a via-in-pad would take
	// the via's drill.
	if pad.Drill == 0 && (*through || (bare && best == nil)) {
		d, err := b.drillAt(at)
		if err != nil {
			return nil, nil, err
		}
		if d.d > 0 {
			pad.Drill, pad.DrillSlot, *through = d.d, d.slot(), true
		}
	}
	switch {
	case best != nil:
		s := b.symbol(bestFF, best.sym).mirrored(best.mirror)
		pad.Shape = s.shape
		pad.Size = &geom.Point{X: s.w, Y: s.h}
		pad.Chamfer = s.chamfer
		// The feature turns its symbol clockwise and then mirrors it in x. A mirror after a
		// clockwise turn is the mirrored symbol turned counter-clockwise by the same angle.
		pad.RotationDeg = normDeg(-best.rot)
		if best.mirror {
			pad.RotationDeg = normDeg(best.rot)
		}
	case surface != nil:
		w, h := islandsExtent(surface.islands)
		pad.Shape = "custom"
		pad.Size = &geom.Point{X: w, Y: h}
	case pad.Drill > 0 && pad.DrillSlot != nil:
		// A slot with no copper is a non-plated slot. The pad is the slot's own stadium, turned to
		// the slot's angle on the board, which placements turns into each frame.
		pad.Shape = "oval"
		pad.Size = &geom.Point{X: pad.DrillSlot.Length, Y: pad.Drill}
		pad.RotationDeg = pad.DrillSlot.RotationDeg
	case pad.Drill > 0:
		// A hole with no copper is a non-plated hole.
		pad.Shape = "circle"
		pad.Size = &geom.Point{X: pad.Drill, Y: pad.Drill}
	}
	return others, windows, nil
}

// drillHit is a drill hit's hole: its diameter, a slot's width, and for a slot its length and its
// angle on the board.
type drillHit struct {
	d, length int64
	deg       float64
}

// slot returns a new DrillSlot for a slotted hit, or nil for a round one. Each pad gets its own,
// since placements turns it into the pad's frame.
func (h drillHit) slot() *geom.DrillSlot {
	if h.length == 0 {
		return nil
	}
	return &geom.DrillSlot{Length: h.length, RotationDeg: h.deg}
}

// drillAt returns the drill hit on any drill layer at p, to the micron, or a zero hit when there is
// none. It builds the index on the first call.
func (b *boardBuilder) drillAt(p pt) (drillHit, error) {
	if b.drills == nil {
		b.drills = map[[2]int64]drillHit{}
		for _, l := range b.p.matrix.layers {
			if l.typ != "DRILL" {
				continue
			}
			ff, err := b.layerFeatures(strings.ToUpper(l.name))
			if err != nil {
				return drillHit{}, err
			}
			for i := range ff.features {
				f := &ff.features[i]
				if f.kind == featPad {
					d, sl := b.symbol(ff, f.sym).drill(f.rot, f.mirror)
					b.drills[micron(f.a)] = drillHit{d: d, length: sl.GetLength(), deg: sl.GetRotationDeg()}
				}
			}
		}
	}
	k := micron(p)
	for dx := int64(-1); dx <= 1; dx++ {
		for dy := int64(-1); dy <= 1; dy++ {
			if d, ok := b.drills[[2]int64{k[0] + dx, k[1] + dy}]; ok {
				return d, nil
			}
		}
	}
	return drillHit{}, nil
}

// padAt returns the copper pad feature at p, to the micron, or nil when there is none. It looks on
// the copper layer whose contract name is layer. It builds each layer's index on the first call for
// that layer.
func (b *boardBuilder) padAt(layer string, p pt) (*feature, *featuresFile, error) {
	var upper string
	for u, n := range b.names {
		if n == layer && b.byUpper[u].isCopper() {
			upper = u
		}
	}
	if upper == "" {
		return nil, nil, nil
	}
	ff, err := b.layerFeatures(upper)
	if err != nil {
		return nil, nil, err
	}
	if b.pads == nil {
		b.pads = map[string]map[[2]int64]int{}
	}
	idx := b.pads[upper]
	if idx == nil {
		idx = map[[2]int64]int{}
		for i := range ff.features {
			if f := &ff.features[i]; f.kind == featPad && f.positive {
				idx[micron(f.a)] = i
			}
		}
		b.pads[upper] = idx
	}
	k := micron(p)
	for dx := int64(-1); dx <= 1; dx++ {
		for dy := int64(-1); dy <= 1; dy++ {
			if i, ok := idx[[2]int64{k[0] + dx, k[1] + dy}]; ok {
				return &ff.features[i], ff, nil
			}
		}
	}
	return nil, nil, nil
}

// surfaceAround returns the smallest positive surface on the named copper layer that meets two
// tests. Its outline's box holds p, and eda/data puts it on no net. It returns nil when there is
// none. A surface on a net is a pour or a route, never a part's land. So a ground pour under a pad
// is never taken for the pad.
func (b *boardBuilder) surfaceAround(layer string, p pt) (*feature, error) {
	var upper string
	for u, n := range b.names {
		if n == layer && b.byUpper[u].isCopper() {
			upper = u
		}
	}
	if upper == "" {
		return nil, nil
	}
	ff, err := b.layerFeatures(upper)
	if err != nil {
		return nil, err
	}
	var best *feature
	var bestArea float64
	for i := range ff.features {
		f := &ff.features[i]
		if f.kind != featSurface || !f.positive {
			continue
		}
		if ref, ok := b.featNet[upper][i]; ok && ref.net != "" {
			continue
		}
		var pts []pt
		for _, isl := range f.islands {
			for _, c := range isl {
				pts = append(pts, c.pts...)
			}
		}
		if len(pts) == 0 {
			continue
		}
		minX, maxX, minY, maxY := pts[0].x, pts[0].x, pts[0].y, pts[0].y
		for _, q := range pts[1:] {
			minX, maxX = min(minX, q.x), max(maxX, q.x)
			minY, maxY = min(minY, q.y), max(maxY, q.y)
		}
		if p.x < minX || p.x > maxX || p.y < minY || p.y > maxY {
			continue
		}
		if area := float64(maxX-minX) * float64(maxY-minY); best == nil || area < bestArea {
			best, bestArea = f, area
		}
	}
	return best, nil
}

func micron(p pt) [2]int64 {
	return [2]int64{int64(math.Round(float64(p.x) / 1000)), int64(math.Round(float64(p.y) / 1000))}
}

// islandsExtent is the width and height of the box around a surface's outlines.
func islandsExtent(islands [][]contour) (int64, int64) {
	var pts []pt
	for _, isl := range islands {
		for _, c := range isl {
			pts = append(pts, c.pts...)
		}
	}
	return extent(pts)
}

func extent(pts []pt) (int64, int64) {
	if len(pts) == 0 {
		return 0, 0
	}
	minX, maxX, minY, maxY := pts[0].x, pts[0].x, pts[0].y, pts[0].y
	for _, p := range pts[1:] {
		minX, maxX = min(minX, p.x), max(maxX, p.x)
		minY, maxY = min(minY, p.y), max(maxY, p.y)
	}
	return maxX - minX, maxY - minY
}

// copper groups each copper layer's lines and arcs by net, and builds the vias and zones.
func (b *boardBuilder) copper() error {
	byNet := map[string]*geom.NetCopper{}
	get := func(name string) *geom.NetCopper {
		nc := byNet[name]
		if nc == nil {
			nc = &geom.NetCopper{Net: name}
			byNet[name] = nc
		}
		return nc
	}
	for _, l := range b.p.matrix.layers {
		if !l.isCopper() {
			continue
		}
		upper := strings.ToUpper(l.name)
		ff, err := b.layerFeatures(upper)
		if err != nil {
			return err
		}
		layer := b.names[upper]
		nets := b.featNet[upper]
		for i := range ff.features {
			f := &ff.features[i]
			ref, onNet := nets[i]
			if !f.positive || !onNet || ref.typ == "TOP" || ref.typ == "VIA" {
				continue
			}
			switch f.kind {
			case featLine:
				nc := get(ref.net)
				nc.Segments = append(nc.Segments, &geom.TrackSegment{A: gp(f.a), B: gp(f.b), Width: b.symbol(ff, f.sym).width(), Layer: layer})
			case featArc:
				nc := get(ref.net)
				w := b.symbol(ff, f.sym).width()
				for _, a := range geomath.CenterArc(float64(f.a.x), float64(f.a.y), float64(f.b.x), float64(f.b.y),
					float64(f.center.x), float64(f.center.y), f.cw) {
					nc.Segments = append(nc.Segments, &geom.TrackSegment{A: arcPoint(a.S), Mid: arcPoint(a.M), B: arcPoint(a.E), Width: w, Layer: layer})
				}
			case featSurface:
				// A surface is copper as etched, so each island is a copper shape with its holes
				// (agni 1357).
				for _, isl := range f.islands {
					if len(isl) == 0 {
						continue
					}
					sh := b.copperShape(upper, layer, isl)
					nc := get(ref.net)
					nc.Shapes = append(nc.Shapes, sh)
				}
			}
		}
	}
	if err := b.vias(get); err != nil {
		return err
	}
	for _, n := range b.p.eda.nets {
		name := n.name
		if name == noNet {
			name = ""
		}
		if nc := byNet[name]; nc != nil {
			b.g.Nets = append(b.g.Nets, nc)
			delete(byNet, name)
		}
	}
	return nil
}

// copperShape is one island of a copper surface as a shape with its holes. KiCad's export writes a
// plane fill as one outline that reaches each clearance through a zero-width slit, with no hole
// contours, so the outline goes through geomath.Unslit and its holes come back as holes (agni 2014).
// An outline whose slits do not split into an outline around holes stays as written, with a read
// note.
func (b *boardBuilder) copperShape(upper, layer string, isl []contour) *geom.CopperShape {
	outline := isl[0].pts
	var holes [][]pt
	ring := make([][2]int64, len(outline))
	for i, p := range outline {
		ring[i] = [2]int64{p.x, p.y}
	}
	outer, rebuilt, err := geomath.Unslit(ring)
	if err != nil {
		b.g.ReadNotes = append(b.g.ReadNotes, &geom.ReadNote{File: b.p.layerFile(upper, "features"), Field: "surface", Reason: err.Error()})
	} else if len(rebuilt) > 0 {
		outline = toPts(outer)
		for _, h := range rebuilt {
			holes = append(holes, toPts(h))
		}
	}
	sh := &geom.CopperShape{Layer: layer, Outline: closedPolyline(outline)}
	for _, h := range isl[1:] {
		sh.Holes = append(sh.Holes, closedPolyline(h.pts))
	}
	for _, h := range holes {
		sh.Holes = append(sh.Holes, closedPolyline(h))
	}
	return sh
}

func toPts(r [][2]int64) []pt {
	out := make([]pt, len(r))
	for i, p := range r {
		out[i] = pt{p[0], p[1]}
	}
	return out
}

// vias builds one Via per VIA subnet. Each sits at its drill hit and is drilled to the hit's size.
// Its land is the widest copper pad under it, and it spans the drill layer's start and end.
//
// A via on no net may have no subnet at all: Altium's export drills it and marks the hit as a via,
// and lists nothing for it in eda/data. So a drill hit marked via that no subnet claims becomes a
// via on no net too (agni issue 1392).
func (b *boardBuilder) vias(get func(string) *geom.NetCopper) error {
	claimed := map[string]map[int]bool{}
	for _, n := range b.p.eda.nets {
		name := n.name
		if name == noNet {
			name = ""
		}
		for _, s := range n.subnets {
			if s.typ != "VIA" {
				continue
			}
			v := &geom.Via{}
			have := false
			lands := map[string]*geom.PadShape{}
			// A mask flash the via's subnet names leaves the via open on that side (agni issue
			// 2231). maskW is the widest one.
			var maskW int64
			for _, f := range s.fids {
				upper := b.edaLayer(f.layer)
				ml, ok := b.byUpper[upper]
				if !ok {
					continue
				}
				ff, err := b.layerFeatures(upper)
				if err != nil {
					return err
				}
				if f.feat < 0 || f.feat >= len(ff.features) {
					continue
				}
				feat := &ff.features[f.feat]
				w := b.symbol(ff, feat.sym).width()
				switch {
				case ml.typ == "DRILL" || f.typ == 'H':
					if claimed[upper] == nil {
						claimed[upper] = map[int]bool{}
					}
					claimed[upper][f.feat] = true
					// A via's hole is its width, as a pad's is. width() would give an oval's
					// long side (agni 2068).
					v.Drill, v.DrillSlot = b.symbol(ff, feat.sym).drill(feat.rot, feat.mirror)
					v.At, have = gp(feat.a), true
					v.LayerFrom = b.names[strings.ToUpper(ml.startName)]
					v.LayerTo = b.names[strings.ToUpper(ml.endName)]
				case ml.isCopper() && feat.kind == featPad:
					if v.At == nil {
						v.At = gp(feat.a)
					}
					b.addLand(lands, b.names[upper], b.symbol(ff, feat.sym).mirrored(feat.mirror))
					if w > v.Size {
						v.Size = w
					}
				case ml.typ == "SOLDER_MASK" && feat.kind == featPad && feat.positive && !slices.Contains(v.MaskLayers, b.names[upper]):
					v.MaskLayers = append(v.MaskLayers, b.names[upper])
					maskW = max(maskW, w)
				}
			}
			slices.Sort(v.MaskLayers)
			if m := (maskW - v.Size) / 2; len(v.MaskLayers) > 0 && m != 0 {
				v.MaskMargin = &m
			}
			if !have && v.At == nil {
				continue
			}
			if v.LayerFrom == "" {
				v.LayerFrom, v.LayerTo = "F.Cu", "B.Cu"
			}
			v.Padstack = b.stackEntry(lands)
			nc := get(name)
			nc.Vias = append(nc.Vias, v)
		}
	}
	return b.unclaimedVias(get, claimed)
}

func (b *boardBuilder) unclaimedVias(get func(string) *geom.NetCopper, claimed map[string]map[int]bool) error {
	for _, l := range b.p.matrix.layers {
		if l.typ != "DRILL" {
			continue
		}
		upper := strings.ToUpper(l.name)
		ff, err := b.layerFeatures(upper)
		if err != nil {
			return err
		}
		for i := range ff.features {
			f := &ff.features[i]
			if !f.via || f.kind != featPad || claimed[upper][i] {
				continue
			}
			v := &geom.Via{
				At:        gp(f.a),
				LayerFrom: b.names[strings.ToUpper(l.startName)], LayerTo: b.names[strings.ToUpper(l.endName)],
			}
			v.Drill, v.DrillSlot = b.symbol(ff, f.sym).drill(f.rot, f.mirror)
			if v.LayerFrom == "" {
				v.LayerFrom, v.LayerTo = "F.Cu", "B.Cu"
			}
			pad, pff, err := b.padAt(v.LayerFrom, f.a)
			if err != nil {
				return err
			}
			if pad != nil {
				v.Size = b.symbol(pff, pad.sym).width()
			}
			nc := get("")
			nc.Vias = append(nc.Vias, v)
		}
	}
	return nil
}

// artwork carries the silkscreen, fabrication and documentation layers' lines, arcs, outlines and
// text.
func (b *boardBuilder) artwork() error {
	for _, l := range b.p.matrix.layers {
		upper := strings.ToUpper(l.name)
		layer := b.names[upper]
		drawn := l.context == "BOARD" && drawnArtwork(l, layer)
		if !drawn && (l.typ != "DOCUMENT" || boardlayer.DocKind(layer) == "") {
			continue
		}
		ff, err := b.layerFeatures(upper)
		if err != nil {
			return err
		}
		mirror := strings.HasPrefix(layer, "B.")
		for i := range ff.features {
			f := &ff.features[i]
			if !f.positive {
				continue
			}
			switch f.kind {
			case featLine:
				b.g.Graphics = append(b.g.Graphics, &geom.BoardGraphic{Shape: polyShape([]pt{f.a, f.b}), Layer: layer, Width: b.symbol(ff, f.sym).width()})
			case featArc:
				b.g.Graphics = append(b.g.Graphics, &geom.BoardGraphic{Shape: polyShape(flattenArc(f.a, f.b, f.center, f.cw)), Layer: layer, Width: b.symbol(ff, f.sym).width()})
			case featSurface:
				for _, isl := range f.islands {
					for _, c := range isl {
						b.g.Graphics = append(b.g.Graphics, &geom.BoardGraphic{Shape: &geom.Shape{Kind: geom.Shape_KIND_POLYLINE, Points: closedPolyline(c.pts).Points}, Layer: layer})
					}
				}
			case featText:
				b.g.Texts = append(b.g.Texts, &geom.BoardText{Text: f.text, At: gp(f.a), RotationDeg: normDeg(-f.rot), Height: f.textH, Layer: layer, Mirror: mirror || f.mirror, Kind: "gr"})
			}
		}
	}
	return nil
}

// kicadWritten reports whether KiCad wrote the job, as misc/info's ODB_SOURCE or SAVE_APP says.
func (p *parsedJob) kicadWritten() bool {
	return strings.Contains(p.info["ODB_SOURCE"], "KiCad") || strings.Contains(p.info["SAVE_APP"], "KiCad")
}

// drawnArtwork reports whether the board view draws a non-copper layer. It draws the silkscreen. It
// also draws a document layer that is a fabrication or courtyard drawing, the layers the KiCad board
// reader keeps (agni issue 946).
func drawnArtwork(l matrixLayer, name string) bool {
	if l.typ == "SILK_SCREEN" {
		return true
	}
	if l.typ != "DOCUMENT" {
		return false
	}
	switch name {
	case "F.Fab", "B.Fab", "F.CrtYd", "B.CrtYd":
		return true
	}
	return false
}

// layerNames maps each matrix layer onto the contract's layer vocabulary. The first and last copper
// layers are F.Cu and B.Cu, and the ones between are In1.Cu upward. A silkscreen, mask or paste layer
// takes its side from where it sits in the stack, above the copper or below it. If its name says the
// side, the name wins. A KiCad-produced document layer keeps the KiCad name it was exported from. In
// a job another tool wrote, a document layer is a documentation layer, named by boardlayer.DocName
// with the kind and side its name gives (agni issue 2079). Any other layer keeps the matrix's name.
func layerNames(m *matrix, kicad bool) map[string]string {
	out := map[string]string{}
	var copper []matrixLayer
	for _, l := range m.layers {
		if l.isCopper() {
			copper = append(copper, l)
		}
	}
	first, last := 0, 0
	if len(copper) > 0 {
		first, last = copper[0].row, copper[len(copper)-1].row
	}
	for i, l := range copper {
		name := fmt.Sprintf("In%d.Cu", i)
		switch {
		case i == 0:
			name = "F.Cu"
		case i == len(copper)-1:
			name = "B.Cu"
		}
		out[strings.ToUpper(l.name)] = name
	}
	kicadDoc := map[string]string{
		"F.FAB": "F.Fab", "B.FAB": "B.Fab", "F.COURTYARD": "F.CrtYd", "B.COURTYARD": "B.CrtYd",
		"EDGE.CUTS": "Edge.Cuts", "F.ADHESIVE": "F.Adhes", "B.ADHESIVE": "B.Adhes",
	}
	for _, l := range m.layers {
		upper := strings.ToUpper(l.name)
		if _, done := out[upper]; done {
			continue
		}
		back := l.row > last
		low := strings.ToLower(l.name)
		switch {
		case strings.HasPrefix(low, "f.") || strings.Contains(low, "top"):
			back = false
		case strings.HasPrefix(low, "b.") || strings.Contains(low, "bot"):
			back = true
		case len(copper) > 0 && l.row < first:
			back = false
		}
		side := "F."
		if back {
			side = "B."
		}
		switch l.typ {
		case "SILK_SCREEN":
			out[upper] = side + "SilkS"
		case "SOLDER_MASK":
			out[upper] = side + "Mask"
		case "SOLDER_PASTE":
			out[upper] = side + "Paste"
		case "DOCUMENT":
			if k, ok := kicadDoc[upper]; ok {
				out[upper] = k
			} else if kicad {
				out[upper] = l.name
			} else {
				out[upper] = boardlayer.DocName(boardlayer.DocKindOf(l.name), boardlayer.DocSide(l.name), l.name)
			}
		default:
			if k, ok := kicadDoc[upper]; ok {
				out[upper] = k
			} else {
				out[upper] = l.name
			}
		}
	}
	return out
}

// localOffset turns a pin's board position into a footprint-local offset, which the geom contract
// stores. It inverts world = at + M(R(rot) * offset). So a pad composes back onto exactly the point
// the job put it at, whatever angle convention its producer used.
func localOffset(at, world pt, rotDeg float64, mirror bool) *geom.Point {
	dx, dy := float64(world.x-at.x), float64(world.y-at.y)
	if mirror {
		dx = -dx
	}
	rad := -rotDeg * math.Pi / 180
	cos, sin := math.Cos(rad), math.Sin(rad)
	return &geom.Point{X: int64(math.Round(cos*dx - sin*dy)), Y: int64(math.Round(sin*dx + cos*dy))}
}

// normDeg folds an angle into (-180, 180].
func normDeg(d float64) float64 {
	d = math.Mod(d, 360)
	if d > 180 {
		d -= 360
	}
	if d <= -180 {
		d += 360
	}
	if d == 0 {
		return 0
	}
	return d
}

// packageOutline places each ring of a package's outline on the board as a fab graphic of the part
// (agni 1656), as the IPC-2581 reader composes a package's Outline. The stack view stands a part's
// block on its fab outline when the part has no courtyard.
//
// Tools disagree on a back part's package frame. Altium and Allegro mark a back part N and draw its
// package from the top, so the reader flips it. KiCad marks it M and draws its package already
// flipped. So the package flips when the part is on the back or marked M, and not both. A package
// whose pins miss the part's own pads draws no outline, as when KiCad gives two footprints that
// differ one package name.
func (b *boardBuilder) packageOutline(pl *geom.ComponentPlacement, c *component, pkg *edaPkg) {
	if len(pkg.outline) == 0 {
		return
	}
	mirror := packageFlips(c)
	if !packageFitsPads(c, pkg, pl.GetRotationDeg(), mirror) {
		return
	}
	layer := "F.Fab"
	if c.back {
		layer = "B.Fab"
	}
	for _, ring := range pkg.outline {
		s := &geom.Shape{Kind: geom.Shape_KIND_POLYLINE}
		for _, p := range closedPolyline(ring).GetPoints() {
			s.Points = append(s.Points, geomath.ComposePlacement(pl.GetAt(), pl.GetRotationDeg(), mirror, p))
		}
		b.g.Graphics = append(b.g.Graphics, &geom.BoardGraphic{RefDes: pl.GetRefDes(), Layer: layer, Shape: s})
	}
}

// packageFlips says whether a part's package flips onto the board: when the part is on the back or
// marked M, and not both.
func packageFlips(c *component) bool { return c.back != c.mirror }

// pinSlack is how far a package pin may sit from its toeprint, in nanometres, and still be the same
// place. The package and the toeprint each round to the file's precision.
const pinSlack = 5_000

// packageFitsPads reports whether every one of a part's toeprints sits on its package pin, with the
// package turned by rotDeg and flipped when mirror is set. A part with no pin to check fits nothing.
func packageFitsPads(c *component, pkg *edaPkg, rotDeg float64, mirror bool) bool {
	checked := 0
	for _, tp := range c.pins {
		if tp.num < 0 || tp.num >= len(pkg.pins) {
			return false
		}
		want := pkg.pins[tp.num].at
		got := localOffset(c.at, tp.at, rotDeg, mirror)
		if absNm(got.GetX()-want.x) > pinSlack || absNm(got.GetY()-want.y) > pinSlack {
			return false
		}
		checked++
	}
	return checked > 0
}

func absNm(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func gp(p pt) *geom.Point { return &geom.Point{X: p.x, Y: p.y} }

func arcPoint(p [2]float64) *geom.Point {
	return &geom.Point{X: int64(math.Round(p[0])), Y: int64(math.Round(p[1]))}
}

func polyShape(pts []pt) *geom.Shape {
	s := &geom.Shape{Kind: geom.Shape_KIND_POLYLINE}
	for _, p := range pts {
		s.Points = append(s.Points, gp(p))
	}
	return s
}

// closedPolyline returns a contour's points. If the contour does not already close itself, it
// repeats the first point at the end.
func closedPolyline(pts []pt) *geom.Polyline {
	pl := &geom.Polyline{}
	for _, p := range pts {
		pl.Points = append(pl.Points, gp(p))
	}
	if n := len(pts); n > 1 && pts[0] != pts[n-1] {
		pl.Points = append(pl.Points, gp(pts[0]))
	}
	return pl
}

// addLand records a pin's or via's land on one copper layer. The first land on a layer stands.
func (b *boardBuilder) addLand(lands map[string]*geom.PadShape, layer string, s symbolShape) {
	if lands == nil || layer == "" || lands[layer] != nil || s.shape == "" {
		return
	}
	lands[layer] = &geom.PadShape{Shape: s.shape, Size: &geom.Point{X: s.w, Y: s.h}, Chamfer: s.chamfer}
}

// stackEntry finds or writes the padstack entry for a pin's or via's lands, and returns its id
// (agni 1356). ODB++ has no padstacks, only each layer's features, so an entry is a set of lands,
// numbered in the order the job first uses it, and it carries no name. The lands are already on
// the layers the part sits on, so a bottom part's set is an entry of its own.
func (b *boardBuilder) stackEntry(lands map[string]*geom.PadShape) string {
	if len(lands) == 0 {
		return ""
	}
	var layers []*geom.PadstackLayer
	var sig strings.Builder
	for _, l := range b.g.Layers {
		if land := lands[l.Name]; land != nil && l.Kind == "signal" {
			layers = append(layers, &geom.PadstackLayer{Layer: l.Name, Pad: land})
			fmt.Fprintf(&sig, "%s %s %d %d %v %v;", l.Name, land.Shape, land.Size.X, land.Size.Y, land.Chamfer.GetRatio(), land.Chamfer.GetCorners())
		}
	}
	if len(layers) == 0 {
		return ""
	}
	if id, ok := b.stackIDs[sig.String()]; ok {
		return id
	}
	id := fmt.Sprintf("padstack-%d", len(b.stackIDs)+1)
	b.stackIDs[sig.String()] = id
	b.g.Padstacks = append(b.g.Padstacks, &geom.Padstack{Id: id, Layers: layers})
	return id
}

// padWindow is one mask or paste feature eda/data ties to a pin, in the board's frame: its layer's
// contract name, its symbol, its centre, and its clockwise turn and mirror as the file writes them.
type padWindow struct {
	layer  string
	sym    symbolShape
	at     pt
	rot    float64
	mirror bool
}

// openingAt is a window kept at its own size, with its centre on the board until the caller moves it
// into the footprint's frame.
type openingAt struct {
	*geom.Pad
	at pt
}

// applyWindows sets a pad's mask and paste windows from the features eda/data ties to its pin (agni
// issue 2231). A window on the land's centre that geomath.TakeWindow can state as a margin becomes
// one. Any other window, and every window of a pad with no copper, is returned as an opening at its
// own shape and size, as the source states it. pad's shape, size and turn are still in the board's
// frame.
func (b *boardBuilder) applyWindows(pad *geom.Pad, windows []padWindow, at pt) []openingAt {
	var opens []openingAt
	for _, w := range windows {
		if w.sym.shape == "" || w.sym.w <= 0 || w.sym.h <= 0 {
			continue
		}
		turn := normDeg(-w.rot)
		if w.mirror {
			turn = normDeg(w.rot)
		}
		win := &geom.Pad{Number: pad.Number, Shape: w.sym.shape, Size: &geom.Point{X: w.sym.w, Y: w.sym.h}, Chamfer: w.sym.chamfer, RotationDeg: turn, Layers: []string{w.layer}}
		centred := max(w.at.x-at.x, at.x-w.at.x) <= geomath.WindowTolNm && max(w.at.y-at.y, at.y-w.at.y) <= geomath.WindowTolNm
		if centred && geomath.TakeWindow(pad, win, w.layer) {
			continue
		}
		opens = append(opens, openingAt{Pad: win, at: w.at})
	}
	return opens
}
