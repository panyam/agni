//go:build !js && !wasip1

package otelexport

import (
	"bufio"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	colmetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	coltrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/proto"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"github.com/panyam/agni/core/timing"
	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// tapped is an Exporter whose only outlet is tap, with its providers, so a test can flush them.
func tapped(t *testing.T, tap *Tap) (*Exporter, *sdkmetric.MeterProvider, *sdktrace.TracerProvider) {
	t.Helper()
	reader, spans, err := tap.outlets(context.Background(), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans))
	t.Cleanup(func() { _ = tp.Shutdown(context.Background()); _ = mp.Shutdown(context.Background()) })
	e, err := New(mp, tp)
	if err != nil {
		t.Fatal(err)
	}
	return e, mp, tp
}

// feed gives e one interval and one request, and flushes both providers.
func feed(t *testing.T, e *Exporter, mp *sdkmetric.MeterProvider, tp *sdktrace.TracerProvider) {
	t.Helper()
	e.Observe(feedback.IntervalLine{Live: 100, Requests: 3}, nil)
	e.OnRequest(webapiconnect.CheckServiceCheckDesignProcedure, time.Now(), timing.Snapshot{Total: time.Millisecond}, nil)
	if err := tp.ForceFlush(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := mp.ForceFlush(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// openTap opens the tap's stream from a client, and waits until the tap counts it.
func openTap(t *testing.T, tap *Tap) *bufio.Reader {
	t.Helper()
	srv := httptest.NewServer(tap.Handler(context.Background()))
	t.Cleanup(srv.Close)
	resp, err := http.Get(srv.URL + TapPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != TapContentType {
		t.Fatalf("the tap answered %s, %q", resp.Status, resp.Header.Get("Content-Type"))
	}
	for deadline := time.Now().Add(5 * time.Second); !tap.Connected(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the tap never counted the client")
		}
	}
	return bufio.NewReader(resp.Body)
}

// TestATappedServerStreamsItsMetricsAndSpans connects a client to the tap and wants a metrics frame
// that decodes as the OTLP body a collector would get, with agni's metrics in it, and a traces frame
// with the request's span (agni issue 2352).
func TestATappedServerStreamsItsMetricsAndSpans(t *testing.T) {
	tap := NewTap()
	e, mp, tp := tapped(t, tap)
	r := openTap(t, tap)
	feed(t, e, mp, tp)

	var metric, span string
	for metric == "" || span == "" {
		kind, body, err := ReadFrame(r)
		if err != nil {
			t.Fatalf("reading the tap: %v", err)
		}
		switch kind {
		case FrameMetrics:
			m := &colmetrics.ExportMetricsServiceRequest{}
			if err := proto.Unmarshal(body, m); err != nil {
				t.Fatal(err)
			}
			for _, rm := range m.GetResourceMetrics() {
				for _, sm := range rm.GetScopeMetrics() {
					for _, x := range sm.GetMetrics() {
						if x.GetName() == "agni.server.requests" {
							metric = x.GetName()
						}
					}
				}
			}
		case FrameTraces:
			m := &coltrace.ExportTraceServiceRequest{}
			if err := proto.Unmarshal(body, m); err != nil {
				t.Fatal(err)
			}
			for _, rs := range m.GetResourceSpans() {
				for _, ss := range rs.GetScopeSpans() {
					for _, s := range ss.GetSpans() {
						span = s.GetName()
					}
				}
			}
		}
	}
	if span != webapiconnect.CheckServiceCheckDesignProcedure {
		t.Errorf("the span is %q, want CheckDesign", span)
	}
}

// TestAnUntappedServerEncodesNothing holds a tap with no client to encoding no metric export and no
// span batch, so a server with --telemetry pays nothing until someone taps it. The control connects a
// client and wants the bodies encoded.
func TestAnUntappedServerEncodesNothing(t *testing.T) {
	tap := NewTap()
	e, mp, tp := tapped(t, tap)
	feed(t, e, mp, tp)
	if n := tap.posts.Load(); n != 0 {
		t.Fatalf("with no client the tap's exporters posted %d bodies, want 0", n)
	}
	openTap(t, tap)
	feed(t, e, mp, tp)
	if n := tap.posts.Load(); n < 2 {
		t.Errorf("control: with a client the exporters posted %d bodies, want a metrics one and a traces one", n)
	}
}

// TestASlowClientLosesFrames holds a client that reads nothing to tapQueue frames, the rest counted
// as dropped, so the server's memory does not grow with a stalled stream.
func TestASlowClientLosesFrames(t *testing.T) {
	tap := NewTap()
	c := make(chan frame, tapQueue)
	tap.clients[c] = true
	for range tapQueue + 6 {
		tap.send(FrameMetrics, []byte("x"))
	}
	if len(c) != tapQueue || tap.Dropped() != 6 {
		t.Errorf("queued %d and dropped %d, want %d and 6", len(c), tap.Dropped(), tapQueue)
	}
}

// TestAQuietTapSendsKeepalives holds a stream with nothing to send to an empty keepalive frame, so a
// port-forward does not close it as idle.
func TestAQuietTapSendsKeepalives(t *testing.T) {
	was := keepaliveEvery
	keepaliveEvery = 10 * time.Millisecond
	defer func() { keepaliveEvery = was }()
	r := openTap(t, NewTap())
	kind, body, err := ReadFrame(r)
	if err != nil || kind != FrameKeepalive || len(body) != 0 {
		t.Errorf("first frame %q of %d bytes (%v), want an empty keepalive", kind, len(body), err)
	}
}

// TestFramesRoundTrip holds ReadFrame to what WriteFrame wrote, and to refusing a frame over the
// limit.
func TestFramesRoundTrip(t *testing.T) {
	var b bytes.Buffer
	if err := WriteFrame(&b, FrameTraces, []byte("abc")); err != nil {
		t.Fatal(err)
	}
	kind, body, err := ReadFrame(bufio.NewReader(&b))
	if err != nil || kind != FrameTraces || string(body) != "abc" {
		t.Errorf("read %q %q %v, want t abc", kind, body, err)
	}
	if err := WriteFrame(&b, FrameMetrics, make([]byte, maxFrame+1)); err == nil {
		t.Error("a frame over the limit was written")
	}
	b.Reset()
	b.Write([]byte{FrameMetrics, 0xff, 0xff, 0xff, 0xff})
	if _, _, err := ReadFrame(bufio.NewReader(&b)); err == nil {
		t.Error("a 4 GiB frame read without an error")
	}
}
