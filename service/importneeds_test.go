package service_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/service"
)

// importInRounds imports local the way the page and `agni designs push` do. It sends the manifest,
// uploads only the contents each answer names, and asks again until nothing is missing. It returns
// the answer, every path the server asked for, and the rounds it took.
func importInRounds(t *testing.T, svc *service.DesignService, held blobs, parent string, local map[string]string) (*webapi.ImportDesignFilesResponse, []string, int, error) {
	t.Helper()
	all := blobs{}
	manifest := all.files(local)
	pathOf := map[string][]string{}
	for _, f := range manifest {
		pathOf[f.GetSha256()] = append(pathOf[f.GetSha256()], f.GetPath())
	}
	var asked []string
	for round := 1; round <= 10; round++ {
		resp, err := svc.ImportDesignFiles(context.Background(), &webapi.ImportDesignFilesRequest{Parent: parent, Files: manifest})
		var bm *service.BlobsMissingError
		if !errors.As(err, &bm) {
			slices.Sort(asked)
			return resp, asked, round, err
		}
		for _, h := range bm.Hashes {
			if _, ok := held[h]; ok {
				t.Fatalf("round %d asked again for %v, which it holds", round, pathOf[h])
			}
			held[h] = all[h]
			asked = append(asked, pathOf[h]...)
		}
	}
	t.Fatalf("%s took more than 10 rounds", parent)
	return nil, nil, 0, nil
}

// A folder's README and node_modules never go up. The server asks for the sheets in rounds as it
// reads them, and the design comes out as it does when every file was sent (agni issue 2204).
func TestImportDesignFilesAsksOnlyForTheFilesItReads(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := designService(t)
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "bb"}); err != nil {
		t.Fatal(err)
	}
	folder := map[string]string{
		"bb.kicad_pro":                   "{}",
		"bb.kicad_sch":                   `(kicad_sch (sheet (property "Sheetfile" "sub/power.kicad_sch")))`,
		"sub/power.kicad_sch":            `(kicad_sch (sheet (property "Sheetfile" "ldo.kicad_sch")))`,
		"sub/ldo.kicad_sch":              "(kicad_sch)",
		"bb.kicad_pcb":                   "(kicad_pcb)",
		"README.md":                      "notes",
		"node_modules/left-pad/index.js": "module.exports = 1",
		"renders/bb.png":                 "png",
	}
	first, err := svc.ImportDesignFiles(ctx, &webapi.ImportDesignFilesRequest{Parent: "designs/bb", Files: blobs{}.files(folder)})
	var bm *service.BlobsMissingError
	if !errors.As(err, &bm) {
		t.Fatalf("the first round = %v, %v; want a BlobsMissingError", first, err)
	}
	if want := []string{"README.md", "node_modules/left-pad/index.js", "renders/bb.png"}; !slices.Equal(bm.Unread, want) {
		t.Errorf("the first round's unread = %v, want %v", bm.Unread, want)
	}
	if got := bm.Detail().GetUnread(); !slices.Equal(got, bm.Unread) {
		t.Errorf("the wire detail's unread = %v, want %v", got, bm.Unread)
	}

	resp, asked, rounds, err := importInRounds(t, svc, b, "designs/bb", folder)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"bb.kicad_pcb", "bb.kicad_pro", "bb.kicad_sch", "sub/ldo.kicad_sch", "sub/power.kicad_sch"}; !slices.Equal(asked, want) {
		t.Errorf("the server asked for %v, want %v", asked, want)
	}
	if rounds < 2 || rounds > 4 {
		t.Errorf("the import took %d rounds, want 2 to 4", rounds)
	}
	got := map[string]int{}
	for _, a := range resp.GetArtifacts() {
		got[a.GetName()] = len(a.GetFiles())
	}
	if len(got) != 2 || got["designs/bb/artifacts/schematic"] != 4 || got["designs/bb/artifacts/board"] != 1 {
		t.Errorf("artifacts = %v, want a schematic of four files and a board of one", got)
	}
	if want := []string{"README.md", "node_modules/left-pad/index.js", "renders/bb.png"}; !slices.Equal(resp.GetUnread(), want) {
		t.Errorf("unread = %v, want %v", resp.GetUnread(), want)
	}
}

