package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"text/tabwriter"

	"github.com/panyam/agni/gen/go/agni/v1/checks"
)

// Mission 1708's exercise also holds the rules that mirror a KiCad check to KiCad itself (agni issue
// 1932). unconnected-pin and copper-clearance state thousands of verdicts on Jetson, and no one audits
// those by hand. hack/kicad_oracle.sh writes testdata/verdict-audit/<board>.kicad.oracle, which holds
// kicad-cli's ERC and DRC violations and its netlist. This test counts, per rule, where agni and KiCad
// agree on every subject, passes included.
//
// A disagreement is settled in one of two ways. An audit row for the verdict means a reader already
// read the board and decided, so the row stands. Otherwise <board>.kicad-differences.tsv declares it,
// with a ticket when agni is wrong, or with none when the two tools scope the rule differently. A
// declaration that matches nothing fails, so a fix fails here until its line goes.

// kicadAuditRules are the rules KiCad's netlist or checks can settle, each with the kind of subject it
// names. A subject KiCad does not know is reported, since a misnamed subject passes by matching
// nothing (agni issue 1936).
var kicadAuditRules = map[string]string{
	"unconnected-pin":             "pin",
	"single-pin-net":              "net",
	"power-input-not-driven":      "net",
	"output-output-conflict":      "net",
	"unspecified-pin-with-driver": "net",
	"duplicate-ref-des":           "component",
	"symbol-unresolved":           "symbol",
	"copper-clearance":            "pair",
	"track-width":                 "net",
	"annular-width":               "net",
	"hole-size":                   "net",
}

// Each way a verdict can stand against KiCad. A verdict that agrees is counted and never listed.
const (
	sideAgniOnly  = "agni-only"  // agni fails, KiCad reports nothing
	sideKiCadOnly = "kicad-only" // KiCad reports a violation, agni does not fail it
	sideUnknown   = "unknown"    // agni judges a subject KiCad's netlist does not have
)

// kicadAudit is what one board's oracle says: the subjects KiCad knows per kind, and each
// (rule, subject) it reports a violation for.
type kicadAudit struct {
	known map[string]map[string]bool
	says  map[[2]string]bool
}

var kicadSymbolPin = regexp.MustCompile(`^Symbol (\S+) (?:Hidden pin|Pin) (\S+)`)

// readKiCadAudit reads an audit oracle. unspecified-pin-with-driver has no KiCad check of its own, so
// its violations come from KiCad's pin types: a net with an unspecified pin and an output or
// power_out pin. A PWR_FLAG's pin is power_out, and agni counts it as a driver, so a flag line drives
// its net too (agni issue 1946).
func readKiCadAudit(path string) (*kicadAudit, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%v (hack/kicad_oracle.sh writes it)", err)
	}
	defer f.Close()
	a := &kicadAudit{known: map[string]map[string]bool{}, says: map[[2]string]bool{}}
	for _, k := range []string{"pin", "net", "component", "symbol"} {
		a.known[k] = map[string]bool{}
	}
	types := map[string][]string{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if strings.HasPrefix(line, "#") || line == "" {
			continue
		}
		cols := strings.Split(line, "\t")
		switch cols[0] {
		case "pin":
			if len(cols) != 4 {
				return nil, fmt.Errorf("%s:%d: a pin line has 4 columns, got %d", path, n, len(cols))
			}
			ref, _, _ := strings.Cut(cols[1], ".")
			a.known["pin"]["pin:"+cols[1]] = true
			a.known["component"]["component:"+ref] = true
			a.known["net"]["net:"+cols[3]] = true
			t, _, _ := strings.Cut(cols[2], "+") // "passive+no_connect" is a passive pin
			types[cols[3]] = append(types[cols[3]], t)
		case "symbol":
			a.known["symbol"]["symbol:"+cols[1]] = true
		case "component":
			a.known["component"]["component:"+cols[1]] = true
		case "power":
			a.known["net"]["net:"+cols[1]] = true
		case "flag":
			types[cols[1]] = append(types[cols[1]], "power_out")
		case "erc", "drc":
			if len(cols) < 5 {
				return nil, fmt.Errorf("%s:%d: a violation line has at least 5 columns, got %d", path, n, len(cols))
			}
			rules := kicadMirrors(cols[1], cols[4])
			if _, listed := kicadUnmirrored[cols[1]]; rules == nil && !listed {
				return nil, fmt.Errorf("%s:%d: KiCad check %q is neither mirrored by an agni rule nor listed in kicadUnmirrored", path, n, cols[1])
			}
			for _, rule := range rules {
				subject := cols[3]
				switch kicadAuditRules[rule] {
				case "pin", "component":
					if len(cols) < 6 {
						continue
					}
					m := kicadSymbolPin.FindStringSubmatch(cols[5])
					if m == nil {
						return nil, fmt.Errorf("%s:%d: %s names no symbol pin: %q", path, n, cols[1], cols[5])
					}
					subject = "pin:" + m[1] + "." + m[2]
					if kicadAuditRules[rule] == "component" {
						subject = "component:" + m[1]
					}
				}
				a.says[[2]string{rule, subject}] = true
			}
		default:
			return nil, fmt.Errorf("%s:%d: unknown line kind %q", path, n, cols[0])
		}
	}
	for net, ts := range types {
		var unspecified, driven bool
		for _, t := range ts {
			unspecified = unspecified || t == "unspecified"
			driven = driven || t == "output" || t == "power_out"
		}
		if unspecified && driven {
			a.says[[2]string{"unspecified-pin-with-driver", "net:" + net}] = true
		}
	}
	return a, sc.Err()
}

