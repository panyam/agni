package render

import (
	"encoding/binary"
	"regexp"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// docLine is a 1 mm line on layer, from (x, y) in millimetres.
func docLine(layer string, x, y int64) *geom.BoardGraphic {
	return &geom.BoardGraphic{Layer: layer, Shape: &geom.Shape{Kind: geom.Shape_KIND_POLYLINE,
		Points: []*geom.Point{{X: x * 1_000_000, Y: y * 1_000_000}, {X: (x + 1) * 1_000_000, Y: y * 1_000_000}}}}
}

// squareBoard is a 10 mm board with one part.
func squareBoard() *geom.BoardGeometry {
	mm := int64(1_000_000)
	return &geom.BoardGeometry{
		UnitNm: 1,
		Outline: &geom.BoardOutline{Paths: []*geom.Polyline{{Points: []*geom.Point{
			{X: 0, Y: 0}, {X: 10 * mm, Y: 0}, {X: 10 * mm, Y: 10 * mm}, {X: 0, Y: 10 * mm}, {X: 0, Y: 0}}}}},
		Placements: []*geom.ComponentPlacement{{RefDes: "R1", At: &geom.Point{X: 5 * mm, Y: 5 * mm},
			Pads: []*geom.Pad{{Number: "1", At: &geom.Point{X: 0, Y: 0}, Shape: "rect", Size: &geom.Point{X: mm, Y: mm}, Layers: []string{"F.Cu"}}}}},
	}
}

var mmPerPx = regexp.MustCompile(`data-mm-per-px="([^"]+)"`)

// A drawing sheet or a dimension drawn well off the board does not shrink the board in its frame
// (agni issue 2079). A documentation row opens hidden, so the frame bounds the board without it. A
// silk line as far off still grows the frame, as it did before.
func TestADocumentLayerFarOffTheBoardLeavesItsFrame(t *testing.T) {
	scale := func(b *geom.BoardGeometry) string {
		m := mmPerPx.FindStringSubmatch(BoardSVG(b))
		if m == nil {
			t.Fatal("the board SVG states no data-mm-per-px")
		}
		return m[1]
	}
	bare := scale(squareBoard())

	docs := squareBoard()
	docs.Graphics = []*geom.BoardGraphic{docLine("DRAWING_FORMAT.Doc", 400, 400), docLine("F.ASSY_TOP.Assy", -300, 0),
		docLine("NCLEGEND-1-6.DrillDwg", 0, -300)}
	docs.Texts = []*geom.BoardText{{Text: "NOTE 1", Layer: "NOTES.Doc", At: &geom.Point{X: 0, Y: 400_000_000}, Height: 1_000_000}}
	if got := scale(docs); got != bare {
		t.Errorf("documentation far off the board scales the frame to %s mm/px, want the bare board's %s", got, bare)
	}

	silk := squareBoard()
	silk.Graphics = []*geom.BoardGraphic{docLine("F.SilkS", 400, 400)}
	if got := scale(silk); got == bare {
		t.Errorf("a silk line far off the board left the frame at %s mm/px, want it grown", got)
	}
}

// A board whose only text is a document's note still labels its parts (agni issue 1263, 2079). A
// note says nothing about the parts, so the renderer adds each designator as it does for a board
// with no text.
func TestADocumentNoteLeavesThePartsLabelled(t *testing.T) {
	b := squareBoard()
	b.Texts = []*geom.BoardText{{Text: "NOTE 1", Layer: "NOTES.Doc", At: &geom.Point{X: 1_000_000, Y: 1_000_000}}}
	var refs, notes int
	for _, l := range boardLabels(b) {
		switch l.GetText() {
		case "R1":
			refs++
		case "NOTE 1":
			notes++
		}
	}
	if refs != 1 || notes != 1 {
		t.Errorf("labels hold R1 %d times and the note %d times, want each once", refs, notes)
	}

	b.Texts = append(b.Texts, &geom.BoardText{Text: "R1", Layer: "F.SilkS", At: &geom.Point{X: 5_000_000, Y: 6_000_000}, Kind: "reference"})
	if n := len(boardLabels(b)); n != 2 {
		t.Errorf("a board with silk text of its own gets %d labels, want its own 2", n)
	}
}

// An assembly row takes the fab colour of its side, as an assembly drawing is a fab drawing. A drill
// drawing and a document take the colour a layer of no known kind takes.
func TestAnAssemblyRowTakesItsSidesFabColour(t *testing.T) {
	s := resolveStyle(nil)
	cases := map[string]string{
		"F.ASSY_TOP.Assy":       s.FabFront,
		"B.ASSY_BOTTOM.Assy":    s.FabBack,
		"NCLEGEND-1-6.DrillDwg": s.SilkFront,
		"DIMENSION.Doc":         s.SilkFront,
		"F.Fab":                 s.FabFront,
		"Dwgs.User":             s.SilkFront,
	}
	for layer, want := range cases {
		if got := boardArtColor(s, layer); got != want {
			t.Errorf("%s draws in %s, want %s", layer, got, want)
		}
	}
}

// Each documentation row packs into a chunk of its own, so a board's layer sizes count it before a
// viewer shows it (agni issues 2038, 2079). The service packs every row's chunk and counts each.
func TestEachDocumentRowPacksIntoItsOwnChunk(t *testing.T) {
	b := squareBoard()
	b.Graphics = []*geom.BoardGraphic{docLine("F.SilkS", 1, 1), docLine("F.ASSY_TOP.Assy", 2, 2), docLine("DRILL-1-6.DrillDwg", 3, 3)}
	b.Texts = []*geom.BoardText{{Text: "NOTE 1", Layer: "NOTES.Doc", At: &geom.Point{X: 1_000_000, Y: 1_000_000}, Height: 1_000_000}}
	chunks := map[string]*geom.PackedSheet{}
	for _, c := range PackBoardLayers(b, FirstChunks(BoardLayers(b), true, nil)) {
		chunks[c.GetLayer()] = c
	}
	for _, layer := range []string{"F.ASSY_TOP.Assy", "DRILL-1-6.DrillDwg"} {
		if st := PayloadStatsOf(chunks[layer]); st.GetPrimitives() == 0 || st.GetBytes() == 0 {
			t.Errorf("%s packs %d primitives in %d bytes, want its line", layer, st.GetPrimitives(), st.GetBytes())
		}
	}
	if st := PayloadStatsOf(chunks["NOTES.Doc"]); st.GetLabels() != 1 {
		t.Errorf("NOTES.Doc packs %d labels, want its note", st.GetLabels())
	}
}

// A documentation row far off the board packs every line and note where it draws (agni issue
// 2093). The SVG board's frame leaves it out, and the WebGL viewer draws the packed chunk, so a reader
// who shows the row can pan and zoom to it. The chunk's vertices and labels hold its place.
func TestADocumentRowFarOffTheBoardPacksWhereItDraws(t *testing.T) {
	mm := int64(1_000_000)
	b := squareBoard()
	b.Graphics = []*geom.BoardGraphic{docLine("DRAWING_FORMAT.Doc", -400, -300)}
	b.Texts = []*geom.BoardText{{Text: "SHEET 1", Layer: "DRAWING_FORMAT.Doc", At: &geom.Point{X: 500 * mm, Y: 600 * mm}, Height: mm}}
	var sheet *geom.PackedSheet
	for _, c := range PackBoardLayers(b, []string{"DRAWING_FORMAT.Doc"}) {
		sheet = c
	}
	if sheet == nil {
		t.Fatal("the board packs no DRAWING_FORMAT.Doc chunk")
	}
	ox, oy := sheet.GetOriginX(), sheet.GetOriginY()
	verts := decodeVerts(sheet.GetVertices())
	if len(verts) != 2 {
		t.Fatalf("the chunk packs %d vertices, want the line's 2", len(verts))
	}
	if got, want := [2]int64{int64(verts[0][0]) + ox, int64(verts[0][1]) + oy}, [2]int64{-400 * mm, -300 * mm}; got != want {
		t.Errorf("the line starts at %v nm, want %v", got, want)
	}
	// A label record is 11 words, x and y first, relative to the chunk's origin as its vertices are.
	recs := sheet.GetLabelColumns().GetRecords()
	if len(recs) != 11*4 {
		t.Fatalf("the chunk packs %d bytes of labels, want the note's one record", len(recs))
	}
	at := [2]int64{int64(int32(binary.LittleEndian.Uint32(recs))) + ox, int64(int32(binary.LittleEndian.Uint32(recs[4:]))) + oy}
	if want := [2]int64{500 * mm, 600 * mm}; at != want {
		t.Errorf("the note sits at %v nm, want %v", at, want)
	}
}
