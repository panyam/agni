package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCheckProfilePathFlag checks that --profile-path compiles an overlay YAML interface profile
// into the catalog for one run (the open-core "author a proprietary interface as config" path). The
// custom TESTBUS profile's signal-dangling requirement fires on the fixture's single-pin BUS_TBB
// net. That proves a profile authored entirely in YAML checks a real design, with no Go and no
// recompile.
func TestCheckProfilePathFlag(t *testing.T) {
	dir := t.TempDir()
	yaml := `
name: TESTBUS
signals:
  - {name: A, suffix: _TBA, anchor: true}
  - {name: B, suffix: _TBB}
requirements:
  - {type: signal-dangling}
`
	if err := os.WriteFile(filepath.Join(dir, "testbus.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := checkCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--format", "json", "--rule", "profile-overlay/testbus-signal-dangling",
		"--profile-path", dir, "testdata/profiles/overlay-bus.edn"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("check --profile-path: %v", err)
	}
	var got struct {
		Findings []struct {
			Rule    string               `json:"rule"`
			Subject struct{ Ref string } `json:"subject"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out.String())
	}
	if len(got.Findings) != 1 || got.Findings[0].Subject.Ref != "BUS_TBB" {
		t.Fatalf("want one testbus-signal-dangling on BUS_TBB, got %+v\n%s", got.Findings, out.String())
	}
}

// A malformed overlay profile fails the run with a teaching error, not a silent skip.
func TestCheckProfilePathBadYAMLErrors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bad.yaml"),
		[]byte("name: X\nsignals: [{name: A, suffix: _A, anchor: true}]\nrequirements: [{type: nope}]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := checkCmd()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetArgs([]string{"--profile-path", dir, "testdata/profiles/overlay-bus.edn"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "unknown requirement type") {
		t.Fatalf("want teaching error for unknown requirement type, got: %v", err)
	}
}

// TestCheckConventionsComposeOncePerRun pins that `agni check --conventions` still runs after WS3-107
// made overlay composition EXTEND the service's catalog instead of rebuilding it.
//
// The CLI composes a convention twice for two different jobs. The service composes the authoritative
// catalog from the request. Before it calls, the CLI needs a local name space to resolve
// `--rule <config>/<rule>` against. While composing rebuilt the catalog from scratch, doing both was
// harmless. Then composing began to extend the base. The CLI handed the service a catalog that
// ALREADY had the convention, and the service was asked to add a source that was present. That
// duplicate-source error made the flag unusable. Nothing covered this path, so the naive fix broke a
// shipped flag silently until someone ran it by hand.
func TestCheckConventionsComposeOncePerRun(t *testing.T) {
	got := runCLI(t, checkCmd(),
		"--conventions", "testdata/review/conventions.yaml",
		"testdata/review/conv-demo.edn")
	if !strings.Contains(got, "house/signal-net-naming") {
		t.Errorf("the convention's rule did not run:\n%s", got)
	}
}

// TestCheckConventionsResolveFacets pins the reason the CLI composes locally at all. Selecting a
// convention's rule by name has to resolve against a catalog that contains it.
func TestCheckConventionsResolveFacets(t *testing.T) {
	got := runCLI(t, checkCmd(),
		"--conventions", "testdata/review/conventions.yaml",
		"--rule", "house/signal-net-naming",
		"testdata/review/conv-demo.edn")
	if !strings.Contains(got, "house/signal-net-naming: lowercase_net") {
		t.Errorf("--rule did not resolve against the convention:\n%s", got)
	}
	if strings.Contains(got, "no rules selected") {
		t.Errorf("the facet resolved to nothing:\n%s", got)
	}
}

// TestCheckConventionsAndProfilesTogether pins the combination on the check surface, mirroring the
// review-side coexistence test. Both overlay tiers must reach one run.
func TestCheckConventionsAndProfilesTogether(t *testing.T) {
	got := runCLI(t, checkCmd(),
		"--conventions", "testdata/review/conventions.yaml",
		"--profile-path", "testdata/review/profiles",
		"testdata/review/conv-demo.edn")
	for _, want := range []string{"house/signal-net-naming", "profile-overlay/sigbus-signal-missing"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q; an overlay tier was dropped\n%s", want, got)
		}
	}
}

// An over-broad or self-colliding overlay profile warns on STDERR without touching the findings
// (WS3-101). A config mistake belongs to the profile author, so it must not
// enter the findings stream that --format json serializes, nor change the exit code.
func TestCheckProfilePathWarnsOnCollidingSignals(t *testing.T) {
	dir := t.TempDir()
	// "B" with suffix "A" also matches every _TBA net, so the two roles cannot be told apart.
	yaml := `
name: COLLIDE
signals:
  - {name: A, suffix: _TBA, anchor: true}
  - {name: B, suffix: A}
requirements:
  - {type: signal-dangling}
`
	if err := os.WriteFile(filepath.Join(dir, "collide.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := checkCmd()
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs([]string{"--format", "json", "--profile-path", dir, "testdata/profiles/overlay-bus.edn"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("a config warning must not fail the run: %v", err)
	}
	if !strings.Contains(errOut.String(), "COLLIDE") || !strings.Contains(errOut.String(), "cannot tell these two roles apart") {
		t.Errorf("want a collision warning on stderr, got: %q", errOut.String())
	}
	if strings.Contains(out.String(), "COLLIDE") {
		t.Errorf("the warning must not reach stdout, which tooling parses: %s", out.String())
	}
	var got struct {
		Findings []json.RawMessage `json:"findings"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("stdout must stay valid JSON: %v\n%s", err, out.String())
	}
}

// agni review runs the same diagnostic once per design, since a matcher can claim too much of one
// board and be fine on another (agni issue 143). Over several designs each line names its design.
func TestReviewProfilePathWarnsPerDesign(t *testing.T) {
	dir := t.TempDir()
	yaml := `
name: COLLIDE
signals:
  - {name: A, suffix: _TBA, anchor: true}
  - {name: B, suffix: A}
requirements:
  - {type: signal-dangling}
`
	if err := os.WriteFile(filepath.Join(dir, "collide.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := reviewCmd()
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	bus, other := "testdata/profiles/overlay-bus.edn", "testdata/review/conv-demo.edn"
	cmd.SetArgs([]string{"--checklist", "testdata/review/mini.yaml", "--profile-path", dir, bus, other})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("a config warning must not fail the run: %v", err)
	}
	var warned []string
	for _, line := range strings.Split(errOut.String(), "\n") {
		if strings.Contains(line, "cannot tell these two roles apart") {
			warned = append(warned, line)
		}
	}
	if len(warned) != 1 || !strings.HasPrefix(warned[0], "warning: "+bus+": ") {
		t.Errorf("want one collision warning, labelled with %s, got %q\nstderr: %s", bus, warned, errOut.String())
	}
	if strings.Contains(out.String(), "cannot tell these two roles apart") {
		t.Errorf("the warning must not reach stdout: %s", out.String())
	}
}

// A sound overlay profile produces no warning at all, or the diagnostic is noise from the first run.
func TestCheckProfilePathQuietOnSoundProfile(t *testing.T) {
	dir := t.TempDir()
	yaml := `
name: TESTBUS
signals:
  - {name: A, suffix: _TBA, anchor: true}
  - {name: B, suffix: _TBB}
requirements:
  - {type: signal-dangling}
`
	if err := os.WriteFile(filepath.Join(dir, "testbus.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := checkCmd()
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs([]string{"--format", "json", "--profile-path", dir, "testdata/profiles/overlay-bus.edn"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(errOut.String(), "warning:") {
		t.Errorf("a sound profile must be silent, got: %q", errOut.String())
	}
}

// TestProfilePathNamingTheProjectsOwnIsRefused exists because of agni issue 450. The flag was pointed
// at a directory that the design's project already composes. That loaded the same profiles twice
// under two source names. Every profile finding was reported twice, and the coverage line counted
// each subject again.
func TestProfilePathNamingTheProjectsOwnIsRefused(t *testing.T) {
	proj := t.TempDir()
	writeTutorialLikeProject(t, proj)
	t.Chdir(proj)

	cmd := rootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"check", "--profile-path", "profiles", "designs/board/board.edn"})
	err := cmd.Execute()
	if err == nil {
		t.Fatalf("naming the project's own profiles must be refused, got:\n%s", out.String())
	}
	for _, want := range []string{"--profile-path", "already composes", "drop the flag"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal should mention %q, got %v", want, err)
		}
	}
}

// A directory the project does NOT name is an ordinary request and still composes. The refusal is
// aimed at one mistake, not at the flag.
func TestProfilePathElsewhereStillComposes(t *testing.T) {
	proj := t.TempDir()
	writeTutorialLikeProject(t, proj)
	other := t.TempDir()
	if err := os.WriteFile(filepath.Join(other, "can.yaml"), []byte(canProfileYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(proj)

	cmd := rootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"check", "--profile-path", other, "designs/board/board.edn"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("a directory the project does not name is a legitimate request: %v\n%s", err, out.String())
	}
}

// A design in no project has nothing to collide with, so the flag behaves as it always did.
func TestProfilePathWithNoProjectIsUnaffected(t *testing.T) {
	dir := t.TempDir()
	writeLooseDesign(t, dir)
	t.Chdir(dir)

	cmd := rootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"check", "--profile-path", "profiles", "board.edn"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("no project means no duplicate to refuse: %v\n%s", err, out.String())
	}
}

// writeTutorialLikeProject builds the smallest project that reproduces agni issue 450. It writes a
// project.yaml, so the design resolves to a project. It writes a profiles/ directory, which the
// project therefore composes by default. It puts a design under designs/.
func writeTutorialLikeProject(t *testing.T, root string) {
	t.Helper()
	mk := func(rel, body string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mk("project.yaml", "name: board\ntitle: Test project\nprofiles: [profiles]\n")
	mk("profiles/can.yaml", canProfileYAML)
	mk("designs/board/design.yaml", "name: board\nextends: ../../project.yaml\ntitle: Test board\nentry: board.edn\n")
	mk("designs/board/board.edn", minimalEDN)
}

// writeLooseDesign builds a design that belongs to NO project, with a profiles/ directory beside it
// that nothing composes automatically.
func writeLooseDesign(t *testing.T, root string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, "profiles"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profiles", "can.yaml"), []byte(canProfileYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "board.edn"), []byte(minimalEDN), 0o644); err != nil {
		t.Fatal(err)
	}
}

const canProfileYAML = `name: CAN
host: {attr: interface, value: CAN}
signals:
  - {name: CANH, suffix: _CANH, anchor: true}
  - {name: CANL, suffix: _CANL}
requirements:
  - {type: signal-dangling}
`

const minimalEDN = `(edif BOARD
  (edifVersion 2 0 0)
  (design BOARD (cellRef TOP (libraryRef LIB)))
  (library LIB
    (cell TOP
      (view V (viewType NETLIST) (interface)
        (contents
          (instance U1 (viewRef V (cellRef MCU)) (designator "U1"))
          (instance R1 (viewRef V (cellRef RES)) (designator "R1"))
          (net CAN1_CANH (joined (portRef 1 (instanceRef U1)) (portRef 1 (instanceRef R1))))
          (net CAN1_CANL (joined (portRef 2 (instanceRef U1)) (portRef 2 (instanceRef R1)))))))))
`
