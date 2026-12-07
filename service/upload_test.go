package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// memUploads is an UploadStore in a map.
type memUploads map[string][]byte

func (m memUploads) Put(b []byte) (string, error) {
	sum := sha256.Sum256(b)
	h := "sha256:" + hex.EncodeToString(sum[:])
	m[h] = b
	return h, nil
}

func (m memUploads) Get(h string) ([]byte, bool) {
	b, ok := m[h]
	return b, ok
}

// A host that writes uploads to a store keeps no copy of them in memory, so the replica that takes a
// push holds none of the design's files past the request, and a read still finds them in the store
// (agni issue 1827).
func TestUploadsAStoreHoldsAreNotKeptInMemory(t *testing.T) {
	ctx := context.Background()
	store := memUploads{}
	projects := &ProjectResolver{Uploads: func(string, map[string][]byte) (CacheableLoader, *ProjectResolver) { return nil, nil }, Blobs: store}
	contents := []byte("(kicad_sch (version 20231120))")
	up, err := NewSnapshotService(nil, projects, nil, "").UploadBlobs(ctx, &webapi.UploadBlobsRequest{Contents: [][]byte{contents}})
	if err != nil {
		t.Fatal(err)
	}
	h := up.GetSha256()[0]
	if _, ok := store[h]; !ok {
		t.Fatalf("the store holds no %s after UploadBlobs", h)
	}
	u := projects.uploadsOf()
	u.mu.Lock()
	held, n := u.bytes, len(u.blobs)
	u.mu.Unlock()
	if held != 0 || n != 0 {
		t.Errorf("after UploadBlobs the host keeps %d blobs, %d bytes, in memory; want none, since the store holds them", n, held)
	}
	if b, ok := projects.Blob(ctx, h); !ok || string(b) != string(contents) {
		t.Errorf("Blob(%s) = %q, %v; want the uploaded contents, read from the store", h, b, ok)
	}
	u.mu.Lock()
	held, n = u.bytes, len(u.blobs)
	u.mu.Unlock()
	if held != 0 || n != 0 {
		t.Errorf("after a design's write read the blob, the host keeps %d blobs, %d bytes, in memory; want none", n, held)
	}
}
