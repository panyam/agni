package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/panyam/goapplib/storage/blobs"
)

// A PartStore keeps a board's parts by the SHA-256 of their bytes (agni issue 2196). It is goapplib's
// blobs.Store, so a host hands in a blobs.Dir for a folder, or a blobs.Cached for a bucket behind a
// local folder, and serves the parts from it with blobs.Handler. A part's hash is "sha256:" and 64
// lowercase hex digits, as PartRef.hash holds it.
//
// The service writes each part and a brotli copy of it, and reads a part back to answer
// GetBoardLayers, GetBoardKeys and GetBoardFeatures. It never sweeps the store: the host does, with
// the catalogs it still serves as the referrer.
type PartStore = blobs.Store

// MemoryPartStore is a PartStore in memory. A DesignViewService keeps its parts in one when its host
// names no store, as a test or an embedding with no disk does. It holds every part it is given until
// a sweep removes it, since a blobs.Store may not lose a blob, so a long-lived host hands in a
// folder instead.
type MemoryPartStore struct {
	mu    sync.Mutex
	parts map[blobs.Hash]*memPart
	held  int64
	// shift moves the store's clock forward, so a test can age what it holds.
	shift time.Duration
}

type memPart struct {
	b       []byte
	encoded map[string][]byte
	written time.Time
}

// NewMemoryPartStore returns an empty MemoryPartStore.
func NewMemoryPartStore() *MemoryPartStore {
	return &MemoryPartStore{parts: map[blobs.Hash]*memPart{}}
}

var _ PartStore = (*MemoryPartStore)(nil)

func (m *MemoryPartStore) now() time.Time { return time.Now().Add(m.shift) }

// Later ages every part the store holds by d, as if d had passed since each was written. It serves
// a test of Sweep's grace period.
func (m *MemoryPartStore) Later(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.shift += d
}

// Put reads r whole and keeps its bytes under their hash. Putting a held part again keeps the one
// copy and counts as a fresh write for Sweep.
func (m *MemoryPartStore) Put(ctx context.Context, r io.Reader) (blobs.Hash, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	h := blobs.HashOf(b)
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.parts[h]; ok {
		p.written = m.now()
		return h, nil
	}
	m.parts[h] = &memPart{b: b, written: m.now()}
	m.held += int64(len(b))
	return h, nil
}

func (m *MemoryPartStore) part(h blobs.Hash) (*memPart, error) {
	if _, err := blobs.ParseHash(string(h)); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.parts[h]
	if !ok {
		return nil, fmt.Errorf("%w: %s", blobs.ErrNotFound, h)
	}
	return p, nil
}

// Open answers the part's bytes, checked against h as they are read. The reader shares the kept
// bytes, so it costs no copy.
func (m *MemoryPartStore) Open(ctx context.Context, h blobs.Hash) (io.ReadCloser, error) {
	p, err := m.part(h)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	b := p.b
	m.mu.Unlock()
	return blobs.Verify(io.NopCloser(bytes.NewReader(b)), h), nil
}

// Has reports whether the store holds h.
func (m *MemoryPartStore) Has(ctx context.Context, h blobs.Hash) (bool, error) {
	_, err := m.part(h)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, blobs.ErrNotFound) {
		return false, nil
	}
	return false, err
}

// SignURL returns blobs.ErrUnsupported. Parts live in memory, so no bucket can answer for
// them, and blobs.Handler streams them instead of redirecting.
func (m *MemoryPartStore) SignURL(context.Context, blobs.Hash, string, blobs.SignOptions) (string, error) {
	return "", blobs.ErrUnsupported
}

// Stat answers the part's size.
func (m *MemoryPartStore) Stat(ctx context.Context, h blobs.Hash) (int64, error) {
	p, err := m.part(h)
	if err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return int64(len(p.b)), nil
}

// PutEncoded keeps r's bytes as h's copy in enc, replacing any copy in enc already there.
func (m *MemoryPartStore) PutEncoded(ctx context.Context, h blobs.Hash, enc string, r io.Reader) error {
	if err := blobs.CheckEncoding(enc); err != nil {
		return err
	}
	p, err := m.part(h)
	if err != nil {
		return err
	}
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if p.encoded == nil {
		p.encoded = map[string][]byte{}
	}
	m.held += int64(len(b) - len(p.encoded[enc]))
	p.encoded[enc] = b
	return nil
}

// OpenEncoded answers h's copy in enc and its size.
func (m *MemoryPartStore) OpenEncoded(ctx context.Context, h blobs.Hash, enc string) (io.ReadCloser, int64, error) {
	if err := blobs.CheckEncoding(enc); err != nil {
		return nil, 0, err
	}
	p, err := m.part(h)
	if err != nil {
		return nil, 0, err
	}
	m.mu.Lock()
	b, ok := p.encoded[enc]
	m.mu.Unlock()
	if !ok {
		return nil, 0, fmt.Errorf("%w: no %s copy of %s", blobs.ErrNotFound, enc, h)
	}
	return io.NopCloser(bytes.NewReader(b)), int64(len(b)), nil
}

// Sweep removes each part no referrer names that was written more than grace ago, with its copies.
func (m *MemoryPartStore) Sweep(ctx context.Context, grace time.Duration, refs ...blobs.Referrer) (int, error) {
	keep := map[blobs.Hash]bool{}
	for _, ref := range refs {
		if err := ref(ctx, func(h blobs.Hash) { keep[h] = true }); err != nil {
			return 0, err
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	cutoff := m.now().Add(-grace)
	n := 0
	for h, p := range m.parts {
		if keep[h] || p.written.After(cutoff) {
			continue
		}
		m.held -= int64(len(p.b))
		for _, c := range p.encoded {
			m.held -= int64(len(c))
		}
		delete(m.parts, h)
		n++
	}
	return n, nil
}

// Corrupt replaces h's bytes behind the store's back, for a test that the reader checks them.
func (m *MemoryPartStore) Corrupt(h blobs.Hash, b []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.parts[h]; ok {
		p.b = b
	}
}

// Count is how many parts the store holds.
func (m *MemoryPartStore) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.parts)
}

// Held is how many bytes of parts and their copies the store holds.
func (m *MemoryPartStore) Held() int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.held
}
