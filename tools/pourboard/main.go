// pourboard writes a synthetic ten-layer board as IPC-2581, for timing a board open over a slow link
// (agni issue 2159). Its inner planes are each one board-sized pour with a clearance hole around
// every via, the shape that makes a many-layer board's layer answers large. No public board in the
// tree has full inner planes, so the exercise generates this one.
//
//	go run ./tools/pourboard -o /tmp/pourboard/pourboard.xml
//
// The output is the same for the same flags. Outer and inner signal layers carry a track between
// each pair of neighbouring vias, so the first frame has copper to draw.
//
// -meander and -parts make the board dense, for timing Measure (agni issue 2181) and the switch to
// SVG (agni issue 2183) on a board of a few hundred thousand primitives. -meander draws each track
// as that many zigzag segments. -parts places a part in every grid cell on both outer sides, with
// -pins pads each. Both are off by default, so the slow-link exercise's board does not change.
//
//	go run ./tools/pourboard -meander 16 -parts -o /tmp/pourboard/pourboard.xml
//
// -keepout N clears a square of N by N vias at the board's centre on every layer, and cuts it out of
// every plane, so a cursor there lies inside the planes' bounds with no copper near it. Measure's
// snap then falls back to the view's own pick there (agni issue 2181).
//
// -ring-points and -outline-points draw each side of every plane's outer ring, and of the board
// outline, as that many points, zigzagging wiggle mm inward so a polygon boolean keeps them. A team's
// board has a plane ring of 114,060 points inside a 453-segment outline, and Measure's readout
// measured one against the other on every move (agni issue 2289).
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

func main() {
	out := flag.String("o", "pourboard.xml", "the IPC-2581 file to write")
	cols := flag.Int("cols", 60, "via columns; the board has cols x rows vias")
	rows := flag.Int("rows", 48, "via rows")
	planes := flag.Int("planes", 6, "inner plane layers, each a board-sized pour")
	segs := flag.Int("segments", 24, "segments in each clearance hole's circle")
	meander := flag.Int("meander", 1, "segments in each track, drawn as a zigzag when more than 1")
	parts := flag.Bool("parts", false, "place a part in every grid cell on the top and bottom sides")
	pins := flag.Int("pins", 8, "pads on each part, in two rows; rounded up to even")
	keepout := flag.Int("keepout", 0, "vias along each side of a copper-free square at the board's centre")
	ringPoints := flag.Int("ring-points", 1, "points along each side of every plane's outer ring")
	outlinePoints := flag.Int("outline-points", 1, "points along each side of the board outline")
	flag.Parse()
	if err := os.MkdirAll(filepath.Dir(*out), 0o750); err != nil {
		fail(err)
	}
	f, err := os.Create(*out)
	if err != nil {
		fail(err)
	}
	w := bufio.NewWriter(f)
	write(w, board{cols: *cols, rows: *rows, planes: *planes, segments: *segs, meander: max(*meander, 1), parts: *parts, pins: max((*pins+1)/2*2, 2), keepout: max(*keepout, 0), ringPoints: max(*ringPoints, 1), outlinePoints: max(*outlinePoints, 1)})
	if err := w.Flush(); err != nil {
		fail(err)
	}
	if err := f.Close(); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "pourboard:", err)
	os.Exit(1)
}

// board is the generated board's shape. Vias sit on a grid with a 2.5 mm pitch inside a 3 mm margin.
type board struct {
	cols, rows, planes, segments int
	meander                      int
	parts                        bool
	pins                         int
	keepout                      int
	ringPoints, outlinePoints    int
}

const (
	pitch     = 2.5
	margin    = 3.0
	clearance = 0.6 // each plane's hole radius around a via, in mm
	drill     = 0.3
	inset     = 0.5 // each plane's pour stops this far inside the board edge
	zigzag    = 0.3 // a meandered track's swing either side of the straight line, in mm
	pinPitch  = 0.25
	rowGap    = 0.5 // each pad row sits this far from the part's centre line
)

func (b board) width() float64  { return 2*margin + float64(b.cols-1)*pitch }
func (b board) height() float64 { return 2*margin + float64(b.rows-1)*pitch }

// layers are the copper layers from the top: two outer, two inner signal, and the planes between.
func (b board) layers() []string {
	names := []string{"TOP", "IN1"}
	for i := range b.planes {
		names = append(names, fmt.Sprintf("PLANE%d", i+1))
	}
	return append(names, "IN2", "BOTTOM")
}

func (b board) via(c, r int) (float64, float64) {
	return margin + float64(c)*pitch, margin + float64(r)*pitch
}

// kept says the via at (c, r) lies in the keepout, so the board draws nothing for it.
func (b board) kept(c, r int) bool {
	c0, r0 := (b.cols-b.keepout)/2, (b.rows-b.keepout)/2
	return b.keepout > 0 && c >= c0 && c < c0+b.keepout && r >= r0 && r < r0+b.keepout
}

