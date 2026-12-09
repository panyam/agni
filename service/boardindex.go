package service

import (
	"context"
	"sort"
	"strings"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/render"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/goapplib/storage/mounts"
)

// boardIndex says what a board draws, for locating a subject on the board sheet (agni issue 1325).
// It keys a part by ref-des and a net by NAME, since a board's copper carries no net id and an EDIF
// schematic shares none with an ODB++ job. It holds names only, so a large board's index is small
// next to the board it came from.
//
// It also keeps the side each part sits on and the copper layers each part and net use, so a board
// view can turn to a selection and show its layers (agni issue 1587).
type boardIndex struct {
	comps map[string]bool // ref-des with a footprint
	pins  map[string]bool // pinKey(ref, pad number) for every pad
	nets  map[string]bool // net name with copper or a pad

	side      map[string]string   // ref-des -> "front" or "back", absent when the board states neither
	compLayer map[string]string   // ref-des -> the copper layer it is placed on
	netLayers map[string][]string // net name -> its copper layers, in the board's layer order
	rows      []layerRow          // the board's layer rows, in render.BoardLayers' order

	// boardName maps a schematic net's name to the board's, for a net the two name differently
	// (agni issue 1590). It is set on a copy by withRenames, since the cache shares the index.
	boardName map[string]string
}

// withRenames is ix answering a schematic net's name for the board net viewRenames pairs it with.
// It returns ix itself when there is nothing to rename.
func (ix *boardIndex) withRenames(renames map[string]string) *boardIndex {
	if ix == nil || len(renames) == 0 {
		return ix
	}
	out := *ix
	out.boardName = schematicToBoard(renames)
	return &out
}

// netName is the board's name for the net a subject names.
func (ix *boardIndex) netName(s *checkspb.Subject) string {
	if to, ok := ix.boardName[s.GetRef()]; ok {
		return to
	}
	return s.GetRef()
}

// newBoardIndex builds the index from a board's net index and placements, as check.BoardIndexPieces
// cuts them from a parsed board and a server with parts stores them (agni issue 2302), and the board's
// layer rows, as render.BoardLayers lists them. Every host builds it from these, so a parsed board and
// its parts badge alike.
func newBoardIndex(idx *geom.BoardNetIndex, placed *geom.BoardPlacements, rows []*geom.BoardLayerRow) *boardIndex {
	ix := &boardIndex{comps: map[string]bool{}, pins: map[string]bool{}, nets: map[string]bool{},
		side: map[string]string{}, compLayer: map[string]string{}}
	copper := copperLayers(idx, placed)
	netLayers := map[string]map[string]bool{}
	addLayer := func(net, layer string) {
		if net == "" || !copper[layer] {
			return
		}
		if netLayers[net] == nil {
			netLayers[net] = map[string]bool{}
		}
		netLayers[net][layer] = true
	}
	for _, pl := range placed.GetPlacements() {
		if pl.GetRefDes() == "" {
			continue
		}
		ix.comps[pl.GetRefDes()] = true
		if side := placedSide(pl); side != "" {
			ix.side[pl.GetRefDes()] = side
		}
		if copper[pl.GetLayer()] {
			ix.compLayer[pl.GetRefDes()] = pl.GetLayer()
		}
		for _, pad := range pl.GetPads() {
			if pad.GetNumber() != "" {
				ix.pins[pinKey(pl.GetRefDes(), pad.GetNumber())] = true
			}
			if pad.GetNet() != "" {
				ix.nets[pad.GetNet()] = true
			}
			if singleLayerPad(pad) {
				for _, ly := range pad.GetLayers() {
					addLayer(pad.GetNet(), ly)
				}
			}
		}
	}
	for _, e := range idx.GetNets() {
		if e.GetNet() != "" && e.GetCopper() {
			ix.nets[e.GetNet()] = true
		}
		for _, ly := range e.GetLayers() {
			addLayer(e.GetNet(), ly)
		}
	}
	for _, z := range idx.GetZones() {
		if z.GetNet() != "" {
			ix.nets[z.GetNet()] = true
		}
		addLayer(z.GetNet(), z.GetLayer())
	}
	ix.netLayers = make(map[string][]string, len(netLayers))
	order := layerOrder(idx)
	for net, set := range netLayers {
		ix.netLayers[net] = order(set)
	}
	for _, r := range rows {
		ix.rows = append(ix.rows, layerRow{name: r.GetName(), kind: r.GetKind(), side: r.GetSide()})
	}
	return ix
}

// newBoardIndexOf is newBoardIndex over a parsed board.
func newBoardIndexOf(b *geom.BoardGeometry) *boardIndex {
	idx, placed := check.BoardIndexPieces(b)
	return newBoardIndex(idx, placed, render.BoardLayers(b))
}

