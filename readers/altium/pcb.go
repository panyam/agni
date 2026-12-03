package altium

import (
	"fmt"
	"github.com/panyam/agni/internal/cfb"
	"github.com/panyam/agni/internal/latin1"
	"strconv"
	"strings"
)

const none16 = 0xFFFF // a net, polygon or component index meaning none

// V6 layer ids for the layers the reader names.
const (
	layerTop        = 1
	layerBottom     = 32
	layerTopOverlay = 33
	layerBotOverlay = 34
	layerMulti      = 74
)

// pcb is a .PcbDoc decoded into the records the reader uses. Every coordinate is in internal units
// of 0.1 µinch (2.54 nm), absolute, Y up.
type pcb struct {
	board    props
	nets     []string
	comps    []comp
	pads     []pad
	vias     []via
	tracks   []track
	arcs     []arc
	fills    []fill
	regions  []region
	texts    []text
	polygons []props
	stack    []int // copper layer ids, top to bottom
}

type comp struct {
	p          props
	ref        string // the board designator
	comment    string
	params     map[string]string // the base design's schematic parameters
	namedPads  int
	mechanical bool // a mounting hole, fiducial or other non-electrical part
	graphical  bool // a drawing such as a layer marker, whose copper Altium's export leaves out
	// height is the tallest OVERALLHEIGHT of the part's 3D bodies in nanometres, or -1 when no body
	// states one (agni 1643).
	height int64
	// bodies holds each 3D body's outline seen from above, in board-absolute internal units (agni
	// 1668).
	bodies [][][2]float64
}

type pad struct {
	name      string
	comp, net int
	layer     byte
	x, y      int64
	w, h      int64 // top copper size
	shape     byte  // 1 round, 2 rectangle, 3 octagon
	roundRect bool
	hole      int64
	rot       float64
	// A slotted hole's length and its turn within the pad, CCW, from the size-and-shape
	// subrecord (agni 2084). slotLen is 0 for a round or square hole.
	slotLen int64
	slotDeg float64
}

// Pads6's size-and-shape subrecord, the sixth, as KiCad's Altium importer lays it out: 29 inner
// layer sizes (x words, then y words) and 29 inner shapes, a pad byte, then the hole's shape, the
// slot's length and the slot's turn in degrees. 596 bytes is the shortest Altium writes.
const (
	padSizeShapeLen = 596
	padHoleShape    = 262
	padSlotSize     = 263
	padSlotRotation = 267
	padAltShape     = 532 // the first of the alternative shapes, 9 for a rounded rectangle
	holeShapeSlot   = 2
)

// Where a track, an arc and a text record its V7 layer id, a u32 after the fields V6 wrote (agni
// issue 2093). A V6 layer byte names at most Mechanical 16, so a primitive on a later mechanical
// layer writes 72 there and its own layer here. The OSP carrier's ASCII save names each such track's
// layer in LAYER_V7. An older, shorter record reads 0, which names no layer.
const (
	trackLayerV7 = 41
	arcLayerV7   = 52
	fillLayerV7  = 42
	textLayerV7  = 226
)

type via struct {
	net       int
	x, y      int64
	dia, hole int64
	from, to  byte
}

type track struct {
	layer          byte
	layerV7        uint32 // the V7 layer id, which names a mechanical layer past 16 (agni issue 2093)
	net, comp      int
	keepout        bool
	poured         bool // drawn by a polygon pour, or its outline
	x1, y1, x2, y2 int64
	width          int64
}

// fill is a filled rectangle (Fills6, agni issue 2105) from (x1, y1) to (x2, y2), turned rot degrees
// counter-clockwise about its middle. On copper it is copper on its net, and elsewhere a drawing.
type fill struct {
	layer          byte
	layerV7        uint32
	net, comp      int
	keepout        bool
	x1, y1, x2, y2 int64
	rot            float64
}

