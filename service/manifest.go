package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
	"sync"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/goapplib/storage/blobs"
	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A ManifestStore keeps each stored design's PartsManifest (agni issue 2240): for each producer and
// variant, the inputs and version its parts were made from, its state, and the catalog that names
// them. A manifest is derived, like the parts, so a host keeps it beside the parts and may lose it,
// and the Preparer makes it again on the design's next write.
type ManifestStore interface {
	// Get returns the design's manifest, or nil when the store holds none. design is
	// "designs/{design}".
	Get(ctx context.Context, design string) (*webapi.PartsManifest, error)
	// Put replaces the design's manifest.
	Put(ctx context.Context, design string, m *webapi.PartsManifest) error
}

// manifestName is the resource name of design's manifest.
func manifestName(design string) string { return design + "/partsManifest" }

// MemoryManifests is a ManifestStore in memory, for a host that keeps no --answers-store.
type MemoryManifests struct {
	mu sync.Mutex
	m  map[string][]byte
}

// NewMemoryManifests returns an empty MemoryManifests.
func NewMemoryManifests() *MemoryManifests { return &MemoryManifests{m: map[string][]byte{}} }

// Get implements ManifestStore. It answers a copy, so a caller may change it.
func (s *MemoryManifests) Get(_ context.Context, design string) (*webapi.PartsManifest, error) {
	s.mu.Lock()
	b, ok := s.m[design]
	s.mu.Unlock()
	if !ok {
		return nil, nil
	}
	m := &webapi.PartsManifest{}
	return m, proto.Unmarshal(b, m)
}

// Put implements ManifestStore.
func (s *MemoryManifests) Put(_ context.Context, design string, m *webapi.PartsManifest) error {
	b, err := proto.Marshal(m)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.m[design] = b
	s.mu.Unlock()
	return nil
}

// ManifestsIn keeps manifests in store, the BlobStore a DesignCache's persistent tier uses, under a
// key hashed from the design's name. A Get the store cannot answer, a miss included, reads as no
// manifest, since the Preparer can always make one again.
func ManifestsIn(store BlobStore) ManifestStore { return blobManifests{store} }

type blobManifests struct{ store BlobStore }

func partsManifestKey(design string) string {
	sum := sha256.Sum256([]byte("partsmanifest\x00" + design))
	return hex.EncodeToString(sum[:])
}

func (s blobManifests) Get(ctx context.Context, design string) (*webapi.PartsManifest, error) {
	b, err := s.store.Get(ctx, partsManifestKey(design))
	if err != nil {
		return nil, nil
	}
	m := &webapi.PartsManifest{}
	if err := proto.Unmarshal(b, m); err != nil {
		return nil, nil
	}
	return m, nil
}

func (s blobManifests) Put(ctx context.Context, design string, m *webapi.PartsManifest) error {
	b, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
	if err != nil {
		return err
	}
	return s.store.Put(ctx, partsManifestKey(design), b)
}

// manifestEntry is m's entry for producer and variant, added in order when m has none.
func manifestEntry(m *webapi.PartsManifest, producer, variant string) *webapi.PartsEntry {
	for _, e := range m.GetEntries() {
		if e.GetProducer() == producer && e.GetVariant() == variant {
			return e
		}
	}
	e := &webapi.PartsEntry{Producer: producer, Variant: variant}
	m.Entries = append(m.Entries, e)
	slices.SortFunc(m.Entries, func(a, b *webapi.PartsEntry) int {
		if c := strings.Compare(a.GetProducer(), b.GetProducer()); c != 0 {
			return c
		}
		return strings.Compare(a.GetVariant(), b.GetVariant())
	})
	return e
}

