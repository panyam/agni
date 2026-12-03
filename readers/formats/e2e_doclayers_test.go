package formats

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/boardlayer"
)

// docRows counts the graphics and texts a board draws on each documentation layer (agni issue 2079),
// keyed by layer name.
func docRows(g *geom.BoardGeometry) (drawn, texts map[string]int) {
	drawn, texts = map[string]int{}, map[string]int{}
	for _, gr := range g.GetGraphics() {
		if boardlayer.DocKind(gr.GetLayer()) != "" {
			drawn[gr.GetLayer()]++
		}
	}
	for _, tx := range g.GetTexts() {
		if boardlayer.DocKind(tx.GetLayer()) != "" {
			texts[tx.GetLayer()]++
		}
	}
	return drawn, texts
}

// docLayerNames lists the layers drawn or texts name, sorted.
func docLayerNames(drawn, texts map[string]int) []string {
	set := map[string]bool{}
	for k := range drawn {
		set[k] = true
	}
	for k := range texts {
		set[k] = true
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// TestAllegroDocumentLayersMatchTheExtract holds the BeagleBone AI's documentation rows to the
// extract Allegro wrote from it, which names each drawing's class and subclass (agni issue 2079).
// Each subclass the reader keeps draws as many segments and texts as the extract lists for it.
func TestAllegroDocumentLayersMatchTheExtract(t *testing.T) {
	_, g, x := readAllegroSample(t)
	drawn, texts := docRows(g)
	want := []struct {
		layer, sub string
	}{
		{"BOARD GEOMETRY/DIMENSION.Doc", "BOARD GEOMETRY/DIMENSION"},
		{"BOARD GEOMETRY/ASSEMBLY_NOTES.Assy", "BOARD GEOMETRY/ASSEMBLY_NOTES"},
		{"F.BOARD GEOMETRY/ASSEMBLY_TOP.Assy", "BOARD GEOMETRY/ASSEMBLY_TOP"},
		{"B.BOARD GEOMETRY/ASSEMBLY_BOTTOM.Assy", "BOARD GEOMETRY/ASSEMBLY_BOTTOM"},
		{"MANUFACTURING/NCLEGEND-1-12.DrillDwg", "MANUFACTURING/NCLEGEND-1-12"},
		{"DRAWING FORMAT/OUTLINE.Doc", "DRAWING FORMAT/OUTLINE"},
		// TSILK and BSILK are subclasses the designer added, each with one text. Their names say no
		// kind, so they are documents.
		{"BOARD GEOMETRY/TSILK.Doc", "BOARD GEOMETRY/TSILK"},
		{"BOARD GEOMETRY/BSILK.Doc", "BOARD GEOMETRY/BSILK"},
	}
	for _, w := range want {
		t.Logf("%s: %d segments, %d texts", w.layer, drawn[w.layer], texts[w.layer])
		if drawn[w.layer] != x.drawn[w.sub] || texts[w.layer] != x.texts[w.sub] {
			t.Errorf("%s draws %d segments and %d texts, the extract lists %d and %d for %s",
				w.layer, drawn[w.layer], texts[w.layer], x.drawn[w.sub], x.texts[w.sub], w.sub)
		}
	}
	if got := docLayerNames(drawn, texts); len(got) != len(want) {
		t.Errorf("documentation rows %v, want the %d above", got, len(want))
	}
}

// TestAllegroODBJobsDrawTheirDocumentLayers reads pc069's two MISC DOCUMENT layers (agni issue
// 2079). DRILL-1-6 is the drill drawing of the board's 1-6 span, and OUTLINE a document.
func TestAllegroODBJobsDrawTheirDocumentLayers(t *testing.T) {
	_, g := readBoth(t, "../../tools/samples/odb/allegro/pc069/pc069c_toplevel_25.odb.tgz")
	drawn, texts := docRows(g)
	got := docLayerNames(drawn, texts)
	if want := []string{"DRILL-1-6.DrillDwg", "OUTLINE.Doc"}; !slices.Equal(got, want) {
		t.Errorf("documentation rows %v, want %v", got, want)
	}
	for _, l := range got {
		t.Logf("%s: %d graphics, %d texts", l, drawn[l], texts[l])
		if drawn[l]+texts[l] == 0 {
			t.Errorf("%s draws nothing", l)
		}
	}
}

// TestParasdrsDocumentLayersFollowEachFilesTyping reads parasdr's documentation layers from its two
// exports (agni issue 2079). The IPC-2581 export types SMASK_TOP and SMASK_BOTTOM ASSEMBLY, and the
// ODX export types the same layers DOCUMENT, with nothing in the name to say assembly. Each read
// follows its own file. ODX types OUTLINE DOCUMENT too, and IPC-2581 types it BOARD_OUTLINE, the
// board's edge. The IPC-2581 export draws each assembly polyline as one graphic, and the ODX export
// draws each of its segments as one.
func TestParasdrsDocumentLayersFollowEachFilesTyping(t *testing.T) {
	cases := []struct {
		file string
		want []string
	}{
		{"parasdr_ipc2581.xml", []string{"B.SMASK_BOTTOM.Assy", "F.SMASK_TOP.Assy"}},
		{"parasdr_odb++.xml", []string{"B.smask_bottom.Doc", "F.smask_top.Doc", "outline.Doc"}},
	}
	for _, c := range cases {
		g, err := (&Loader{}).BoardGeometry(filepath.Join(parasdr, c.file))
		if err != nil {
			t.Fatal(err)
		}
		drawn, texts := docRows(g)
		got := docLayerNames(drawn, texts)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: documentation rows %v, want %v", c.file, got, c.want)
		}
		for _, l := range got {
			t.Logf("%s %s: %d graphics, %d texts", c.file, l, drawn[l], texts[l])
		}
	}
}

// TestAltiumMechanicalLayersAreDocumentRows reads the OSP carrier's and foxBMS master's mechanical
// layers as documentation rows named as Board6 names them (agni issue 2079). Altium types a
// mechanical layer no closer than its number, so its name gives the kind. Every enabled mechanical
// layer that draws has a row. A layer past Mechanical 16 is one too (agni issue 2093). The carrier
// draws on Mechanical 31 and 32. foxBMS's master draws 5 tracks on Mechanical 57, which Board6
// names Descript, and 3 arcs on Mechanical 22, named Top Assembly. Each of those primitives writes
// Mechanical 16 in its V6 layer byte. The master leaves Mechanical 16 disabled, so it has no row.
func TestAltiumMechanicalLayersAreDocumentRows(t *testing.T) {
	cases := []struct {
		file string
		want []string
	}{
		{"../../tools/samples/altium/osp-carrier-v8/OSP_Carrier_V8.PcbDoc", []string{"Mechanical 13.Doc", "Mechanical 14.Doc",
			"Mechanical 15.Doc", "Mechanical 16.Doc", "Mechanical 2.Doc", "Mechanical 3.Doc", "Mechanical 4.Doc",
			"Mechanical 31.Doc", "Mechanical 32.Doc"}},
		{"../../tools/samples/altium/foxbms/hw-master/master.PcbDoc", []string{"Dimension.Doc", "F.Assembly Text Top.Assy",
			"B.Assembly Text Bottom.Assy", "F.Courtyard Top.Doc", "Mechanical 13.Doc", "Mechanical 2.Doc",
			"Descript.Doc", "F.Top Assembly.Assy"}},
	}
	for _, c := range cases {
		_, g := readBoth(t, c.file)
		drawn, texts := docRows(g)
		got := docLayerNames(drawn, texts)
		want := append([]string(nil), c.want...)
		sort.Strings(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: documentation rows %v, want %v", filepath.Base(c.file), got, want)
		}
		for _, l := range got {
			t.Logf("%s %s: %d graphics, %d texts", filepath.Base(c.file), l, drawn[l], texts[l])
		}
	}
}

// TestAllegroBoardSilkscreenMatchesTheExtract holds the BeagleBone AI's board geometry silkscreen to
// the extract Allegro wrote from it (agni issue 2093). Each line the extract lists on SILKSCREEN_TOP
// or SILKSCREEN_BOTTOM is a graphic on F.SilkS or B.SilkS with the same ends, and each text is a
// text there with the same string at the same place. The bottom's 404 lines are the edges of a filled logo,
// three shapes and four voids, which the reader keeps as three filled graphics with four holes (agni
// issue 2105). A filled graphic's rings count here as their edges.
func TestAllegroBoardSilkscreenMatchesTheExtract(t *testing.T) {
	_, g, x := readAllegroSample(t)
	// um rounds a coordinate to a micrometre, so a file unit and an extract mil agree.
	um := func(nm float64) int64 { return int64(math.Round(nm / 1000)) }
	key := func(ax, ay, bx, by float64) [4]int64 {
		a, b := [2]int64{um(ax), um(ay)}, [2]int64{um(bx), um(by)}
		if a[0] > b[0] || (a[0] == b[0] && a[1] > b[1]) {
			a, b = b, a
		}
		return [4]int64{a[0], a[1], b[0], b[1]}
	}
	for _, c := range []struct {
		layer, sub                  string
		lines, texts, filled, holes int
	}{
		{"F.SilkS", "BOARD GEOMETRY/SILKSCREEN_TOP", 390, 26, 0, 0},
		{"B.SilkS", "BOARD GEOMETRY/SILKSCREEN_BOTTOM", 404, 9, 3, 4},
	} {
		segs := map[[4]int64]int{}
		edges := func(pts []*geom.Point, closed bool) {
			for i := 1; i < len(pts); i++ {
				segs[key(float64(pts[i-1].GetX()), float64(pts[i-1].GetY()), float64(pts[i].GetX()), float64(pts[i].GetY()))]++
			}
			if n := len(pts); closed && n > 2 {
				segs[key(float64(pts[n-1].GetX()), float64(pts[n-1].GetY()), float64(pts[0].GetX()), float64(pts[0].GetY()))]++
			}
		}
		filled, holes := 0, 0
		for _, gr := range g.GetGraphics() {
			if gr.GetLayer() != c.layer {
				continue
			}
			pts := gr.GetShape().GetPoints()
			switch {
			case gr.GetShape().GetFill() != geom.Shape_FILL_UNSPECIFIED:
				filled++
				edges(pts, true)
				for _, h := range gr.GetHoles() {
					holes++
					edges(h.GetPoints(), true)
				}
			case len(pts) == 2:
				edges(pts, false)
			}
		}
		if filled != c.filled || holes != c.holes {
			t.Errorf("%s: %d filled graphics with %d holes, want %d with %d", c.layer, filled, holes, c.filled, c.holes)
		}
		type word struct {
			text string
			x, y int64
		}
		words := map[word]int{}
		for _, tx := range g.GetTexts() {
			if tx.GetLayer() == c.layer {
				words[word{tx.GetText(), um(float64(tx.GetAt().GetX())), um(float64(tx.GetAt().GetY()))}]++
			}
		}
		const mil = 25400.0
		if n := len(x.lines[c.sub]); n != c.lines {
			t.Fatalf("the extract lists %d lines on %s, want %d", n, c.sub, c.lines)
		}
		if n := len(x.words[c.sub]); n != c.texts {
			t.Fatalf("the extract lists %d texts on %s, want %d", n, c.sub, c.texts)
		}
		missing := 0
		for _, l := range x.lines[c.sub] {
			k := key(l[0]*mil, l[1]*mil, l[2]*mil, l[3]*mil)
			if segs[k] == 0 {
				missing++
				continue
			}
			segs[k]--
		}
		if missing > 0 {
			t.Errorf("%s: %d of the extract's %d %s lines are not drawn", c.layer, missing, c.lines, c.sub)
		}
		unread := 0
		for _, w := range x.words[c.sub] {
			k := word{w.text, um(w.x * mil), um(w.y * mil)}
			if words[k] == 0 {
				unread++
				continue
			}
			words[k]--
		}
		if unread > 0 {
			t.Errorf("%s: %d of the extract's %d %s texts are not drawn", c.layer, unread, c.texts, c.sub)
		}
	}
}

// TestAllegroDimensionsMeasureTheBoard reads fixed subclass 0xF9 as BOARD GEOMETRY/DIMENSION on a
// 16.6 board and a 17.2 one (agni issue 2093). Clay R6 (16.6) and the BeagleBone AI (17.2) each
// dimension their board's width and height, and Allegro writes the measured lengths as text. So
// each board's DIMENSION row holds the two lengths its outline spans, in the units the board
// dimensions in. No export of a 16.6 board names its dimension subclass, and these texts are the
// evidence there is.
func TestAllegroDimensionsMeasureTheBoard(t *testing.T) {
	for _, c := range []struct {
		file   string
		unitNm float64 // the nanometres in one of the dimension's units
		format string
	}{
		{clayR6 + "CLAYR6.brd", 25.4e6, "%.2f"},
		{filepath.Join(allegroBoards, "beaglebone-ai", "BeagleBone-AI.brd"), 1e6, "%.2f"},
	} {
		g, err := (&Loader{}).BoardGeometry(c.file)
		if err != nil {
			t.Fatal(err)
		}
		var minX, minY, maxX, maxY int64 = math.MaxInt64, math.MaxInt64, math.MinInt64, math.MinInt64
		for _, p := range g.GetOutline().GetPaths() {
			for _, q := range p.GetPoints() {
				minX, minY, maxX, maxY = min(minX, q.GetX()), min(minY, q.GetY()), max(maxX, q.GetX()), max(maxY, q.GetY())
			}
		}
		if minX > maxX {
			t.Fatalf("%s: no outline", filepath.Base(c.file))
		}
		var texts []string
		for _, tx := range g.GetTexts() {
			if tx.GetLayer() == "BOARD GEOMETRY/DIMENSION.Doc" {
				texts = append(texts, tx.GetText())
			}
		}
		sort.Strings(texts)
		want := []string{fmt.Sprintf(c.format, float64(maxX-minX)/c.unitNm), fmt.Sprintf(c.format, float64(maxY-minY)/c.unitNm)}
		sort.Strings(want)
		if !slices.Equal(texts, want) {
			t.Errorf("%s: DIMENSION texts %v, want the outline's width and height %v", filepath.Base(c.file), texts, want)
		}
	}
}

// TestAltiumExtendedMechanicalLayersMatchTheASCIISave holds the OSP carrier's mechanical tracks to
// the ASCII save Altium wrote of the same board (agni issue 2093). A track on a layer past
// Mechanical 16 says LAYER=MECHANICAL16 there and names its own layer in LAYER_V7, as the binary
// record does in its V7 layer id. Each such track is a graphic on that layer's row with the same
// ends, each such fill a filled graphic with the same corners, and Mechanical 16's row holds the
// tracks, arcs and fills that name no other layer.
func TestAltiumExtendedMechanicalLayersMatchTheASCIISave(t *testing.T) {
	const pcb = "../../tools/samples/altium/osp-carrier-v8/OSP_Carrier_V8.PcbDoc"
	ascii, _ := filepath.Glob(filepath.Join(filepath.Dir(pcb), "Outputs", "Assembly", "*.PcbDoc"))
	if len(ascii) != 1 {
		t.Fatalf("%s: %d ASCII saves, want 1; run `make samples-oracle`", pcb, len(ascii))
	}
	board := asciiBoard(t, ascii[0])
	ox, oy := mils(t, board["ORIGINX"]), mils(t, board["ORIGINY"])
	um := func(nm int64) int64 { return int64(math.Round(float64(nm) / 1000)) }
	key := func(x1, y1, x2, y2 int64) [4]int64 {
		a, b := [2]int64{um(x1), um(y1)}, [2]int64{um(x2), um(y2)}
		if a[0] > b[0] || (a[0] == b[0] && a[1] > b[1]) {
			a, b = b, a
		}
		return [4]int64{a[0], a[1], b[0], b[1]}
	}

	f, err := os.Open(ascii[0])
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	tracks := map[string][][4]int64{} // row -> track ends
	fills := map[string][][4]int64{}  // row -> fill corners, as the record states them
	mech16Arcs := 0
	for sc.Scan() {
		line := sc.Text()
		isTrack, isArc, isFill := strings.HasPrefix(line, "|RECORD=Track|"), strings.HasPrefix(line, "|RECORD=Arc|"), strings.HasPrefix(line, "|RECORD=Fill|")
		if !isTrack && !isArc && !isFill {
			continue
		}
		rec := map[string]string{}
		for _, kv := range strings.Split(line, "|") {
			if k, v, ok := strings.Cut(kv, "="); ok {
				if _, seen := rec[k]; !seen {
					rec[k] = v
				}
			}
		}
		layer := rec["LAYER"]
		if v7 := rec["LAYER_V7"]; v7 != "" {
			layer = v7
		}
		n, ok := strings.CutPrefix(layer, "MECHANICAL")
		if !ok || (n != "16" && n != "31" && n != "32") {
			continue
		}
		if isArc {
			if n == "16" {
				mech16Arcs++
			}
			continue
		}
		row := "Mechanical " + n + ".Doc"
		if isFill {
			fills[row] = append(fills[row], key(mils(t, rec["X1"])-ox, mils(t, rec["Y1"])-oy, mils(t, rec["X2"])-ox, mils(t, rec["Y2"])-oy))
			continue
		}
		tracks[row] = append(tracks[row], key(mils(t, rec["X1"])-ox, mils(t, rec["Y1"])-oy, mils(t, rec["X2"])-ox, mils(t, rec["Y2"])-oy))
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if n31, n32, n16 := len(tracks["Mechanical 31.Doc"]), len(tracks["Mechanical 32.Doc"]), len(tracks["Mechanical 16.Doc"]); n31 != 4 || n32 != 15 || n16 < 500 {
		t.Fatalf("the ASCII save has %d, %d and %d tracks on Mechanical 31, 32 and 16, want 4, 15 and at least 500", n31, n32, n16)
	}
	if n := len(fills["Mechanical 32.Doc"]); n != 3 {
		t.Fatalf("the ASCII save has %d fills on Mechanical 32, want 3", n)
	}

	_, g := readBoth(t, pcb)
	drawn := map[string]map[[4]int64]int{}
	filled := map[string]map[[4]int64]int{} // row -> each filled graphic's extent
	count := map[string]int{}
	for _, gr := range g.GetGraphics() {
		l := gr.GetLayer()
		count[l]++
		if pts := gr.GetShape().GetPoints(); gr.GetShape().GetFill() != geom.Shape_FILL_UNSPECIFIED && len(pts) == 4 {
			if filled[l] == nil {
				filled[l] = map[[4]int64]int{}
			}
			x0, y0, x1, y1 := pts[0].GetX(), pts[0].GetY(), pts[0].GetX(), pts[0].GetY()
			for _, p := range pts {
				x0, y0, x1, y1 = min(x0, p.GetX()), min(y0, p.GetY()), max(x1, p.GetX()), max(y1, p.GetY())
			}
			filled[l][key(x0, y0, x1, y1)]++
		} else if pts := gr.GetShape().GetPoints(); len(pts) == 2 {
			if drawn[l] == nil {
				drawn[l] = map[[4]int64]int{}
			}
			drawn[l][key(pts[0].GetX(), pts[0].GetY(), pts[1].GetX(), pts[1].GetY())]++
		}
	}
	for row, want := range tracks {
		missing := 0
		for _, k := range want {
			if drawn[row][k] == 0 {
				missing++
				continue
			}
			drawn[row][k]--
		}
		if missing > 0 {
			t.Errorf("%s: %d of the ASCII save's %d tracks are not drawn", row, missing, len(want))
		}
	}
	// Each fill draws as a filled rectangle with the record's corners (agni issue 2105). The carrier's
	// three on Mechanical 32 turn 180 degrees, which leaves a rectangle where it was.
	for row, want := range fills {
		missing := 0
		for _, k := range want {
			if filled[row][k] == 0 {
				missing++
				continue
			}
			filled[row][k]--
		}
		if missing > 0 {
			t.Errorf("%s: %d of the ASCII save's %d fills are not drawn", row, missing, len(want))
		}
	}
	for _, row := range []string{"Mechanical 31.Doc", "Mechanical 32.Doc"} {
		if count[row] != len(tracks[row])+len(fills[row]) {
			t.Errorf("%s draws %d graphics, the ASCII save has %d tracks and %d fills there", row, count[row], len(tracks[row]), len(fills[row]))
		}
	}
	if want := len(tracks["Mechanical 16.Doc"]) + mech16Arcs + len(fills["Mechanical 16.Doc"]); count["Mechanical 16.Doc"] != want {
		t.Errorf("Mechanical 16.Doc draws %d graphics, the ASCII save has %d tracks, arcs and fills there", count["Mechanical 16.Doc"], want)
	}
}
