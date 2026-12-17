//lint:file-ignore SA1019 a record stored before agni issue 2523 may name params folders, and this exercises it.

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

// A manifest's inputs follow what each record a read config names holds, not only its name (agni
// issues 2259, 2451, 2692). A lexicon whose content changes keeps its name, so inputs that hashed the
// name alone called the old parts done.
func TestAManifestsInputsFollowEachPacksContent(t *testing.T) {
	svc := NewDesignViewService(fakeLoader{}, noNative{}, render.DefaultStyle, nil)
	rec := &webapi.Design{ReadConfig: &webapi.ReadConfig{Lexicon: "lexicons/house"}}
	inputs := func(hash string) string {
		snap := Snap{Packs: []*storepb.KeptRecord{{Name: "lexicons/house", Hash: hash}}}
		return partInputs(svc, snap, boardParts{}, "", rec, nil)
	}
	before, same, after := inputs("sha256:aaa"), inputs("sha256:aaa"), inputs("sha256:bbb")
	if before != same {
		t.Fatalf("one lexicon read twice gives inputs %s and %s; want the same", before, same)
	}
	if before == after {
		t.Errorf("a lexicon whose content changed under the same name gives the same inputs %s; want new ones", before)
	}
}

// A rule set says what to check for and changes no drawing, so it never enters a drawing's inputs
// (agni issues 2476, 2501). Its datasheet params can change a board part's class, so they enter the
// board's class layer, in the half a serve role leaves out (filesInputs).
func TestARuleSetEntersOnlyTheBoardClassLayersInputs(t *testing.T) {
	svc := NewDesignViewService(fakeLoader{}, noNative{}, render.DefaultStyle, nil)
	rec := &webapi.Design{}
	inputs := func(p partProducer, packs ...*storepb.KeptRecord) string {
		return partInputs(svc, Snap{Packs: packs}, p, "", rec, nil)
	}
	rules := func(hash string) *storepb.KeptRecord {
		return &storepb.KeptRecord{Name: "rulesets/house", Hash: hash, Config: &webapi.AnalysisConfig{RuleUris: []string{"rules"}},
			Files: []*webapi.SnapshotFile{{Path: "rules/a.dl", Sha256: hash}}}
	}
	params := func(sha string) *storepb.KeptRecord {
		return &storepb.KeptRecord{Name: "rulesets/house", Hash: "sha256:" + sha, Config: &webapi.AnalysisConfig{ParamUris: []string{"params"}, RuleUris: []string{"rules"}},
			Files: []*webapi.SnapshotFile{{Path: "params/u1.textproto", Sha256: sha}, {Path: "rules/a.dl", Sha256: "sha256:r"}}}
	}
	for _, p := range []partProducer{boardParts{}, sheetParts{}} {
		bare := inputs(p)
		for name, pack := range map[string]*storepb.KeptRecord{"no params": rules("sha256:aaa"), "rules changed": rules("sha256:bbb"), "params": params("p1"), "params changed": params("p2")} {
			if got := inputs(p, pack); got != bare {
				t.Errorf("%s: a rule set with %s gives inputs %s; want those of none, %s", p.name(), name, got, bare)
			}
		}
		if inputs(p, &storepb.KeptRecord{Name: "libraries/house", Hash: "sha256:aaa"}) == bare {
			t.Errorf("%s: a library gives the inputs of none; want it counted", p.name())
		}
	}
	classes := boardClassParts{}
	bare := inputs(classes)
	if got := inputs(classes, rules("sha256:aaa")); got != bare {
		t.Errorf("the class layer: a rule set with no params gives inputs %s; want those of none, %s", got, bare)
	}
	if a, b := inputs(classes, params("p1")), inputs(classes, params("p2")); a == bare || a == b {
		t.Errorf("the class layer: a rule set's params give inputs %s and, changed, %s, none %s; want each counted", a, b, bare)
	} else if filesInputs(a) != filesInputs(bare) {
		t.Errorf("the class layer: a rule set's params moved the files half %s from %s; want them in the corpus half alone", filesInputs(a), filesInputs(bare))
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