// layerRow is the part of a BoardLayerRow that followOf reads.
type layerRow struct{ name, kind, side string }

// copperLayers names the board's copper layers. A layer is copper when a track, a copper shape, a
// zone or a placement names it, or when the layer table lists it as anything but a user layer. A
// pad also lists its mask and paste layers, and this set keeps those out of a net's layers.
func copperLayers(idx *geom.BoardNetIndex, placed *geom.BoardPlacements) map[string]bool {
	out := map[string]bool{}
	for _, l := range idx.GetLayers() {
		if l.GetKind() != "" && l.GetKind() != "user" {
			out[l.GetName()] = true
		}
	}
	for _, e := range idx.GetNets() {
		for _, ly := range e.GetLayers() {
			out[ly] = true
		}
	}
	for _, z := range idx.GetZones() {
		out[z.GetLayer()] = true
	}
	for _, pl := range placed.GetPlacements() {
		out[pl.GetLayer()] = true
	}
	delete(out, "")
	return out
}

// layerOrder sorts a set of layer names by the board's layer table, and a name the table lacks
// after the rest, by name.
func layerOrder(idx *geom.BoardNetIndex) func(map[string]bool) []string {
	num := map[string]int{}
	for i, l := range idx.GetLayers() {
		if _, seen := num[l.GetName()]; !seen {
			num[l.GetName()] = i
		}
	}
	return func(set map[string]bool) []string {
		out := make([]string, 0, len(set))
		for ly := range set {
			out = append(out, ly)
		}
		sort.Slice(out, func(i, j int) bool {
			ni, iOK := num[out[i]]
			nj, jOK := num[out[j]]
			if iOK != jOK {
				return iOK
			}
			if ni != nj {
				return ni < nj
			}
			return out[i] < out[j]
		})
		return out
	}
}

// placedSide is the side a part sits on. A mirrored part is on the back, as the renderer draws it.
// Otherwise its layer says, and a layer other than F.Cu or B.Cu states no side.
func placedSide(pl *geom.ComponentPlacement) string {
	switch {
	case pl.GetMirror() || pl.GetLayer() == "B.Cu":
		return "back"
	case pl.GetLayer() == "F.Cu":
		return "front"
	}
	return ""
}

// singleLayerPad reports whether a pad sits on its listed layers alone. A wildcard such as "*.Cu"
// spans the stack, as a through-hole pad does, and so does a pad on both outer layers.
func singleLayerPad(pad *geom.Pad) bool {
	front, back := false, false
	for _, l := range pad.GetLayers() {
		switch {
		case strings.HasPrefix(l, "*."):
			return false
		case l == "F.Cu":
			front = true
		case l == "B.Cu":
			back = true
		}
	}
	return !(front && back)
}

// sideOf is where the board places s, "front", "back" or "" for a net or a part with no side.
func (ix *boardIndex) sideOf(s *checkspb.Subject) string {
	if ix == nil || !ix.draws(s) {
		return ""
	}
	switch s.GetKind() {
	case check.KindPin, check.KindComponent:
		return ix.side[s.GetRef()]
	}
	return ""
}

// layersOf names the copper layers that carry s on the board.
func (ix *boardIndex) layersOf(s *checkspb.Subject) []string {
	if ix == nil || !ix.draws(s) {
		return nil
	}
	switch s.GetKind() {
	case check.KindNet:
		return append([]string(nil), ix.netLayers[ix.netName(s)]...)
	case check.KindPin, check.KindComponent:
		if ly := ix.compLayer[s.GetRef()]; ly != "" {
			return []string{ly}
		}
	}
	return nil
}

// followOf is how a board view follows a selection of subjects (agni issue 1635), or nil when the
// board draws none of them. It turns to the side every drawn part and pin shares. A selection on
// both sides, a part whose side the board does not state, or a selection with no part keeps the
// view's side. It shows each copper row a subject uses and the silkscreen rows of each side a part
// sits on, so a selection of several subjects shows the union of theirs.
func (ix *boardIndex) followOf(subjects []*checkspb.Subject) *webapi.BoardFollow {
	drawn, sides, silk, copper := false, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, s := range subjects {
		if !ix.draws(s) {
			continue
		}
		drawn = true
		for _, ly := range ix.layersOf(s) {
			copper[ly] = true
		}
		if k := s.GetKind(); k == check.KindPin || k == check.KindComponent {
			side := ix.sideOf(s)
			sides[side] = true
			if side != "" {
				silk[side] = true
			}
		}
	}
	if !drawn {
		return nil
	}
	out := &webapi.BoardFollow{}
	if len(sides) == 1 {
		for side := range sides {
			out.Side = side
		}
	}
	for _, r := range ix.rows {
		if (r.kind == "copper" && copper[r.name]) || (r.kind == "silk" && silk[r.side]) {
			out.Layers = append(out.Layers, r.name)
		}
	}
	return out
}

