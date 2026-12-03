package kicad

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// TestOracleCorpus cross-checks the reader against real boards, and the oracle costs nothing. Every
// KiCad project has both the schematic and the .kicad_pcb, and the board file holds the netlist that
// KiCad itself resolved. So we read a design our way, read KiCad's answer for the same design, and
// compare which pins share a net.
//
// The boards are third-party designs under their own licences and live in panyam/agni-samples. They
// need the BOTH-VIEWS tarball, which is 19MB against tutorial-board's 3MB and not in the
// gate's default fetch, so this runs as its own target. `make oracle` fetches the corpus and then
// runs this test. `make browser-test` was the other suite outside the gate for a comparable
// reason, until PR 629 moved it inside. This one is still out because a browser is a fixed one-time
// install, where the corpus is 19MB fetched per cache miss.
//
// It asserts against a COMMITTED BASELINE of the disagreements rather than demanding zero, because
// several reader defects are still open and a test that has never passed teaches nothing. The
// baseline lists the reference nets we get wrong BY NAME, so a fix shrinks it, a regression grows it,
// and a change that swaps one defect for another of equal size is still caught.
//
// The corpus spans KiCad 6 to 9 file formats (agni issue 1233, where every pre-KiCad-8 board read
// empty and so passed this test by having nothing to disagree with). Six boards is still not a
// survey. Cynthion is the only one that crosses a sheet boundary with a bus VECTOR, and nobody has
// checked whether this test moves when the agni issue 561 fix is reverted. So
// TestBusVectorCrossesSheetBoundary is still the guard, on a fixture with kicad-cli's own answer
// beside it.
// Breaking the scalar sheet-pin join moves jetson by 27 lines, and that red-checked this file.
func TestOracleCorpus(t *testing.T) {
	if os.Getenv("AGNI_ORACLE") == "" {
		t.Skip("not the default suite: run `make oracle`, which fetches the both-views corpus first")
	}
	const dir = "../../tools/samples"
	boards, err := globCorpus(filepath.Join(dir, "boards", "*"))
	if err != nil || len(boards) == 0 {
		// Fatal, never skipped, because it is reached only via `make oracle`, which has already
		// fetched.
		t.Fatalf("no boards under %s/boards, run `make samples-oracle` (glob err %v)", dir, err)
	}
	baseline := readBaseline(t)
	update := os.Getenv("AGNI_ORACLE_UPDATE") != ""
	fresh := map[string][]string{}
	seen := map[string]bool{}
	for _, b := range boards {
		name := filepath.Base(b)
		t.Run(name, func(t *testing.T) {
			seen[name] = true
			got := crossCheckBoard(t, b)
			fresh[name] = got
			// make exercise-formats reads these two lines into its table.
			t.Logf("compared: which pins share a net, against the .kicad_pcb's netlist")
			t.Logf("gaps: %d", len(got))
			if update {
				return
			}
			if diff := lineDiff(baseline[name], got); diff != "" {
				t.Errorf("oracle disagreements changed for %s.\n%s\n\nIf this is an improvement, rerun with AGNI_ORACLE_UPDATE=1 to rewrite %s, and say in the commit what moved.",
					name, diff, baselinePath)
			}
		})
	}
	if update {
		writeBaseline(t, fresh)
		t.Logf("rewrote %s", baselinePath)
		return
	}
	for name := range baseline {
		if !seen[name] {
			t.Errorf("baseline names board %q, which is not in the corpus", name)
		}
	}
}

// globCorpus is filepath.Glob without macOS AppleDouble files. A tarball packed on a Mac carries a
// "._name" resource-fork shadow beside every file unless COPYFILE_DISABLE is set, and one sorts
// ahead of the real file, so it would be read as a board or as the root schematic (agni issue 812).
func globCorpus(pattern string) ([]string, error) {
	all, err := filepath.Glob(pattern)
	out := all[:0]
	for _, p := range all {
		if !strings.HasPrefix(filepath.Base(p), "._") {
			out = append(out, p)
		}
	}
	return out, err
}

// boardRoot picks the board's root schematic, the .kicad_sch with a sibling .kicad_pcb, and returns
// both paths, or two empty strings when the directory has no such pair.
func boardRoot(dir string) (root, pcb string) {
	schs, _ := globCorpus(filepath.Join(dir, "*.kicad_sch"))
	for _, s := range schs {
		if p := strings.TrimSuffix(s, ".kicad_sch") + ".kicad_pcb"; fileExists(p) {
			return s, p
		}
	}
	return "", ""
}

// baselinePath is deliberately NOT under testdata/. The docsite run specs mount that directory as a
// fixture and stamp each capture with a hash of every tracked file in it, so a baseline living there
// would restamp five tutorial captures every time a reader fix shrinks it, coupling two things that
// have nothing to do with each other.
const baselinePath = "oracle_corpus.baseline"

