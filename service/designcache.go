package service

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/facts"
	"github.com/panyam/agni/core/mesh"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/query"
	"github.com/panyam/agni/core/timing"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/readers/formats"
	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/gocurrent"
	"google.golang.org/protobuf/proto"
)

// A DesignCache keeps what reading a design produced, so a second request for the same design does
// not read it again (agni issue 895). It holds three levels, each keyed on the one below (agni issue
// 1061). CachingLoader keeps the parse, which reads no configuration. It also keeps the design
// derived from that parse under an overlay's conventions and corpus, along with the drawings and the
// board. Every surface reads through CachingLoader. On top, BuildModelCached keeps the check model
// and its fact base. A query or a check needs them, and building them costs a further 100ms on a
// large board. The rule results a check keeps live on the model's entry (keptresults.go).
//
// An entry is keyed by what was asked, which is the URI, the layout and the read options' identity.
// Every hit checks the entry against what the read touched. That is every file the read opened,
// walked or looked for, recorded as a formats.Touched. A hit whose files stamp differently is read
// again. So the key never has to name a file. A hierarchical schematic's sub-sheets, a declared
// companion and a symbol library all invalidate the entry, and nobody has to list them.
//
// Two rules keep it from serving a wrong answer. A read whose options carry no identity is never
// cached past the parse (see WithIdentity). Nothing is cached from a read that recorded no files,
// since that read went around the formats.Loader and nothing could tell when it went stale.
//
// `agni serve` and the browser engine run the same code. In the browser the engine is rebuilt on
// every mount change, and that drops its in-memory entries. The parse, the derived design, the
// drawing and the board are also kept in a BlobStore that outlives the worker (see Persist).
type DesignCache struct {
	mu      sync.Mutex
	max     int
	entries map[string]*cacheEntry
	// bud bounds the bytes the entries hold, by estimate, and nil bounds none (agni issue 1972).
	// Several caches may share one (see ShareBudget).
	bud  *byteBudget
	tick uint64
	// cold bounds the designs read at once on a miss, and nil bounds none (see WithColdOpens).
	cold *gocurrent.KeyGate[string]
	// evictions counts the entries dropped to make room, by count or by budget.
	evictions atomic.Int64
	hits      atomic.Int64
	misses    atomic.Int64
	restored  atomic.Int64
	// layers counts, per layer, the values built by a read and those restored from the store (see
	// Tally).
	layers sync.Map
	store  *persistTier
	loaded func()
}

// layerTally is one layer's counts for Tally.
type layerTally struct{ built, restored atomic.Int64 }

// A BlobStore keeps bytes across processes, for a DesignCache's persistent tier (agni issue 911). It
// has the shape of goapplib's wasmhost.Cache, and the browser engine hands it one. So this package
// names no host. Any error from Get, a miss included, means the read runs again, and an error from Put
// means only that the next process reads again too. A key is 64 lowercase hex digits.
type BlobStore interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Put(ctx context.Context, key string, b []byte) error
}

// A FingerprintCheck reports whether a stored read's content fingerprint (formats.Touched.Fingerprint)
// still matches the files the host serves now, and if so returns a recorder of those names as they
// stamp now. The host supplies it, because only the host can open the files (C13).
// formats.CheckFingerprint over the Loader's FS is the usual one.
type FingerprintCheck func(fp []byte) (*formats.Touched, bool)

// persistTier is where a DesignCache keeps its proto layers past the process.
type persistTier struct {
	store   BlobStore
	check   FingerprintCheck
	version string
	// host fingerprints reads off the host filesystem too (see PersistHost).
	host bool
}

type cacheEntry struct {
	ready   chan struct{}
	val     any
	err     error
	touched *formats.Touched
	used    uint64
	// asked is when a request last used the entry, on the same clock as used. A read made for the
	// Preparer leaves it alone, so a prepare can tell whether anyone opened the design meanwhile.
	asked uint64
	// persisted is whether the persistent tier holds this value, restored from it or written to it.
	persisted bool
	// byContent says the entry's key names its value's content, such as a part's hash, so the value
	// never goes stale and needs no touched files to be kept (see getByContent).
	byContent bool
	// pins counts the part runs holding the entry, which the cache never evicts while one does, and
	// pinned is the bytes the entry counted toward its kind's pins when the first run pinned it (see
	// partrun.go).
	pins   int
	pinned int64
	// bytes is what the value holds in memory, by estimate (see heapBytes). It counts toward the
	// cache's held bytes once the value is ready.
	bytes int64
	// wire is the value's proto.Size, computed once by wireSize, since a ready value never changes.
	wireOnce sync.Once
	wire     int64
}

// wireSize is the entry's value's proto.Size, or 0 for a value that is no message. It is computed
// the first time it is asked for and kept, so a diagnostics line that asks what the cache keeps
// every interval doesn't walk every point of a parsed board each time (agni issue 2259). Call it
// only once the entry's value is final, as it is when the entry is ready.
func (e *cacheEntry) wireSize() int64 {
	e.wireOnce.Do(func() {
		if m, ok := e.val.(proto.Message); ok {
			e.wire = sizeOf(m)
		}
	})
	return e.wire
}

// estimate is heapBytes of the entry's value, with a message's size computed once (wireSize).
func (e *cacheEntry) estimate() int64 {
	if _, ok := e.val.(proto.Message); ok {
		return protoHeapFactor * e.wireSize()
	}
	return heapBytes(e.val)
}

// NewDesignCache keeps at most max entries, evicting the least recently used. Each layer's entry
// counts once, and each sheet's drawing and each packed board layer is an entry of its own, so a
// large board's open holds about 25. Once WithBudget gives it a byte budget, the budget alone decides
// what it keeps and max stops counting (agni issue 2155). max <= 0 means a cache that keeps nothing.
func NewDesignCache(max int) *DesignCache {
	return &DesignCache{max: max, entries: map[string]*cacheEntry{}}
}

// Persist keeps the cache's parsed designs, drawings and boards in store as well, so another process
// over the same files restores them rather than reading them again (agni issue 911). The model and
// fact base are rebuilt from a restored design, at about a tenth of a read's cost, because they have
// no serialized form and C8 keeps it that way.
//
// A stored entry holds a content fingerprint of every name its read touched
// (formats.Touched.Fingerprint). It is used only when check says they all read the same now. So a
// file edited, added or removed since then reads again, as it does in memory. version names what
// wrote the entry. An engine that reads a file differently must pass a different version, or it
// restores what the older engine parsed. An empty version persists nothing.
func (c *DesignCache) Persist(store BlobStore, check FingerprintCheck, version string) *DesignCache {
	if c != nil && store != nil && check != nil && version != "" {
		c.store = &persistTier{store: store, check: check, version: version}
	}
	return c
}

// PersistHost is Persist for a host that reads its files off its own filesystem by absolute path, as
// agni serve does (agni issue 2045). Persist keeps only reads made through a Loader's FS, since
// formats.Touched.Fingerprint refuses a host path. PersistHost fingerprints with
// formats.Touched.FingerprintHost instead, and check is then formats.CheckHostFingerprint. A stored
// entry names the host paths its read touched, so it restores in a process that sees the same files
// at the same paths, such as the same server after a restart or a replica with the same mounts.
func (c *DesignCache) PersistHost(store BlobStore, check FingerprintCheck, version string) *DesignCache {
	c = c.Persist(store, check, version)
	if c != nil && c.store != nil {
		c.store.host = true
	}
	return c
}

