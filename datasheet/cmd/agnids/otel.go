package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/panyam/goapplib/telemetry"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/panyam/agni/internal/version"
)

// otelFlagHelp is --otel's help, shared by agnids serve and agnids params serve.
const otelFlagHelp = "export each request as an OpenTelemetry span over OTLP/HTTP to where the standard OTEL_EXPORTER_OTLP_ENDPOINT variable says, localhost:4318 by default, as agni serve --otel does (agni issue 2515). OTEL_TRACES_SAMPLER and the other standard variables apply. A span names the route or the RPC, never a datasheet, a part number or a file"

// startOTel starts exporting spans for app when on, and returns h wrapped so each request is one
// span. stop flushes what is pending and is safe to call when on is false. A process that fails to
// start its exporters refuses to start, as agni serve does, rather than run without the spans it was
// asked for.
func startOTel(ctx context.Context, app string, on bool, h http.Handler, notes io.Writer) (http.Handler, func(), error) {
	if !on {
		return h, func() {}, nil
	}
	p, err := telemetry.Start(ctx, app, version.Version(), telemetry.Outlets{Push: true})
	if err != nil {
		return nil, nil, fmt.Errorf("--otel: %w", err)
	}
	stop := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := p.Shutdown(ctx); err != nil && !errors.Is(err, context.Canceled) {
			fmt.Fprintf(notes, "--otel: %v\n", err)
		}
	}
	return traced(h, p.Tracer.Tracer(app)), stop, nil
}

// The attribute keys a request's span carries. Each value is a method, a status, or a word from
// spanRoute, so no span names a datasheet.
const (
	keyMethod = attribute.Key("http.request.method")
	keyStatus = attribute.Key("http.response.status_code")
	keyRoute  = attribute.Key("http.route")
)

// traced wraps h so each request is one span named by spanRoute.
func traced(h http.Handler, tracer trace.Tracer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route := spanRoute(r.URL.Path)
		ctx, span := tracer.Start(r.Context(), route, trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(keyMethod.String(r.Method), keyRoute.String(route)))
		defer span.End()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		h.ServeHTTP(sw, r.WithContext(ctx))
		span.SetAttributes(keyStatus.Int(sw.status))
		if sw.status >= 500 {
			span.SetStatus(codes.Error, http.StatusText(sw.status))
		}
	})
}

// spanRoute names a request by what it asks for and never by which: the Connect procedure for an RPC,
// such as agni.v1.dsapi.DatasheetService/GetDocument, and otherwise one word per kind of page or file.
// A datasheet's id, a part number or a mounted path stays out, since a span leaves the cluster.
func spanRoute(path string) string {
	if i := strings.Index(path, "/agni.v1."); i >= 0 {
		proc := path[i+1:]
		if svc, method, ok := strings.Cut(proc, "/"); ok && method != "" && !strings.Contains(method, "/") && validIdent(svc) && validIdent(method) {
			return proc
		}
		return "rpc"
	}
	p := strings.TrimPrefix(path, "/datasheets")
	switch {
	case p == "" || p == "/":
		return "landing"
	case p == "/healthz" || path == "/healthz":
		return "healthz"
	case strings.HasPrefix(p, "/static/") || strings.HasPrefix(path, "/static/"):
		return "static"
	case strings.HasPrefix(p, "/parts/"):
		return "part"
	case strings.HasPrefix(p, "/raw/"):
		return "raw"
	case strings.HasPrefix(p, "/files/"):
		return "file"
	case strings.HasPrefix(p, "/resolve/"):
		return "resolve"
	case strings.HasSuffix(p, "/pdf"):
		return "datasheet-pdf"
	case strings.HasPrefix(path, "/datasheets/"):
		return "page"
	}
	return "other"
}

// validIdent reports whether s is a dotted name of letters, digits and underscores, as a Connect
// service or method is, so an RPC path carrying anything else is not taken as a name.
func validIdent(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if !(c == '.' || c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
			return false
		}
	}
	return true
}

// statusWriter records the status a handler writes.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// Flush passes through, so a streamed answer still streams.
func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap lets http.ResponseController reach the writer underneath.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
