package kicad

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
)

// wireNetDesigns are the schematics the wire-map tests read: every fixture kicad-cli named the nets
// of, and the sample boards' roots.
func wireNetDesigns(t *testing.T) (roots []string) {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join("testdata", "*.netnames"))
	for _, f := range files {
		roots = append(roots, strings.TrimSuffix(f, ".netnames")+".kicad_sch")
	}
	pros, _ := filepath.Glob("../../tools/samples/boards/*/*.kicad_pro")
	if len(pros) < 6 {
		t.Fatalf("found %d sample boards, want 6 (make samples-oracle fetches them)", len(pros))
	}
	for _, p := range pros {
		roots = append(roots, strings.TrimSuffix(p, ".kicad_pro")+".kicad_sch")
	}
	return roots
}

func readRoot(t *testing.T, root string) ([]byte, func(string) ([]byte, error)) {
	t.Helper()
	content, err := os.ReadFile(root)
	if err != nil {
		t.Fatal(err)
	}
	return content, func(rel string) ([]byte, error) { return os.ReadFile(filepath.Join(filepath.Dir(root), rel)) }
}

// The design read keeps the same wire->net map the geometry read solves for, wire for wire, so the
// geometry read can take it and draw the same names (agni issue 2136).
func TestTheDesignReadKeepsTheGeometrysNetSolve(t *testing.T) {
	compared := 0
	for _, root := range wireNetDesigns(t) {
		content, open := readRoot(t, root)
		d, _, err := ReadSchematicHierarchyNets(root, content, open)
		if err != nil {
			t.Fatalf("%s: %v", root, err)
		}
		trees := newSheetTrees(open)
		want := hierWireNets(root, content, trees, projectBusAliases(root, content, trees), nil)
		got := designWireNets(d)
		if len(want) > 0 && got == nil {
			t.Errorf("%s: the design kept no wire map, and the geometry solve names %d wires", root, len(want))
			continue
		}
		if len(got) != len(want) {
			t.Errorf("%s: the design kept %d wires, the geometry solve names %d", root, len(got), len(want))
		}
		for k, w := range want {
			if got[k] != w {
				t.Errorf("%s: wire %q: the design kept %+v, the geometry solve gives %+v", root, k, got[k], w)
			}
		}
		if len(want) > 0 {
			compared++
		}
	}
	if compared < 30 {
		t.Fatalf("compared %d designs' wire maps, want at least 30", compared)
	}
}

// A geometry read given the design draws exactly what it draws alone, and allocates less, since it
// solves no nets (agni issue 2136).
func TestAGeometryReadGivenTheDesignDrawsTheSameWithoutASolve(t *testing.T) {
	for _, root := range wireNetDesigns(t) {
		content, open := readRoot(t, root)
		d, _, err := ReadSchematicHierarchyNets(root, content, open)
		if err != nil {
			t.Fatal(err)
		}
		alone, err := ReadSchematicHierarchy(root, content, open)
		if err != nil {
			t.Fatal(err)
		}
		given, err := ReadSchematicHierarchyWithDesign(root, content, open, nil, d)
		if err != nil {
			t.Fatal(err)
		}
		if !proto.Equal(alone, given) {
			t.Errorf("%s: the geometry read given the design draws differently from the read alone", root)
		}
	}
	const jetson = "../../tools/samples/boards/jetson-agx-thor-baseboard/jetson-agx-thor-baseboard.kicad_sch"
	content, open := readRoot(t, jetson)
	d, _, err := ReadSchematicHierarchyNets(jetson, content, open)
	if err != nil {
		t.Fatal(err)
	}
	alloc := func(read func()) uint64 {
		var a, b runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&a)
		read()
		runtime.ReadMemStats(&b)
		return b.TotalAlloc - a.TotalAlloc
	}
	alone := alloc(func() { _, _ = ReadSchematicHierarchy(jetson, content, open) })
	given := alloc(func() { _, _ = ReadSchematicHierarchyWithDesign(jetson, content, open, nil, d) })
	// The solve alone allocates about 35 MB on Jetson.
	if given+20<<20 > alone {
		t.Errorf("Jetson's geometry read allocates %d MB given the design and %d MB alone, want at least 20 MB less", given>>20, alone>>20)
	}
}
