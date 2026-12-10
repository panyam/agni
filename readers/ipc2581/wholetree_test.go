package ipc2581

import (
	"bytes"
	"encoding/xml"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// wholeTreeBoard reads a file the way ReadBoardGeometry did before it converted each LayerFeature
// as it decoded (agni issue 2338). It decodes the whole tree, then converts it with a frozen copy
// of the copper and documentation passes. The sweep compares the reader against it.
func wholeTreeBoard(t *testing.T, raw []byte, src string) *geom.BoardGeometry {
	t.Helper()
	var f ipcGeomFile
	f.Stream = featureSink{f: &f}
	if err := xml.NewDecoder(bytes.NewReader(raw)).Decode(&f); err != nil {
		t.Fatalf("whole-tree decode %s: %v", src, err)
	}
	nmPerUnit := unitToNm(f.units())
	for i := range f.Features {
		for j := range f.Features[i].Sets {
			if unusedNet(f.Features[i].Sets[j].Net) {
				f.Features[i].Sets[j].Net = ""
			}
		}
	}
	g := &geom.BoardGeometry{UnitNm: 1, Prov: &geom.Provenance{SourceFile: src}}
	names := f.layerNames()
	docs := f.docLayerNames()
	for i, l := range f.Layers {
		if k, _ := stackKind(l.Function); k == "dielectric" {
			continue
		}
		name := names.of(l.Name)
		if d, ok := docs[l.Name]; ok {
			name = d
		}
		g.Layers = append(g.Layers, &geom.BoardLayer{Number: int32(i), Name: name, Kind: l.Function})
	}
	g.Stackup = f.stackup(names)
	if o := f.outline(nmPerUnit); o != nil {
		g.Outline = o
	}
	prims := f.primitives(nmPerUnit)
	pkgPins := f.packagePins()
	stacks := f.padstacks(nmPerUnit, prims)
	g.Placements = append(g.Placements, f.placements(src, nmPerUnit, prims, pkgPins, stacks)...)
	g.Nets = wholeTreeCopperNets(&f, nmPerUnit, prims, stacks)
	g.Padstacks = stacks.entries
	g.Graphics = append(f.graphics(nmPerUnit), wholeTreeDocGraphics(&f, nmPerUnit)...)
	return g
}

func wholeTreeCopperNets(f *ipcGeomFile, nmPerUnit float64, prims map[string]primShape, stacks *padstackIndex) []*geom.NetCopper {
	widths := f.lineWidths(nmPerUnit)
	padSize := f.copperPadIndex(nmPerUnit, prims)
	spans := f.layerSpans()
	viaWindows := f.viaWindows(nmPerUnit, prims)
	byNet := map[string]*geom.NetCopper{}
	order := []string{}
	get := func(net string) *geom.NetCopper {
		nc := byNet[net]
		if nc == nil {
			nc = &geom.NetCopper{Net: net}
			byNet[net] = nc
			order = append(order, net)
		}
		return nc
	}
	copper := f.copperLayers()
	names := f.layerNames()
	lands := f.landNets(nmPerUnit)
	for _, lf := range f.Features {
		layer := names.of(lf.LayerRef)
		for _, s := range lf.Sets {
			if copper[lf.LayerRef] {
				for _, c := range s.Fills {
					if sh := copperShape(c, layer, nmPerUnit); sh != nil {
						nc := get(s.Net)
						nc.Shapes = append(nc.Shapes, sh)
					}
				}
			}
			for _, h := range s.drills(nmPerUnit, prims) {
				if !isVia(h.plating) {
					continue
				}
				at := h.at
				net := s.Net
				if net == "" {
					net = lands[[2]int64{at.X, at.Y}]
				}
				if net == "" {
					continue
				}
				drill := h.drill
				size := padSize[padKey(net, at)]
				if size == 0 {
					size = drill
				}
				via := &geom.Via{At: at, Size: size, Drill: drill, DrillSlot: h.slot(), Padstack: stacks.via[padKey(net, at)]}
				if sp, ok := spans[lf.LayerRef]; ok {
					via.LayerFrom, via.LayerTo = names.of(sp[0]), names.of(sp[1])
				}
				viaWindows.set(via)
				nc := get(net)
				nc.Vias = append(nc.Vias, via)
			}
			if s.Net == "" {
				continue
			}
			nc := get(s.Net)
			for _, ln := range s.Lines {
				w, ok := widths[ln.DescRef.ID]
				if !ok {
					w = lenNm(ln.Desc.Width, nmPerUnit)
				}
				nc.Segments = append(nc.Segments, &geom.TrackSegment{
					A: ptNm(ptEl{X: ln.StartX, Y: ln.StartY}, nmPerUnit), B: ptNm(ptEl{X: ln.EndX, Y: ln.EndY}, nmPerUnit),
					Width: w, Layer: layer,
				})
			}
			for _, tr := range s.Tracks {
				w, ok := widths[tr.lineRef]
				if !ok && tr.lineWidth != "" {
					w = lenNm(tr.lineWidth, nmPerUnit)
				}
				nc.Segments = append(nc.Segments, trackSegments(tr, nmPerUnit, w, layer)...)
			}
		}
	}
	out := make([]*geom.NetCopper, 0, len(order))
	for _, net := range order {
		out = append(out, byNet[net])
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Net < out[j].Net })
	return out
}

