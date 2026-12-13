package composetest

import (
	"context"
	"crypto/sha256"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/panyam/agni"
	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/readers/formats"
)

var updateVerdictGolden = flag.Bool("update-verdict-golden", false, "rewrite testdata/verdicts.golden from this build")

// verdictCorpus lists every design file under the examples and the fetched sample boards that a
// reader claims as a netlist, by its path from the repo root.
func verdictCorpus(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, root := range []string{"examples", "tools/samples/boards"} {
		_ = filepath.WalkDir(filepath.Join("../..", root), func(path string, e fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if e.IsDir() && (e.Name() == "node_modules" || e.Name() == "testdata") {
				return filepath.SkipDir
			}
			if !e.IsDir() && formats.HasNetlist(path) {
				out = append(out, path)
			}
			return nil
		})
	}
	sort.Strings(out)
	return out
}

// verdictLines is every finding, every verdict and every row of the name-derived rail and voltage
// relations, one sorted line each.
func verdictLines(t *testing.T, e *agni.Engine, m check.Model) []string {
	t.Helper()
	fs, vs, err := check.RunAll(context.Background(), m, e.Catalog().Rules())
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range fs {
		out = append(out, fmt.Sprintf("finding %s %s %s %s", f.Rule, f.Severity, f.Subject, f.Message))
	}
	for _, v := range vs {
		out = append(out, fmt.Sprintf("verdict %s %s", check.VerdictID(v), v.Outcome))
	}
	rows, err := e.Registry().Rows(context.Background(), m)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		switch r.Relation {
		case "net.rail", "net.nominal_voltage", "net.signal_level":
			out = append(out, fmt.Sprintf("row %s %s %s", r.Relation, r.Subject, r.Value))
		}
	}
	sort.Strings(out)
	return out
}

// Every rule's findings and verdicts, and the rail and voltage relations, stay the same on every board
// of the example and sample corpus while the built-in lexicon moves into the default pack (agni 2414).
// The record holds one hash per design. On a difference, rerun with -update-verdict-golden on the
// base and on the branch, with VERDICT_GOLDEN_FULL=1, and diff the two full records.
func TestVerdictsMatchTheGoldenRecord(t *testing.T) {
	e, err := agni.New()
	if err != nil {
		t.Fatal(err)
	}
	full := os.Getenv("VERDICT_GOLDEN_FULL") != ""
	var b strings.Builder
	var designs, lines int
	for _, path := range verdictCorpus(t) {
		d, err := (&formats.Loader{}).ReadDesign(path)
		if err != nil {
			continue
		}
		designs++
		got := verdictLines(t, e, check.NewModel(d))
		lines += len(got)
		rel, _ := filepath.Rel("../..", path)
		rel = filepath.ToSlash(rel)
		if full {
			for _, l := range got {
				fmt.Fprintf(&b, "%s %s\n", rel, l)
			}
			continue
		}
		fmt.Fprintf(&b, "%s %d %x\n", rel, len(got), sha256.Sum256([]byte(strings.Join(got, "\n"))))
	}
	if designs < 100 || lines < 10000 {
		t.Fatalf("the corpus read %d designs and %d lines, so the record proves little; run make samples-oracle", designs, lines)
	}
	golden := "testdata/verdicts.golden"
	if full {
		golden = "testdata/verdicts.full"
	}
	if *updateVerdictGolden {
		if err := os.WriteFile(golden, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != b.String() {
		gotLines, wantLines := strings.Split(b.String(), "\n"), strings.Split(string(want), "\n")
		wantSet := map[string]bool{}
		for _, l := range wantLines {
			wantSet[l] = true
		}
		for _, l := range gotLines {
			if !wantSet[l] {
				t.Errorf("differs from the record: %s", l)
			}
		}
		t.Fatalf("the verdicts differ from %s on the designs above", golden)
	}
}
