package main

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/panyam/goapplib/storage/blobs"

	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/service"
)

// A part or an upload that a blob reference in --store names survives the server's sweeps, and one
// nothing names still goes (agni issue 2577). A pushed datasheet keeps its pages in the parts store
// designs use, and its PDF in --uploads, and no design's manifest names either. It holds on a folder
// store and on sqlite, the two backends a test can open alone (`make test-stores` adds the rest).
func TestTheSweepsKeepWhatBlobReferencesName(t *testing.T) {
	for _, backend := range []string{"file", "sqlite"} {
		t.Run(backend, func(t *testing.T) {
			ctx := context.Background()
			dir := t.TempDir()
			url := "file:///" + filepath.ToSlash(filepath.Join(dir, "store"))
			if backend == "sqlite" {
				url = "sqlite:///" + filepath.ToSlash(filepath.Join(dir, "agni.db"))
			}
			st, _, err := storeurl.Open(url, "")
			if err != nil {
				t.Fatal(err)
			}
			defer st.Close()
			parts, closeParts, err := storeurl.OpenParts(ctx, "file:///"+filepath.ToSlash(filepath.Join(dir, "answers")))
			if err != nil {
				t.Fatal(err)
			}
			defer closeParts()
			uploads, err := blobs.NewDir(filepath.Join(dir, "uploads", "blobs"))
			if err != nil {
				t.Fatal(err)
			}
			put := func(s blobs.Store, b string) blobs.Hash {
				h, err := s.Put(ctx, bytes.NewReader([]byte(b)))
				if err != nil {
					t.Fatal(err)
				}
				return h
			}
			page, orphan := put(parts, "a datasheet's page"), put(parts, "a part nothing names")
			pdf, stray := put(uploads, "%PDF- a datasheet"), put(uploads, "an upload nothing names")

			refs, err := blobRefsIn(st)
			if err != nil {
				t.Fatal(err)
			}
			owner := "datasheets/0123abcd"
			if err := refs.Put(ctx, &storepb.BlobRefs{Owner: owner, Parts: []string{string(page)}, Uploads: []string{string(pdf)}}); err != nil {
				t.Fatal(err)
			}
			if err := refs.Put(ctx, &storepb.BlobRefs{Owner: "../designs/x"}); err == nil {
				t.Error("a blob reference whose owner leaves the kind's folder was written")
			}
			all, err := refs.List(ctx)
			if err != nil || len(all) != 1 || all[0].GetOwner() != owner {
				t.Fatalf("the blob references list %v (%v), want the one for %s", all, err, owner)
			}

			noDesigns := func(context.Context) ([]string, error) { return nil, nil }
			removed, err := parts.Sweep(ctx, 0, partsReferrers(service.NewMemoryManifests(), noDesigns, parts, refs)...)
			if err != nil {
				t.Fatal(err)
			}
			if ok, _ := parts.Has(ctx, page); !ok {
				t.Error("the parts sweep removed a page a blob reference names")
			}
			if ok, _ := parts.Has(ctx, orphan); ok || removed != 1 {
				t.Errorf("the parts sweep removed %d parts and kept the orphan: %v, want the orphan gone", removed, ok)
			}
			removed, err = uploads.Sweep(ctx, 0, uploadsReferrers(nil, refs)...)
			if err != nil {
				t.Fatal(err)
			}
			if ok, _ := uploads.Has(ctx, pdf); !ok {
				t.Error("the uploads sweep removed a PDF a blob reference names")
			}
			if ok, _ := uploads.Has(ctx, stray); ok || removed != 1 {
				t.Errorf("the uploads sweep removed %d blobs and kept the stray: %v, want the stray gone", removed, ok)
			}

			// With the reference gone, the next sweeps take the page and the PDF too.
			if err := refs.Delete(ctx, owner); err != nil {
				t.Fatal(err)
			}
			if _, err := parts.Sweep(ctx, 0, partsReferrers(service.NewMemoryManifests(), noDesigns, parts, refs)...); err != nil {
				t.Fatal(err)
			}
			if _, err := uploads.Sweep(ctx, 0, uploadsReferrers(nil, refs)...); err != nil {
				t.Fatal(err)
			}
			if ok, _ := parts.Has(ctx, page); ok {
				t.Error("the parts sweep kept a page after its reference was deleted")
			}
			if ok, _ := uploads.Has(ctx, pdf); ok {
				t.Error("the uploads sweep kept a PDF after its reference was deleted")
			}
		})
	}
}