// byteBudget is a byte bound one or more caches share (agni issue 1972). held is what their kept
// entries hold, and reserved is what reads admitted and still running expect to hold. A cache's mu
// is taken before the budget's, never after.
type byteBudget struct {
	mu       sync.Mutex
	limit    int64
	held     int64
	reserved int64
	// refusals counts the reads Admit refused because they could not fit.
	refusals atomic.Int64
	// pinned and pinReserved are the bytes each kind's pinned entries hold, and the bytes reserved for
	// pins whose reads are running. Together they stay within the kind's share (see reservePin).
	pinned      map[string]int64
	pinReserved map[string]int64
	// shares are the parts of limit each kind's pins may hold, set by WithPinShares. A kind it does not
	// name takes its default (see pinShare).
	shares map[string]float64
}

// over reports whether the budget's entries and reservations are past its limit.
func (b *byteBudget) over() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.held+b.reserved > b.limit
}

// add counts n more held bytes, or fewer when n is negative.
func (b *byteBudget) add(n int64) {
	b.mu.Lock()
	b.held += n
	b.mu.Unlock()
}

// WithBudget bounds the bytes the cache's entries hold, by estimate, and returns c (agni issue 1972).
// The cache evicts the least recently used entries past it, and no longer evicts by count, since the
// count would drop reads the budget has room for (agni issue 2155). A read the budget cannot fit is
// refused with ErrResourceExhausted before it runs (see Admit). bytes <= 0 bounds nothing, and the
// count applies again.
func (c *DesignCache) WithBudget(bytes int64) *DesignCache {
	if c == nil {
		return c
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bud = nil
	if bytes > 0 {
		c.bud = &byteBudget{limit: bytes}
		for _, e := range c.entries {
			c.bud.held += e.bytes
		}
	}
	return c
}

// WithPinShares sets the part of the byte budget a run's pinned parts of each kind may hold, such as
// the board's layers and a schematic's sheets (agni issues 2302, 2334), and returns c. A kind it does
// not name keeps its default. Each share is checked on its own, so the shares may sum past 1. With
// no budget it does nothing.
func (c *DesignCache) WithPinShares(shares map[string]float64) *DesignCache {
	b := c.budget()
	if b == nil {
		return c
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.shares = maps.Clone(shares)
	return c
}

// ShareBudget makes c count against other's byte budget and returns c. A server keeps a cache for
// each design a client sent as files, and those reads count against the same budget as the ones it
// serves from its mounts. Each cache evicts only its own entries. Nil, or a cache with no budget,
// leaves c unbounded.
func (c *DesignCache) ShareBudget(other *DesignCache) *DesignCache {
	if c == nil || other == nil {
		return c
	}
	other.mu.Lock()
	bud := other.bud
	other.mu.Unlock()
	c.mu.Lock()
	c.bud = bud
	c.mu.Unlock()
	return c
}

// budget is c's byte budget, or nil.
func (c *DesignCache) budget() *byteBudget {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.bud
}

// Held reports the bytes held by estimate under the cache's budget, across every cache sharing it,
// and the budget, for a log line or a test.
func (c *DesignCache) Held() (held, budget int64) {
	b := c.budget()
	if b == nil {
		return 0, 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.held, b.limit
}

// Admit reserves room for a read expected to hold need bytes, and returns the release to call once
// the read is done and its entry counts for itself. It evicts the least recently used entries to make
// the room. A read larger than the budget, less what other running reads have reserved, is refused
// with ErrResourceExhausted, so one large design is refused rather than taking the process down. With
// no budget, or nothing to estimate, it admits every read.
func (c *DesignCache) Admit(need int64, what string) (func(), error) {
	b := c.budget()
	if b == nil || need <= 0 {
		return func() {}, nil
	}
	b.mu.Lock()
	if free := b.limit - b.reserved; need > free {
		b.mu.Unlock()
		b.refusals.Add(1)
		return nil, fmt.Errorf("%w: %s needs about %d MB, and this server has %d MB of its %d MB design budget free (--cache-design-bytes)",
			ErrResourceExhausted, what, mb(need), mb(max(free, 0)), mb(b.limit))
	}
	b.reserved += need
	b.mu.Unlock()
	c.mu.Lock()
	c.evictLocked("")
	c.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			b.mu.Lock()
			b.reserved -= need
			b.mu.Unlock()
		})
	}, nil
}

// Evictions counts the entries this cache has dropped to make room, by its count or its budget, since
// it was made.
func (c *DesignCache) Evictions() int64 {
	if c == nil {
		return 0
	}
	return c.evictions.Load()
}

// Refusals counts the reads refused with ErrResourceExhausted because they could not fit the budget,
// across every cache sharing it, since it was made. With no budget nothing is refused.
func (c *DesignCache) Refusals() int64 {
	if b := c.budget(); b != nil {
		return b.refusals.Load()
	}
	return 0
}

// KeptReads is what a cache keeps of one design, for `agni serve --diagnostics` (agni issue 2123).
type KeptReads struct {
	// Bytes is what the entries hold by estimate, as the budget counts them. With no budget the
	// cache sizes nothing and it is 0.
	Bytes int64
	// Design and Board are the kept design and board reads, nil when the cache holds neither.
	Design *ir.Design
	Board  *geom.BoardGeometry
	// DesignFiles and DesignBytes count the files the kept design read touched, less the board's.
	// BoardFiles and BoardBytes count the board read's.
	DesignFiles, BoardFiles int
	DesignBytes, BoardBytes int64
}

// Kept reports what the cache keeps for reads of any of uris, or of every design when uris is nil,
// without reading anything. A design's reads name its design URI or its board URI (see keyParts). A
// cache with no budget has sized no entry, so Kept estimates each as the budget would.
func (c *DesignCache) Kept(uris map[string]bool) KeptReads {
	var k KeptReads
	if c == nil {
		return k
	}
	var design, board *formats.Touched
	var designEntry, boardEntry *cacheEntry
	var unsized []*cacheEntry
	// models counts the unsized models, boardModels those built with the board, and sharedModels
	// those of them over the board the cache keeps. The budget would size each from the design and
	// board reads (modelNeed).
	var models, boardModels, sharedModels int64
	c.mu.Lock()
	for key, e := range c.entries {
		layer, uri := keyParts(key)
		if uris != nil && !uris[uri] {
			continue
		}
		select {
		case <-e.ready:
		default:
			continue
		}
		if e.err != nil {
			continue
		}
		switch bm, isModel := e.val.(*builtModel); {
		case e.bytes != 0:
			k.Bytes += e.bytes
		case isModel:
			models++
			if parts := strings.Split(key, "\x00"); len(parts) > 2 && parts[2] != "" {
				boardModels++
				if bm.sharedBoard {
					sharedModels++
				}
			}
		default:
			unsized = append(unsized, e)
		}
		switch v := e.val.(type) {
		case *ir.Design:
			if layer == "design" && k.Design == nil {
				k.Design, design, designEntry = v, e.touched, e
			}
		case *geom.BoardGeometry:
			if layer == "board" && k.Board == nil {
				k.Board, board, boardEntry = v, e.touched, e
			}
		}
	}
	c.mu.Unlock()
	for _, e := range unsized {
		k.Bytes += e.estimate()
	}
	if models > 0 && designEntry != nil {
		k.Bytes += models * modelHeapFactor * designEntry.wireSize()
	}
	if boardModels > 0 && boardEntry != nil {
		// A model that reads the board the cache keeps adds only its indexes (readOnlyBoard).
		own, _ := modelSize{board: boardEntry.wireSize()}.heap()
		shared, _ := modelSize{board: boardEntry.wireSize(), shared: true}.heap()
		k.Bytes += (boardModels-sharedModels)*own + sharedModels*shared
	}
	onBoard := board.Sizes()
	for _, n := range onBoard {
		k.BoardFiles++
		k.BoardBytes += n
	}
	for name, n := range design.Sizes() {
		if _, ok := onBoard[name]; !ok {
			k.DesignFiles++
			k.DesignBytes += n
		}
	}
	return k
}