// keepoutRect is the keepout's square in mm, half a pitch past its outer vias, so it ends midway to
// the next via and that via's clearance hole stays outside it.
func (b board) keepoutRect() (x0, y0, x1, y1 float64) {
	c0, r0 := (b.cols-b.keepout)/2, (b.rows-b.keepout)/2
	x0, y0 = b.via(c0, r0)
	x1, y1 = b.via(c0+b.keepout-1, r0+b.keepout-1)
	return x0 - pitch/2, y0 - pitch/2, x1 + pitch/2, y1 + pitch/2
}

func write(w *bufio.Writer, b board) {
	p := func(format string, args ...any) { fmt.Fprintf(w, format, args...) }
	p(`<?xml version="1.0" encoding="UTF-8"?>
<!-- A synthetic ten-layer board from tools/pourboard (agni issue 2159). Generated, not authored. -->
<IPC-2581 revision="C" xmlns="http://webstds.ipc.org/2581">
  <Content>
    <DictionaryStandard units="MILLIMETER">
      <EntryStandard id="VIAPAD"><Circle diameter="0.600000"/></EntryStandard>
`)
	if b.parts {
		p("      <EntryStandard id=\"PARTPAD\"><RectCenter width=\"0.150000\" height=\"0.400000\"/></EntryStandard>\n")
	}
	p(`    </DictionaryStandard>
    <DictionaryLineDesc units="MILLIMETER">
      <EntryLineDesc id="TRACK"><LineDesc lineEnd="ROUND" lineWidth="0.200000"/></EntryLineDesc>
    </DictionaryLineDesc>
  </Content>
  <Ecad name="ecad">
    <CadData>
`)
	layers := b.layers()
	for i, l := range layers {
		side := "INTERNAL"
		switch i {
		case 0:
			side = "TOP"
		case len(layers) - 1:
			side = "BOTTOM"
		}
		fn := "CONDUCTOR"
		if len(l) > 5 && l[:5] == "PLANE" {
			fn = "PLANE"
		}
		p("      <Layer name=%q layerFunction=%q side=%q polarity=\"POSITIVE\"/>\n", l, fn, side)
	}
	p("      <Stackup overallThickness=\"1.6\">\n        <StackupGroup name=\"g\">\n")
	for _, l := range layers {
		p("          <StackupLayer layerOrGroupRef=%q materialType=\"COPPER\" thickness=\"0.035\"/>\n", l)
	}
	p("        </StackupGroup>\n      </Stackup>\n      <Step name=\"step\">\n        <Profile>\n")
	rect(p, 0, 0, b.width(), b.height(), b.outlinePoints, "          ")
	p("        </Profile>\n")
	if b.parts {
		b.partsXML(p)
	}

	for i, l := range layers {
		p("        <LayerFeature layerRef=%q>\n", l)
		switch {
		case len(l) > 5 && l[:5] == "PLANE":
			b.plane(p, i)
		default:
			b.tracks(p, i)
		}
		p("        </LayerFeature>\n")
	}
	p("      </Step>\n    </CadData>\n  </Ecad>\n</IPC-2581>\n")
}

// net names the via at (c, r): the vias alternate between two signal nets, so every plane clears
// every via.
func net(c, r int) string { return fmt.Sprintf("SIG%d", (c+r)%2) }

// tracks draws a track from each via to the next one along the layer's direction, with a pad on
// every via and, on the top layer, the vias' holes.
func (b board) tracks(p func(string, ...any), layer int) {
	horizontal := layer%2 == 0
	for c := range b.cols {
		for r := range b.rows {
			if b.kept(c, r) {
				continue
			}
			x, y := b.via(c, r)
			p("          <Set net=%q>\n            <Pad><Location x=\"%.6f\" y=\"%.6f\"/><StandardPrimitiveRef id=\"VIAPAD\"/></Pad>\n", net(c, r), x, y)
			nc, nr := c+1, r
			if !horizontal {
				nc, nr = c, r+1
			}
			if nc < b.cols && nr < b.rows && !b.kept(nc, nr) {
				tx, ty := b.via(nc, nr)
				p("            <Features><Location x=\"0.0\" y=\"0.0\"/><Polyline><PolyBegin x=\"%.6f\" y=\"%.6f\"/>", x, y)
				for i := 1; i <= b.meander; i++ {
					px, py := b.meanderAt(x, y, tx, ty, i)
					p("<PolyStepSegment x=\"%.6f\" y=\"%.6f\"/>", px, py)
				}
				p("<LineDescRef id=\"TRACK\"/></Polyline></Features>\n")
			}
			p("          </Set>\n")
			if layer == 0 {
				p("          <Set net=%q geometry=\"VIA\"><Hole name=\"V%d_%d\" diameter=\"%.6f\" platingStatus=\"VIA\" x=\"%.6f\" y=\"%.6f\"/></Set>\n", net(c, r), c, r, drill, x, y)
			}
		}
	}
}

