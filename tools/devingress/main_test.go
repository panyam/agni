package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/panyam/agni/internal/server"
)

func TestEveryWriteAndHookGoesToIngest(t *testing.T) {
	paths := append(append([]string{}, server.WriteProcedures...), server.HookPaths...)
	if len(paths) < 10 {
		t.Fatalf("only %d ingest paths; the lists look empty", len(paths))
	}
	for _, p := range paths {
		if got := route(p); got != toIngest {
			t.Errorf("%s goes to %s, want ingest", p, got)
		}
	}
}

func TestReadsAndPagesGoToServe(t *testing.T) {
	for _, p := range []string{"/", "/designs/", "/agni.v1.webapi.DesignService/GetDesign", "/static/app.js", "/hooks/githubx"} {
		if got := route(p); got != toServe {
			t.Errorf("%s goes to %s, want serve", p, got)
		}
	}
}

func backend(t *testing.T, name string) *url.URL {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, name+" "+r.URL.Path)
	}))
	t.Cleanup(s.Close)
	u, _ := url.Parse(s.URL)
	return u
}

func get(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader("{}")))
	return w
}

func TestTheHandlerProxiesEachRouteAndSaysWhere(t *testing.T) {
	h := newHandler(backend(t, "serve"), backend(t, "ingest"))
	create := server.WriteProcedures[0]
	for _, c := range []struct{ method, path, want, route string }{
		{"POST", create, "ingest " + create, "ingest"},
		{"POST", "/hooks/github", "ingest /hooks/github", "ingest"},
		{"GET", "/designs/", "serve /designs/", "serve"},
	} {
		w := get(t, h, c.method, c.path)
		if w.Body.String() != c.want || w.Header().Get(routeHeader) != c.route {
			t.Errorf("%s %s: got %q via %q, want %q via %q", c.method, c.path, w.Body.String(), w.Header().Get(routeHeader), c.want, c.route)
		}
	}
}

func TestADownBackendAnswers502NamingIt(t *testing.T) {
	down := httptest.NewServer(http.NotFoundHandler())
	u, _ := url.Parse(down.URL)
	down.Close()
	w := get(t, newHandler(u, backend(t, "ingest")), "GET", "/")
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "serve at "+u.Host) {
		t.Fatalf("got %d %q", w.Code, w.Body.String())
	}
}