// partInputs hashes what p reads to make variant's parts for snap, without reading it: p's version,
// the variant, the style, the design record's config, packs and flattening, each pack's content
// hash, and for each of p's tiers the artifact it names and the hash of each of its files. It names
// artifacts rather than paths, and the record rather than the overlay's identity, since both of
// those name the folder of the revision every write makes. A tier that names no artifact of arts hashes every artifact's
// files, which is never wrong, only coarser. Two writes with the same inputs make the same parts, so
// the Preparer runs p only when they differ.
func partInputs(s *DesignViewService, snap Snap, p partProducer, variant string, rec *webapi.Design, arts []*webapi.Artifact) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%s\x00%s\x00%s\x00", p.name(), p.version(), variant, styleKey(s.styleOrDefault()))
	conf, _ := proto.MarshalOptions{Deterministic: true}.Marshal(&webapi.Design{Config: rec.GetConfig(), FlattenHierarchy: rec.GetFlattenHierarchy(), Packs: rec.GetPacks()})
	h.Write(conf)
	// A pack keeps its name when its files change, so each pack's content hash goes in too (agni issue
	// 2259). Without it a manifest called parts done that a read would make again under the new pack.
	for _, p := range snap.Packs {
		fmt.Fprintf(h, "pack\x00%s\x00%s\x00", p.GetName(), p.GetHash())
	}
	write := func(a *webapi.Artifact) {
		fmt.Fprintf(h, "%s\x00", path.Base(a.GetName()))
		for _, f := range a.GetFiles() {
			fmt.Fprintf(h, "%s\x00%s\x00", f.GetPath(), f.GetSha256())
		}
	}
	for i, uri := range p.tiers(snap) {
		fmt.Fprintf(h, "tier %d\x00", i)
		if uri.IsZero() {
			continue
		}
		if a := artifactOf(uri, arts); a != nil {
			write(a)
			continue
		}
		for _, a := range arts {
			write(a)
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// artifactOf is the artifact whose files a stored design's view serves uri from, or nil. A view lays
// a design out as {design}/{revision}/{artifact}/{path} (internal/projects.DirStore), so the third
// part of uri's path names the artifact.
func artifactOf(uri mounts.URI, arts []*webapi.Artifact) *webapi.Artifact {
	if uri.IsZero() {
		return nil
	}
	parts := strings.Split(strings.Trim(uri.Path, "/"), "/")
	if len(parts) < 3 {
		return nil
	}
	for _, a := range arts {
		if path.Base(a.GetName()) == parts[2] {
			return a
		}
	}
	return nil
}

// PartsReferrer names every part a design's manifest keeps, for a blobs.Store's Sweep over the parts
// store (agni issue 2240): each entry's catalog and every part the catalog lists. designs lists the
// stored designs, so a deleted design's manifest keeps nothing. A part a read made for a design no
// manifest names, such as one in a mounted folder, is swept once it is older than the sweep's grace,
// and the next read that needs it makes it again.
func PartsReferrer(manifests ManifestStore, designs func(ctx context.Context) ([]string, error), parts PartStore) blobs.Referrer {
	byName := map[string]partProducer{}
	for _, p := range partProducers {
		byName[p.name()] = p
	}
	return func(ctx context.Context, keep func(blobs.Hash)) error {
		names, err := designs(ctx)
		if err != nil {
			return err
		}
		for _, name := range names {
			m, err := manifests.Get(ctx, name)
			if err != nil {
				return err
			}
			for _, e := range m.GetEntries() {
				ref := e.GetCatalog()
				p := byName[e.GetProducer()]
				if ref == nil || p == nil {
					continue
				}
				keep(blobs.Hash(ref.GetHash()))
				cat, err := readCatalog(ctx, parts, ref, p)
				if err != nil {
					return fmt.Errorf("%s's %s catalog: %w", name, e.GetProducer(), err)
				}
				for _, r := range p.refs(cat) {
					keep(blobs.Hash(r.GetHash()))
				}
			}
		}
		return nil
	}
}

// readCatalog decodes p's catalog from the part ref names. A catalog the store lost names nothing,
// since the Preparer writes it again with the design's next write.
func readCatalog(ctx context.Context, parts PartStore, ref *webapi.PartRef, p partProducer) (proto.Message, error) {
	cat := p.newCatalog()
	rc, err := parts.Open(ctx, blobs.Hash(ref.GetHash()))
	if errors.Is(err, blobs.ErrNotFound) {
		return cat, nil
	}
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		return nil, err
	}
	return cat, proto.Unmarshal(b, cat)
}
