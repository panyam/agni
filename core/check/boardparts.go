package check

import (
	"context"
	"slices"
	"sync"

	"github.com/panyam/agni/core/diff"
	"github.com/panyam/agni/core/model"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/geomath"
)

// BoardPieces is a parsed board cut into the parts a check reads (agni issue 2302): the net index
// with the zones, one copper part per layer, the drills and the placements. Every net keeps the
// board's own name. A host writes each piece as a part, and a model built WithBoardParts reads them
// back one at a time.
type BoardPieces struct {
	Index      *geom.BoardNetIndex
	Layers     []*geom.BoardLayerCopper // in the order the board first reaches each layer
	Drills     *geom.BoardDrills
	Placements *geom.BoardPlacements
}

// SplitBoard cuts bg into BoardPieces. An arc becomes the chords of geomath.TrackPath, as the eager
// model cuts it, and each chord and shape records its place among its net's pieces, so a net read
// back from several layers comes back in the board's order. A net the board lists twice keeps its
// first place and its last copper, as the eager model keeps it.
func SplitBoard(bg *geom.BoardGeometry) BoardPieces {
	p := BoardPiecesWithoutCopper(bg)
	_ = EachBoardLayerCopper(bg, func(l *geom.BoardLayerCopper) error {
		p.Layers = append(p.Layers, l)
		return nil
	})
	return p
}

// BoardPiecesWithoutCopper is SplitBoard with no Layers: the net index, the drills and the placements.
// They share the board's messages, so they copy no copper.
func BoardPiecesWithoutCopper(bg *geom.BoardGeometry) BoardPieces {
	index, placements := BoardIndexPieces(bg)
	p := BoardPieces{Index: index, Drills: &geom.BoardDrills{}, Placements: placements}
	order, last := netsInOrder(bg)
	for _, name := range order {
		if vias := last[name].GetVias(); len(vias) > 0 {
			p.Drills.Nets = append(p.Drills.Nets, &geom.NetVias{Net: name, Vias: vias})
		}
	}
	return p
}

// EachBoardLayerCopper calls yield with each layer's copper, as SplitBoard's Layers holds it and in
// the same order. It builds one layer at a time, so a host that writes each layer and drops it never
// holds every layer's chords at once (agni issue 2480). It stops at yield's first error and returns
// it.
func EachBoardLayerCopper(bg *geom.BoardGeometry, yield func(*geom.BoardLayerCopper) error) error {
	order, last := netsInOrder(bg)
	// starts holds where each segment's chords start among its net's pieces, so a layer numbers its
	// chords as SplitBoard would without cutting the other layers' arcs again.
	starts := map[string][]uint32{}
	var layers []string
	reached := map[string]bool{}
	reach := func(layer string) {
		if !reached[layer] {
			reached[layer] = true
			layers = append(layers, layer)
		}
	}
	for _, name := range order {
		nc := last[name]
		var seq uint32
		st := make([]uint32, len(nc.GetSegments()))
		for i, s := range nc.GetSegments() {
			reach(s.GetLayer())
			st[i] = seq
			for range len(geomath.TrackPath(s)) - 1 {
				seq++
			}
		}
		starts[name] = st
		for _, sh := range nc.GetShapes() {
			reach(sh.GetLayer())
		}
	}
	for _, layer := range layers {
		l := &geom.BoardLayerCopper{Layer: layer}
		for _, name := range order {
			nc := last[name]
			var lc *geom.LayerNetCopper
			on := func() *geom.LayerNetCopper {
				if lc == nil {
					lc = &geom.LayerNetCopper{Net: name}
					l.Nets = append(l.Nets, lc)
				}
				return lc
			}
			for i, s := range nc.GetSegments() {
				if s.GetLayer() != layer {
					continue
				}
				pts := geomath.TrackPath(s)
				run := geomath.TrackLength(s) / float64(len(pts)-1)
				c := on()
				seq := starts[name][i]
				for j := 1; j < len(pts); j++ {
					c.Segments = append(c.Segments, &geom.AnalysisSegment{A: pts[j-1], B: pts[j], Width: s.GetWidth(), Run: run, Seq: seq})
					seq++
				}
			}
			for i, sh := range nc.GetShapes() {
				if sh.GetLayer() == layer {
					on().Shapes = append(on().Shapes, &geom.AnalysisShape{Shape: sh, Seq: uint32(i)})
				}
			}
		}
		if err := yield(l); err != nil {
			return err
		}
	}
	return nil
}

