package render

import (
	"sort"
	"strings"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/boardlayer"
)

// boardStrata is how one board divides into the rows a reader can show and hide (agni 1351). It
// assigns every copper layer, every copper layer's zones and every graphics layer a packed group
// of its own, so PackBoard and BoardLayers agree on the numbers. F.Cu and B.Cu keep their fixed
// groups, since a front or back SMD pad packs there whatever else the board holds.
type boardStrata struct {
	copper map[string]uint8 // copper layer -> its tracks' group
	zone   map[string]uint8 // copper layer -> its zones' group
	pour   map[string]uint8 // copper layer -> its copper shapes' group (agni 1357)
	art    map[string]uint8 // graphics layer -> its graphics' and text's group
	colors []string         // indexed by group
	alphas []float32        // indexed by group, 0 for opaque; nil while every group is opaque
	rows   []*geom.BoardLayerRow
}

// maxBoardGroups is the group count a board's layers can take. A primitive record's group is a u8,
// and the two pick groups keep the last two, 254 and 255. A board with more layers than that packs
// the rest into the shared fallback groups below.
const maxBoardGroups = 254

func planBoardStrata(b *geom.BoardGeometry, style Style) *boardStrata {
	s := &boardStrata{copper: map[string]uint8{}, zone: map[string]uint8{}, pour: map[string]uint8{}, art: map[string]uint8{}}
	s.colors = boardGroupColors(style)
	alloc := func(fallback uint8, color string) uint8 {
		if len(s.colors) >= maxBoardGroups {
			return fallback
		}
		s.colors = append(s.colors, color)
		return uint8(len(s.colors) - 1) // #nosec G115 -- the check above holds len(s.colors) to maxBoardGroups, 254
	}

	// allocWash allocates a group that draws as a translucent wash, and holds a fallback opaque, so
	// a zone that ran out of groups draws as its outline rather than blotting its copper.
	allocWash := func(fallback uint8, color string, alpha float32) uint8 {
		g := alloc(fallback, color)
		if g == fallback {
			return g
		}
		for len(s.alphas) < len(s.colors) {
			s.alphas = append(s.alphas, 0)
		}
		s.alphas[g] = alpha
		return g
	}

	stack := copperStack(b)
	copperColor := copperColors(style, b)
	zoned := map[string]bool{}
	for _, z := range b.GetZones() {
		if z.GetOutline() != nil {
			zoned[z.GetLayer()] = true
		}
	}
	poured := map[string]bool{}
	for _, nc := range b.GetNets() {
		for _, sh := range nc.GetShapes() {
			poured[sh.GetLayer()] = true
		}
	}
	for _, ly := range stack {
		color := copperColor(ly)
		switch layerSide(ly) {
		case "front":
			s.copper[ly] = groupBoardCopperFront
		case "back":
			s.copper[ly] = groupBoardCopperBack
		default:
			s.copper[ly] = alloc(groupBoardCopperInner, color)
		}
		if zoned[ly] {
			s.zone[ly] = allocWash(s.copper[ly], color, zoneWashOpacity)
		}
		if poured[ly] {
			s.pour[ly] = alloc(s.copper[ly], color)
		}
	}
	for _, ly := range artLayers(b) {
		fallback := groupBoardSilk
		if hiddenByDefault(artKind(ly)) {
			fallback = groupBoardFab
		}
		s.art[ly] = alloc(fallback, boardArtColor(style, ly))
	}

	for _, ly := range stack {
		groups := []uint32{uint32(s.copper[ly])}
		if g, ok := s.zone[ly]; ok {
			groups = append(groups, uint32(g))
		}
		if g, ok := s.pour[ly]; ok {
			groups = append(groups, uint32(g))
		}
		sel := layerSelector(ly)
		// A part's body pick rect sits on its side, so a hidden outer layer takes its parts' clicks
		// with it.
		switch layerSide(ly) {
		case "front":
			sel += ", .picks-front"
			groups = append(groups, uint32(groupBoardPickFront))
		case "back":
			sel += ", .picks-back"
			groups = append(groups, uint32(groupBoardPickBack))
		}
		s.rows = append(s.rows, &geom.BoardLayerRow{Name: ly, Kind: "copper", Side: layerSide(ly),
			Color: copperColor(ly), SvgSelector: sel, Groups: groups})
	}
	if len(b.GetOutline().GetPaths()) > 0 {
		s.rows = append(s.rows, &geom.BoardLayerRow{Name: "Edge", Kind: "edge", Color: style.BoardOutline,
			SvgSelector: ".edge", Groups: []uint32{uint32(groupBoardEdge)}})
	}
	if hasThrough(b) {
		s.rows = append(s.rows, &geom.BoardLayerRow{Name: "Through", Kind: "through", Color: style.Via,
			SvgSelector: ".through", Groups: []uint32{uint32(groupBoardThrough), uint32(groupBoardHole)}})
	}
	if len(s.pour) > 0 {
		var groups []uint32
		for _, ly := range stack {
			if g, ok := s.pour[ly]; ok {
				groups = append(groups, uint32(g))
			}
		}
		s.rows = append(s.rows, &geom.BoardLayerRow{Name: "Pours", Kind: "pours", Color: style.CopperFront,
			SvgSelector: ".pour", Groups: groups})
	}
	if len(s.zone) > 0 {
		var groups []uint32
		color := ""
		for _, ly := range stack {
			if g, ok := s.zone[ly]; ok {
				groups = append(groups, uint32(g))
				if color == "" {
					// The swatch takes the colour of the first layer that has a zone.
					color = copperColor(ly)
				}
			}
		}
		s.rows = append(s.rows, &geom.BoardLayerRow{Name: "Zones", Kind: "zones", Color: color,
			SvgSelector: ".zones-front, .zones-back, .zones-inner", Groups: groups})
	}
	for _, ly := range artLayers(b) {
		kind := artKind(ly)
		s.rows = append(s.rows, &geom.BoardLayerRow{Name: ly, Kind: kind, Side: artSide(ly),
			Color: boardArtColor(style, ly), SvgSelector: layerSelector(ly), Groups: []uint32{uint32(s.art[ly])},
			HiddenByDefault: hiddenByDefault(kind)})
	}
	return s
}

