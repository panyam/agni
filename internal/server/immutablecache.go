package server

import (
	"bytes"
	"container/list"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"

	"github.com/andybalholm/brotli"
)

// immutableCache keeps the bytes of GET answers its handler marked immutable, as they were sent,
// compressed (agni issue 2044). A board's layers are the large case. Connect compresses each answer
// as it sends it, 71 ms for Jetson's 7.6 MB at gzip's default level. The URL names the layers'
// content, so the next browser that asks for the same URL gets the same bytes with no work.
//
// The key holds the URL, the Accept-Encoding the bytes were compressed for, and the caller's
// credentials, so under --auth one person's answer never reaches someone the snapshot would refuse.
// Entries are dropped least recently used first past max bytes.
type immutableCache struct {
	max int64

	mu    sync.Mutex
	held  int64
	order *list.List
	byKey map[string]*list.Element
	// compressing holds the brotli keys a background compression is writing.
	compressing map[string]bool
}

type immutableEntry struct {
	key    string
	header http.Header
	body   []byte
}

// immutableCacheBytes is how much the cache holds, enough for Jetson's shown layers about a hundred
// times over at 2.7 MB each.
const immutableCacheBytes = 256 << 20

func newImmutableCache(max int64) *immutableCache {
	return &immutableCache{max: max, order: list.New(), byKey: map[string]*list.Element{}}
}

// wrap answers a GET from the cache, or asks next and keeps its answer when next marked it immutable.
// A request whose Accept-Encoding names br gets the answer's brotli copy once one is kept. The first
// such request gets next's own answer, gzip at its fastest level, and starts compressing the brotli
// copy in the background, so no open waits on brotli (agni issue 2159).
func (c *immutableCache) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}
		brKey := ""
		if acceptsBrotli(r.Header.Get("Accept-Encoding")) {
			brKey = brotliKeyOf(r)
			if e := c.get(brKey); e != nil {
				serveEntry(w, e)
				return
			}
		}
		key := cacheKeyOf(r)
		if e := c.get(key); e != nil {
			serveEntry(w, e)
			c.compressLater(brKey, r, next)
			return
		}
		rec := &teeWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if rec.status == http.StatusOK && strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
			h := w.Header().Clone()
			// A request's timing breakdown describes that request alone.
			h.Del(TimingHeader)
			c.put(&immutableEntry{key: key, header: h, body: rec.body.Bytes()})
			c.compressLater(brKey, r, next)
		}
	})
}

func serveEntry(w http.ResponseWriter, e *immutableEntry) {
	for k, vs := range e.header {
		w.Header()[k] = vs
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(e.body)
}

// brotliQuality is the quality the brotli copies are compressed at. On Jetson's shown layers, 7.5 MB
// raw and 3.3 MB at gzip's fastest level, quality 5 wrote 2.5 MB in 168 ms, and quality 9 wrote the
// same in 644 ms. On the synthetic ten-layer board from tools/pourboard, its inner layers went from
// 4.3 MB at gzip's fastest level to 0.46 MB in 56 ms.
const brotliQuality = 5

// compressLater compresses r's answer as brotli in the background and keeps it under brKey, unless
// brKey is "" (the caller takes no brotli), the copy is kept already, or another request is
// compressing it. It asks next again with no Accept-Encoding, so the answer comes uncompressed, under
// r's context less its cancellation, which keeps the caller's identity for next's access check.
func (c *immutableCache) compressLater(brKey string, r *http.Request, next http.Handler) {
	if brKey == "" || c.get(brKey) != nil || !c.start(brKey) {
		return
	}
	ctx := context.WithValue(context.WithoutCancel(r.Context()), backgroundKey{}, true)
	plain := r.Clone(ctx)
	plain.Header.Del("Accept-Encoding")
	plain.Header.Del(TimingHeader)
	go func() {
		defer c.finish(brKey)
		rec := httptest.NewRecorder()
		next.ServeHTTP(rec, plain)
		res := rec.Result()
		if res.StatusCode != http.StatusOK || res.Header.Get("Content-Encoding") != "" || !strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
			return
		}
		var b bytes.Buffer
		bw := brotli.NewWriterLevel(&b, brotliQuality)
		if _, err := bw.Write(rec.Body.Bytes()); err != nil || bw.Close() != nil {
			return
		}
		h := res.Header.Clone()
		h.Del(TimingHeader)
		h.Del("Content-Length")
		h.Set("Content-Encoding", "br")
		h.Add("Vary", "Accept-Encoding")
		c.put(&immutableEntry{key: brKey, header: h, body: b.Bytes()})
	}()
}

// start claims key for one background compression, and reports false when another holds it.
func (c *immutableCache) start(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.compressing == nil {
		c.compressing = map[string]bool{}
	}
	if c.compressing[key] {
		return false
	}
	c.compressing[key] = true
	return true
}

func (c *immutableCache) finish(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.compressing, key)
}

// wait blocks until no background compression runs, for a test.
func (c *immutableCache) wait() {
	for {
		c.mu.Lock()
		n := len(c.compressing)
		c.mu.Unlock()
		if n == 0 {
			return
		}
		time.Sleep(time.Millisecond)
	}
}

// acceptsBrotli reports whether an Accept-Encoding names br with a quality above zero.
func acceptsBrotli(accept string) bool {
	for _, part := range strings.Split(accept, ",") {
		name, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if !strings.EqualFold(strings.TrimSpace(name), "br") {
			continue
		}
		q := strings.ReplaceAll(strings.TrimSpace(params), " ", "")
		return q != "q=0" && q != "q=0.0" && q != "q=0.00" && q != "q=0.000"
	}
	return false
}

// backgroundKey marks a request the cache makes for itself, so Timing neither times nor charges it.
type backgroundKey struct{}

func cacheKeyOf(r *http.Request) string {
	who := sha256.Sum256([]byte(r.Header.Get("Authorization") + "\x00" + r.Header.Get("Cookie")))
	return r.URL.RequestURI() + "\x00" + r.Header.Get("Accept-Encoding") + "\x00" + hex.EncodeToString(who[:8])
}

// brotliKeyOf is the key of r's brotli copy, one for every Accept-Encoding that names br.
func brotliKeyOf(r *http.Request) string {
	who := sha256.Sum256([]byte(r.Header.Get("Authorization") + "\x00" + r.Header.Get("Cookie")))
	return r.URL.RequestURI() + "\x00br\x00" + hex.EncodeToString(who[:8])
}

func (c *immutableCache) get(key string) *immutableEntry {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.byKey[key]
	if !ok {
		return nil
	}
	c.order.MoveToFront(el)
	return el.Value.(*immutableEntry)
}

func (c *immutableCache) put(e *immutableEntry) {
	n := int64(len(e.body))
	if n > c.max {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.byKey[e.key]; ok {
		return
	}
	c.byKey[e.key] = c.order.PushFront(e)
	c.held += n
	for c.held > c.max {
		last := c.order.Back()
		old := last.Value.(*immutableEntry)
		c.order.Remove(last)
		delete(c.byKey, old.key)
		c.held -= int64(len(old.body))
	}
}

// teeWriter sends a response on and keeps a copy of its body.
type teeWriter struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (t *teeWriter) WriteHeader(status int) {
	t.status = status
	t.ResponseWriter.WriteHeader(status)
}

func (t *teeWriter) Write(b []byte) (int, error) {
	t.body.Write(b)
	return t.ResponseWriter.Write(b)
}

func (t *teeWriter) Flush() {
	if f, ok := t.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