// Every example design folder, and each KiCad hierarchy the reader's tests hold, imports to the same
// artifacts when the server asks for files in rounds as when every file was sent first. A file the
// rounds leave out would change the artifacts, or fail the import (agni issue 2204).
func TestImportDesignFilesInRoundsMatchesSendingEverything(t *testing.T) {
	folders := map[string]map[string]string{}
	_ = filepath.WalkDir(filepath.Join("..", "examples"), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == service.DesignDescriptorName {
			folders[filepath.Dir(p)] = readFolder(t, filepath.Dir(p), func(string) bool { return true })
		}
		return nil
	})
	kicad := filepath.Join("..", "readers", "kicad", "testdata")
	roots, _ := filepath.Glob(filepath.Join(kicad, "hier_*_root.kicad_sch"))
	for _, r := range roots {
		stem := strings.TrimSuffix(filepath.Base(r), "_root.kicad_sch")
		local := readFolder(t, kicad, func(rel string) bool { return strings.HasPrefix(rel, stem+"_") || strings.HasPrefix(rel, stem+".") })
		local["README.md"] = "notes"
		folders[stem] = local
	}
	compared := 0
	for dir, local := range folders {
		ctx := context.Background()
		whole, wb, _ := designService(t)
		rounds, rb, _ := designService(t)
		for _, s := range []*service.DesignService{whole, rounds} {
			if _, err := s.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "d"}); err != nil {
				t.Fatal(err)
			}
		}
		want, werr := whole.ImportDesignFiles(ctx, &webapi.ImportDesignFilesRequest{Parent: "designs/d", Files: wb.files(local)})
		got, _, _, gerr := importInRounds(t, rounds, rb, "designs/d", local)
		if (werr == nil) != (gerr == nil) {
			t.Errorf("%s: sending everything = %v, in rounds = %v", dir, werr, gerr)
			continue
		}
		if werr != nil {
			if werr.Error() != gerr.Error() {
				t.Errorf("%s: sending everything refused with %q, in rounds with %q", dir, werr, gerr)
			}
			continue
		}
		if a, b := artifactFiles(want), artifactFiles(got); a != b {
			t.Errorf("%s: sending everything kept\n%s\nin rounds kept\n%s", dir, a, b)
		}
		if !slices.Equal(want.GetUnread(), got.GetUnread()) {
			t.Errorf("%s: unread %v sending everything, %v in rounds", dir, want.GetUnread(), got.GetUnread())
		}
		compared++
	}
	t.Logf("compared %d of %d folders", compared, len(folders))
	if compared < 20 {
		t.Errorf("compared %d folders that import, want at least 20 of %d", compared, len(folders))
	}
}

// readFolder reads the files under dir that keep takes, by their slash path in dir, leaving out
// hidden ones as the page does.
func readFolder(t *testing.T, dir string, keep func(rel string) bool) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(rel, ".") || strings.Contains(rel, "/.") || !keep(rel) {
			return nil
		}
		b, err := os.ReadFile(p)
		out[rel] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// artifactFiles lists each artifact's files by path and hash, one line each, in order.
func artifactFiles(r *webapi.ImportDesignFilesResponse) string {
	var lines []string
	for _, a := range r.GetArtifacts() {
		for _, f := range a.GetFiles() {
			lines = append(lines, strings.TrimPrefix(a.GetName(), "designs/d/artifacts/")+" "+f.GetPath()+" "+f.GetSha256())
		}
	}
	slices.Sort(lines)
	return strings.Join(lines, "\n")
}

// A folder past the server's caps is refused before any contents are asked for, naming the flag that
// raises the cap (agni issue 2204).
func TestImportDesignFilesRefusesAFolderPastItsCaps(t *testing.T) {
	ctx := context.Background()
	folder := map[string]string{"bb.kicad_sch": "(kicad_sch)", "bb.kicad_pcb": "(kicad_pcb)", "README.md": "0123456789"}
	for _, tc := range []struct {
		files int
		bytes int64
		want  string
	}{
		{2, 0, "--import-max-files"},
		{0, 20, "--import-max-bytes"},
	} {
		svc, _, _ := designService(t)
		svc.WithImportLimits(tc.files, tc.bytes)
		if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "bb"}); err != nil {
			t.Fatal(err)
		}
		_, err := svc.ImportDesignFiles(ctx, &webapi.ImportDesignFilesRequest{Parent: "designs/bb", Files: blobs{}.files(folder)})
		if !errors.Is(err, service.ErrInvalidArgument) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("caps %d files, %d bytes: %v, want ErrInvalidArgument naming %s", tc.files, tc.bytes, err, tc.want)
		}
	}
	svc, b, _ := designService(t)
	svc.WithImportLimits(3, 32)
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "bb"}); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := importInRounds(t, svc, b, "designs/bb", folder); err != nil {
		t.Errorf("a folder at both caps = %v, want it taken", err)
	}
}

// The design features follow what the store can do, so a page can say up front what it cannot (agni
// issue 2202).
func TestDesignFeaturesFollowTheStore(t *testing.T) {
	root := t.TempDir()
	if got := service.NewDesignService(nil, nil).Features(); len(got) != 0 {
		t.Errorf("no store: features %v, want none", got)
	}
	noFiles, err := projects.NewDirStore(filepath.Join(root, "a"), "", "uploads")
	if err != nil {
		t.Fatal(err)
	}
	if got := service.NewDesignService(service.NewDesignCatalog(noFiles), nil).Features(); !slices.Equal(got, []string{"design_store"}) {
		t.Errorf("a store with no uploads: features %v, want design_store", got)
	}
	full, err := projects.NewDirStore(filepath.Join(root, "b"), filepath.Join(root, "up"), "uploads")
	if err != nil {
		t.Fatal(err)
	}
	if got := service.NewDesignService(service.NewDesignCatalog(full), nil).Features(); !slices.Equal(got, []string{"design_store", "design_files"}) {
		t.Errorf("a store with uploads: features %v, want design_store and design_files", got)
	}
}
