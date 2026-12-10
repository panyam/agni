package feedback

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// A process's run reads back from its --diagnostics lines: the most it held, where its heap and
// cache ended, its CPU, and each cache layer its requests built (agni issue 2265).
func TestReadDiagnosticsSumsAProcessRun(t *testing.T) {
	lines := strings.Join([]string{
		`{"kind":"interval","peak_bytes":300,"live_bytes":120,"cpu_ns":1000,"cache_held_bytes":80,"requests":4}`,
		`{"kind":"design","design":7,"steps":[{"step":"read the board","built":2,"restored":1,"built_layers":["parse","board"]}]}`,
		`not json`,
		`{"kind":"interval","peak_bytes":200,"live_bytes":40,"cpu_ns":500,"cache_held_bytes":12,"requests":2}`,
		`{"kind":"design","design":7,"steps":[{"step":"pack the board's layers","built":1,"restored":3,"built_layers":["board","packedboardkeys"]}]}`,
		`{"kind":"interval","peak_bytes":210,"live_bytes`,
	}, "\n")
	run, err := ReadDiagnostics(strings.NewReader(lines))
	if err != nil {
		t.Fatal(err)
	}
	want := ProcessRun{
		Peak: 300, Live: 40, LivePeak: 120, CPU: 1500 * time.Nanosecond, CacheHeld: 12, CachePeak: 80,
		Requests: 6, Built: 3, Restored: 4, BuiltLayers: []CacheKind{"parse", "board", "packedboardkeys"},
	}
	if run.Peak != want.Peak || run.Live != want.Live || run.LivePeak != want.LivePeak || run.CPU != want.CPU ||
		run.CacheHeld != want.CacheHeld || run.CachePeak != want.CachePeak || run.Requests != want.Requests ||
		run.Built != want.Built || run.Restored != want.Restored || !slices.Equal(run.BuiltLayers, want.BuiltLayers) {
		t.Errorf("run = %+v\nwant  %+v", run, want)
	}
}
