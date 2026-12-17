package service_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/service"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// blobs is an upload store in a test: contents by hash.
type blobs map[string][]byte

func (b blobs) source(_ context.Context, h string) ([]byte, bool) { v, ok := b[h]; return v, ok }

// files turns a design's files into the manifest a client sends, keeping their contents in b.
func (b blobs) files(contents map[string]string) []*webapi.SnapshotFile {
	var out []*webapi.SnapshotFile
	for p, c := range contents {
		sum := sha256.Sum256([]byte(c))
		h := "sha256:" + hex.EncodeToString(sum[:])
		b[h] = []byte(c)
		out = append(out, &webapi.SnapshotFile{Path: p, Sha256: h, Size: int64(len(c))})
	}
	return out
}

// tutorial is a mounted folder holding one design, g.
func tutorial() projects.Tree {
	return projects.Tree{Mount: "tut", FS: fstest.MapFS{
		"g/design.yaml": {Data: []byte("name: g\nentry: g.edn\n")},
		"g/g.edn":       {Data: []byte("(edif g)")},
	}}
}

// wireSeries gives svc a ProjectService and series records in memory, which every store of designs
// needs, since each design is a revision in a series (agni issue 2429). It returns the ProjectService.
func wireSeries(svc *service.DesignService) *service.ProjectService {
	recs := service.NewMemSeriesRecords()
	projects := service.NewProjectService(nil).WithRecords(service.NewMemProjectRecords()).WithSeries(recs)
	svc.WithProjects(projects).WithSeries(recs)
	projects.WithDesigns(svc)
	return projects
}

// designService is a DesignService over a fresh folder store and the tutorial mount.
func designService(t *testing.T) (*service.DesignService, blobs, string) {
	t.Helper()
	root := t.TempDir()
	store, err := projects.NewDirStore(filepath.Join(root, "records"), filepath.Join(root, "uploads"), "uploads")
	if err != nil {
		t.Fatal(err)
	}
	b := blobs{}
	svc := service.NewDesignService(service.NewDesignCatalog(store, projects.NewMountedDesigns(tutorial())), b.source)
	wireSeries(svc)
	return svc, b, filepath.Join(root, "records")
}

// storedEntry matches a stored design's entry at rel in its current view.
func storedEntry(id, rel string) *regexp.Regexp {
	return regexp.MustCompile(`^mount://uploads/` + regexp.QuoteMeta(id) + `/[0-9a-f]{12}/` + regexp.QuoteMeta(rel) + `$`)
}

// newDesign creates a design in series and puts one netlist artifact holding contents, so it reads.
func newDesign(t *testing.T, svc *service.DesignService, b blobs, id, series, contents string) {
	t.Helper()
	ctx := context.Background()
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: id, Design: &webapi.Design{Series: series}}); err != nil {
		t.Fatal(err)
	}
	putNetlist(t, svc, b, id, map[string]string{"a.edn": contents})
}

