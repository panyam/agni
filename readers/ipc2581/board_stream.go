package ipc2581

import (
	"encoding/xml"
	"fmt"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// featureSink takes each LayerFeature as the decoder reaches it (agni issue 2338). A layer's
// tracks, lines and pours are most of an IPC-2581 file, so the sink draws them at once and keeps
// only the layer's pads, holes and slots in Features. The decoded tree then never holds the whole
// file's drawing. A LayerFeature arrives after the dictionaries and the layer table in a file that
// follows the schema's order. One that arrives earlier, before the file's units or its own layer
// are known, is kept whole and drawn at the end.
type featureSink struct {
	f *ipcGeomFile
	// draw is false for the whole-tree read, which keeps every LayerFeature whole.
	draw bool
	// drawn counts the LayerFeatures drawn as they decoded, for tests.
	drawn int
}

func (s *featureSink) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var lf layerFeatureEl
	if err := d.DecodeElement(&lf, &start); err != nil {
		return err
	}
	// A net the export invented for an unconnected pin is read as no net, as the design read reads
	// it (unusedNet).
	for j := range lf.Sets {
		if unusedNet(lf.Sets[j].Net) {
			lf.Sets[j].Net = ""
		}
	}
	f := s.f
	var dl *drawnLayer
	if s.draw {
		if c := f.liveDrawCtx(); c != nil && c.knows(lf.LayerRef) {
			dl = c.draw(lf)
			s.drawn++
			for j := range lf.Sets {
				lf.Sets[j].Tracks, lf.Sets[j].Lines, lf.Sets[j].Fills = nil, nil, nil
			}
		}
	}
	f.Features = append(f.Features, lf)
	f.drawn = append(f.drawn, dl)
	return nil
}

// drawCtx is what drawing a layer needs to know: the file's units and each layer's class. A track's
// width and a layer's contract name resolve at the end, from the whole file, so a dictionary or a
// layer that arrives late still names them as the whole-tree read does.
type drawCtx struct {
	nmPerUnit float64
	copper    map[string]bool
	docs      map[string]string
	known     map[string]bool
	nLayers   int
}

// liveDrawCtx is the drawing context as far as the decoder has read, or nil while the file's units
// are unknown. It is rebuilt when a layer has been added since the last call.
func (f *ipcGeomFile) liveDrawCtx() *drawCtx {
	u := f.units()
	if u == "" {
		return nil
	}
	if c := f.live; c != nil && c.nLayers == len(f.Layers) {
		return c
	}
	f.live = f.newDrawCtx()
	return f.live
}

func (f *ipcGeomFile) newDrawCtx() *drawCtx {
	c := &drawCtx{nmPerUnit: unitToNm(f.units()), copper: f.copperLayers(), docs: f.docLayerNames(), known: map[string]bool{}, nLayers: len(f.Layers)}
	for _, l := range f.Layers {
		c.known[l.Name] = true
	}
	return c
}

func (c *drawCtx) knows(layerRef string) bool { return c.known[layerRef] }

// drawnLayer is one LayerFeature's drawing, one drawnSet per Set. Each Layer field holds the file's
// layer name until resolveDrawn renames it.
type drawnLayer struct {
	layerRef string
	copper   bool
	doc      bool
	sets     []drawnSet
}

// drawnSet is one Set's drawing. shapes are its pours on a copper layer, segs its lines and then its
// tracks when it has a net, and docs its tracks, lines and pour outlines on a documentation layer.
// segW and docW give the width of each line or track, in order, and how many segments or graphics
// it drew.
type drawnSet struct {
	shapes []*geom.CopperShape
	segs   []*geom.TrackSegment
	docs   []*geom.BoardGraphic
	segW   []drawnWidth
	docW   []drawnWidth
}

// drawnWidth is a line's or track's width, by its LineDesc dictionary id or else its inline width.
// A pour outline drawn on a documentation layer has no width, and zero says so.
type drawnWidth struct {
	n      int
	ref    string
	inline int64
	zero   bool
}