type arc struct {
	layer      byte
	layerV7    uint32
	net, comp  int
	keepout    bool
	poured     bool
	cx, cy, r  int64
	start, end float64 // degrees, counter-clockwise from start to end
	width      int64
}

// region is a filled copper polygon (Regions6): a polygon pour's copper or a solid region placed
// on its own (agni 1410). kind 0 is copper; the others are cutouts and keepouts. Points are
// absolute, in internal units.
type region struct {
	layer     byte
	net, comp int
	keepout   bool
	kind      int
	cutout    bool
	outline   [][2]float64
	holes     [][][2]float64
}

type text struct {
	layer      byte
	layerV7    uint32
	comp       int
	x, y       int64
	height     int64
	rot        float64
	mirror     bool
	comment    bool
	designator bool
	s          string
}

func index16(v uint16) int {
	if v == none16 {
		return -1
	}
	return int(v)
}

func decode(c *cfb.File) (*pcb, error) {
	p := &pcb{}
	read := func(name string, required bool) ([]byte, error) {
		b, ok, err := c.Stream(name + "/Data")
		if err != nil {
			return nil, err
		}
		if !ok && required {
			return nil, fmt.Errorf("no %s stream, so this is not a binary Altium board", name)
		}
		return b, nil
	}
	b, err := read("Board6", true)
	if err != nil {
		return nil, err
	}
	boards, err := parseProps(b)
	if err != nil || len(boards) == 0 {
		return nil, fmt.Errorf("Board6: %v", err)
	}
	p.board = boards[0]
	p.stack = copperStack(p.board)

	if b, err = read("Nets6", true); err != nil {
		return nil, err
	}
	nets, err := parseProps(b)
	if err != nil {
		return nil, fmt.Errorf("Nets6: %w", err)
	}
	for _, n := range nets {
		p.nets = append(p.nets, n["NAME"])
	}

	if b, err = read("Components6", true); err != nil {
		return nil, err
	}
	cps, err := parseProps(b)
	if err != nil {
		return nil, fmt.Errorf("Components6: %w", err)
	}
	for _, cp := range cps {
		kind, _ := cp.int("COMPONENTKIND")
		p.comps = append(p.comps, comp{p: cp, mechanical: kind == 1 || kind == 2, graphical: kind == 2, height: -1})
	}

	if b, err = read("Polygons6", false); err != nil {
		return nil, err
	}
	if p.polygons, err = parseProps(b); err != nil {
		return nil, fmt.Errorf("Polygons6: %w", err)
	}

	if err := p.readPads(read); err != nil {
		return nil, err
	}
	if err := p.readCopper(read); err != nil {
		return nil, err
	}
	if err := p.readRegions(read); err != nil {
		return nil, err
	}
	if err := p.readTexts(read); err != nil {
		return nil, err
	}
	if err := p.readBodies(read); err != nil {
		return nil, err
	}
	if err := p.readParameters(read); err != nil {
		return nil, err
	}
	for i := range p.comps {
		if p.comps[i].ref == "" {
			p.comps[i].ref = p.comps[i].p["SOURCEDESIGNATOR"]
		}
	}
	return p, nil
}

// copperStack follows Board6's LAYER<n>NEXT chain from the top copper layer. Layer ids do not give
// physical order: a board can run 1, 2, 4, 3, 5, 32, with MID3 above MID2.
func copperStack(b props) []int {
	stack := []int{layerTop}
	seen := map[int]bool{layerTop: true}
	for cur := layerTop; ; {
		next, ok := b.int("LAYER" + strconv.Itoa(cur) + "NEXT")
		if !ok || next == 0 || seen[next] || next > 82 {
			break
		}
		stack = append(stack, next)
		seen[next] = true
		cur = next
	}
	if stack[len(stack)-1] != layerBottom {
		stack = append(stack, layerBottom)
	}
	return stack
}

type reader func(name string, required bool) ([]byte, error)

