package service_test

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/protobuf/types/known/fieldmaskpb"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

const houseDraft = "libraries/house/drafts/d"

// sectionsOver is the three section services over library house, which maps a BOM by Ref and MPN and
// has assignments a and b.
func sectionsOver(t *testing.T) (*service.BomMappingService, *service.LibraryAssignmentService, *service.LibraryKeyService, *service.PackDraftService, *service.LibraryService) {
	t.Helper()
	drafts, libs, _ := draftsOver(t)
	ctx := context.Background()
	if _, err := libs.UpdateLibrary(ctx, &webapi.UpdateLibraryRequest{Library: &webapi.Library{Name: "libraries/house", Config: &webapi.LibraryConfig{
		Bom:     &configpb.BomMapping{RefDesColumn: "Ref", MpnColumn: "MPN"},
		Lexicon: mustLibrary(t, libs).GetConfig().GetLexicon(),
	}}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"config"}}}); err != nil {
		t.Fatal(err)
	}
	bom, assigns, keys, _ := service.NewLibrarySectionServices(drafts)
	return bom, assigns, keys, drafts, libs
}

func mustLibrary(t *testing.T, libs *service.LibraryService) *webapi.Library {
	t.Helper()
	l, err := libs.GetLibrary(context.Background(), &webapi.GetLibraryRequest{Name: "libraries/house"})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// A section write goes into the draft it names, making the draft on the first write, and leaves the
// library alone. Reading through the draft shows the write, and committing the draft makes it the
// library's next version.
func TestSectionWritesGoIntoADraftAndCommit(t *testing.T) {
	ctx := context.Background()
	bom, assigns, keys, drafts, libs := sectionsOver(t)
	before := mustLibrary(t, libs).GetHash()

	got, err := bom.UpdateBomMapping(ctx, &webapi.UpdateBomMappingRequest{
		BomMapping: &webapi.LibraryBomMapping{Name: "libraries/house/bomMapping", Mapping: &configpb.BomMapping{QuantityColumn: "Qty"}},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"mapping.quantity_column"}}, Draft: houseDraft,
	})
	if err != nil {
		t.Fatal(err)
	}
	if m := got.GetMapping(); m.GetQuantityColumn() != "Qty" || m.GetMpnColumn() != "MPN" || m.GetRefDesColumn() != "Ref" {
		t.Errorf("after the masked update the mapping is %v, want Ref, MPN and Qty", m)
	}
	if _, err := keys.CreateLibraryKey(ctx, &webapi.CreateLibraryKeyRequest{Parent: "libraries/house", KeyId: "bus", Key: &webapi.LibraryKey{Spec: &configpb.KeySpec{Type: "string"}}, Draft: houseDraft}); err != nil {
		t.Fatal(err)
	}
	a, err := assigns.CreateLibraryAssignment(ctx, &webapi.CreateLibraryAssignmentRequest{Parent: "libraries/house", AssignmentId: "i2c",
		Assignment: &webapi.LibraryAssignment{Assignment: &configpb.Assignment{NameIs: "SDA", Sets: map[string]string{"bus": "i2c"}}}, Draft: houseDraft})
	if err != nil {
		t.Fatal(err)
	}
	if a.GetName() != "libraries/house/assignments/i2c" || a.GetAssignment().GetName() != "i2c" {
		t.Errorf("created %s named %q in the lexicon, want libraries/house/assignments/i2c named i2c", a.GetName(), a.GetAssignment().GetName())
	}

	if lib := mustLibrary(t, libs); lib.GetHash() != before || lib.GetConfig().GetBom().GetQuantityColumn() != "" {
		t.Errorf("before the commit the library moved to %s with quantity column %q", lib.GetHash(), lib.GetConfig().GetBom().GetQuantityColumn())
	}
	d, err := drafts.GetPackDraft(ctx, &webapi.GetPackDraftRequest{Name: houseDraft})
	if err != nil || len(d.GetOperations()) != 3 || d.GetBaseHash() != before {
		t.Fatalf("draft = %d operations on base %s (%v), want 3 on %s", len(d.GetOperations()), d.GetBaseHash(), err, before)
	}
	list, err := assigns.ListLibraryAssignments(ctx, &webapi.ListLibraryAssignmentsRequest{Parent: "libraries/house", Draft: houseDraft})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(list.GetAssignments()); n != 3 || list.GetAssignments()[2].GetName() != "libraries/house/assignments/i2c" {
		t.Errorf("through the draft the list has %d assignments, want a, b and i2c last", n)
	}
	if plain, _ := assigns.ListLibraryAssignments(ctx, &webapi.ListLibraryAssignmentsRequest{Parent: "libraries/house"}); len(plain.GetAssignments()) != 2 {
		t.Errorf("without the draft the list has %d assignments, want 2", len(plain.GetAssignments()))
	}

	if _, err := drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: houseDraft}); err != nil {
		t.Fatal(err)
	}
	m, err := bom.GetBomMapping(ctx, &webapi.GetBomMappingRequest{Name: "libraries/house/bomMapping"})
	if err != nil || m.GetMapping().GetQuantityColumn() != "Qty" {
		t.Errorf("after the commit the quantity column is %q (%v), want Qty", m.GetMapping().GetQuantityColumn(), err)
	}
	if k, err := keys.GetLibraryKey(ctx, &webapi.GetLibraryKeyRequest{Name: "libraries/house/keys/bus"}); err != nil || k.GetSpec().GetType() != "string" {
		t.Errorf("after the commit key bus = %v (%v), want a string key", k, err)
	}
}