// draws reports whether the board draws s. A bus is never on a board.
func (ix *boardIndex) draws(s *checkspb.Subject) bool {
	if ix == nil {
		return false
	}
	switch s.GetKind() {
	case check.KindNet:
		return ix.nets[ix.netName(s)]
	case check.KindPin:
		return ix.pins[pinKey(s.GetRef(), s.GetPin())]
	case check.KindComponent:
		return ix.comps[s.GetRef()]
	}
	return false
}

// boardIndexFor returns the index of the board read from uri, or nil when there is no board. The
// cache keeps the index rather than the board, so a request after the first one copies no board
// geometry. Without a cache it reads the board each time.
func boardIndexFor(ctx context.Context, loader interface {
	Board(context.Context, mounts.URI) (*geom.BoardGeometry, error)
}, uri mounts.URI) (*boardIndex, error) {
	build := func(ctx context.Context) (any, error) {
		b, _, err := readOnlyBoard(ctx, loader, uri)
		if err != nil || b == nil {
			return (*boardIndex)(nil), err
		}
		return newBoardIndexOf(b), nil
	}
	var v any
	var err error
	if c := cacheOf(loader); c != nil {
		v, err = c.get(ctx, cacheKey("boardindex", uri.String()), build)
	} else {
		v, err = build(ctx)
	}
	if err != nil {
		return nil, ClassifyLoadErr(err)
	}
	ix, _ := v.(*boardIndex)
	return ix, nil
}

// pinKey joins a ref-des and a pin designator. NUL cannot occur in either.
func pinKey(ref, pin string) string { return ref + "\x00" + pin }

// locateBoard is the board index an answer locates on. A board-only design always gets one, since
// its board is the only drawing it lists (agni issue 1466). Any other design gets runBoardIndex's,
// so a run that never read the board does not read it to badge a finding.
func locateBoard(ctx context.Context, loader interface {
	Board(context.Context, mounts.URI) (*geom.BoardGeometry, error)
}, snap Snap, m check.Model, parts BoardPartsReader) *boardIndex {
	if !snap.BoardOnly() {
		return renamedIndex(ctx, loader, snap, runBoardIndex(ctx, loader, snap, m, parts), false)
	}
	ix, err := boardIndexOf(ctx, loader, snap, parts)
	if err != nil {
		return nil
	}
	return ix
}

// boardIndexOf is snap's board index, read from the board's parts when parts serves them (agni issue
// 2302), and from the parsed board through boardIndexFor otherwise.
func boardIndexOf(ctx context.Context, loader interface {
	Board(context.Context, mounts.URI) (*geom.BoardGeometry, error)
}, snap Snap, parts BoardPartsReader) (*boardIndex, error) {
	if parts != nil {
		ix, ok, err := parts.boardIndex(ctx, snap)
		if err != nil {
			return nil, err
		}
		if ok {
			return ix, nil
		}
	}
	return boardIndexFor(ctx, loader, snap.BoardRead())
}

// renamedIndex is ix answering a schematic net's name for the board net it is paired with
// (viewRenames). With build false it uses only a pairing another request already built
// (keptViewRenames), so a check run's badges cost no board read. A loader that reads no netlist
// leaves ix as it is.
func renamedIndex(ctx context.Context, loader any, snap Snap, ix *boardIndex, build bool) *boardIndex {
	dl, ok := loader.(DesignLoader)
	if ix == nil || !ok {
		return ix
	}
	if !build {
		return ix.withRenames(keptViewRenames(ctx, dl, snap))
	}
	return ix.withRenames(viewRenames(ctx, dl, snap, nil))
}

// traceBoard is the board a trace or a walk locates on. Only a board-only design has one, since
// those answers otherwise name the schematic's sheets alone, and reading a large board for them
// would cost seconds a reader asking about a schematic never sees.
func traceBoard(ctx context.Context, loader interface {
	Board(context.Context, mounts.URI) (*geom.BoardGeometry, error)
}, snap Snap, parts BoardPartsReader) *boardIndex {
	if !snap.BoardOnly() {
		return nil
	}
	return locateBoard(ctx, loader, snap, nil, parts)
}

// runBoardIndex is the board index for a run whose model read the board, so its findings badge the
// board sheet (#142's WS7-034). A model without a board gets none, and so does a board that fails
// to index, since the run already answered and a missing badge is all that is lost.
func runBoardIndex(ctx context.Context, loader interface {
	Board(context.Context, mounts.URI) (*geom.BoardGeometry, error)
}, snap Snap, m check.Model, parts BoardPartsReader) *boardIndex {
	if m == nil || !m.HasBoard() {
		return nil
	}
	ix, err := boardIndexOf(ctx, loader, snap, parts)
	if err != nil {
		return nil
	}
	return ix
}
