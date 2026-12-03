package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/tabwriter"

	"github.com/panyam/agni/core/facts"
	webapi "github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/stdlib/rulefiles"
	"google.golang.org/protobuf/encoding/protojson"
)

// Mission #1709's exercise (agni issue 1713). examples/rule-authoring writes check rules the catalog
// lacks in Datalog: a ratio, a path question, a per-part-type question, a step-down, and a rule
// about the whole design and one about each part number (agni issue 370). This test
// compiles each, runs `agni check --verdicts` on the project's board, and holds the verdicts to
// expected.tsv. A rule the language cannot say yet sits in rules-pending/, and its row names the
// issue that unblocks it. When that rule starts to compile, the test fails, so the row moves to
// rules/ with its verdicts. `make exercise-rules` prints the table.

const ruleProject = "../../examples/rule-authoring"

type expectedVerdict struct {
	rule, subject, outcome, blockedBy, errorToday, reason string
}

func readExpectedVerdicts(t *testing.T) []expectedVerdict {
	t.Helper()
	f, err := os.Open(filepath.Join(ruleProject, "expected.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []expectedVerdict
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := append(strings.Split(line, "\t"), "", "", "", "", "")
		out = append(out, expectedVerdict{rule: cols[0], subject: cols[1], outcome: cols[2], blockedBy: cols[3], errorToday: cols[4], reason: cols[5]})
	}
	return out
}

// compileRuleDir compiles every rule file in dir, and returns each rule's error by name.
func compileRuleDir(t *testing.T, dir string) map[string]error {
	t.Helper()
	defs, err := rulefiles.Read(os.DirFS(filepath.Join(ruleProject, dir)))
	if err != nil {
		t.Fatalf("%s: %v", dir, err)
	}
	out := map[string]error{}
	for _, d := range defs {
		_, err := rulefiles.Compile(d, facts.DefaultRegistry())
		out[d.Name] = err
	}
	return out
}

func TestExerciseRules(t *testing.T) {
	want := readExpectedVerdicts(t)
	ready := compileRuleDir(t, "rules")
	pending := compileRuleDir(t, "rules-pending")
	if len(ready)+len(pending) != 6 {
		t.Fatalf("the project writes %d rules, want the mission's three, the step-down example (agni issue 1956) and the design and part examples (agni issue 370)", len(ready)+len(pending))
	}

	var resp webapi.CheckDesignResponse
	out := runCheck(t, "--verdicts", "--format", "json", filepath.Join(ruleProject, "boards", "gateway"))
	if err := protojson.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatal(err)
	}
	got, reasons := map[string]string{}, map[string]string{}
	for _, v := range resp.GetVerdicts() {
		rule, ok := strings.CutPrefix(v.GetRule(), "rule-authoring/")
		if !ok || len(v.GetSubjects()) == 0 {
			continue
		}
		got[rule+"\t"+v.GetSubjects()[0].GetRef()] = auditOutcome(v.GetOutcome())
		reasons[rule+"\t"+v.GetSubjects()[0].GetRef()] = v.GetReason()
	}

	type row struct{ compiles, matched, stated int }
	rows := map[string]*row{}
	order := []string{}
	rowOf := func(rule string) *row {
		if rows[rule] == nil {
			rows[rule] = &row{}
			order = append(order, rule)
		}
		return rows[rule]
	}
	blocked := map[string]string{}
	for _, w := range want {
		r := rowOf(w.rule)
		if w.outcome == "blocked" {
			err, isPending := pending[w.rule]
			switch {
			case !isPending:
				t.Errorf("%s is expected blocked by %s, and rules-pending/ has no such rule", w.rule, w.blockedBy)
			case err == nil:
				t.Errorf("%s compiles now, so %s may have unblocked it; move it to rules/ and write its verdicts", w.rule, w.blockedBy)
			case !strings.Contains(err.Error(), w.errorToday):
				t.Errorf("%s fails to compile with %q, and expected.tsv says it stops at %q", w.rule, err, w.errorToday)
			}
			blocked[w.rule] = w.blockedBy
			continue
		}
		if err, ok := ready[w.rule]; !ok || err != nil {
			t.Errorf("%s does not compile: %v", w.rule, err)
			continue
		}
		r.compiles = 1
		r.stated++
		g, why := got[w.rule+"\t"+w.subject], reasons[w.rule+"\t"+w.subject]
		switch {
		case g != w.outcome:
			t.Errorf("%s on %s: agni says %q, expected.tsv says %q", w.rule, w.subject, g, w.outcome)
		case w.reason != "" && why != w.reason:
			t.Errorf("%s on %s: agni gives the reason %q, expected.tsv says %q", w.rule, w.subject, why, w.reason)
		default:
			r.matched++
		}
	}
	for key := range got {
		rule, subject, _ := strings.Cut(key, "\t")
		found := false
		for _, w := range want {
			if w.rule == rule && w.subject == subject {
				found = true
			}
		}
		if !found {
			t.Errorf("%s states a verdict on %s, and expected.tsv has no row for it", rule, subject)
		}
	}

	var buf bytes.Buffer
	w := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(w, "rule\tcompiles\truns\tverdicts match\tblocked by\t")
	for _, name := range order {
		r := rows[name]
		if by, ok := blocked[name]; ok {
			fmt.Fprintf(w, "%s\tno\tno\t-\t%s\t\n", name, by)
			continue
		}
		fmt.Fprintf(w, "%s\tyes\tyes\t%d/%d\t-\t\n", name, r.matched, r.stated)
	}
	w.Flush()
	if os.Getenv("AGNI_EXERCISE_RULES") == "1" {
		fmt.Println(buf.String())
		return
	}
	t.Log("\n" + buf.String())
}
