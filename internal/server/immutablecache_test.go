package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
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
	h := newImmutableCache(1 << 20).wrap(counting(&n))
	get(t, h, http.MethodGet, "/fixed?k=1", "")
	w := get(t, h, http.MethodGet, "/fixed?k=1", "")
	if n != 1 || w.Body.String() != "/fixed" || w.Header().Get("Cache-Control") == "" {
		t.Errorf("ran %d times, answered %q with Cache-Control %q, want once, the body and the header", n, w.Body.String(), w.Header().Get("Cache-Control"))
	}
	if got := w.Header().Get(TimingHeader); got != "" {
		t.Errorf("the cached answer carried %s %q", TimingHeader, got)
	}
}

// Only a GET marked immutable is kept, a caller with other credentials is answered afresh, and
// past its size the cache drops the oldest answer.
func TestTheImmutableCacheKeepsOnlyWhatItMay(t *testing.T) {
	var n int
	h := newImmutableCache(1 << 20).wrap(counting(&n))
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
	small := newImmutableCache(int64(len("/fixed"))).wrap(counting(&n))
	get(t, small, http.MethodGet, "/fixed?k=a", "")
	get(t, small, http.MethodGet, "/fixed?k=b", "")
	get(t, small, http.MethodGet, "/fixed?k=a", "")
	if n != 3 {
		t.Errorf("a cache holding one answer ran it %d times for a, b, a, want 3", n)
	}
}
