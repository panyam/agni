package server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/panyam/agni/core/timing"
	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/memwatch"
	"github.com/panyam/agni/readers/edif"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/blobs"
)

// diagCall runs one request through a Timing that feeds d, its handler reading one cached layer of
// uri, and answering resp.
func diagCall(t *testing.T, d *Diagnostics, req connect.AnyRequest, uri string, resp connect.AnyResponse) {
	t.Helper()
	next := func(ctx context.Context, _ connect.AnyRequest) (connect.AnyResponse, error) {
		timing.CachedURI(ctx, "design", "memory", uri)
		return resp, nil
	}
	if _, err := (Timing{Diagnostics: d}).Interceptor()(next)(context.Background(), req); err != nil {
		t.Fatal(err)
	}
}

// diagLines parses what d wrote into its interval lines and its design lines.
func diagLines(t *testing.T, out *bytes.Buffer) (intervals []feedback.IntervalLine, designs []feedback.DesignLine) {
	t.Helper()
	sc := bufio.NewScanner(out)
	for sc.Scan() {
		var k struct{ Kind feedback.DiagKind }
		if err := json.Unmarshal(sc.Bytes(), &k); err != nil {
			t.Fatal(err)
		}
		switch k.Kind {
		case feedback.DiagInterval:
			var l feedback.IntervalLine
			_ = json.Unmarshal(sc.Bytes(), &l)
			intervals = append(intervals, l)
		case feedback.DiagDesign:
			var l feedback.DesignLine
			_ = json.Unmarshal(sc.Bytes(), &l)
			designs = append(designs, l)
		}
	}
	out.Reset()
	return intervals, designs
}

func newDiag(out *bytes.Buffer) *Diagnostics {
	d := &Diagnostics{Out: out, Keys: service.NewDesignKeys([]byte("k")), Cache: service.NewDesignCache(10)}
	d.Start()
	return d
}

// A design is read first in one interval alone. The next interval it is touched in says so, and an
// interval that touched nothing writes the server's line alone (agni issue 2123).
func TestADesignIsReadFirstInOneIntervalAlone(t *testing.T) {
	var out bytes.Buffer
	d := newDiag(&out)
	defer d.watch.Stop()
	open := func() {
		diagCall(t, d, connect.NewRequest(&webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: "mount://m/a"}}), "mount://m/a",
			connect.NewResponse(&webapi.Snapshot{Name: "snapshots/1", Uri: "mount://m/a"}))
	}
	open()
	d.Flush()
	in, ds := diagLines(t, &out)
	if len(in) != 1 || len(ds) != 1 || !ds[0].FirstRead || in[0].Requests != 1 {
		t.Fatalf("first interval: %d interval lines (%+v), design lines %+v; want one each, read first", len(in), in, ds)
	}
	open()
	d.Flush()
	if _, ds = diagLines(t, &out); len(ds) != 1 || ds[0].FirstRead {
		t.Errorf("second interval: design lines %+v, want one not read first", ds)
	}
	d.Flush()
	if in, ds = diagLines(t, &out); len(in) != 1 || len(ds) != 0 || in[0].Requests != 0 {
		t.Errorf("idle interval: %+v and %+v, want the server's line alone, with no requests", in, ds)
	}
}

