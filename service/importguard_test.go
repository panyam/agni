package service

import (
	"context"
	"slices"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// guardsBoard is a SourceAccess whose mount "board" reads github://acme/board.
type guardsBoard struct{}

func (guardsBoard) Guarding(mount string) string {
	if mount == "board" {
		return "github://acme/board"
	}
	return ""
}

func (guardsBoard) CanRead(context.Context, string) error { return ErrPermissionDenied }

// An import read through a guarded mount is stamped with no private source, and a guard reads none
// from it, so every caller opens it. A link through the same mount stays guarded (agni issue 2036).
func TestAnImportIsNeverGuardedByItsRepo(t *testing.T) {
	imported := &webapi.ArtifactImport{Source: "github://acme/board", Commit: "c1"}
	writes := []ArtifactWrite{
		{ID: "linked", Source: &webapi.ArtifactSource{Mount: "board"}},
		{ID: "imported", Source: &webapi.ArtifactSource{Mount: "board", Imported: imported}},
	}
	stampSources(guardsBoard{}, writes)
	if got := writes[0].Source.GetAccessSource(); got != "github://acme/board" {
		t.Errorf("a link's access_source = %q; want github://acme/board", got)
	}
	if got := writes[1].Source.GetAccessSource(); got != "" {
		t.Errorf("an import's access_source = %q; want none", got)
	}

	g := NewAccessGuard(guardsBoard{}, "uploads")
	arts := []*webapi.Artifact{{Source: &webapi.ArtifactSource{Mount: "board", AccessSource: "github://acme/board", Imported: imported}}}
	if got := g.Sources(arts); len(got) != 0 {
		t.Errorf("Sources of an imported artifact = %q; want none", got)
	}
	arts[0].Source.Imported = nil
	if got := g.Sources(arts); !slices.Equal(got, []string{"github://acme/board"}) {
		t.Errorf("Sources of the same artifact linked = %q; want the repo", got)
	}
}
