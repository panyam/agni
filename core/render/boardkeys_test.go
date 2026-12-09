package render

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/archivefs"
	"github.com/panyam/agni/readers/kicad"
	"github.com/panyam/agni/readers/odb"
)

// splitBoards are the boards the split is held on. The Jetson cut is tracked, so the gate always
// runs it. The rest are samples (make samples-oracle), and a missing one is skipped.
var splitBoards = []string{
	"../../examples/cross-probe-project/boards/jetson-cut/jetson-cut.kicad_pcb",
	"../../tools/samples/boards/jetson-agx-thor-baseboard/jetson-agx-thor-baseboard.kicad_pcb",
	"../../tools/samples/odb/kicad/jetson-agx-thor-baseboard.odb.tgz",
	"../../tools/samples/odb/kicad/glasgow-revC3.odb.tgz",
}

func readSplitBoard(t testing.TB, path string) *geom.BoardGeometry {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		if strings.Contains(filepath.ToSlash(path), "tools/samples") {
			t.Skipf("sample missing (make samples-oracle): %v", err)
		}
		t.Fatal(err)
	}
	if !strings.HasSuffix(path, ".tgz") {
		b, err := kicad.ReadBoardGeometry(bytes.NewReader(raw), filepath.Base(path))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	fsys, err := archivefs.Open(raw)
	if err != nil {
		t.Fatal(err)
	}
	root := "."
	_ = fs.WalkDir(fsys, ".", func(p string, _ fs.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(p, "matrix/matrix") {
			root = strings.TrimSuffix(p, "/matrix/matrix")
			return fs.SkipAll
		}
		return nil
	})
	sub, err := fs.Sub(fsys, root)
	if err != nil {
		t.Fatal(err)
	}
	b, err := odb.ReadBoardGeometry(sub, filepath.Base(path))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// everyLayer packs every layer of b.
func everyLayer(b *geom.BoardGeometry, opts ...Option) []*geom.PackedSheet {
	return PackBoardLayers(b, FirstChunks(BoardLayers(b, opts...), true, nil), opts...)
}

// geometryOf is a chunk with its keys left out, as bytes.
func geometryOf(t *testing.T, chunks []*geom.PackedSheet) []byte {
	t.Helper()
	var out []byte
	for _, c := range chunks {
		g := proto.Clone(c).(*geom.PackedSheet)
		g.KeyColumns = nil
		b, err := proto.MarshalOptions{Deterministic: true}.Marshal(g)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, b...)
	}
	return out
}

func keysOf(t *testing.T, keys []*geom.PackedKeys) []byte {
	t.Helper()
	var out []byte
	for _, k := range keys {
		b, err := proto.MarshalOptions{Deterministic: true}.Marshal(k)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, b...)
	}
	return out
}

func chunkKeys(chunks []*geom.PackedSheet) []*geom.PackedKeys {
	out := make([]*geom.PackedKeys, len(chunks))
	for i, c := range chunks {
		out[i] = c.GetKeyColumns()
	}
	return out
}

