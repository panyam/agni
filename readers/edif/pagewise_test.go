package edif

import (
	"bytes"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/sexpr"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
)

// readSchematicBothWays reads data as ReadSchematic does, and again with the whole tree parsed
// before any sheet is built (agni issue 2338). It fails the test when the two differ.
func readSchematicBothWays(t *testing.T, name string, data []byte) *geom.SchematicGeometry {
	t.Helper()
	got, gotErr := ReadSchematic(bytes.NewReader(data), name)
	readWholeTree = true
	want, wantErr := ReadSchematic(bytes.NewReader(data), name)
	readWholeTree = false
	switch {
	case (gotErr == nil) != (wantErr == nil):
		t.Errorf("%s: error %v, whole tree %v", name, gotErr, wantErr)
	case gotErr != nil && gotErr.Error() != wantErr.Error():
		t.Errorf("%s: error %q, whole tree %q", name, gotErr, wantErr)
	case !proto.Equal(got, want):
		t.Errorf("%s: geometry differs from the whole-tree read:\n%s", name, firstDifference(got, want))
	}
	// A lent input is read in place, and a wrong guess reads it again from its start.
	lent, lentErr := ReadSchematic(sexpr.Borrow(data), name)
	if (lentErr == nil) != (gotErr == nil) || !proto.Equal(lent, got) {
		t.Errorf("%s: a lent input reads differently (error %v)", name, lentErr)
	}
	return got
}

// firstDifference shows the first line where two geometries' text forms part.
func firstDifference(got, want *geom.SchematicGeometry) string {
	opts := prototext.MarshalOptions{Multiline: true}
	g := strings.Split(opts.Format(got), "\n")
	w := strings.Split(opts.Format(want), "\n")
	for i := 0; i < len(g) || i < len(w); i++ {
		var a, b string
		if i < len(g) {
			a = g[i]
		}
		if i < len(w) {
			b = w[i]
		}
		if a != b {
			return "line " + strconv.Itoa(i+1) + ":\n  read:       " + a + "\n  whole tree: " + b
		}
	}
	return "(the text forms match)"
}

// edifFiles lists the EDIF files under dir, following dir itself when it is a link, since WalkDir
// does not.
func edifFiles(t *testing.T, dir string) []string {
	t.Helper()
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil
	}
	var out []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".eds", ".edn", ".edf", ".edif":
			if !d.IsDir() {
				out = append(out, path)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestEveryEDIFFixtureReadsAsTheWholeTreeDoes holds ReadSchematic to the whole-tree read on every
// EDIF file the repo and the sample corpus hold (agni issue 2338).
func TestEveryEDIFFixtureReadsAsTheWholeTreeDoes(t *testing.T) {
	files := edifFiles(t, "testdata")
	fixtures := len(files)
	files = append(files, edifFiles(t, filepath.Join("..", "..", "tools", "samples"))...)
	// The count guard. testdata holds 44 EDIF files today, and a sweep over none of them passes.
	if fixtures < 40 {
		t.Fatalf("found %d EDIF fixtures under testdata, want at least 40", fixtures)
	}
	compared := 0
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		readSchematicBothWays(t, filepath.Base(f), data)
		compared++
	}
	if compared != len(files) {
		t.Fatalf("compared %d files of %d", compared, len(files))
	}
	t.Logf("compared %d EDIF files, %d of them from the sample corpus", compared, compared-fixtures)
}

// readCounted reads a fixture both ways and returns the geometry with how ReadSchematic built its
// pages.
func readCounted(t *testing.T, name string) (*geom.SchematicGeometry, pageReadStats) {
	t.Helper()
	var stats []pageReadStats
	observePageRead = func(s pageReadStats) { stats = append(stats, s) }
	defer func() { observePageRead = nil }()
	g := readSchematicBothWays(t, name, readFixture(t, name))
	// One read of a byte reader and one of a lent input.
	if len(stats) != 2 || stats[0] != stats[1] {
		t.Fatalf("%s: page reads %+v, want two alike", name, stats)
	}
	return g, stats[0]
}

// TestPagesAreBuiltAsTheyClose holds a file declaring its libraries before its pages to building
// every page as it closes (agni issue 2338).
func TestPagesAreBuiltAsTheyClose(t *testing.T) {
	for _, name := range []string{"multisheet.eds", "backannotate-only.eds", "titleblock.eds"} {
		g, st := readCounted(t, name)
		if st.built != len(g.GetSheets()) || st.kept != 0 || st.reread {
			t.Errorf("%s: %+v, want all %d pages built as they close", name, st, len(g.GetSheets()))
		}
	}
}

// TestPagesBeforeTheirLibrariesAreBuiltAtTheEnd holds a page whose cells are declared after it to the
// end of the read, and to the same geometry. Back-annotation still relabels R4.
func TestPagesBeforeTheirLibrariesAreBuiltAtTheEnd(t *testing.T) {
	g, st := readCounted(t, "design-library-first.eds")
	if st.built != 0 || st.kept != 2 || st.reread {
		t.Errorf("%+v, want both pages kept for the end", st)
	}
	if len(g.GetSheets()) != 2 {
		t.Fatalf("%d sheets, want 2", len(g.GetSheets()))
	}
	pl := g.GetSheets()[0].GetPlacements()[0]
	if pl.GetRefDes() != "R101" || pl.GetCellRef() != "Resistor" || pl.GetViewRef() != "A" {
		t.Errorf("placement %s %s %s, want R101 Resistor A", pl.GetRefDes(), pl.GetCellRef(), pl.GetViewRef())
	}
	if len(g.GetBackAnnotated()) != 1 || g.GetBackAnnotated()[0].GetDrawnRefDes() != "R4" {
		t.Errorf("back-annotated %v, want R4 relabelled", g.GetBackAnnotated())
	}
}

