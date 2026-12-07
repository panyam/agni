package render

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// sheetWithPage builds a minimal one-label sheet with a page size, so the synthetic worksheet
// (frame + ruler + title block) has somewhere to draw.
func sheetWithPage(suppress bool) *geom.SchematicGeometry {
	return &geom.SchematicGeometry{
		Sheets: []*geom.SheetGeometry{{
			Name:              "S1",
			Size:              &geom.BBox{Min: &geom.Point{}, Max: &geom.Point{X: 10000, Y: 8000}},
			TitleBlock:        &geom.TitleBlock{Title: "MyTitle"},
			SuppressWorksheet: suppress,
			Labels:            []*geom.Label{{Text: "N1", Origin: &geom.Point{X: 5000, Y: 4000}}},
		}},
	}
}

// TestWorksheetSuppressed checks a sheet that has its own title block, which xschem/gEDA mark
// with SuppressWorksheet. That sheet draws no synthetic worksheet furniture, while an
// unsuppressed sheet does (WS7-036). The title-block field text is the tell, and the schematic
// content renders either way.
func TestWorksheetSuppressed(t *testing.T) {
	gOn := sheetWithPage(false)
	on := SheetSVG(gOn, gOn.Sheets[0])
	if !strings.Contains(on, "MyTitle") || !strings.Contains(on, "Title:") {
		t.Errorf("unsuppressed sheet should draw the synthetic title block; got no title text")
	}

	gOff := sheetWithPage(true)
	off := SheetSVG(gOff, gOff.Sheets[0])
	if strings.Contains(off, "MyTitle") || strings.Contains(off, "Title:") || strings.Contains(off, "Id: ") {
		t.Errorf("suppressed sheet should draw no synthetic worksheet; found title-block text")
	}
	if !strings.Contains(off, ">N1<") {
		t.Errorf("suppressed sheet dropped the schematic label N1")
	}
}

// Both renderers draw one title block (agni issue 765). SheetSVG draws it in pixels, and the packed
// sheet in world units, which the sheet's scale turns back into pixels. Before, WebGL's block took
// 32% of the frame's width where SVG's took 36%, and its text sized by another rule.
func TestTitleBlockMatchesAcrossRenderers(t *testing.T) {
	for _, page := range []struct {
		name string
		w, h int64
	}{{"A4", 297_000_000, 210_000_000}, {"A0", 1_189_000_000, 841_000_000}} {
		g := sheetWithPage(false)
		sh := g.Sheets[0]
		sh.Size = &geom.BBox{Min: &geom.Point{}, Max: &geom.Point{X: page.w, Y: page.h}}
		sh.Labels[0].Origin = &geom.Point{X: page.w / 2, Y: page.h / 2}

		doc := SheetSVG(g, sh)
		var svgW, svgH, svgFont float64
		for _, line := range strings.Split(doc, "\n") {
			if strings.Contains(line, `fill="`+DefaultStyle.TitleBlockFill+`"`) && strings.HasPrefix(strings.TrimSpace(line), "<rect") {
				svgW, svgH = attrF(t, line, "width"), attrF(t, line, "height")
			}
			if strings.Contains(line, ">Title: MyTitle<") {
				svgFont = attrF(t, line, "font-size")
			}
		}
		if svgW == 0 || svgFont == 0 {
			t.Fatalf("%s: SheetSVG drew no title block", page.name)
		}

		fl, _ := worksheetLayout(g, sh)
		if got := float64(fl.tbw) * fl.scale; math.Abs(got-svgW) > 0.5 {
			t.Errorf("%s: packed title block is %.1f px wide, SVG's %.1f", page.name, got, svgW)
		}
		if got := float64(fl.tbh) * fl.scale; math.Abs(got-svgH) > 0.5 {
			t.Errorf("%s: packed title block is %.1f px tall, SVG's %.1f", page.name, got, svgH)
		}
		var font float64
		for _, l := range PackedLabels(PackSheet(g, sh)) {
			if l.GetText() == "Title: MyTitle" {
				font = float64(l.GetHeight()) * fl.scale
			}
		}
		if math.Abs(font-svgFont) > 0.5 {
			t.Errorf("%s: packed title text is %.1f px, SVG's %.1f", page.name, font, svgFont)
		}
	}
}

