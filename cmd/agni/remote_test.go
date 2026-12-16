package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/spf13/cobra"

	"github.com/panyam/agni/mountset"
	"github.com/panyam/goapplib/storage/mounts"
)

// remoteParityServer is an `agni serve` with no mounts at all. This process mounts the tutorial
// project as tut, so a remote run's answer comes from the files it sent (agni issue 1061). served
// reports the procedures the server has answered so far.
func remoteParityServer(t *testing.T) (url, design string, served func() []string) {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", "examples", "tutorial-project"))
	if err != nil {
		t.Fatal(err)
	}
	mux := servedMuxReading(t, []mounts.Mount{mountset.Folder("tut", root)}, nil, folderSpecs(t, filepath.Join(root, "params")))
	var mu sync.Mutex
	var procs []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		procs = append(procs, r.URL.Path)
		mu.Unlock()
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, filepath.Join(root, "boards", "gateway"), func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), procs...)
	}
}

// runBoth runs one command locally and again with --remote, returning both stdouts.
func runBoth(t *testing.T, mk func() *cobra.Command, url string, args ...string) (local, remote string) {
	t.Helper()
	return runCLI(t, mk(), args...), runCLI(t, mk(), append(append([]string{}, args...), "--remote", url)...)
}

// TestRemoteAnswersAsTheLocalCommandDoes is agni issue 998's acceptance. Each command that can send
// its request to a server has to print the same bytes whichever engine answered. The test covers
// every format that renders the response a different way.
func TestRemoteAnswersAsTheLocalCommandDoes(t *testing.T) {
	url, design, served := remoteParityServer(t)
	cases := []struct {
		name string
		mk   func() *cobra.Command
		// rpc names the procedure the remote run must have reached. A command that ignored --remote
		// would print its local answer twice, and this check keeps that from passing.
		rpc  string
		args []string
	}{
		{"query text", queryCmd, "/RunQuery", []string{design, `component.mpn(?r, ?m) => ?r, ?m`}},
		{"query json", queryCmd, "/RunQuery", []string{design, `component.mpn(?r, ?m) => ?r, ?m`, "--format", "json"}},
		{"query markdown", queryCmd, "/RunQuery", []string{design, `component.mpn(?r, ?m) => ?r, ?m`, "--format", "markdown"}},
		{"query witnesses", queryCmd, "/RunQuery", []string{design, `component.probed_one(?r, ?p, ?u) => ?r, ?u`, "--witnesses"}},
		{"query witnesses json", queryCmd, "/RunQuery", []string{design, `component.probed_one(?r, ?p, ?u) => ?r, ?u`, "--witnesses", "--format", "json"}},
		{"check text", checkCmd, "/CheckDesign", []string{design}},
		{"check json", checkCmd, "/CheckDesign", []string{design, "--format", "json"}},
		{"check verdicts", checkCmd, "/CheckDesign", []string{design, "--verdicts"}},
		{"check subject", checkCmd, "/CheckDesign", []string{design, "--verdicts", "--subject", "component:U1"}},
		{"check markdown", checkCmd, "/GetCheckReport", []string{design, "--format", "markdown"}},
		{"trace text", traceCmd, "/TraceDesign", []string{design, "--from", "J1.1", "--to", "U1.1"}},
		{"trace json", traceCmd, "/TraceDesign", []string{design, "--from", "J1.1", "--to", "U1.1", "--format", "json"}},
		{"walk text", walkCmd, "/WalkDesign", []string{design, "--from", "Y1", "--kind", "small-parts", "--hops", "3"}},
		{"walk json", walkCmd, "/WalkDesign", []string{design, "--from", "U3.4", "--format", "json"}},
		{"walk csv", walkCmd, "/WalkDesign", []string{design, "--from", "R3", "--format", "csv", "--table", "walk"}},
		{"walk goal", walkCmd, "/WalkDesign", []string{design, "--from", "Y1", "--kind", "small-parts", "--goal", "pin", "--to", "Y1.1"}},
		{"walk goal csv", walkCmd, "/WalkDesign", []string{design, "--from", "Y1", "--kind", "small-parts", "--goal", "rail", "--format", "csv", "--table", "walk_goal"}},
		{"review markdown", reviewCmd, "/CreateReview", []string{design}},
		{"review json", reviewCmd, "/CreateReview", []string{design, "--format", "json"}},
		{"lexicon text", lexiconCmd, "/GetEffectiveLexicon", []string{design}},
		{"lexicon yaml", lexiconCmd, "/GetEffectiveLexicon", []string{design, "--format", "yaml"}},
		{"lexicon net", lexiconCmd, "/ExplainNet", []string{design, "--net", "PMIC_EN"}},
		{"lexicon try", lexiconCmd, "/CompareLexicons", []string{design, "--try", "testdata/lexicon/no-control.yaml"}},
		{"lexicon try json", lexiconCmd, "/CompareLexicons", []string{design, "--try", "testdata/lexicon/no-control.yaml", "--format", "json"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			before := len(served())
			local, remote := runBoth(t, c.mk, url, c.args...)
			reached := false
			for _, p := range served()[before:] {
				reached = reached || strings.HasSuffix(p, c.rpc)
			}
			if !reached {
				t.Errorf("the --remote run never called %s on the server (it called %v)", c.rpc, served()[before:])
			}
			// A count guard, so an empty answer on both sides cannot pass as agreement.
			if len(strings.TrimSpace(local)) < 40 {
				t.Fatalf("the local run printed %d bytes, too few to compare:\n%s", len(local), local)
			}
			// The local run reads the project's datasheets folder, and the server reads the same facts
			// from its own datasheet service, which a citation names as the shared corpus (agni issue
			// 2523). The facts agree, and only that name differs.
			cited := len(sharedCorpus.FindAllString(remote, -1))
			remote = sharedCorpus.ReplaceAllString(remote, `"corpus":${1}"project"`)
			// The server serves no folder the project names, so a review's RunConfig names the project's
			// datasheets folder as left out, where the local run opened it (agni issue 2536). Only the
			// review's JSON carries a RunConfig, and it has to name that folder.
			if leftOut := projectFolderLeftOut.FindAllString(remote, -1); strings.Contains(c.name, "review json") && len(leftOut) != 1 {
				t.Errorf("the remote review names the project's folder as left out %d times; want once", len(leftOut))
			}
			remote = projectFolderLeftOut.ReplaceAllString(remote, `"datasheetsLeftOut":${1}[]`)
			if local != remote {
				t.Errorf("--remote printed something else.\n--- local\n%s\n--- remote\n%s", local, remote)
			}
			if strings.Contains(c.name, "json") && strings.Contains(c.name, "check") && cited == 0 {
				t.Errorf("--remote cited no fact from the server's datasheet service, so this case proves nothing about it")
			}
		})
	}
}