// putNetlist puts the netlist artifact of a design, creating it if missing.
func putNetlist(t *testing.T, svc *service.DesignService, b blobs, id string, files map[string]string) *webapi.Artifact {
	t.Helper()
	a, err := svc.UpdateArtifact(context.Background(), &webapi.UpdateArtifactRequest{
		Artifact:     &webapi.Artifact{Name: "designs/" + id + "/artifacts/netlist", Files: b.files(files)},
		AllowMissing: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestADesignIsCreatedReadListedChangedAndDeleted(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := designService(t)
	d, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "memory_unit", Design: &webapi.Design{Title: "Memory unit"}})
	if err != nil {
		t.Fatal(err)
	}
	if d.GetName() != "designs/memory_unit" || d.GetTitle() != "Memory unit" || !assignedSeriesName.MatchString(d.GetSeries()) || d.GetRevision() != 1 || d.GetEntryUri() != "" || d.GetUpdateTime() == nil {
		t.Errorf("created = %v; want designs/memory_unit with its title, revision 1 of a series of its own, no entry yet, and an update time", d)
	}
	a := putNetlist(t, svc, b, "memory_unit", map[string]string{"a.edn": "(edif a)"})
	if a.GetName() != "designs/memory_unit/artifacts/netlist" || a.GetType() != webapi.ArtifactType_ARTIFACT_TYPE_NETLIST || a.GetEntry() != "a.edn" {
		t.Errorf("put artifact = %v; want designs/memory_unit/artifacts/netlist, a netlist entered at a.edn", a)
	}
	got, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/memory_unit"})
	if err != nil || !storedEntry("memory_unit", "netlist/a.edn").MatchString(got.GetEntryUri()) || got.GetTitle() != "Memory unit" {
		t.Errorf("GetDesign = %v, %v; want the netlist as entry and the title kept", got, err)
	}
	list, err := svc.ListDesigns(ctx, &webapi.ListDesignsRequest{})
	if err != nil || len(list.GetDesigns()) != 2 || list.GetDesigns()[0].GetName() != "designs/g" || list.GetDesigns()[1].GetName() != "designs/memory_unit" {
		t.Fatalf("ListDesigns = %v, %v; want the mounted g, then memory_unit", list.GetDesigns(), err)
	}
	up, err := svc.UpdateDesign(ctx, &webapi.UpdateDesignRequest{
		Design:     &webapi.Design{Name: "designs/memory_unit", Title: "ignored", ReadConfig: &webapi.ReadConfig{Lexicon: "lexicons/house"}},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"read_config"}},
	})
	if err != nil || up.GetReadConfig().GetLexicon() != "lexicons/house" || up.GetSeries() != d.GetSeries() || up.GetTitle() != "Memory unit" || up.GetEntryUri() != got.GetEntryUri() {
		t.Errorf("UpdateDesign of read_config = %v, %v; want it changed, and the series, title and entry kept", up, err)
	}
	if _, err := svc.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: "designs/memory_unit", Series: d.GetSeries()}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"series"}}}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("UpdateDesign of the series = %v, want ErrInvalidArgument, since a design's series never changes", err)
	}
	if _, err := svc.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: "designs/memory_unit"}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"entry_uri"}}}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("UpdateDesign of entry_uri = %v, want ErrInvalidArgument", err)
	}
	if _, err := svc.DeleteDesign(ctx, &webapi.DeleteDesignRequest{Name: "designs/memory_unit"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/memory_unit"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("GetDesign after delete = %v, want ErrNotFound", err)
	}
}

