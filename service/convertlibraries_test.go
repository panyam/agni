package service_test

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/service"
)

// conversionOver is a library store holding libraries lab and esd, a project that names lab, a
// design that names esd, and a keeper per kind they convert into, all over one fresh folder store.
func conversionOver(t *testing.T) (service.LibraryConversion, map[string]*service.KeptService, string, string, *[]string) {
	t.Helper()
	ctx := context.Background()
	svc, projs, dv0, _, b := seriesDesignsWithBlobs(t)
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
	source := func(ctx context.Context, h string) ([]byte, bool) {
		if v, ok := store.Blobs().Get(h); ok {
			return v, true
		}
		return b.source(ctx, h)
	}
	libs := keep("libraries", "libraries/", "@libraries")
	lab := &storepb.KeptRecord{Title: "Lab", Config: &webapi.AnalysisConfig{
		Conventions:    &configpb.NamingConvention{Lexicon: &configpb.NamingLexicon{Assign: []*configpb.Assignment{{Name: "a", Match: []string{"^A_"}, Sets: map[string]string{"role": "rail"}}}}},
		Bom:            &configpb.BomMapping{RefDesColumn: "Ref", MpnColumn: "MPN"},
		ApprovedParts:  []*ir.ApprovedPart{{PartNumber: "CAP-100N", Sources: []*ir.PartSource{{Mpn: "GRM155R61H104KE14D", Manufacturer: "Murata"}}}},
		SymbolPathUris: []string{"sym", "mount://kicad/symbols"},
		LibraryUris:    []string{"lib"},
	}, Files: b.files(map[string]string{
		"sym/devices/res.sym": "v {xschem version=3.4.5}",
		"sym/README.md":       "not a symbol",
		"lib/house.dl":        "pmic_rail(?n: net) :- net.rail(?n), str.prefix(?n, \"PMIC_\");",
	})}
	if _, err := libs.CreateRecord(ctx, "lab", lab, source); err != nil {
		t.Fatal(err)
	}
	esd := &storepb.KeptRecord{Title: "ESD", Config: &webapi.AnalysisConfig{
		Conventions: &configpb.NamingConvention{Lexicon: &configpb.NamingLexicon{Assign: []*configpb.Assignment{{Name: "e", Match: []string{"^ESD_"}, Sets: map[string]string{"role": "signal"}}}}},
		Bom:         &configpb.BomMapping{RefDesColumn: "Designator", MpnColumn: "Part"},
	}}
	if _, err := libs.CreateRecord(ctx, "esd", esd, source); err != nil {
		t.Fatal(err)
	}
	ser, err := projs.GetSeries(ctx, &webapi.GetSeriesRequest{Name: dv0})
	if err != nil {
		t.Fatal(err)
	}
	p, err := projs.GetProject(ctx, &webapi.GetProjectRequest{Name: ser.GetProject()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := projs.UpdateProject(ctx, &webapi.UpdateProjectRequest{Project: &webapi.Project{Name: p.GetName(), DefaultLibraries: []string{"libraries/lab"}}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"default_libraries"}}}); err != nil {
		t.Fatal(err)
	}
	d := save(t, svc, &webapi.Design{Series: dv0, Libraries: []string{"libraries/esd"}})
	kept := map[string]*service.KeptService{
		"lexicons":    service.NewLexiconKeeper(keep("lexicons", "lexicons/", "@lexicons"), source),
		"bomMappings": service.NewBomMappingKeeper(keep("bommappings", "bomMappings/", "@bommappings"), source),
		"partLists":   service.NewPartListKeeper(keep("partlists", "partLists/", "@partlists"), source),
		"symbolPacks": service.NewSymbolPackKeeper(keep("symbolpacks", "symbolPacks/", "@symbolpacks"), source),
		"modules":     service.NewModuleKeeper(keep("modules", "modules/", "@modules"), source),
	}
	var logged []string
	c := service.LibraryConversion{
		Libraries: libs, Blobs: source,
		Lexicons: kept["lexicons"], BomMappings: kept["bomMappings"], PartLists: kept["partLists"], SymbolPacks: kept["symbolPacks"], Modules: kept["modules"],
		Designs: svc, Projects: projs,
		Log: func(format string, args ...any) { logged = append(logged, format) },
	}
	return c, kept, p.GetName(), d.GetName(), &logged
}

