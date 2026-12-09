package formats

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
)

// cadenceOracleBaseline holds the known differences of the Cadence corpus's oracle rows (agni 2098).
// Each line is "<format>\t<file>\t<difference>", so each row rewrites only its own lines.
const cadenceOracleBaseline = "testdata/cadence_oracle.baseline"

const cadenceBaselineHeader = `# Known differences between each Cadence corpus file's read and a second source for the same design
# (agni 2098). make exercise-formats runs TestOrCADOracleCorpus and TestIPC2581OracleCorpus, and
# each row fails only on a difference this file does not hold.
# AGNI_CADENCE_ORACLE_UPDATE=1 go test ./readers/formats/ -run 'Test(OrCAD|IPC2581)OracleCorpus'
# rewrites a row's lines once the move is understood.
`

// cadenceOracle runs one row: it logs the three lines exercises/formats.sh reads, and holds diffs
// to the baseline's lines for format and file. The files are in the corpus the default suite
// already reads, so the rows run in every go test as well as in the exercise.
func cadenceOracle(t *testing.T, format, file, compared string, read func() (string, []string, error)) {
	t.Helper()
	what, diffs, err := read()
	if err != nil {
		what, diffs = "does not read, "+errKind(err), []string{"error: " + errKind(err)}
	}
	// make exercise-formats reads these three lines into its table.
	t.Logf("read: %s", what)
	t.Logf("compared: %s", compared)
	t.Logf("gaps: %d", len(diffs))

	prefix := format + "\t" + file + "\t"
	var mine []string
	for _, d := range diffs {
		mine = append(mine, prefix+d)
	}
	sort.Strings(mine)
	raw, rerr := os.ReadFile(cadenceOracleBaseline)
	if rerr != nil && !os.IsNotExist(rerr) {
		t.Fatal(rerr)
	}
	var others, want []string
	for _, l := range strings.Split(string(raw), "\n") {
		switch {
		case l == "" || strings.HasPrefix(l, "#"):
		case strings.HasPrefix(l, prefix):
			want = append(want, l)
		default:
			others = append(others, l)
		}
	}
	if os.Getenv("AGNI_CADENCE_ORACLE_UPDATE") != "" {
		all := append(others, mine...)
		sort.Strings(all)
		body := cadenceBaselineHeader + strings.Join(all, "\n")
		if len(all) > 0 {
			body += "\n"
		}
		if err := os.WriteFile(cadenceOracleBaseline, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("rewrote %s with %d lines for %s %s", cadenceOracleBaseline, len(mine), format, file)
		return
	}
	if added, gone := setDiff(mine, want), setDiff(want, mine); len(added)+len(gone) > 0 {
		t.Errorf("%s %s moved against %s (AGNI_CADENCE_ORACLE_UPDATE=1 rewrites it once the move is understood)\nnew differences (%d):\n  %s\nno longer different (%d):\n  %s",
			format, file, cadenceOracleBaseline, len(added), capLines(added), len(gone), capLines(gone))
	}
}

// netlistDiffs compares a design's pins and parts with pstxnet.dat, the netlist Capture handed
// Allegro. A pin row is "REF.PIN~FIRST" (pinGroups), so a pin on a different net, whatever either
// side names it, shows as one row on each side.
func netlistDiffs(t *testing.T, file string) (string, []string, error) {
	d, err := (&Loader{FlattenHierarchy: true}).ReadDesign(clayR6 + file)
	if err != nil {
		return "", nil, err
	}
	rows := readPstxnet(t, clayR6+"pstxnet.dat")
	// A count guard, so a netlist that read empty cannot pass by comparing nothing.
	if len(rows) < 500 {
		t.Fatalf("pstxnet.dat has %d pin rows, want at least 500", len(rows))
	}
	// Capture gathers every pin flagged not-connected onto one net named NC, and the read leaves each
	// on no net (agni issue 2112), as TestOrCADReadsAsClaysNetlist holds. So an NC pin is a
	// difference only when the read puts it on a net.
	nets := pstxnetNets(rows)
	nc := map[string]bool{}
	for _, p := range nets["NC"] {
		nc[p] = true
	}
	delete(nets, "NC")
	read := designNets(d)
	var diffs []string
	for _, pins := range read {
		for _, p := range pins {
			if nc[p] {
				diffs = append(diffs, "pin on the netlist's NC net reads on a net "+p)
			}
		}
	}
	netlist := pinGroups(nets)
	got := pinGroups(read)
	refs := map[string]bool{}
	for _, r := range rows {
		ref, _, _ := strings.Cut(r, ".")
		refs[ref] = true
	}
	var netlistParts, readParts []string
	for r := range refs {
		netlistParts = append(netlistParts, r)
	}
	for _, c := range d.GetComponents() {
		readParts = append(readParts, c.GetRefDes())
	}
	for _, p := range setDiff(netlist, got) {
		diffs = append(diffs, "pin netlist only "+p)
	}
	for _, p := range setDiff(got, netlist) {
		diffs = append(diffs, "pin read only "+p)
	}
	// A part with no connected pin is in the read and not the netlist, so only missing parts count.
	for _, r := range setDiff(uniq(netlistParts), uniq(readParts)) {
		diffs = append(diffs, "part netlist only "+r)
	}
	sort.Strings(diffs)
	return fmt.Sprintf("%d parts, %d nets and %d connected pins", len(d.GetComponents()), len(d.GetNets()), len(got)), diffs, nil
}

func uniq(xs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	sort.Strings(out)
	return out
}

// TestEDIFOracleCorpus reads Clay R6's EDIF export, the corpus's only EDIF file, and gives EDIF's
// row of make exercise-formats. The export holds only the top page: each block instance names an
// empty view of the top cell, and the parts are an older revision's (agni 2099). Nothing in the
// corpus records that page's netlist, so the row compares nothing, and the test holds the read's
// counts so a reader change that moves them shows.
func TestEDIFOracleCorpus(t *testing.T) {
	t.Run("CLAYR6.EDF", func(t *testing.T) {
		d, err := (&Loader{}).ReadDesign(clayR6 + "CLAYR6.EDF")
		if err != nil {
			t.Fatal(err)
		}
		pins := pinGroups(designNets(d))
		// make exercise-formats reads these three lines into its table.
		t.Logf("read: the top page, %d parts, %d nets and %d connected pins", len(d.GetComponents()), len(d.GetNets()), len(pins))
		t.Logf("compared: no oracle; the file holds only the top page of an older revision, and the corpus records no netlist for it")
		t.Logf("gaps: 0")
		if len(d.GetComponents()) != 74 || len(d.GetNets()) != 52 || len(pins) != 65 {
			t.Errorf("CLAYR6.EDF reads %d parts, %d nets and %d connected pins, want 74, 52 and 65", len(d.GetComponents()), len(d.GetNets()), len(pins))
		}
	})
}

// TestOrCADOracleCorpus holds Clay R6's Capture design to pstxnet.dat (agni 2098).
func TestOrCADOracleCorpus(t *testing.T) {
	t.Run("CLAYR6.DSN", func(t *testing.T) {
		cadenceOracle(t, "OrCAD", "CLAYR6.DSN", "which pins share a net, and the parts, against Capture's pstxnet.dat",
			func() (string, []string, error) { return netlistDiffs(t, "CLAYR6.DSN") })
	})
}

// TestIPC2581OracleCorpus holds parasdr's IPC-2581 export to the board Allegro wrote it from
// (agni 2098), with the rows TestParasdrsCopperAgreesAcrossItsReads compares.
func TestIPC2581OracleCorpus(t *testing.T) {
	t.Run("parasdr_ipc2581.xml", func(t *testing.T) {
		cadenceOracle(t, "IPC-2581", "parasdr_ipc2581.xml", "track, vias and pad nets against parasdr_layout.brd",
			func() (string, []string, error) {
				l := &Loader{}
				board, err := l.BoardGeometry(parasdr + "parasdr_layout.brd")
				if err != nil {
					return "", nil, fmt.Errorf("the board: %w", err)
				}
				g, err := l.BoardGeometry(parasdr + "parasdr_ipc2581.xml")
				if err != nil {
					return "", nil, err
				}
				tracks, vias, pads := trackRows(g), viaRows(g), pinCopperRows(g)
				var diffs []string
				diffs = append(diffs, diffRows("tracks", trackRows(board), tracks)...)
				diffs = append(diffs, diffRows("vias", viaRows(board), vias)...)
				diffs = append(diffs, diffRows("pads", pinCopperRows(board), pads)...)
				sort.Strings(diffs)
				return fmt.Sprintf("%d parts, %d track segments, %d vias and %d pads", len(g.GetPlacements()), len(tracks), len(vias), len(pads)), diffs, nil
			})
	})
}
