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
// documentation row (agni issue 2079). A line's width is its LineDesc's, inline or from the
// dictionary. A contour draws as its outline, and its cutouts as outlines of their own.
func (f *ipcGeomFile) docGraphics(nmPerUnit float64) []*geom.BoardGraphic {
	names := f.docLayerNames()
	widths := f.lineWidths(nmPerUnit)
	width := func(ref, inline string) int64 {
		if w, ok := widths[ref]; ok {
			return w
		}
		return lenNm(inline, nmPerUnit)
	}
	var out []*geom.BoardGraphic
	poly := func(layer string, pts []*geom.Point, w int64) {
		if len(pts) >= 2 {
			out = append(out, &geom.BoardGraphic{Shape: &geom.Shape{Kind: geom.Shape_KIND_POLYLINE, Points: pts}, Layer: layer, Width: w})
		}
	}
	for _, lf := range f.Features {
		layer, ok := names[lf.LayerRef]
		if !ok {
			continue
		}
		for _, s := range lf.Sets {
			for _, p := range s.Tracks {
				poly(layer, flattenPath(p, nmPerUnit), width(p.lineRef, p.lineWidth))
			}
			for _, ln := range s.Lines {
				poly(layer, []*geom.Point{ptNm(ptEl{X: ln.StartX, Y: ln.StartY}, nmPerUnit), ptNm(ptEl{X: ln.EndX, Y: ln.EndY}, nmPerUnit)},
					width(ln.DescRef.ID, ln.Desc.Width))
			}
			for _, c := range s.Fills {
				poly(layer, flattenPath(c.Polygon, nmPerUnit), 0)
				for _, cut := range c.Cutouts {
					poly(layer, flattenPath(cut, nmPerUnit), 0)
				}
			}
		}
	}
	return out
}