// A request names a snapshot rather than a design. One ingested here goes to the design it was
// ingested for. One this server never saw ingested, as another replica's, goes to the design its
// reads name. Both count as viewers of that design.
func TestARequestIsChargedToItsSnapshotsDesign(t *testing.T) {
	var out bytes.Buffer
	d := newDiag(&out)
	defer d.watch.Stop()
	// The viewer names the design's folder, and the server answers with the netlist it resolved.
	diagCall(t, d, connect.NewRequest(&webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: "mount://m/"}}), "mount://m/a",
		connect.NewResponse(&webapi.Snapshot{Name: "snapshots/1", Uri: "mount://m/", Tiers: &webapi.SnapshotTiers{NetlistUri: "mount://m/a"}}))
	// The board read names the board's URI, and the check names neither: both go by the snapshot.
	diagCall(t, d, connect.NewRequest(&webapi.GetBoardCatalogRequest{Snapshot: "snapshots/1"}), "mount://m/a.kicad_pcb", connect.NewResponse(&webapi.GetBoardCatalogResponse{}))
	diagCall(t, d, connect.NewRequest(&webapi.CheckDesignRequest{Snapshot: "snapshots/1"}), "", connect.NewResponse(&webapi.CheckDesignResponse{}))
	// Another replica's snapshot, whose read names the board the first snapshot read.
	diagCall(t, d, connect.NewRequest(&webapi.GetSheetRequest{Snapshot: "snapshots/elsewhere"}), "mount://m/a.kicad_pcb", connect.NewResponse(&webapi.GetSheetResponse{}))
	d.Flush()
	_, ds := diagLines(t, &out)
	if len(ds) != 1 {
		t.Fatalf("design lines %+v, want every request on design a", ds)
	}
	steps := map[feedback.ViewerStep]int{}
	for _, s := range ds[0].Steps {
		steps[s.Step] = s.Requests
	}
	want := map[feedback.ViewerStep]int{feedback.ViewOpen: 1, feedback.ViewLayers: 1, feedback.ViewCheck: 1, feedback.ViewSheets: 1}
	for s, n := range want {
		if steps[s] != n {
			t.Errorf("step %q has %d requests, want %d (steps %v)", s, steps[s], n, steps)
		}
	}
	if ds[0].Viewers != 2 {
		t.Errorf("viewers = %d, want this server's snapshot and the other replica's", ds[0].Viewers)
	}
	// Another replica that never saw the ingest numbers the design by the netlist its reads name.
	var out2 bytes.Buffer
	other := newDiag(&out2)
	defer other.watch.Stop()
	diagCall(t, other, connect.NewRequest(&webapi.CheckDesignRequest{Snapshot: "snapshots/1"}), "mount://m/a", connect.NewResponse(&webapi.CheckDesignResponse{}))
	other.Flush()
	if _, ds2 := diagLines(t, &out2); len(ds2) != 1 || ds2[0].Design != ds[0].Design {
		t.Errorf("the other replica's lines %+v, want design %d", ds2, ds[0].Design)
	}
}

// A replica that never saw a stored design's snapshot ingested numbers its requests by the design's
// name, as its routing key does, by reading the snapshot's definition from the shared store (agni
// issue 2155). Before, it numbered them by the netlist the reads named, a number no router uses.
func TestAStoredDesignsSnapshotFromElsewhereKeepsItsNumber(t *testing.T) {
	var out bytes.Buffer
	d := newDiag(&out)
	defer d.watch.Stop()
	lookups := 0
	d.NamesSnapshots(func(_ context.Context, name string) string {
		lookups++
		if name == "snapshots/exercise-gl" {
			return "designs/gl"
		}
		return ""
	})
	view := "mount://uploads/gl/6b34bf1a71bb/schematic/glasgow.kicad_sch"
	for range 2 {
		diagCall(t, d, connect.NewRequest(&webapi.GetSummaryRequest{Snapshot: "snapshots/exercise-gl"}), view, connect.NewResponse(&webapi.GetSummaryResponse{}))
	}
	d.Flush()
	_, ds := diagLines(t, &out)
	want := service.NewDesignKeys([]byte("k")).Number("designs/gl")
	if len(ds) != 1 || ds[0].Design != want {
		t.Fatalf("design lines %+v, want one for designs/gl, number %d", ds, want)
	}
	if lookups != 1 {
		t.Errorf("the store was asked %d times for one snapshot, want once", lookups)
	}
}

// A server without --diagnostics times no request that did not ask, as before (agni issue 914).
func TestNoDiagnosticsTimesNoRequestThatDidNotAsk(t *testing.T) {
	timed := false
	next := func(ctx context.Context, _ connect.AnyRequest) (connect.AnyResponse, error) {
		timed = timing.From(ctx) != nil
		return connect.NewResponse(&webapi.ListRulesResponse{}), nil
	}
	call := func(tm Timing) bool {
		if _, err := tm.Interceptor()(next)(context.Background(), connect.NewRequest(&webapi.ListRulesRequest{})); err != nil {
			t.Fatal(err)
		}
		return timed
	}
	if call(Timing{}) {
		t.Error("a request nobody asked to time was timed")
	}
	var out bytes.Buffer
	d := newDiag(&out)
	defer d.watch.Stop()
	if !call(Timing{Diagnostics: d}) {
		t.Error("control: with diagnostics the request was not timed")
	}
}