// knows reports whether KiCad's netlist has the subject. A clearance pair is known when both of its
// nets are.
func (a *kicadAudit) knows(rule, subject string) bool {
	kind := kicadAuditRules[rule]
	if kind != "pair" {
		return a.known[kind][subject]
	}
	for _, s := range strings.Split(subject, "|") {
		if !a.known["net"][s] {
			return false
		}
	}
	return true
}

// kicadDifference is one line of a differences file. Its subject may be *, which covers every
// disagreement of its rule on its side.
type kicadDifference struct {
	rule, subject, side, bug, why string
	line                          int
}

// readKiCadDifferences reads a differences file. A missing file declares nothing.
func readKiCadDifferences(path string) ([]kicadDifference, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var out []kicadDifference
	for n, line := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 5 {
			return nil, fmt.Errorf("%s:%d: want 5 tab-separated columns (rule, subject, side, bug, why), got %d", path, n+1, len(cols))
		}
		d := kicadDifference{rule: cols[0], subject: cols[1], side: cols[2], bug: cols[3], why: cols[4], line: n + 1}
		if _, ok := kicadAuditRules[d.rule]; !ok {
			return nil, fmt.Errorf("%s:%d: %s is not a rule KiCad settles", path, d.line, d.rule)
		}
		switch d.side {
		case sideAgniOnly, sideKiCadOnly, sideUnknown:
		default:
			return nil, fmt.Errorf("%s:%d: side is %q, not %s, %s or %s", path, d.line, d.side, sideAgniOnly, sideKiCadOnly, sideUnknown)
		}
		if d.bug != "" && !strings.HasPrefix(d.bug, "#") {
			return nil, fmt.Errorf("%s:%d: bug is %q, want an issue such as #142 or empty", path, d.line, d.bug)
		}
		if strings.TrimSpace(d.why) == "" {
			return nil, fmt.Errorf("%s:%d: a difference says why", path, d.line)
		}
		out = append(out, d)
	}
	return out, nil
}

// kicadTally counts one rule's verdicts against KiCad.
type kicadTally struct {
	verdicts, known, agree, agniOnly, kicadOnly, unknown, declared int
}

// kicadDisagreement is one subject where agni and KiCad differ, with what settles it, if anything.
type kicadDisagreement struct {
	rule, subject, side, got string
	settledBy                string // "audit row" or a differences file line, "" when nothing does
}

type kicadReport struct {
	rules         map[string]*kicadTally
	disagreements []kicadDisagreement
	stale         []kicadDifference // declarations that match no disagreement
}

// kicadSubjectOf spells a verdict's subjects as the oracle does: kind:ref, or pin:ref.pin, with a
// pair joined by | in sorted order. The verdict id escapes the same text, so it is not read here.
func kicadSubjectOf(v *checks.Verdict) string {
	var parts []string
	for _, s := range v.GetSubjects() {
		p := s.GetKind() + ":" + s.GetRef()
		if s.GetPin() != "" {
			p += "." + s.GetPin()
		}
		parts = append(parts, p)
	}
	sort.Strings(parts)
	return strings.Join(parts, "|")
}