func TestArtifactsAreReadListedReplacedAndDeleted(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := designService(t)
	newDesign(t, svc, b, "mul", "", "(edif a)")
	if _, err := svc.UpdateArtifact(ctx, &webapi.UpdateArtifactRequest{Artifact: &webapi.Artifact{Name: "designs/mul/artifacts/board", Files: b.files(map[string]string{"a.kicad_pcb": "(kicad_pcb)"})}}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("UpdateArtifact of a missing artifact without allow_missing = %v, want ErrNotFound", err)
	}
	resp, err := svc.BatchUpdateArtifacts(ctx, &webapi.BatchUpdateArtifactsRequest{Parent: "designs/mul", Requests: []*webapi.UpdateArtifactRequest{
		{Artifact: &webapi.Artifact{Name: "designs/mul/artifacts/netlist", Files: b.files(map[string]string{"b.edn": "(edif b)"})}},
		{Artifact: &webapi.Artifact{Name: "designs/mul/artifacts/board", Files: b.files(map[string]string{"b.kicad_pcb": "(kicad_pcb b)"})}, AllowMissing: true},
	}})
	if err != nil || len(resp.GetArtifacts()) != 2 || resp.GetArtifacts()[0].GetEntry() != "b.edn" || resp.GetArtifacts()[1].GetType() != webapi.ArtifactType_ARTIFACT_TYPE_BOARD {
		t.Fatalf("BatchUpdateArtifacts = %v, %v; want the netlist replaced and the board created, in request order", resp.GetArtifacts(), err)
	}
	list, err := svc.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/mul"})
	if err != nil || len(list.GetArtifacts()) != 2 || list.GetArtifacts()[0].GetName() != "designs/mul/artifacts/board" {
		t.Errorf("ListArtifacts = %v, %v; want board then netlist", list.GetArtifacts(), err)
	}
	if a, err := svc.GetArtifact(ctx, &webapi.GetArtifactRequest{Name: "designs/mul/artifacts/netlist"}); err != nil || len(a.GetFiles()) != 1 || a.GetFiles()[0].GetPath() != "b.edn" {
		t.Errorf("GetArtifact(netlist) = %v, %v; want only b.edn", a, err)
	}
	if _, err := svc.DeleteArtifact(ctx, &webapi.DeleteArtifactRequest{Name: "designs/mul/artifacts/board"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetArtifact(ctx, &webapi.GetArtifactRequest{Name: "designs/mul/artifacts/board"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("GetArtifact after delete = %v, want ErrNotFound", err)
	}
	if list, err := svc.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/g"}); err != nil || len(list.GetArtifacts()) != 0 {
		t.Errorf("ListArtifacts of the mounted g = %v, %v; want none", list.GetArtifacts(), err)
	}
}

func TestABatchIsRefusedWhole(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := designService(t)
	newDesign(t, svc, b, "mul", "", "(edif a)")
	newDesign(t, svc, b, "other", "", "(edif o)")
	board := &webapi.Artifact{Name: "designs/mul/artifacts/board", Files: b.files(map[string]string{"a.kicad_pcb": "(kicad_pcb)"})}
	for name, reqs := range map[string][]*webapi.UpdateArtifactRequest{
		"no requests":               nil,
		"one artifact twice":        {{Artifact: board, AllowMissing: true}, {Artifact: board, AllowMissing: true}},
		"another design's":          {{Artifact: &webapi.Artifact{Name: "designs/other/artifacts/netlist", Files: board.GetFiles()}}},
		"an artifact with no files": {{Artifact: &webapi.Artifact{Name: "designs/mul/artifacts/empty"}, AllowMissing: true}},
	} {
		if _, err := svc.BatchUpdateArtifacts(ctx, &webapi.BatchUpdateArtifactsRequest{Parent: "designs/mul", Requests: reqs}); !errors.Is(err, service.ErrInvalidArgument) {
			t.Errorf("a batch with %s = %v, want ErrInvalidArgument", name, err)
		}
	}
	// The second request names a missing artifact without allow_missing, so the first is not written.
	_, err := svc.BatchUpdateArtifacts(ctx, &webapi.BatchUpdateArtifactsRequest{Parent: "designs/mul", Requests: []*webapi.UpdateArtifactRequest{
		{Artifact: board, AllowMissing: true},
		{Artifact: &webapi.Artifact{Name: "designs/mul/artifacts/bom", Files: b.files(map[string]string{"bom.csv": "ref\n"})}},
	}})
	if !errors.Is(err, service.ErrNotFound) {
		t.Errorf("a batch naming a missing artifact = %v, want ErrNotFound", err)
	}
	if list, err := svc.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/mul"}); err != nil || len(list.GetArtifacts()) != 1 {
		t.Errorf("artifacts after the refused batch = %v, %v; want only the netlist", list.GetArtifacts(), err)
	}
}

func TestADesignServiceRefusesWhatItCannotWrite(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := designService(t)
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "Bad/Id"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("CreateDesign with a bad id = %v, want ErrInvalidArgument", err)
	}
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "g"}); !errors.Is(err, service.ErrAlreadyExists) {
		t.Errorf("CreateDesign over a mounted id = %v, want ErrAlreadyExists", err)
	}
	if _, err := svc.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: "designs/g", Series: "s"}}); !errors.Is(err, service.ErrFailedPrecondition) {
		t.Errorf("UpdateDesign of a mounted design = %v, want ErrFailedPrecondition", err)
	}
	if _, err := svc.UpdateArtifact(ctx, &webapi.UpdateArtifactRequest{Artifact: &webapi.Artifact{Name: "designs/g/artifacts/netlist", Files: b.files(map[string]string{"a.edn": "(edif a)"})}, AllowMissing: true}); !errors.Is(err, service.ErrFailedPrecondition) {
		t.Errorf("UpdateArtifact of a mounted design = %v, want ErrFailedPrecondition", err)
	}
	if _, err := svc.DeleteDesign(ctx, &webapi.DeleteDesignRequest{Name: "designs/g"}); !errors.Is(err, service.ErrFailedPrecondition) {
		t.Errorf("DeleteDesign of a mounted design = %v, want ErrFailedPrecondition", err)
	}
	if _, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: "projects/p/designs/g"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("GetDesign of a nested name = %v, want ErrInvalidArgument", err)
	}
	for _, name := range []string{"designs/mul/artifacts/Bad", "designs/mul/netlist", "designs/mul/artifacts/a/b"} {
		if _, err := svc.UpdateArtifact(ctx, &webapi.UpdateArtifactRequest{Artifact: &webapi.Artifact{Name: name, Files: b.files(map[string]string{"a.edn": "x"})}, AllowMissing: true}); !errors.Is(err, service.ErrInvalidArgument) {
			t.Errorf("UpdateArtifact(%s) = %v, want ErrInvalidArgument", name, err)
		}
	}
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "mul"}); err != nil {
		t.Fatal(err)
	}
	unsent := blobs{}.files(map[string]string{"u.edn": "(edif unsent)", "u.kicad_pcb": "(kicad_pcb unsent)"})
	_, err := svc.UpdateArtifact(ctx, &webapi.UpdateArtifactRequest{Artifact: &webapi.Artifact{Name: "designs/mul/artifacts/netlist", Files: unsent}, AllowMissing: true})
	var bm *service.BlobsMissingError
	if !errors.As(err, &bm) || len(bm.Hashes) != 2 {
		t.Errorf("UpdateArtifact with no contents sent = %v, want a BlobsMissingError naming both files", err)
	}
	none := service.NewDesignService(service.NewDesignCatalog(nil, projects.NewMountedDesigns(tutorial())), b.source)
	if _, err := none.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "mul"}); !errors.Is(err, service.ErrFailedPrecondition) {
		t.Errorf("CreateDesign with no store = %v, want ErrFailedPrecondition", err)
	}
}