// sharedCorpus matches a citation's corpus name in JSON, whatever spacing protojson chose.
var sharedCorpus = regexp.MustCompile(`"corpus":(\s*)"shared"`)

// projectFolderLeftOut matches a RunConfig naming the tutorial project's datasheets folder alone as left
// out, whatever spacing protojson chose.
var projectFolderLeftOut = regexp.MustCompile(`"datasheetsLeftOut":(\s*)\[\s*"mount://tut/params"\s*\]`)

// TestRemoteRefusesWhatItCannotSend holds the two refusals --remote makes rather than answering from
// somewhere else. It refuses a flag that configures this process's engine. It also refuses a design
// whose files this process cannot list to send, and it does so before anything reaches the server.
func TestRemoteRefusesWhatItCannotSend(t *testing.T) {
	url, design, served := remoteParityServer(t)
	run := func(mk func() *cobra.Command, args ...string) error {
		cmd := mk()
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs(append(args, "--remote", url))
		return cmd.Execute()
	}
	err := run(checkCmd, design, "--datasheets", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "--datasheets configures the engine in this process") {
		t.Errorf("check --datasheets --remote: err = %v, want the local-only refusal", err)
	}
	err = run(func() *cobra.Command { return withTiming(queryCmd(), true) }, design, `component.mpn(?r, ?m) => ?r`, "--timing")
	if err == nil || !strings.Contains(err.Error(), "--timing times this process") {
		t.Errorf("query --timing --remote: err = %v, want the timing refusal", err)
	}
	before := len(served())
	err = run(queryCmd, filepath.Join(t.TempDir(), "elsewhere.kicad_sch"), `component.mpn(?r, ?m) => ?r`)
	if err == nil || !strings.Contains(err.Error(), "files to send") {
		t.Errorf("query of a path that is not here: err = %v, want the refusal to list its files", err)
	}
	for _, p := range served()[before:] {
		if strings.HasSuffix(p, "/Ingest") {
			t.Errorf("a design whose files could not be listed was ingested anyway (%s)", p)
		}
	}
}

// TestABadQueryPointsAtItsPlace checks that a query that would not parse prints the line it stopped
// on, with a caret under the place. That holds whether this process or a --remote server parsed it.
func TestABadQueryPointsAtItsPlace(t *testing.T) {
	url, design, _ := remoteParityServer(t)
	want := "\n  component.net(?r ?n) => ?r\n                ^"
	for _, extra := range [][]string{nil, {"--remote", url}} {
		cmd := queryCmd()
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs(append([]string{design, `component.net(?r ?n) => ?r`}, extra...))
		err := cmd.Execute()
		if err == nil {
			t.Fatalf("%v: the malformed query was answered", extra)
		}
		if !strings.HasSuffix(err.Error(), want) {
			t.Errorf("%v: error\n%s\nwant it to end with%s", extra, err, want)
		}
	}
}