func (p *pcb) readPads(read reader) error {
	b, err := read("Pads6", false)
	if err != nil {
		return err
	}
	recs, err := parseRecords(b, 0x02, 6)
	if err != nil {
		return fmt.Errorf("Pads6: %w", err)
	}
	for _, r := range recs {
		var name string
		if s := r.subs[0]; len(s) > 0 && int(s[0]) <= len(s)-1 {
			name = strings.TrimSpace(latin1.Decode(s[1 : 1+int(s[0])]))
		}
		g := field(r.subs[4])
		pd := pad{
			name:  name,
			layer: g.u8(0),
			net:   index16(g.u16(3)),
			comp:  index16(g.u16(7)),
			x:     int64(g.i32(13)), y: int64(g.i32(17)),
			w: int64(g.i32(21)), h: int64(g.i32(25)),
			hole:  int64(g.i32(45)),
			shape: g.u8(49),
			rot:   g.f64(52),
		}
		if st := field(r.subs[5]); len(st) >= padSizeShapeLen {
			pd.roundRect = st.u8(padAltShape) == 9
			if st.u8(padHoleShape) == holeShapeSlot {
				pd.slotLen, pd.slotDeg = int64(st.i32(padSlotSize)), st.f64(padSlotRotation)
			}
		}
		if pd.comp >= 0 && pd.comp < len(p.comps) && pd.name != "" {
			p.comps[pd.comp].namedPads++
		}
		p.pads = append(p.pads, pd)
	}
	return nil
}

func (p *pcb) readCopper(read reader) error {
	b, err := read("Vias6", false)
	if err != nil {
		return err
	}
	recs, err := parseRecords(b, 0x03, 1)
	if err != nil {
		return fmt.Errorf("Vias6: %w", err)
	}
	for _, r := range recs {
		g := field(r.subs[0])
		p.vias = append(p.vias, via{
			net: index16(g.u16(3)), x: int64(g.i32(13)), y: int64(g.i32(17)),
			dia: int64(g.i32(21)), hole: int64(g.i32(25)), from: g.u8(29), to: g.u8(30),
		})
	}

	if b, err = read("Tracks6", false); err != nil {
		return err
	}
	if recs, err = parseRecords(b, 0x04, 1); err != nil {
		return fmt.Errorf("Tracks6: %w", err)
	}
	for _, r := range recs {
		g := field(r.subs[0])
		p.tracks = append(p.tracks, track{
			layer: g.u8(0), layerV7: g.u32(trackLayerV7), keepout: g.u8(2) == 2, poured: index16(g.u16(5)) >= 0, net: p.primitiveNet(g), comp: index16(g.u16(7)),
			x1: int64(g.i32(13)), y1: int64(g.i32(17)), x2: int64(g.i32(21)), y2: int64(g.i32(25)),
			width: int64(g.i32(29)),
		})
	}

	if b, err = read("Fills6", false); err != nil {
		return err
	}
	if recs, err = parseRecords(b, 0x06, 1); err != nil {
		return fmt.Errorf("Fills6: %w", err)
	}
	for _, r := range recs {
		g := field(r.subs[0])
		p.fills = append(p.fills, fill{
			layer: g.u8(0), layerV7: g.u32(fillLayerV7), keepout: g.u8(2) == 2, net: p.primitiveNet(g), comp: index16(g.u16(7)),
			x1: int64(g.i32(13)), y1: int64(g.i32(17)), x2: int64(g.i32(21)), y2: int64(g.i32(25)), rot: g.f64(29),
		})
	}

	if b, err = read("Arcs6", false); err != nil {
		return err
	}
	if recs, err = parseRecords(b, 0x01, 1); err != nil {
		return fmt.Errorf("Arcs6: %w", err)
	}
	for _, r := range recs {
		g := field(r.subs[0])
		p.arcs = append(p.arcs, arc{
			layer: g.u8(0), layerV7: g.u32(arcLayerV7), keepout: g.u8(2) == 2, poured: index16(g.u16(5)) >= 0, net: p.primitiveNet(g), comp: index16(g.u16(7)),
			cx: int64(g.i32(13)), cy: int64(g.i32(17)), r: int64(g.i32(21)),
			start: g.f64(25), end: g.f64(33), width: int64(g.i32(41)),
		})
	}
	return nil
}