// copperGroup, zoneGroup and artGroup are the packed group of a layer's copper, zones and
// graphics. A layer the plan lacks, such as an empty name, falls back to the shared group its
// side or kind used before groups were per layer.
func (s *boardStrata) copperGroup(layer string) uint8 {
	if g, ok := s.copper[layer]; ok {
		return g
	}
	return groupBoardCopperInner
}

func (s *boardStrata) pourGroup(layer string) uint8 {
	if g, ok := s.pour[layer]; ok {
		return g
	}
	return s.copperGroup(layer)
}

// zoneWashed reports whether a layer's zones have a wash group of their own, which fills them. A
// zone that shares its copper's group draws as an outline.
func (s *boardStrata) zoneWashed(layer string) bool {
	g, ok := s.zone[layer]
	return ok && int(g) < len(s.alphas) && s.alphas[g] > 0
}

func (s *boardStrata) zoneGroup(layer string) uint8 {
	if g, ok := s.zone[layer]; ok {
		return g
	}
	return s.copperGroup(layer)
}

func (s *boardStrata) artGroup(layer string) uint8 {
	if g, ok := s.art[layer]; ok {
		return g
	}
	if hiddenByDefault(artKind(layer)) {
		return groupBoardFab
	}
	return groupBoardSilk
}

// BoardLayers lists a board's layer rows, in the order the viewer's Sheets panel shows them. Each
// row carries the selector and the packed groups that hide it in BoardSVG's and PackBoard's
// output under the same style.
// A row the board's stack names also carries its thickness (agni 1603).
func BoardLayers(b *geom.BoardGeometry, opts ...Option) []*geom.BoardLayerRow {
	rows := planBoardStrata(b, resolveStyle(opts)).rows
	stackThickness(b, rows)
	return rows
}

// copperStack lists the copper layers that carry tracks, pads or zones, front first. It orders
// them by the layer table whatever a layer's kind, so a power plane sits in the stack where the
// board puts it. A layer the table lacks goes last, by name. F.Cu leads and B.Cu ends whatever the
// table says, since KiCad 9 lists B.Cu after the inner layers but a reader may not.
func copperStack(b *geom.BoardGeometry) []string {
	used := map[string]bool{}
	for _, ly := range copperLayersBackToFront(b) {
		used[ly] = true
	}
	for _, z := range b.GetZones() {
		if z.GetOutline() != nil && z.GetLayer() != "" {
			used[z.GetLayer()] = true
		}
	}
	out := byLayerTable(b, used)
	sort.SliceStable(out, func(i, j int) bool { return copperRank(out[i]) < copperRank(out[j]) })
	return out
}

func copperRank(layer string) int {
	switch layerSide(layer) {
	case "front":
		return 0
	case "back":
		return 2
	}
	return 1
}

