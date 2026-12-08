package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A client can send a design as files rather than naming files the host serves (agni issue 1061,
// step 4b). The snapshot's definition lists the files as a manifest, giving each file's path within
// the design's mount and its hash. The contents are sent separately, as blobs keyed by hash, so a
// client sends only what the host does not already hold. Each manifest is read through a host of its
// own, over those files alone, with a cache of its own. The files keep the client's own paths and
// mount name, and this host may also serve a mount of that name. A cache keys a read on its URI, so a
// shared cache would serve one upload's reads for another.

// ErrBlobsMissing reports an Ingest naming files whose contents the host does not hold. The error
// is a *BlobsMissingError, which names them.
var ErrBlobsMissing = errors.New("blobs missing")

// BlobsMissingError names the contents an Ingest needs sent. A transport sends it as a
// webapi.BlobsMissing detail. Unread names the paths an ImportDesignFiles leaves out, whose contents
// the host never asks for (agni issue 2204), and is empty for every other write.
type BlobsMissingError struct {
	Hashes []string
	Unread []string
}

func (e *BlobsMissingError) Error() string {
	return fmt.Sprintf("%d of the design's files have not been sent; send them with UploadBlobs and ingest again", len(e.Hashes))
}

func (e *BlobsMissingError) Unwrap() error { return ErrBlobsMissing }

// Detail is the error as the wire carries it.
func (e *BlobsMissingError) Detail() *webapi.BlobsMissing {
	return &webapi.BlobsMissing{Sha256: e.Hashes, Unread: e.Unread}
}

// FilesWithheldError reports a question that read a file whose contents its host was not given. The
// browser engine withholds a design's board until a question needs it (agni issue 992). Hashes are
// the withheld files' content hashes. A transport sends them as a webapi.BlobsMissing detail, the
// same shape an Ingest naming unsent files answers with, so a client sends those files and asks
// again.
type FilesWithheldError struct{ Hashes []string }

func (e *FilesWithheldError) Error() string {
	return fmt.Sprintf("%d of the design's files were held back from this engine and the question reads them; send them and ask again", len(e.Hashes))
}

// Detail is the error as the wire carries it.
func (e *FilesWithheldError) Detail() *webapi.BlobsMissing {
	return &webapi.BlobsMissing{Sha256: e.Hashes}
}

// A host reads a client's files through an UploadHost. It returns a loader over the files, keyed by
// their path within the one mount named mount, and a resolver over the projects those files declare.
// Only a host can make a file system (C13), so the host builds it. A nil UploadHost means the host
// takes no files from its clients.
type UploadHost func(mount string, files map[string][]byte) (CacheableLoader, *ProjectResolver)

// UploadStore keeps uploaded file contents by their hash, "sha256:<hex>", and outlives the process. Put stores
// b and returns its hash, writing nothing when the contents are already held. Get reports false for a
// hash it does not hold.
type UploadStore interface {
	Put(b []byte) (string, error)
	Get(hash string) ([]byte, bool)
}

// defaultUploadBytes is how much uploaded content a host keeps when UploadMaxBytes is unset.
const defaultUploadBytes = 1 << 30

// uploadCacheEntries caps the reads each upload's own cache keeps. That is one design, its drawing,
// its board and a model or two, as the browser engine's cache holds for one design.
const uploadCacheEntries = 10

// uploadHosts is how many manifests' hosts are kept for a later ingest of the same files. A snapshot
// keeps its own host however many come after it.
const uploadHosts = 16

// uploadHost is one manifest's files and what reads them.
type uploadHost struct {
	key      string
	loader   *CachingLoader
	resolver *ProjectResolver
	used     uint64
}

// uploads holds a host's blobs and the hosts built over them. The ProjectResolver that the host's
// services share holds it, as it holds the snapshots.
type uploads struct {
	mu    sync.Mutex
	blobs map[string][]byte
	order map[string]uint64 // blob -> when it was last stored or used
	bytes int64
	max   int64
	hosts map[string]*uploadHost
	tick  uint64
	disk  UploadStore
}

func (r *ProjectResolver) uploadsOf() *uploads {
	r.snapMu.Lock()
	defer r.snapMu.Unlock()
	if r.ups == nil {
		max := r.UploadMaxBytes
		if max <= 0 {
			max = defaultUploadBytes
		}
		r.ups = &uploads{blobs: map[string][]byte{}, order: map[string]uint64{}, max: max, hosts: map[string]*uploadHost{}, disk: r.Blobs}
	}
	return r.ups
}

// put stores b under its hash and answers the hash. A host with an UploadStore writes b there and
// keeps no copy in memory, since get reads it back from the store. So the replica that takes a push
// holds none of the design's files past the request (agni issue 1827). A host with none keeps b in
// memory, evicting the least recently used blobs past the limit. A blob larger than the limit is refused
// rather than evicting everything for nothing.
func (u *uploads) put(b []byte) (string, error) {
	sum := sha256.Sum256(b)
	h := "sha256:" + hex.EncodeToString(sum[:])
	u.mu.Lock()
	defer u.mu.Unlock()
	if int64(len(b)) > u.max {
		return "", fmt.Errorf("%w: a file of %d bytes is over this host's %d-byte upload limit", ErrResourceExhausted, len(b), u.max)
	}
	if u.disk != nil {
		if _, err := u.disk.Put(b); err != nil {
			return "", err
		}
		return h, nil
	}
	u.remember(h, b)
	return h, nil
}

// remember holds b in the in-memory cache under h, evicting the least recently used blobs past the
// limit. The caller holds u.mu.
func (u *uploads) remember(h string, b []byte) {
	u.tick++
	u.order[h] = u.tick
	if _, ok := u.blobs[h]; ok {
		return
	}
	u.blobs[h] = b
	u.bytes += int64(len(b))
	for u.bytes > u.max {
		var oldest string
		var at uint64
		for k, t := range u.order {
			if k != h && (oldest == "" || t < at) {
				oldest, at = k, t
			}
		}
		if oldest == "" {
			break
		}
		u.bytes -= int64(len(u.blobs[oldest]))
		delete(u.blobs, oldest)
		delete(u.order, oldest)
	}
}

// get returns the contents under h from the UploadStore when the host has one, and from the
// in-memory cache otherwise. It keeps no copy of what it reads from the store, since a design's write
// reads every file it names once, and the replica that took the write would otherwise hold them all
// (agni issue 1827). The caller holds u.mu.
func (u *uploads) get(h string) ([]byte, bool) {
	if u.disk != nil {
		return u.disk.Get(h)
	}
	b, ok := u.blobs[h]
	if ok {
		u.tick++
		u.order[h] = u.tick
	}
	return b, ok
}

// uploaded returns the host for a manifest of files in mount. It builds the host over the blobs the
// first time it is asked, and keeps it for the next ingest of the same files. A manifest naming
// contents the host does not hold is a *BlobsMissingError.
func (r *ProjectResolver) uploaded(mount string, files []*webapi.SnapshotFile) (*uploadHost, error) {
	if r.Uploads == nil {
		return nil, fmt.Errorf("%w: this host takes no files from its clients; name a design it serves", ErrInvalidArgument)
	}
	var total int64
	seen := map[string]bool{}
	for _, f := range files {
		// A path is taken as the client wrote it only when it is already clean and does not leave the
		// mount, so two spellings of one file cannot both be listed.
		if a, err := mounts.NewURI(mount, f.GetPath()); err != nil || a.Path != f.GetPath() || f.GetPath() == "" {
			return nil, fmt.Errorf("%w: %q is not a clean path within a mount", ErrInvalidPath, f.GetPath())
		}
		if seen[f.GetPath()] {
			return nil, fmt.Errorf("%w: %q is listed twice", ErrInvalidArgument, f.GetPath())
		}
		if !strings.HasPrefix(f.GetSha256(), "sha256:") {
			return nil, fmt.Errorf("%w: %q has no sha256", ErrInvalidArgument, f.GetPath())
		}
		seen[f.GetPath()] = true
		total += f.GetSize()
	}
	if limit := r.designFilesMax(); total > limit {
		return nil, fmt.Errorf("%w: the design's files are %d bytes, over the %d a design sent as files may be (--design-files-max-bytes)", ErrInvalidArgument, total, limit)
	}
	key := manifestKey(mount, files)
	u := r.uploadsOf()
	u.mu.Lock()
	defer u.mu.Unlock()
	u.tick++
	if h, ok := u.hosts[key]; ok {
		h.used = u.tick
		return h, nil
	}
	contents := map[string][]byte{}
	var missing []string
	for _, f := range files {
		b, ok := u.get(f.GetSha256())
		if !ok {
			missing = append(missing, f.GetSha256())
			continue
		}
		contents[f.GetPath()] = b
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return nil, &BlobsMissingError{Hashes: slicesCompact(missing)}
	}
	loader, resolver := r.Uploads(mount, contents)
	h := &uploadHost{key: key, loader: NewCachingLoader(loader, NewDesignCache(uploadCacheEntries).ShareBudget(r.Cache)), resolver: resolver, used: u.tick}
	u.hosts[key] = h
	for len(u.hosts) > uploadHosts {
		var oldest string
		var at uint64
		for k, v := range u.hosts {
			if oldest == "" || v.used < at {
				oldest, at = k, v.used
			}
		}
		delete(u.hosts, oldest)
	}
	return h, nil
}

// manifestKey identifies a manifest by its mount and every path and hash in it.
func manifestKey(mount string, files []*webapi.SnapshotFile) string {
	lines := make([]string, 0, len(files))
	for _, f := range files {
		lines = append(lines, f.GetPath()+"\x00"+f.GetSha256())
	}
	sort.Strings(lines)
	h := sha256.Sum256([]byte(mount + "\x01" + strings.Join(lines, "\x01")))
	return hex.EncodeToString(h[:])
}

func slicesCompact(s []string) []string {
	out := s[:0]
	for i, v := range s {
		if i == 0 || v != s[i-1] {
			out = append(out, v)
		}
	}
	return out
}

// UploadBlobs stores the contents of a design's files a client sends, keyed by their SHA-256, and
// answers each one's hash.
func (s *SnapshotService) UploadBlobs(ctx context.Context, req *webapi.UploadBlobsRequest) (*webapi.UploadBlobsResponse, error) {
	if s.projects.Uploads == nil {
		return nil, fmt.Errorf("%w: this host takes no files from its clients", ErrInvalidArgument)
	}
	u := s.projects.uploadsOf()
	resp := &webapi.UploadBlobsResponse{}
	for _, b := range req.GetContents() {
		h, err := u.put(b)
		if err != nil {
			return nil, err
		}
		resp.Sha256 = append(resp.Sha256, h)
	}
	return resp, nil
}

// Blob returns an uploaded file's contents by hash, "sha256:<hex>", for a DesignService writing a
// design from a manifest (agni issue 1694). A hash this host does not hold answers ok=false.
func (r *ProjectResolver) Blob(_ context.Context, hash string) ([]byte, bool) {
	u := r.uploadsOf()
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.get(hash)
}
