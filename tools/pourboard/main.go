// pourboard writes a synthetic ten-layer board as IPC-2581, for timing a board open over a slow link
// (agni issue 2159). Its inner planes are each one board-sized pour with a clearance hole around
// every via, the shape that makes a many-layer board's layer answers large. No public board in the
// tree has full inner planes, so the exercise generates this one.
//
//	go run ./tools/pourboard -o /tmp/pourboard/pourboard.xml
//
// The output is the same for the same flags. Outer and inner signal layers carry a track between
// each pair of neighbouring vias, so the first frame has copper to draw.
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
	flag.Parse()
	if err := os.MkdirAll(filepath.Dir(*out), 0o750); err != nil {
		fail(err)
	}
	f, err := os.Create(*out)
	if err != nil {
		fail(err)
	}
	w := bufio.NewWriter(f)
	write(w, board{cols: *cols, rows: *rows, planes: *planes, segments: *segs})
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
}

const (
	pitch     = 2.5
	margin    = 3.0
	clearance = 0.6 // each plane's hole radius around a via, in mm
	drill     = 0.3
	inset     = 0.5 // each plane's pour stops this far inside the board edge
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

func write(w *bufio.Writer, b board) {
	p := func(format string, args ...any) { fmt.Fprintf(w, format, args...) }
	p(`<?xml version="1.0" encoding="UTF-8"?>
<!-- A synthetic ten-layer board from tools/pourboard (agni issue 2159). Generated, not authored. -->
<IPC-2581 revision="C" xmlns="http://webstds.ipc.org/2581">
  <Content>
    <DictionaryStandard units="MILLIMETER">
      <EntryStandard id="VIAPAD"><Circle diameter="0.600000"/></EntryStandard>
    </DictionaryStandard>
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
	rect(p, 0, 0, b.width(), b.height(), "          ")
	p("        </Profile>\n")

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
			x, y := b.via(c, r)
			p("          <Set net=%q>\n            <Pad><Location x=\"%.6f\" y=\"%.6f\"/><StandardPrimitiveRef id=\"VIAPAD\"/></Pad>\n", net(c, r), x, y)
			nc, nr := c+1, r
			if !horizontal {
				nc, nr = c, r+1
			}
			if nc < b.cols && nr < b.rows {
				tx, ty := b.via(nc, nr)
				p("            <Features><Location x=\"0.0\" y=\"0.0\"/><Polyline><PolyBegin x=\"%.6f\" y=\"%.6f\"/><PolyStepSegment x=\"%.6f\" y=\"%.6f\"/><LineDescRef id=\"TRACK\"/></Polyline></Features>\n", x, y, tx, ty)
			}
			p("          </Set>\n")
			if layer == 0 {
				p("          <Set net=%q geometry=\"VIA\"><Hole name=\"V%d_%d\" diameter=\"%.6f\" platingStatus=\"VIA\" x=\"%.6f\" y=\"%.6f\"/></Set>\n", net(c, r), c, r, drill, x, y)
			}
		}
	}
}

// plane writes one board-sized pour with a clearance hole around every via.
func (b board) plane(p func(string, ...any), layer int) {
	p("          <Set net=\"PLANE%d\">\n            <Features>\n              <Contour>\n", layer)
	rect(p, inset, inset, b.width()-inset, b.height()-inset, "                ")
	for c := range b.cols {
		for r := range b.rows {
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

// rect writes a closed rectangle as an IPC-2581 Polygon.
func rect(p func(string, ...any), x0, y0, x1, y1 float64, indent string) {
	p("%s<Polygon>\n", indent)
	p("%s  <PolyBegin x=\"%.6f\" y=\"%.6f\"/>\n", indent, x0, y0)
	for _, pt := range [][2]float64{{x1, y0}, {x1, y1}, {x0, y1}, {x0, y0}} {
		p("%s  <PolyStepSegment x=\"%.6f\" y=\"%.6f\"/>\n", indent, pt[0], pt[1])
	}
	p("%s</Polygon>\n", indent)
}
