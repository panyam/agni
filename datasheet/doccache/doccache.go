// Package doccache keeps parsed doc-IR documents in memory, so every editor of one datasheet reads
// the same parsed copy instead of parsing it again per request (agni issue 2617).
//
// A key names a document's content, never only its datasheet: the digest of the doc-IR's bytes, or a
// pushed datasheet's id with the parts its pages are. So an extract that writes a new doc-IR, or a
// push that adds pages, makes a new key, and nothing in the cache needs invalidating. An entry no key
// reaches any more ages out under the byte budget.
//
// agnids runs one workbench pod, so this process is the one holder of every datasheet's doc-IR. When
// the workbench runs more than one replica, a router can send a datasheet's requests to one replica,
// keyed by its sha, as agni's ingress routes a design (X-Agni-Design), and each replica's cache
// keeps the datasheets it is sent.
package doccache

import (
	"container/list"
	"crypto/sha256"
	"encoding/hex"
	"sync"

	"google.golang.org/protobuf/proto"

	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
)

// DefaultBytes is the budget a workbench keeps parsed documents under unless told otherwise.
const DefaultBytes int64 = 256 << 20

// Cache holds parsed documents under a byte budget, least recently used first out. A nil *Cache, or
// one with a budget of zero, keeps nothing and loads on every call, so a caller needs no branch.
//
// A document Get returns is shared by every caller that asks for the same key, so a caller must not
// change it. Clone it first to change it.
type Cache struct {
	mu     sync.Mutex
	budget int64
	used   int64
	order  *list.List
	byKey  map[string]*list.Element
	loads  map[string]*load
	hits   int64
	misses int64
}

type entry struct {
	key  string
	doc  *docpb.Document
	size int64
}

// load is one parse in flight, which every caller asking for its key while it runs waits on.
type load struct {
	done chan struct{}
	doc  *docpb.Document
	err  error
}

// New returns a cache that keeps parsed documents up to budget bytes, as proto.Size counts them.
func New(budget int64) *Cache {
	return &Cache{budget: budget, order: list.New(), byKey: map[string]*list.Element{}, loads: map[string]*load{}}
}

// Get returns the document key names, calling fill once to load it when the cache has none. Callers
// asking for one key at once share one fill. A fill that fails, or answers nil, is not kept, so the
// next Get calls fill again. A document larger than the whole budget is returned and not kept.
func (c *Cache) Get(key string, fill func() (*docpb.Document, error)) (*docpb.Document, error) {
	if c == nil || c.budget <= 0 {
		return fill()
	}
	c.mu.Lock()
	if el, ok := c.byKey[key]; ok {
		c.order.MoveToFront(el)
		c.hits++
		d := el.Value.(*entry).doc
		c.mu.Unlock()
		return d, nil
	}
	if l, ok := c.loads[key]; ok {
		c.mu.Unlock()
		<-l.done
		return l.doc, l.err
	}
	c.misses++
	l := &load{done: make(chan struct{})}
	c.loads[key] = l
	c.mu.Unlock()

	l.doc, l.err = fill()
	c.mu.Lock()
	delete(c.loads, key)
	if l.err == nil && l.doc != nil {
		c.keep(key, l.doc)
	}
	c.mu.Unlock()
	close(l.done)
	return l.doc, l.err
}

// keep adds d under key and drops the least recently used entries past the budget. c.mu is held.
func (c *Cache) keep(key string, d *docpb.Document) {
	size := int64(proto.Size(d))
	if size > c.budget {
		return
	}
	c.byKey[key] = c.order.PushFront(&entry{key: key, doc: d, size: size})
	c.used += size
	for c.used > c.budget {
		el := c.order.Back()
		e := el.Value.(*entry)
		c.order.Remove(el)
		delete(c.byKey, e.key)
		c.used -= e.size
	}
}

// Stats reports how many Gets found their document kept, how many loaded it, and the bytes kept.
func (c *Cache) Stats() (hits, misses, bytes int64) {
	if c == nil {
		return 0, 0, 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hits, c.misses, c.used
}

// BytesKey is the key of a document parsed from data: kind, then the SHA-256 of data. Two kinds of
// source never share a key, even for the same bytes.
func BytesKey(kind string, data []byte) string {
	sum := sha256.Sum256(data)
	return kind + ":" + hex.EncodeToString(sum[:])
}

// PartsKey is the key of a document joined from parts: kind and id, then the SHA-256 of the parts'
// hashes in order. A page added or replaced changes the key.
func PartsKey(kind, id string, parts []string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return kind + ":" + id + ":" + hex.EncodeToString(h.Sum(nil))
}
