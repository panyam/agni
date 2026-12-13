package service_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

func TestAPlainDeleteOfADesignWithSuccessorsIsRefusedNamingThem(t *testing.T) {
	svc, _, dv0, dv1 := seriesDesigns(t)
	ctx := context.Background()
	d1 := save(t, svc, &webapi.Design{Series: dv0})
	d2 := save(t, svc, &webapi.Design{Series: dv0})
	e1 := save(t, svc, &webapi.Design{Series: dv1, Predecessor: d1.GetName()})
	board := save(t, svc, &webapi.Design{Series: dv1, Related: []*webapi.RelatedDesign{{Design: d2.GetName(), Kind: webapi.RelatedKind_RELATED_KIND_INCORPORATES}}})

	_, err := svc.DeleteDesign(ctx, &webapi.DeleteDesignRequest{Name: d1.GetName()})
	if !errors.Is(err, service.ErrFailedPrecondition) || !strings.Contains(err.Error(), d2.GetName()) || !strings.Contains(err.Error(), e1.GetName()) {
		t.Errorf("deleting @1, which @2 and DV1's first name as predecessor = %v; want it refused naming both", err)
	}
	_, err = svc.DeleteDesign(ctx, &webapi.DeleteDesignRequest{Name: d2.GetName()})
	if !errors.Is(err, service.ErrFailedPrecondition) || !strings.Contains(err.Error(), board.GetName()) {
		t.Errorf("deleting @2, which another design lists as related = %v; want it refused naming %s", err, board.GetName())
	}
	if _, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: d1.GetName()}); err != nil {
		t.Errorf("@1 after the refused delete = %v; want it kept", err)
	}
	if _, err := svc.DeleteDesign(ctx, &webapi.DeleteDesignRequest{Name: board.GetName()}); err != nil {
		t.Errorf("deleting a design nothing names = %v; want it deleted", err)
	}
}

func TestAnArchivedDesignIsHiddenKeptReadOnlyAndSkippedAsAPredecessor(t *testing.T) {
	svc, _, dv0, dv1, b := seriesDesignsWithBlobs(t)
	ctx := context.Background()
	save(t, svc, &webapi.Design{Series: dv0})
	d2 := save(t, svc, &webapi.Design{Series: dv0})
	d3 := save(t, svc, &webapi.Design{Series: dv0})
	e1 := save(t, svc, &webapi.Design{Series: dv1, Predecessor: d3.GetName()})
	archive := func(name string, on bool) (*webapi.Design, error) {
		return svc.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: name, Archived: on}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"archived"}}})
	}
	got, err := archive(d3.GetName(), true)
	if err != nil || !got.GetArchived() || got.GetArchiveTime() == nil {
		t.Fatalf("archiving @3 = %v, %v; want it archived with a time", got, err)
	}
	listed := func(show bool) []string {
		t.Helper()
		list, err := svc.ListDesigns(ctx, &webapi.ListDesignsRequest{Filter: `series = "` + dv0 + `"`, ShowArchived: show})
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, d := range list.GetDesigns() {
			out = append(out, d.GetName())
		}
		return out
	}
	if names := listed(false); len(names) != 2 || slices.Contains(names, d3.GetName()) {
		t.Errorf("DV0's designs = %v; want @1 and @2, with the archived @3 left out", names)
	}
	if names := listed(true); len(names) != 3 {
		t.Errorf("DV0's designs with show_archived = %v; want all three", names)
	}
	if d, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: dv0 + "@3"}); err != nil || d.GetName() != d3.GetName() || !d.GetArchived() {
		t.Errorf("%s@3 = %v, %v; want the archived @3, still resolving", dv0, d, err)
	}
	if d, _ := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: e1.GetName()}); d.GetPredecessor() != d3.GetName() {
		t.Errorf("DV1 @1's predecessor = %q; want the archived @3 still", d.GetPredecessor())
	}
	for what, err := range map[string]error{
		"a title change":             second(svc.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: d3.GetName(), Title: "x"}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}}})),
		"an artifact write":          second(svc.UpdateArtifact(ctx, &webapi.UpdateArtifactRequest{Artifact: &webapi.Artifact{Name: d3.GetName() + "/artifacts/netlist", Files: b.files(map[string]string{"a.edn": "(edif a)"})}, AllowMissing: true})),
		"naming it as a predecessor": second(svc.CreateDesign(ctx, &webapi.CreateDesignRequest{Design: &webapi.Design{Series: dv1, Predecessor: d3.GetName()}})),
	} {
		if !errors.Is(err, service.ErrFailedPrecondition) {
			t.Errorf("%s on the archived @3 = %v; want ErrFailedPrecondition", what, err)
		}
	}
	if d4 := save(t, svc, &webapi.Design{Series: dv0}); d4.GetRevision() != 4 || d4.GetPredecessor() != d2.GetName() {
		t.Errorf("the save after archiving @3 = @%d after %s; want @4 after @2, skipping the archived @3", d4.GetRevision(), d4.GetPredecessor())
	}
	if got, err := archive(d3.GetName(), false); err != nil || got.GetArchived() || got.GetArchiveTime() != nil {
		t.Errorf("unarchiving @3 = %v, %v; want it back", got, err)
	}
	if names := listed(false); !slices.Contains(names, d3.GetName()) {
		t.Errorf("DV0's designs after unarchiving = %v; want @3 listed again", names)
	}
}

func second[T any](_ T, err error) error { return err }

