package relations

import (
	"context"
	"os"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/query"
	"github.com/panyam/agni/readers/edif"
	"github.com/panyam/agni/readers/kicad"
)

// TestReaderSuppliesDNP holds reader.supplies to what each reader declared (agni issue 1964). The
// KiCad schematic reader keeps each symbol's dnp token, so reader.supplies("dnp") holds there. EDIF
// has no do-not-populate flag, so it does not. The EDIF read still declares unexpanded_hierarchy,
// which shows the relation answers on that read and the missing dnp row is the declaration's.
func TestReaderSuppliesDNP(t *testing.T) {
	read := func(t *testing.T, path string, f func(*os.File) (check.Model, error)) check.Model {
		t.Helper()
		fh, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer fh.Close()
		m, err := f(fh)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		return m
	}
	ki := read(t, "../../readers/kicad/testdata/sch.kicad_sch", func(f *os.File) (check.Model, error) {
		d, err := kicad.ReadSchematic(f, "sch.kicad_sch")
		return check.NewModel(d), err
	})
	ed := read(t, "../../readers/edif/testdata/basic.edn", func(f *os.File) (check.Model, error) {
		d, err := edif.Read(f, "basic.edn")
		return check.NewModel(d), err
	})

	dnp := `reader.supplies(?c), ?c = "dnp" => ?c`
	if got := runSuppliesQuery(t, ki, dnp); got != 1 {
		t.Errorf(`KiCad: reader.supplies("dnp") answered %d rows, want 1`, got)
	}
	if got := runSuppliesQuery(t, ed, dnp); got != 0 {
		t.Errorf(`EDIF: reader.supplies("dnp") answered %d rows, want 0`, got)
	}
	if got := runSuppliesQuery(t, ed, `reader.supplies(?c), ?c = "unexpanded_hierarchy" => ?c`); got != 1 {
		t.Errorf(`EDIF: reader.supplies("unexpanded_hierarchy") answered %d rows, want 1, so the relation is not answering at all`, got)
	}
	if !ki.SuppliesDiagnostic(string(check.CapDNP)) {
		t.Error("KiCad model does not supply CapDNP")
	}
}

// runSuppliesQuery evaluates text over m and returns its row count.
func runSuppliesQuery(t *testing.T, m check.Model, text string) int {
	t.Helper()
	rows, err := (query.Naive{}).Eval(context.Background(), query.MustParse(text), query.NewBase(m))
	if err != nil {
		t.Fatalf("Eval(%q): %v", text, err)
	}
	return len(rows)
}
