package service_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/service"
)

// symbolMount is one mount's files, by path, for a symbol pack that reads a mount folder.
type symbolMount struct {
	files map[string]string
	b     blobs
}

func (m symbolMount) Resolve(context.Context, string) (string, bool, error) { return "", true, nil }

func (m symbolMount) List(_ context.Context, _, under string) ([]service.MountFile, error) {
	var out []service.MountFile
	for p := range m.files {
		if under == "" || p == under || strings.HasPrefix(p, under+"/") {
			out = append(out, service.MountFile{Path: p, ID: p, Size: int64(len(m.files[p]))})
		}
	}
	return out, nil
}

func (m symbolMount) Fetch(_ context.Context, _ string, f service.MountFile) (string, bool, error) {
	sum := sha256.Sum256([]byte(m.files[f.Path]))
	h := "sha256:" + hex.EncodeToString(sum[:])
	m.b[h] = []byte(m.files[f.Path])
	return h, false, nil
}

// resourcesOver is a draft service with symbol packs and modules over one fresh folder store, the
// packs reading mount kicad from mount.
func resourcesOver(t *testing.T, b blobs, mount map[string]string) (*service.SymbolPackService, *service.ModuleService, *service.PackDraftService) {
	t.Helper()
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
	// A committed symbol's bytes go to the store's blobs, and the test's own go to b.
	source := func(ctx context.Context, h string) ([]byte, bool) {
		if v, ok := store.Blobs().Get(h); ok {
			return v, true
		}
		return b.source(ctx, h)
	}
	readers := func(_ context.Context, name string) (service.MountReader, error) {
		if name != "kicad" {
			return nil, service.ErrNotFound
		}
		return symbolMount{files: mount, b: b}, nil
	}
	libs, sets := libraryAndRuleSets(t, b)
	drafts := service.NewPackDraftService(nil, libs, sets)
	packs := service.NewSymbolPackService(service.NewSymbolPackKeeper(keep("symbolpacks", "symbolPacks/", "@symbolpacks"), source).WithLinks(readers, "uploads", nil, nil), drafts)
	mods := service.NewModuleService(service.NewModuleKeeper(keep("modules", "modules/", "@modules"), source), drafts)
	return packs, mods, drafts
}

