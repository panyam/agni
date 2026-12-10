package ipc2581

import (
	"bytes"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
)

// streamBoard is a two-layer board with one track and one pour on L2. Each case below moves a part of it after
// the Step, where the schema does not allow it.
const streamBoard = `<IPC-2581>
 <Content>
  <DictionaryStandard units="MILLIMETER"/>
  CONTENT_LINEDESC
 </Content>
 <Ecad><CadData>
  <Layer name="L1" layerFunction="CONDUCTOR" side="TOP"/>
  <Layer name="L2" layerFunction="CONDUCTOR" side="BOTTOM"/>
  <Step name="s">
   <LayerFeature layerRef="L2"><Set net="N1"><Features>
    <Polyline><PolyBegin x="0" y="0"/><PolyStepSegment x="1" y="0"/><LineDescRef id="W1"/></Polyline>
    <Contour><Polygon><PolyBegin x="0" y="0"/><PolyStepSegment x="1" y="0"/><PolyStepSegment x="1" y="1"/><PolyStepSegment x="0" y="0"/></Polygon></Contour>
   </Features></Set></LayerFeature>
  </Step>
  LATE_LAYER
 </CadData></Ecad>
 LATE_CONTENT
</IPC-2581>`

const lineDesc = `<DictionaryLineDesc><EntryLineDesc id="W1"><LineDesc lineWidth="0.2"/></EntryLineDesc></DictionaryLineDesc>`

func streamCase(content, lateLayer, lateContent string) []byte {
	return []byte(strings.NewReplacer("CONTENT_LINEDESC", content, "LATE_LAYER", lateLayer, "LATE_CONTENT", lateContent).Replace(streamBoard))
}

// TestALateDefinitionNamesTheDrawnLayer reads boards whose layer table or width dictionary goes on
// after the LayerFeature that uses it (agni issue 2338). The LayerFeature draws as it decodes, and
// its track still takes its width and its layer name from the whole file.
func TestALateDefinitionNamesTheDrawnLayer(t *testing.T) {
	cases := []struct {
		name               string
		raw                []byte
		wantLayer          string
		wantWidth          int64
		wantDrawnAsDecoded int
	}{
		{"in order", streamCase(lineDesc, "", ""), "B.Cu", 200_000, 1},
		// A third copper layer after the Step is the bottom one, so L2 is an inner layer.
		{"a late copper layer", streamCase(lineDesc, `<Layer name="L3" layerFunction="CONDUCTOR" side="BOTTOM"/>`, ""), "In1.Cu", 200_000, 1},
		// A second Content after the Ecad gives W1's width.
		{"a late width", streamCase("", "", "<Content>"+lineDesc+"</Content>"), "B.Cu", 200_000, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, f, err := readBoardGeometry(bytes.NewReader(c.raw), "s.xml")
			if err != nil {
				t.Fatal(err)
			}
			if f.Stream.drawn != c.wantDrawnAsDecoded {
				t.Errorf("drew %d LayerFeatures as they decoded, want %d", f.Stream.drawn, c.wantDrawnAsDecoded)
			}
			if len(got.Nets) != 1 || len(got.Nets[0].Segments) != 1 {
				t.Fatalf("nets = %v, want N1 with one segment", got.Nets)
			}
			if sg := got.Nets[0].Segments[0]; sg.Layer != c.wantLayer || sg.Width != c.wantWidth {
				t.Errorf("segment on %s, %d nm wide, want %s, %d nm", sg.Layer, sg.Width, c.wantLayer, c.wantWidth)
			}
			if want := wholeTreeBoard(t, c.raw, "s.xml"); !proto.Equal(got, want) {
				t.Errorf("the board differs from the whole-tree read")
			}
		})
	}
}

// TestALayerFeatureBeforeItsDefinitionsIsDrawnAtTheEnd reads boards whose units or whose
// LayerFeature's own layer come after it (agni issue 2338). The LayerFeature is kept whole and
// drawn at the end, as the whole-tree read draws it.
func TestALayerFeatureBeforeItsDefinitionsIsDrawnAtTheEnd(t *testing.T) {
	units := `<DictionaryStandard units="MILLIMETER"/>`
	l2 := `<Layer name="L2" layerFunction="CONDUCTOR" side="BOTTOM"/>`
	cases := []struct {
		name string
		raw  []byte
	}{
		{"units after the Ecad", bytes.Replace(streamCase(lineDesc, "", "<Content>"+units+"</Content>"), []byte(units), nil, 1)},
		{"its layer after the Step", bytes.Replace(streamCase(lineDesc, l2, ""), []byte(l2), nil, 1)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, f, err := readBoardGeometry(bytes.NewReader(c.raw), "s.xml")
			if err != nil {
				t.Fatal(err)
			}
			if f.Stream.drawn != 0 {
				t.Errorf("drew %d LayerFeatures as they decoded, want 0", f.Stream.drawn)
			}
			if len(got.Nets) != 1 || len(got.Nets[0].Segments) != 1 {
				t.Fatalf("nets = %v, want N1 with one segment", got.Nets)
			}
			if sg := got.Nets[0].Segments[0]; sg.Layer != "B.Cu" || sg.Width != 200_000 || sg.B.X != 1_000_000 {
				t.Errorf("segment = %v, want B.Cu, 200000 nm wide, ending at x 1000000", sg)
			}
			if sh := got.Nets[0].Shapes; len(sh) != 1 || sh[0].Layer != "B.Cu" {
				t.Errorf("shapes = %v, want one pour on B.Cu", sh)
			}
			if want := wholeTreeBoard(t, c.raw, "s.xml"); !proto.Equal(got, want) {
				t.Errorf("the board differs from the whole-tree read")
			}
		})
	}
}

// TestALayerRedefinedAfterItsFeatureIsAnError reads a board that defines L2 again after the Step,
// as a documentation layer (agni issue 2338). L2's LayerFeature drew as copper when it decoded,
// and its documentation drawing is gone, so the read fails rather than return a board that
// differs from the whole-tree read.
func TestALayerRedefinedAfterItsFeatureIsAnError(t *testing.T) {
	raw := streamCase(lineDesc, `<Layer name="L2" layerFunction="DOCUMENT"/>`, "")
	_, err := ReadBoardGeometry(bytes.NewReader(raw), "s.xml")
	if err == nil || !strings.Contains(err.Error(), `layer "L2" is defined again`) {
		t.Fatalf("err = %v, want the redefined layer named", err)
	}
}
