package main

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/panyam/agni/feedback"
)

// trial --profile --roles prepares a design in one agni serve process and serves it from another
// over the same stores (agni issue 2265). The serve process has no mount, so it reads only what
// ingest wrote: it restores the design's parse, board and drawing rather than building them. The
// check's model and analysis layers it still builds, until agni issue 2302 reads rules from parts.
func TestARolesRunServesWhatIngestWrote(t *testing.T) {
	if testing.Short() {
		t.Skip("starts two agni serve processes")
	}
	t.Setenv("AGNI_TEST_RUN_CLI", "1")
	was := rolesExecutable
	rolesExecutable = func() (string, error) { return os.Args[0], nil }
	t.Cleanup(func() { rolesExecutable = was })

	run, err := rolesRun(context.Background(), "../../examples/tutorial-project/boards/gateway")
	if err != nil {
		t.Fatal(err)
	}
	if run.Designs == 0 || run.PrepareTook <= 0 {
		t.Errorf("ingest prepared %d designs in %s; want the tutorial's", run.Designs, run.PrepareTook)
	}
	if run.Ingest.Peak <= 0 || run.Serve.Peak <= 0 || run.Serve.Requests == 0 {
		t.Errorf("ingest %+v, serve %+v; want each process's own diagnostics", run.Ingest, run.Serve)
	}
	walked := map[feedback.ViewerStep]feedback.ProfileStep{}
	for _, s := range run.ServeSteps {
		walked[s.Step] = s
	}
	if s := walked[feedback.ViewLayers]; s.Status != feedback.StatusOK || s.Answer <= 0 {
		t.Errorf("the serve process drew the layers as %+v; want them drawn", s)
	}
	for _, k := range []feedback.CacheKind{"parse", "design", "board", "geometry", "packedboard"} {
		if slices.Contains(run.Serve.BuiltLayers, k) {
			t.Errorf("the serve process built %s; want it restored from what ingest wrote (built: %v)", k, run.Serve.BuiltLayers)
		}
	}
	if run.ServeViewing.Peak <= 0 || run.ServeViewing.Requests == 0 || run.ServeViewing.Requests >= run.Serve.Requests {
		t.Errorf("serve while viewing %+v, after the check %+v; want viewing read before the check's requests", run.ServeViewing, run.Serve)
	}
	if run.Serve.Restored == 0 {
		t.Error("the serve process restored nothing, so the check above passed for nothing")
	}
}
