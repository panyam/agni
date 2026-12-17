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
	"strconv"
	"strings"
	"sync"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/goapplib/storage/blobs"
	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A ManifestStore keeps each stored design's PartsManifest (agni issue 2240): for each producer and
// variant, the inputs and version its parts were made from, its state, and the catalog that names
// them. A manifest is derived, like the parts, so a host keeps it beside the parts and may lose it,
// and the Preparer makes it again on the design's next write.
//
// A manifest is written on the version a writer read (agni issue 2265). Two servers preparing one
// design each read it, make their parts, and write it back, and only the first write lands. The
// second sees ErrConflict and leaves the design to the first. A bucket keeps the version as the
// object's ETag, and a folder as its contents' hash under goapplib's folder.WithLocks.
type ManifestStore interface {
	// Get returns the design's manifest and the version it was stored at, or nil and "" when the
	// store holds none. design is "designs/{design}".
	Get(ctx context.Context, design string) (*webapi.PartsManifest, string, error)
	// Put writes the design's manifest only while the store still holds version, "" meaning it holds
	// none, and returns the version it stored. A manifest written meanwhile is ErrConflict.
	Put(ctx context.Context, design string, m *webapi.PartsManifest, version string) (string, error)
}

// VersionedBlobStore is a BlobStore whose writes can be guarded by the version a reader saw, as
// --answers-store's are (agni issue 2265). A version is the store's own: an object's ETag in a
// bucket, a file's contents' hash in a folder.
type VersionedBlobStore interface {
	BlobStore
	// GetVersion returns key's bytes and their version, or an error a miss included.
	GetVersion(ctx context.Context, key string) ([]byte, string, error)
	// PutIfVersion writes b to key only while key is at version, "" meaning key holds nothing yet,
	// and returns the new version. A key that moved meanwhile is an error wrapping ErrConflict.
	PutIfVersion(ctx context.Context, key string, b []byte, version string) (string, error)
}

// manifestName is the resource name of design's manifest.
func manifestName(design string) string { return design + "/partsManifest" }

// MemoryManifests is a ManifestStore in memory, for a host that keeps no --answers-store. A
// manifest's version is a count of its writes.
type MemoryManifests struct {
	mu sync.Mutex
	m  map[string]memoryManifest
}

type memoryManifest struct {
	b       []byte
	version int
}

// NewMemoryManifests returns an empty MemoryManifests.
func NewMemoryManifests() *MemoryManifests { return &MemoryManifests{m: map[string]memoryManifest{}} }

// Get implements ManifestStore. It answers a copy, so a caller may change it.
func (s *MemoryManifests) Get(_ context.Context, design string) (*webapi.PartsManifest, string, error) {
	s.mu.Lock()
	e, ok := s.m[design]
	s.mu.Unlock()
	if !ok {
		return nil, "", nil
	}
	m := &webapi.PartsManifest{}
	return m, strconv.Itoa(e.version), proto.Unmarshal(e.b, m)
}

// Put implements ManifestStore.
func (s *MemoryManifests) Put(_ context.Context, design string, m *webapi.PartsManifest, version string) (string, error) {
	b, err := proto.Marshal(m)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.m[design]
	if have := map[bool]string{true: strconv.Itoa(e.version), false: ""}[ok]; have != version {
		return "", fmt.Errorf("%w: %s's parts manifest moved since it was read", ErrConflict, design)
	}
	e = memoryManifest{b: b, version: e.version + 1}
	s.m[design] = e
	return strconv.Itoa(e.version), nil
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

// Get answers no manifest for a key the store can't read, since the Preparer makes one again. A
// manifest that doesn't decode keeps its version, so the next write replaces it.
func (s blobManifests) Get(ctx context.Context, design string) (*webapi.PartsManifest, string, error) {
	var b []byte
	var version string
	var err error
	if vs, ok := s.store.(VersionedBlobStore); ok {
		b, version, err = vs.GetVersion(ctx, partsManifestKey(design))
	} else {
		b, err = s.store.Get(ctx, partsManifestKey(design))
	}
	if err != nil {
		return nil, "", nil
	}
	m := &webapi.PartsManifest{}
	if err := proto.Unmarshal(b, m); err != nil {
		return nil, version, nil
	}
	return m, version, nil
}

// Put writes on version where the store keeps versions, and replaces the manifest where it
// doesn't.
func (s blobManifests) Put(ctx context.Context, design string, m *webapi.PartsManifest, version string) (string, error) {
	b, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
	if err != nil {
		return "", err
	}
	if vs, ok := s.store.(VersionedBlobStore); ok {
		v, err := vs.PutIfVersion(ctx, partsManifestKey(design), b, version)
		if errors.Is(err, mounts.ErrConflict) {
			err = fmt.Errorf("%w: %s's parts manifest moved since it was read", ErrConflict, design)
		}
		return v, err
	}
	return "", s.store.Put(ctx, partsManifestKey(design), b)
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
	conf, _ := proto.MarshalOptions{Deterministic: true}.Marshal(&webapi.Design{Config: rec.GetConfig(), FlattenHierarchy: rec.GetFlattenHierarchy(), ReadConfig: rec.GetReadConfig()})
	h.Write(conf)
	// A pack keeps its name when its files change, so each pack's content hash goes in too (agni issue
	// 2259). Without it a manifest called parts done that a read would make again under the new pack.
	// A rule set says what to check for and changes no drawing, so it stays out. Its datasheet params
	// reach the board's class layer alone, whose corpus half names them (agni issue 2501).
	for _, p := range snap.Packs {
		if strings.HasPrefix(p.GetName(), ruleSetsKind.prefix) {
			continue
		}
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
	files := hex.EncodeToString(h.Sum(nil))
	if f, ok := p.(corpusFollower); ok {
		return files + corpusSep + f.corpusInputs(s, snap)
	}
	return files
}

// inputsCurrent reports whether a manifest entry's inputs, have, match the design's now, want. A
// serve role compares a corpusFollower's files half alone, so a corpus publish leaves it serving the
// last parts it has until ingest makes new ones, rather than refusing the design.
func inputsCurrent(p partProducer, have, want string, serving bool) bool {
	if _, ok := p.(corpusFollower); ok && serving {
		return filesInputs(have) == filesInputs(want)
	}
	return have == want
}

// ruleSetParams names a rule set's datasheet services, or is "" for a rule set that names none. A
// service's own generation says when its answers move, so its URL alone names it here. A record
// kept before agni issue 2523 may name params folders, and their files' content goes in too.
func ruleSetParams(p *storepb.KeptRecord) string {
	//lint:ignore SA1019 a record kept before agni issue 2523 may still name params folders, and the resolver refuses them by name.
	folders := p.GetConfig().GetParamUris()
	services := p.GetConfig().GetDatasheetUris()
	if len(folders) == 0 && len(services) == 0 {
		return ""
	}
	h := sha256.New()
	for _, u := range services {
		fmt.Fprintf(h, "datasheets\x00%s\x00", u)
	}
	//lint:ignore SA1019 a record kept before agni issue 2523 may still name params folders, and the resolver refuses them by name.
	params := &webapi.AnalysisConfig{ParamUris: folders}
	for _, u := range folders {
		fmt.Fprintf(h, "uri\x00%s\x00", u)
	}
	for _, f := range p.GetFiles() {
		if configNames(params, f.GetPath()) {
			fmt.Fprintf(h, "%s\x00%s\x00", f.GetPath(), f.GetSha256())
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
			m, _, err := manifests.Get(ctx, name)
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
