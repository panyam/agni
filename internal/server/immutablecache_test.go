package server

import (
	"bytes"
	"compress/gzip"
	"context"
	"math/rand"
	"runtime"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/andybalholm/brotli"
	"github.com/panyam/goapplib/compress"
	"github.com/panyam/goapplib/immutable"
)

// counting answers its path's text and counts how often it ran. /fixed is marked immutable.
func counting(n *int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*n++
		if r.URL.Path == "/fixed" {
			w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
		}
		w.Header().Set(TimingHeader, "this request")
		_, _ = io.WriteString(w, r.URL.Path)
	})
}

func get(t *testing.T, h http.Handler, method, path, auth string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, nil)
	if auth != "" {
		r.Header.Set("Authorization", auth)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// An immutable GET answer is sent again from the cache, with its headers but not the first
// request's timing (agni issue 2044).
func TestAnImmutableAnswerIsSentAgainFromTheCache(t *testing.T) {
	var n int
	h := newImmutableCache(1 << 20, nil).Wrap(counting(&n))
	get(t, h, http.MethodGet, "/fixed?k=1", "")
	w := get(t, h, http.MethodGet, "/fixed?k=1", "")
	if n != 1 || w.Body.String() != "/fixed" || w.Header().Get("Cache-Control") == "" {
		t.Errorf("ran %d times, answered %q with Cache-Control %q, want once, the body and the header", n, w.Body.String(), w.Header().Get("Cache-Control"))
	}
	if got := w.Header().Get(TimingHeader); got != "" {
		t.Errorf("the cached answer carried %s %q", TimingHeader, got)
	}
}

// layersLike answers an immutable body the way Connect answers a board's layers: gzip when the request
// accepts it, and uncompressed otherwise. It counts its runs, and the runs the immutable cache made
// for itself with no Accept-Encoding.
func layersLike(body string, runs, background *atomic.Int32) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		runs.Add(1)
		if immutable.IsBackground(r.Context()) && r.Header.Get("Accept-Encoding") == "" {
			background.Add(1)
		}
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
		w.Header().Set(TimingHeader, "this request")
		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			w.Header().Set("Content-Encoding", "gzip")
			gw := gzip.NewWriter(w)
			_, _ = io.WriteString(gw, body)
			_ = gw.Close()
			return
		}
		_, _ = io.WriteString(w, body)
	})
}

func getWith(t *testing.T, h http.Handler, path, accept string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, path, nil)
	r.Header.Set("Accept-Encoding", accept)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// A browser that accepts brotli gets the first answer as gzip at once, and every later one as
// brotli, compressed once in the background from an uncompressed answer (agni issue 2159). A client
// that takes gzip alone, or refuses br, never gets brotli.
func TestAnImmutableAnswerGoesOutAsBrotliOnceCompressed(t *testing.T) {
	body := strings.Repeat("a pour with a clearance hole around every via ", 2000)
	var runs, background atomic.Int32
	c := newImmutableCache(1 << 24, nil)
	h := c.Wrap(layersLike(body, &runs, &background))
	const browser = "gzip, deflate, br, zstd"

	first := getWith(t, h, "/layers?k=1", browser)
	if enc := first.Header().Get("Content-Encoding"); enc != "gzip" {
		t.Fatalf("the first answer went out as %q, want gzip, so the open waits on no brotli", enc)
	}
	c.Wait()
	second := getWith(t, h, "/layers?k=1", browser)
	if enc := second.Header().Get("Content-Encoding"); enc != "br" {
		t.Fatalf("the second answer went out as %q, want br", enc)
	}
	got, err := io.ReadAll(brotli.NewReader(bytes.NewReader(second.Body.Bytes())))
	if err != nil || string(got) != body {
		t.Errorf("the brotli answer decodes to %d bytes (%v), want the %d-byte body", len(got), err, len(body))
	}
	if second.Body.Len() >= first.Body.Len() {
		t.Errorf("brotli sent %d bytes against gzip's %d, want fewer", second.Body.Len(), first.Body.Len())
	}
	if !strings.Contains(strings.Join(second.Header().Values("Vary"), ","), "Accept-Encoding") || second.Header().Get(TimingHeader) != "" || second.Header().Get("Cache-Control") == "" {
		t.Errorf("the brotli answer's headers are %v, want Vary: Accept-Encoding, the Cache-Control and no timing", second.Header())
	}
	getWith(t, h, "/layers?k=1", browser)
	c.Wait()
	if runs.Load() != 2 || background.Load() != 1 {
		t.Errorf("the handler ran %d times, %d of them for the cache, for three asks; want the first ask and one uncompressed ask to compress", runs.Load(), background.Load())
	}

	for _, accept := range []string{"gzip", "gzip, br;q=0"} {
		getWith(t, h, "/layers?k=2", accept)
		c.Wait()
		w := getWith(t, h, "/layers?k=2", accept)
		if enc := w.Header().Get("Content-Encoding"); enc != "gzip" {
			t.Errorf("Accept-Encoding %q got %q on its second ask, want gzip", accept, enc)
		}
	}
}

// Only a GET marked immutable is kept, a caller with other credentials is answered afresh, and
// past its size the cache drops the oldest answer.
func TestTheImmutableCacheKeepsOnlyWhatItMay(t *testing.T) {
	var n int
	h := newImmutableCache(1 << 20, nil).Wrap(counting(&n))
	get(t, h, http.MethodGet, "/other", "")
	get(t, h, http.MethodGet, "/other", "")
	if n != 2 {
		t.Errorf("an answer not marked immutable ran %d times for two GETs, want 2", n)
	}
	n = 0
	get(t, h, http.MethodPost, "/fixed", "")
	get(t, h, http.MethodPost, "/fixed", "")
	if n != 2 {
		t.Errorf("a POST ran %d times for two, want 2", n)
	}
	n = 0
	get(t, h, http.MethodGet, "/fixed?k=2", "Bearer alice")
	get(t, h, http.MethodGet, "/fixed?k=2", "Bearer bob")
	get(t, h, http.MethodGet, "/fixed?k=2", "Bearer alice")
	if n != 2 {
		t.Errorf("alice, bob and alice again ran it %d times, want 2", n)
	}
	n = 0
	small := newImmutableCache(int64(len("/fixed")), nil).Wrap(counting(&n))
	get(t, small, http.MethodGet, "/fixed?k=a", "")
	get(t, small, http.MethodGet, "/fixed?k=b", "")
	get(t, small, http.MethodGet, "/fixed?k=a", "")
	if n != 3 {
		t.Errorf("a cache holding one answer ran it %d times for a, b, a, want 3", n)
	}
}

// The answer cache's brotli copies go over a 256 KiB window, since an encoder at brotli's own
// 4 MiB window sets up about 150 MiB for a 4 MiB board layer (agni issue 2258).
func TestAnAnswersCopyEncoderStaysSmallOnALargeAnswer(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	in := make([]byte, 4<<20)
	for i := range in {
		in[i] = byte(r.Intn(16))
	}
	stage := compress.NewStage(compress.StageOptions{Encoders: []compress.Encoder{AnswerEncoder()}})
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	if _, err := stage.Compress(context.Background(), "br", in); err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&after)
	if got := float64(after.TotalAlloc-before.TotalAlloc) / (1 << 20); got > 40 {
		t.Errorf("one 4 MiB answer's copy allocated %.1f MiB, want at most 40", got)
	}
}
