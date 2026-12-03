package altium

import (
	"maps"
	"testing"
)

// Board6 names each mechanical layer, and the layer's number says only that it is mechanical. So an
// enabled mechanical layer is a documentation row named as Board6 names it, and its name gives the
// kind and the side (agni issue 2079). The drill drawing and the drill guide are drill drawings. A
// mechanical layer Board6 leaves disabled, which Altium does not show, is no row.
func TestAltiumDocumentationLayersTakeTheirBoard6Names(t *testing.T) {
	board := props{
		"LAYER57NAME": "Dimension", "LAYER57MECHENABLED": "TRUE",
		"LAYER62NAME": "Assembly Text Top", "LAYER62MECHENABLED": "TRUE",
		"LAYER63NAME": "Assembly Text Bottom", "LAYER63MECHENABLED": "TRUE",
		"LAYER69NAME": "Mechanical 13", "LAYER69MECHENABLED": "TRUE",
		"LAYER72NAME": "Mechanical 16", "LAYER72MECHENABLED": "FALSE",
		"LAYER73NAME": "Drill Drawing",
	}
	want := map[byte]string{
		57: "Dimension.Doc",
		62: "F.Assembly Text Top.Assy",
		63: "B.Assembly Text Bottom.Assy",
		69: "Mechanical 13.Doc",
		55: "Drill Guide.DrillDwg",
		73: "Drill Drawing.DrillDwg",
	}
	if got := docLayers(board); !maps.Equal(got, want) {
		t.Errorf("documentation layers %v, want %v", got, want)
	}
}

// A mechanical layer past 16 is named by its V7 layer id (agni issue 2093). Board6 lists it as
// LAYERV7_<i>, and a newer Board6 repeats it as LAYER_V8_<i>, which names an id the V7 list lacks.
// A disabled layer, and an id that names Mechanical 16 or a copper layer, is no extended row.
func TestAltiumExtendedMechanicalLayersTakeTheirBoard6Names(t *testing.T) {
	board := props{
		"LAYERV7_14LAYERID": "16908319", "LAYERV7_14NAME": "Mechanical 31", "LAYERV7_14MECHENABLED": "TRUE",
		"LAYERV7_5LAYERID": "16908310", "LAYERV7_5NAME": "Top Assembly", "LAYERV7_5MECHENABLED": "TRUE",
		"LAYERV7_0LAYERID": "16908305", "LAYERV7_0NAME": "Mechanical 17", "LAYERV7_0MECHENABLED": "FALSE",
		"LAYER_V8_84LAYERID": "16908345", "LAYER_V8_84NAME": "Descript", "LAYER_V8_84MECHENABLED": "TRUE",
		"LAYER_V8_49LAYERID": "16908310", "LAYER_V8_49NAME": "Other Name", "LAYER_V8_49MECHENABLED": "TRUE",
		"LAYERV7_9LAYERID": "16908304", "LAYERV7_9NAME": "Mechanical 16", "LAYERV7_9MECHENABLED": "TRUE",
		"LAYERV7_8LAYERID": "16777217", "LAYERV7_8NAME": "Top Layer", "LAYERV7_8MECHENABLED": "TRUE",
	}
	want := map[uint32]string{
		0x0102001F: "Mechanical 31.Doc",
		0x01020016: "F.Top Assembly.Assy",
		0x01020039: "Descript.Doc",
	}
	if got := extendedDocLayers(board); !maps.Equal(got, want) {
		t.Errorf("extended documentation layers %v, want %v", got, want)
	}
}