// byLayerTable sorts a set of layer names by where the board's layer table lists them, and a name
// the table lacks after the rest, by name. The table's order is the stackup's, and a layer's number
// is not: KiCad 9 numbers F.Cu 0, B.Cu 2 and In1.Cu 4.
func byLayerTable(b *geom.BoardGeometry, set map[string]bool) []string {
	num := map[string]int{}
	for i, l := range b.GetLayers() {
		if _, seen := num[l.GetName()]; !seen {
			num[l.GetName()] = i
		}
	}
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

// artLayers lists the graphics layers that draw something, graphics or text, in the layer table's
// order and then by name for a layer the table lacks. The documentation layers come after the rest
// (agni issue 2079), so the layer list ends with the rows a viewer opens hidden.
func artLayers(b *geom.BoardGeometry) []string {
	used := map[string]bool{}
	for _, gr := range b.GetGraphics() {
		if gr.GetShape() != nil && gr.GetLayer() != "" {
			used[gr.GetLayer()] = true
		}
	}
	for _, t := range boardLabels(b) {
		if t.GetAt() != nil && t.GetLayer() != "" {
			used[t.GetLayer()] = true
		}
	}
	for _, o := range padOpenings(b) {
		used[o.layer] = true
	}
	out := byLayerTable(b, used)
	sort.SliceStable(out, func(i, j int) bool {
		return boardlayer.DocKind(out[i]) == "" && boardlayer.DocKind(out[j]) != ""
	})
	return out
}

func hasThrough(b *geom.BoardGeometry) bool {
	for _, nc := range b.GetNets() {
		if len(nc.GetVias()) > 0 {
			return true
		}
	}
	for _, pl := range b.GetPlacements() {
		for _, pad := range pl.GetPads() {
			if padSide(pad) == "through" {
				return true
			}
		}
	}
	return false
}

// artKind is a graphics layer's row kind, read off its name in the contract's vocabulary. KiCad's
// suffixes give silk, fab, courtyard, mask and paste (agni issue 2184). The suffix boardlayer.DocName gives names a documentation
// kind (agni issue 2079). Any other layer, such as KiCad's Dwgs.User, is graphic.
func artKind(layer string) string {
	if k := boardlayer.DocKind(layer); k != "" {
		return k
	}
	switch {
	case strings.HasSuffix(layer, ".SilkS"):
		return "silk"
	case strings.HasSuffix(layer, ".Fab"):
		return "fab"
	case strings.HasSuffix(layer, ".CrtYd"):
		return "courtyard"
	case strings.HasSuffix(layer, ".Mask"):
		return "mask"
	case strings.HasSuffix(layer, ".Paste"):
		return "paste"
	}
	return "graphic"
}

// hiddenByDefault says a viewer opens the board with a row of this kind hidden (agni issue 2016). A
// fab row's text is each part's value and reference, and on a dense board it covers the copper (agni
// 1486). An assembly drawing repeats the fab drawing, and a drill drawing, dimensions and notes draw
// off the board or over it, so the documentation kinds open hidden too (agni issue 2079). A mask or
// paste row draws a window over every pad, so it opens hidden as well (agni issue 2226).
func hiddenByDefault(kind string) bool {
	return kind == "fab" || kind == "mask" || kind == "paste" || boardlayer.IsDocKind(kind)
}

// FirstChunks names the chunks a viewer asks for first, given the board's rows and its layer choice
// (agni issue 2016): OtherChunk, then each shown row's own chunk, in row order. With chosen, a row
// shows unless hidden names it. Without it, a row shows unless it is hidden by default. Pours and
// Zones hold no chunk of their own, since they hide groups of the copper layers' chunks.
func FirstChunks(rows []*geom.BoardLayerRow, chosen bool, hidden []string) []string {
	off := map[string]bool{}
	for _, h := range hidden {
		off[h] = true
	}
	out := []string{OtherChunk}
	for _, r := range rows {
		if r.GetKind() == "pours" || r.GetKind() == "zones" {
			continue
		}
		if chosen && off[r.GetName()] || !chosen && r.GetHiddenByDefault() {
			continue
		}
		out = append(out, r.GetName())
	}
	return out
}

func artSide(layer string) string {
	switch {
	case strings.HasPrefix(layer, "F."):
		return "front"
	case strings.HasPrefix(layer, "B."):
		return "back"
	}
	return ""
}

// layerSelector matches every BoardSVG element that records layer in its data-layer.
func layerSelector(layer string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\a `)
	return `[data-layer="` + r.Replace(layer) + `"]`
}
