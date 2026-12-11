//go:build !js && !wasip1

package otelexport

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// TapPath is where a Tap's Handler is served.
const TapPath = "/otel/tap"

// TapContentType names the stream a Tap sends: frames of a kind byte, a four-byte big-endian length
// and that many bytes.
const TapContentType = "application/x-agni-otlp-frames"

// The frame kinds. A metrics or traces frame's bytes are the body an OTLP/HTTP exporter posts to
// /v1/metrics or /v1/traces. A keepalive frame is empty, and keeps a proxy or a port-forward from
// closing an idle stream.
const (
	FrameMetrics   byte = 'm'
	FrameTraces    byte = 't'
	FrameKeepalive byte = 'k'
)

// tapQueue is how many frames a client may fall behind by before frames to it are dropped.
const tapQueue = 64

// keepaliveEvery is how often a quiet stream gets a keepalive frame.
var keepaliveEvery = 15 * time.Second

// Tap streams a server's metric exports and span batches to every client connected to its Handler
// (agni issue 2352). With no client connected, the span processor it adds drops each span unbatched,
// and the metric exporter skips each export, so a server pays for a tap only while one is in use. A
// client that reads too slowly loses frames, counted in Dropped, rather than growing a buffer.
type Tap struct {
	mu      sync.Mutex
	clients map[chan frame]bool
	dropped atomic.Int64
	// posts counts the bodies the exporters encoded, for a test.
	posts atomic.Int64
}

type frame struct {
	kind byte
	body []byte
}

// NewTap returns a Tap with no client connected.
func NewTap() *Tap { return &Tap{clients: map[chan frame]bool{}} }

// Connected reports whether a client is reading the tap.
func (t *Tap) Connected() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.clients) > 0
}

// Dropped counts the frames dropped because a client fell tapQueue frames behind.
func (t *Tap) Dropped() int64 { return t.dropped.Load() }

func (t *Tap) send(kind byte, body []byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for c := range t.clients {
		select {
		case c <- frame{kind, body}:
		default:
			t.dropped.Add(1)
		}
	}
}

// Handler streams frames to a client until it disconnects or ctx ends.
func (t *Tap) Handler(ctx context.Context) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "GET the tap", http.StatusMethodNotAllowed)
			return
		}
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "this server cannot stream", http.StatusInternalServerError)
			return
		}
		c := make(chan frame, tapQueue)
		t.mu.Lock()
		t.clients[c] = true
		t.mu.Unlock()
		defer func() {
			t.mu.Lock()
			delete(t.clients, c)
			t.mu.Unlock()
		}()
		w.Header().Set("Content-Type", TapContentType)
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		flusher.Flush()
		tick := time.NewTicker(keepaliveEvery)
		defer tick.Stop()
		for {
			var f frame
			select {
			case <-r.Context().Done():
				return
			case <-ctx.Done():
				return
			case f = <-c:
			case <-tick.C:
				f = frame{kind: FrameKeepalive}
			}
			if err := WriteFrame(w, f.kind, f.body); err != nil {
				return
			}
			flusher.Flush()
		}
	})
}

// WriteFrame writes one frame of the tap's stream. A body over maxFrame is refused, as ReadFrame
// would refuse it.
func WriteFrame(w io.Writer, kind byte, body []byte) error {
	if len(body) > maxFrame {
		return fmt.Errorf("a tap frame of %d bytes, over the %d the stream allows", len(body), maxFrame)
	}
	var head [5]byte
	head[0] = kind
	binary.BigEndian.PutUint32(head[1:], uint32(len(body))) // #nosec G115 -- len(body) is at most maxFrame, checked above
	if _, err := w.Write(head[:]); err != nil {
		return err
	}
	_, err := w.Write(body)
	return err
}

// maxFrame bounds one frame's body, so a broken stream cannot ask ReadFrame for gigabytes.
const maxFrame = 64 << 20

// ReadFrame reads one frame of the tap's stream.
func ReadFrame(r *bufio.Reader) (kind byte, body []byte, err error) {
	var head [5]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return 0, nil, err
	}
	n := binary.BigEndian.Uint32(head[1:])
	if n > maxFrame {
		return 0, nil, fmt.Errorf("a tap frame of %d bytes, over the %d the stream allows", n, maxFrame)
	}
	body = make([]byte, n)
	if _, err := io.ReadFull(r, body); err != nil {
		return 0, nil, err
	}
	return head[0], body, nil
}

