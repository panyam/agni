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
