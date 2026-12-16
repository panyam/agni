package service_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

func (s sections) lexiconHash(t *testing.T) string {
	t.Helper()
	l, err := s.lex.GetLexicon(context.Background(), &webapi.GetLexiconRequest{Name: "lexicons/house"})
	if err != nil {
		t.Fatal(err)
	}
	return l.GetHash()
}

// A key and an assignment go into the lexicon's draft, making the draft on the first write, and
// leave the lexicon alone. Reading through the draft shows them, and committing the draft makes them
// the lexicon's next version (agni issues 2638, 2677).
func TestALexiconWriteGoesIntoADraftAndCommits(t *testing.T) {
	ctx := context.Background()
	s := sectionsOver(t)
	before := s.lexiconHash(t)
	if _, err := s.lex.CreateLexiconKey(ctx, &webapi.CreateLexiconKeyRequest{Parent: "lexicons/house", KeyId: "bus", Key: &webapi.LexiconKey{Spec: &configpb.KeySpec{Type: "string"}}, Draft: lexDraft}); err != nil {
		t.Fatal(err)
	}
	a, err := s.lex.CreateLexiconAssignment(ctx, &webapi.CreateLexiconAssignmentRequest{Parent: "lexicons/house", AssignmentId: "i2c",
		Assignment: &webapi.LexiconAssignment{Assignment: &configpb.Assignment{NameIs: "SDA", Sets: map[string]string{"bus": "i2c"}}}, Draft: lexDraft})
	if err != nil {
		t.Fatal(err)
	}
	if a.GetName() != "lexicons/house/assignments/i2c" || a.GetAssignment().GetName() != "i2c" {
		t.Errorf("created %s named %q, want lexicons/house/assignments/i2c named i2c", a.GetName(), a.GetAssignment().GetName())
	}
	if got := s.lexiconHash(t); got != before {
		t.Errorf("before the commit the lexicon moved to %s", got)
	}
	d, err := s.drafts.GetPackDraft(ctx, &webapi.GetPackDraftRequest{Name: lexDraft})
	if err != nil || len(d.GetOperations()) != 2 || d.GetBaseHash() != before {
		t.Fatalf("draft = %d operations on base %s (%v), want 2 on %s", len(d.GetOperations()), d.GetBaseHash(), err, before)
	}
	list, err := s.lex.ListLexiconAssignments(ctx, &webapi.ListLexiconAssignmentsRequest{Parent: "lexicons/house", Draft: lexDraft})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(list.GetAssignments()); n != 3 || list.GetAssignments()[2].GetName() != "lexicons/house/assignments/i2c" {
		t.Errorf("through the draft the list has %d assignments, want a, b and i2c last", n)
	}
	if plain, _ := s.lex.ListLexiconAssignments(ctx, &webapi.ListLexiconAssignmentsRequest{Parent: "lexicons/house"}); len(plain.GetAssignments()) != 2 {
		t.Errorf("without the draft the list has %d assignments, want 2", len(plain.GetAssignments()))
	}
	if _, err := s.drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: lexDraft}); err != nil {
		t.Fatal(err)
	}
	if k, err := s.lex.GetLexiconKey(ctx, &webapi.GetLexiconKeyRequest{Name: "lexicons/house/keys/bus"}); err != nil || k.GetSpec().GetType() != "string" {
		t.Errorf("after the commit key bus = %v (%v), want a string key", k, err)
	}
}

