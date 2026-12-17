package service_test

import (
	"context"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"google.golang.org/protobuf/proto"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/service"
	"github.com/panyam/agni/stdlib/lib"
)

// legacyProjects are project records whose one project named default libraries before agni issue
// 2692. They read back until the project's first write, as a store that drops the field on write.
type legacyProjects struct {
	*service.MemProjectRecords
	project   string
	libraries []string
}

func (r *legacyProjects) LegacyDefaultLibraries(context.Context) (map[string][]string, error) {
	if r.project == "" || len(r.libraries) == 0 {
		return nil, nil
	}
	return map[string][]string{r.project: r.libraries}, nil
}

func (r *legacyProjects) Update(ctx context.Context, id string, update func(*webapi.Project) error) (*webapi.Project, error) {
	p, err := r.MemProjectRecords.Update(ctx, id, update)
	if err == nil && p.GetName() == r.project {
		r.libraries = nil
	}
	return p, err
}

var _ service.LegacyProjectLibraries = (*legacyProjects)(nil)

// conversion is a library store holding libraries lab and esd, a project that names lab, a design
// that names esd, and a keeper per kind they convert into, all over one fresh folder store.
type conversion struct {
	service.LibraryConversion
	kept            map[string]*service.KeptService
	project, design string
	legacy          *legacyProjects
	logged          *[]string
}

func conversionOver(t *testing.T) conversion {
	t.Helper()
	ctx := context.Background()
	svc, b, _ := designService(t)
	legacy := &legacyProjects{MemProjectRecords: service.NewMemProjectRecords()}
	series := service.NewMemSeriesRecords()
	projs := service.NewProjectService(nil).WithRecords(legacy).WithSeries(series)
	svc.WithProjects(projs).WithSeries(series)
	projs.WithDesigns(svc)
	p, err := projs.CreateProject(ctx, &webapi.CreateProjectRequest{Project: &webapi.Project{Title: "MotherBoard"}})
	if err != nil {
		t.Fatal(err)
	}
	ser, err := projs.CreateSeries(ctx, &webapi.CreateSeriesRequest{Series: &webapi.Series{Project: p.GetName()}})
	if err != nil {
		t.Fatal(err)
	}
	legacy.project, legacy.libraries = p.GetName(), []string{"libraries/lab"}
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
	d := save(t, svc, &webapi.Design{Series: ser.GetName()})
	if err := service.SetLegacyLibraries(ctx, svc, d.GetName(), []string{"libraries/esd"}); err != nil {
		t.Fatal(err)
	}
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
		Log:     func(format string, args ...any) { logged = append(logged, format) },
		ReadLib: readLib,
	}
	return conversion{LibraryConversion: c, kept: kept, project: p.GetName(), design: d.GetName(), legacy: legacy, logged: &logged}
}

// Each library converts into a record per kind it holds, the project and the design that named
// libraries name those records instead, and the libraries are gone (agni issue 2692).
func TestStoredLibrariesConvertIntoTheKindsAReadConfigNames(t *testing.T) {
	ctx := context.Background()
	cv := conversionOver(t)
	c, kept, project, design := cv.LibraryConversion, cv.kept, cv.project, cv.design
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
	if !proto.Equal(p.GetReadConfig(), wantRead) || !slices.Equal(p.GetCheckConfig().GetModules(), []string{"modules/house"}) {
		t.Errorf("project reads %v, checks %v; want %v and [modules/house]", p.GetReadConfig(), p.GetCheckConfig(), wantRead)
	}
	if legacy, err := cv.legacy.LegacyDefaultLibraries(ctx); err != nil || len(legacy) != 0 {
		t.Errorf("after the conversion the project store reads default libraries %v (%v), want none", legacy, err)
	}
	d, err := c.Designs.GetDesign(ctx, &webapi.GetDesignRequest{Name: design})
	if err != nil {
		t.Fatal(err)
	}
	if d.GetReadConfig().GetLexicon() != "lexicons/esd" || d.GetReadConfig().GetBomMapping() != "bomMappings/esd" {
		t.Errorf("design reads %v; want esd's lexicon and mapping", d.GetReadConfig())
	}
	// It reads its project's symbol packs and its own lexicon, as the layering did.
	got, err := c.Designs.AttachedPacks(ctx, design, false)
	if err != nil || !slices.Equal(got, []string{"symbolPacks/lab", "symbolPacks/lab-2", "lexicons/esd", "bomMappings/esd", "partLists/lab", "modules/house"}) {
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
	cv := conversionOver(t)
	c, kept, logged := cv.LibraryConversion, cv.kept, cv.logged
	drafts, _ := draftsOver(t)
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

// A design whose record named libraries names the converted records afterwards and no libraries, so
// a later conversion leaves it alone. A library that reappears in the store under the same name
// changes nothing the design reads (agni issue 2692).
func TestAConvertedDesignNamesNoLibraries(t *testing.T) {
	ctx := context.Background()
	cv := conversionOver(t)
	c, design := cv.LibraryConversion, cv.design
	if n, err := service.ConvertLibraries(ctx, c); err != nil || n != 2 {
		t.Fatalf("ConvertLibraries = %d, %v; want 2 converted", n, err)
	}
	want := []string{"symbolPacks/lab", "symbolPacks/lab-2", "lexicons/esd", "bomMappings/esd", "partLists/lab", "modules/house"}
	if got, err := c.Designs.AttachedPacks(ctx, design, false); err != nil || !slices.Equal(got, want) {
		t.Fatalf("AttachedPacks = %v, %v; want %v", got, err, want)
	}
	if n, err := service.ConvertLibraries(ctx, c); err != nil || n != 0 {
		t.Errorf("a second ConvertLibraries = %d, %v; want nothing to convert", n, err)
	}
	// Were the design's record still naming libraries/esd, this library's symbol folder would join
	// the symbol packs it reads.
	esd := &storepb.KeptRecord{Title: "ESD", Config: &webapi.AnalysisConfig{SymbolPathUris: []string{"mount://kicad/esd"}}}
	if _, err := c.Libraries.CreateRecord(ctx, "esd", esd, c.Blobs); err != nil {
		t.Fatal(err)
	}
	if n, err := service.ConvertLibraries(ctx, c); err != nil || n != 1 {
		t.Fatalf("ConvertLibraries of the new esd = %d, %v; want 1 converted", n, err)
	}
	if got, err := c.Designs.AttachedPacks(ctx, design, false); err != nil || !slices.Equal(got, want) {
		t.Errorf("after esd converts again, AttachedPacks = %v, %v; want %v as before", got, err, want)
	}
}

// readLib reads a lib folder through stdlib/lib, as agni serve passes it to the conversion.
func readLib(files map[string][]byte) ([]*webapi.LibraryModule, int, error) {
	fsys := fstest.MapFS{}
	for p, b := range files {
		fsys[p] = &fstest.MapFile{Data: b}
	}
	read, docs, err := lib.Read(fsys)
	if err != nil {
		return nil, 0, err
	}
	var out []*webapi.LibraryModule
	for _, m := range read {
		out = append(out, &webapi.LibraryModule{Path: m.Path, Text: m.Text})
	}
	return out, len(docs), nil
}
