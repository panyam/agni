package render

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/readers/kicad"
	"google.golang.org/protobuf/proto"
)

// chunkBoard is the tracked Jetson cut, with a plane shape cut by two holes added on In1.Cu, so the
// board has zones, pours, inner layers, text and through copper.
func chunkBoard(t *testing.T) *geom.BoardGeometry {
	t.Helper()
	path := "../../examples/cross-probe-project/boards/jetson-cut/jetson-cut.kicad_pcb"
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	b, err := kicad.ReadBoardGeometry(f, filepath.Base(path))
	if err != nil {
		t.Fatal(err)
	}
	ring := func(x0, y0, x1, y1 int64) *geom.Polyline {
		return &geom.Polyline{Points: []*geom.Point{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}}}
	}
	b.Nets[0].Shapes = append(b.Nets[0].Shapes, &geom.CopperShape{
		Layer:   "In1.Cu",
		Outline: ring(0, 0, 10_000_000, 8_000_000),
		Holes:   []*geom.Polyline{ring(1_000_000, 1_000_000, 2_000_000, 2_000_000), ring(5_000_000, 5_000_000, 6_000_000, 6_000_000)},
	})
	return b
}

// chunkNames lists every chunk a board can have: its rows and OtherChunk.
func chunkNames(b *geom.BoardGeometry) []string {
	names := []string{OtherChunk}
	for _, r := range BoardLayers(b) {
		names = append(names, r.GetName())
	}
	return names
}

// worldPrim is a primitive as the whole board would draw it: its record and its vertices in the
// board's own frame, and its key.
type worldPrim struct {
	kind, group uint8
	stroke      uint16
	pts         [][2]int64
	key         [4]string // ref_des, net, net_id, pin
}

func worldPrims(sh *geom.PackedSheet) []worldPrim {
	keys := map[uint32]*geom.PrimitiveKey{}
	for _, k := range PackedKeys(sh) {
		keys[k.GetPrimitive()] = k
	}
	v := sh.GetVertices()
	word := func(i uint32) int64 {
		return int64(int32(uint32(v[i*4]) | uint32(v[i*4+1])<<8 | uint32(v[i*4+2])<<16 | uint32(v[i*4+3])<<24))
	}
	r := sh.GetPrimitives()
	var out []worldPrim
	for i := 0; i*primRecordBytes < len(r); i++ {
		rec := r[i*primRecordBytes:]
		first := uint32(rec[4]) | uint32(rec[5])<<8 | uint32(rec[6])<<16 | uint32(rec[7])<<24
		count := uint32(rec[8]) | uint32(rec[9])<<8 | uint32(rec[10])<<16 | uint32(rec[11])<<24
		p := worldPrim{kind: rec[0], group: rec[1], stroke: uint16(rec[2]) | uint16(rec[3])<<8}
		for j := first; j < first+count; j++ {
			p.pts = append(p.pts, [2]int64{word(2*j) + sh.GetOriginX(), word(2*j+1) + sh.GetOriginY()})
		}
		if k := keys[uint32(i)]; k != nil {
			p.key = [4]string{k.GetRefDes(), k.GetNet(), k.GetNetId(), k.GetPin()}
		}
		out = append(out, p)
	}
	return out
}

// mergeChunks lays the chunks' primitives and labels out in run order, as a client merges them.
func mergeChunks(t *testing.T, chunks []*geom.PackedSheet) ([]worldPrim, []*geom.PackedLabel) {
	t.Helper()
	type piece struct {
		start uint32
		prims []worldPrim
	}
	type lpiece struct {
		start  uint32
		labels []*geom.PackedLabel
	}
	var pieces []piece
	var lpieces []lpiece
	for _, c := range chunks {
		prims := worldPrims(c)
		at := uint32(0)
		for _, r := range c.GetRuns() {
			pieces = append(pieces, piece{r.GetStart(), prims[at : at+r.GetCount()]})
			at += r.GetCount()
		}
		if int(at) != len(prims) {
			t.Fatalf("%s: runs count %d primitives, the chunk has %d", c.GetLayer(), at, len(prims))
		}
		labels := PackedLabels(c)
		for _, l := range labels {
			l.X += int32(c.GetOriginX())
			l.Y += int32(c.GetOriginY())
		}
		at = 0
		for _, r := range c.GetLabelRuns() {
			lpieces = append(lpieces, lpiece{r.GetStart(), labels[at : at+r.GetCount()]})
			at += r.GetCount()
		}
		if int(at) != len(labels) {
			t.Fatalf("%s: label runs count %d labels, the chunk has %d", c.GetLayer(), at, len(labels))
		}
	}
	sort.Slice(pieces, func(i, j int) bool { return pieces[i].start < pieces[j].start })
	sort.Slice(lpieces, func(i, j int) bool { return lpieces[i].start < lpieces[j].start })
	var prims []worldPrim
	for _, p := range pieces {
		prims = append(prims, p.prims...)
	}
	var labels []*geom.PackedLabel
	for _, p := range lpieces {
		labels = append(labels, p.labels...)
	}
	return prims, labels
}

func samePrims(t *testing.T, what string, got, want []worldPrim) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %d primitives, the whole board has %d", what, len(got), len(want))
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.kind != w.kind || g.group != w.group || g.stroke != w.stroke || g.key != w.key || len(g.pts) != len(w.pts) {
			t.Fatalf("%s: primitive %d is %+v %+v, the whole board's is %+v %+v", what, i, g.kind, g.key, w.kind, w.key)
		}
		for j := range w.pts {
			if g.pts[j] != w.pts[j] {
				t.Fatalf("%s: primitive %d point %d is %v, want %v", what, i, j, g.pts[j], w.pts[j])
			}
		}
	}
}

