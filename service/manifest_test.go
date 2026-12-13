package service

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/panyam/goapplib/storage/blobs"

	"github.com/panyam/agni/core/render"
	"github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// The parts sweep keeps every part a stored design's manifest names, its catalog and each part the
// catalog lists, and removes an old part nothing names (agni issue 2240). A manifest of a design the
// store no longer lists keeps nothing.
func TestThePartsSweepKeepsWhatAManifestNames(t *testing.T) {
	svc, snapName := jetsonPartsService(t)
	store := blobs.NewMemory()
	svc.WithParts(store)
	ctx := context.Background()
	_, snap, err := svc.projects.Snapshot(ctx, snapName)
	if err != nil {
		t.Fatal(err)
	}
	ref, items, err := svc.preparedCatalog(ctx, snap, boardParts{}, "")
	if err != nil {
		t.Fatal(err)
	}
	if n := len(items); n < 10 {
		t.Fatalf("the board's catalog names %d parts, want its layers' and more", n)
	}
	orphan, err := store.Put(ctx, bytes.NewReader([]byte("a part no catalog names")))
	if err != nil {
		t.Fatal(err)
	}
	manifests := NewMemoryManifests()
	m := &webapi.PartsManifest{Name: manifestName("designs/d")}
	manifestEntry(m, "board", "").Catalog = ref
	if _, err := manifests.Put(ctx, "designs/d", m, ""); err != nil {
		t.Fatal(err)
	}
	listed := []string{"designs/d"}
	referrer := PartsReferrer(manifests, func(context.Context) ([]string, error) { return listed, nil }, store)

	store.Later(48 * time.Hour)
	removed, err := store.Sweep(ctx, 24*time.Hour, referrer)
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Errorf("the sweep removed %d parts, want the one orphan", removed)
	}
	if ok, _ := store.Has(ctx, orphan); ok {
		t.Error("the orphan part is still held")
	}
	cat, err := readCatalog(ctx, store, ref, boardParts{})
	if err != nil {
		t.Fatal(err)
	}
	refs := append(boardParts{}.refs(cat), ref)
	for _, r := range refs {
		if ok, _ := store.Has(ctx, blobs.Hash(r.GetHash())); !ok {
			t.Fatalf("the sweep removed %s part %s, which the manifest names", partMessage(r), r.GetHash())
		}
	}

	listed = nil
	if removed, err = store.Sweep(ctx, 24*time.Hour, referrer); err != nil || removed != len(refs) {
		t.Errorf("with the design gone, the sweep removed %d parts (%v), want all %d its manifest named", removed, err, len(refs))
	}
}

// A manifest's inputs follow what each library holds, not only its name (agni issues 2259, 2451). A
// library whose files change keeps its name, so inputs that hashed the name alone called the old
// parts done.
func TestAManifestsInputsFollowEachLibrarysContent(t *testing.T) {
	svc := NewDesignViewService(fakeLoader{}, noNative{}, render.DefaultStyle, nil)
	rec := &webapi.Design{Libraries: []string{"libraries/house"}}
	inputs := func(hash string) string {
		snap := Snap{Packs: []*storepb.KeptRecord{{Name: "libraries/house", Hash: hash}}}
		return partInputs(svc, snap, boardParts{}, "", rec, nil)
	}
	before, same, after := inputs("sha256:aaa"), inputs("sha256:aaa"), inputs("sha256:bbb")
	if before != same {
		t.Fatalf("one library read twice gives inputs %s and %s; want the same", before, same)
	}
	if before == after {
		t.Errorf("a library whose content changed under the same name gives the same inputs %s; want new ones", before)
	}
}

// A manifest in memory is written only on the version a writer read, as one in --answers-store is
// (agni issue 2265).
func TestMemoryManifestsRefuseAStaleVersion(t *testing.T) {
	ctx := context.Background()
	s := NewMemoryManifests()
	v1, err := s.Put(ctx, "designs/d", &webapi.PartsManifest{Generation: 1}, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Put(ctx, "designs/d", &webapi.PartsManifest{Generation: 1}, ""); !errors.Is(err, ErrConflict) {
		t.Errorf("a second first write = %v; want ErrConflict", err)
	}
	if _, err := s.Put(ctx, "designs/d", &webapi.PartsManifest{Generation: 2}, v1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Put(ctx, "designs/d", &webapi.PartsManifest{Generation: 2}, v1); !errors.Is(err, ErrConflict) {
		t.Errorf("a write on a version already written past = %v; want ErrConflict", err)
	}
	m, _, err := s.Get(ctx, "designs/d")
	if err != nil || m.GetGeneration() != 2 {
		t.Errorf("Get = %v, %v; want the second write's", m, err)
	}
}
