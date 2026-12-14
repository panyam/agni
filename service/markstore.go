package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"google.golang.org/protobuf/proto"
)

// MarkKind is the letter that starts a mark's id.
const MarkKind byte = 'm'

// marksSegment is the collection every mark's name starts with.
const marksSegment = "marks/"

// MarkStore keeps marks (agni issue 2397). It is a port, like ReviewStore, so the service owns no
// I/O, and cmd/agni adapts it over the store's records (C1, C13).
//
// A mark's name carries its series' key, so the store finds the mark without an index:
// "marks/{key}.{id}". The key is SeriesKey of the mark's series.
type MarkStore interface {
	// Create keeps a new mark in the series key names and returns it with its name. The store
	// assigns the id, and a taken id is drawn again.
	Create(ctx context.Context, key string, m *webapi.Mark) (*webapi.Mark, error)
	// Get returns a mark by its name. A name that names nothing is ErrNotFound.
	Get(ctx context.Context, name string) (*webapi.Mark, error)
	// List returns every mark in the series key names, ordered by name. A series with none is an
	// empty list.
	List(ctx context.Context, key string) ([]*webapi.Mark, error)
	// Update reads a mark, applies change, and writes it back if nothing wrote it in between. A write
	// in between is ErrConflict, and a mark deleted in between is ErrNotFound.
	Update(ctx context.Context, name string, change func(*webapi.Mark) error) (*webapi.Mark, error)
	// Delete removes a mark. A mark already gone is ErrNotFound.
	Delete(ctx context.Context, name string) error
}

// SeriesKey is the store's key for a series name: the first 16 hex digits of its SHA-256. A series
// name can be a mount URI with a label in it, so the store never uses the name itself as a key.
func SeriesKey(series string) string {
	h := sha256.Sum256([]byte(series))
	return hex.EncodeToString(h[:8])
}

// MarkName builds a mark's name from its series key and id, and SplitMarkName is its inverse. A
// malformed name reports false, since a name reaches a store that keys files by it.
func MarkName(key, id string) string { return marksSegment + key + "." + id }

// SplitMarkName splits a mark's name into its series key and its id.
func SplitMarkName(name string) (key, id string, ok bool) {
	rest, found := strings.CutPrefix(name, marksSegment)
	if !found {
		return "", "", false
	}
	key, id, ok = strings.Cut(rest, ".")
	if !ok || len(key) != 16 || !isHex(key) || !validNewID(id, MarkKind) {
		return "", "", false
	}
	return key, id, true
}

func isHex(s string) bool {
	for _, r := range s {
		if !strings.ContainsRune("0123456789abcdef", r) {
			return false
		}
	}
	return true
}

// validNewID reports whether id is one NewID(kind) could have drawn.
func validNewID(id string, kind byte) bool {
	if len(id) != 8 || id[0] != kind {
		return false
	}
	for _, r := range id[1:] {
		if !strings.ContainsRune(idAlphabet, r) {
			return false
		}
	}
	return true
}

// MemMarkStore keeps marks in memory, for tests and for a host whose marks end with the process.
type MemMarkStore struct {
	mu sync.Mutex
	m  map[string]*webapi.Mark
}

// NewMemMarkStore returns an empty MemMarkStore.
func NewMemMarkStore() *MemMarkStore { return &MemMarkStore{m: map[string]*webapi.Mark{}} }

var _ MarkStore = (*MemMarkStore)(nil)

// Create keeps a new mark under a fresh id.
func (s *MemMarkStore) Create(_ context.Context, key string, m *webapi.Mark) (*webapi.Mark, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := CreateWithID("", MarkKind, func(id string) error {
		name := MarkName(key, id)
		if _, taken := s.m[name]; taken {
			return fmt.Errorf("%w: %s", ErrAlreadyExists, name)
		}
		m = proto.CloneOf(m)
		m.Name = name
		s.m[name] = m
		return nil
	})
	if err != nil {
		return nil, err
	}
	return proto.CloneOf(m), nil
}

// Get returns one mark, or ErrNotFound.
func (s *MemMarkStore) Get(_ context.Context, name string) (*webapi.Mark, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.m[name]
	if !ok {
		return nil, fmt.Errorf("%w: no mark %s", ErrNotFound, name)
	}
	return proto.CloneOf(m), nil
}

// List returns the series' marks, ordered by name.
func (s *MemMarkStore) List(_ context.Context, key string) ([]*webapi.Mark, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []*webapi.Mark
	for name, m := range s.m {
		if k, _, ok := SplitMarkName(name); ok && k == key {
			out = append(out, proto.CloneOf(m))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].GetName() < out[j].GetName() })
	return out, nil
}

// Update applies change under the store's lock, so no other write can come in between.
func (s *MemMarkStore) Update(_ context.Context, name string, change func(*webapi.Mark) error) (*webapi.Mark, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.m[name]
	if !ok {
		return nil, fmt.Errorf("%w: no mark %s", ErrNotFound, name)
	}
	m = proto.CloneOf(m)
	if err := change(m); err != nil {
		return nil, err
	}
	s.m[name] = m
	return proto.CloneOf(m), nil
}

// Delete removes one mark, or answers ErrNotFound.
func (s *MemMarkStore) Delete(_ context.Context, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.m[name]; !ok {
		return fmt.Errorf("%w: no mark %s", ErrNotFound, name)
	}
	delete(s.m, name)
	return nil
}