// A masked update of a BOM mapping goes into its draft, keeps the fields it does not name, and
// becomes the mapping's next version when the draft commits.
func TestABomMappingWriteGoesIntoADraftAndCommits(t *testing.T) {
	ctx := context.Background()
	s := sectionsOver(t)
	got, err := s.bom.UpdateBomMapping(ctx, &webapi.UpdateBomMappingRequest{
		BomMapping: &webapi.BomMapping{Name: "bomMappings/house", Mapping: &configpb.BomMapping{QuantityColumn: "Qty"}},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"mapping.quantity_column"}}, Draft: bomDraft,
	})
	if err != nil {
		t.Fatal(err)
	}
	if m := got.GetMapping(); m.GetQuantityColumn() != "Qty" || m.GetMpnColumn() != "MPN" || m.GetRefDesColumn() != "Ref" {
		t.Errorf("after the masked update the mapping is %v, want Ref, MPN and Qty", m)
	}
	if m, err := s.bom.GetBomMapping(ctx, &webapi.GetBomMappingRequest{Name: "bomMappings/house"}); err != nil || m.GetMapping().GetQuantityColumn() != "" {
		t.Errorf("before the commit the mapping is %v (%v), want no quantity column", m.GetMapping(), err)
	}
	if _, err := s.drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: bomDraft}); err != nil {
		t.Fatal(err)
	}
	if m, err := s.bom.GetBomMapping(ctx, &webapi.GetBomMappingRequest{Name: "bomMappings/house"}); err != nil || m.GetMapping().GetQuantityColumn() != "Qty" {
		t.Errorf("after the commit the quantity column is %q (%v), want Qty", m.GetMapping().GetQuantityColumn(), err)
	}
}

// Create refuses an entry the lexicon has, Update and Delete refuse one it lacks, allow_missing makes
// an update add one, and a masked update keeps the fields it does not name.
func TestLexiconWritesNameTheEntryTheyMiss(t *testing.T) {
	ctx := context.Background()
	s := sectionsOver(t)
	_, err := s.lex.CreateLexiconAssignment(ctx, &webapi.CreateLexiconAssignmentRequest{Parent: "lexicons/house", AssignmentId: "a",
		Assignment: &webapi.LexiconAssignment{Assignment: &configpb.Assignment{Match: []string{"^X_"}}}, Draft: lexDraft})
	if !errors.Is(err, service.ErrAlreadyExists) {
		t.Errorf("creating assignment a again = %v, want already exists", err)
	}
	_, err = s.lex.UpdateLexiconAssignment(ctx, &webapi.UpdateLexiconAssignmentRequest{
		Assignment: &webapi.LexiconAssignment{Name: "lexicons/house/assignments/zz", Assignment: &configpb.Assignment{Match: []string{"^Z_"}}}, Draft: lexDraft})
	if !errors.Is(err, service.ErrNotFound) {
		t.Errorf("updating a missing assignment = %v, want not found", err)
	}
	if _, err := s.lex.DeleteLexiconAssignment(ctx, &webapi.DeleteLexiconAssignmentRequest{Name: "lexicons/house/assignments/zz", Draft: lexDraft}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("deleting a missing assignment = %v, want not found", err)
	}
	if _, err := s.lex.DeleteLexiconKey(ctx, &webapi.DeleteLexiconKeyRequest{Name: "lexicons/house/keys/zz", Draft: lexDraft}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("deleting a missing key = %v, want not found", err)
	}
	up, err := s.lex.UpdateLexiconAssignment(ctx, &webapi.UpdateLexiconAssignmentRequest{
		Assignment: &webapi.LexiconAssignment{Name: "lexicons/house/assignments/zz", Assignment: &configpb.Assignment{Match: []string{"^Z_"}, Sets: map[string]string{"role": "rail"}}},
		Draft:      lexDraft, AllowMissing: true})
	if err != nil || up.GetAssignment().GetName() != "zz" {
		t.Errorf("updating zz with allow_missing = %v (%v), want it added", up, err)
	}
	masked, err := s.lex.UpdateLexiconAssignment(ctx, &webapi.UpdateLexiconAssignmentRequest{
		Assignment: &webapi.LexiconAssignment{Name: "lexicons/house/assignments/a", Assignment: &configpb.Assignment{Match: []string{"^AX_"}}},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"assignment.match"}}, Draft: lexDraft})
	if err != nil || masked.GetAssignment().GetMatch()[0] != "^AX_" || masked.GetAssignment().GetSets()["role"] != "rail" {
		t.Errorf("a masked update of a's match = %v (%v), want ^AX_ with role=rail kept", masked, err)
	}
	if _, err := s.lex.UpdateLexiconAssignment(ctx, &webapi.UpdateLexiconAssignmentRequest{
		Assignment: &webapi.LexiconAssignment{Name: "lexicons/house/assignments/a"}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"assignment.nope"}}, Draft: lexDraft}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a mask naming no field = %v, want invalid argument", err)
	}
}

