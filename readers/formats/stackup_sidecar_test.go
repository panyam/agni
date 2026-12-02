package formats

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// A stackup table beside a board fills the board's empty stack values on every read, through the
// host filesystem and through an FS alike (agni issue 2030).
func TestABoardReadsTheStackupTableBesideIt(t *testing.T) {
	board, err := os.ReadFile("../kicad/testdata/board_stackup.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	table := []byte("layer,epsilon_r\ndielectric 3,4.1\n")
	mem := &Loader{FS: fstest.MapFS{
		"b/board.kicad_pcb":             {Data: board},
		"b/board.kicad_pcb.stackup.csv": {Data: table},
	}}
	dir := t.TempDir()
	path := filepath.Join(dir, "board.kicad_pcb")
	if err := os.WriteFile(path, board, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".stackup.csv", table, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, read := range map[string]func() (float64, []string, error){
		"fs": func() (float64, []string, error) {
			b, err := mem.BoardGeometry("b/board.kicad_pcb")
			return dielectric3(b.GetStackup().GetLayers()), supplied3(b.GetStackup().GetLayers()), err
		},
		"host": func() (float64, []string, error) {
			b, err := (&Loader{}).BoardGeometry(path)
			return dielectric3(b.GetStackup().GetLayers()), supplied3(b.GetStackup().GetLayers()), err
		},
	} {
		er, sup, err := read()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if er != 4.1 || len(sup) != 1 || sup[0] != "epsilon_r" {
			t.Errorf("%s: dielectric 3 er %v supplied %v, want 4.1 supplied", name, er, sup)
		}
	}
}

// A kept board goes stale when a stackup table appears beside it, since the read recorded looking
// for one.
func TestAStackupTableAddedLaterStalesTheRead(t *testing.T) {
	board, err := os.ReadFile("../kicad/testdata/board_stackup.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "board.kicad_pcb")
	if err := os.WriteFile(path, board, 0o600); err != nil {
		t.Fatal(err)
	}
	touched := NewTouched()
	if _, err := (&Loader{Touched: touched}).BoardGeometry(path); err != nil {
		t.Fatal(err)
	}
	if !touched.Unchanged() {
		t.Fatal("a read with nothing changed reads as changed, so the check below proves nothing")
	}
	if err := os.WriteFile(path+".stackup.csv", []byte("layer,epsilon_r\ndielectric 3,4.1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if touched.Unchanged() {
		t.Error("the read still reads as current after a stackup table appeared beside the board")
	}
}

func dielectric3(ls []*geom.StackLayer) float64 {
	for _, l := range ls {
		if l.GetName() == "dielectric 3" {
			return l.GetEpsilonR()
		}
	}
	return 0
}

func supplied3(ls []*geom.StackLayer) []string {
	for _, l := range ls {
		if l.GetName() == "dielectric 3" {
			return l.GetSupplied()
		}
	}
	return nil
}

// A stackup table sits beside the file a designer sees: the board file, the archive a board is read
// from, or an unpacked ODB++ job's folder.
func TestStackupSidecarSitsBesideWhatTheDesignerSees(t *testing.T) {
	for in, want := range map[string]string{
		"boards/jetson.kicad_pcb":             "boards/jetson.kicad_pcb.stackup.csv",
		"boards/job.odb.7z/job/matrix/matrix": "boards/job.odb.7z.stackup.csv",
		"boards/job.tgz/odb/matrix/matrix":    "boards/job.tgz.stackup.csv",
		"boards/job.odb/matrix/matrix":        "boards/job.odb.stackup.csv",
		"boards/ipc.zip/board.xml":            "boards/ipc.zip.stackup.csv",
		"/abs/boards/jetson.kicad_pcb":        "/abs/boards/jetson.kicad_pcb.stackup.csv",
	} {
		if got := StackupSidecar(in); got != want {
			t.Errorf("StackupSidecar(%q) = %q, want %q", in, got, want)
		}
	}
}
