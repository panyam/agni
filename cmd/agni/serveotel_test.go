package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"

	colmetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	coltrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/telemetry"
)

// otlpReceiver is a collector's OTLP/HTTP receiver, keeping what it is sent.
type otlpReceiver struct {
	mu      sync.Mutex
	metrics []*colmetrics.ExportMetricsServiceRequest
	traces  []*coltrace.ExportTraceServiceRequest
	logs    []*collogs.ExportLogsServiceRequest
}

func (r *otlpReceiver) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	b, _ := io.ReadAll(req.Body)
	r.mu.Lock()
	defer r.mu.Unlock()
	switch req.URL.Path {
	case "/v1/metrics":
		m := &colmetrics.ExportMetricsServiceRequest{}
		if proto.Unmarshal(b, m) == nil {
			r.metrics = append(r.metrics, m)
		}
	case "/v1/traces":
		m := &coltrace.ExportTraceServiceRequest{}
		if proto.Unmarshal(b, m) == nil {
			r.traces = append(r.traces, m)
		}
	case "/v1/logs":
		m := &collogs.ExportLogsServiceRequest{}
		if proto.Unmarshal(b, m) == nil {
			r.logs = append(r.logs, m)
		}
	}
	w.Header().Set("Content-Type", "application/x-protobuf")
}

// seen is what r was sent: each metric's name, each span's name and count, and every body as text.
func (r *otlpReceiver) seen() (names map[string]bool, spans map[string]int, all string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	names, spans = map[string]bool{}, map[string]int{}
	var b strings.Builder
	for _, req := range r.metrics {
		b.WriteString(prototext.Format(req))
		for _, rm := range req.GetResourceMetrics() {
			for _, sm := range rm.GetScopeMetrics() {
				for _, m := range sm.GetMetrics() {
					names[m.GetName()] = true
				}
			}
		}
	}
	for _, req := range r.logs {
		b.WriteString(prototext.Format(req))
		for _, rl := range req.GetResourceLogs() {
			for _, sl := range rl.GetScopeLogs() {
				for _, lr := range sl.GetLogRecords() {
					names["log: "+lr.GetBody().GetStringValue()] = true
				}
			}
		}
	}
	for _, req := range r.traces {
		b.WriteString(prototext.Format(req))
		for _, rs := range req.GetResourceSpans() {
			for _, ss := range rs.GetScopeSpans() {
				for _, sp := range ss.GetSpans() {
					spans[sp.GetName()]++
				}
			}
		}
	}
	return names, spans, b.String()
}

// TestServeOTelExportsAViewersRequests serves the tutorial gateway with --otel and no --diagnostics
// file, pointed at a fake collector by the standard variable, and walks one viewer (agni issue 2145).
// The collector receives the interval's metrics and a span per request named for its procedure, and
// nothing it receives names the design or its files.
func TestServeOTelExportsAViewersRequests(t *testing.T) {
	recv := &otlpReceiver{}
	collector := httptest.NewServer(recv)
	defer collector.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)

	m, src := gatewayMount(t)
	srv, err := startServing(m, viewerOpts{otel: true, slowRequest: time.Nanosecond, diagnostics: &diagnosticsConfig{every: time.Hour, keys: service.NewDesignKeys([]byte("k"))}})
	if err != nil {
		t.Fatal(err)
	}
	v := &profileViewer{srv: srv, def: &webapi.Snapshot{Uri: src}, id: "otel-a"}
	v.walk(context.Background(), func(s feedback.ViewerStep, _ stepCost, err error) {
		if err != nil && err != errStepSkipped {
			t.Errorf("step %q: %v", s, err)
		}
	})
	srv.stop()

	names, spans, all := recv.seen()
	for _, want := range []string{"agni.server.requests", "agni.server.heap.live", "agni.design.requests", "agni.design.held", "log: slow request",
		// A line of serve's own goes out as its format (agni issue 2362).
		"log: note: no query budget is enforced; queries costing more than %d work units are logged with a suggested cap. Pass --query-budget N to enforce one."} {
		if !names[want] {
			t.Errorf("the collector got no %s; it got %v", want, names)
		}
	}
	if spans["/agni.v1.webapi.SnapshotService/Ingest"] == 0 {
		t.Errorf("the collector got no Ingest span; it got %v", spans)
	}
	for _, leak := range []string{"gateway", "tutorial-project", "mount://", ".kicad"} {
		if strings.Contains(all, leak) {
			t.Errorf("what the collector got names %q", leak)
		}
	}
}