// A write must name a draft of its own resource, a draft of one kind takes no other kind's
// operation, and a read through another resource's draft is refused.
func TestSectionWritesNeedTheirOwnDraft(t *testing.T) {
	ctx := context.Background()
	s := sectionsOver(t)
	in := &webapi.BomMapping{Name: "bomMappings/house", Mapping: &configpb.BomMapping{RefDesColumn: "Ref"}}
	if _, err := s.bom.UpdateBomMapping(ctx, &webapi.UpdateBomMappingRequest{BomMapping: in}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a write with no draft = %v, want invalid argument", err)
	}
	if _, err := s.bom.UpdateBomMapping(ctx, &webapi.UpdateBomMappingRequest{BomMapping: in, Draft: "bomMappings/other/drafts/d"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a write into another mapping's draft = %v, want invalid argument", err)
	}
	if _, err := s.lex.ListLexiconKeys(ctx, &webapi.ListLexiconKeysRequest{Parent: "lexicons/house", Draft: "rulesets/r/drafts/d"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a read through a rule set's draft = %v, want invalid argument", err)
	}
	put := &webapi.PackOperation{Op: &webapi.PackOperation_PutBomMapping{PutBomMapping: &configpb.BomMapping{RefDesColumn: "Ref"}}}
	if _, err := s.drafts.CreatePackDraft(ctx, &webapi.CreatePackDraftRequest{Parent: "lexicons/house", DraftId: "x", Draft: &webapi.PackDraft{Operations: []*webapi.PackOperation{put}}}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a lexicon's draft holding a BOM mapping = %v, want invalid argument", err)
	}
}

// A batch applies in order, so a later request reads an earlier one, and one bad request leaves the
// draft as it was.
func TestABatchAppliesWholeOrNotAtAll(t *testing.T) {
	ctx := context.Background()
	s := sectionsOver(t)
	put := func(id, typ string, allow bool) *webapi.UpdateLexiconKeyRequest {
		return &webapi.UpdateLexiconKeyRequest{Key: &webapi.LexiconKey{Name: "lexicons/house/keys/" + id, Spec: &configpb.KeySpec{Type: typ}}, AllowMissing: allow}
	}
	got, err := s.lex.BatchUpdateLexiconKeys(ctx, &webapi.BatchUpdateLexiconKeysRequest{Parent: "lexicons/house", Draft: lexDraft,
		Requests: []*webapi.UpdateLexiconKeyRequest{put("bus", "string", true), put("bus", "string", false), put("speed", "string", true)}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.GetKeys()) != 3 {
		t.Errorf("the batch answered %d keys, want 3", len(got.GetKeys()))
	}
	_, err = s.lex.BatchUpdateLexiconKeys(ctx, &webapi.BatchUpdateLexiconKeysRequest{Parent: "lexicons/house", Draft: lexDraft,
		Requests: []*webapi.UpdateLexiconKeyRequest{put("width", "string", true), put("missing", "string", false)}})
	if !errors.Is(err, service.ErrNotFound) {
		t.Errorf("a batch with a missing key = %v, want not found", err)
	}
	d, _ := s.drafts.GetPackDraft(ctx, &webapi.GetPackDraftRequest{Name: lexDraft})
	if n := len(d.GetOperations()); n != 3 {
		t.Errorf("after the refused batch the draft has %d operations, want the first batch's 3", n)
	}
	b, err := s.lex.BatchGetLexiconKeys(ctx, &webapi.BatchGetLexiconKeysRequest{Parent: "lexicons/house", Draft: lexDraft, Names: []string{"lexicons/house/keys/speed", "lexicons/house/keys/bus"}})
	if err != nil || len(b.GetKeys()) != 2 || b.GetKeys()[0].GetName() != "lexicons/house/keys/speed" {
		t.Errorf("BatchGetLexiconKeys = %v (%v), want speed then bus", b, err)
	}
	if _, err := s.lex.BatchGetLexiconKeys(ctx, &webapi.BatchGetLexiconKeysRequest{Parent: "lexicons/house", Names: []string{"lexicons/house/keys/bus"}}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("BatchGetLexiconKeys without the draft = %v, want bus not found", err)
	}
}

// A draft that changes a BOM mapping stops at commit when someone else changed the mapping since the
// draft was made.
func TestABomMappingConflictNamesIt(t *testing.T) {
	ctx := context.Background()
	s := sectionsOver(t)
	set := func(draft, col string) {
		t.Helper()
		if _, err := s.bom.UpdateBomMapping(ctx, &webapi.UpdateBomMappingRequest{BomMapping: &webapi.BomMapping{Name: "bomMappings/house", Mapping: &configpb.BomMapping{QuantityColumn: col}},
			UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"mapping.quantity_column"}}, Draft: draft}); err != nil {
			t.Fatal(err)
		}
	}
	set("bomMappings/house/drafts/one", "Qty")
	set("bomMappings/house/drafts/two", "Count")
	if _, err := s.drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: "bomMappings/house/drafts/one"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: "bomMappings/house/drafts/two"}); !errors.Is(err, service.ErrFailedPrecondition) {
		t.Errorf("the second BOM mapping draft = %v, want a failed precondition", err)
	}
}