// meanderAt is the i-th of b.meander points along the track from (x, y) to (tx, ty). Inner points
// swing zigzag mm to alternate sides of the line, and the last point is the far via.
func (b board) meanderAt(x, y, tx, ty float64, i int) (float64, float64) {
	f := float64(i) / float64(b.meander)
	px, py := x+(tx-x)*f, y+(ty-y)*f
	if i == b.meander {
		return tx, ty
	}
	swing := zigzag
	if i%2 == 0 {
		swing = -zigzag
	}
	if tx != x {
		return px, py + swing
	}
	return px + swing, py
}

// partsXML writes one package and a part at the centre of every grid cell, on the top and on the
// bottom. A cell's centre is half a pitch from its four vias, so the pads clear them, and a
// meandered track's swing stays clear of the pad rows.
func (b board) partsXML(p func(string, ...any)) {
	p("        <Package name=\"CELLPART\" type=\"OTHER\">\n")
	per := b.pins / 2
	for i := range b.pins {
		row, col := i/per, i%per
		x := (float64(col) - float64(per-1)/2) * pinPitch
		y := -rowGap
		if row == 1 {
			y = rowGap
		}
		p("          <Pin number=\"%d\" type=\"SURFACE\"><Location x=\"%.6f\" y=\"%.6f\"/><StandardPrimitiveRef id=\"PARTPAD\"/></Pin>\n", i+1, x, y)
	}
	p("        </Package>\n")
	for _, side := range []string{"TOP", "BOTTOM"} {
		for c := range b.cols - 1 {
			for r := range b.rows - 1 {
				if b.kept(c, r) || b.kept(c+1, r) || b.kept(c, r+1) || b.kept(c+1, r+1) {
					continue
				}
				x, y := b.via(c, r)
				p("        <Component refDes=\"%s%d_%d\" packageRef=\"CELLPART\" layerRef=%q part=\"CELL\" mountType=\"SMT\"><Xform rotation=\"0.000\"/><Location x=\"%.6f\" y=\"%.6f\"/></Component>\n", side[:1], c, r, side, x+pitch/2, y+pitch/2)
			}
		}
	}
}

// plane writes one board-sized pour with a clearance hole around every via.
func (b board) plane(p func(string, ...any), layer int) {
	p("          <Set net=\"PLANE%d\">\n            <Features>\n              <Contour>\n", layer)
	rect(p, inset, inset, b.width()-inset, b.height()-inset, b.ringPoints, "                ")
	if b.keepout > 0 {
		x0, y0, x1, y1 := b.keepoutRect()
		p("                <Cutout>\n")
		for i, pt := range [][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}, {x0, y0}} {
			tag := "PolyStepSegment"
			if i == 0 {
				tag = "PolyBegin"
			}
			p("                  <%s x=\"%.6f\" y=\"%.6f\"/>\n", tag, pt[0], pt[1])
		}
		p("                </Cutout>\n")
	}
	for c := range b.cols {
		for r := range b.rows {
			if b.kept(c, r) {
				continue
			}
			x, y := b.via(c, r)
			p("                <Cutout>\n")
			for i := 0; i <= b.segments; i++ {
				a := 2 * math.Pi * float64(i%b.segments) / float64(b.segments)
				tag := "PolyStepSegment"
				if i == 0 {
					tag = "PolyBegin"
				}
				p("                  <%s x=\"%.6f\" y=\"%.6f\"/>\n", tag, x+clearance*math.Cos(a), y+clearance*math.Sin(a))
			}
			p("                </Cutout>\n")
		}
	}
	p("              </Contour>\n            </Features>\n          </Set>\n")
}

// wiggle is how far a side's odd points step inward, in mm, when a side has more than one point.
const wiggle = 0.005

// rect writes a closed rectangle as an IPC-2581 Polygon, with n points along each side. Past the
// first, a side's odd points sit wiggle mm inward of the straight line.
func rect(p func(string, ...any), x0, y0, x1, y1 float64, n int, indent string) {
	p("%s<Polygon>\n", indent)
	p("%s  <PolyBegin x=\"%.6f\" y=\"%.6f\"/>\n", indent, x0, y0)
	// Each side runs from one corner to the next, with the unit step inward of it.
	sides := []struct{ ax, ay, bx, by, ix, iy float64 }{
		{x0, y0, x1, y0, 0, 1},
		{x1, y0, x1, y1, -1, 0},
		{x1, y1, x0, y1, 0, -1},
		{x0, y1, x0, y0, 1, 0},
	}
	for _, sd := range sides {
		for i := 1; i <= n; i++ {
			f := float64(i) / float64(n)
			x, y := sd.ax+(sd.bx-sd.ax)*f, sd.ay+(sd.by-sd.ay)*f
			if i < n && i%2 == 1 {
				x, y = x+sd.ix*wiggle, y+sd.iy*wiggle
			}
			p("%s  <PolyStepSegment x=\"%.6f\" y=\"%.6f\"/>\n", indent, x, y)
		}
	}
	p("%s</Polygon>\n", indent)
}