// readBodies reads ComponentBodies6 for each part's height (agni 1643) and its bodies' outlines (agni
// 1668). Each record is one subrecord with the common primitive header, the part's index at 7 and a
// property list whose length is at 18, then the body's outline seen from above. OVERALLHEIGHT is how
// far the body reaches above the board, and a part takes its tallest body's. A body of no part, such
// as a free 3D model, is skipped.
func (p *pcb) readBodies(read reader) error {
	b, err := read("ComponentBodies6", false)
	if err != nil || len(b) == 0 {
		return err
	}
	recs, err := parseRecords(b, 0x0C, 1)
	if err != nil {
		return fmt.Errorf("ComponentBodies6: %w", err)
	}
	for i, r := range recs {
		s := field(r.subs[0])
		plen := int(s.u32(18))
		if 22+plen > len(s) {
			return fmt.Errorf("ComponentBodies6 record %d: its properties run past its end", i)
		}
		c := index16(s.u16(7))
		if c < 0 || c >= len(p.comps) {
			continue
		}
		h, ok := thickness(propsOf(s[22 : 22+plen])["OVERALLHEIGHT"])
		if ok && h > p.comps[c].height {
			p.comps[c].height = h
		}
		// The outline follows the properties: a vertex count, then x and y doubles for each vertex.
		if off := 22 + plen; off+4 <= len(s) {
			n := int(s.u32(off))
			off += 4
			if n >= 3 && off+16*n <= len(s) {
				ring := make([][2]float64, n)
				for k := range ring {
					ring[k] = [2]float64{s.f64(off), s.f64(off + 8)}
					off += 16
				}
				p.comps[c].bodies = append(p.comps[c].bodies, ring)
			}
		}
	}
	return nil
}

// partHeight is the part's height above the board in nanometres (agni 1643). A component record's
// HEIGHT wins, as Altium's own ODB++ export writes it for .comp_height. A part whose record states
// none takes its tallest 3D body's. Altium writes HEIGHT 0 for a part with no height set, which is
// no height.
func (c comp) partHeight() (int64, bool) {
	if h, ok := thickness(c.p["HEIGHT"]); ok && h > 0 {
		return h, true
	}
	if c.height > 0 {
		return c.height, true
	}
	return 0, false
}

// readRegions reads Regions6. Each record is one subrecord: the common primitive header (layer,
// flags, net, polygon, component), the hole count at 14, a property list whose length is at 18,
// then the outline's vertex count and that many x, y doubles, then each hole as a count and its
// vertices. ShapeBasedRegions6 holds the same regions with arcs kept, and is not read.
func (p *pcb) readRegions(read reader) error {
	b, err := read("Regions6", false)
	if err != nil || len(b) == 0 {
		return err
	}
	recs, err := parseRecords(b, 0x0B, 1)
	if err != nil {
		return fmt.Errorf("Regions6: %w", err)
	}
	for i, r := range recs {
		s := field(r.subs[0])
		holes := int(s.u16(14))
		plen := int(s.u32(18))
		if 22+plen > len(s) {
			return fmt.Errorf("Regions6 record %d: its properties run past its end", i)
		}
		pr := propsOf(s[22 : 22+plen])
		off := 22 + plen
		ring := func() ([][2]float64, error) {
			n := int(s.u32(off))
			off += 4
			if n < 0 || off+16*n > len(s) {
				return nil, fmt.Errorf("Regions6 record %d: %d vertices run past its end", i, n)
			}
			pts := make([][2]float64, n)
			for k := range pts {
				pts[k] = [2]float64{s.f64(off), s.f64(off + 8)}
				off += 16
			}
			return pts, nil
		}
		rg := region{layer: s.u8(0), keepout: s.u8(2) == 2, net: p.primitiveNet(s), comp: index16(s.u16(7)), cutout: pr["ISBOARDCUTOUT"] == "TRUE"}
		rg.kind, _ = pr.int("KIND")
		if rg.outline, err = ring(); err != nil {
			return err
		}
		for h := 0; h < holes; h++ {
			hole, err := ring()
			if err != nil {
				return err
			}
			rg.holes = append(rg.holes, hole)
		}
		p.regions = append(p.regions, rg)
	}
	return nil
}