func (c *drawCtx) draw(lf layerFeatureEl) *drawnLayer {
	ref := lf.LayerRef
	_, doc := c.docs[ref]
	dl := &drawnLayer{layerRef: ref, copper: c.copper[ref], doc: doc, sets: make([]drawnSet, len(lf.Sets))}
	nm := c.nmPerUnit
	for j, s := range lf.Sets {
		ds := &dl.sets[j]
		// A Set-direct Contour on a copper layer is a pour or plane, copper as etched, with its
		// cutouts as holes (agni 1357). On a fab, mask or silk layer it is drawing geometry.
		if dl.copper {
			for _, ct := range s.Fills {
				if sh := copperShape(ct, ref, nm); sh != nil {
					ds.shapes = append(ds.shapes, sh)
				}
			}
		}
		if s.Net != "" {
			for _, ln := range s.Lines {
				ds.segs = append(ds.segs, &geom.TrackSegment{
					A: ptNm(ptEl{X: ln.StartX, Y: ln.StartY}, nm), B: ptNm(ptEl{X: ln.EndX, Y: ln.EndY}, nm), Layer: ref,
				})
				ds.segW = append(ds.segW, drawnWidth{n: 1, ref: ln.DescRef.ID, inline: lenNm(ln.Desc.Width, nm)})
			}
			for _, tr := range s.Tracks {
				segs := trackSegments(tr, nm, 0, ref)
				ds.segs = append(ds.segs, segs...)
				ds.segW = append(ds.segW, drawnWidth{n: len(segs), ref: tr.lineRef, inline: lenNm(tr.lineWidth, nm)})
			}
		}
		if dl.doc {
			poly := func(pts []*geom.Point, w drawnWidth) {
				if len(pts) < 2 {
					w.n = 0
				} else {
					ds.docs = append(ds.docs, &geom.BoardGraphic{Shape: &geom.Shape{Kind: geom.Shape_KIND_POLYLINE, Points: pts}, Layer: ref})
				}
				ds.docW = append(ds.docW, w)
			}
			for _, p := range s.Tracks {
				poly(flattenPath(p, nm), drawnWidth{n: 1, ref: p.lineRef, inline: lenNm(p.lineWidth, nm)})
			}
			for _, ln := range s.Lines {
				poly([]*geom.Point{ptNm(ptEl{X: ln.StartX, Y: ln.StartY}, nm), ptNm(ptEl{X: ln.EndX, Y: ln.EndY}, nm)},
					drawnWidth{n: 1, ref: ln.DescRef.ID, inline: lenNm(ln.Desc.Width, nm)})
			}
			for _, ct := range s.Fills {
				poly(flattenPath(ct.Polygon, nm), drawnWidth{n: 1, zero: true})
				for _, cut := range ct.Cutouts {
					poly(flattenPath(cut, nm), drawnWidth{n: 1, zero: true})
				}
			}
		}
	}
	return dl
}

// resolveDrawn draws each LayerFeature kept whole, then names every drawn layer and sets every
// width from the whole file. It fails when a layer drawn as it decoded changed class later, which
// takes a layer defined twice.
func (f *ipcGeomFile) resolveDrawn() error {
	c := f.newDrawCtx()
	widths := f.lineWidths(c.nmPerUnit)
	names := f.layerNames()
	width := func(w drawnWidth) int64 {
		if w.zero {
			return 0
		}
		if v, ok := widths[w.ref]; ok {
			return v
		}
		return w.inline
	}
	for i, dl := range f.drawn {
		if dl == nil {
			dl = c.draw(f.Features[i])
			f.drawn[i] = dl
		} else if _, doc := c.docs[dl.layerRef]; dl.copper != c.copper[dl.layerRef] || dl.doc != doc {
			return fmt.Errorf("ipc2581: layer %q is defined again after its LayerFeature, with another function", dl.layerRef)
		}
		layer, docLayer := names.of(dl.layerRef), c.docs[dl.layerRef]
		for j := range dl.sets {
			ds := &dl.sets[j]
			for _, sh := range ds.shapes {
				sh.Layer = layer
			}
			k := 0
			for _, w := range ds.segW {
				v := width(w)
				for _, sg := range ds.segs[k : k+w.n] {
					sg.Layer, sg.Width = layer, v
				}
				k += w.n
			}
			k = 0
			for _, w := range ds.docW {
				for _, g := range ds.docs[k : k+w.n] {
					g.Layer, g.Width = docLayer, width(w)
				}
				k += w.n
			}
		}
	}
	return nil
}