func TestListDesignsFiltersByProjectAndRefusesOtherFilters(t *testing.T) {
	ctx := context.Background()
	svc, projects, dv0, dv1 := seriesDesigns(t)
	a := save(t, svc, &webapi.Design{Series: dv0})
	b := save(t, svc, &webapi.Design{Series: dv1})
	save(t, svc, &webapi.Design{Title: "elsewhere"})
	s, err := projects.GetSeries(ctx, &webapi.GetSeriesRequest{Name: dv0})
	if err != nil {
		t.Fatal(err)
	}
	mb := s.GetProject()
	names := func() []string {
		t.Helper()
		list, err := svc.ListDesigns(ctx, &webapi.ListDesignsRequest{Filter: `project = "` + mb + `"`})
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, d := range list.GetDesigns() {
			out = append(out, d.GetName())
		}
		return out
	}
	if got, want := names(), []string{a.GetName(), b.GetName()}; !slices.Equal(got, want) && !slices.Equal(got, []string{want[1], want[0]}) {
		t.Errorf("project filter = %v; want the designs in DV0 and DV1, %v", got, want)
	}
	if _, err := projects.UpdateSeries(ctx, &webapi.UpdateSeriesRequest{Series: &webapi.Series{Name: dv1, Project: service.GlobalProject}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"project"}}}); err != nil {
		t.Fatal(err)
	}
	if got := names(); !slices.Equal(got, []string{a.GetName()}) {
		t.Errorf("project filter after DV1 moved to %s = %v; want DV0's design alone", service.GlobalProject, got)
	}
	if _, err := svc.ListDesigns(ctx, &webapi.ListDesignsRequest{Filter: `project = "projects/none"`}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("filter on a missing project = %v, want ErrNotFound", err)
	}
	for _, f := range []string{`title = "x"`, `series`, `series = memory_unit`} {
		if _, err := svc.ListDesigns(ctx, &webapi.ListDesignsRequest{Filter: f}); !errors.Is(err, service.ErrInvalidArgument) {
			t.Errorf("filter %q = %v, want ErrInvalidArgument", f, err)
		}
	}
}

