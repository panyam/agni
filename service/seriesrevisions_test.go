package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// seriesDesigns is a DesignService and a ProjectService sharing one store of series, with series
// DV0 and DV1 in one project.
func seriesDesigns(t *testing.T) (svc *service.DesignService, projects *service.ProjectService, dv0, dv1 string) {
	svc, projects, dv0, dv1, _ = seriesDesignsWithBlobs(t)
	return
}

// seriesDesignsWithBlobs is seriesDesigns, with the blobs its service reads files from.
func seriesDesignsWithBlobs(t *testing.T) (svc *service.DesignService, projects *service.ProjectService, dv0, dv1 string, b blobs) {
	t.Helper()
	ctx := context.Background()
	svc, b, _ = designService(t)
	projects = wireSeries(svc)
	p, err := projects.CreateProject(ctx, &webapi.CreateProjectRequest{Project: &webapi.Project{Title: "MotherBoard"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []*string{&dv0, &dv1} {
		got, err := projects.CreateSeries(ctx, &webapi.CreateSeriesRequest{Series: &webapi.Series{Project: p.GetName()}})
		if err != nil {
			t.Fatal(err)
		}
		*s = got.GetName()
	}
	return svc, projects, dv0, dv1, b
}

func save(t *testing.T, svc *service.DesignService, d *webapi.Design) *webapi.Design {
	t.Helper()
	out, err := svc.CreateDesign(context.Background(), &webapi.CreateDesignRequest{Design: d})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestEachDesignSavedIntoASeriesTakesTheNextNumberAndNamesTheLastAsItsPredecessor(t *testing.T) {
	svc, projects, dv0, dv1 := seriesDesigns(t)
	ctx := context.Background()
	d1 := save(t, svc, &webapi.Design{Series: dv0})
	d2 := save(t, svc, &webapi.Design{Series: dv0})
	d3 := save(t, svc, &webapi.Design{Series: dv0})
	for i, tc := range []struct {
		d    *webapi.Design
		pred string
	}{{d1, ""}, {d2, d1.GetName()}, {d3, d2.GetName()}} {
		if tc.d.GetRevision() != int32(i+1) || tc.d.GetSeries() != dv0 || tc.d.GetPredecessor() != tc.pred {
			t.Errorf("save %d = revision %d in %s after %q; want revision %d in %s after %q", i+1, tc.d.GetRevision(), tc.d.GetSeries(), tc.d.GetPredecessor(), i+1, dv0, tc.pred)
		}
	}
	e1 := save(t, svc, &webapi.Design{Series: dv1, Predecessor: d3.GetName()})
	if e1.GetRevision() != 1 || e1.GetPredecessor() != d3.GetName() {
		t.Errorf("DV1's first save = revision %d after %q; want revision 1 after DV0's third, %s", e1.GetRevision(), e1.GetPredecessor(), d3.GetName())
	}
	got, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: e1.GetName()})
	if err != nil || got.GetPredecessor() != d3.GetName() || got.GetRevision() != 1 {
		t.Errorf("GetDesign(%s) = %+v, %v; want its stored revision and predecessor", e1.GetName(), got, err)
	}
	s, err := projects.GetSeries(ctx, &webapi.GetSeriesRequest{Name: dv0})
	if err != nil || s.GetLatestRevision() != 3 {
		t.Errorf("DV0 after three saves = %+v, %v; want latest revision 3", s, err)
	}
}

func TestARevisionNumberIsNeverGivenOutTwice(t *testing.T) {
	svc, _, dv0, _ := seriesDesigns(t)
	ctx := context.Background()
	save(t, svc, &webapi.Design{Series: dv0})
	d2 := save(t, svc, &webapi.Design{Series: dv0})
	if _, err := svc.DeleteDesign(ctx, &webapi.DeleteDesignRequest{Name: d2.GetName()}); err != nil {
		t.Fatal(err)
	}
	d3 := save(t, svc, &webapi.Design{Series: dv0})
	if d3.GetRevision() != 3 {
		t.Errorf("the save after deleting revision 2 = revision %d, want 3, since 2 was given out", d3.GetRevision())
	}
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "taken"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "taken", Design: &webapi.Design{Series: dv0}}); !errors.Is(err, service.ErrAlreadyExists) {
		t.Errorf("a save into DV0 under a taken id = %v, want ErrAlreadyExists", err)
	}
	if d4 := save(t, svc, &webapi.Design{Series: dv0}); d4.GetRevision() != 4 {
		t.Errorf("the save after a refused one = revision %d, want 4", d4.GetRevision())
	}
}

