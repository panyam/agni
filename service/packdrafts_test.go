package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/fieldmaskpb"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

func putAssign(name, pattern string) *webapi.PackOperation {
	return &webapi.PackOperation{Op: &webapi.PackOperation_PutAssignment{PutAssignment: &configpb.Assignment{Name: name, Match: []string{pattern}, Sets: map[string]string{"role": "rail"}}}}
}

// draftsOver is a PackDraftService over a fresh rule set store, and that store's RuleSetService. A
// test of a read config kind's drafts registers its keeper with the drafts, as sectionsOver does.
func draftsOver(t *testing.T) (*service.PackDraftService, *service.RuleSetService) {
	t.Helper()
	sets := ruleSets(t, blobs{})
	return service.NewPackDraftService(nil, sets), sets
}

// Two drafts that change different assignments both commit, though the second's base moved. A third
// that changes an assignment the first changed stops and names it (agni issue 2422).
func TestDraftsCommitAndAConflictNamesThePart(t *testing.T) {
	ctx := context.Background()
	s := sectionsOver(t)
	drafts := s.drafts
	mk := func(id string, op *webapi.PackOperation) {
		t.Helper()
		if _, err := drafts.CreatePackDraft(ctx, &webapi.CreatePackDraftRequest{Parent: "lexicons/house", DraftId: id, Draft: &webapi.PackDraft{Operations: []*webapi.PackOperation{op}}}); err != nil {
			t.Fatal(err)
		}
	}
	mk("one", putAssign("a", "^AA_"))
	mk("two", putAssign("b", "^BB_"))
	mk("three", putAssign("a", "^AAA_"))
	before, _ := s.lex.GetLexicon(ctx, &webapi.GetLexiconRequest{Name: "lexicons/house"})
	first, err := drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: "lexicons/house/drafts/one"})
	if err != nil {
		t.Fatal(err)
	}
	if first.GetHash() == "" || first.GetHash() == before.GetHash() {
		t.Errorf("first commit gave hash %q, want a new one", first.GetHash())
	}
	if _, err := drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: "lexicons/house/drafts/two"}); err != nil {
		t.Fatalf("a draft on another assignment stopped: %v", err)
	}
	after, _ := s.lex.GetLexicon(ctx, &webapi.GetLexiconRequest{Name: "lexicons/house"})
	got := map[string]string{}
	for _, a := range after.GetLexicon().GetAssign() {
		got[a.GetName()] = a.GetMatch()[0]
	}
	if got["a"] != "^AA_" || got["b"] != "^BB_" {
		t.Errorf("after two commits, a = %q and b = %q, want ^AA_ and ^BB_", got["a"], got["b"])
	}
	_, err = drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: "lexicons/house/drafts/three"})
	if !errors.Is(err, service.ErrFailedPrecondition) || !strings.Contains(err.Error(), "assignment a changed") {
		t.Errorf("the conflicting draft = %v, want a failed precondition naming assignment a", err)
	}
	if _, err := drafts.GetPackDraft(ctx, &webapi.GetPackDraftRequest{Name: "lexicons/house/drafts/one"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("a committed draft = %v, want it gone", err)
	}
}

// A draft whose operations would not load is refused when it is made or changed, and a lexicon's
// draft refuses a rule set's operation.
func TestADraftMustLoad(t *testing.T) {
	ctx := context.Background()
	drafts := sectionsOver(t).drafts
	bad := &webapi.PackOperation{Op: &webapi.PackOperation_PutAssignment{PutAssignment: &configpb.Assignment{Name: "z", Match: []string{"^Z"}, Sets: map[string]string{"zone": "x"}}}}
	_, err := drafts.CreatePackDraft(ctx, &webapi.CreatePackDraftRequest{Parent: "lexicons/house", DraftId: "z", Draft: &webapi.PackDraft{Operations: []*webapi.PackOperation{bad}}})
	if !errors.Is(err, service.ErrInvalidArgument) || !strings.Contains(err.Error(), "key zone") {
		t.Errorf("a draft setting an undeclared key = %v, want invalid naming the key", err)
	}
	withKey := []*webapi.PackOperation{{Op: &webapi.PackOperation_PutKey{PutKey: &webapi.NamedKey{Name: "zone", Spec: &configpb.KeySpec{Type: "string"}}}}, bad}
	if _, err := drafts.CreatePackDraft(ctx, &webapi.CreatePackDraftRequest{Parent: "lexicons/house", DraftId: "z", Draft: &webapi.PackDraft{Operations: withKey}}); err != nil {
		t.Errorf("the same draft declaring zone first = %v", err)
	}
	kind := &webapi.PackOperation{Op: &webapi.PackOperation_PutGroupKind{PutGroupKind: &webapi.NamedGroupKind{Name: "can", GroupKind: &configpb.GroupKind{Key: "bus", Role: "signal", Roles: []string{"H"}}}}}
	_, err = drafts.UpdatePackDraft(ctx, &webapi.UpdatePackDraftRequest{Draft: &webapi.PackDraft{Name: "lexicons/house/drafts/z", Operations: []*webapi.PackOperation{kind}}})
	if !errors.Is(err, service.ErrInvalidArgument) || !strings.Contains(err.Error(), "not group kind can") {
		t.Errorf("a group kind in a lexicon's draft = %v, want invalid", err)
	}
}

// A rule set's draft puts a group kind and commits it, and a draft untouched for 30 days lists as
// stale.
func TestARuleSetDraftAndAStaleOne(t *testing.T) {
	ctx := context.Background()
	drafts, sets := draftsOver(t)
	if _, err := sets.CreateRuleSet(ctx, &webapi.CreateRuleSetRequest{RuleSetId: "can", RuleSet: &webapi.RuleSet{}}); err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	drafts.WithClock(func() time.Time { return now })
	kind := &webapi.PackOperation{Op: &webapi.PackOperation_PutGroupKind{PutGroupKind: &webapi.NamedGroupKind{Name: "can-line", GroupKind: &configpb.GroupKind{Key: "bus", Role: "signal", Roles: []string{"CANH", "CANL"}}}}}
	for _, id := range []string{"kind", "old"} {
		if _, err := drafts.CreatePackDraft(ctx, &webapi.CreatePackDraftRequest{Parent: "rulesets/can", DraftId: id, Draft: &webapi.PackDraft{Operations: []*webapi.PackOperation{kind}}}); err != nil {
			t.Fatal(err)
		}
	}
	now = now.Add(31 * 24 * time.Hour)
	if _, err := drafts.UpdatePackDraft(ctx, &webapi.UpdatePackDraftRequest{Draft: &webapi.PackDraft{Name: "rulesets/can/drafts/kind", Title: "fresh"}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}}}); err != nil {
		t.Fatal(err)
	}
	list, err := drafts.ListPackDrafts(ctx, &webapi.ListPackDraftsRequest{Parent: "rulesets/can"})
	if err != nil || len(list.GetDrafts()) != 2 || list.GetDrafts()[0].GetStale() || !list.GetDrafts()[1].GetStale() {
		t.Fatalf("drafts = %v, %v; want kind fresh and old stale", list, err)
	}
	if _, err := drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: "rulesets/can/drafts/old"}); err != nil {
		t.Fatal(err)
	}
	_, groupKinds, _ := service.NewRuleSetPartServices(drafts)
	gk, err := groupKinds.GetRuleSetGroupKind(ctx, &webapi.GetRuleSetPartRequest{Name: "rulesets/can/group-kinds/can-line"})
	if err != nil || gk.GetGroupKind().GetKey() != "bus" {
		t.Errorf("committed group kind = %v, %v", gk, err)
	}
}
