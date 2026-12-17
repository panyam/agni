package service_test

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/core/classify"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// lexicons/default holds the built-in vocabulary (agni issue 2679). A server that holds none makes it
// on the first reset. Once it exists, a reset writes the built-ins into a draft and leaves the team's
// committed edits alone until the draft commits.
func TestTheDefaultLexiconResetsThroughADraft(t *testing.T) {
	ctx := context.Background()
	s := sectionsOver(t)
	made, err := s.lex.ResetDefaultLexicon(ctx, &webapi.ResetDefaultLexiconRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(made.GetLexicon(), classify.EffectiveLexicon(nil)) {
		t.Fatalf("made %s without the built-in vocabulary", made.GetName())
	}

	team := &configpb.Assignment{Name: "team", Match: []string{"^VBAT$"}, Sets: map[string]string{"role": "rail"}}
	const edit = "lexicons/default/drafts/team"
	if _, err := s.lex.CreateLexiconAssignment(ctx, &webapi.CreateLexiconAssignmentRequest{Parent: service.DefaultLexicon, AssignmentId: "team", Assignment: &webapi.LexiconAssignment{Assignment: team}, Draft: edit}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: edit}); err != nil {
		t.Fatal(err)
	}

	if _, err := s.lex.ResetDefaultLexicon(ctx, &webapi.ResetDefaultLexiconRequest{}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a reset of an existing lexicon with no draft = %v, want INVALID_ARGUMENT", err)
	}
	const reset = "lexicons/default/drafts/release"
	if _, err := s.lex.ResetDefaultLexicon(ctx, &webapi.ResetDefaultLexiconRequest{Draft: reset}); err != nil {
		t.Fatal(err)
	}
	now, err := s.lex.GetLexicon(ctx, &webapi.GetLexiconRequest{Name: service.DefaultLexicon})
	if err != nil {
		t.Fatal(err)
	}
	if !hasAssignment(now.GetLexicon(), "team") {
		t.Error("the reset changed lexicons/default before its draft committed")
	}
	next, err := s.lex.GetLexicon(ctx, &webapi.GetLexiconRequest{Name: service.DefaultLexicon, Draft: reset})
	if err != nil {
		t.Fatal(err)
	}
	if hasAssignment(next.GetLexicon(), "team") {
		t.Error("the reset's draft kept the team's assignment, want the built-ins alone")
	}
}

func hasAssignment(l *configpb.NamingLexicon, name string) bool {
	for _, a := range l.GetAssign() {
		if a.GetName() == name {
			return true
		}
	}
	return false
}