func compareKiCad(verdicts []*checks.Verdict, a *kicadAudit, audited map[string]bool, diffs []kicadDifference) kicadReport {
	rep := kicadReport{rules: map[string]*kicadTally{}}
	for r := range kicadAuditRules {
		rep.rules[r] = &kicadTally{}
	}
	judged := map[[2]string]bool{}
	for _, v := range verdicts {
		t := rep.rules[v.GetRule()]
		if t == nil {
			continue
		}
		subject := kicadSubjectOf(v)
		judged[[2]string{v.GetRule(), subject}] = true
		t.verdicts++
		got := auditOutcome(v.GetOutcome())
		says := a.says[[2]string{v.GetRule(), subject}]
		side := ""
		switch {
		case got == "fail" && !says:
			side = sideAgniOnly
		case got != "fail" && says:
			side = sideKiCadOnly
		case !a.knows(v.GetRule(), subject):
			side = sideUnknown
		}
		if a.knows(v.GetRule(), subject) {
			t.known++
		}
		if side == "" {
			t.agree++
			continue
		}
		settled := ""
		if audited[v.GetId()] && side != sideUnknown {
			settled = "audit row"
		}
		rep.disagreements = append(rep.disagreements, kicadDisagreement{v.GetRule(), subject, side, got, settled})
	}
	for k := range a.says {
		if rep.rules[k[0]] != nil && !judged[k] {
			rep.disagreements = append(rep.disagreements, kicadDisagreement{k[0], k[1], sideKiCadOnly, "no verdict", ""})
		}
	}
	sort.Slice(rep.disagreements, func(i, j int) bool {
		x, y := rep.disagreements[i], rep.disagreements[j]
		return x.rule+"\x00"+x.subject < y.rule+"\x00"+y.subject
	})
	used := make([]bool, len(diffs))
	for i := range rep.disagreements {
		d := &rep.disagreements[i]
		t := rep.rules[d.rule]
		switch d.side {
		case sideAgniOnly:
			t.agniOnly++
		case sideKiCadOnly:
			t.kicadOnly++
		case sideUnknown:
			t.unknown++
		}
		for j, x := range diffs {
			if d.settledBy == "" && x.rule == d.rule && x.side == d.side && (x.subject == "*" || x.subject == d.subject) {
				d.settledBy = fmt.Sprintf("differences line %d", x.line)
				used[j] = true
			}
		}
		if d.settledBy != "" {
			t.declared++
		}
	}
	for j, x := range diffs {
		if !used[j] {
			rep.stale = append(rep.stale, x)
		}
	}
	return rep
}

func (rep kicadReport) table(board string) string {
	var buf bytes.Buffer
	w := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintf(w, "%s against KiCad\tverdicts\tKiCad knows\tagree\tagni only\tKiCad only\tunknown to KiCad\tsettled\t\n", board)
	names := make([]string, 0, len(rep.rules))
	for n := range rep.rules {
		names = append(names, n)
	}
	sort.Strings(names)
	var sum kicadTally
	for _, n := range names {
		t := rep.rules[n]
		fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t\n", n, t.verdicts, t.known, t.agree, t.agniOnly, t.kicadOnly, t.unknown, t.declared)
		sum.verdicts += t.verdicts
		sum.known += t.known
		sum.agree += t.agree
		sum.agniOnly += t.agniOnly
		sum.kicadOnly += t.kicadOnly
		sum.unknown += t.unknown
		sum.declared += t.declared
	}
	fmt.Fprintf(w, "total\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t\n", sum.verdicts, sum.known, sum.agree, sum.agniOnly, sum.kicadOnly, sum.unknown, sum.declared)
	w.Flush()
	return buf.String()
}

func TestVerdictAuditAgainstKiCad(t *testing.T) {
	t.Parallel()
	exercise := os.Getenv("AGNI_EXERCISE_CHECKS") == "1"
	for _, b := range auditBoards {
		t.Run(b.name, func(t *testing.T) {
			base := strings.TrimSuffix(b.file, ".tsv")
			oracle, err := readKiCadAudit(base + ".kicad.oracle")
			if err != nil {
				t.Fatal(err)
			}
			// Count guards, well under today's counts, so an oracle that parsed to nothing fails.
			if len(oracle.known["pin"]) < 1000 || len(oracle.known["symbol"]) < 30 {
				t.Fatalf("oracle knows %d pins and %d symbols, want at least 1000 and 30", len(oracle.known["pin"]), len(oracle.known["symbol"]))
			}
			diffs, err := readKiCadDifferences(base + ".kicad-differences.tsv")
			if err != nil {
				t.Fatal(err)
			}
			rows, err := readAudit(b.file)
			if err != nil {
				t.Fatal(err)
			}
			audited := map[string]bool{}
			for _, r := range rows {
				audited[r.id] = true
			}
			rep := compareKiCad(runBoardVerdicts(t, b), oracle, audited, diffs)
			if rep.rules["unconnected-pin"].known < 1000 {
				t.Fatalf("KiCad knows %d of agni's unconnected-pin subjects, want at least 1000", rep.rules["unconnected-pin"].known)
			}
			if exercise {
				fmt.Println(rep.table(b.name))
			} else {
				t.Log("\n" + rep.table(b.name))
			}
			for _, d := range rep.disagreements {
				if d.settledBy == "" {
					t.Errorf("%s: %s %s is %s (agni says %s), and neither an audit row nor %s.kicad-differences.tsv settles it", b.name, d.rule, d.subject, d.side, d.got, base)
				}
			}
			for _, x := range rep.stale {
				t.Errorf("%s.kicad-differences.tsv:%d: %s %s %s matches no disagreement any more; delete the line", base, x.line, x.rule, x.subject, x.side)
			}
		})
	}
}

