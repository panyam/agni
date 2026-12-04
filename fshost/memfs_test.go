package fshost

import (
	"io"
	"io/fs"
	"testing"

	"github.com/panyam/agni/internal/sexpr"
)

func TestMemFSFilesLendTheirBytes(t *testing.T) {
	data := []byte("(kicad_pcb (version 20240108))")
	root := MemFS(map[string][]byte{"boards/a.kicad_pcb": data})
	sub, err := fs.Sub(root, "boards")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		fsys fs.FS
		path string
	}{{"MemFS", root, "boards/a.kicad_pcb"}, {"a mount's fs.Sub", sub, "a.kicad_pcb"}} {
		f, err := c.fsys.Open(c.path)
		if err != nil {
			t.Fatal(err)
		}
		l, ok := f.(sexpr.Lender)
		if !ok {
			t.Fatalf("%s: an open file is a %T, which lends nothing", c.name, f)
		}
		if b := l.BorrowBytes(); len(b) != len(data) || &b[0] != &data[0] {
			t.Errorf("%s: the file lent a copy, want the bytes MemFS holds", c.name)
		}
		got, err := io.ReadAll(f)
		if err != nil || string(got) != string(data) {
			t.Errorf("%s: reading the file gave %q, %v", c.name, got, err)
		}
		if ra, ok := f.(io.ReaderAt); !ok {
			t.Errorf("%s: an open file is no io.ReaderAt, which an archive inside a mount needs", c.name)
		} else if p := make([]byte, 9); func() bool { n, err := ra.ReadAt(p, 1); return err != nil || n != 9 }() || string(p) != "kicad_pcb" {
			t.Errorf("%s: ReadAt(1) read %q", c.name, p)
		}
		f.Close()
	}
	if f, err := root.Open("boards"); err != nil {
		t.Fatal(err)
	} else if _, ok := f.(sexpr.Lender); ok {
		t.Error("a directory lends bytes")
	}
}