// netsInOrder lists the board's net names in the order they first appear, with the last copper the
// board lists for each.
func netsInOrder(bg *geom.BoardGeometry) ([]string, map[string]*geom.NetCopper) {
	last := map[string]*geom.NetCopper{}
	var order []string
	for _, nc := range bg.GetNets() {
		if _, seen := last[nc.GetNet()]; !seen {
			order = append(order, nc.GetNet())
		}
		last[nc.GetNet()] = nc
	}
	return order, last
}

// BoardIndexPieces is the part of SplitBoard a board index reads: the net index and the placements.
// It copies no copper, so a host with no parts builds its board index from it cheaply (agni issue
// 2302). A net the board lists twice takes its first place, and the layers and copper of every
// listing.
func BoardIndexPieces(bg *geom.BoardGeometry) (*geom.BoardNetIndex, *geom.BoardPlacements) {
	idx := &geom.BoardNetIndex{Zones: bg.GetZones(), Layers: bg.GetLayers()}
	by := map[string]*geom.BoardNetEntry{}
	for _, nc := range bg.GetNets() {
		e := by[nc.GetNet()]
		if e == nil {
			e = &geom.BoardNetEntry{Net: nc.GetNet()}
			by[nc.GetNet()] = e
			idx.Nets = append(idx.Nets, e)
		}
		reach := func(layer string) {
			if !slices.Contains(e.Layers, layer) {
				e.Layers = append(e.Layers, layer)
			}
		}
		for _, s := range nc.GetSegments() {
			reach(s.GetLayer())
		}
		for _, sh := range nc.GetShapes() {
			reach(sh.GetLayer())
		}
		if len(nc.GetSegments()) > 0 || len(nc.GetVias()) > 0 || len(nc.GetShapes()) > 0 {
			e.Copper = true
		}
	}
	return idx, &geom.BoardPlacements{Placements: bg.GetPlacements()}
}

// BoardPartsSource is where a model built WithBoardParts reads a board's pieces. Layers is the
// layers' kind service, keyed by layer name. The other pieces are one part each per board. Every
// read can fail, and a model never keeps a failed read, so the next read tries again.
type BoardPartsSource struct {
	Index      func(context.Context) (*geom.BoardNetIndex, error)
	Layers     model.Parts[*geom.BoardLayerCopper]
	Drills     func(context.Context) (*geom.BoardDrills, error)
	Placements func(context.Context) (*geom.BoardPlacements, error)
	// Features are the board's features as the measuring tool reads them (render.BoardFeatures).
	Features func(context.Context) ([]*geom.BoardFeature, error)
}

// WithBoardParts attaches the board tier as parts a host fetches when a rule first reads them (agni
// issue 2302), in place of a parsed board. unitsPerMm is the board's, from its catalog. The model
// answers HasBoard true and reads nothing until a rule asks, and its Board answers what WithBoard
// would answer for the board the pieces were cut from.
func WithBoardParts(src BoardPartsSource, unitsPerMm float64) ModelOption {
	return func(m *irModel) {
		m.hasBoard = true
		m.unitsPerMm = unitsPerMm
		m.boardView = &partsBoard{src: src, d: m.d}
	}
}

// PartsFromPieces serves BoardPieces from memory, for a test or a host that cut the board itself.
// features are the board's features in the order the host serves them.
func PartsFromPieces(p BoardPieces, features []*geom.BoardFeature) BoardPartsSource {
	by := map[string]*geom.BoardLayerCopper{}
	for _, l := range p.Layers {
		by[l.GetLayer()] = l
	}
	return BoardPartsSource{
		Index:      func(context.Context) (*geom.BoardNetIndex, error) { return p.Index, nil },
		Layers:     memParts[*geom.BoardLayerCopper]{by: by},
		Drills:     func(context.Context) (*geom.BoardDrills, error) { return p.Drills, nil },
		Placements: func(context.Context) (*geom.BoardPlacements, error) { return p.Placements, nil },
		Features:   func(context.Context) ([]*geom.BoardFeature, error) { return features, nil },
	}
}

// partsBoard is the Board over a board's pieces. It reads the net index and the placements once and
// keeps them, since every net read needs them and both are small. It keeps no layer: the layers'
// kind service decides what stays decoded.
type partsBoard struct {
	src BoardPartsSource
	d   *ir.Design

	mu      sync.Mutex
	index   *boardIndex
	indexOK bool
}

