package service

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/readers/formats"
)

var updatePartHashes = flag.Bool("update-part-hashes", false, "rewrite testdata/board_part_hashes_<GOARCH>.txt from the parts the service writes now")

// partHashBoards are the boards TestBoardPartsKeepTheirBytes writes parts for: KiCad boards, and
// IPC-2581 boards with cutouts, vias and plane pours. testdata/pourboard.ipc2581.xml comes from
// `go run ./tools/pourboard -cols 4 -rows 3 -planes 2 -meander 3 -parts -pins 4`.
var partHashBoards = []string{
	"testdata/pourboard.ipc2581.xml",
	"../examples/cross-probe-project/boards/jetson-cut/jetson-cut.kicad_pcb",
	"../core/render/testdata/blind-via.kicad_pcb",
	"../core/render/testdata/openings.ipc2581.xml",
	"../core/render/testdata/vias.ipc2581.xml",
}

// A board's parts are named by the hash of their bytes, and a server restores parts another server
// wrote. So the parts a board makes keep their bytes, until packedBoardVersion changes (agni issue
// 2480). A change that means to change them bumps the version and reruns this test with
// -update-part-hashes.
func TestBoardPartsKeepTheirBytes(t *testing.T) {
	var got strings.Builder
	shapes := 0
	for _, path := range partHashBoards {
		b, err := (&formats.Loader{}).BoardGeometry(path)
		if err != nil || b == nil {
			t.Fatalf("read %s: %v", path, err)
		}
		for _, nc := range b.GetNets() {
			shapes += len(nc.GetShapes())
		}
		fmt.Fprintf(&got, "# %s\n", filepath.Base(path))
		writePartHashes(&got, boardCatalogOf(t, b))
	}
	if shapes == 0 {
		t.Fatal("no test board has a pour, so the features and copper parts of pours go unchecked")
	}
	// Go fuses a multiply and an add on arm64 and not on amd64, so a part with float fields, such as
	// the footprints, can differ in its last bit between the two. Each architecture keeps its own list.
	golden := filepath.Join("testdata", "board_part_hashes_"+runtime.GOARCH+".txt")
	if *updatePartHashes {
		if err := os.WriteFile(golden, []byte(got.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v: write it on a %s machine with -update-part-hashes", err, runtime.GOARCH)
	}
	if got.String() != string(want) {
		t.Errorf("the board parts' bytes changed. If that is meant, bump packedBoardVersion and rerun with -update-part-hashes.\n%s",
			lineDiff(string(want), got.String()))
	}
}

// boardCatalogOf is the catalog of parts a service writes for b.
func boardCatalogOf(t *testing.T, b *geom.BoardGeometry) *webapi.BoardPartCatalog {
	t.Helper()
	host := keptBoardHost{
		fake: fakeLoader{
			design: &ir.Design{},
			geom:   &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{{Id: "graph"}}},
		},
		files: fstest.MapFS{"b": {Data: []byte("b"), ModTime: time.Unix(1, 0)}},
		board: b,
	}
	svc := NewDesignViewService(NewCachingLoader(host, NewDesignCache(100)), noNative{}, render.DefaultStyle, nil)
	resp, err := svc.GetParts(context.Background(), &webapi.GetPartsRequest{Snapshot: schematicWithBoard(t, svc), Kind: boardKind})
	if err != nil {
		t.Fatal(err)
	}
	return resp.GetBoard()
}

// writePartHashes lists the catalog in its own order: each layer's parts, then the board's.
func writePartHashes(w *strings.Builder, cat *webapi.BoardPartCatalog) {
	ref := func(name string, r *webapi.PartRef) {
		if r != nil {
			fmt.Fprintf(w, "  %-10s %s %d\n", name, r.GetHash(), r.GetSize())
		}
	}
	fmt.Fprintf(w, "geometry_key %s\nkeys_key %s\nunits_per_mm %g\n", cat.GetGeometryKey(), cat.GetKeysKey(), cat.GetUnitsPerMm())
	for _, lp := range cat.GetLayers() {
		fmt.Fprintf(w, "layer %s\n", lp.GetLayer())
		ref("geometry", lp.GetGeometry())
		ref("keys", lp.GetKeys())
		ref("features", lp.GetFeatures())
		ref("copper", lp.GetCopper())
	}
	fmt.Fprintln(w, "board")
	ref("stack", cat.GetStack())
	ref("stackkeys", cat.GetStackKeys())
	ref("outline", cat.GetOutline())
	ref("footprints", cat.GetFootprints())
	ref("netindex", cat.GetNetIndex())
	ref("drills", cat.GetDrills())
	ref("placements", cat.GetPlacements())
}

// lineDiff lists the lines of want and got that differ, by line number.
func lineDiff(want, got string) string {
	a, b := strings.Split(want, "\n"), strings.Split(got, "\n")
	var out strings.Builder
	for i := range max(len(a), len(b)) {
		var x, y string
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			fmt.Fprintf(&out, "line %d\n  want %s\n  got  %s\n", i+1, x, y)
		}
	}
	return out.String()
}
