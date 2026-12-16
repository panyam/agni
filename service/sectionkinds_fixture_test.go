package service_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/panyam/agni/internal/records"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/service"
)

// sections is a lexicon, a BOM mapping and a part list, each named house, kept in a store with their
// drafts (agni issue 2677). The lexicon has assignments a and b, and the mapping reads Ref and MPN.
type sections struct {
	lex    *service.LexiconService
	bom    *service.BomMappingService
	parts  *service.PartListService
	drafts *service.PackDraftService
}

const (
	lexDraft   = "lexicons/house/drafts/d"
	bomDraft   = "bomMappings/house/drafts/d"
	partsDraft = "partLists/house/drafts/d"
)

func sectionsOver(t *testing.T) sections {
	t.Helper()
	ctx := context.Background()
	root := t.TempDir()
	store, err := projects.NewDirStore(filepath.Join(root, "records"), filepath.Join(root, "uploads"), "uploads")
	if err != nil {
		t.Fatal(err)
	}
	views := projects.ViewsRoot(filepath.Join(root, "uploads"))
	keep := func(dir, prefix, viewsDir string) *projects.DirKept {
		recs, err := records.NewDir(filepath.Join(root, dir))
		if err != nil {
			t.Fatal(err)
		}
		return projects.NewDirKept(recs, store.Blobs(), views, "uploads", prefix, viewsDir)
	}
	drafts, _, _ := draftsOver(t)
	s := sections{
		lex:    service.NewLexiconService(nil).WithStore(service.NewLexiconKeeper(keep("lexicons", "lexicons/", "@lexicons"), nil), drafts),
		bom:    service.NewBomMappingService(service.NewBomMappingKeeper(keep("bommappings", "bomMappings/", "@bommappings"), nil), drafts),
		parts:  service.NewPartListService(service.NewPartListKeeper(keep("partlists", "partLists/", "@partlists"), nil), drafts),
		drafts: drafts,
	}
	lex := &configpb.NamingLexicon{Assign: []*configpb.Assignment{
		{Name: "a", Match: []string{"^A_"}, Sets: map[string]string{"role": "rail"}},
		{Name: "b", Match: []string{"^B_"}, Sets: map[string]string{"role": "rail"}},
	}}
	if _, err := s.lex.CreateLexicon(ctx, &webapi.CreateLexiconRequest{LexiconId: "house", Lexicon: &webapi.Lexicon{Lexicon: lex}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.bom.CreateBomMapping(ctx, &webapi.CreateBomMappingRequest{BomMappingId: "house", BomMapping: &webapi.BomMapping{Mapping: &configpb.BomMapping{RefDesColumn: "Ref", MpnColumn: "MPN"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.parts.CreatePartList(ctx, &webapi.CreatePartListRequest{PartListId: "house"}); err != nil {
		t.Fatal(err)
	}
	return s
}

// committedParts lists the parts list house holds, with no draft.
func (s sections) committedParts(t *testing.T) []*ir.ApprovedPart {
	t.Helper()
	l, err := s.parts.ListApprovedParts(context.Background(), &webapi.ListApprovedPartsRequest{Parent: "partLists/house"})
	if err != nil {
		t.Fatal(err)
	}
	var out []*ir.ApprovedPart
	for _, p := range l.GetApprovedParts() {
		out = append(out, p.GetPart())
	}
	return out
}
