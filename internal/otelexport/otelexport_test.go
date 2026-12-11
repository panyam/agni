//go:build !js && !wasip1

package otelexport

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	sdklog "go.opentelemetry.io/otel/sdk/log"

	"github.com/panyam/goapplib/telemetry/telemetrytest"

	"connectrpc.com/connect"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/panyam/agni/core/timing"
	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// secret is design text the inputs below carry, which nothing exported may hold.
const secret = "VDD_3V3"

// exported runs one interval's lines and one request through an Exporter, with design text in every
// place the engine could put it, and returns what the exporter produced.
func exported(t *testing.T) (metricdata.ResourceMetrics, []sdktrace.ReadOnlySpan, []sdklog.Record) {
	t.Helper()
	reader := sdkmetric.NewManualReader()
	spans := tracetest.NewSpanRecorder()
	logs := &telemetrytest.LogRecorder{}
	e, err := New(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)), sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)))
	if err != nil {
		t.Fatal(err)
	}
	e.LogTo(otelslog.NewHandler("agni-serve", otelslog.WithLoggerProvider(sdklog.NewLoggerProvider(sdklog.WithProcessor(logs)))), 500*time.Microsecond)
	for range 2 {
		e.Observe(feedback.IntervalLine{
			Live: 100, IdleLive: 10, Peak: 300, CacheHeld: 50, CacheBudget: 1000, PartsHeld: 7,
			CacheKinds: map[feedback.CacheKind]int64{"parse": 30, secret: 20},
			Requests:   3, Evictions: 1, Refusals: 1, SchematicRereads: 1, CPU: time.Second,
		}, []feedback.DesignLine{{
			Design: 1<<48 - 1, Held: 40, Viewers: 2,
			Steps: []feedback.DiagStep{
				{Step: feedback.ViewOpen, Requests: 2, Failed: 1, Total: 3 * time.Second},
				{Step: secret, Requests: 1, Total: time.Second},
			},
		}})
	}
	proc := webapiconnect.CheckServiceCheckDesignProcedure
	e.OnRequest(proc, time.Now(), timing.Snapshot{
		Total: 50 * time.Millisecond,
		Stages: []timing.Stage{
			{Name: "build.parse", Start: time.Millisecond, Dur: 10 * time.Millisecond},
			{Name: "build." + secret, Start: 11 * time.Millisecond, Dur: time.Millisecond},
			{Name: secret, Start: 12 * time.Millisecond, Dur: time.Millisecond},
		},
		Lookups: []timing.Lookup{
			{Layer: "parse", Source: "memory", URI: "file:///boards/" + secret + ".kicad_pcb"},
			{Layer: secret, Source: secret},
		},
		Rules: []timing.RuleTime{{Name: secret, Dur: time.Millisecond}},
		Plans: []timing.Plan{{Query: secret, Text: secret}},
	}, connect.NewError(connect.CodeNotFound, errors.New("no file /boards/"+secret+".kicad_pcb")))
	e.OnRequest("/"+secret+"/Method", time.Now(), timing.Snapshot{Total: time.Millisecond}, nil)

	var rm metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &rm); err != nil {
		t.Fatal(err)
	}
	return rm, spans.Ended(), logs.Records()
}

// allow is agni's allowlist: the attribute keys the exporter sets, and its fixed words.
var allow = telemetrytest.Allow{Keys: AttributeKeys, Value: fixedWord}

// fixedWord reports whether a string value comes from one of the exporter's fixed lists.
func fixedWord(v string) bool {
	if v == "connect_rpc" || v == "other" || v == "cache" || v == msgFailed || v == msgSlow || procedureWord(v) == v || stageWord(v) == v || tierWord(v) == v ||
		stepWord(feedback.ViewerStep(v)) == v || string(feedback.CacheKindOf(v)) == v {
		return true
	}
	if prefix, layer, ok := strings.Cut(v, "."); ok && layerStages[prefix] && string(feedback.CacheKindOf(layer)) == layer {
		return true
	}
	for c := connect.Code(1); c <= connect.CodeUnauthenticated; c++ {
		if c.String() == v {
			return true
		}
	}
	return false
}

// TestALogRecordSaysWhichRequestFailedOrWasSlow holds the failed request's record to its procedure
// and connect code, and the slow one's to its procedure, total and slowest stage, each in its
// request's trace (agni issue 2360). The slow request's procedure is no agni service's, so it reads
// "other".
func TestALogRecordSaysWhichRequestFailedOrWasSlow(t *testing.T) {
	_, spans, logs := exported(t)
	if len(logs) != 2 {
		t.Fatalf("got %d log records, want one failed and one slow", len(logs))
	}
	attrs := func(r sdklog.Record) map[string]string {
		out := map[string]string{}
		r.WalkAttributes(func(kv attribute.KeyValue) bool {
			out[string(kv.Key)] = kv.Value.String()
			return true
		})
		return out
	}
	traces := map[string]bool{}
	for _, s := range spans {
		traces[s.SpanContext().TraceID().String()] = true
	}
	failed, slow := logs[0], logs[1]
	if got := attrs(failed); failed.Body().AsString() != msgFailed || got[string(keyMethod)] != webapiconnect.CheckServiceCheckDesignProcedure || got[string(keyCode)] != "not_found" {
		t.Errorf("failed record %q %v; want the CheckDesign procedure and not_found", failed.Body().AsString(), got)
	}
	if got := attrs(slow); slow.Body().AsString() != msgSlow || got[string(keyMethod)] != "other" || got[string(keyMillis)] != "1" {
		t.Errorf("slow record %q %v; want procedure other and 1 ms", slow.Body().AsString(), got)
	}
	for _, r := range logs {
		if !traces[r.TraceID().String()] {
			t.Errorf("record %q carries trace %s, which no span has", r.Body().AsString(), r.TraceID())
		}
	}
}