// TestALaterNameIsResolvedAtTheEnd holds a placement to the last name the file gives its cell, when
// a library after the page renames a cell the page used. The page is still built as it closes.
func TestALaterNameIsResolvedAtTheEnd(t *testing.T) {
	src := strings.Replace(string(readFixture(t, "renamed-after-page.eds")), `"TitleBlock_A"`, `"Resistor_B"`, 1)
	var st pageReadStats
	observePageRead = func(s pageReadStats) { st = s }
	defer func() { observePageRead = nil }()
	g := readSchematicBothWays(t, "renamed.eds", []byte(src))
	if st.built != 1 || st.reread {
		t.Errorf("%+v, want the page built as it closed", st)
	}
	if got := g.GetSheets()[0].GetPlacements()[0].GetCellRef(); got != "Resistor_B" {
		t.Errorf("cell %q, want the later name Resistor_B", got)
	}
}

// TestAWrongGuessRereadsTheWholeTree holds a read to starting over when a later library turns a cell
// a built page placed into a title-block border. The whole-tree read drops the placement.
func TestAWrongGuessRereadsTheWholeTree(t *testing.T) {
	g, st := readCounted(t, "renamed-after-page.eds")
	if !st.reread {
		t.Errorf("%+v, want the file read again", st)
	}
	sh := g.GetSheets()[0]
	if len(sh.GetPlacements()) != 0 || sh.GetTitleBlock().GetTitle() != "Demo" {
		t.Errorf("sheet places %d and titles %q, want the border as the title block", len(sh.GetPlacements()), sh.GetTitleBlock().GetTitle())
	}
}

// TestASymbolTakingAPagesNotesRereadsTheWholeTree holds a read to starting over when a view that
// held a built page draws a symbol. The symbol takes every annotation in its view, the page's too.
func TestASymbolTakingAPagesNotesRereadsTheWholeTree(t *testing.T) {
	g, st := readCounted(t, "notes-in-symbol-view.eds")
	if !st.reread {
		t.Errorf("%+v, want the file read again", st)
	}
	var notes []string
	for _, s := range g.GetSymbols() {
		for _, a := range s.GetAnnotations() {
			notes = append(notes, a.GetText())
		}
	}
	if strings.Join(notes, "|") != "Block note" {
		t.Errorf("symbol notes %q, want the page's note", notes)
	}
}

// onlyReader hides every method of a reader but Read, as an archive member's file does.
type onlyReader struct{ io.Reader }

// TestAReaderThatCannotSeekIsReadPageByPage holds a stream that cannot seek to the page-by-page read,
// through its bytes, and to the whole-tree read's geometry. A wrong guess still starts over.
func TestAReaderThatCannotSeekIsReadPageByPage(t *testing.T) {
	for _, c := range []struct {
		name   string
		reread bool
	}{{"multisheet.eds", false}, {"renamed-after-page.eds", true}} {
		data := readFixture(t, c.name)
		var stats []pageReadStats
		observePageRead = func(s pageReadStats) { stats = append(stats, s) }
		got, err := ReadSchematic(onlyReader{bytes.NewReader(data)}, c.name)
		observePageRead = nil
		if err != nil {
			t.Fatal(err)
		}
		if len(stats) != 1 || stats[0].built == 0 || stats[0].reread != c.reread {
			t.Errorf("%s: page reads %+v, want one with pages built and reread %v", c.name, stats, c.reread)
		}
		readWholeTree = true
		want, err := ReadSchematic(bytes.NewReader(data), c.name)
		readWholeTree = false
		if err != nil || !proto.Equal(got, want) {
			t.Errorf("%s: a stream reads differently from the whole tree (err %v)", c.name, err)
		}
	}
}

// TestARereadIsCounted holds SchematicRereads to counting each read that started over, and nothing
// else, so a server's diagnostics can report it.
func TestARereadIsCounted(t *testing.T) {
	before := SchematicRereads()
	if _, err := ReadSchematic(bytes.NewReader(readFixture(t, "multisheet.eds")), "multisheet.eds"); err != nil {
		t.Fatal(err)
	}
	if got := SchematicRereads() - before; got != 0 {
		t.Errorf("a read built page by page counted %d rereads, want 0", got)
	}
	if _, err := ReadSchematic(bytes.NewReader(readFixture(t, "renamed-after-page.eds")), "renamed-after-page.eds"); err != nil {
		t.Fatal(err)
	}
	if got := SchematicRereads() - before; got != 1 {
		t.Errorf("a read that started over counted %d rereads, want 1", got)
	}
}

// schematicRead reads a schematic export into geometry.
type schematicRead func(r io.Reader, sourceFile string) (*geom.SchematicGeometry, error)

// bothReads runs a schematic test against the page-by-page read and the whole-tree read, as two
// subtests (agni issue 2338). Every test that reads a fixture holds both parsers to one answer.
func bothReads(t *testing.T, test func(t *testing.T, readSchematic schematicRead)) {
	t.Helper()
	t.Run("pages", func(t *testing.T) { test(t, ReadSchematic) })
	t.Run("whole", func(t *testing.T) { test(t, readSchematicWhole) })
}
