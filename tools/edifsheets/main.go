// edifsheets writes a synthetic multi-page EDIF schematic export, for measuring the schematic read on
// a file with many pages (agni issue 2338). The largest public EDIF in the sample corpus holds one
// page, so the exercise generates one with as many as it needs.
//
//	go run ./tools/edifsheets -pages 128 > /tmp/edifsheets/sheets128.edf
//
// The file follows the OrCAD Capture dialect the reader handles. Two libraries declare the symbols
// and a design library holds the pages, as a Capture export does. Each page places -parts resistors,
// capacitors and eight-pin parts, a ground symbol on every fourth, and wires each part to its
// neighbour. The design's viewMap back-annotates every part, and renumbers every tenth. Every name
// is synthetic. The output is the same for the same flags.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	pages := flag.Int("pages", 8, "pages in the design")
	parts := flag.Int("parts", 60, "parts placed on each page")
	flag.Parse()
	if *pages < 1 || *parts < 1 {
		fmt.Fprintln(os.Stderr, "edifsheets: -pages and -parts must be at least 1")
		os.Exit(2)
	}
	w := bufio.NewWriter(os.Stdout)
	write(w, *pages, *parts)
	if err := w.Flush(); err != nil {
		fmt.Fprintln(os.Stderr, "edifsheets:", err)
		os.Exit(1)
	}
}

// symbol is one cell of the symbol library, with its pins along the left and right edges.
type symbol struct {
	id, name, prefix, value string
	pins                    int
}

var symbols = []symbol{
	{id: "RES", name: "RESISTOR", prefix: "R", value: "10K", pins: 2},
	{id: "CAP", name: "CAPACITOR", prefix: "C", value: "100N", pins: 2},
	{id: "IC8", name: "OPAMP_DUAL", prefix: "U", value: "DUAL_OPAMP", pins: 8},
}

// pinAt is a pin's connect location in symbol units. Odd pins sit on the left edge, even pins on the
// right.
func pinAt(pin int) (x, y int) {
	row := (pin - 1) / 2
	if pin%2 == 1 {
		return 0, -10 - 10*row
	}
	return 40, -10 - 10*row
}