// TestExportedAttributesNameNoDesign feeds the exporter design text everywhere the engine could put
// it, a URI, a net name as a cache layer, a stage, a step, a rule, a query, an error and a
// procedure, and walks every exported metric point, span and event (agni issue 2145). Each key must
// be one of AttributeKeys, and each string value and span name a word from the fixed lists.
func TestExportedAttributesNameNoDesign(t *testing.T) {
	rm, spans, logs := exported(t)
	w := telemetrytest.Walk(telemetrytest.Exported{Metrics: rm, Spans: spans, Logs: logs}, allow)
	if w.Points < 20 || w.Spans < 5 || w.Events != 2 || w.Logs != 2 {
		t.Fatalf("walked %d metric points, %d spans, %d events and %d log records; want at least 20, 5 and 2, and 2", w.Points, w.Spans, w.Events, w.Logs)
	}
	for _, p := range w.Problems {
		t.Error(p)
	}
}

// TestTheNameFreeWalkFindsDesignText is the walk's control: the same allowlist, on a span named for
// a design that carries its URI under a key of its own and a design word as a cache kind, finds the
// name, the key, its value and the kind.
func TestTheNameFreeWalkFindsDesignText(t *testing.T) {
	span := tracetest.SpanStub{
		Name: secret,
		Attributes: []attribute.KeyValue{
			attribute.String("agni.uri", "file:///boards/"+secret+".kicad_pcb"),
			keyCacheKind.String(secret),
		},
	}.Snapshot()
	w := telemetrytest.Walk(telemetrytest.Exported{Spans: []sdktrace.ReadOnlySpan{span}}, allow)
	if len(w.Problems) != 4 {
		t.Errorf("the walk found %d problems, want 4 (the name, the key, its value, the kind): %q", len(w.Problems), w.Problems)
	}
}

// TestMetricsCarryTheLinesNumbers holds a gauge to the last interval's value, a counter to the sum of
// every interval's, and a design's step counter to its steps' sum, with the design's number intact.
func TestMetricsCarryTheLinesNumbers(t *testing.T) {
	rm, _, _ := exported(t)
	ints := map[string]int64{}
	var designRequests int64
	var design int64
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			switch d := m.Data.(type) {
			case metricdata.Gauge[int64]:
				if len(d.DataPoints) == 1 {
					ints[m.Name] = d.DataPoints[0].Value
				}
			case metricdata.Sum[int64]:
				if m.Name == "agni.design.requests" {
					for _, p := range d.DataPoints {
						if v, ok := p.Attributes.Value(keyStep); ok && v.AsString() == string(feedback.ViewOpen) {
							designRequests = p.Value
							dv, _ := p.Attributes.Value(keyDesign)
							design = dv.AsInt64()
						}
					}
				} else if len(d.DataPoints) == 1 {
					ints[m.Name] = d.DataPoints[0].Value
				}
			}
		}
	}
	for name, want := range map[string]int64{
		"agni.server.heap.live": 100, "agni.server.memory.peak": 300, "agni.server.cache.budget": 1000,
		"agni.server.requests": 6, "agni.server.cache.evictions": 2, "agni.server.schematic.rereads": 2,
	} {
		if ints[name] != want {
			t.Errorf("%s = %d, want %d", name, ints[name], want)
		}
	}
	if designRequests != 4 || design != 1<<48-1 {
		t.Errorf("design %d opened %d times, want design %d opened 4 times", design, designRequests, int64(1<<48-1))
	}
}

// TestARequestIsASpanWithItsStages holds a request's span to its procedure and its length, and each
// stage to a child span at its offset.
func TestARequestIsASpanWithItsStages(t *testing.T) {
	_, spans, _ := exported(t)
	var root sdktrace.ReadOnlySpan
	var children []sdktrace.ReadOnlySpan
	for _, s := range spans {
		if s.Name() == webapiconnect.CheckServiceCheckDesignProcedure {
			root = s
		}
	}
	if root == nil {
		t.Fatal("no span for CheckDesign")
	}
	for _, s := range spans {
		if s.Parent().SpanID() == root.SpanContext().SpanID() {
			children = append(children, s)
		}
	}
	if got := root.EndTime().Sub(root.StartTime()); got != 50*time.Millisecond {
		t.Errorf("the request's span lasts %v, want 50ms", got)
	}
	if len(children) != 3 || children[0].Name() != "build.parse" || children[0].StartTime().Sub(root.StartTime()) != time.Millisecond {
		t.Fatalf("children %v, want build.parse first at 1ms, and two more", children)
	}
	if v := root.Attributes(); !slices.Contains(v, keyCode.String("not_found")) {
		t.Errorf("a failed request's span has %v, want its connect code", v)
	}
}