// crossCheckBoard reads one board both ways and returns its disagreement lines, sorted. If a board's
// two halves cannot both be read, it reports that as its single line, so the corpus records it
// rather than passing by silently skipping.
func crossCheckBoard(t *testing.T, dir string) []string {
	t.Helper()
	root, pcb := boardRoot(dir)
	if root == "" {
		// The schematics-only tarball has no copper, so there is nothing to cross-check against.
		t.Fatalf("%s has no .kicad_sch with a sibling .kicad_pcb; run `make samples-oracle`", dir)
	}
	content, err := os.ReadFile(root)
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Dir(root)
	open := func(rel string) ([]byte, error) { return os.ReadFile(filepath.Join(base, rel)) }
	openSym := func(nick string) ([]byte, error) { return os.ReadFile(filepath.Join(base, nick+".kicad_sym")) }
	d, _, err := ReadSchematicHierarchyNetsWithSymbols(root, content, open, openSym)
	if err != nil {
		t.Logf("read: does not read, the schematic: %s", errKind(err))
		return []string{"schematic does not read: " + err.Error()}
	}
	f, err := os.Open(pcb)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	board, err := Read(f, pcb)
	if err != nil {
		t.Logf("read: schematic %d parts and %d nets; does not read, the board: %s", len(d.Components), len(d.Nets), errKind(err))
		return []string{"board does not read: " + errKind(err)}
	}
	t.Logf("read: schematic %d parts and %d nets, board %d parts and %d nets", len(d.Components), len(d.Nets), len(board.Components), len(board.Nets))
	out := disagreements(pinNets(d), schematicNets(pinNets(board)))
	sort.Strings(out)
	return out
}

// errKind reduces a read error to its stable prefix. The message has a line number. That number
// makes the error useful, but it is the wrong thing to freeze into a baseline.
func errKind(err error) string {
	s := err.Error()
	if i := strings.Index(s, " at line "); i >= 0 {
		return s[:i]
	}
	return s
}

// pcbnewSplit matches a board net Pcbnew split off an unconnected net, such as
// "unconnected-(U11-GL-Pad10)_1".
var pcbnewSplit = regexp.MustCompile(`^(unconnected-\(.*\))_\d+$`)

// schematicNets undoes Pcbnew's split of an unconnected net (agni issue 2111). When several pads share
// a schematic net named "unconnected-(...)", such as pins stacked under one no-connect flag, the board
// gives each pad its own net and numbers the repeats _1, _2. kicad-cli's schematic netlist keeps them
// as one net, as testdata/nc_stacked.netnames shows, and so does our read. A schematic net name is
// unique, so a board net named for it with a suffix rejoins it.
func schematicNets(board map[string]string) map[string]string {
	out := make(map[string]string, len(board))
	for pin, net := range board {
		if m := pcbnewSplit.FindStringSubmatch(net); m != nil {
			net = m[1]
		}
		out[pin] = net
	}
	return out
}

func fileExists(p string) bool { st, err := os.Stat(p); return err == nil && !st.IsDir() }

// readBaseline parses the committed expectations. They are "## <board>" sections of one
// disagreement per line, with '#' comments elsewhere.
func readBaseline(t *testing.T) map[string][]string {
	t.Helper()
	raw, err := os.ReadFile(baselinePath)
	if err != nil {
		t.Fatalf("baseline: %v", err)
	}
	out := map[string][]string{}
	cur := ""
	for _, line := range strings.Split(string(raw), "\n") {
		switch {
		case strings.HasPrefix(line, "## "):
			cur = strings.TrimSpace(strings.TrimPrefix(line, "## "))
			out[cur] = nil
		case strings.HasPrefix(line, "#"), strings.TrimSpace(line) == "":
		case cur != "":
			out[cur] = append(out[cur], strings.TrimSpace(line))
		}
	}
	for k := range out {
		sort.Strings(out[k])
	}
	return out
}

// lineDiff reports the lines that appeared and disappeared, capped so one broad regression does not
// bury the summary.
func lineDiff(want, got []string) string {
	in := func(xs []string) map[string]bool {
		m := map[string]bool{}
		for _, x := range xs {
			m[x] = true
		}
		return m
	}
	w, g := in(want), in(got)
	var added, gone []string
	for _, x := range got {
		if !w[x] {
			added = append(added, x)
		}
	}
	for _, x := range want {
		if !g[x] {
			gone = append(gone, x)
		}
	}
	if len(added) == 0 && len(gone) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "  %d new disagreement(s), %d resolved (baseline %d, now %d)",
		len(added), len(gone), len(want), len(got))
	show := func(tag string, xs []string) {
		sort.Strings(xs)
		for i, x := range xs {
			if i == 12 {
				fmt.Fprintf(&b, "\n  %s ... and %d more", tag, len(xs)-12)
				break
			}
			fmt.Fprintf(&b, "\n  %s %s", tag, x)
		}
	}
	show("+", added)
	show("-", gone)
	return b.String()
}