// KindHeld is what a DesignCache holds of one kind of entry, such as "board" or "model" (agni issue
// 2198). The kind is the first part of an entry's key. The engine names it, and a design never does.
type KindHeld struct {
	Kind    string
	Entries int
	// Bytes is the entries' heap by estimate, as the budget counts it. A cache with no budget sized
	// none of them, so they are estimated here as the budget would.
	Bytes int64
}

// modelBoardCopy is HeldByKind's kind for a model's own copy of its board. The model's entry holds
// it, and the "model" line leaves it out.
const modelBoardCopy = "model's board copy"

// HeldByKind reports what the cache holds, a line per kind of entry, sorted by kind. It reads nothing.
func (c *DesignCache) HeldByKind() []KindHeld {
	if c == nil {
		return nil
	}
	type unsizedModel struct {
		uri, board string
		shared     bool
	}
	type unsizedEntry struct {
		kind string
		e    *cacheEntry
	}
	byKind := map[string]*KindHeld{}
	designs, boards := map[string]*cacheEntry{}, map[string]*cacheEntry{}
	var models []unsizedModel
	var unsized []unsizedEntry
	var copies []int64
	c.mu.Lock()
	for key, e := range c.entries {
		select {
		case <-e.ready:
		default:
			continue
		}
		if e.err != nil || e.val == nil {
			continue
		}
		kind, uri := keyParts(key)
		h := byKind[kind]
		if h == nil {
			h = &KindHeld{Kind: kind}
			byKind[kind] = h
		}
		h.Entries++
		switch e.val.(type) {
		case *ir.Design:
			if kind == "design" {
				designs[uri] = e
			}
		case *geom.BoardGeometry:
			if kind == "board" {
				boards[uri] = e
			}
		}
		bm, isModel := e.val.(*builtModel)
		switch {
		case e.bytes != 0 && isModel:
			h.Bytes += e.bytes - bm.boardCopy
			copies = append(copies, bm.boardCopy)
		case e.bytes != 0:
			h.Bytes += e.bytes
		case isModel:
			// A model's key is model, design URI, board URI, identity, and "noboard" when it read none.
			parts := strings.Split(key, "\x00")
			m := unsizedModel{uri: uri, shared: bm.sharedBoard}
			if len(parts) < 5 || parts[4] != "noboard" {
				m.board = uri
				if len(parts) > 2 && parts[2] != "" && parts[2] != (mounts.URI{}).String() {
					m.board = parts[2]
				}
			}
			models = append(models, m)
		default:
			unsized = append(unsized, unsizedEntry{kind, e})
		}
	}
	c.mu.Unlock()
	for _, u := range unsized {
		byKind[u.kind].Bytes += u.e.estimate()
	}
	wire := func(e *cacheEntry) int64 {
		if e == nil {
			return 0
		}
		return e.wireSize()
	}
	for _, m := range models {
		total, boardCopy := modelSize{design: wire(designs[m.uri]), board: wire(boards[m.board]), shared: m.shared}.heap()
		byKind["model"].Bytes += total - boardCopy
		copies = append(copies, boardCopy)
	}
	// A model's copy of the board is a line of its own, so a report shows the board held twice.
	for _, n := range copies {
		if n == 0 {
			continue
		}
		h := byKind[modelBoardCopy]
		if h == nil {
			h = &KindHeld{Kind: modelBoardCopy}
			byKind[modelBoardCopy] = h
		}
		h.Entries++
		h.Bytes += n
	}
	out := make([]KindHeld, 0, len(byKind))
	for _, h := range byKind {
		out = append(out, *h)
	}
	slices.SortFunc(out, func(a, b KindHeld) int { return strings.Compare(a.Kind, b.Kind) })
	return out
}

// preparingKey marks a context whose reads are made for the Preparer rather than for a request.
type preparingKey struct{}

// preparing marks ctx's reads as the Preparer's, so they leave each entry's asked alone.
func preparing(ctx context.Context) context.Context {
	return context.WithValue(ctx, preparingKey{}, true)
}

// use records that a read under ctx used e. The caller holds c.mu.
func (c *DesignCache) use(ctx context.Context, e *cacheEntry) {
	c.tick++
	e.used = c.tick
	if ctx.Value(preparingKey{}) == nil {
		e.asked = c.tick
	}
}

// Tick is the cache's clock now, for Drop's since.
func (c *DesignCache) Tick() uint64 {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.tick
}

// Drop removes the finished reads of any of uris, named as Kept names them, and returns how many it
// removed. The Preparer drops what it prepared once the persistent tier holds it, so the replica
// that took a write keeps none of the design, and the replica the router sends it to restores it
// (agni issue 1827). When a request used any of those reads after since, someone has the design
// open here, so Drop removes none of them and the open keeps its board (agni issue 2155). A read
// still running stays, since its waiters hold it.
func (c *DesignCache) Drop(uris map[string]bool, since uint64) int {
	if c == nil || len(uris) == 0 {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	var drop []string
	for key, e := range c.entries {
		if _, uri := keyParts(key); !uris[uri] {
			continue
		}
		if e.asked > since {
			return 0
		}
		select {
		case <-e.ready:
			drop = append(drop, key)
		default:
		}
	}
	for _, key := range drop {
		c.removeLocked(key, c.entries[key])
	}
	return len(drop)
}

// dropLayers removes the finished entries of the named layers read for uri, and returns how many it
// removed. A read still running stays, since its waiters hold it. The persistent tier keeps what it
// holds, so a later read restores the entry rather than building it.
func (c *DesignCache) dropLayers(uri string, layers ...string) int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	var drop []string
	for key, e := range c.entries {
		layer, u := keyParts(key)
		if u != uri || !slices.Contains(layers, layer) {
			continue
		}
		select {
		case <-e.ready:
			drop = append(drop, key)
		default:
		}
	}
	for _, key := range drop {
		c.removeLocked(key, c.entries[key])
	}
	return len(drop)
}

// mb is n bytes in whole megabytes, rounded up.
func mb(n int64) int64 { return (n + 1<<20 - 1) >> 20 }

// AfterLoad runs loaded after each layer the cache reads, builds or restores, before the value is
// served. The browser engine passes runtime.GC (agni issue 1000). Wasm memory never shrinks, so the
// garbage left by a board's parse sets the floor that the rules stage grows from. One collection
// there took the Jetson seed's check from a 1.34 GB peak to 805 MB. A server leaves it unset, since
// its memory is returned to the system and a full collection per layer would cost every request.
func (c *DesignCache) AfterLoad(loaded func()) *DesignCache {
	if c != nil {
		c.loaded = loaded
	}
	return c
}