// boardIndex is the net index with the schematic's renames applied, as attachBoard applies them.
type boardIndex struct {
	names   []string            // renamed nets in the order the board first reaches each
	raw     map[string]string   // renamed net to the board's net whose copper it carries, the last
	layers  map[string][]string // the board's net to the layers its copper sits on
	zones   []BoardZone
	rename  func(string) string
	entries []*geom.BoardNetEntry
	rank    map[string]int // renamed net to its place in names
	copper  []string       // the layers any net's copper sits on, in the order the board reaches each
	table   []*geom.BoardLayer
}

func (b *partsBoard) indexOf(ctx context.Context) (*boardIndex, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.indexOK {
		return b.index, nil
	}
	idx, err := b.src.Index(ctx)
	if err != nil {
		return nil, err
	}
	pl, err := b.src.Placements(ctx)
	if err != nil {
		return nil, err
	}
	renames := diff.Views(b.d, &geom.BoardGeometry{Placements: pl.GetPlacements()}).BoardRenames()
	name := func(n string) string {
		if to, ok := renames[n]; ok {
			return to
		}
		return n
	}
	bi := &boardIndex{raw: map[string]string{}, layers: map[string][]string{}, rename: name, entries: idx.GetNets(), rank: map[string]int{}, table: idx.GetLayers()}
	for _, e := range idx.GetNets() {
		to := name(e.GetNet())
		if _, seen := bi.raw[to]; !seen {
			bi.rank[to] = len(bi.names)
			bi.names = append(bi.names, to)
		}
		bi.raw[to] = e.GetNet()
		bi.layers[e.GetNet()] = e.GetLayers()
		for _, l := range e.GetLayers() {
			if !slices.Contains(bi.copper, l) {
				bi.copper = append(bi.copper, l)
			}
		}
	}
	for _, z := range idx.GetZones() {
		bi.zones = append(bi.zones, BoardZone{Net: name(z.GetNet()), Layer: z.GetLayer(), Outline: z.GetOutline().GetPoints()})
	}
	b.index, b.indexOK = bi, true
	return bi, nil
}

func (b *partsBoard) NetNames(ctx context.Context) ([]string, error) {
	bi, err := b.indexOf(ctx)
	if err != nil {
		return nil, err
	}
	return bi.names, nil
}

func (b *partsBoard) Nets(ctx context.Context) ([]BoardNet, error) {
	bi, err := b.indexOf(ctx)
	if err != nil {
		return nil, err
	}
	return b.assemble(ctx, bi, bi.names)
}

func (b *partsBoard) Net(ctx context.Context, name string) (BoardNet, bool, error) {
	bi, err := b.indexOf(ctx)
	if err != nil {
		return BoardNet{}, false, err
	}
	if _, ok := bi.raw[name]; !ok {
		return BoardNet{}, false, nil
	}
	ns, err := b.assemble(ctx, bi, []string{name})
	if err != nil {
		return BoardNet{}, false, err
	}
	return ns[0], true, nil
}

func (b *partsBoard) BatchNets(ctx context.Context, names []string) ([]BoardNet, error) {
	bi, err := b.indexOf(ctx)
	if err != nil {
		return nil, err
	}
	var known []string
	for _, n := range names {
		if _, ok := bi.raw[n]; ok {
			known = append(known, n)
		}
	}
	return b.assemble(ctx, bi, known)
}

