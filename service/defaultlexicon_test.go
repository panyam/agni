package service_test

import (
	"context"
	"errors"
	"strings"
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

// RenderPack writes a lexicon as the project.yaml agni config push reads back, as a draft leaves it
// when one is named (agni issue 2692).
func TestRenderPackWritesALexiconAsYAML(t *testing.T) {
	ctx := context.Background()
	s := sectionsOver(t)
	r, err := s.drafts.RenderPack(ctx, &webapi.RenderPackRequest{Name: "lexicons/house"})
	if err != nil {
		t.Fatal(err)
	}
	yaml := string(r.GetContent())
	if !strings.Contains(yaml, "name: house") || !strings.Contains(yaml, "^A_") || strings.Contains(yaml, "^C_") {
		t.Errorf("lexicons/house renders as\n%s\nwant its name and assignment a", yaml)
	}
	c := &configpb.Assignment{Name: "c", Match: []string{"^C_"}, Sets: map[string]string{"role": "rail"}}
	if _, err := s.lex.CreateLexiconAssignment(ctx, &webapi.CreateLexiconAssignmentRequest{Parent: "lexicons/house", AssignmentId: "c", Assignment: &webapi.LexiconAssignment{Assignment: c}, Draft: lexDraft}); err != nil {
		t.Fatal(err)
	}
	r, err = s.drafts.RenderPack(ctx, &webapi.RenderPackRequest{Name: "lexicons/house", Draft: lexDraft})
	if err != nil || !strings.Contains(string(r.GetContent()), "^C_") {
		t.Errorf("the draft renders as %s (%v), want assignment c in it", r.GetContent(), err)
	}
	if _, err := s.drafts.RenderPack(ctx, &webapi.RenderPackRequest{Name: "designs/x"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("RenderPack of a design = %v, want INVALID_ARGUMENT", err)
	}
}
