package fshost

import (
	"context"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
)

func testMounts() []Mount {
	return []Mount{
		{Name: "b", FS: MemFS(map[string][]byte{"x/y.txt": []byte("y"), "top.txt": []byte("t")})},
		{Name: "a", FS: MemFS(map[string][]byte{"one.txt": []byte("1")})},
		// A repeated name is ignored, so the root serves the first "a".
		{Name: "a", FS: MemFS(map[string][]byte{"shadow.txt": []byte("s")})},
	}
}

// TestRootIsAnFS runs the standard library's fs.FS conformance checks over a composed root.
// fs.WalkDir, fs.Sub and the readers all rely on that conformance.
func TestRootIsAnFS(t *testing.T) {
	if err := fstest.TestFS(Root(testMounts()), "a/one.txt", "b/top.txt", "b/x/y.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := Root(testMounts()).Open("a/shadow.txt"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a repeated mount name was served: %v", err)
	}
}

func TestHostResolvesAURIOnlyInsideItsMount(t *testing.T) {
	h := New(testMounts()...)
	cases := []struct {
		uri  mounts.URI
		want string
		err  error
	}{
		{mounts.URI{Mount: "b", Path: "x/y.txt"}, "b/x/y.txt", nil},
		{mounts.URI{Mount: "b", Path: ""}, "b", nil},
		{mounts.URI{Mount: "nope", Path: "x"}, "", service.ErrNotFound},
		{mounts.URI{Mount: "b", Path: "../a/one.txt"}, "", service.ErrInvalidPath},
	}
	for _, c := range cases {
		got, err := h.view().name(c.uri)
		if got != c.want || !errors.Is(err, c.err) || (c.err == nil) != (err == nil) {
			t.Errorf("name(%+v) = %q, %v; want %q, %v", c.uri, got, err, c.want, c.err)
		}
	}
	entries, err := h.Workspace().ListDir(context.Background(), mounts.URI{Mount: "b", Path: ""})
	if err != nil || len(entries) != 2 {
		t.Errorf("ListDir(b) = %v, %v; want top.txt and x", entries, err)
	}
}

// TestNoHostFilesystem checks that every read in the package goes through an fs.FS, so the same
// code serves an in-memory tree in a browser. An os or path/filepath import is the bug shape. It
// works on a server and fails in every host with no filesystem.
func TestNoHostFilesystem(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		pf, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		checked++
		for _, imp := range pf.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			if p == "os" || p == "path/filepath" || p == "syscall/js" {
				t.Errorf("%s imports %s", f, p)
			}
		}
	}
	if checked == 0 {
		t.Fatal("checked no source files, so this guard would pass over nothing")
	}
}

// changingMounts is a Source whose mounts change between reads, as a server's mount table does.
type changingMounts struct{ ms []Mount }

func (c *changingMounts) Mounts() []Mount { return c.ms }

func TestAHostOverASourceServesItsMountsAsTheyStandAtEachRead(t *testing.T) {
	src := &changingMounts{}
	h := NewFrom(src)
	ctx := context.Background()
	u := mounts.URI{Mount: "late", Path: "a.txt"}
	if _, err := h.Workspace().ReadFile(ctx, u); !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("a read before the mount exists = %v, want not found", err)
	}
	src.ms = []Mount{{Name: "late", FS: fstest.MapFS{"a.txt": {Data: []byte("one")}}}}
	if b, err := h.Workspace().ReadFile(ctx, u); err != nil || string(b) != "one" {
		t.Fatalf("a read after the mount was added = %q, %v; want one", b, err)
	}
	src.ms = nil
	if _, err := h.Workspace().ReadFile(ctx, u); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("a read after the mount was dropped = %v, want not found", err)
	}
}

// privateMounts guards the mount "private" with a source no caller may read.
type privateMounts struct{}

func (privateMounts) Guarding(mount string) string {
	if mount == "private" {
		return "github://acme/private"
	}
	return ""
}

func (privateMounts) CanRead(context.Context, string) error {
	return fmt.Errorf("%w: not yours", service.ErrPermissionDenied)
}

func TestAGuardedHostRefusesAMountTheCallerMayNotRead(t *testing.T) {
	files := fstest.MapFS{"board.kicad_sch": {Data: []byte("(kicad_sch)")}}
	h := New(Mount{Name: "private", FS: files}, Mount{Name: "open", FS: files}).WithGuard(service.NewAccessGuard(privateMounts{}, ""))
	ctx := context.Background()
	if _, err := h.DesignHash(ctx, mounts.URI{Mount: "private", Path: "board.kicad_sch"}); !errors.Is(err, service.ErrPermissionDenied) {
		t.Errorf("DesignHash in the private mount = %v, want permission denied", err)
	}
	if _, err := h.Workspace().ReadFile(ctx, mounts.URI{Mount: "private", Path: "board.kicad_sch"}); !errors.Is(err, service.ErrPermissionDenied) {
		t.Errorf("ReadFile in the private mount = %v, want permission denied", err)
	}
	if hash, err := h.DesignHash(ctx, mounts.URI{Mount: "open", Path: "board.kicad_sch"}); err != nil || hash == "" {
		t.Errorf("DesignHash in the open mount = %q, %v; want a hash", hash, err)
	}
}

func TestAHostReadsItsHostFoldersAndNoURINamesThem(t *testing.T) {
	syms, models := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(syms, "r.sym"), []byte("v {xschem}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(models, "R.3dshapes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(models, "R.3dshapes", "r.step"), []byte("ISO-10303-21;"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := New(Mount{Name: "m", FS: fstest.MapFS{"top.sch": {Data: []byte("v {xschem}")}}}).WithHostFolders([]fs.FS{os.DirFS(syms)}, []fs.FS{os.DirFS(models)}, map[string]fs.FS{"ANT3DMDL": os.DirFS(models)})
	v := h.view()
	for _, name := range []string{v.loader.SymbolPaths[0] + "/r.sym", v.loader.ModelPaths[0] + "/R.3dshapes/r.step", v.loader.ModelVars["ANT3DMDL"] + "/R.3dshapes/r.step"} {
		if _, err := fs.ReadFile(v.root, name); err != nil {
			t.Errorf("the loader can't read %s: %v", name, err)
		}
	}
	if got := h.Mounts(); len(got) != 1 || got[0].Name != "m" {
		t.Errorf("Mounts = %v, want only m", got)
	}
	if _, err := h.Workspace().ReadFile(context.Background(), mounts.URI{Mount: v.loader.SymbolPaths[0], Path: "r.sym"}); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("a URI naming a host folder read it: %v", err)
	}
}