func write(w io.Writer, pages, parts int) {
	p := func(format string, args ...any) { fmt.Fprintf(w, format+"\n", args...) }
	p(`(edif SHEETS%d`, pages)
	p(`  (edifVersion 2 0 0)`)
	p(`  (edifLevel 0)`)
	p(`  (keywordMap (keywordLevel 0))`)
	p(`  (status`)
	p(`    (written`)
	p(`      (timeStamp 2026 1 1 0 0 0)`)
	p(`      (program "cap2edif" (version "synthetic"))`)
	p(`      (author "Capture")`)
	p(`      (dataOrigin "OrCAD Capture" (version "synthetic"))))`)
	writeTechnology := func(groups ...string) {
		p(`    (technology`)
		p(`      (numberDefinition`)
		p(`        (scale 1 (e 254 -6) (unit DISTANCE))`)
		p(`        (gridMap 1 1))`)
		for _, g := range groups {
			p(`      (figureGroup %s`, g)
			p(`        (textHeight 9)`)
			p(`        (pathWidth 0)`)
			p(`        (visible (true)))`)
		}
		p(`      )`)
	}

	p(`  (library CAPSYM`)
	p(`    (edifLevel 0)`)
	writeTechnology("POWEROBJECT", "POWERTEXT")
	p(`    (cell GND`)
	p(`      (cellType GENERIC)`)
	p(`      (view GND`)
	p(`        (viewType GRAPHIC)`)
	p(`        (interface)`)
	p(`        (contents`)
	p(`          (figure POWEROBJECT`)
	p(`            (path (pointList (pt -5 0) (pt 5 0))))`)
	p(`          (portImplementation (name GND)`)
	p(`            (connectLocation (figure POWEROBJECT (dot (pt 0 0)))))))))`)

	p(`  (library SYMLIB`)
	p(`    (edifLevel 0)`)
	writeTechnology("PARTREFERENCE", "PARTVALUE", "PIN", "PINNUMBER", "PARTBODY", "WIRE")
	for _, s := range symbols {
		p(`    (cell %s`, s.id)
		p(`      (cellType GENERIC)`)
		p(`      (view (rename &%s_1 "%s")`, s.id, s.name)
		p(`        (viewType SCHEMATIC)`)
		p(`        (interface`)
		for pin := 1; pin <= s.pins; pin++ {
			p(`          (port (rename &%d "%d") (direction INOUT) (designator "%d"))`, pin, pin, pin)
		}
		p(`          (designator "%s?")`, s.prefix)
		height := 10 * ((s.pins + 1) / 2)
		p(`          (symbol`)
		p(`            (boundingBox (rectangle (pt 0 0) (pt 40 %d)))`, -height-10)
		p(`            (figure PARTBODY (rectangle (pt 5 0) (pt 35 %d)))`, -height-10)
		for pin := 1; pin <= s.pins; pin++ {
			x, y := pinAt(pin)
			inner := 5
			if x > 0 {
				inner = 35
			}
			p(`            (portImplementation (name &%d)`, pin)
			p(`              (connectLocation (figure PIN (dot (pt %d %d))))`, x, y)
			p(`              (figure PIN (path (pointList (pt %d %d) (pt %d %d)))))`, x, y, inner, y)
		}
		p(`            (keywordDisplay designator`)
		p(`              (display (figureGroupOverride PARTREFERENCE) (justify LOWERLEFT) (origin (pt 0 5)))))))`)
		p(`        (property VALUE (string "%s")))`, s.value)
	}
	p(`    )`)

	p(`  (library DESIGNS`)
	p(`    (edifLevel 0)`)
	writeTechnology("WIRE", "COMMENTTEXT")
	p(`    (cell SCHEMATIC1`)
	p(`      (cellType GENERIC)`)
	p(`      (view SCHEMATIC1`)
	p(`        (viewType SCHEMATIC)`)
	p(`        (interface)`)
	p(`        (contents`)
	type placed struct{ id, refDes string }
	var all []placed
	for pg := 1; pg <= pages; pg++ {
		p(`          (page (rename &PAGE%d "PAGE%d")`, pg, pg)
		p(`            (pageSize (rectangle (pt 0 0) (pt 1100 850)))`)
		perRow := 10
		var pins [][2]int // each part's first pin, in sheet units
		for i := 0; i < parts; i++ {
			s := symbols[i%len(symbols)]
			n := (pg-1)*parts + i + 1
			id := fmt.Sprintf("I%d", n)
			refDes := fmt.Sprintf("%s%d", s.prefix, n)
			x := 60 + 100*(i%perRow)
			y := 80 + 120*(i/perRow)
			orient := ""
			if i%5 == 4 {
				orient = " (orientation R90)"
			}
			p(`            (instance %s`, id)
			p(`              (viewRef (rename &%s_1 "%s") (cellRef %s (libraryRef SYMLIB)))`, s.id, s.name, s.id)
			p(`              (transform (origin (pt %d %d))%s)`, x, y, orient)
			p(`              (designator "%s"`, refDes)
			p(`                (stringDisplay "%s"`, refDes)
			p(`                  (display (figureGroupOverride PARTREFERENCE (textHeight 9) (visible (true))) (justify LOWERLEFT) (origin (pt %d %d)))))`, x, y-5)
			p(`              (property (rename VALUE "Value")`)
			p(`                (string`)
			p(`                  (stringDisplay "%s"`, s.value)
			p(`                    (display (figureGroupOverride PARTVALUE (visible (true))) (justify UPPERLEFT) (origin (pt %d %d))))))`, x, y+45)
			p(`              (property (rename PCB_FOOTPRINT "PCB Footprint")`)
			p(`                (string`)
			p(`                  (stringDisplay "SYN_%s"`, s.id)
			p(`                    (display (figureGroupOverride PARTVALUE (visible (false))) (origin (pt %d %d)))))))`, x, y+55)
			px, py := pinAt(1)
			pins = append(pins, [2]int{x + px, y - py})
			all = append(all, placed{id: id, refDes: refDes})
		}
		for i := 0; i+1 < parts; i++ {
			a, b := pins[i], pins[i+1]
			net := fmt.Sprintf("N$%d", (pg-1)*parts+i+1)
			p(`            (net (rename %s "%s")`, strings.ReplaceAll(net, "$", "_"), net)
			p(`              (joined`)
			p(`                (portRef &1 (instanceRef I%d))`, (pg-1)*parts+i+1)
			p(`                (portRef &1 (instanceRef I%d)))`, (pg-1)*parts+i+2)
			p(`              (figure WIRE`)
			p(`                (path (pointList (pt %d %d) (pt %d %d) (pt %d %d))))`, a[0], a[1], a[0], a[1]+20, b[0], b[1])
			if i%4 == 0 {
				gid := fmt.Sprintf("G%d_%d", pg, i)
				p(`              (instance %s`, gid)
				p(`                (viewRef GND (cellRef GND (libraryRef CAPSYM)))`)
				p(`                (transform (origin (pt %d %d))))`, a[0], a[1]+20)
			}
			p(`              )`)
		}
		p(`            (commentGraphics`)
		p(`              (annotate`)
		p(`                (stringDisplay "SYNTHETIC PAGE %d"`, pg)
		p(`                  (display (figureGroupOverride COMMENTTEXT) (justify LOWERLEFT) (origin (pt 40 820))))))`)
		p(`            (portImplementation (name (rename OFF%d "OUT%d") (display (justify LEFT) (origin (pt 1050 400))))`, pg, pg)
		p(`              (connectLocation (figure WIRE (dot (pt 1050 400))))))`)
	}
	p(`          ))))`)
	p(`  (design SCHEMATIC1`)
	p(`    (cellRef SCHEMATIC1 (libraryRef DESIGNS))`)
	p(`    (viewMap`)
	for i, pl := range all {
		des := pl.refDes
		if i%10 == 0 {
			des = fmt.Sprintf("%s%d", pl.refDes[:1], 100001+i)
		}
		p(`      (instanceBackAnnotate`)
		p(`        (instanceRef %s (viewRef SCHEMATIC1 (cellRef SCHEMATIC1 (libraryRef DESIGNS))))`, pl.id)
		p(`        (designator "%s"))`, des)
	}
	p(`      )))`)
}