func wholeTreeDocGraphics(f *ipcGeomFile, nmPerUnit float64) []*geom.BoardGraphic {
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

// ipcSweepFiles lists every IPC-2581 file the repo's tests hold, plus the sample corpus's when it
// is linked. tools/samples is a symlink in a worktree, and WalkDir does not follow one, so the walk
// starts at its target.
func ipcSweepFiles(t *testing.T) []string {
	t.Helper()
	var out []string
	roots := []string{"testdata", filepath.Join("..", "..", "core", "render", "testdata")}
	if s, err := filepath.EvalSymlinks(filepath.Join("..", "..", "tools", "samples")); err == nil {
		roots = append(roots, s)
	}
	if p := os.Getenv("AGNI_IPC_SWEEP"); p != "" {
		roots = append(roots, p)
	}
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(p), ".xml") {
				return nil
			}
			head := make([]byte, 512)
			fh, err := os.Open(p)
			if err != nil {
				return nil
			}
			n, _ := fh.Read(head)
			fh.Close()
			if bytes.Contains(head[:n], []byte("<IPC-2581")) {
				out = append(out, p)
			}
			return nil
		})
	}
	return out
}

// TestBoardGeometryMatchesTheWholeTreeRead reads every IPC-2581 file in the repo both ways, and
// wants the same board from each (agni issue 2338). AGNI_IPC_SWEEP names one more file or folder,
// such as a generated pour board.
func TestBoardGeometryMatchesTheWholeTreeRead(t *testing.T) {
	files := ipcSweepFiles(t)
	if len(files) < 12 {
		t.Fatalf("found %d IPC-2581 files, want at least 12 (the reader's and core/render's fixtures)", len(files))
	}
	compared, drawn := 0, 0
	for _, p := range files {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		got, f, err := readBoardGeometry(bytes.NewReader(raw), filepath.Base(p))
		if err != nil {
			t.Errorf("%s: %v", p, err)
			continue
		}
		want := wholeTreeBoard(t, raw, filepath.Base(p))
		if !proto.Equal(got, want) {
			t.Errorf("%s: the board differs from the whole-tree read", p)
		}
		compared++
		// Every file here states its units before its LayerFeatures, so each one draws as it decodes.
		if f.units() != "" && f.Stream.drawn != len(f.Features) {
			t.Errorf("%s: drew %d of %d LayerFeatures as they decoded, want all", p, f.Stream.drawn, len(f.Features))
		}
		drawn += f.Stream.drawn
	}
	if drawn == 0 {
		t.Errorf("no LayerFeature drew as it decoded")
	}
	t.Logf("compared %d IPC-2581 files, %d LayerFeatures drawn as they decoded", compared, drawn)
}