// Restored is how many misses were answered from the persistent tier rather than by a read.
func (c *DesignCache) Restored() int64 {
	if c == nil {
		return 0
	}
	return c.restored.Load()
}

// Tally reports how many values of one layer were built by a read and how many were restored from the
// persistent tier, since the cache was made. A layer is the kind its key starts with, such as
// "parse", "board" or "packedboardread". A host's log line or a test reads it to tell a restore from a
// build.
func (c *DesignCache) Tally(layer string) (built, restored int64) {
	if c == nil {
		return 0, 0
	}
	v, ok := c.layers.Load(layer)
	if !ok {
		return 0, 0
	}
	t := v.(*layerTally)
	return t.built.Load(), t.restored.Load()
}

func (c *DesignCache) tally(layer string) *layerTally {
	v, _ := c.layers.LoadOrStore(layer, &layerTally{})
	return v.(*layerTally)
}

// Stats reports hits and misses since the cache was made, for a log line or a test.
func (c *DesignCache) Stats() (hits, misses int64) {
	if c == nil {
		return 0, 0
	}
	return c.hits.Load(), c.misses.Load()
}

// get returns key's value, building it on a miss. Concurrent callers for one key share one build.
// get merges what the value's read touched into the caller's recorder (see withTouched). So a value
// built from another cached value can still be checked against both reads' files.
func (c *DesignCache) get(ctx context.Context, key string, build func(context.Context) (any, error)) (any, error) {
	return c.getPersisted(ctx, key, nil, build)
}

// peek returns key's value when it is already built and its files are unchanged, without building it
// or waiting for a build in progress. It serves a caller that can use a value left by a different
// request, and that builds something cheaper of its own otherwise.
func (c *DesignCache) peek(ctx context.Context, key string) (any, bool) {
	if c == nil || c.max <= 0 || key == "" {
		return nil, false
	}
	c.mu.Lock()
	e, ok := c.entries[key]
	if ok {
		c.use(ctx, e)
	}
	c.mu.Unlock()
	if !ok {
		return nil, false
	}
	select {
	case <-e.ready:
	default:
		return nil, false
	}
	if e.err != nil || !(e.byContent || e.touched.UnchangedIn(ctx)) {
		return nil, false
	}
	c.hits.Add(1)
	touchedFrom(ctx).Merge(e.touched)
	cached(ctx, key, "memory")
	return e.val, true
}

// getPersisted is get with a codec for values the persistent tier may keep. On a miss it tries the
// store before building, and stores what it built.
func (c *DesignCache) getPersisted(ctx context.Context, key string, codec *protoCodec, build func(context.Context) (any, error)) (any, error) {
	return c.getEntry(ctx, key, codec, false, build)
}

// getByContent is get for a value its key names by content, such as a part decoded from the bytes
// its hash names (agni issue 2302). Such a value cannot go stale, so it is kept and served though
// its read touched no file, where get serves an untouched read to its caller alone.
func (c *DesignCache) getByContent(ctx context.Context, key string, build func(context.Context) (any, error)) (any, error) {
	return c.getEntry(ctx, key, nil, true, build)
}

// getEntry is getPersisted, and getByContent when byContent is set.
func (c *DesignCache) getEntry(ctx context.Context, key string, codec *protoCodec, byContent bool, build func(context.Context) (any, error)) (any, error) {
	layer, _, _ := strings.Cut(key, "\x00")
	if c == nil || c.max <= 0 || key == "" {
		cached(ctx, key, "uncached")
		defer timing.Begin(ctx, "build."+layer)()
		return build(ctx)
	}
	outer := touchedFrom(ctx)
	// A miss takes its design's cold-open slot before it puts its entry in the map, so every entry
	// in the map has a reader running, and a read waiting on one never waits on a slot.
	release := func() {}
	defer func() { release() }()
	entered, unslotted := false, ctx
	for {
		c.mu.Lock()
		e, ok := c.entries[key]
		if ok {
			c.use(ctx, e)
			c.mu.Unlock()
			release()
			release, entered, ctx = func() {}, false, unslotted
			select {
			case <-e.ready:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			if e.err == nil && (e.byContent || e.touched.UnchangedIn(ctx)) {
				c.hits.Add(1)
				outer.Merge(e.touched)
				cached(ctx, key, "memory")
				return e.val, nil
			}
			// Stale, or the build failed: drop it, unless someone already replaced it, and go again.
			c.mu.Lock()
			c.removeLocked(key, e)
			c.mu.Unlock()
			if e.err != nil {
				// A build that stopped because ITS caller went away says nothing about the read, so a
				// caller still waiting builds it again (agni issue 1061). Any other failure is not
				// retried here, so one bad read is not run twice for one request.
				if ctx.Err() == nil && (errors.Is(e.err, context.Canceled) || errors.Is(e.err, context.DeadlineExceeded)) {
					continue
				}
				return nil, e.err
			}
			continue
		}
		if c.cold != nil && !entered {
			c.mu.Unlock()
			_, uri := keyParts(key)
			endWait := timing.Begin(ctx, "wait.cold")
			gctx, done, err := c.cold.Enter(ctx, uri)
			endWait()
			if err != nil {
				return nil, err
			}
			ctx, release, entered = gctx, done, true
			continue
		}
		c.misses.Add(1)
		e = &cacheEntry{ready: make(chan struct{}), touched: formats.NewTouched(), byContent: byContent}
		c.use(ctx, e)
		c.entries[key] = e
		c.evictLocked(key)
		c.mu.Unlock()

		// The build runs under the caller's context, so a cancelled request stops it. The entry it
		// leaves is an error that is never served, and the next caller builds again.
		endRestore := func() {}
		if c.store != nil {
			endRestore = timing.Begin(ctx, "restore."+layer)
		}
		v, t, ok := c.restore(ctx, key, codec)
		endRestore()
		if ok {
			e.val, e.touched, e.persisted = v, t, true
			c.restored.Add(1)
			c.tally(layer).restored.Add(1)
			cached(ctx, key, "store")
		} else {
			cached(ctx, key, "built")
			c.tally(layer).built.Add(1)
			endBuild := timing.Begin(ctx, "build."+layer)
			e.val, e.err = build(withTouched(ctx, e.touched))
			endBuild()
			if e.err == nil {
				e.persisted = c.save(ctx, key, codec, e.val, e.touched)
			}
		}
		if c.loaded != nil {
			endCollect := timing.Begin(ctx, "collect."+layer)
			c.loaded()
			endCollect()
		}
		if e.err == nil && e.touched.Len() == 0 && !byContent {
			// Nothing recorded, so nothing could say when this went stale. Serve it to this caller
			// alone.
			c.mu.Lock()
			c.removeLocked(key, e)
			c.mu.Unlock()
		}
		if e.err != nil {
			c.mu.Lock()
			c.removeLocked(key, e)
			c.mu.Unlock()
		}
		if e.err == nil && c.budget() != nil {
			// The entry counts for itself from here. The read's reservation is released by its caller.
			n := e.estimate()
			c.mu.Lock()
			if c.entries[key] == e && c.bud != nil {
				e.bytes = n
				c.bud.add(n)
				c.evictLocked(key)
			}
			c.mu.Unlock()
		}
		close(e.ready)
		outer.Merge(e.touched)
		return e.val, e.err
	}
}

// cached records which tier answered the read of key. A key's second part is the design or board
// URI the read was of (see cacheKey's callers), which `agni serve --diagnostics` charges it to.
func cached(ctx context.Context, key, source string) {
	layer, uri := keyParts(key)
	timing.CachedURI(ctx, layer, source, uri)
}

// keyParts is a key's layer and the URI it was read for.
func keyParts(key string) (layer, uri string) {
	layer, rest, _ := strings.Cut(key, "\x00")
	uri, _, _ = strings.Cut(rest, "\x00")
	return layer, uri
}

// storeKey is key's name in the persistent tier. The name hashes the writer's version and key, so an
// entry written by another engine version is never found.
func (p *persistTier) storeKey(key string) string {
	h := sha256.Sum256([]byte(p.version + "\x00" + key))
	return hex.EncodeToString(h[:])
}

// restore returns key's value from the persistent tier when its fingerprint still matches the files.
func (c *DesignCache) restore(ctx context.Context, key string, codec *protoCodec) (any, *formats.Touched, bool) {
	if c.store == nil || codec == nil {
		return nil, nil, false
	}
	b, err := c.store.store.Get(ctx, c.store.storeKey(key))
	if err != nil {
		return nil, nil, false
	}
	n, k := binary.Uvarint(b)
	if k <= 0 || uint64(len(b)-k) < n { // #nosec G115 -- k > 0 is the varint's length within b, so len(b)-k is not negative
		return nil, nil, false
	}
	fp, payload := b[k:k+int(n)], b[k+int(n):] // #nosec G115 -- n <= len(b)-k, checked just above
	t, ok := c.store.check(fp)
	if !ok {
		return nil, nil, false
	}
	v, err := codec.decode(payload)
	if err != nil {
		return nil, nil, false
	}
	return v, t, true
}

// save stores a value the persistent tier may keep, and reports whether the store took it. A read
// that cannot be fingerprinted, or a store that refuses, leaves only the in-memory entry.
func (c *DesignCache) save(ctx context.Context, key string, codec *protoCodec, v any, t *formats.Touched) bool {
	if c.store == nil || codec == nil {
		return false
	}
	fingerprint := t.Fingerprint
	if c.store.host {
		fingerprint = t.FingerprintHost
	}
	fp, ok := fingerprint()
	if !ok {
		return false
	}
	payload, err := codec.encode(v)
	if err != nil {
		return false
	}
	b := binary.AppendUvarint(make([]byte, 0, binary.MaxVarintLen64+len(fp)+len(payload)), uint64(len(fp)))
	b = append(append(b, fp...), payload...)
	return c.store.store.Put(ctx, c.store.storeKey(key), b) == nil
}

// persisted reports whether key's value is held in memory and is in the persistent tier too.
func (c *DesignCache) persisted(key string) bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	e, ok := c.entries[key]
	c.mu.Unlock()
	if !ok {
		return false
	}
	select {
	case <-e.ready:
		return e.err == nil && e.persisted
	default:
		return false
	}
}