// Create refuses an entry the draft's library has, Update and Delete refuse one it lacks, and
// allow_missing makes an update add one.
func TestSectionWritesNameTheEntryTheyMiss(t *testing.T) {
	ctx := context.Background()
	_, assigns, keys, _, _ := sectionsOver(t)
	_, err := assigns.CreateLibraryAssignment(ctx, &webapi.CreateLibraryAssignmentRequest{Parent: "libraries/house", AssignmentId: "a",
		Assignment: &webapi.LibraryAssignment{Assignment: &configpb.Assignment{Match: []string{"^X_"}}}, Draft: houseDraft})
	if !errors.Is(err, service.ErrAlreadyExists) {
		t.Errorf("creating assignment a again = %v, want already exists", err)
	}
	_, err = assigns.UpdateLibraryAssignment(ctx, &webapi.UpdateLibraryAssignmentRequest{
		Assignment: &webapi.LibraryAssignment{Name: "libraries/house/assignments/zz", Assignment: &configpb.Assignment{Match: []string{"^Z_"}}}, Draft: houseDraft})
	if !errors.Is(err, service.ErrNotFound) {
		t.Errorf("updating a missing assignment = %v, want not found", err)
	}
	if _, err := assigns.DeleteLibraryAssignment(ctx, &webapi.DeleteLibraryAssignmentRequest{Name: "libraries/house/assignments/zz", Draft: houseDraft}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("deleting a missing assignment = %v, want not found", err)
	}
	if _, err := keys.DeleteLibraryKey(ctx, &webapi.DeleteLibraryKeyRequest{Name: "libraries/house/keys/zz", Draft: houseDraft}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("deleting a missing key = %v, want not found", err)
	}
	up, err := assigns.UpdateLibraryAssignment(ctx, &webapi.UpdateLibraryAssignmentRequest{
		Assignment: &webapi.LibraryAssignment{Name: "libraries/house/assignments/zz", Assignment: &configpb.Assignment{Match: []string{"^Z_"}, Sets: map[string]string{"role": "rail"}}},
		Draft:      houseDraft, AllowMissing: true})
	if err != nil || up.GetAssignment().GetName() != "zz" {
		t.Errorf("updating zz with allow_missing = %v (%v), want it added", up, err)
	}
	masked, err := assigns.UpdateLibraryAssignment(ctx, &webapi.UpdateLibraryAssignmentRequest{
		Assignment: &webapi.LibraryAssignment{Name: "libraries/house/assignments/a", Assignment: &configpb.Assignment{Match: []string{"^AX_"}}},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"assignment.match"}}, Draft: houseDraft})
	if err != nil || masked.GetAssignment().GetMatch()[0] != "^AX_" || masked.GetAssignment().GetSets()["role"] != "rail" {
		t.Errorf("a masked update of a's match = %v (%v), want ^AX_ with role=rail kept", masked, err)
	}
	if _, err := assigns.UpdateLibraryAssignment(ctx, &webapi.UpdateLibraryAssignmentRequest{
		Assignment: &webapi.LibraryAssignment{Name: "libraries/house/assignments/a"}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"assignment.nope"}}, Draft: houseDraft}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a mask naming no field = %v, want invalid argument", err)
	}
}

