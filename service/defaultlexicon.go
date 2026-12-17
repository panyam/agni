package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/panyam/agni/core/classify"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A server's built-in vocabulary is a stored lexicon, lexicons/default, and the server's default read
// config names it (agni issue 2679, docsite architecture/read-config.md). A team edits it on its page
// as it edits any lexicon. A design whose project and own read config name no lexicon reads under it.

// DefaultLexicon is the lexicon a server makes from its built-in vocabulary.
const DefaultLexicon = "lexicons/default"

// DefaultReadConfig is what a read resolves a field from when the request, the design and its project
// all leave it empty.
func DefaultReadConfig() *webapi.ReadConfig {
	return &webapi.ReadConfig{Lexicon: DefaultLexicon}
}

// builtinLexicon is the built-in vocabulary written out whole, so a lexicon holding it reads a design
// exactly as the built-ins do.
func builtinLexicon() *webapi.Lexicon {
	return &webapi.Lexicon{Title: "Built-in vocabulary", Lexicon: classify.EffectiveLexicon(nil)}
}

// EnsureDefaultLexicon makes lexicons/default in k from the built-in vocabulary when k holds none. It
// never overwrites one that exists, so a team's edits survive a deploy. It reports whether it made
// one. A server calls it at start, before it names the lexicon in its default read config.
func EnsureDefaultLexicon(ctx context.Context, k *KeptService) (bool, error) {
	if _, err := k.Kept(ctx, DefaultLexicon); err == nil {
		return false, nil
	} else if !errors.Is(err, ErrNotFound) {
		return false, err
	}
	b := builtinLexicon()
	id, _ := lexiconsKind.id(DefaultLexicon)
	if _, err := k.create(ctx, id, lexiconsKind.record("", b.GetTitle(), &webapi.LibraryConfig{Lexicon: b.GetLexicon()})); err != nil {
		if errors.Is(err, ErrAlreadyExists) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// ResetDefaultLexicon writes the built-in vocabulary into a draft of lexicons/default, which a person
// tries and commits. A server that holds no lexicons/default makes it at once.
func (s *LexiconService) ResetDefaultLexicon(ctx context.Context, req *webapi.ResetDefaultLexiconRequest) (*webapi.Lexicon, error) {
	k, err := s.keeper()
	if err != nil {
		return nil, err
	}
	made, err := EnsureDefaultLexicon(ctx, k)
	if err != nil {
		return nil, err
	}
	if made {
		return s.GetLexicon(ctx, &webapi.GetLexiconRequest{Name: DefaultLexicon})
	}
	if err := draftOf(DefaultLexicon, req.GetDraft()); err != nil {
		return nil, fmt.Errorf("%w: a reset writes into a draft of %s, %s/drafts/{draft}", ErrInvalidArgument, DefaultLexicon, DefaultLexicon)
	}
	b := builtinLexicon()
	b.Name = DefaultLexicon
	return s.UpdateLexicon(ctx, &webapi.UpdateLexiconRequest{Lexicon: b, Draft: req.GetDraft()})
}
