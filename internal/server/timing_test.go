package server

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/panyam/agni/core/timing"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// slowCall runs one request through the timing interceptor, its handler spending a stage and a rule.
func slowCall(t *testing.T, tm Timing) {
	t.Helper()
	routedCall(t, tm, "")
}

// routedCall is slowCall with the request carrying routed in X-Agni-Design, or no header for "".
func routedCall(t *testing.T, tm Timing, routed string) {
	t.Helper()
	next := func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		end := timing.Begin(ctx, "rules")
		time.Sleep(2 * time.Millisecond)
		end()
		timing.Ruled(ctx, "copper-clearance", 2*time.Millisecond)
		timing.Cached(ctx, "model", "built")
		return connect.NewResponse(&webapi.ListRulesResponse{}), nil
	}
	req := connect.NewRequest(&webapi.ListRulesRequest{})
	if routed != "" {
		req.Header().Set("X-Agni-Design", routed)
	}
	if _, err := tm.Interceptor()(next)(context.Background(), req); err != nil {
		t.Fatal(err)
	}
}

// TestASlowRequestIsLoggedWithWhatTookTheTime holds --slow-request to one line naming the stage that
// dominated, which tier answered each read, and the slowest rules. The issue had two motivating
// causes, a stage that dominates and a cache layer missing on every request (agni issue 914).
func TestASlowRequestIsLoggedWithWhatTookTheTime(t *testing.T) {
	var lines []string
	log := func(format string, args ...any) {
		lines = append(lines, strings.TrimSpace(fmt.Sprintf(format, args...)))
	}
	slowCall(t, Timing{Slow: time.Nanosecond, Log: log})
	if len(lines) != 1 {
		t.Fatalf("logged %d lines, want one: %q", len(lines), lines)
	}
	for _, want := range []string{"slow request:", "slowest stage rules", "cache model=built", "slowest rules copper-clearance"} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("the line lacks %q: %s", want, lines[0])
		}
	}
	lines = nil
	slowCall(t, Timing{Slow: time.Hour, Log: log})
	if len(lines) != 0 {
		t.Errorf("a request under the threshold was logged: %q", lines)
	}
}

// TestASlowEvaluationIsLoggedWithItsPlan holds the log line to carrying the plan when evaluating a
// query was the slowest stage, and only then.
func TestASlowEvaluationIsLoggedWithItsPlan(t *testing.T) {
	s := timing.Snapshot{
		Total:  time.Second,
		Stages: []timing.Stage{{Name: "evaluate", Dur: 900 * time.Millisecond}, {Name: "read.netlist", Dur: 50 * time.Millisecond}},
		Plans:  []timing.Plan{{Query: "net.reaches(?a, ?b) => ?a", Text: "goal\n  net.reaches(?a, ?b)"}},
	}
	line := SlowLine("/agni.v1.webapi.QueryService/RunQuery", "", time.Millisecond, s)
	if !strings.Contains(line, "plan for net.reaches(?a, ?b) => ?a") || !strings.Contains(line, "    goal") {
		t.Errorf("a slow evaluation's line carries no plan:\n%s", line)
	}
	s.Stages[0].Name = "read.board"
	if line := SlowLine("x", "", time.Millisecond, s); strings.Contains(line, "plan for") {
		t.Errorf("a line whose slowest stage was a read carries a plan:\n%s", line)
	}
}

// A slow request's line names a shape tiling fell short on, and leaves out one it tiled well (agni
// 2014).
func TestASlowRequestNamesAShapeTilingFellShortOn(t *testing.T) {
	s := timing.Snapshot{
		Total:  time.Second,
		Stages: []timing.Stage{{Name: "build.packedboard", Dur: 900 * time.Millisecond}},
		Tiled: []timing.TiledShape{
			{Layer: "In1.Cu", Net: "GND", Vertices: 82000, Cells: 32, LargestCell: 3900},
			{Layer: "In2.Cu", Net: "+3V3", Vertices: 66000, Cells: 3, LargestCell: 60000, Uncut: 1},
		},
	}
	line := SlowLine("/agni.v1.webapi.DesignViewService/GetSheet", "", time.Millisecond, s)
	if !strings.Contains(line, "tiling fell short on In2.Cu +3V3:") || !strings.Contains(line, "1 uncut") {
		t.Errorf("the line does not name the uncut shape:\n%s", line)
	}
	if strings.Contains(line, "In1.Cu GND") {
		t.Errorf("the line names a shape that tiled well:\n%s", line)
	}
}

// A slow request's line names the routing key it carried, so a replica's log says which design a
// request was routed by, and a client's test can see the header arrive (agni issue 2151). A request
// with no key names none.
func TestASlowRequestNamesTheRoutingKeyItCarried(t *testing.T) {
	var lines []string
	log := func(format string, args ...any) { lines = append(lines, fmt.Sprintf(format, args...)) }
	routedCall(t, Timing{Slow: time.Nanosecond, Log: log}, "8f3a")
	routedCall(t, Timing{Slow: time.Nanosecond, Log: log}, "")
	if len(lines) != 2 {
		t.Fatalf("logged %d lines, want two: %q", len(lines), lines)
	}
	if !strings.Contains(lines[0], "; routed 8f3a") {
		t.Errorf("the routed request's line names no key: %s", lines[0])
	}
	if strings.Contains(lines[1], "routed") {
		t.Errorf("a request without the header names a key: %s", lines[1])
	}
}

// TestOnRequestHearsEveryRequestWithItsStages holds OnRequest to every request, timed whether or not
// it asked, with when it ended and its stages (agni issue 2145). A request built here carries no
// procedure, so cmd/agni's OpenTelemetry test holds the procedure.
func TestOnRequestHearsEveryRequestWithItsStages(t *testing.T) {
	type heard struct {
		end  time.Time
		snap timing.Snapshot
	}
	var got []heard
	before := time.Now()
	slowCall(t, Timing{OnRequest: func(_ string, end time.Time, s timing.Snapshot, _ error) {
		got = append(got, heard{end, s})
	}})
	if len(got) != 1 {
		t.Fatalf("OnRequest heard %d requests, want 1", len(got))
	}
	h := got[0]
	if h.end.Before(before) || h.snap.Total < 2*time.Millisecond {
		t.Errorf("end %v before the call at %v, or total %v under the 2 ms stage", h.end, before, h.snap.Total)
	}
	if len(h.snap.Stages) != 1 || h.snap.Stages[0].Name != "rules" {
		t.Errorf("stages %+v, want the rules stage", h.snap.Stages)
	}
}