// An interval line counts what the server's store of board parts holds, apart from the design cache
// (agni issue 2237), so a run with --board-parts shows where its bytes went.
func TestAnIntervalLineCountsTheBoardParts(t *testing.T) {
	var out bytes.Buffer
	d := newDiag(&out)
	parts := blobs.NewMemory()
	d.Parts = parts
	d.Start()
	d.Flush()
	if _, err := parts.Put(context.Background(), strings.NewReader("twelve bytes")); err != nil {
		t.Fatal(err)
	}
	d.Flush()
	intervals, _ := diagLines(t, &out)
	if len(intervals) != 2 {
		t.Fatalf("got %d interval lines, want 2", len(intervals))
	}
	if intervals[0].PartsHeld != 0 || intervals[1].PartsHeld != 12 {
		t.Errorf("parts held = %d then %d, want 0 then 12", intervals[0].PartsHeld, intervals[1].PartsHeld)
	}
}

// An interval line counts the EDIF schematic reads that read their file twice in it (agni issue
// 2338), and the next interval starts again from none.
func TestAnIntervalLineCountsSchematicRereads(t *testing.T) {
	var out bytes.Buffer
	d := newDiag(&out)
	f, err := os.Open("../../readers/edif/testdata/renamed-after-page.eds")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := edif.ReadSchematic(f, "renamed-after-page.eds"); err != nil {
		t.Fatal(err)
	}
	d.Flush()
	d.Flush()
	intervals, _ := diagLines(t, &out)
	if len(intervals) != 2 {
		t.Fatalf("got %d interval lines, want 2", len(intervals))
	}
	if intervals[0].SchematicRereads != 1 || intervals[1].SchematicRereads != 0 {
		t.Errorf("schematic rereads = %d then %d, want 1 then 0", intervals[0].SchematicRereads, intervals[1].SchematicRereads)
	}
}

// An interval line counts the CPU the process used over it (agni issue 2237), so an A/B of two
// server paths can compare what each cost in CPU as well as memory.
func TestAnIntervalLineCountsTheCPUItUsed(t *testing.T) {
	if memwatch.CPU() == 0 {
		t.Skip("this platform gives no process CPU time")
	}
	var out bytes.Buffer
	d := newDiag(&out)
	d.Start()
	for start := time.Now(); time.Since(start) < 200*time.Millisecond; {
	}
	d.Flush()
	d.Flush()
	intervals, _ := diagLines(t, &out)
	if len(intervals) != 2 {
		t.Fatalf("got %d interval lines, want 2", len(intervals))
	}
	if busy := intervals[0].CPU; busy < 50*time.Millisecond {
		t.Errorf("the busy interval counted %v of CPU over 200 ms of spinning, want at least 50 ms", busy)
	}
	if quiet := intervals[1].CPU; quiet >= intervals[0].CPU {
		t.Errorf("the quiet interval counted %v, no less than the busy one's %v", quiet, intervals[0].CPU)
	}
}

