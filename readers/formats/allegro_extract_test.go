package formats

import (
	"bufio"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// allegroExtract is an Allegro ASCII extract (`extracta` output, a cds2f_<board>.txt) parsed into the
// rows the Allegro reader is held to. An `A!` row names the fields of the `S!` rows that follow it,
// and every row ends with a `!`. Coordinates are in the units the `J!` row states (mils on the
// BeagleBone AI), as decimal text.
type allegroExtract struct {
	comps map[string]extractComp // by ref-des
	pins  []extractPin           // one per component pin, connected or not
	vias  []extractVia
	pinAt map[string][2]float64 // "<ref>.<pin number>" -> board position in mils
	// widths holds every ETCH line and arc width the extract lists, in thousandths of a mil.
	widths map[int64]bool
	// padRows are the padstack rows, one per padstack and layer, in the extract's order.
	padRows []extractPadRow
	// slots are the padstacks whose ~DRILL row names an OVAL SLOT, by padstack name.
	slots map[string]extractSlot
	// shapes are the ETCH shapes, by "<layer>|<record>": the net and the voids, counted by their
	// numbers. An ETCH line or arc whose record tag has a third number is a shape's edge; 0 is
	// the outline and any other number a void.
	shapes map[string]*extractShape
	// drawn counts the lines and arcs, and texts counts the text rows, of each class and subclass
	// outside ETCH, keyed "<CLASS>/<SUBCLASS>" (agni issue 2079). An extract row of a line or an arc
	// is one segment.
	drawn, texts map[string]int
	// lines holds the end points of each line outside ETCH, in mils, keyed as drawn is (agni issue
	// 2093).
	lines map[string][][4]float64
	// words holds the string and position, in mils, of each text row outside ETCH, keyed as texts is.
	words map[string][]extractWord
}

// extractWord is one text row: its string and its position in mils.
type extractWord struct {
	text string
	x, y float64
}

type extractShape struct {
	layer, net string
	voids      map[string]bool
}

// extractPadRow is one padstack on one layer: its regular pad, thermal relief and antipad, each as
// the extract's shape word and its width and height in mils.
type extractPadRow struct {
	padstack, layer string
	pad, thermal    extractPadShape
	antipad         extractPadShape
}

// extractSlot is a slotted padstack's ~DRILL row. That row puts the drill's x and y sides in the
// PADWIDTH and PADHGHT columns, and the slot's figure, OBLONG_X or OBLONG_Y, in PADFLASH.
type extractSlot struct {
	x, y   float64 // mils
	figure string
}

type extractPadShape struct {
	shape string
	w, h  float64
}

type extractComp struct {
	sym     string
	mirror  bool
	rotDeg  float64
	x, y    float64 // mils
	value   string
	devType string
}

type extractPin struct {
	net, ref, number, name string
}

type extractVia struct {
	x, y float64 // mils
	net  string
}

func readAllegroExtract(t *testing.T, path string) *allegroExtract {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	x := &allegroExtract{comps: map[string]extractComp{}, pinAt: map[string][2]float64{}, widths: map[int64]bool{}}
	var header []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		fields := strings.Split(line, "!")
		if len(fields) < 2 {
			continue
		}
		cells := fields[1 : len(fields)-1]
		switch fields[0] {
		case "A":
			header = cells
			continue
		case "S":
		default:
			continue
		}
		row := map[string]string{}
		for i, h := range header {
			if i < len(cells) {
				row[h] = cells[i]
			}
		}
		switch header[0] {
		case "REFDES":
			x.comps[row["REFDES"]] = extractComp{
				sym:     row["SYM_NAME"],
				mirror:  row["SYM_MIRROR"] == "YES",
				rotDeg:  extractNum(t, row["SYM_ROTATE"]),
				x:       extractNum(t, row["SYM_X"]),
				y:       extractNum(t, row["SYM_Y"]),
				value:   row["COMP_VALUE"],
				devType: row["COMP_DEVICE_LABEL"],
			}
		case "NET_NAME":
			x.pins = append(x.pins, extractPin{net: row["NET_NAME"], ref: row["REFDES"], number: row["PIN_NUMBER"], name: row["PIN_NAME"]})
		case "SYM_NAME":
			if row["PIN_NUMBER"] != "" && row["REFDES"] != "" {
				x.pinAt[row["REFDES"]+"."+row["PIN_NUMBER"]] = [2]float64{extractNum(t, row["PIN_X"]), extractNum(t, row["PIN_Y"])}
			}
		case "CLASS":
			if row["CLASS"] != "ETCH" {
				if x.drawn == nil {
					x.drawn, x.texts = map[string]int{}, map[string]int{}
				}
				key := row["CLASS"] + "/" + row["SUBCLASS"]
				if x.lines == nil {
					x.lines, x.words = map[string][][4]float64{}, map[string][]extractWord{}
				}
				switch row["GRAPHIC_DATA_NAME"] {
				case "LINE", "ARC":
					x.drawn[key]++
				case "TEXT":
					x.texts[key]++
					x.words[key] = append(x.words[key], extractWord{row["GRAPHIC_DATA_7"], extractNum(t, row["GRAPHIC_DATA_1"]), extractNum(t, row["GRAPHIC_DATA_2"])})
				}
				if row["GRAPHIC_DATA_NAME"] == "LINE" {
					x.lines[key] = append(x.lines[key], [4]float64{extractNum(t, row["GRAPHIC_DATA_1"]), extractNum(t, row["GRAPHIC_DATA_2"]),
						extractNum(t, row["GRAPHIC_DATA_3"]), extractNum(t, row["GRAPHIC_DATA_4"])})
				}
			}
			// A line's width is GRAPHIC_DATA_5 and an arc's GRAPHIC_DATA_8.
			if tag := strings.Fields(row["RECORD_TAG"]); row["CLASS"] == "ETCH" && len(tag) == 3 {
				if x.shapes == nil {
					x.shapes = map[string]*extractShape{}
				}
				k := row["SUBCLASS"] + "|" + tag[0]
				s := x.shapes[k]
				if s == nil {
					s = &extractShape{layer: row["SUBCLASS"], net: row["NET_NAME"], voids: map[string]bool{}}
					x.shapes[k] = s
				}
				if tag[2] != "0" {
					s.voids[tag[2]] = true
				}
				continue
			}
			if row["CLASS"] == "ETCH" && row["NET_NAME"] != "" {
				w := map[string]string{"LINE": row["GRAPHIC_DATA_5"], "ARC": row["GRAPHIC_DATA_8"]}[row["GRAPHIC_DATA_NAME"]]
				if w != "" {
					x.widths[int64(math.Round(extractNum(t, w)*1000))] = true
				}
			}
		case "PAD_NAME":
			// The technical rows (~DRILL, ~TSM) put words in the size columns, so only the copper
			// rows are read.
			if strings.HasPrefix(row["LAYER"], "~") {
				if row["LAYER"] == "~DRILL" && slices.Contains(cells, "OVAL SLOT") {
					if x.slots == nil {
						x.slots = map[string]extractSlot{}
					}
					x.slots[row["PAD_NAME"]] = extractSlot{x: extractNum(t, row["PADWIDTH"]), y: extractNum(t, row["PADHGHT"]), figure: row["PADFLASH"]}
				}
				continue
			}
			shape := func(prefix string) extractPadShape {
				return extractPadShape{shape: row[prefix+"SHAPE1"], w: extractNum(t, row[prefix+"WIDTH"]), h: extractNum(t, row[prefix+"HGHT"])}
			}
			x.padRows = append(x.padRows, extractPadRow{padstack: row["PAD_NAME"], layer: row["LAYER"], pad: shape("PAD"), thermal: shape("TREL"), antipad: shape("APAD")})
		case "VIA_X":
			x.vias = append(x.vias, extractVia{x: extractNum(t, row["VIA_X"]), y: extractNum(t, row["VIA_Y"]), net: row["NET_NAME"]})
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return x
}

func extractNum(t *testing.T, s string) float64 {
	t.Helper()
	if s == "" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatalf("extract number %q: %v", s, err)
	}
	return v
}
