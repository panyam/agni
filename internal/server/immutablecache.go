package server

import (
	"bytes"
	"container/list"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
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

func (c *immutableCache) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}
		key := cacheKeyOf(r)
		if e := c.get(key); e != nil {
			for k, vs := range e.header {
				w.Header()[k] = vs
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(e.body)
			return
		}
		rec := &teeWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if rec.status == http.StatusOK && strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
			h := w.Header().Clone()
			// A request's timing breakdown describes that request alone.
			h.Del(TimingHeader)
			c.put(&immutableEntry{key: key, header: h, body: rec.body.Bytes()})
		}
	})
}

func cacheKeyOf(r *http.Request) string {
	who := sha256.Sum256([]byte(r.Header.Get("Authorization") + "\x00" + r.Header.Get("Cookie")))
	return r.URL.RequestURI() + "\x00" + r.Header.Get("Accept-Encoding") + "\x00" + hex.EncodeToString(who[:8])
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