// Each library converts into a record per kind it holds, the project and the design that named
// libraries name those records instead, and the libraries are gone (agni issue 2692).
func TestStoredLibrariesConvertIntoTheKindsAReadConfigNames(t *testing.T) {
	ctx := context.Background()
	c, kept, project, design, _ := conversionOver(t)
	n, err := service.ConvertLibraries(ctx, c)
	if err != nil || n != 2 {
		t.Fatalf("ConvertLibraries = %d, %v; want 2 converted", n, err)
	}
	for _, name := range []string{"lexicons/lab", "bomMappings/lab", "partLists/lab", "symbolPacks/lab", "symbolPacks/lab-2", "modules/house", "lexicons/esd", "bomMappings/esd"} {
		kind := name[:slices.Index([]byte(name), '/')]
		if _, err := kept[kind].Kept(ctx, name); err != nil {
			t.Errorf("%s after the conversion: %v", name, err)
		}
	}
	pack, err := kept["symbolPacks"].Kept(ctx, "symbolPacks/lab")
	if err != nil {
		t.Fatal(err)
	}
	if len(pack.GetFiles()) != 1 || pack.GetFiles()[0].GetPath() != "devices/res.sym" {
		t.Errorf("symbolPacks/lab holds %v, want devices/res.sym alone, keyed under its folder", pack.GetFiles())
	}
	if folder := pack.GetConfig().GetSymbolPathUris(); len(folder) != 0 {
		t.Errorf("symbolPacks/lab reads folder %v, want its own files", folder)
	}
	mount, _ := kept["symbolPacks"].Kept(ctx, "symbolPacks/lab-2")
	if got := mount.GetConfig().GetSymbolPathUris(); !slices.Equal(got, []string{"mount://kicad/symbols"}) {
		t.Errorf("symbolPacks/lab-2 reads %v, want the mount folder", got)
	}

	p, err := c.Projects.GetProject(ctx, &webapi.GetProjectRequest{Name: project})
	if err != nil {
		t.Fatal(err)
	}
	wantRead := &webapi.ReadConfig{Lexicon: "lexicons/lab", BomMapping: "bomMappings/lab", PartList: "partLists/lab", SymbolPacks: []string{"symbolPacks/lab", "symbolPacks/lab-2"}}
	if !proto.Equal(p.GetReadConfig(), wantRead) || !slices.Equal(p.GetCheckConfig().GetModules(), []string{"modules/house"}) || len(p.GetDefaultLibraries()) != 0 {
		t.Errorf("project reads %v, checks %v, libraries %v; want %v, [modules/house] and none", p.GetReadConfig(), p.GetCheckConfig(), p.GetDefaultLibraries(), wantRead)
	}
	d, err := c.Designs.GetDesign(ctx, &webapi.GetDesignRequest{Name: design})
	if err != nil {
		t.Fatal(err)
	}
	if d.GetReadConfig().GetLexicon() != "lexicons/esd" || d.GetReadConfig().GetBomMapping() != "bomMappings/esd" || len(d.GetLibraries()) != 0 {
		t.Errorf("design reads %v, libraries %v; want esd's lexicon and mapping and no libraries", d.GetReadConfig(), d.GetLibraries())
	}
	// It reads its project's symbol packs and its own lexicon, as the layering did.
	got, err := c.Designs.AttachedPacks(ctx, design, false)
	if err != nil || !slices.Equal(got, []string{"symbolPacks/lab", "symbolPacks/lab-2", "lexicons/esd", "bomMappings/esd", "partLists/lab"}) {
		t.Errorf("AttachedPacks = %v, %v", got, err)
	}

	if left, err := c.Libraries.Records(ctx); err != nil || len(left) != 0 {
		t.Errorf("the library store holds %d records after the conversion (%v), want none", len(left), err)
	}
	if n, err := service.ConvertLibraries(ctx, c); err != nil || n != 0 {
		t.Errorf("a second ConvertLibraries = %d, %v; want nothing to convert", n, err)
	}
}

// A record a library would convert into that exists already keeps what it holds, and the conversion
// says so.
func TestAConversionLeavesARecordThatExists(t *testing.T) {
	ctx := context.Background()
	c, kept, _, _, logged := conversionOver(t)
	drafts, _, _ := draftsOver(t)
	maps := service.NewBomMappingService(kept["bomMappings"], drafts)
	if _, err := maps.CreateBomMapping(ctx, &webapi.CreateBomMappingRequest{BomMappingId: "lab", BomMapping: &webapi.BomMapping{Mapping: &configpb.BomMapping{RefDesColumn: "RefDes", MpnColumn: "MPN"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ConvertLibraries(ctx, c); err != nil {
		t.Fatal(err)
	}
	m, err := maps.GetBomMapping(ctx, &webapi.GetBomMappingRequest{Name: "bomMappings/lab"})
	if err != nil || m.GetMapping().GetRefDesColumn() != "RefDes" {
		t.Errorf("bomMappings/lab reads ref des from %q (%v), want the RefDes it held", m.GetMapping().GetRefDesColumn(), err)
	}
	if !slices.Contains(*logged, "note: %s exists, so %s's %s is not copied into it") {
		t.Errorf("the conversion logged %v, want a note that bomMappings/lab exists", *logged)
	}
}
