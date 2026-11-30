package main

import (
	"bytes"
	"strings"
	"testing"
)

// runRootSplit runs the CLI and returns its stdout and stderr apart.
func runRootSplit(t *testing.T, args ...string) (string, string) {
	t.Helper()
	cmd := rootCmd()
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, errOut.String())
	}
	return out.String(), errOut.String()
}

const timedGateway = "../../examples/tutorial-project/boards/gateway/gateway.edn"

// TestTimingGoesToStderrAndLeavesTheAnswerAlone holds --timing to reporting on stderr where a run's
// time went (agni issue 914). So a timed run pipes the same answer as an untimed one.
func TestTimingGoesToStderrAndLeavesTheAnswerAlone(t *testing.T) {
	freshWorkspace(t)
	plain, plainErr := runRootSplit(t, "check", timedGateway, "--format", "csv")
	timed, timedErr := runRootSplit(t, "check", timedGateway, "--format", "csv", "--timing")
	if plain != timed {
		t.Error("--timing changed the answer on stdout")
	}
	if strings.Contains(plainErr, "timing:") {
		t.Error("an untimed run printed a timing")
	}
	for _, want := range []string{"timing: total", "read.netlist", "rules", "slowest rules"} {
		if !strings.Contains(timedErr, want) {
			t.Errorf("--timing printed no %q:\n%s", want, timedErr)
		}
	}
}

// TestExplainPrintsEachQueryPlan holds query --explain to printing the evaluation's plan on stderr,
// beside the same answer.
func TestExplainPrintsEachQueryPlan(t *testing.T) {
	freshWorkspace(t)
	q := `component.class(?r, "resistor"), component.net(?r, ?n) => ?r, ?n`
	plain, _ := runRootSplit(t, "query", timedGateway, q, "--format", "csv")
	explained, errOut := runRootSplit(t, "query", timedGateway, q, "--format", "csv", "--explain")
	if plain != explained {
		t.Error("--explain changed the answer on stdout")
	}
	for _, want := range []string{"plan for " + q, "goal", "component.net"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("--explain printed no %q:\n%s", want, errOut)
		}
	}
	if strings.Contains(errOut, "timing:") {
		t.Errorf("--explain alone printed the timings too:\n%s", errOut)
	}
}

// TestWhyNotNamesTheLiteralThatStoppedAnEmptyAnswer holds query --why-not to naming, on stderr, the
// literal no binding got past (agni issue 1965). The gateway has resistors and no part of class
// "unobtainium", so the class literal stops the answer.
func TestWhyNotNamesTheLiteralThatStoppedAnEmptyAnswer(t *testing.T) {
	freshWorkspace(t)
	q := `component.class(?r, "resistor"), component.class(?r, "unobtainium") => ?r`
	plain, _ := runRootSplit(t, "query", timedGateway, q, "--format", "csv")
	asked, errOut := runRootSplit(t, "query", timedGateway, q, "--format", "csv", "--why-not")
	if plain != asked {
		t.Error("--why-not changed the answer on stdout")
	}
	for _, want := range []string{"no rows for " + q, `component.class(?r, "unobtainium") matched nothing`, "after "} {
		if !strings.Contains(errOut, want) {
			t.Errorf("--why-not printed no %q:\n%s", want, errOut)
		}
	}

	// A library member's rules are followed too (panyam/jaala#596). The 12V rail has no test point,
	// so the answer goes into net.has_test_point and names its class clause.
	lib := `net.rail(?n), str.prefix(?n, "PMIC_MAIN"), net.has_test_point(?n) => ?n`
	_, errOut = runRootSplit(t, "query", timedGateway, lib, "--format", "csv", "--why-not")
	for _, want := range []string{"in net.has_test_point(?n: net) :- ", `component.class(?tp, "test_point") matched nothing`} {
		if !strings.Contains(errOut, want) {
			t.Errorf("--why-not did not follow the library member, no %q:\n%s", want, errOut)
		}
	}

	// A query that answers rows prints no absence.
	found := `component.class(?r, "resistor") => ?r`
	_, errOut = runRootSplit(t, "query", timedGateway, found, "--format", "csv", "--why-not")
	if strings.Contains(errOut, "no rows for") {
		t.Errorf("--why-not printed an absence for a query that answered rows:\n%s", errOut)
	}
}