// RoundTrip takes an OTLP/HTTP exporter's post and sends its body to the connected clients, so the
// tap's frames are the bodies an exporter would send a collector, encoded by the OpenTelemetry
// exporters themselves.
func (t *Tap) RoundTrip(req *http.Request) (*http.Response, error) {
	t.posts.Add(1)
	body, err := io.ReadAll(req.Body)
	_ = req.Body.Close()
	if err != nil {
		return nil, err
	}
	switch {
	case strings.HasSuffix(req.URL.Path, "/v1/metrics"):
		t.send(FrameMetrics, body)
	case strings.HasSuffix(req.URL.Path, "/v1/traces"):
		t.send(FrameTraces, body)
	default:
		return nil, fmt.Errorf("otelexport: the tap takes /v1/metrics and /v1/traces, not %s", req.URL.Path)
	}
	return &http.Response{
		StatusCode: http.StatusOK, Status: "200 OK", Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1,
		Header:  http.Header{"Content-Type": {"application/x-protobuf"}},
		Body:    io.NopCloser(bytes.NewReader(nil)),
		Request: req,
	}, nil
}

// outlets builds the tap's metric reader and span processor. The exporters post to a host that
// names no network, and the tap answers them in process.
func (t *Tap) outlets(ctx context.Context, interval time.Duration) (sdkmetric.Reader, sdktrace.SpanProcessor, error) {
	client := &http.Client{Transport: t}
	mexp, err := otlpmetrichttp.New(ctx, otlpmetrichttp.WithEndpoint("tap.invalid"), otlpmetrichttp.WithInsecure(),
		otlpmetrichttp.WithHTTPClient(client), otlpmetrichttp.WithCompression(otlpmetrichttp.NoCompression))
	if err != nil {
		return nil, nil, err
	}
	texp, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpoint("tap.invalid"), otlptracehttp.WithInsecure(),
		otlptracehttp.WithHTTPClient(client), otlptracehttp.WithCompression(otlptracehttp.NoCompression))
	if err != nil {
		return nil, nil, errors.Join(err, mexp.Shutdown(ctx))
	}
	var opts []sdkmetric.PeriodicReaderOption
	if interval > 0 {
		opts = append(opts, sdkmetric.WithInterval(interval))
	}
	return sdkmetric.NewPeriodicReader(tapMetrics{mexp, t}, opts...), tapSpans{sdktrace.NewBatchSpanProcessor(texp), t}, nil
}

// tapMetrics skips an export while no client reads the tap.
type tapMetrics struct {
	sdkmetric.Exporter
	tap *Tap
}

func (m tapMetrics) Export(ctx context.Context, rm *metricdata.ResourceMetrics) error {
	if !m.tap.Connected() {
		return nil
	}
	return m.Exporter.Export(ctx, rm)
}

// tapSpans drops an ended span, unbatched, while no client reads the tap.
type tapSpans struct {
	sdktrace.SpanProcessor
	tap *Tap
}

func (p tapSpans) OnEnd(s sdktrace.ReadOnlySpan) {
	if p.tap.Connected() {
		p.SpanProcessor.OnEnd(s)
	}
}

// Relay reads a server's tap at server, and posts each metrics or traces frame to the OTLP/HTTP
// collector at to, as /v1/metrics or /v1/traces under it (agni issue 2352). It reconnects when the
// stream ends, waiting longer after each failure up to half a minute, until ctx ends. connected hears
// each connection as it opens, and posted each frame a collector took, when they are set.
func Relay(ctx context.Context, server, to string, client *http.Client, connected func(), posted func(kind byte)) error {
	if client == nil {
		client = http.DefaultClient
	}
	tapURL := strings.TrimRight(server, "/") + TapPath
	collector := strings.TrimRight(to, "/")
	wait := time.Second
	for {
		err := relayOnce(ctx, client, tapURL, collector, func() {
			wait = time.Second
			if connected != nil {
				connected()
			}
		}, posted)
		if ctx.Err() != nil {
			return nil
		}
		if err != nil && errors.Is(err, errNotATap) {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(wait):
		}
		wait = min(2*wait, 30*time.Second)
	}
}

// errNotATap is a server that answers the tap's path with something other than a tap's stream, which
// retrying will not change.
var errNotATap = errors.New("not an agni tap")

func relayOnce(ctx context.Context, client *http.Client, tapURL, collector string, connected func(), posted func(byte)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tapURL, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != TapContentType {
		return fmt.Errorf("%s answered %s, %q: %w", tapURL, resp.Status, resp.Header.Get("Content-Type"), errNotATap)
	}
	connected()
	r := bufio.NewReader(resp.Body)
	for {
		kind, body, err := ReadFrame(r)
		if err != nil {
			return err
		}
		var path string
		switch kind {
		case FrameMetrics:
			path = "/v1/metrics"
		case FrameTraces:
			path = "/v1/traces"
		default:
			continue
		}
		post, err := http.NewRequestWithContext(ctx, http.MethodPost, collector+path, bytes.NewReader(body))
		if err != nil {
			return err
		}
		post.Header.Set("Content-Type", "application/x-protobuf")
		presp, err := client.Do(post)
		if err != nil {
			// A collector that is down loses this frame, and the stream goes on.
			continue
		}
		_, _ = io.Copy(io.Discard, presp.Body)
		presp.Body.Close()
		if presp.StatusCode/100 == 2 && posted != nil {
			posted(kind)
		}
	}
}