// primitiveNet is a primitive's net index. Copper a polygon pour made carries no net of its own and
// names its polygon, whose NET property holds the net.
func (p *pcb) primitiveNet(g field) int {
	if n := index16(g.u16(3)); n >= 0 {
		return n
	}
	poly := index16(g.u16(5))
	if poly < 0 || poly >= len(p.polygons) {
		return -1
	}
	if n, ok := p.polygons[poly].int("NET"); ok {
		return n
	}
	return -1
}

func (p *pcb) readTexts(read reader) error {
	ws := map[uint32]string{}
	if b, err := read("WideStrings6", false); err != nil {
		return err
	} else if len(b) > 0 {
		if ws, err = parseWideStrings(b); err != nil {
			return fmt.Errorf("WideStrings6: %w", err)
		}
	}
	b, err := read("Texts6", false)
	if err != nil {
		return err
	}
	recs, err := parseRecords(b, 0x05, 2)
	if err != nil {
		return fmt.Errorf("Texts6: %w", err)
	}
	for _, r := range recs {
		g := field(r.subs[0])
		t := text{
			layer: g.u8(0), layerV7: g.u32(textLayerV7), comp: index16(g.u16(7)),
			x: int64(g.i32(13)), y: int64(g.i32(17)), height: int64(g.i32(21)),
			rot: g.f64(27), mirror: g.u8(35) != 0,
		}
		if len(g) >= 123 {
			t.comment, t.designator = g.u8(40) != 0, g.u8(41) != 0
		}
		if s, ok := ws[g.u32(115)]; ok && len(g) >= 119 {
			t.s = s
		} else if s := r.subs[1]; len(s) > 0 && int(s[0]) <= len(s)-1 {
			t.s = latin1.Decode(s[1 : 1+int(s[0])])
		}
		t.s = strings.ReplaceAll(t.s, "\r\n", "\n")
		if t.comp >= 0 && t.comp < len(p.comps) {
			c := &p.comps[t.comp]
			switch {
			case t.designator && c.ref == "":
				c.ref = strings.TrimSpace(t.s)
			case t.comment && c.comment == "":
				c.comment = strings.TrimSpace(t.s)
			}
		}
		p.texts = append(p.texts, t)
	}
	return nil
}

// readParameters reads PrimitiveParameters: groups of a header naming a component's UNIQUEID and a
// variant, then COUNT parameter lists. Only the base design's group (no variant) is kept.
func (p *pcb) readParameters(read reader) error {
	b, err := read("PrimitiveParameters", false)
	if err != nil || len(b) == 0 {
		return err
	}
	lists, err := parseProps(b)
	if err != nil {
		return fmt.Errorf("PrimitiveParameters: %w", err)
	}
	byID := map[string]int{}
	for i, c := range p.comps {
		if id := c.p["UNIQUEID"]; id != "" {
			byID[id] = i
		}
	}
	for i := 0; i < len(lists); {
		h := lists[i]
		n, ok := h.int("COUNT")
		if !ok || n < 0 {
			i++
			continue
		}
		ci, found := byID[h["PRIMITIVEID"]]
		base := h["VARIANTGUID"] == ""
		for j := i + 1; j <= i+n && j < len(lists); j++ {
			if found && base && lists[j]["VALUE"] != "" {
				if p.comps[ci].params == nil {
					p.comps[ci].params = map[string]string{}
				}
				p.comps[ci].params[lists[j]["NAME"]] = lists[j]["VALUE"]
			}
		}
		i += n + 1
	}
	return nil
}