func TestListDesignsPagesAndReportsUnreachable(t *testing.T) {
	ctx := context.Background()
	copyOfG := projects.Tree{Mount: "copy", FS: fstest.MapFS{
		"g/design.yaml": {Data: []byte("name: g\nentry: g.edn\n")},
		"g/g.edn":       {Data: []byte("(edif g)")},
		"h/design.yaml": {Data: []byte("name: h\nentry: h.edn\n")},
		"h/h.edn":       {Data: []byte("(edif h)")},
		"k/design.yaml": {Data: []byte("name: k\nentry: k.edn\n")},
		"k/k.edn":       {Data: []byte("(edif k)")},
	}}
	svc := service.NewDesignService(service.NewDesignCatalog(nil, projects.NewMountedDesigns(tutorial(), copyOfG)), nil)
	var names []string
	for token, pages := "", 0; ; pages++ {
		if pages > 10 {
			t.Fatalf("paging has not ended after %d pages, at %v", pages, names)
		}
		page, err := svc.ListDesigns(ctx, &webapi.ListDesignsRequest{PageSize: 1, PageToken: token})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.GetUnreachable()) != 1 || page.GetUnreachable()[0] != "designs/g" {
			t.Errorf("unreachable = %v, want designs/g", page.GetUnreachable())
		}
		for _, d := range page.GetDesigns() {
			names = append(names, d.GetName())
		}
		if token = page.GetNextPageToken(); token == "" {
			break
		}
	}
	if len(names) != 2 || names[0] != "designs/h" || names[1] != "designs/k" {
		t.Errorf("paged designs = %v, want designs/h then designs/k", names)
	}
}

// A folder's files go in as artifacts the server groups, the root sheet with its sheets and the board
// apart, and a README is left out (agni issue 1719).
func TestImportDesignFilesGroupsAFolderIntoArtifacts(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := designService(t)
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "bb"}); err != nil {
		t.Fatal(err)
	}
	folder := map[string]string{
		"design.yaml":         "entry: bb.kicad_sch\n",
		"bb.kicad_pro":        "{}",
		"bb.kicad_sch":        `(kicad_sch (sheet (property "Sheetfile" "sub/power.kicad_sch")))`,
		"sub/power.kicad_sch": "(kicad_sch)",
		"bb.kicad_pcb":        "(kicad_pcb)",
		"README.md":           "notes",
	}
	unsent := blobs{}.files(folder)
	if _, err := svc.ImportDesignFiles(ctx, &webapi.ImportDesignFilesRequest{Parent: "designs/bb", Files: unsent}); !errors.As(err, new(*service.BlobsMissingError)) {
		t.Fatalf("an import before the contents are sent = %v, want a BlobsMissingError", err)
	}
	resp, err := svc.ImportDesignFiles(ctx, &webapi.ImportDesignFilesRequest{Parent: "designs/bb", Files: b.files(folder)})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, a := range resp.GetArtifacts() {
		for _, f := range a.GetFiles() {
			got[a.GetName()] = append(got[a.GetName()], f.GetPath())
		}
	}
	if len(resp.GetArtifacts()) != 2 || len(got["designs/bb/artifacts/schematic"]) != 3 || len(got["designs/bb/artifacts/board"]) != 1 {
		t.Errorf("imported artifacts = %v; want a schematic of three files and a board of one", got)
	}
	if len(resp.GetUnread()) != 1 || resp.GetUnread()[0] != "README.md" {
		t.Errorf("unread = %v, want README.md", resp.GetUnread())
	}
	d, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/bb"})
	if err != nil || !storedEntry("bb", "schematic/bb.kicad_sch").MatchString(d.GetEntryUri()) {
		t.Errorf("design = %v, %v; want the root sheet as entry", d, err)
	}
	two := b.files(map[string]string{"alpha.edn": "(edif alpha)", "beta.edn": "(edif beta)"})
	if _, err := svc.ImportDesignFiles(ctx, &webapi.ImportDesignFilesRequest{Parent: "designs/bb", Files: two}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("an import of two designs = %v, want ErrInvalidArgument", err)
	}
}