// An empty mapping written whole leaves the mapping reading no column.
func TestAnEmptyBomMappingClearsIt(t *testing.T) {
	ctx := context.Background()
	s := sectionsOver(t)
	if _, err := s.bom.UpdateBomMapping(ctx, &webapi.UpdateBomMappingRequest{BomMapping: &webapi.BomMapping{Name: "bomMappings/house"}, Draft: bomDraft}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: bomDraft}); err != nil {
		t.Fatal(err)
	}
	if m, err := s.bom.GetBomMapping(ctx, &webapi.GetBomMappingRequest{Name: "bomMappings/house"}); err != nil || proto.Size(m.GetMapping()) != 0 {
		t.Errorf("after an empty mapping the mapping is %v (%v), want no column", m.GetMapping(), err)
	}
}

// An update that changes a lexicon's vocabularies goes into its draft and commits, keeping its
// assignments. Before agni issue 2677's put_lexicon_vocab, the change was dropped with no error.
func TestALexiconUpdateKeepsAVocabularyChange(t *testing.T) {
	ctx := context.Background()
	s := sectionsOver(t)
	next := &configpb.NamingLexicon{Net: &configpb.NetNameVocab{Rail: &configpb.VocabPatterns{Patterns: []string{"^VBAT$"}}}}
	if _, err := s.lex.UpdateLexicon(ctx, &webapi.UpdateLexiconRequest{Lexicon: &webapi.Lexicon{Name: "lexicons/house", Lexicon: next}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"lexicon.net"}}, Draft: lexDraft}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: lexDraft}); err != nil {
		t.Fatal(err)
	}
	got, err := s.lex.GetLexicon(ctx, &webapi.GetLexiconRequest{Name: "lexicons/house"})
	if err != nil || !slices.Equal(got.GetLexicon().GetNet().GetRail().GetPatterns(), []string{"^VBAT$"}) || len(got.GetLexicon().GetAssign()) != 2 {
		t.Errorf("after the commit lexicons/house = %v, %v; want rail ^VBAT$ and its two assignments", got.GetLexicon(), err)
	}
}
