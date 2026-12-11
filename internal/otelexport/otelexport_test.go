//go:build !js && !wasip1

package otelexport

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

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
func exported(t *testing.T) (metricdata.ResourceMetrics, []sdktrace.ReadOnlySpan) {
	t.Helper()
	reader := sdkmetric.NewManualReader()
	spans := tracetest.NewSpanRecorder()
	e, err := New(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)), sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)))
	if err != nil {
		t.Fatal(err)
	}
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
	return rm, spans.Ended()
}

// fixedWord reports whether a string value comes from one of the exporter's fixed lists.
func fixedWord(v string) bool {
	if v == "connect_rpc" || v == "other" || v == "cache" || procedureWord(v) == v || stageWord(v) == v || tierWord(v) == v ||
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

// nameFree lists what in a set of attributes, or a name, breaks the guarantee: a key outside
// AttributeKeys, or a string value or name outside the fixed lists.
func nameFree(where string, names []string, attrs []attribute.KeyValue) []string {
	var bad []string
	for _, n := range names {
		if !fixedWord(n) {
			bad = append(bad, fmt.Sprintf("%s: name %q", where, n))
		}
	}
	for _, a := range attrs {
		if !slices.Contains(AttributeKeys, a.Key) {
			bad = append(bad, fmt.Sprintf("%s: key %q", where, a.Key))
		}
		if a.Value.Type() == attribute.STRING && !fixedWord(a.Value.AsString()) {
			bad = append(bad, fmt.Sprintf("%s: %s = %q", where, a.Key, a.Value.AsString()))
		}
	}
	return bad
}

// TestExportedAttributesNameNoDesign feeds the exporter design text everywhere the engine could put
// it, a URI, a net name as a cache layer, a stage, a step, a rule, a query, an error and a
// procedure, and walks every exported metric point, span and event (agni issue 2145). Each key must
// be one of AttributeKeys, and each string value and span name a word from the fixed lists.
func TestExportedAttributesNameNoDesign(t *testing.T) {
	rm, spans := exported(t)
	var bad []string
	points := 0
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			var sets []attribute.Set
			switch d := m.Data.(type) {
			case metricdata.Gauge[int64]:
				for _, p := range d.DataPoints {
					sets = append(sets, p.Attributes)
				}
			case metricdata.Sum[int64]:
				for _, p := range d.DataPoints {
					sets = append(sets, p.Attributes)
				}
			case metricdata.Sum[float64]:
				for _, p := range d.DataPoints {
					sets = append(sets, p.Attributes)
				}
			default:
				t.Errorf("metric %s has data of type %T, which the walk does not read", m.Name, m.Data)
			}
			for _, s := range sets {
				points++
				bad = append(bad, nameFree(m.Name, nil, s.ToSlice())...)
			}
		}
	}
	events := 0
	for _, s := range spans {
		bad = append(bad, nameFree("span", []string{s.Name()}, s.Attributes())...)
		if d := s.Status().Description; d != "" {
			bad = append(bad, fmt.Sprintf("span %s: status %q", s.Name(), d))
		}
		for _, ev := range s.Events() {
			events++
			bad = append(bad, nameFree("event", []string{ev.Name}, ev.Attributes)...)
		}
	}
	if points < 20 || len(spans) < 5 || events != 2 {
		t.Fatalf("walked %d metric points, %d spans and %d events; want at least 20, 5 and 2", points, len(spans), events)
	}
	for _, b := range bad {
		t.Error(b)
	}
}

// TestTheNameFreeWalkFindsDesignText is the walk's control: the same check, on a span attribute that
// carries a design's URI under a key of its own, finds both.
func TestTheNameFreeWalkFindsDesignText(t *testing.T) {
	bad := nameFree("span", []string{secret}, []attribute.KeyValue{
		attribute.String("agni.uri", "file:///boards/"+secret+".kicad_pcb"),
		keyCacheKind.String(secret),
	})
	if len(bad) != 4 {
		t.Errorf("the walk found %d problems, want 4 (the name, the key, its value, the kind): %q", len(bad), bad)
	}
}

// TestMetricsCarryTheLinesNumbers holds a gauge to the last interval's value, a counter to the sum of
// every interval's, and a design's step counter to its steps' sum, with the design's number intact.
func TestMetricsCarryTheLinesNumbers(t *testing.T) {
	rm, _ := exported(t)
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
	_, spans := exported(t)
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
