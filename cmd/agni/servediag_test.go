package main

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
)

// diagnosticsRun serves the tutorial gateway with --diagnostics into a file, walks it with viewers
// one after another as the viewer opens it, stops the server, and returns the lines it wrote.
func diagnosticsRun(t *testing.T, viewers int, key []byte) (intervals []feedback.IntervalLine, designs []feedback.DesignLine) {
	t.Helper()
	freshWorkspace(t)
	cliMountSpecs = []string{"tut=" + filepath.Join("..", "..", "examples", "tutorial-project")}
	ws, err := workspace()
	if err != nil {
		t.Fatal(err)
	}
	src, err := newDesignResolver(ws).Resolve(context.Background(), "mount://tut/boards/gateway")
	if err != nil {
		t.Fatal(err)
	}
	u, err := mounts.ParseURI(src.NetlistURI)
	if err != nil {
		t.Fatal(err)
	}
	m, ok := mountset.Find(ws.Mounts(), u.Mount)
	if !ok {
		t.Fatalf("no mount %q", u.Mount)
	}
	path := filepath.Join(t.TempDir(), "diag.jsonl")
	// An hour's interval writes nothing until the server stops, so the run is one interval.
	srv, err := startServing(m, viewerOpts{diagnostics: &diagnosticsConfig{path: path, every: time.Hour, keys: service.NewDesignKeys(key)}})
	if err != nil {
		t.Fatal(err)
	}
	def := &webapi.Snapshot{Uri: src.NetlistURI}
	for i := range viewers {
		v := &profileViewer{srv: srv, def: def, id: "diag-" + string(rune('a'+i))}
		v.walk(context.Background(), func(s feedback.ViewerStep, _ stepCost, err error) {
			if err != nil && err != errStepSkipped {
				t.Errorf("viewer %d, step %q: %v", i, s, err)
			}
		})
	}
	srv.stop()

	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var kind struct{ Kind feedback.DiagKind }
		if err := json.Unmarshal(sc.Bytes(), &kind); err != nil {
			t.Fatalf("line %q: %v", sc.Text(), err)
		}
		switch kind.Kind {
		case feedback.DiagInterval:
			var l feedback.IntervalLine
			if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
				t.Fatal(err)
			}
			intervals = append(intervals, l)
		case feedback.DiagDesign:
			var l feedback.DesignLine
			if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
				t.Fatal(err)
			}
			designs = append(designs, l)
		default:
			t.Fatalf("line of kind %q: %s", kind.Kind, sc.Text())
		}
	}
	return intervals, designs
}

// A server run with --diagnostics writes a line for the server and one for the design its viewers
// opened, with the design's shape and what each viewer step cost (agni issue 2123).
func TestServeDiagnosticsWritesWhatAViewerCost(t *testing.T) {
	intervals, designs := diagnosticsRun(t, 2, []byte("a key"))
	if len(intervals) != 1 || len(designs) != 1 {
		t.Fatalf("wrote %d interval lines and %d design lines, want one of each for one interval of one design", len(intervals), len(designs))
	}
	in, d := intervals[0], designs[0]
	if in.Live <= 0 || in.Peak <= 0 || in.IdleLive <= 0 || in.Designs != 1 || in.Requests == 0 {
		t.Errorf("interval line = %+v, want memory, one design and its requests", in)
	}
	if in.CacheHeld <= 0 || in.CacheBudget < 0 {
		t.Errorf("cache held %d of %d, want the design's reads counted", in.CacheHeld, in.CacheBudget)
	}
	if d.Design == 0 || d.Design >= 1<<48 || !d.FirstRead || d.Viewers != 2 {
		t.Errorf("design line = %+v, want a 48-bit number, read first in this interval, by 2 viewers", d)
	}
	if d.Pins == 0 || d.Parts == 0 || d.Nets == 0 || d.Board == nil || d.Board.Pads == 0 || d.Held <= 0 {
		t.Errorf("design line = %+v, board %+v, want the kept design's and board's shape", d, d.Board)
	}
	if d.Inputs.BoardFiles != 1 || d.Inputs.BoardBytes == 0 || d.Inputs.DesignFiles == 0 || d.Inputs.DesignBytes == 0 {
		t.Errorf("inputs = %+v, want the schematic's files and one board", d.Inputs)
	}
	steps := map[feedback.ViewerStep]feedback.DiagStep{}
	for _, s := range d.Steps {
		steps[s.Step] = s
	}
	// Each viewer opens with Ingest and GetSummary, ingests again for the board, packs it with a
	// catalog and its layers, and runs the check once. Layers go by GET, as the viewer sends them, so
	// the second viewer's come from the cache of compressed answers and never reach a handler (agni
	// issue 2207). That step counts both catalogs and one layers request.
	want := map[feedback.ViewerStep]int{feedback.ViewOpen: 4, feedback.ViewBoard: 2, feedback.ViewLayers: 3, feedback.ViewCheck: 2}
	for step, n := range want {
		if s := steps[step]; s.Requests != n || s.Failed != 0 || s.Total < 0 {
			t.Errorf("step %q = %+v, want %d requests, none failed, total %v not negative", step, s, n, s.Total)
		}
	}
	// Only the open is held to a time above zero, since it parses the design. A step that a kept answer
	// serves can sum to 0s on Windows's coarse clock (agni issue 2197).
	if s := steps[feedback.ViewOpen]; s.Total <= 0 {
		t.Errorf("open = %+v, total %v, want the parse's time recorded", s, s.Total)
	}
	if s := steps[feedback.ViewSheets]; s.Requests == 0 || s.Requests%2 != 0 {
		t.Errorf("sheets = %+v, want each viewer's sheets", s)
	}
	if steps[feedback.ViewOpen].Built == 0 || steps[feedback.ViewCheck].Kept == 0 {
		t.Errorf("open %+v, check %+v: want the first open built and the second check kept", steps[feedback.ViewOpen], steps[feedback.ViewCheck])
	}
}

// One key numbers a design alike on two servers, so replicas' lines join, and another key numbers it
// differently.
func TestServeDiagnosticsNumbersADesignByItsKey(t *testing.T) {
	_, a := diagnosticsRun(t, 1, []byte("shared"))
	_, b := diagnosticsRun(t, 1, []byte("shared"))
	_, c := diagnosticsRun(t, 1, []byte("another"))
	if len(a) != 1 || len(b) != 1 || len(c) != 1 {
		t.Fatalf("design lines %d, %d, %d, want one each", len(a), len(b), len(c))
	}
	if a[0].Design != b[0].Design {
		t.Errorf("one key gave %d and %d", a[0].Design, b[0].Design)
	}
	if a[0].Design == c[0].Design {
		t.Errorf("two keys both gave %d", a[0].Design)
	}
}