// A pack of its own files answers a key as the loader would: the path, a KiCad nickname, then a
// base name anywhere in the pack. A batch lists the keys it does not answer (agni issue 2644).
func TestASymbolPackAnswersKeysAsTheLoaderDoes(t *testing.T) {
	ctx := context.Background()
	b := blobs{}
	packs, _, _ := resourcesOver(t, b, nil)
	files := b.files(map[string]string{"devices/res.sym": "res v1", "Device.kicad_sym": "(kicad_symbol_lib)"})
	if _, err := packs.ImportSymbolPackFiles(ctx, &webapi.ImportSymbolPackFilesRequest{SymbolPackId: "house", Title: "House", Files: files}); err != nil {
		t.Fatal(err)
	}
	got, err := packs.BatchGetSymbols(ctx, &webapi.BatchGetSymbolsRequest{Parent: "symbolPacks/house", Keys: []string{"devices/res.sym", "res.sym", "Device", "missing.sym"}})
	if err != nil {
		t.Fatal(err)
	}
	var seen []string
	for _, s := range got.GetSymbols() {
		seen = append(seen, s.GetKey()+"="+s.GetFile()+":"+string(s.GetContent()))
	}
	want := []string{"devices/res.sym=devices/res.sym:res v1", "res.sym=devices/res.sym:res v1", "Device=Device.kicad_sym:(kicad_symbol_lib)"}
	if strings.Join(seen, "|") != strings.Join(want, "|") || strings.Join(got.GetMissing(), ",") != "missing.sym" {
		t.Errorf("answered %v, missing %v; want %v and missing.sym", seen, got.GetMissing(), want)
	}
	one, err := packs.GetSymbol(ctx, &webapi.GetSymbolRequest{Name: "symbolPacks/house/symbols/devices%2Fres.sym"})
	if err != nil || string(one.GetContent()) != "res v1" {
		t.Errorf("GetSymbol = %v (%v), want res v1", one, err)
	}
	if _, err := packs.GetSymbol(ctx, &webapi.GetSymbolRequest{Name: "symbolPacks/house/symbols/missing.sym"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("a key the pack does not answer = %v, want NOT_FOUND", err)
	}
}

// A symbol written into a draft shows through the draft, not in the pack, until the draft commits,
// and then the pack answers with the new bytes.
func TestASymbolGoesIntoADraftAndCommits(t *testing.T) {
	ctx := context.Background()
	b := blobs{}
	packs, _, drafts := resourcesOver(t, b, nil)
	if _, err := packs.ImportSymbolPackFiles(ctx, &webapi.ImportSymbolPackFilesRequest{SymbolPackId: "house", Files: b.files(map[string]string{"res.sym": "res v1"})}); err != nil {
		t.Fatal(err)
	}
	const draft = "symbolPacks/house/drafts/d"
	if _, err := packs.CreateSymbol(ctx, &webapi.CreateSymbolRequest{Parent: "symbolPacks/house", Symbol: &webapi.Symbol{Key: "cap.sym", Content: []byte("cap v1")}, Draft: draft}); err != nil {
		t.Fatal(err)
	}
	if _, err := packs.UpdateSymbol(ctx, &webapi.UpdateSymbolRequest{Symbol: &webapi.Symbol{Name: "symbolPacks/house/symbols/res.sym", Content: []byte("res v2")}, Draft: draft}); err != nil {
		t.Fatal(err)
	}
	if _, err := packs.CreateSymbol(ctx, &webapi.CreateSymbolRequest{Parent: "symbolPacks/house", Symbol: &webapi.Symbol{Key: "cap.sym"}, Draft: draft}); !errors.Is(err, service.ErrAlreadyExists) {
		t.Errorf("a second cap.sym = %v, want ALREADY_EXISTS", err)
	}
	inDraft, err := packs.GetSymbolPack(ctx, &webapi.GetSymbolPackRequest{Name: "symbolPacks/house", Draft: draft})
	if err != nil || len(inDraft.GetFiles()) != 2 {
		t.Fatalf("through the draft the pack holds %v (%v), want cap.sym and res.sym", inDraft.GetFiles(), err)
	}
	if got, _ := packs.GetSymbol(ctx, &webapi.GetSymbolRequest{Name: "symbolPacks/house/symbols/res.sym"}); string(got.GetContent()) != "res v1" {
		t.Errorf("before the commit res.sym reads %q, want res v1", got.GetContent())
	}
	if _, err := drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: draft}); err != nil {
		t.Fatal(err)
	}
	got, err := packs.BatchGetSymbols(ctx, &webapi.BatchGetSymbolsRequest{Parent: "symbolPacks/house", Keys: []string{"res.sym", "cap.sym"}})
	if err != nil || len(got.GetSymbols()) != 2 || string(got.GetSymbols()[0].GetContent()) != "res v2" || string(got.GetSymbols()[1].GetContent()) != "cap v1" {
		t.Errorf("after the commit = %v (%v), want res v2 and cap v1", got.GetSymbols(), err)
	}
	if _, err := packs.DeleteSymbol(ctx, &webapi.DeleteSymbolRequest{Name: "symbolPacks/house/symbols/gone.sym", Draft: "symbolPacks/house/drafts/e"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("deleting a symbol the pack lacks = %v, want NOT_FOUND", err)
	}
}

// A pack may read a mount folder instead. Create checks the folder holds files, and a symbol write
// to such a pack is refused, since its symbols change at the mount.
func TestASymbolPackReadsAMountFolder(t *testing.T) {
	ctx := context.Background()
	b := blobs{}
	packs, _, _ := resourcesOver(t, b, map[string]string{"symbols/analog/opamp.sym": "opamp", "README": "x"})
	if _, err := packs.CreateSymbolPack(ctx, &webapi.CreateSymbolPackRequest{SymbolPack: &webapi.SymbolPack{Title: "KiCad stock", Config: &webapi.SymbolPackConfig{Folder: "mount://kicad/nothing"}}}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a folder holding no files = %v, want INVALID_ARGUMENT", err)
	}
	p, err := packs.CreateSymbolPack(ctx, &webapi.CreateSymbolPackRequest{SymbolPack: &webapi.SymbolPack{Title: "KiCad stock", Config: &webapi.SymbolPackConfig{Folder: "mount://kicad/symbols"}}})
	if err != nil || p.GetName() != "symbolPacks/kicad-stock" {
		t.Fatalf("created %v (%v), want symbolPacks/kicad-stock", p.GetName(), err)
	}
	got, err := packs.GetSymbol(ctx, &webapi.GetSymbolRequest{Name: "symbolPacks/kicad-stock/symbols/opamp.sym"})
	if err != nil || got.GetFile() != "analog/opamp.sym" || string(got.GetContent()) != "opamp" {
		t.Errorf("opamp.sym = %v (%v), want analog/opamp.sym from the mount", got, err)
	}
	list, err := packs.ListSymbols(ctx, &webapi.ListSymbolsRequest{Parent: "symbolPacks/kicad-stock"})
	if err != nil || len(list.GetSymbols()) != 1 {
		t.Errorf("ListSymbols = %v (%v), want analog/opamp.sym alone, the README left out", list.GetSymbols(), err)
	}
	if _, err := packs.CreateSymbol(ctx, &webapi.CreateSymbolRequest{Parent: "symbolPacks/kicad-stock", Symbol: &webapi.Symbol{Key: "x.sym"}, Draft: "symbolPacks/kicad-stock/drafts/d"}); !errors.Is(err, service.ErrFailedPrecondition) {
		t.Errorf("a symbol write to a mount pack = %v, want FAILED_PRECONDITION", err)
	}
}

