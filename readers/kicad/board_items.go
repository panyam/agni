package kicad

import (
	"sort"
	"strings"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// boardBuild converts a board one top-level item at a time (agni issue 2338). Each kind of item
// adds to a list of its own in file order, and finish joins the lists in the order the board's
// fields want them. So a board read can hand it each item as its list closes, and the item's list
// can go at once.
//
// A copper item's net resolves in finish, from the board's whole net table, so an item that comes
// before a net's row still finds it.
type boardBuild struct {
	g          *geom.BoardGeometry
	src        string
	stacks     *padstacks
	margins    padMargins
	tent       tenting
	fpGraphics []*geom.BoardGraphic
	grGraphics map[string][]*geom.BoardGraphic // by graphicHeads base
	fpTexts    []*geom.BoardText
	grTexts    []*geom.BoardText
	edges      map[string][]*geom.Polyline // by gr_line, gr_rect, gr_arc
	segments   []netItem[*geom.TrackSegment]
	arcs       []netItem[*geom.TrackSegment]
	vias       []netItem[*geom.Via]
	zones      []zoneItem
}

// netItem is a copper item and its net reference.
type netItem[T any] struct {
	ref  netRef
	item T
}

// zoneItem is a zone's outlines, one per layer, and its net reference when it names no net itself.
type zoneItem struct {
	zones []*geom.Zone
	ref   netRef
	named bool
}

// newBoardBuild starts a board whose header g already holds: its layers, which the padstacks name,
// and its setup, which gives pad margins and via tenting.
func newBoardBuild(g *geom.BoardGeometry, src string, setup *node) *boardBuild {
	margins := marginsOf(setup, "pad_to_mask_clearance", "pad_to_paste_clearance", "pad_to_paste_clearance_ratio", false)
	return &boardBuild{
		g: g, src: src, stacks: newPadstacks(g), margins: margins, tent: boardTenting(setup),
		grGraphics: map[string][]*geom.BoardGraphic{}, edges: map[string][]*geom.Polyline{},
	}
}

// item converts one top-level list of the board, and reports whether the list is an item it reads.
// A header list, such as the layer table or a net row, is no item.
func (b *boardBuild) item(n *node) bool {
	head := n.Head()
	switch head {
	case "footprint":
		if p := boardPlacement(n, b.src, b.stacks, b.margins); p != nil {
			b.g.Placements = append(b.g.Placements, p)
		}
		b.fpTexts = append(b.fpTexts, footprintTexts(n)...)
		b.fpGraphics = append(b.fpGraphics, footprintGraphics(n)...)
	case "segment":
		b.segments = append(b.segments, netItem[*geom.TrackSegment]{netRefOf(n.Child("net")), segmentOf(n)})
	case "arc":
		b.arcs = append(b.arcs, netItem[*geom.TrackSegment]{netRefOf(n.Child("net")), arcOf(n)})
	case "via":
		b.vias = append(b.vias, netItem[*geom.Via]{netRefOf(n.Child("net")), viaOf(n, b.tent, b.margins.mask)})
	case "zone":
		zs, ref, named := zoneOutlines(n)
		b.zones = append(b.zones, zoneItem{zs, ref, named})
	case "gr_text":
		if t := freeText(n); t != nil {
			b.grTexts = append(b.grTexts, t)
		}
	default:
		base, ok := strings.CutPrefix(head, "gr_")
		if !ok || !isGraphicHead(base) {
			return false
		}
		if e := edgePath(n, head); e != nil {
			b.edges[head] = append(b.edges[head], e)
		}
		if gr := freeGraphic(n, base); gr != nil {
			b.grGraphics[base] = append(b.grGraphics[base], gr)
		}
	}
	return true
}

func isGraphicHead(base string) bool {
	for _, h := range graphicHeads {
		if h == base {
			return true
		}
	}
	return false
}

// finish resolves each copper item's net through netName and fills the board's outline, nets,
// zones, texts and graphics.
func (b *boardBuild) finish(netName map[string]string) {
	g := b.g
	outline := &geom.BoardOutline{}
	for _, kind := range []string{"gr_line", "gr_rect", "gr_arc"} {
		outline.Paths = append(outline.Paths, b.edges[kind]...)
	}
	if len(outline.Paths) > 0 {
		g.Outline = outline
	}

	// Items on net 0 or an unknown number ("no net") are dropped. The IR has no key for that copper,
	// so it cannot join.
	byNet := map[string]*geom.NetCopper{}
	get := func(ref netRef) *geom.NetCopper {
		name := ref.resolve(netName)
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
	for _, list := range [][]netItem[*geom.TrackSegment]{b.segments, b.arcs} {
		for _, s := range list {
			if nc := get(s.ref); nc != nil {
				nc.Segments = append(nc.Segments, s.item)
			}
		}
	}
	for _, v := range b.vias {
		if nc := get(v.ref); nc != nil {
			nc.Vias = append(nc.Vias, v.item)
		}
	}
	g.Nets = make([]*geom.NetCopper, 0, len(byNet))
	for _, nc := range byNet {
		g.Nets = append(g.Nets, nc)
	}
	sort.Slice(g.Nets, func(i, j int) bool { return g.Nets[i].Net < g.Nets[j].Net })

	for _, z := range b.zones {
		if !z.named {
			net := z.ref.resolve(netName)
			for _, zone := range z.zones {
				zone.Net = net
			}
		}
		g.Zones = append(g.Zones, z.zones...)
	}
	g.Texts = append(b.fpTexts, b.grTexts...)
	g.Graphics = b.fpGraphics
	for _, base := range graphicHeads {
		g.Graphics = append(g.Graphics, b.grGraphics[base]...)
	}
}