// protoCodec writes one of the cache's proto layers for the persistent tier. A layer may be absent,
// as for a design with no board. An absent layer is worth keeping too, so the first byte says which.
type protoCodec struct{ empty func() proto.Message }

func (pc *protoCodec) encode(v any) ([]byte, error) {
	m, _ := v.(proto.Message)
	if m == nil || !m.ProtoReflect().IsValid() {
		return []byte{0}, nil
	}
	b, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
	if err != nil {
		return nil, err
	}
	return append([]byte{1}, b...), nil
}

func (pc *protoCodec) decode(b []byte) (any, error) {
	m := pc.empty()
	if len(b) == 0 || b[0] == 0 {
		// The typed nil each loader method returns for an absent layer.
		return m.ProtoReflect().Type().Zero().Interface(), nil
	}
	if err := proto.Unmarshal(b[1:], m); err != nil {
		return nil, err
	}
	return m, nil
}

var (
	designCodec   = &protoCodec{empty: func() proto.Message { return &ir.Design{} }}
	geometryCodec = &protoCodec{empty: func() proto.Message { return &geom.SchematicGeometry{} }}
	boardCodec    = &protoCodec{empty: func() proto.Message { return &geom.BoardGeometry{} }}
)

// evictLocked drops the least recently used entries past the cache's budget, less what running reads
// have reserved, or past its count when it has no budget. It never drops keep, the entry just added
// or built.
func (c *DesignCache) evictLocked(keep string) {
	for {
		byCount := c.bud == nil && len(c.entries) > c.max
		if !byCount && (c.bud == nil || !c.bud.over()) {
			return
		}
		var oldest string
		var at uint64
		for k, e := range c.entries {
			// Past the budget alone, only an entry that holds bytes frees any. A read still running
			// holds none yet, and dropping it would only make its waiters read again. A part a run
			// holds stays until the run ends.
			if k == keep || e.pins > 0 || (!byCount && e.bytes == 0) {
				continue
			}
			if oldest == "" || e.used < at {
				oldest, at = k, e.used
			}
		}
		if oldest == "" {
			return
		}
		c.removeLocked(oldest, c.entries[oldest])
		c.evictions.Add(1)
	}
}

// grow counts n more bytes toward key's entry while it still holds v, and evicts past the budget. A
// fact base built on a kept model calls it, since the base is built after the entry was sized.
func (c *DesignCache) grow(key string, v any, n int64) {
	if n <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.entries[key]
	if e == nil || e.val != v || e.bytes == 0 || c.bud == nil {
		return
	}
	e.bytes += n
	c.bud.add(n)
	c.evictLocked(key)
}

// removeLocked drops e from the cache when it is still key's entry.
func (c *DesignCache) removeLocked(key string, e *cacheEntry) {
	if c.entries[key] != e {
		return
	}
	delete(c.entries, key)
	if c.bud != nil && e.bytes != 0 {
		c.bud.add(-e.bytes)
	}
}

// The heap a kept value holds, as a multiple of what the value measures (agni issue 1972). Measured
// on Glasgow revC3 and the Jetson baseboard, a design or board held 3 to 5.5 times its proto.Size, and
// a model held 5.6 to 6 times its design's and board's proto.Size together.
const (
	protoHeapFactor = 5
	modelHeapFactor = 6
	// factbaseHeapFactor is a fact base over the default relations, which held 2.44 and 2.47 times
	// its model's design and board on the same two boards.
	factbaseHeapFactor = 3
)

// modelSize is the proto sizes of the design and board a model is built from. A model built with no
// board has a board of 0. shared says the model reads the board the cache keeps, rather than a copy
// of its own (agni issue 2195).
type modelSize struct {
	design, board int64
	shared        bool
}

// heap estimates what a model holds, and the part of that which is the model's own copy of the board.
// A model over a shared board holds only its indexes over it.
func (s modelSize) heap() (total, boardCopy int64) {
	total, boardCopy = modelHeapFactor*(s.design+s.board), protoHeapFactor*s.board
	if s.shared {
		total, boardCopy = total-boardCopy, 0
	}
	return total, boardCopy
}