// Every chunk of a board, merged by its runs, is the whole board: the same primitives in the same
// order at the same points with the same keys, and the same labels in the same order. That holds
// whichever order the chunks arrive in, since the merge sorts by run.
func TestBoardChunksMergeToTheWholeBoard(t *testing.T) {
	b := chunkBoard(t)
	whole := PackBoard(b)
	want := worldPrims(whole)
	wantLabels := PackedLabels(whole)
	for _, l := range wantLabels {
		l.X += int32(whole.GetOriginX())
		l.Y += int32(whole.GetOriginY())
	}
	if len(want) < 1000 || len(wantLabels) < 10 {
		t.Fatalf("the board packs %d primitives and %d labels, want a real board", len(want), len(wantLabels))
	}
	names := chunkNames(b)
	chunks := PackBoardLayers(b, names)
	if len(chunks) < 8 {
		t.Fatalf("%d chunks, want one per drawn row", len(chunks))
	}
	reversed := append([]*geom.PackedSheet(nil), chunks...)
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}
	for _, c := range []struct {
		name   string
		chunks []*geom.PackedSheet
	}{{"in order", chunks}, {"reversed", reversed}} {
		got, gotLabels := mergeChunks(t, c.chunks)
		samePrims(t, c.name, got, want)
		if len(gotLabels) != len(wantLabels) {
			t.Fatalf("%s: %d labels, want %d", c.name, len(gotLabels), len(wantLabels))
		}
		for i := range wantLabels {
			g, w := gotLabels[i], wantLabels[i]
			if g.GetText() != w.GetText() || g.GetX() != w.GetX() || g.GetY() != w.GetY() || g.GetGroup() != w.GetGroup() {
				t.Fatalf("%s: label %d is %q at %d,%d, want %q at %d,%d", c.name, i, g.GetText(), g.GetX(), g.GetY(), w.GetText(), w.GetX(), w.GetY())
			}
		}
	}
}

// A row's chunk holds only primitives its row hides, and a chunk is left out when nothing draws in
// it. Asking for two layers answers exactly those two, in the order asked.
func TestBoardChunkHoldsOnlyItsRowsGroups(t *testing.T) {
	b := chunkBoard(t)
	rows := map[string]map[uint32]bool{}
	for _, r := range BoardLayers(b) {
		rows[r.GetName()] = map[uint32]bool{}
		for _, g := range r.GetGroups() {
			rows[r.GetName()][g] = true
		}
	}
	checked := 0
	for _, c := range PackBoardLayers(b, chunkNames(b)) {
		gs, ok := rows[c.GetLayer()]
		if !ok {
			continue
		}
		for i, p := range worldPrims(c) {
			if !gs[uint32(p.group)] {
				t.Errorf("%s: primitive %d is in group %d, which its row does not hide", c.GetLayer(), i, p.group)
			}
			checked++
		}
	}
	if checked < 1000 {
		t.Fatalf("checked %d primitives, want the whole board's", checked)
	}
	two := PackBoardLayers(b, []string{"In1.Cu", "Edge", "No.Such.Layer"})
	if len(two) != 2 || two[0].GetLayer() != "In1.Cu" || two[1].GetLayer() != "Edge" {
		t.Fatalf("asked for In1.Cu, Edge and a missing layer, got %d chunks", len(two))
	}
}

// A chunk nobody asked for costs no triangulation: asking for the edge alone triangulates nothing,
// while asking for In1.Cu triangulates its plane and its zones.
func TestBoardChunksNotAskedForAreNotTriangulated(t *testing.T) {
	b := chunkBoard(t)
	before := polygonsTriangulated.Load()
	PackBoardLayers(b, []string{"Edge"})
	if n := polygonsTriangulated.Load() - before; n != 0 {
		t.Errorf("packing the edge alone triangulated %d polygons", n)
	}
	before = polygonsTriangulated.Load()
	PackBoardLayers(b, []string{"In1.Cu"})
	if n := polygonsTriangulated.Load() - before; n == 0 {
		t.Errorf("packing In1.Cu triangulated nothing, want its plane and zones")
	}
}

// TestBoardChunksTwin writes, or with no -update checks, the twin web/src/boardchunks.test.ts merges:
// the whole board and each of its chunks, one packed sheet per file, from the same board as the
// tests above.
func TestBoardChunksTwin(t *testing.T) {
	b := chunkBoard(t)
	dir := filepath.Join("testdata", "board_chunks_twin")
	files := map[string][]byte{}
	whole, err := proto.Marshal(PackBoard(b))
	if err != nil {
		t.Fatal(err)
	}
	files["whole.binpb"] = whole
	for i, c := range PackBoardLayers(b, chunkNames(b)) {
		bs, err := proto.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		files[fmt.Sprintf("chunk%02d.binpb", i)] = bs
	}
	if *update {
		_ = os.RemoveAll(dir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, bs := range files {
			if err := os.WriteFile(filepath.Join(dir, name), bs, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("%v; run `go test ./core/render -run TestBoardChunksTwin -update`", err)
	}
	if len(entries) != len(files) {
		t.Fatalf("%s holds %d files, the packer writes %d; run `go test ./core/render -run TestBoardChunksTwin -update`", dir, len(entries), len(files))
	}
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s/%s is not what the packer writes; run `go test ./core/render -run TestBoardChunksTwin -update`", dir, name)
		}
	}
}