// TestVerdictAuditKiCadComparison holds compareKiCad to each side on a hand-built run and oracle.
func TestVerdictAuditKiCadComparison(t *testing.T) {
	v := func(rule string, o checks.Outcome, subs ...*checks.Subject) *checks.Verdict {
		return &checks.Verdict{Id: rule + ":(" + subs[0].GetRef() + ")", Rule: rule, Outcome: o, Subjects: subs}
	}
	net := func(n string) *checks.Subject { return &checks.Subject{Kind: "net", Ref: n} }
	pass, fail := checks.Outcome_OUTCOME_PASS, checks.Outcome_OUTCOME_FAIL
	a := &kicadAudit{
		known: map[string]map[string]bool{"net": {"net:A": true, "net:B": true, "net:C": true, "net:D": true}},
		says: map[[2]string]bool{
			{"single-pin-net", "net:B"}:            true,
			{"single-pin-net", "net:C"}:            true,
			{"single-pin-net", "net:D"}:            true,
			{"copper-clearance", "net:A|net:B"}:    true,
			{"power-input-not-driven", "net:Gone"}: true,
		},
	}
	run := []*checks.Verdict{
		v("single-pin-net", pass, net("A")),             // agrees
		v("single-pin-net", fail, net("B")),             // agrees
		v("single-pin-net", pass, net("C")),             // kicad-only, declared
		v("single-pin-net", pass, net("D")),             // kicad-only, settled by an audit row
		v("single-pin-net", fail, net("E")),             // agni-only, and KiCad does not know E
		v("single-pin-net", pass, net("+3.3V")),         // unknown
		v("copper-clearance", pass, net("B"), net("A")), // kicad-only: the pair is sorted before it is matched
		v("track-width", pass, net("A")),                // agrees
	}
	diffs := []kicadDifference{
		{rule: "single-pin-net", subject: "net:C", side: sideKiCadOnly, why: "x", line: 1},
		{rule: "track-width", subject: "*", side: sideAgniOnly, why: "x", line: 2},
	}
	rep := compareKiCad(run, a, map[string]bool{"single-pin-net:(D)": true}, diffs)
	got := map[string]string{}
	for _, d := range rep.disagreements {
		got[d.rule+" "+d.subject] = d.side + "/" + d.got + "/" + d.settledBy
	}
	want := map[string]string{
		"single-pin-net net:C":            sideKiCadOnly + "/pass/differences line 1",
		"single-pin-net net:D":            sideKiCadOnly + "/pass/audit row",
		"single-pin-net net:E":            sideAgniOnly + "/fail/",
		"single-pin-net net:+3.3V":        sideUnknown + "/pass/",
		"copper-clearance net:A|net:B":    sideKiCadOnly + "/pass/",
		"power-input-not-driven net:Gone": sideKiCadOnly + "/no verdict/",
	}
	if len(got) != len(want) {
		t.Errorf("got %d disagreements %v, want %d", len(got), got, len(want))
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: got %q, want %q", k, got[k], w)
		}
	}
	if len(rep.stale) != 1 || rep.stale[0].line != 2 {
		t.Errorf("stale = %+v, want only line 2, which matches nothing", rep.stale)
	}
	if tl := rep.rules["single-pin-net"]; tl.verdicts != 6 || tl.known != 4 || tl.agree != 2 || tl.declared != 2 {
		t.Errorf("single-pin-net tally %+v: want 6 verdicts, 4 KiCad knows, 2 agree, 2 settled", *tl)
	}
}

// TestReadKiCadAuditDrivers holds the drivers readKiCadAudit derives for unspecified-pin-with-driver.
// A PWR_FLAG drives its net, as an output pin does, and an undriven net with an unspecified pin is
// left alone.
func TestReadKiCadAuditDrivers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.kicad.oracle")
	oracle := "# a hand-written oracle\n" +
		"pin\tU1.1\tunspecified\tFLAGGED\n" +
		"pin\tU1.2\tunspecified\tOUT\n" +
		"pin\tU2.1\toutput\tOUT\n" +
		"pin\tU1.3\tunspecified\tFLOATING\n" +
		"pin\tU2.2\tinput+no_connect\tFLOATING\n" +
		"flag\tFLAGGED\n"
	if err := os.WriteFile(path, []byte(oracle), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := readKiCadAudit(path)
	if err != nil {
		t.Fatal(err)
	}
	for net, want := range map[string]bool{"FLAGGED": true, "OUT": true, "FLOATING": false} {
		if got := a.says[[2]string{"unspecified-pin-with-driver", "net:" + net}]; got != want {
			t.Errorf("%s: KiCad says a driven net with an unspecified pin is %v, want %v", net, got, want)
		}
	}
}