// A design line names the cache layers each step built, once each, so an operator can tell which
// read a restarted server failed to restore (agni issue 2309). A step that restored or kept its reads
// names none.
func TestADesignLineNamesTheLayersItsStepsBuilt(t *testing.T) {
	var out bytes.Buffer
	d := newDiag(&out)
	defer d.watch.Stop()
	call := func(req connect.AnyRequest, lookups ...timing.Lookup) {
		t.Helper()
		next := func(ctx context.Context, _ connect.AnyRequest) (connect.AnyResponse, error) {
			for _, l := range lookups {
				timing.CachedURI(ctx, l.Layer, l.Source, l.URI)
			}
			return connect.NewResponse(&webapi.Snapshot{Name: "snapshots/1", Uri: "mount://m/a"}), nil
		}
		if _, err := (Timing{Diagnostics: d}).Interceptor()(next)(context.Background(), req); err != nil {
			t.Fatal(err)
		}
	}
	open := connect.NewRequest(&webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: "mount://m/a"}})
	call(open, timing.Lookup{Layer: "parse", Source: "built", URI: "mount://m/a"},
		timing.Lookup{Layer: "design", Source: "built", URI: "mount://m/a"},
		timing.Lookup{Layer: "parse", Source: "built", URI: "mount://m/a"})
	call(connect.NewRequest(&webapi.GetSummaryRequest{Snapshot: "snapshots/1"}), timing.Lookup{Layer: "design", Source: "store", URI: "mount://m/a"})
	d.Flush()
	_, ds := diagLines(t, &out)
	if len(ds) != 1 || len(ds[0].Steps) != 1 {
		t.Fatalf("design lines %+v, want one design with one step", ds)
	}
	st := ds[0].Steps[0]
	if st.Built != 3 || st.Restored != 1 || !slices.Equal(st.BuiltLayers, []feedback.CacheKind{"parse", "design"}) {
		t.Errorf("the step built %d, restored %d, and names %v; want 3, 1 and [parse design]", st.Built, st.Restored, st.BuiltLayers)
	}
}

// An interval line splits what the cache holds by kind, as a profile names them, and leaves out a
// kind that holds nothing (agni issue 2342).
func TestCacheKindsGroupsTheHeldBytes(t *testing.T) {
	got := cacheKinds([]service.KindHeld{
		{Kind: "geometry", Entries: 1, Bytes: 100},
		{Kind: "parse", Entries: 1, Bytes: 40},
		{Kind: "somethingnew", Entries: 1, Bytes: 5},
		{Kind: "othernew", Entries: 2, Bytes: 6},
		{Kind: "design", Entries: 1, Bytes: 0},
	})
	want := map[feedback.CacheKind]int64{"geometry": 100, "parse": 40, feedback.CacheOther: 11}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("cacheKinds = %v; want %v", got, want)
	}
	if got := cacheKinds(nil); got != nil {
		t.Errorf("an empty cache's kinds = %v; want none", got)
	}
}

// TestDiagnosticsHandsObserveTheLinesItWrites holds Observe to the lines Out gets, interval and
// design alike, and to running with no Out at all, as a server exporting over OpenTelemetry with no
// --diagnostics file does (agni issue 2145).
func TestDiagnosticsHandsObserveTheLinesItWrites(t *testing.T) {
	var out bytes.Buffer
	d := newDiag(&out)
	defer d.watch.Stop()
	var seen []feedback.IntervalLine
	var seenDesigns []feedback.DesignLine
	d.Observe = func(i feedback.IntervalLine, ds []feedback.DesignLine) {
		seen = append(seen, i)
		seenDesigns = append(seenDesigns, ds...)
	}
	diagCall(t, d, connect.NewRequest(&webapi.ListRulesRequest{}), "file:///a.kicad_sch", connect.NewResponse(&webapi.ListRulesResponse{}))
	d.Flush()
	intervals, designs := diagLines(t, &out)
	if len(seen) != 1 || len(intervals) != 1 || seen[0].Requests != intervals[0].Requests || seen[0].Requests != 1 {
		t.Fatalf("Observe saw %+v, the file %+v; want one interval of one request in each", seen, intervals)
	}
	if len(seenDesigns) != 1 || len(designs) != 1 || seenDesigns[0].Design != designs[0].Design {
		t.Fatalf("Observe saw designs %+v, the file %+v; want the one design in each", seenDesigns, designs)
	}

	d.Out = nil
	diagCall(t, d, connect.NewRequest(&webapi.ListRulesRequest{}), "file:///a.kicad_sch", connect.NewResponse(&webapi.ListRulesResponse{}))
	d.Flush()
	if len(seen) != 2 || seen[1].Requests != 1 || len(seenDesigns) != 2 {
		t.Errorf("with no Out, Observe saw %d intervals and %d design lines, want 2 and 2", len(seen), len(seenDesigns))
	}
}