// sizeOf is proto.Size for the cache's estimates. A test counts the calls through it.
var sizeOf = func(m proto.Message) int64 { return int64(proto.Size(m)) }

// heapBytes estimates what v holds in memory. A model records its own estimate when it is built.
func heapBytes(v any) int64 {
	switch v := v.(type) {
	case proto.Message:
		return protoHeapFactor * sizeOf(v)
	case interface{ heapBytes() int64 }:
		return v.heapBytes()
	}
	return 0
}

// cacheKey joins a key's parts. The separator is a byte no URI or identity carries.
func cacheKey(parts ...string) string { return strings.Join(parts, "\x00") }

// optsKey is the identity of a read's options, and false when they have none (see WithIdentity).
// No options at all is an identity of its own. It stands for the loader's defaults, which are fixed
// for the process.
func optsKey(opts []ReadOption) (string, bool) {
	if len(opts) == 0 {
		return "-", true
	}
	o := ReadOpts(opts...)
	if o.Identity == "" || o.identityCovers != o.fields {
		return "", false
	}
	return o.Identity, true
}

// CacheableLoader holds the read ports that a CachingLoader wraps. A host hands one to its services.
type CacheableLoader interface {
	Loader
	ReviewLoader
	ConventionLoader
}

// An InputSizer says how many bytes a read of uri takes in, before it runs (agni issue 1972). A
// CachingLoader whose cache has a budget asks the loader it wraps, and refuses a read whose input
// alone is past the budget. A host implements it over its own files, since this package opens none.
// An error, or a loader that does not implement it, admits the read unmeasured.
type InputSizer interface {
	InputBytes(ctx context.Context, uri mounts.URI) (int64, error)
}

// admitInput reserves room in l's cache for a read of uri, sized by its input (see InputSizer). A
// parsed design or board held 0.3 to 2.4 times its file's size on Glasgow and the Jetson baseboard,
// so the input's own size is the estimate.
func (l *CachingLoader) admitInput(ctx context.Context, uri mounts.URI) (func(), error) {
	sz, ok := l.CacheableLoader.(InputSizer)
	if !ok || l.cache.budget() == nil {
		return func() {}, nil
	}
	n, err := sz.InputBytes(ctx, uri)
	if err != nil {
		return func() {}, nil
	}
	return l.cache.Admit(n, "reading "+uri.String())
}

// CachingLoader is a host's loader with its design, drawing and board reads kept in a DesignCache.
// Every other port passes through. Each answer is a copy of what the cache holds. Callers stamp
// classes into a design they were handed, as check.NewModel's datasheet pass does. A copy of a large
// board's design and drawing costs about 10ms, against a read of over a second.
type CachingLoader struct {
	CacheableLoader
	cache *DesignCache
	// guard refuses a read the caller may not make before the cache answers it (agni issue 1728),
	// since a cached copy outlives the caller who read it. WithGuard sets it.
	guard *AccessGuard
	// lend answers a board read before the wrapped loader parses one. WithBoardLender sets it.
	lend BoardLender
}

// A BoardLender lends a CachingLoader a board that another reader already parsed, so the loader does
// not parse it again (agni issue 2129). It returns the board and what its read touched, recorded in
// the borrowing loader's own name space, or false to have the loader read the board itself. The
// board is shared, so neither side may change it.
type BoardLender func(ctx context.Context, uri mounts.URI) (*geom.BoardGeometry, *formats.Touched, bool)

// WithBoardLender has l borrow each board it would parse from lend first, and returns l. A borrowed
// board is kept, and persisted, as one l parsed would be.
func (l *CachingLoader) WithBoardLender(lend BoardLender) *CachingLoader {
	l.lend = lend
	return l
}

// WithGuard refuses each cached read g refuses, and returns l. The reads that pass through to the
// wrapped loader are its own to guard.
func (l *CachingLoader) WithGuard(g *AccessGuard) *CachingLoader {
	l.guard = g
	return l
}

// NewCachingLoader wraps l. A nil cache passes every read through.
func NewCachingLoader(l CacheableLoader, c *DesignCache) *CachingLoader {
	return &CachingLoader{CacheableLoader: l, cache: c}
}

// Cache is the DesignCache this loader reads through, for the services that keep a model on top.
func (l *CachingLoader) Cache() *DesignCache { return l.cache }

// Design returns a copy of the design's IR, derived once per identity from the parse while its files
// are unchanged. Both are stored. A later worker under the same overlay restores the derived design.
// A worker under another overlay restores the parse and runs only the derive, which costs about a
// tenth of the parse on a large board.
func (l *CachingLoader) Design(ctx context.Context, uri mounts.URI, opts ...ReadOption) (*ir.Design, error) {
	if err := l.guard.URI(ctx, uri); err != nil {
		return nil, err
	}
	o := ReadOpts(opts...)
	derive := func(ctx context.Context) (any, error) {
		p, err := l.parse(ctx, uri, o.SymbolPaths, o.FlattenHierarchy)
		if err != nil {
			return nil, err
		}
		d := proto.Clone(p).(*ir.Design)
		defer timing.Begin(ctx, "derive.design")()
		formats.DeriveDesign(d, o.Lexicon, o.DeviceClassFor)
		if err := AttachBom(ctx, l.CacheableLoader, d, opts...); err != nil {
			return nil, err
		}
		if err := AttachBoardProject(ctx, l.CacheableLoader, d, opts...); err != nil {
			return nil, err
		}
		return d, nil
	}
	ok, key := l.key("design", uri.String(), opts)
	if !ok {
		// Options with no identity cannot key the derived design, but the parse they derive from
		// needs none, so only the derive runs again.
		v, err := derive(ctx)
		if err != nil {
			return nil, err
		}
		return v.(*ir.Design), nil
	}
	v, err := l.cache.getPersisted(ctx, key, designCodec, derive)
	if err != nil {
		return nil, err
	}
	return proto.Clone(v.(*ir.Design)).(*ir.Design), nil
}

// parse returns the design's configuration-free parse, read once per URI, symbol search path and
// hierarchy choice (agni issues 1061, 718). It is keyed on no overlay. So two projects'
// conventions, or a request's own intent, derive from one parse rather than reading the files
// again. The value is the cache's own, for Design to copy before deriving into it.
func (l *CachingLoader) parse(ctx context.Context, uri mounts.URI, symbolPaths []string, flatten bool) (*ir.Design, error) {
	key := parseKey(uri, symbolPaths, flatten)
	v, err := l.cache.getPersisted(ctx, key, designCodec, func(ctx context.Context) (any, error) {
		release, err := l.admitInput(ctx, uri)
		if err != nil {
			return nil, err
		}
		defer release()
		opts := []ReadOption{withParseOnly()}
		if len(symbolPaths) > 0 {
			opts = append(opts, WithSymbolPaths(symbolPaths))
		}
		if flatten {
			opts = append(opts, WithFlattenHierarchy())
		}
		return l.CacheableLoader.Design(ctx, uri, opts...)
	})
	if err != nil {
		return nil, err
	}
	return v.(*ir.Design), nil
}