func TestAForcedDeleteUnlinksItsSuccessorsAndRecordsWhatItRemoved(t *testing.T) {
	svc, projects, dv0, dv1, b := seriesDesignsWithBlobs(t)
	ctx := context.Background()
	save(t, svc, &webapi.Design{Series: dv0})
	save(t, svc, &webapi.Design{Series: dv0})
	d3 := save(t, svc, &webapi.Design{Series: dv0, Title: "DV0 r3"})
	id3, _ := service.StandaloneDesignID(d3.GetName())
	putNetlist(t, svc, b, id3, map[string]string{"a.edn": "(edif r3)"})
	e1 := save(t, svc, &webapi.Design{Series: dv1, Predecessor: d3.GetName()})
	board := save(t, svc, &webapi.Design{Series: dv1, Related: []*webapi.RelatedDesign{{Design: d3.GetName(), Kind: webapi.RelatedKind_RELATED_KIND_INCORPORATES}}})

	if _, err := svc.DeleteDesign(ctx, &webapi.DeleteDesignRequest{Name: d3.GetName()}); !errors.Is(err, service.ErrFailedPrecondition) {
		t.Fatalf("a plain delete of @3 = %v; want it refused", err)
	}
	if d4 := save(t, svc, &webapi.Design{Series: dv0}); d4.GetPredecessor() != d3.GetName() {
		t.Errorf("the save after a refused delete of @3 = after %s; want after @3, which the refusal left as it was", d4.GetPredecessor())
	}
	if _, err := svc.DeleteDesign(ctx, &webapi.DeleteDesignRequest{Name: d3.GetName(), Force: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: d3.GetName()}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("@3 after the forced delete = %v; want ErrNotFound", err)
	}
	got, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: e1.GetName()})
	rp := got.GetRemovedPredecessor()
	if err != nil || got.GetPredecessor() != "" || rp.GetDesign() != d3.GetName() || rp.GetTitle() != "DV0 r3" || !strings.HasPrefix(rp.GetContentHash(), "sha256:") || rp.GetRemoveTime() == nil {
		t.Errorf("DV1 @1 after @3's forced delete = predecessor %q, removed %v, %v; want no predecessor and @3 recorded as removed", got.GetPredecessor(), rp, err)
	}
	got, err = svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: board.GetName()})
	if err != nil || len(got.GetRelated()) != 0 || len(got.GetRemovedRelated()) != 1 || got.GetRemovedRelated()[0].GetKind() != webapi.RelatedKind_RELATED_KIND_INCORPORATES {
		t.Errorf("the design that incorporated @3 = related %v, removed %v, %v; want the link gone and recorded as removed, incorporates", got.GetRelated(), got.GetRemovedRelated(), err)
	}
	if _, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: dv0 + "@3"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("%s@3 after @3's forced delete = %v; want ErrNotFound", dv0, err)
	}
	if s, err := projects.GetSeries(ctx, &webapi.GetSeriesRequest{Name: dv0}); err != nil || s.GetLatestRevision() != 4 {
		t.Errorf("DV0 after the delete = %v, %v; want latest revision 4, since numbers are never given out twice", s, err)
	}
}

func TestAForcedDeleteOfASeriesOrAProjectArchivesWhatItHolds(t *testing.T) {
	svc, projects, dv0, dv1 := seriesDesigns(t)
	ctx := context.Background()
	d1 := save(t, svc, &webapi.Design{Series: dv0})
	e1 := save(t, svc, &webapi.Design{Series: dv1})
	if _, err := projects.DeleteSeries(ctx, &webapi.DeleteSeriesRequest{Name: dv0}); !errors.Is(err, service.ErrFailedPrecondition) {
		t.Errorf("a plain delete of DV0 = %v; want it refused", err)
	}
	if _, err := projects.DeleteSeries(ctx, &webapi.DeleteSeriesRequest{Name: dv0, Force: true}); err != nil {
		t.Fatal(err)
	}
	s, err := projects.GetSeries(ctx, &webapi.GetSeriesRequest{Name: dv0})
	if err != nil || !s.GetArchived() {
		t.Errorf("DV0 after a forced delete = %v, %v; want it kept, archived", s, err)
	}
	if d, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: dv0 + "@1"}); err != nil || d.GetName() != d1.GetName() || !d.GetArchived() {
		t.Errorf("%s@1 = %v, %v; want @1 archived and still resolving", dv0, d, err)
	}
	list, err := projects.ListSeries(ctx, &webapi.ListSeriesRequest{})
	if err != nil || len(list.GetSeries()) != 1 || list.GetSeries()[0].GetName() != dv1 {
		t.Errorf("ListSeries = %v, %v; want DV1 alone, with the archived DV0 left out", list.GetSeries(), err)
	}
	if all, err := projects.ListSeries(ctx, &webapi.ListSeriesRequest{ShowArchived: true}); err != nil || len(all.GetSeries()) != 2 {
		t.Errorf("ListSeries with show_archived = %v, %v; want both", all.GetSeries(), err)
	}
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{Design: &webapi.Design{Series: dv0}}); !errors.Is(err, service.ErrFailedPrecondition) {
		t.Errorf("a save into the archived DV0 = %v; want ErrFailedPrecondition", err)
	}

	project := s.GetProject()
	if _, err := projects.DeleteProject(ctx, &webapi.DeleteProjectRequest{Name: project, Force: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := projects.GetProject(ctx, &webapi.GetProjectRequest{Name: project}); err != nil {
		t.Errorf("the project after a forced delete = %v; want it kept", err)
	}
	if d, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: e1.GetName()}); err != nil || !d.GetArchived() {
		t.Errorf("DV1 @1 after its project's forced delete = %v, %v; want it archived", d, err)
	}
}