// writeBaseline regenerates the committed expectations. Sorted throughout so a rewrite that changes
// nothing produces no diff.
func writeBaseline(t *testing.T, got map[string][]string) {
	t.Helper()
	var b strings.Builder
	b.WriteString(baselineHeader)
	var names []string
	for n := range got {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(&b, "\n## %s\n", n)
		lines := append([]string(nil), got[n]...)
		sort.Strings(lines)
		for _, l := range lines {
			fmt.Fprintf(&b, "%s\n", l)
		}
	}
	if err := os.WriteFile(baselinePath, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

const baselineHeader = `# Where our KiCad read still disagrees with KiCad, board by board, one line per net.
#
# This file is DATA, not a target. Every line is a defect: a net KiCad resolves that we split, or
# one we join that KiCad keeps apart. It is committed so the set is visible and so a change has to
# say which way it moved, rather than asserting a clean read nobody has yet earned. A fix removes
# lines. A regression adds them.
#
# Regenerate with:  AGNI_ORACLE_UPDATE=1 make oracle
# Never hand-edit: the whole point is that KiCad chose these, not us.
#
# Pcbnew gives each pad of an unconnected-(...) net its own net, numbered _1, _2. The comparison
# rejoins those, since the schematic keeps them as one net (agni issue 2111).
`

var _ = ir.Design{}

// The oracle's walk ignores AppleDouble shadows, which sort ahead of the files they shadow and pair
// up with each other, so without the filter "._csi" is chosen as the root and fails to parse
// (agni issue 812). This runs in the gate, where the oracle itself does not.
func TestOracleWalkSkipsAppleDouble(t *testing.T) {
	dir := t.TempDir()
	board := filepath.Join(dir, "boards", "csi")
	if err := os.MkdirAll(board, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{
		filepath.Join(dir, "boards", "._csi"),
		filepath.Join(board, "._csi.kicad_sch"), filepath.Join(board, "._csi.kicad_pcb"),
		filepath.Join(board, "csi.kicad_sch"), filepath.Join(board, "csi.kicad_pcb"),
	} {
		if err := os.WriteFile(f, []byte("(kicad)"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	boards, err := globCorpus(filepath.Join(dir, "boards", "*"))
	if err != nil || len(boards) != 1 || filepath.Base(boards[0]) != "csi" {
		t.Errorf("boards = %v (err %v), want the one real board", boards, err)
	}
	root, pcb := boardRoot(board)
	if filepath.Base(root) != "csi.kicad_sch" || filepath.Base(pcb) != "csi.kicad_pcb" {
		t.Errorf("root, pcb = %q, %q; want the real pair, not the AppleDouble shadows", root, pcb)
	}
}

func TestSchematicNetsRejoinsPcbnewsSplit(t *testing.T) {
	board := map[string]string{
		"U11.10": "unconnected-(U11-GL-Pad10)",
		"U11.11": "unconnected-(U11-GL-Pad10)_1",
		"U11.28": "unconnected-(U11-GL-Pad10)_2",
		"U30.8":  "unconnected-(U30B-DRAIN1-Pad15)_9",
		"R1.2":   "Net-(R1-Pad2)_1",
		"R2.1":   "/VBUS_1",
	}
	ours := map[string]string{
		"U11.10": "unconnected-(U11-GL-Pad10)", "U11.11": "unconnected-(U11-GL-Pad10)", "U11.28": "unconnected-(U11-GL-Pad10)",
		"U30.8": "unconnected-(U30B-DRAIN1-Pad15)", "R1.2": "Net-(R1-Pad2)_1", "R2.1": "/VBUS_1",
	}
	if d := disagreements(ours, board); len(d) != 1 {
		t.Fatalf("against the board as written, want the one merge of U11's pins, got %q", d)
	}
	got := schematicNets(board)
	if d := disagreements(ours, got); len(d) != 0 {
		t.Errorf("after rejoining Pcbnew's split, want no disagreement, got %q", d)
	}
	for pin, want := range map[string]string{"U30.8": "unconnected-(U30B-DRAIN1-Pad15)", "R1.2": "Net-(R1-Pad2)_1", "R2.1": "/VBUS_1"} {
		if got[pin] != want {
			t.Errorf("%s: got %q, want %q", pin, got[pin], want)
		}
	}
}