// A refusal names the line and column jaala's parser stopped at, so the module page can point at it
// (agni issue 2683).
func TestAModuleRefusalNamesItsLine(t *testing.T) {
	ctx := context.Background()
	_, mods, _ := resourcesOver(t, blobs{}, nil)
	text := "a(?n: net) :- net.rail(?n);\nb(?n: net) :- net.rail(?n"
	_, err := mods.CreateModule(ctx, &webapi.CreateModuleRequest{Module: &webapi.Module{Config: &webapi.ModuleConfig{Path: "house", Text: text}}})
	if !errors.Is(err, service.ErrInvalidArgument) || !strings.Contains(err.Error(), "modules/house does not load at line 2, column ") {
		t.Errorf("refusal = %v, want INVALID_ARGUMENT naming line 2", err)
	}
}

// A module that does not parse is refused where it is written, at Create and in a draft. A good edit
// shows through its draft and lands on commit.
func TestAModuleIsCheckedWhereItIsWritten(t *testing.T) {
	ctx := context.Background()
	_, mods, drafts := resourcesOver(t, blobs{}, nil)
	if _, err := mods.CreateModule(ctx, &webapi.CreateModuleRequest{Module: &webapi.Module{Config: &webapi.ModuleConfig{Path: "house", Text: "broken(:- ."}}}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a module that does not parse = %v, want INVALID_ARGUMENT", err)
	}
	m, err := mods.CreateModule(ctx, &webapi.CreateModuleRequest{Module: &webapi.Module{Config: &webapi.ModuleConfig{Path: "house", Text: "pmic_rail(?n: net) :- net.rail(?n), str.prefix(?n, \"PMIC_\");"}}})
	if err != nil || m.GetName() != "modules/house" {
		t.Fatalf("created %v (%v), want modules/house", m.GetName(), err)
	}
	const draft = "modules/house/drafts/d"
	if _, err := mods.UpdateModule(ctx, &webapi.UpdateModuleRequest{Module: &webapi.Module{Name: "modules/house", Config: &webapi.ModuleConfig{Text: "broken(:- ."}}, Draft: draft, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"config.text"}}}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a draft edit that does not parse = %v, want INVALID_ARGUMENT", err)
	}
	if _, err := mods.UpdateModule(ctx, &webapi.UpdateModuleRequest{Module: &webapi.Module{Name: "modules/house", Config: &webapi.ModuleConfig{Text: "pmic_rail(?n: net) :- net.rail(?n);"}}, Draft: draft, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"config.text"}}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := mods.GetModule(ctx, &webapi.GetModuleRequest{Name: "modules/house"}); got.GetConfig().GetText() != "pmic_rail(?n: net) :- net.rail(?n), str.prefix(?n, \"PMIC_\");" {
		t.Errorf("before the commit the module reads %q", got.GetConfig().GetText())
	}
	if got, _ := mods.GetModule(ctx, &webapi.GetModuleRequest{Name: "modules/house", Draft: draft}); got.GetConfig().GetText() != "pmic_rail(?n: net) :- net.rail(?n);" || got.GetConfig().GetPath() != "house" {
		t.Errorf("through the draft the module reads %v", got.GetConfig())
	}
	if _, err := drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: draft}); err != nil {
		t.Fatal(err)
	}
	if got, _ := mods.GetModule(ctx, &webapi.GetModuleRequest{Name: "modules/house"}); got.GetConfig().GetText() != "pmic_rail(?n: net) :- net.rail(?n);" {
		t.Errorf("after the commit the module reads %q", got.GetConfig().GetText())
	}
}