func TestADesignKeepsItsRelatedLinksAndRefusesBadOnes(t *testing.T) {
	svc, _, dv0, dv1 := seriesDesigns(t)
	ctx := context.Background()
	pwr := save(t, svc, &webapi.Design{Series: dv1})
	mb := save(t, svc, &webapi.Design{Series: dv0, Related: []*webapi.RelatedDesign{{Design: pwr.GetName(), Kind: webapi.RelatedKind_RELATED_KIND_INCORPORATES}}})
	if len(mb.GetRelated()) != 1 || mb.GetRelated()[0].GetDesign() != pwr.GetName() || mb.GetRelated()[0].GetKind() != webapi.RelatedKind_RELATED_KIND_INCORPORATES {
		t.Errorf("related = %v, want %s, incorporates", mb.GetRelated(), pwr.GetName())
	}
	for what, d := range map[string]*webapi.Design{
		"a predecessor naming no design": {Series: dv0, Predecessor: "designs/none"},
		"a predecessor that is no name":  {Series: dv0, Predecessor: "series/x@1"},
		"a related link with no kind":    {Series: dv0, Related: []*webapi.RelatedDesign{{Design: pwr.GetName()}}},
		"a related link naming nothing":  {Series: dv0, Related: []*webapi.RelatedDesign{{Design: "designs/none", Kind: webapi.RelatedKind_RELATED_KIND_VARIANT_OF}}},
	} {
		if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{Design: d}); !errors.Is(err, service.ErrInvalidArgument) {
			t.Errorf("%s: %v, want ErrInvalidArgument", what, err)
		}
	}
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{Design: &webapi.Design{Series: "series/none"}}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("a save into a series the server lacks = %v, want ErrNotFound", err)
	}
}

func TestAPredecessorThatWouldMakeACycleIsRefused(t *testing.T) {
	svc, _, dv0, _ := seriesDesigns(t)
	ctx := context.Background()
	d1 := save(t, svc, &webapi.Design{Series: dv0})
	save(t, svc, &webapi.Design{Series: dv0})
	d3 := save(t, svc, &webapi.Design{Series: dv0})
	mask := &fieldmaskpb.FieldMask{Paths: []string{"predecessor"}}
	_, err := svc.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: d1.GetName(), Predecessor: d3.GetName()}, UpdateMask: mask})
	if !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("making @3 the predecessor of @1 = %v, want ErrInvalidArgument, since @1 comes before @3", err)
	}
	if _, err := svc.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: d3.GetName(), Predecessor: d3.GetName()}, UpdateMask: mask}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a design as its own predecessor = %v, want ErrInvalidArgument", err)
	}
	got, err := svc.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: d3.GetName(), Predecessor: d1.GetName()}, UpdateMask: mask})
	if err != nil || got.GetPredecessor() != d1.GetName() || got.GetRevision() != 3 {
		t.Errorf("pointing @3 at @1 = %+v, %v; want it kept, with @3's number unchanged", got, err)
	}
}

func TestANewRevisionStartsWithItsPredecessorsArtifacts(t *testing.T) {
	svc, _, dv0, _, b := seriesDesignsWithBlobs(t)
	ctx := context.Background()
	d1 := save(t, svc, &webapi.Design{Series: dv0})
	id1, _ := service.StandaloneDesignID(d1.GetName())
	first := putNetlist(t, svc, b, id1, map[string]string{"a.edn": "(edif rev1)"})
	d2 := save(t, svc, &webapi.Design{Series: dv0})
	arts, err := svc.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: d2.GetName()})
	if err != nil || len(arts.GetArtifacts()) != 1 || arts.GetArtifacts()[0].GetFiles()[0].GetSha256() != first.GetFiles()[0].GetSha256() {
		t.Fatalf("@2's artifacts = %v, %v; want @1's netlist, by the same hash", arts.GetArtifacts(), err)
	}
	if d2.GetEntryUri() == "" {
		t.Errorf("@2 has no entry, want it to read as @1 did")
	}
	id2, _ := service.StandaloneDesignID(d2.GetName())
	putNetlist(t, svc, b, id2, map[string]string{"a.edn": "(edif rev2)"})
	again, err := svc.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: d1.GetName()})
	if err != nil || again.GetArtifacts()[0].GetFiles()[0].GetSha256() != first.GetFiles()[0].GetSha256() {
		t.Errorf("@1 after @2's netlist was replaced = %v, %v; want @1 unchanged", again.GetArtifacts(), err)
	}
}