// Geometry returns a copy of the drawing, read once per layout, symbol source and identity.
func (l *CachingLoader) Geometry(ctx context.Context, uri mounts.URI, layout string, faithfulSymbols bool, opts ...ReadOption) (*geom.SchematicGeometry, error) {
	g, kept, err := l.geometry(ctx, uri, layout, faithfulSymbols, opts...)
	if err != nil || g == nil || !kept {
		return g, err
	}
	return proto.Clone(g).(*geom.SchematicGeometry), nil
}

// KeptGeometry is Geometry without the copy, for a caller that only reads the drawing (agni issue
// 2240). The drawing is the one the cache keeps, so the caller must not change it. Drawing one sheet
// used to copy every sheet's drawing, 20 MB on Jetson's 16 sheets.
func (l *CachingLoader) KeptGeometry(ctx context.Context, uri mounts.URI, layout string, faithfulSymbols bool, opts ...ReadOption) (*geom.SchematicGeometry, error) {
	g, _, err := l.geometry(ctx, uri, layout, faithfulSymbols, opts...)
	return g, err
}

// geometry is the drawing the cache keeps, and whether it is kept. A drawing the cache cannot key is
// read fresh for this caller alone, so it needs no copy.
func (l *CachingLoader) geometry(ctx context.Context, uri mounts.URI, layout string, faithfulSymbols bool, opts ...ReadOption) (*geom.SchematicGeometry, bool, error) {
	if err := l.guard.URI(ctx, uri); err != nil {
		return nil, false, err
	}
	sym := "glyph"
	if faithfulSymbols {
		sym = "faithful"
	}
	ok, key := l.key("geometry", cacheKey(uri.String(), layout, sym), opts)
	// A viewer ingests before it asks for sheets, so the design's parse is usually kept already. Its
	// net solve then names the drawing's wires, and the geometry read skips solving them again (agni
	// issue 2136). A parse not yet kept is not read for this, since the read solves for itself.
	if p := l.keptParse(ctx, uri, opts); p != nil {
		opts = append(slices.Clone(opts), withWiresFrom(p))
	}
	if !ok {
		g, err := l.CacheableLoader.Geometry(ctx, uri, layout, faithfulSymbols, opts...)
		return g, false, err
	}
	v, err := l.cache.getPersisted(ctx, key, geometryCodec, func(ctx context.Context) (any, error) {
		return l.CacheableLoader.Geometry(ctx, uri, layout, faithfulSymbols, opts...)
	})
	if err != nil || v == nil {
		return nil, false, err
	}
	g, _ := v.(*geom.SchematicGeometry)
	return g, g != nil, nil
}

// parseKey is the cache key of uri's parse under symbolPaths and flattening.
func parseKey(uri mounts.URI, symbolPaths []string, flatten bool) string {
	parts := []string{"parse", uri.String(), strings.Join(symbolPaths, "\x01")}
	if flatten {
		parts = append(parts, "flat")
	}
	return cacheKey(parts...)
}

// keptParse is the parse of uri that the cache already holds, under the symbol paths and flattening
// opts name, or nil. It reads nothing.
func (l *CachingLoader) keptParse(ctx context.Context, uri mounts.URI, opts []ReadOption) *ir.Design {
	o := ReadOpts(opts...)
	v, ok := l.cache.peek(ctx, parseKey(uri, o.SymbolPaths, o.FlattenHierarchy))
	if !ok {
		return nil
	}
	d, _ := v.(*ir.Design)
	return d
}

// Board returns a copy of the board sidecar. A board read takes no options, so its key is the URI.
func (l *CachingLoader) Board(ctx context.Context, uri mounts.URI) (*geom.BoardGeometry, error) {
	b, err := l.board(ctx, uri)
	if err != nil || b == nil {
		return nil, err
	}
	return proto.Clone(b).(*geom.BoardGeometry), nil
}

// KeptBoard is Board without the copy, for a caller that only reads the board, and with what the read
// touched (agni issue 2129). The board is the one the cache keeps, so the caller must not change it.
// A board that cannot be kept, or no board, is (nil, nil, nil).
func (l *CachingLoader) KeptBoard(ctx context.Context, uri mounts.URI) (*geom.BoardGeometry, *formats.Touched, error) {
	if l.cache == nil {
		return nil, nil, nil
	}
	t := formats.NewTouched()
	b, err := l.board(withTouched(ctx, t), uri)
	if err != nil || b == nil || t.Len() == 0 {
		return nil, nil, err
	}
	return b, t, nil
}

// board is the board the cache keeps for uri, read or borrowed on a miss.
func (l *CachingLoader) board(ctx context.Context, uri mounts.URI) (*geom.BoardGeometry, error) {
	if err := l.guard.URI(ctx, uri); err != nil {
		return nil, err
	}
	ok, key := l.key("board", uri.String(), nil)
	if !ok {
		return l.CacheableLoader.Board(ctx, uri)
	}
	v, err := l.cache.getPersisted(ctx, key, boardCodec, func(ctx context.Context) (any, error) {
		if l.lend != nil {
			if b, t, ok := l.lend(ctx, uri); ok {
				touchedFrom(ctx).Merge(t)
				return b, nil
			}
		}
		release, err := l.admitInput(ctx, uri)
		if err != nil {
			return nil, err
		}
		defer release()
		return l.CacheableLoader.Board(ctx, uri)
	})
	if err != nil || v == nil {
		return nil, err
	}
	b, _ := v.(*geom.BoardGeometry)
	return b, nil
}

// BoardMeshes passes through to the wrapped loader's BoardMeshes, or reports every key unread when
// it has none. Meshes stay out of the DesignCache, since GetBoardMeshes keeps its own fitted sets.
func (l *CachingLoader) BoardMeshes(ctx context.Context, uri mounts.URI, keys []string) (map[string]*mesh.Mesh, map[string]string, error) {
	if err := l.guard.URI(ctx, uri); err != nil {
		return nil, nil, err
	}
	if ml, ok := l.CacheableLoader.(BoardMeshLoader); ok {
		return ml.BoardMeshes(ctx, uri, keys)
	}
	unread := map[string]string{}
	for _, k := range keys {
		unread[k] = "this server reads no model meshes"
	}
	return nil, unread, nil
}

// BoardPersisted reports whether the board read for uri is in the cache's persistent tier, so another
// process over the same files restores it rather than parsing it.
func (l *CachingLoader) BoardPersisted(uri mounts.URI) bool { return l.persisted("board", uri) }

// persisted reports whether the cache's layer read of uri, with no read options, is in its
// persistent tier.
func (l *CachingLoader) persisted(layer string, uri mounts.URI) bool {
	ok, key := l.key(layer, uri.String(), nil)
	return ok && l.cache.persisted(key)
}

func (l *CachingLoader) key(kind, what string, opts []ReadOption) (bool, string) {
	if l.cache == nil {
		return false, ""
	}
	id, ok := optsKey(opts)
	if !ok {
		return false, ""
	}
	return true, cacheKey(kind, what, id)
}

// modelNeed estimates what a model of uri holds, from its design and board as the loader reads them
// (agni issue 1972). The model holds a copy of each and its indexes over them. Both reads are kept,
// so the model's own read of them hits the cache. With no budget it reads nothing and returns 0.
func modelNeed(ctx context.Context, loader ModelLoader, uri, boardURI mounts.URI, board BoardTier, opts []ReadOption) (modelSize, error) {
	var size modelSize
	if cacheOf(loader).budget() == nil {
		return size, nil
	}
	d, err := loader.Design(ctx, uri, opts...)
	if err != nil {
		return size, ClassifyLoadErr(err)
	}
	size.design = int64(proto.Size(d))
	if board == ReadBoard {
		bg, shared, err := readOnlyBoard(ctx, loader, boardReadURI(uri, boardURI))
		if err != nil {
			return size, ClassifyLoadErr(err)
		}
		size.board, size.shared = int64(proto.Size(bg)), shared
	}
	return size, nil
}

