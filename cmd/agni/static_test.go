package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// staticDir holds agni.wasm with a .br and a .gz copy beside it, each with its own bytes, so a test
// can tell which one a request was sent.
func staticDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	built := time.Now().Truncate(time.Second)
	for name, body := range map[string]string{"agni.wasm": "plain", "agni.wasm.br": "brotli", "agni.wasm.gz": "gzip", "app.js": "script"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		// precompress writes each copy after its file, so none is older than the file it copies.
		if err := os.Chtimes(filepath.Join(dir, name), built, built); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func get(t *testing.T, h http.Handler, path string, header map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, path, nil)
	for k, v := range header {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// A browser that accepts brotli gets agni.wasm's brotli copy, typed as wasm so instantiateStreaming
// takes it, marked to revalidate, and keyed by an ETag (agni issue 2040).
func TestStaticSendsTheCopyTheBrowserAccepts(t *testing.T) {
	h := staticHandler(staticDir(t))
	for _, tc := range []struct{ accept, body, encoding string }{
		{"gzip, deflate, br, zstd", "brotli", "br"},
		{"gzip", "gzip", "gzip"},
		{"br;q=0, gzip", "gzip", "gzip"},
		{"", "plain", ""},
		{"identity", "plain", ""},
	} {
		w := get(t, h, "/agni.wasm", map[string]string{"Accept-Encoding": tc.accept})
		if w.Code != http.StatusOK || w.Body.String() != tc.body || w.Header().Get("Content-Encoding") != tc.encoding {
			t.Errorf("Accept-Encoding %q: %d %q encoded %q, want 200 %q encoded %q", tc.accept, w.Code, w.Body.String(), w.Header().Get("Content-Encoding"), tc.body, tc.encoding)
		}
		if ct := w.Header().Get("Content-Type"); ct != "application/wasm" {
			t.Errorf("Accept-Encoding %q: Content-Type %q, want application/wasm", tc.accept, ct)
		}
		if w.Header().Get("Cache-Control") != "no-cache" || w.Header().Get("Vary") != "Accept-Encoding" || w.Header().Get("ETag") == "" {
			t.Errorf("Accept-Encoding %q: headers %v, want no-cache, Vary: Accept-Encoding and an ETag", tc.accept, w.Header())
		}
	}
	if a, b := get(t, h, "/agni.wasm", map[string]string{"Accept-Encoding": "br"}).Header().Get("ETag"), get(t, h, "/agni.wasm", nil).Header().Get("ETag"); a == b {
		t.Errorf("the brotli copy and the plain file share ETag %s", a)
	}
}

// A reload names the ETag it holds and gets a 304 with no body.
func TestStaticAnswersARevalidationWithNotModified(t *testing.T) {
	h := staticHandler(staticDir(t))
	tag := get(t, h, "/agni.wasm", map[string]string{"Accept-Encoding": "br"}).Header().Get("ETag")
	w := get(t, h, "/agni.wasm", map[string]string{"Accept-Encoding": "br", "If-None-Match": tag})
	if w.Code != http.StatusNotModified || w.Body.Len() != 0 {
		t.Errorf("a revalidation with %s answered %d with %d bytes, want 304 and none", tag, w.Code, w.Body.Len())
	}
}

// A copy older than its file was left by an earlier build, so the file goes out plain.
func TestStaticNeverSendsAStaleCopy(t *testing.T) {
	dir := staticDir(t)
	old := time.Now().Add(-time.Hour)
	for _, name := range []string{"agni.wasm.br", "agni.wasm.gz"} {
		if err := os.Chtimes(filepath.Join(dir, name), old, old); err != nil {
			t.Fatal(err)
		}
	}
	w := get(t, staticHandler(dir), "/agni.wasm", map[string]string{"Accept-Encoding": "br, gzip"})
	if w.Body.String() != "plain" || w.Header().Get("Content-Encoding") != "" {
		t.Errorf("sent %q encoded %q, want the plain file", w.Body.String(), w.Header().Get("Content-Encoding"))
	}
}

// A file with no copy beside it goes out plain, and a missing one is a 404 as before.
func TestStaticServesAFileWithNoCopyAndRefusesAMissingOne(t *testing.T) {
	h := staticHandler(staticDir(t))
	if w := get(t, h, "/app.js", map[string]string{"Accept-Encoding": "br"}); w.Body.String() != "script" || w.Header().Get("Content-Encoding") != "" {
		t.Errorf("app.js: %q encoded %q, want it plain", w.Body.String(), w.Header().Get("Content-Encoding"))
	}
	if w := get(t, h, "/nope.js", nil); w.Code != http.StatusNotFound {
		t.Errorf("a missing file answered %d, want 404", w.Code)
	}
}

// A browser on this machine gets the plain file, since decoding a copy takes longer than a loopback
// socket takes to carry the whole file. One behind a proxy on this machine came from further away.
func TestStaticSendsThePlainFileOverLoopback(t *testing.T) {
	h := staticHandler(staticDir(t))
	for _, tc := range []struct {
		remote, forwarded, body string
	}{
		{"127.0.0.1:50000", "", "plain"},
		{"[::1]:50000", "", "plain"},
		{"127.0.0.1:50000", "203.0.113.9", "brotli"},
		{"198.51.100.7:50000", "", "brotli"},
	} {
		r := httptest.NewRequest(http.MethodGet, "/agni.wasm", nil)
		r.RemoteAddr = tc.remote
		r.Header.Set("Accept-Encoding", "br, gzip")
		if tc.forwarded != "" {
			r.Header.Set("X-Forwarded-For", tc.forwarded)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Body.String() != tc.body {
			t.Errorf("from %s forwarded %q: sent %q, want %q", tc.remote, tc.forwarded, w.Body.String(), tc.body)
		}
	}
}