// A board picked on its own, or with its .kicad_pro, imports as one board artifact (agni issues 2205,
// 2206).
func TestImportDesignFilesTakesABoardAloneOrWithItsProject(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := designService(t)
	for id, picked := range map[string]map[string]string{
		"alone":   {"glasgow.kicad_pcb": "(kicad_pcb)"},
		"withpro": {"glasgow.kicad_pcb": "(kicad_pcb)", "glasgow.kicad_pro": "{}"},
	} {
		if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: id}); err != nil {
			t.Fatal(err)
		}
		resp, err := svc.ImportDesignFiles(ctx, &webapi.ImportDesignFilesRequest{Parent: "designs/" + id, Files: b.files(picked)})
		if err != nil {
			t.Errorf("%s: import = %v", id, err)
			continue
		}
		arts := resp.GetArtifacts()
		if len(arts) != 1 || arts[0].GetName() != "designs/"+id+"/artifacts/board" || arts[0].GetType() != webapi.ArtifactType_ARTIFACT_TYPE_BOARD || arts[0].GetEntry() != "glasgow.kicad_pcb" || len(arts[0].GetFiles()) != len(picked) {
			t.Errorf("%s: artifacts = %v, want one board artifact entered at glasgow.kicad_pcb holding %d files", id, arts, len(picked))
		}
	}
}

// An artifact added as a board takes a board and its project, and refuses a schematic with a message
// that says what the files read as (agni issue 2205).
func TestUpdateArtifactRefusesFilesThatAreNotTheTypeExpected(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := designService(t)
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "glas"}); err != nil {
		t.Fatal(err)
	}
	add := func(id string, expect webapi.ArtifactType, files map[string]string) (*webapi.Artifact, error) {
		return svc.UpdateArtifact(ctx, &webapi.UpdateArtifactRequest{
			Artifact:     &webapi.Artifact{Name: "designs/glas/artifacts/" + id, Files: b.files(files)},
			AllowMissing: true,
			ExpectType:   expect,
		})
	}
	a, err := add("board", webapi.ArtifactType_ARTIFACT_TYPE_BOARD, map[string]string{"glasgow.kicad_pcb": "(kicad_pcb)", "glasgow.kicad_pro": "{}"})
	if err != nil || a.GetType() != webapi.ArtifactType_ARTIFACT_TYPE_BOARD || a.GetEntry() != "glasgow.kicad_pcb" {
		t.Errorf("a board with its project = %v, %v; want a board entered at glasgow.kicad_pcb", a, err)
	}
	_, err = add("board-2", webapi.ArtifactType_ARTIFACT_TYPE_BOARD, map[string]string{"glasgow.kicad_sch": "(kicad_sch)"})
	if !errors.Is(err, service.ErrInvalidArgument) || !regexp.MustCompile(`read as a schematic, from glasgow.kicad_sch, not a board`).MatchString(err.Error()) {
		t.Errorf("a schematic added as a board = %v, want ErrInvalidArgument saying it reads as a schematic", err)
	}
	_, err = add("board-3", webapi.ArtifactType_ARTIFACT_TYPE_BOARD, map[string]string{"README.md": "notes"})
	if !errors.Is(err, service.ErrInvalidArgument) || !regexp.MustCompile(`not a board, and no reader opens them`).MatchString(err.Error()) {
		t.Errorf("a README added as a board = %v, want ErrInvalidArgument saying no reader opens it", err)
	}
	if _, err := add("bom", webapi.ArtifactType_ARTIFACT_TYPE_BOM, map[string]string{"bom.csv": "a,b"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a BOM expected = %v, want ErrInvalidArgument", err)
	}
	arts, err := svc.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/glas"})
	if err != nil || len(arts.GetArtifacts()) != 1 {
		t.Errorf("artifacts = %v, %v; want only the board, since a refused write writes nothing", arts.GetArtifacts(), err)
	}
}

