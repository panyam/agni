package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	colmetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	coltrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
)

// otlpReceiver is a collector's OTLP/HTTP receiver, keeping what it is sent.
type otlpReceiver struct {
	mu      sync.Mutex
	metrics []*colmetrics.ExportMetricsServiceRequest
	traces  []*coltrace.ExportTraceServiceRequest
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
	}
	w.Header().Set("Content-Type", "application/x-protobuf")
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
	srv, err := startServing(m, viewerOpts{otel: true, diagnostics: &diagnosticsConfig{every: time.Hour, keys: service.NewDesignKeys([]byte("k"))}})
	if err != nil {
		t.Fatal(err)
	}
	v := &profileViewer{srv: srv, def: &webapi.Snapshot{Uri: src.NetlistURI}, id: "otel-a"}
	v.walk(context.Background(), func(s feedback.ViewerStep, _ stepCost, err error) {
		if err != nil && err != errStepSkipped {
			t.Errorf("step %q: %v", s, err)
		}
	})
	srv.stop()

	recv.mu.Lock()
	defer recv.mu.Unlock()
	names := map[string]bool{}
	var all strings.Builder
	for _, req := range recv.metrics {
		all.WriteString(prototext.Format(req))
		for _, rm := range req.GetResourceMetrics() {
			for _, sm := range rm.GetScopeMetrics() {
				for _, m := range sm.GetMetrics() {
					names[m.GetName()] = true
				}
			}
		}
	}
	spans := map[string]int{}
	for _, req := range recv.traces {
		all.WriteString(prototext.Format(req))
		for _, rs := range req.GetResourceSpans() {
			for _, ss := range rs.GetScopeSpans() {
				for _, s := range ss.GetSpans() {
					spans[s.GetName()]++
				}
			}
		}
	}
	for _, want := range []string{"agni.server.requests", "agni.server.heap.live", "agni.design.requests", "agni.design.held"} {
		if !names[want] {
			t.Errorf("the collector got no %s; it got %v", want, names)
		}
	}
	if spans["/agni.v1.webapi.SnapshotService/Ingest"] == 0 {
		t.Errorf("the collector got no Ingest span; it got %v", spans)
	}
	for _, leak := range []string{"gateway", "tutorial-project", "mount://", ".kicad"} {
		if strings.Contains(all.String(), leak) {
			t.Errorf("what the collector got names %q", leak)
		}
	}
}