// assemble builds the named nets, each a renamed name the index holds, from the layers their copper
// sits on, read in one batch, and the drills. Each net's pieces come back in the board's order.
func (b *partsBoard) assemble(ctx context.Context, bi *boardIndex, names []string) ([]BoardNet, error) {
	want := map[string]bool{}
	var layers []string
	for _, n := range names {
		raw := bi.raw[n]
		want[raw] = true
		for _, l := range bi.layers[raw] {
			if !slices.Contains(layers, l) {
				layers = append(layers, l)
			}
		}
	}
	copper, err := b.src.Layers.BatchGet(ctx, layers)
	if err != nil {
		return nil, err
	}
	var drills *geom.BoardDrills
	if len(names) > 0 {
		if drills, err = b.src.Drills(ctx); err != nil {
			return nil, err
		}
	}
	type piece struct {
		seq uint32
		seg BoardSeg
	}
	type shape struct {
		seq uint32
		sh  BoardShape
	}
	segs := map[string][]piece{}
	shapes := map[string][]shape{}
	for _, lc := range copper {
		for _, nc := range lc.GetNets() {
			if !want[nc.GetNet()] {
				continue
			}
			for _, s := range nc.GetSegments() {
				segs[nc.GetNet()] = append(segs[nc.GetNet()], piece{s.GetSeq(), BoardSeg{Layer: lc.GetLayer(), A: s.GetA(), B: s.GetB(), Width: s.GetWidth(), Run: s.GetRun()}})
			}
			for _, s := range nc.GetShapes() {
				shapes[nc.GetNet()] = append(shapes[nc.GetNet()], shape{s.GetSeq(), boardShapeOf(s.GetShape())})
			}
		}
	}
	vias := map[string][]*geom.Via{}
	for _, nv := range drills.GetNets() {
		if want[nv.GetNet()] {
			vias[nv.GetNet()] = nv.GetVias()
		}
	}
	out := make([]BoardNet, 0, len(names))
	for _, n := range names {
		raw := bi.raw[n]
		bn := BoardNet{Net: n}
		ps := segs[raw]
		slices.SortFunc(ps, func(a, b piece) int { return int(a.seq) - int(b.seq) })
		for _, p := range ps {
			bn.Segments = append(bn.Segments, p.seg)
		}
		ss := shapes[raw]
		slices.SortFunc(ss, func(a, b shape) int { return int(a.seq) - int(b.seq) })
		for _, s := range ss {
			bn.Shapes = append(bn.Shapes, s.sh)
		}
		for _, v := range vias[raw] {
			bn.Vias = append(bn.Vias, BoardVia{At: v.At, Size: v.Size, Drill: v.Drill, LayerFrom: v.LayerFrom, LayerTo: v.LayerTo})
		}
		out = append(out, bn)
	}
	return out, nil
}

func (b *partsBoard) Zones(ctx context.Context) ([]BoardZone, error) {
	bi, err := b.indexOf(ctx)
	if err != nil {
		return nil, err
	}
	return bi.zones, nil
}

func (b *partsBoard) Features(ctx context.Context) ([]*geom.BoardFeature, error) {
	return b.src.Features(ctx)
}

func (b *partsBoard) Placements(ctx context.Context) ([]*geom.ComponentPlacement, error) {
	pl, err := b.src.Placements(ctx)
	if err != nil {
		return nil, err
	}
	return pl.GetPlacements(), nil
}

func (b *partsBoard) CopperLayers(ctx context.Context) ([]string, error) {
	bi, err := b.indexOf(ctx)
	if err != nil {
		return nil, err
	}
	return bi.copper, nil
}

func (b *partsBoard) LayerTable(ctx context.Context) ([]*geom.BoardLayer, error) {
	bi, err := b.indexOf(ctx)
	if err != nil {
		return nil, err
	}
	return bi.table, nil
}

// Layer decodes the one layer's part. A net the schematic renames onto another net's name keeps
// only the copper Net would answer for that name, the last the board lists.
func (b *partsBoard) Layer(ctx context.Context, name string) (Layer, bool, error) {
	bi, err := b.indexOf(ctx)
	if err != nil {
		return Layer{}, false, err
	}
	if !slices.Contains(bi.copper, name) {
		return Layer{}, false, nil
	}
	lc, err := b.src.Layers.Get(ctx, name)
	if err != nil {
		return Layer{}, false, err
	}
	l := Layer{Name: name}
	for _, nc := range lc.GetNets() {
		to := bi.rename(nc.GetNet())
		if bi.raw[to] != nc.GetNet() {
			continue
		}
		ln := LayerNet{Net: to, Rank: bi.rank[to]}
		for _, s := range nc.GetSegments() {
			ln.Segments = append(ln.Segments, LayerSeg{BoardSeg: BoardSeg{Layer: name, A: s.GetA(), B: s.GetB(), Width: s.GetWidth(), Run: s.GetRun()}, Seq: s.GetSeq()})
		}
		for _, s := range nc.GetShapes() {
			ln.Shapes = append(ln.Shapes, LayerShape{BoardShape: boardShapeOf(s.GetShape()), Seq: s.GetSeq()})
		}
		l.Nets = append(l.Nets, ln)
	}
	slices.SortStableFunc(l.Nets, func(a, b LayerNet) int { return a.Rank - b.Rank })
	return l, true, nil
}

// boardShapeOf is a pour as a rule reads it.
func boardShapeOf(sh *geom.CopperShape) BoardShape {
	bs := BoardShape{Layer: sh.GetLayer(), Outline: sh.GetOutline().GetPoints()}
	for _, h := range sh.GetHoles() {
		bs.Holes = append(bs.Holes, h.GetPoints())
	}
	return bs
}