// A design reads one schematic even when a netlist is its entry, and an artifact that holds a board
// no design reads is refused rather than kept unread.
func TestUpdateArtifactRefusesASecondSchematicAndAnUnreadBoard(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := designService(t)
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "two"}); err != nil {
		t.Fatal(err)
	}
	add := func(id string, files map[string]string) error {
		_, err := svc.UpdateArtifact(ctx, &webapi.UpdateArtifactRequest{Artifact: &webapi.Artifact{Name: "designs/two/artifacts/" + id, Files: b.files(files)}, AllowMissing: true})
		return err
	}
	if err := add("netlist", map[string]string{"n.edn": "(edif n)"}); err != nil {
		t.Fatal(err)
	}
	if err := add("schematic", map[string]string{"a.kicad_sch": "(kicad_sch)"}); err != nil {
		t.Fatal(err)
	}
	if err := add("schematic-2", map[string]string{"b.sch": "v {xschem version=3.4.5}\n"}); !errors.Is(err, service.ErrFailedPrecondition) || !regexp.MustCompile(`two schematics`).MatchString(err.Error()) {
		t.Errorf("a second schematic under a netlist = %v, want ErrFailedPrecondition naming two schematics", err)
	}
	err := add("board", map[string]string{"a.kicad_pcb": "(kicad_pcb)", "job/matrix/matrix": "STEP {\n}\n", "job/steps/pcb/profile": ""})
	if !errors.Is(err, service.ErrInvalidArgument) || !regexp.MustCompile(`a\.kicad_pcb`).MatchString(err.Error()) {
		t.Errorf("a .kicad_pcb beside an ODB++ job in one artifact = %v, want ErrInvalidArgument naming a.kicad_pcb", err)
	}
}

// A folder holding sheets its root never places imports the design its design.yaml names, and the
// other sheets are reported as not kept, as Jetson 1.1.0's folder holds two.
func TestImportDesignFilesKeepsTheDesignItsDescriptorNames(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := designService(t)
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "bb"}); err != nil {
		t.Fatal(err)
	}
	folder := map[string]string{
		"design.yaml":     "entry: bb.kicad_sch\n",
		"bb.kicad_pro":    "{}",
		"bb.kicad_sch":    `(kicad_sch (sheet (property "Sheetfile" "power.kicad_sch")))`,
		"power.kicad_sch": "(kicad_sch)",
		"stray.kicad_sch": "(kicad_sch)",
		"bb.kicad_pcb":    "(kicad_pcb)",
	}
	resp, err := svc.ImportDesignFiles(ctx, &webapi.ImportDesignFilesRequest{Parent: "designs/bb", Files: b.files(folder)})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.GetUnread()) != 1 || resp.GetUnread()[0] != "stray.kicad_sch" {
		t.Errorf("unread = %v, want the stray sheet alone", resp.GetUnread())
	}
	if d, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/bb"}); err != nil || !storedEntry("bb", "schematic/bb.kicad_sch").MatchString(d.GetEntryUri()) {
		t.Errorf("design = %v, %v; want the descriptor's entry", d, err)
	}
	delete(folder, "design.yaml")
	if _, err := svc.ImportDesignFiles(ctx, &webapi.ImportDesignFilesRequest{Parent: "designs/bb", Files: b.files(folder)}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("the same folder with no design.yaml = %v, want ErrInvalidArgument naming both designs", err)
	}
}

// An upload whose design.yaml extends a project the upload does not hold says so, since the design
// then reads without that project's config. An upload holding the project, and one naming no
// extends, say nothing (agni issue 2607).
func TestImportDesignFilesNamesAnExtendsTheUploadLeftOut(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := designService(t)
	for i, tc := range []struct {
		descriptor string
		more       map[string]string
		want       string
	}{
		{"entry: bb.kicad_sch\nextends: ../../project.yaml\n", nil, "../../project.yaml"},
		{"entry: bb.kicad_sch\nextends: team/project.yaml\n", map[string]string{"team/project.yaml": "name: team\n"}, ""},
		{"entry: bb.kicad_sch\n", nil, ""},
	} {
		id := fmt.Sprintf("bb%d", i)
		if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: id}); err != nil {
			t.Fatal(err)
		}
		folder := map[string]string{"design.yaml": tc.descriptor, "bb.kicad_sch": "(kicad_sch)"}
		for k, v := range tc.more {
			folder[k] = v
		}
		resp, err := svc.ImportDesignFiles(ctx, &webapi.ImportDesignFilesRequest{Parent: "designs/" + id, Files: b.files(folder)})
		if err != nil || resp.GetExtendsLeftOut() != tc.want {
			t.Errorf("importing a design.yaml of %q = extends_left_out %q, %v; want %q", tc.descriptor, resp.GetExtendsLeftOut(), err, tc.want)
		}
	}
}
