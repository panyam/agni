package ipc2581

import (
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// docLayers is a board with an ASSEMBLY layer on each side, a DOCUMENT layer whose name says drill,
// and a DOCUMENT layer of notes. Each draws a polyline and a line, and the notes a contour too.
const docLayers = `<?xml version="1.0" encoding="UTF-8"?>
<IPC-2581 revision="C" xmlns="http://webstds.ipc.org/2581">
  <Content><DictionaryStandard units="MILLIMETER"/></Content>
  <Ecad name="ecad">
    <CadData>
      <Layer name="TOP" layerFunction="CONDUCTOR" side="TOP" polarity="POSITIVE"/>
      <Layer name="ASSY_A" layerFunction="ASSEMBLY" side="TOP" polarity="POSITIVE"/>
      <Layer name="ASSY_B" layerFunction="ASSEMBLY" side="BOTTOM" polarity="POSITIVE"/>
      <Layer name="DRILL_DRAWING" layerFunction="DOCUMENT" side="NONE" polarity="POSITIVE"/>
      <Layer name="NOTES" layerFunction="DOCUMENT" side="NONE" polarity="POSITIVE"/>
      <Step name="step">
        <Profile><Polygon>
          <PolyBegin x="0" y="0"/><PolyStepSegment x="10" y="0"/><PolyStepSegment x="10" y="10"/>
          <PolyStepSegment x="0" y="10"/><PolyStepSegment x="0" y="0"/>
        </Polygon></Profile>
LAYERS
      </Step>
    </CadData>
  </Ecad>
</IPC-2581>`

func docLayerFeature(layer string, contour bool) string {
	f := `        <LayerFeature layerRef="` + layer + `"><Set>
          <Features><Location x="0" y="0"/><Polyline><PolyBegin x="1" y="1"/><PolyStepSegment x="2" y="1"/><PolyStepSegment x="2" y="2"/><LineDesc lineWidth="0.1"/></Polyline></Features>
          <Features><Line startX="3" startY="3" endX="4" endY="3"><LineDesc lineWidth="0.2"/></Line></Features>`
	if contour {
		f += `
          <Features><Contour><Polygon><PolyBegin x="5" y="5"/><PolyStepSegment x="6" y="5"/><PolyStepSegment x="6" y="6"/><PolyStepSegment x="5" y="5"/></Polygon></Contour></Features>`
	}
	return f + "\n        </Set></LayerFeature>\n"
}

// A layer IPC-2581 types ASSEMBLY or DOCUMENT is drawn on a documentation row (agni issue 2079).
// ASSEMBLY is an assembly drawing on the side the layer states. A DOCUMENT layer's name gives its
// kind, so DRILL_DRAWING is a drill drawing and NOTES a document.
func TestADocumentationLayerIsDrawnOnARowOfItsKind(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		xml := strings.Replace(docLayers, "LAYERS", docLayerFeature("ASSY_A", false)+docLayerFeature("ASSY_B", false)+
			docLayerFeature("DRILL_DRAWING", false)+docLayerFeature("NOTES", true), 1)
		g, err := ReadBoardGeometry(strings.NewReader(xml), "doc.xml")
		if err != nil {
			t.Fatal(err)
		}
		byLayer := map[string][]*geom.BoardGraphic{}
		for _, gr := range g.GetGraphics() {
			byLayer[gr.GetLayer()] = append(byLayer[gr.GetLayer()], gr)
		}
		want := map[string]int{"F.ASSY_A.Assy": 2, "B.ASSY_B.Assy": 2, "DRILL_DRAWING.DrillDwg": 2, "NOTES.Doc": 3}
		if len(byLayer) != len(want) {
			t.Errorf("graphics on %d layers, want %d: %v", len(byLayer), len(want), byLayer)
		}
		for layer, n := range want {
			if len(byLayer[layer]) != n {
				t.Errorf("%s draws %d graphics, want %d", layer, len(byLayer[layer]), n)
			}
		}
		if gs := byLayer["F.ASSY_A.Assy"]; len(gs) == 2 {
			if pts := gs[0].GetShape().GetPoints(); len(pts) != 3 || pts[2].X != 2_000_000 || pts[2].Y != 2_000_000 || gs[0].GetWidth() != 100_000 {
				t.Errorf("the polyline reads as %v at width %d, want three points ending (2 mm, 2 mm) at 0.1 mm", pts, gs[0].GetWidth())
			}
			if pts := gs[1].GetShape().GetPoints(); len(pts) != 2 || pts[0].X != 3_000_000 || pts[1].X != 4_000_000 || gs[1].GetWidth() != 200_000 {
				t.Errorf("the line reads as %v at width %d, want (3 mm, 3 mm) to (4 mm, 3 mm) at 0.2 mm", pts, gs[1].GetWidth())
			}
		}
		rows := map[string]string{}
		for _, l := range g.GetLayers() {
			rows[l.GetName()] = l.GetKind()
		}
		if rows["F.ASSY_A.Assy"] != "ASSEMBLY" || rows["NOTES.Doc"] != "DOCUMENT" {
			t.Errorf("layer table %v, want the documentation rows named as their graphics, kinds verbatim", rows)
		}
	})
}

// The fab DOCUMENT layer's contour, which TestBoardGeometryDocumentLayerNotZone keeps out of the
// copper, draws as a document's graphic (agni issue 2079).
func TestADocumentLayersContourIsAGraphic(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		g := readBoardGeom(t, "board_geom_doc_zone.xml")
		n := 0
		for _, gr := range g.GetGraphics() {
			if gr.GetLayer() == "fab.Doc" {
				n++
			}
		}
		if n != 1 {
			t.Errorf("fab.Doc draws %d graphics, want its 1 contour", n)
		}
	})
}