// A write must name a draft of the same library, and a read through a draft of another library is
// refused.
func TestSectionWritesNeedTheirLibrarysDraft(t *testing.T) {
	ctx := context.Background()
	bom, _, keys, _, _ := sectionsOver(t)
	in := &webapi.LibraryBomMapping{Name: "libraries/house/bomMapping", Mapping: &configpb.BomMapping{RefDesColumn: "Ref"}}
	if _, err := bom.UpdateBomMapping(ctx, &webapi.UpdateBomMappingRequest{BomMapping: in}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a write with no draft = %v, want invalid argument", err)
	}
	if _, err := bom.UpdateBomMapping(ctx, &webapi.UpdateBomMappingRequest{BomMapping: in, Draft: "libraries/other/drafts/d"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a write into another library's draft = %v, want invalid argument", err)
	}
	if _, err := keys.ListLibraryKeys(ctx, &webapi.ListLibraryKeysRequest{Parent: "libraries/house", Draft: "rulesets/r/drafts/d"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a read through a rule set's draft = %v, want invalid argument", err)
	}
}

// A batch applies in order, so a later request reads an earlier one, and one bad request leaves the
// draft as it was.
func TestABatchAppliesWholeOrNotAtAll(t *testing.T) {
	ctx := context.Background()
	_, _, keys, drafts, _ := sectionsOver(t)
	put := func(id, typ string, allow bool) *webapi.UpdateLibraryKeyRequest {
		return &webapi.UpdateLibraryKeyRequest{Key: &webapi.LibraryKey{Name: "libraries/house/keys/" + id, Spec: &configpb.KeySpec{Type: typ}}, AllowMissing: allow}
	}
	got, err := keys.BatchUpdateLibraryKeys(ctx, &webapi.BatchUpdateLibraryKeysRequest{Parent: "libraries/house", Draft: houseDraft,
		Requests: []*webapi.UpdateLibraryKeyRequest{put("bus", "string", true), put("bus", "string", false), put("speed", "string", true)}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.GetKeys()) != 3 {
		t.Errorf("the batch answered %d keys, want 3", len(got.GetKeys()))
	}
	_, err = keys.BatchUpdateLibraryKeys(ctx, &webapi.BatchUpdateLibraryKeysRequest{Parent: "libraries/house", Draft: houseDraft,
		Requests: []*webapi.UpdateLibraryKeyRequest{put("width", "string", true), put("missing", "string", false)}})
	if !errors.Is(err, service.ErrNotFound) {
		t.Errorf("a batch with a missing key = %v, want not found", err)
	}
	d, _ := drafts.GetPackDraft(ctx, &webapi.GetPackDraftRequest{Name: houseDraft})
	if n := len(d.GetOperations()); n != 3 {
		t.Errorf("after the refused batch the draft has %d operations, want the first batch's 3", n)
	}
	b, err := keys.BatchGetLibraryKeys(ctx, &webapi.BatchGetLibraryKeysRequest{Parent: "libraries/house", Draft: houseDraft, Names: []string{"libraries/house/keys/speed", "libraries/house/keys/bus"}})
	if err != nil || len(b.GetKeys()) != 2 || b.GetKeys()[0].GetName() != "libraries/house/keys/speed" {
		t.Errorf("BatchGetLibraryKeys = %v (%v), want speed then bus", b, err)
	}
	if _, err := keys.BatchGetLibraryKeys(ctx, &webapi.BatchGetLibraryKeysRequest{Parent: "libraries/house", Names: []string{"libraries/house/keys/bus"}}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("BatchGetLibraryKeys without the draft = %v, want bus not found", err)
	}
}

// A draft that changes the BOM mapping stops at commit when someone else changed the mapping since
// the draft was made, as an assignment's does.
func TestABomMappingConflictNamesIt(t *testing.T) {
	ctx := context.Background()
	bom, _, _, drafts, _ := sectionsOver(t)
	set := func(draft, col string) {
		t.Helper()
		if _, err := bom.UpdateBomMapping(ctx, &webapi.UpdateBomMappingRequest{BomMapping: &webapi.LibraryBomMapping{Name: "libraries/house/bomMapping", Mapping: &configpb.BomMapping{QuantityColumn: col}},
			UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"mapping.quantity_column"}}, Draft: draft}); err != nil {
			t.Fatal(err)
		}
	}
	set("libraries/house/drafts/one", "Qty")
	set("libraries/house/drafts/two", "Count")
	if _, err := drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: "libraries/house/drafts/one"}); err != nil {
		t.Fatal(err)
	}
	_, err := drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: "libraries/house/drafts/two"})
	if !errors.Is(err, service.ErrFailedPrecondition) {
		t.Errorf("the second BOM mapping draft = %v, want a failed precondition", err)
	}
}

// An empty mapping written whole leaves the library mapping no BOM, rather than an empty one.
func TestAnEmptyBomMappingClearsIt(t *testing.T) {
	ctx := context.Background()
	bom, _, _, drafts, libs := sectionsOver(t)
	if _, err := bom.UpdateBomMapping(ctx, &webapi.UpdateBomMappingRequest{BomMapping: &webapi.LibraryBomMapping{Name: "libraries/house/bomMapping"}, Draft: houseDraft}); err != nil {
		t.Fatal(err)
	}
	if _, err := drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: houseDraft}); err != nil {
		t.Fatal(err)
	}
	if m := mustLibrary(t, libs).GetConfig().GetBom(); m != nil {
		t.Errorf("after an empty mapping the library maps %v, want no BOM", m)
	}
}