// TestATapRelaysAServersTelemetry serves the tutorial gateway with --telemetry and no --otel, relays
// its tap into a fake collector with agni telemetry tap's Relay, and walks one viewer (agni issue 2352).
// The collector gets the interval's metrics and the viewer's spans, as --otel would have sent them,
// and nothing that names the design.
func TestATapRelaysAServersTelemetry(t *testing.T) {
	recv := &otlpReceiver{}
	collector := httptest.NewServer(recv)
	defer collector.Close()

	m, src := gatewayMount(t)
	bound := make(chan string, 1)
	srv, err := startServing(m, viewerOpts{
		telemetry: "127.0.0.1:0", onTelemetry: func(a string) { bound <- a },
		diagnostics: &diagnosticsConfig{every: time.Second, keys: service.NewDesignKeys([]byte("k"))},
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	connected := make(chan struct{}, 1)
	relayed := make(chan error, 1)
	go func() {
		relayed <- telemetry.Relay(ctx, "http://"+<-bound, collector.URL, nil, func() { connected <- struct{}{} }, nil)
	}()
	select {
	case <-connected:
	case <-time.After(10 * time.Second):
		t.Fatal("the relay never connected to the tap")
	}
	v := &profileViewer{srv: srv, def: &webapi.Snapshot{Uri: src}, id: "tap-a"}
	v.walk(context.Background(), func(s feedback.ViewerStep, _ stepCost, err error) {
		if err != nil && err != errStepSkipped {
			t.Errorf("step %q: %v", s, err)
		}
	})
	// The metrics go every second while the tap is read, and the spans when their batch fills or
	// times out, so the test waits for both.
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		names, spans, _ := recv.seen()
		if names["agni.server.requests"] && spans["/agni.v1.webapi.SnapshotService/Ingest"] > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the collector got metrics %v and spans %v, want agni.server.requests and an Ingest span", names, spans)
		}
	}
	cancel()
	if err := <-relayed; err != nil {
		t.Errorf("the relay ended with %v", err)
	}
	srv.stop()
	_, _, all := recv.seen()
	for _, leak := range []string{"gateway", "tutorial-project", "mount://", ".kicad"} {
		if strings.Contains(all, leak) {
			t.Errorf("what the collector got names %q", leak)
		}
	}
}

// Every export names the role the server runs and its instance, so a dashboard splits ingest from
// serve and one pod from another with nothing in the pod's environment (agni issue 2377).
func TestServeOTelNamesItsRoleAndInstance(t *testing.T) {
	recv := &otlpReceiver{}
	collector := httptest.NewServer(recv)
	defer collector.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)
	t.Setenv("OTEL_RESOURCE_ATTRIBUTES", "")
	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	m, _ := gatewayMount(t)
	srv, err := startServing(m, viewerOpts{otel: true, diagnostics: &diagnosticsConfig{every: time.Hour, keys: service.NewDesignKeys([]byte("k"))}})
	if err != nil {
		t.Fatal(err)
	}
	srv.stop()
	recv.mu.Lock()
	defer recv.mu.Unlock()
	if len(recv.metrics) == 0 {
		t.Fatal("the collector got no metrics")
	}
	attrs := map[string]string{}
	for _, a := range recv.metrics[0].GetResourceMetrics()[0].GetResource().GetAttributes() {
		attrs[a.GetKey()] = a.GetValue().GetStringValue()
	}
	if attrs["agni.role"] != "both" || attrs["service.instance.id"] != host {
		t.Errorf("the resource is %v; want agni.role both and service.instance.id %q", attrs, host)
	}
}