func TestASeriesRevisionNameStandsForItsDesign(t *testing.T) {
	svc, _, dv0, _ := seriesDesigns(t)
	ctx := context.Background()
	save(t, svc, &webapi.Design{Series: dv0})
	d2 := save(t, svc, &webapi.Design{Series: dv0, Title: "second"})
	got, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: dv0 + "@2"})
	if err != nil || got.GetName() != d2.GetName() {
		t.Fatalf("GetDesign(%s@2) = %v, %v; want %s", dv0, got, err, d2.GetName())
	}
	renamed, err := svc.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: dv0 + "@2", Title: "renamed"}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}}})
	if err != nil || renamed.GetName() != d2.GetName() || renamed.GetTitle() != "renamed" {
		t.Errorf("UpdateDesign(%s@2) = %v, %v; want %s renamed", dv0, renamed, err, d2.GetName())
	}
	for name, want := range map[string]error{
		dv0:                     service.ErrInvalidArgument,
		dv0 + "@0":              service.ErrInvalidArgument,
		dv0 + "@two":            service.ErrInvalidArgument,
		dv0 + "@9":              service.ErrNotFound,
		"series/none@1":         service.ErrNotFound,
		"projects/x/series/y@1": service.ErrInvalidArgument,
	} {
		if _, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: name}); !errors.Is(err, want) {
			t.Errorf("GetDesign(%s) = %v, want %v", name, err, want)
		}
	}
	if _, err := svc.DeleteDesign(ctx, &webapi.DeleteDesignRequest{Name: dv0 + "@2"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: dv0 + "@2"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("GetDesign(%s@2) after deleting it = %v, want ErrNotFound", dv0, err)
	}
}

func TestADesignCreatedWithNoSeriesGetsOneOfItsOwnInTheGlobalProject(t *testing.T) {
	svc, projects, _, _ := seriesDesigns(t)
	ctx := context.Background()
	a := save(t, svc, &webapi.Design{Title: "Glasgow"})
	b := save(t, svc, &webapi.Design{Title: "Jetson"})
	if a.GetSeries() == b.GetSeries() || a.GetRevision() != 1 || b.GetRevision() != 1 || b.GetPredecessor() != "" {
		t.Errorf("two designs with no series = %s@%d and %s@%d after %q; want each @1 of a series of its own, with no predecessor",
			a.GetSeries(), a.GetRevision(), b.GetSeries(), b.GetRevision(), b.GetPredecessor())
	}
	s, err := projects.GetSeries(ctx, &webapi.GetSeriesRequest{Name: b.GetSeries()})
	if err != nil || s.GetProject() != service.GlobalProject || s.GetTitle() != "Jetson" {
		t.Errorf("Jetson's series = %+v, %v; want one titled Jetson in %s", s, err, service.GlobalProject)
	}
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{Design: &webapi.Design{Series: "jetson"}}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a series that is not a series' name = %v, want ErrInvalidArgument", err)
	}
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: a.GetName()[len("designs/"):]}); !errors.Is(err, service.ErrAlreadyExists) {
		t.Errorf("a taken id = %v, want ErrAlreadyExists", err)
	}
	list, err := projects.ListSeries(ctx, &webapi.ListSeriesRequest{Filter: `project = "` + service.GlobalProject + `"`})
	if err != nil || len(list.GetSeries()) != 2 {
		t.Errorf("series in global = %v, %v; want Glasgow's and Jetson's alone, with none left by the refused create", list.GetSeries(), err)
	}
}

func TestASeriesRevisionNameIsAnArtifactsParent(t *testing.T) {
	svc, _, dv0, _, b := seriesDesignsWithBlobs(t)
	ctx := context.Background()
	save(t, svc, &webapi.Design{Series: dv0})
	d2 := save(t, svc, &webapi.Design{Series: dv0, Title: "second"})
	want := d2.GetName() + "/artifacts/netlist"
	if _, err := svc.UpdateArtifact(ctx, &webapi.UpdateArtifactRequest{Artifact: &webapi.Artifact{Name: want, Files: b.files(map[string]string{"a.edn": "(edif a)"})}, AllowMissing: true}); err != nil {
		t.Fatal(err)
	}
	list, err := svc.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: dv0 + "@2"})
	if err != nil || len(list.GetArtifacts()) != 1 || list.GetArtifacts()[0].GetName() != want {
		t.Errorf("ListArtifacts(%s@2) = %v, %v; want %s", dv0, list.GetArtifacts(), err, want)
	}
	got, err := svc.GetArtifact(ctx, &webapi.GetArtifactRequest{Name: dv0 + "@2/artifacts/netlist"})
	if err != nil || got.GetName() != want {
		t.Errorf("GetArtifact(%s@2/artifacts/netlist) = %v, %v; want %s", dv0, got, err, want)
	}
	for name, wantErr := range map[string]error{
		dv0 + "@1/artifacts/netlist": service.ErrNotFound,
		dv0 + "@9/artifacts/netlist": service.ErrNotFound,
		dv0 + "/artifacts/netlist":   service.ErrInvalidArgument,
		dv0 + "@2/artifacts/":        service.ErrInvalidArgument,
	} {
		if _, err := svc.GetArtifact(ctx, &webapi.GetArtifactRequest{Name: name}); !errors.Is(err, wantErr) {
			t.Errorf("GetArtifact(%s) = %v, want %v", name, err, wantErr)
		}
	}
}