// The schematic reaches a packed board through its keys alone (agni issue 2048). The same board
// packed as read, with every net renamed, with every net folded into one name, and with net ids
// draws the same geometry and labels, byte for byte. Its keys differ, and rewriting the as-read keys
// with KeyJoin gives the bytes packing the joined board writes.
func TestTheSchematicReachesAPackedBoardThroughItsKeysAlone(t *testing.T) {
	for _, path := range splitBoards {
		t.Run(filepath.Base(path), func(t *testing.T) {
			b := readSplitBoard(t, path)
			asRead := everyLayer(b)
			renames, fold := map[string]string{}, map[string]string{}
			note := func(n string) {
				if n != "" {
					renames[n] = "SCH_" + n
					fold[n] = "GND"
				}
			}
			for _, nc := range b.GetNets() {
				note(nc.GetNet())
			}
			for _, pl := range b.GetPlacements() {
				for _, pad := range pl.GetPads() {
					note(pad.GetNet())
				}
			}
			for _, z := range b.GetZones() {
				note(z.GetNet())
			}
			if len(renames) < 2 {
				t.Fatalf("the board has %d nets, too few to rename", len(renames))
			}
			ids := WithNetIDs(func(n BoardNet) string { return "id:" + n.Name })
			for _, c := range []struct {
				name    string
				renames map[string]string
			}{{"renamed", renames}, {"folded into one net", fold}} {
				joined := everyLayer(RenameBoardNets(b, c.renames), ids)
				if !bytes.Equal(geometryOf(t, asRead), geometryOf(t, joined)) {
					t.Errorf("%s: the geometry differs from the board as read", c.name)
				}
				if bytes.Equal(keysOf(t, chunkKeys(asRead)), keysOf(t, chunkKeys(joined))) {
					t.Fatalf("%s: the keys did not change, so this proves nothing", c.name)
				}
				join := NewKeyJoin(b, c.renames, ids)
				var rewritten []*geom.PackedKeys
				for _, k := range chunkKeys(asRead) {
					rewritten = append(rewritten, join.Keys(k))
				}
				if !bytes.Equal(keysOf(t, rewritten), keysOf(t, chunkKeys(joined))) {
					t.Errorf("%s: the rewritten keys differ from the keys packed from the joined board", c.name)
				}
				// The geometry as read with the rewritten keys is the joined pack whole, so an answer
				// put together from the two halves is the answer packing the joined board gave.
				for i, ch := range asRead {
					merged := proto.Clone(ch).(*geom.PackedSheet)
					merged.KeyColumns = rewritten[i]
					if !proto.Equal(merged, joined[i]) {
						t.Errorf("%s: chunk %s put together from its halves differs from the joined pack", c.name, ch.GetLayer())
						break
					}
				}
				holdStackSplit(t, c.name, path, b, c.renames, ids)
			}
		})
	}
}

// holdStackSplit holds the stack's half of the split (agni issue 2051). The board's rows and its
// stack's board data, packed from the board joined with renames, net ids and part classes, are the
// bytes of the board as read. Joining the as-read stack with StackKeys gives the joined stack whole.
func holdStackSplit(t *testing.T, name, path string, b *geom.BoardGeometry, renames map[string]string, ids Option) {
	t.Helper()
	classes := WithPartClasses(func(ref string) []string {
		switch {
		case strings.HasPrefix(ref, "R"):
			return []string{"resistor"}
		case strings.HasPrefix(ref, "C"):
			return []string{"capacitor"}
		}
		return nil
	})
	renamed := RenameBoardNets(b, renames)
	if !bytes.Equal(marshalAll(t, rowsOf(BoardLayers(b))...), marshalAll(t, rowsOf(BoardLayers(renamed, ids, classes))...)) {
		t.Errorf("%s: the rows differ from the board as read", name)
	}
	asRead := BoardStack(b)
	if asRead == nil {
		if !strings.Contains(filepath.ToSlash(path), "tools/samples") {
			t.Fatalf("%s: the board states no stack, so this proves nothing", name)
		}
		return
	}
	before := marshalAll(t, asRead)
	joined := BoardStack(renamed, ids, classes)
	if !bytes.Equal(marshalAll(t, stackBoardData(asRead)), marshalAll(t, stackBoardData(joined))) {
		t.Errorf("%s: the stack's board data differs from the board as read", name)
	}
	keys := StackKeys(asRead, renames, ids, classes)
	if bytes.Equal(marshalAll(t, StackKeys(asRead, nil)), marshalAll(t, keys)) {
		t.Fatalf("%s: the stack's keys did not change, so this proves nothing", name)
	}
	put := JoinStack(asRead, keys)
	if !bytes.Equal(marshalAll(t, put), marshalAll(t, joined)) {
		t.Errorf("%s: the stack put together from its halves differs from the joined board's stack", name)
	}
	if !bytes.Equal(before, marshalAll(t, asRead)) {
		t.Errorf("%s: JoinStack changed the stack as read", name)
	}
}

// stackBoardData is view with what the schematic adds left out: each body's class and colour and each
// drill's nets.
func stackBoardData(view *geom.BoardStackView) *geom.BoardStackView {
	out := proto.Clone(view).(*geom.BoardStackView)
	for _, body := range out.GetBodies() {
		body.PartClass, body.Color = "", ""
	}
	for _, sp := range out.GetDrills() {
		sp.Net = nil
	}
	return out
}

func rowsOf(rows []*geom.BoardLayerRow) []proto.Message {
	out := make([]proto.Message, len(rows))
	for i, r := range rows {
		out[i] = r
	}
	return out
}

// marshalAll is the messages' deterministic bytes, one after another.
func marshalAll(t *testing.T, ms ...proto.Message) []byte {
	t.Helper()
	var out []byte
	for _, m := range ms {
		b, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, b...)
	}
	return out
}