// cacheOf is the DesignCache a service's loader reads through, or nil.
func cacheOf(l any) *DesignCache {
	if c, ok := l.(interface{ Cache() *DesignCache }); ok {
		return c.Cache()
	}
	return nil
}

// builtModel is a model and the fact bases built over it, kept together because a query asks for a
// base and a check for the model, and each is the slow half of the other's request.
type builtModel struct {
	model check.Model
	mu    sync.Mutex
	bases map[*facts.Registry]*query.Base
	// kept is whether the entry lives in the cache, where a later request with the same tiers and
	// overlay finds it. Only a kept entry stores rule results.
	kept    bool
	results ruleResults
	// bytes is what the model holds by estimate, recorded when it was built (agni issue 1972).
	bytes int64
	// boardCopy is the part of bytes that is the model's own copy of the board, for HeldByKind.
	boardCopy int64
	// sharedBoard says the model reads the board the cache keeps, with no copy of its own
	// (readOnlyBoard), so HeldByKind can size a model the budget did not.
	sharedBoard bool
	// source is the proto size of the design and board the model was built from. A fact base built
	// on the model later is sized from it.
	source int64
	// grow counts a fact base's bytes toward the cache entry that keeps the model. Nil for a model
	// no cache keeps, and while the budget is off.
	grow func(int64)
}

// heapBytes is the model's estimate when it was built, for the cache's budget. Each fact base built
// on it later grows its entry through grow.
func (b *builtModel) heapBytes() int64 { return b.bytes }

// baseFor returns base. When it builds one, it times the projection as the request's "factbase"
// stage.
func (b *builtModel) baseFor(ctx context.Context, reg *facts.Registry) *query.Base {
	b.mu.Lock()
	defer b.mu.Unlock()
	if qb, ok := b.bases[reg]; ok {
		return qb
	}
	defer timing.Begin(ctx, "factbase")()
	qb := query.NewBaseFrom(reg, b.model)
	b.bases[reg] = qb
	if b.grow != nil {
		b.grow(factbaseHeapFactor * b.source)
	}
	return qb
}

// BuildModelCached is BuildModel kept in the loader's DesignCache, keyed on the tiers and the
// overlay's identity. The model is SHARED between requests rather than copied. That is safe, because
// rules only read it and its memo (check.Memo) is built for concurrent use. Two kinds of request
// build their own model. One has an overlay that cannot identify itself. The other fetches its
// datasheet corpus over the network, where nothing here can tell that it changed.
//
// It returns the fact base too, built on first use, so a query does not spend 100ms projecting every
// relation again.
func BuildModelCached(ctx context.Context, loader ModelLoader, uri, boardURI mounts.URI, ov Overlay, serverSpecs param.ParamProvider) (check.Model, func(*facts.Registry) *query.Base, error) {
	return BuildModelCachedTier(ctx, loader, uri, boardURI, ov, serverSpecs, ReadBoard)
}

// BuildModelCachedTier is BuildModelCached with the board tier chosen by the caller. The two tiers
// are kept apart. A SkipBoard request takes a model already kept WITH the board when there is one,
// since that model answers everything the board-less one would. So a server that has run checks on
// a design builds no second model for its coverage panel (agni issues 985, 987).
func BuildModelCachedTier(ctx context.Context, loader ModelLoader, uri, boardURI mounts.URI, ov Overlay, serverSpecs param.ParamProvider, board BoardTier) (check.Model, func(*facts.Registry) *query.Base, error) {
	return buildModelCachedTier(ctx, loader, uri, boardURI, ov, serverSpecs, board, nil)
}

// buildModelCachedTier is BuildModelCachedTier with the board's parts, which a model reads in place
// of the parsed board when parts answers ok (agni issue 2302). nil reads the board.
func buildModelCachedTier(ctx context.Context, loader ModelLoader, uri, boardURI mounts.URI, ov Overlay, serverSpecs param.ParamProvider, board BoardTier, parts modelBoardParts) (check.Model, func(*facts.Registry) *query.Base, error) {
	b, err := buildModelEntry(ctx, loader, uri, boardURI, ov, serverSpecs, board, parts)
	if err != nil {
		return nil, nil, err
	}
	return b.model, func(reg *facts.Registry) *query.Base { return b.baseFor(ctx, reg) }, nil
}

// buildModelEntry is BuildModelCachedTier returning the entry itself. A check run also keeps its
// rules' results on that entry (runKept). An entry built for one request alone is marked unkept, so
// nothing is stored on it for a later request to find. parts, when not nil, gives the board as parts
// (agni issue 2302).
func buildModelEntry(ctx context.Context, loader ModelLoader, uri, boardURI mounts.URI, ov Overlay, serverSpecs param.ParamProvider, board BoardTier, parts modelBoardParts) (*builtModel, error) {
	specs := ov.SpecsOver(serverSpecs)
	opts := ov.ReadOptions()
	c := cacheOf(loader)
	id, ok := optsKey(opts)
	if c == nil || !ok || param.Fetches(specs) {
		m, _, err := buildModelTier(ctx, loader, uri, boardURI, specs, board, parts, opts...)
		if err != nil {
			return nil, err
		}
		return &builtModel{model: m, bases: map[*facts.Registry]*query.Base{}}, nil
	}
	withBoard := cacheKey("model", uri.String(), boardURI.String(), id)
	key := withBoard
	if board == SkipBoard {
		if v, ok := c.peek(ctx, withBoard); ok {
			return v.(*builtModel), nil
		}
		key = cacheKey("model", uri.String(), "", id, "noboard")
	}
	v, err := c.get(ctx, key, func(ctx context.Context) (any, error) {
		// A model over the board's parts holds no parsed board, so its size leaves the board out.
		sizeBoard := board
		if parts != nil {
			if _, _, ok, err := parts(ctx); err != nil {
				return nil, err
			} else if ok {
				sizeBoard = SkipBoard
			}
		}
		size, err := modelNeed(ctx, loader, uri, boardURI, sizeBoard, opts)
		if err != nil {
			return nil, err
		}
		need, boardCopy := size.heap()
		release, err := c.Admit(need, "building the model of "+uri.String())
		if err != nil {
			return nil, err
		}
		defer release()
		m, shared, err := buildModelTier(ctx, loader, uri, boardURI, specs, board, parts, opts...)
		if err != nil {
			return nil, err
		}
		return &builtModel{model: m, bases: map[*facts.Registry]*query.Base{}, kept: true, bytes: need, boardCopy: boardCopy, sharedBoard: shared, source: size.design + size.board}, nil
	})
	if err != nil {
		return nil, err
	}
	b := v.(*builtModel)
	b.mu.Lock()
	if b.grow == nil && c.budget() != nil {
		b.grow = func(n int64) { c.grow(key, b, n) }
	}
	b.mu.Unlock()
	return b, nil
}
