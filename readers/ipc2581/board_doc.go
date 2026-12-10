package ipc2581

import (
	"strings"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/boardlayer"
)

// docLayerNames names each documentation layer by boardlayer.DocName, keyed by the file's layer
// name (agni issue 2079). IPC-2581 types an assembly drawing ASSEMBLY, on the side the layer states.
// It types a drill drawing, dimensions and notes all DOCUMENT, so a DOCUMENT layer's kind comes from
// its name. A layer of any other function is no documentation layer.
func (f *ipcGeomFile) docLayerNames() map[string]string {
	out := map[string]string{}
	for _, l := range f.Layers {
		var kind string
		switch strings.ToUpper(l.Function) {
		case "ASSEMBLY":
			kind = boardlayer.KindAssembly
		case "DOCUMENT":
			kind = boardlayer.DocKindOf(l.Name)
		default:
			continue
		}
		side := ""
		switch strings.ToUpper(l.Side) {
		case "TOP":
			side = "front"
		case "BOTTOM":
			side = "back"
		}
		out[l.Name] = boardlayer.DocName(kind, side, l.Name)
	}
	return out
}

// docGraphics draws each documentation layer's lines, polylines and contour outlines, each on its
// documentation row (agni issue 2079). Each LayerFeature drew its own as it decoded, or at the end
// (featureSink), and this lists them in file order. A line's width is its LineDesc's, inline or from the
// dictionary. A contour draws as its outline, and its cutouts as outlines of their own.
func (f *ipcGeomFile) docGraphics() []*geom.BoardGraphic {
	var out []*geom.BoardGraphic
	for _, dl := range f.drawn {
		for _, ds := range dl.sets {
			out = append(out, ds.docs...)
		}
	}
	return out
}