// attrF reads a numeric attribute off one SVG element line.
func attrF(t *testing.T, line, name string) float64 {
	t.Helper()
	i := strings.Index(line, " "+name+`="`)
	if i < 0 {
		t.Fatalf("no %s in %s", name, line)
	}
	rest := line[i+len(name)+3:]
	v, err := strconv.ParseFloat(rest[:strings.IndexByte(rest, '"')], 64)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// WithStyle keeps a switch an earlier option turned on, so options combine in any order (agni issue
// 765). Before, WithStyle after WithPinDots replaced the whole Style and the dots went away.
func TestWithStyleKeepsEarlierSwitches(t *testing.T) {
	s := resolveStyle([]Option{WithPinDots(), WithPickTargets(), WithStyle(DarkStyle)})
	if !s.PinDots || !s.PickTargets {
		t.Errorf("after WithStyle, PinDots=%v PickTargets=%v, want both kept", s.PinDots, s.PickTargets)
	}
	if s.Page != DarkStyle.Page {
		t.Errorf("WithStyle did not apply its palette: page %q, want %q", s.Page, DarkStyle.Page)
	}
}

// A KiCad sheet draws kicad-cli's default frame (agni issue 1389). kicad-cli 10.0.6's export of an
// A4 sheet draws lines 10 mm and 12 mm in from the page edge, zone ticks across the strip between
// them every 50 mm from the outer line, at 60, 110, 160, 210 and 260 mm across and 60, 110 and
// 160 mm down, and numbers the columns from 1 at the left, column 1's label centred at 35 mm,
// 11 mm down. Before, agni drew one line 2% in, with six equal columns numbered from 6 at the left.
func TestAKiCadSheetDrawsKiCadsFrame(t *testing.T) {
	g := readKiCadSheet(t, "orient-labels.kicad_sch")
	sh := g.Sheets[0]
	fl, ok := worksheetLayout(g, sh)
	if !ok {
		t.Fatal("no frame for an A4 sheet")
	}
	unit := float64(g.GetUnitNm()) / 1e6
	left, top := sh.Size.Min.X, sh.Size.Max.Y
	across := func(x int64) float64 { return math.Round(float64(x-left)*unit*1000) / 1000 }
	down := func(y int64) float64 { return math.Round(float64(top-y)*unit*1000) / 1000 }
	if got := []float64{across(fl.ol), down(fl.ot), across(fl.l), down(fl.t)}; got[0] != 10 || got[1] != 10 || got[2] != 12 || got[3] != 12 {
		t.Errorf("frame lines at %v mm (outer left, outer top, inner left, inner top), want kicad-cli's 10, 10, 12, 12", got)
	}
	var cols, rows []float64
	for _, x := range fl.colX {
		cols = append(cols, across(x))
	}
	for _, y := range fl.rowY {
		rows = append(rows, down(y))
	}
	if want := []float64{10, 60, 110, 160, 210, 260, 287}; !slices.Equal(cols, want) {
		t.Errorf("zone columns' edges at %v mm, want %v", cols, want)
	}
	if want := []float64{10, 60, 110, 160, 200}; !slices.Equal(rows, want) {
		t.Errorf("zone rows' edges at %v mm, want %v", rows, want)
	}
	var one *placedLabel
	labels := worksheetLabels(g, sh, defaultTextHeight(g, sh), DefaultStyle)
	for i := range labels {
		if labels[i].text == "1" && (one == nil || labels[i].y > one.y) {
			one = &labels[i]
		}
	}
	if one == nil || across(one.x) != 35 || down(one.y) != 11 {
		t.Errorf("column 1's top label is %+v, want it at 35 mm across and 11 mm down", one)
	}
	if got := fl.colLabel(0); got != "1" {
		t.Errorf("the leftmost column is %q, want 1", got)
	}
}

// A page too small for KiCad's millimetre frame, such as a synthetic test page 10 µm wide, takes the
// frame scaled from A4, so every line stays on the page (agni issue 1389).
func TestATinyPagesFrameStaysOnThePage(t *testing.T) {
	g := &geom.SchematicGeometry{UnitNm: 10, Sheets: []*geom.SheetGeometry{{
		Size: &geom.BBox{Min: &geom.Point{}, Max: &geom.Point{X: 1000, Y: 800}},
	}}}
	fl, ok := worksheetLayout(g, g.Sheets[0])
	if !ok {
		t.Fatal("no frame")
	}
	in := func(v, lo, hi int64) bool { return v > lo && v < hi }
	if !in(fl.ol, 0, 1000) || !in(fl.or, fl.ol, 1000) || !in(fl.ob, 0, 800) || !in(fl.ot, fl.ob, 800) || !in(fl.l, fl.ol, fl.r) || !in(fl.b, fl.ob, fl.t) {
		t.Errorf("frame outer (%d,%d)-(%d,%d), inner (%d,%d)-(%d,%d), want both inside the 1000 x 800 page", fl.ol, fl.ob, fl.or, fl.ot, fl.l, fl.b, fl.r, fl.t)
	}
	if len(fl.colX) < 3 || len(fl.rowY) < 3 {
		t.Errorf("%d column and %d row edges, want a ruler of several zones", len(fl.colX), len(fl.rowY))
	}
}
