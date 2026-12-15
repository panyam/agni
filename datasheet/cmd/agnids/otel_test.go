package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// A span leaves the cluster, so it names the route or the RPC and never the datasheet, part number or
// file a request was about (agni issue 2515).
func TestASpanNamesTheRouteNotTheDatasheet(t *testing.T) {
	const sha = "9f2c4e6a8b0d1f3e5a7c9b1d3f5e7a9c1b3d5f7e9a1c3b5d7f9e1a3c5b7d9f1e"
	const mpn = "TPS62130RGTR"
	rec := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec))
	h := traced(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/boom") {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}), tp.Tracer("test"))
	cases := []struct{ path, route string }{
		{"/datasheets/api/agni.v1.dsapi.DatasheetService/GetDocument", "agni.v1.dsapi.DatasheetService/GetDocument"},
		{"/agni.v1.param.PartSpecService/BatchGet", "agni.v1.param.PartSpecService/BatchGet"},
		{"/datasheets/api/agni.v1.dsapi.DatasheetService/" + mpn + "/x", "rpc"},
		{"/datasheets/" + sha, "page"},
		{"/datasheets/" + sha + "/pdf", "datasheet-pdf"},
		{"/datasheets/parts/" + sha, "part"},
		{"/datasheets/resolve/" + mpn + "/VIN_MAX", "resolve"},
		{"/datasheets/raw/docs/" + mpn + ".pdf", "raw"},
		{"/datasheets/files/docs/" + mpn + ".pdf", "file"},
		{"/datasheets/static/datasheets.js", "static"},
		{"/datasheets/", "landing"},
		{"/healthz", "healthz"},
		{"/datasheets/" + sha + "/boom", "page"},
	}
	for _, c := range cases {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, c.path, nil))
	}
	spans := rec.Ended()
	if len(spans) != len(cases) {
		t.Fatalf("%d spans for %d requests", len(spans), len(cases))
	}
	for i, s := range spans {
		if s.Name() != cases[i].route {
			t.Errorf("%s: span %q, want %q", cases[i].path, s.Name(), cases[i].route)
		}
		text := s.Name()
		for _, a := range s.Attributes() {
			text += " " + string(a.Key) + "=" + a.Value.String()
		}
		if strings.Contains(text, sha) || strings.Contains(text, mpn) {
			t.Errorf("%s: span names the datasheet or part: %s", cases[i].path, text)
		}
	}
	if last := spans[len(spans)-1]; last.Status().Code.String() != "Error" {
		t.Errorf("a 500 left the span's status %v, want Error", last.Status().Code)
	}
	if first := spans[0]; first.Status().Code.String() == "Error" {
		t.Errorf("a 200 set the span's status to Error")
	}
}

// Without --otel, the handler is the one passed in, so a server that didn't ask for spans pays nothing.
func TestNoOTelLeavesTheHandlerAlone(t *testing.T) {
	var called bool
	h := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })
	got, stop, err := startOTel(t.Context(), "agnids-test", false, h, nil)
	if err != nil {
		t.Fatal(err)
	}
	stop()
	got.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if !called {
		t.Error("the handler was not called")
	}
}
