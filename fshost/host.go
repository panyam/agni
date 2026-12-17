package fshost

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/panyam/agni/core/check/naming"
	"github.com/panyam/agni/core/graph"
	"github.com/panyam/agni/core/mesh"
	"github.com/panyam/agni/core/review"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/archivefs"
	"github.com/panyam/agni/internal/expect"
	"github.com/panyam/agni/readers/formats"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
)

// Host serves a mount table through the service ports. It is the fs.FS twin of the server's
// OS-backed adapters. For the same tree it behaves as they do, and the parity test in cmd/agni
// holds it to that.
type Host struct {
	src Source
	// fixed is the one view of a Source whose mounts never change, composed once.
	fixed *view
	sums  SumCache
	// hashRoot is what DesignHash walks, when it differs from root. WithHashMounts says why.
	hashRoot fs.FS
	// guard refuses a read the caller may not make. WithGuard sets it.
	guard *service.AccessGuard
	// folders are host folders a read may open beside the mounts, such as --symbol-path's, and base
	// is the loader that names them. WithHostFolders sets both.
	folders []Mount
	base    formats.Loader
}

// Source lists the mounts a Host serves. A Host asks it on every read, so a server's mount table,
// which gains and drops mounts while it runs, is served as it stands at each read.
type Source interface {
	Mounts() []Mount
}

// fixedMounts is a Source whose mounts never change, as New's are.
type fixedMounts []Mount

func (f fixedMounts) Mounts() []Mount { return f }

// view is the mounts a read sees, their composed tree and the loader that reads it.
type view struct {
	mounts []Mount
	root   fs.FS
	loader *formats.Loader
}

// New serves ms. Every read goes through one formats.Loader over the composed Root, and provenance
// records each file's path within its mount, as the server records it.
func New(ms ...Mount) *Host {
	h := &Host{src: fixedMounts(ms)}
	v := h.compose(ms)
	h.fixed = &v
	return h
}

// NewFrom serves the mounts src lists at each read.
func NewFrom(src Source) *Host {
	if f, ok := src.(fixedMounts); ok {
		return New(f...)
	}
	return &Host{src: src}
}

func (h *Host) compose(ms []Mount) view {
	root := Root(append(slices.Clone(ms), h.folders...))
	l := h.base
	l.FS, l.SourceName = root, withinMount
	return view{mounts: ms, root: root, loader: &l}
}

// WithHostFolders lets every read open the host folders a server is configured with, as a read off
// the host filesystem can (agni issue 864). symbols are searched for symbol libraries, as
// formats.Loader.SymbolPaths. models stand for a KiCad board's 3D model libraries, as ModelPaths.
// vars map a model path variable to its folder, as ModelVars. The caller opens each folder, since
// this package reads no host filesystem.
//
// Each folder is served under a mount name that no URI can name, since a mount name is lowercase, so
// a caller reads it only through a read that searches it.
func (h *Host) WithHostFolders(symbols, models []fs.FS, vars map[string]fs.FS) *Host {
	h.folders, h.base = nil, formats.Loader{}
	add := func(kind string, i int, dir fs.FS) string {
		name := fmt.Sprintf("%s-%d", kind, i)
		h.folders = append(h.folders, Mount{Name: name, FS: dir})
		return name
	}
	for i, d := range symbols {
		h.base.SymbolPaths = append(h.base.SymbolPaths, add("Symbols", i, d))
	}
	for i, d := range models {
		h.base.ModelPaths = append(h.base.ModelPaths, add("Models", i, d))
	}
	names := slices.Sorted(maps.Keys(vars))
	for i, v := range names {
		if h.base.ModelVars == nil {
			h.base.ModelVars = map[string]string{}
		}
		h.base.ModelVars[v] = add("Vars", i, vars[v])
	}
	if h.fixed != nil {
		v := h.compose(h.fixed.mounts)
		h.fixed = &v
	}
	return h
}

// WithGuard has every read check g first, so a caller who may not read a mount gets g's refusal
// rather than its files (agni issues 1728, 864). Nil reads everything.
func (h *Host) WithGuard(g *service.AccessGuard) *Host {
	h.guard = g
	return h
}

// at is the view a read of uri sees and uri's name in it, once the guard lets the caller read uri.
func (h *Host) at(ctx context.Context, uri mounts.URI) (view, string, error) {
	if err := h.guard.URI(ctx, uri); err != nil {
		return view{}, "", err
	}
	v := h.view()
	n, err := v.name(uri)
	return v, n, err
}

// view returns the mounts as they stand now.
func (h *Host) view() view {
	if h.fixed != nil {
		return *h.fixed
	}
	return h.compose(h.src.Mounts())
}

// WithHashMounts has DesignHash walk ms in place of the mounts New was given. ms names the same
// files. A browser engine holds a board back until a question reads it, and opening the placeholder
// marks the question as needing the board, so it hashes the mounts beneath that layer.
func (h *Host) WithHashMounts(ms ...Mount) *Host {
	h.hashRoot = Root(ms)
	return h
}

// Root is the composed tree, for a caller that needs the same name space the reads use.
func (h *Host) Root() fs.FS { return h.view().root }

// Mounts returns the mounts the host serves now.
func (h *Host) Mounts() []Mount { return h.view().mounts }

// withinMount drops a name's leading mount directory, so a locator names the file within its mount
// and never which mount served it (C28).
func withinMount(name string) string {
	if _, rest, ok := strings.Cut(name, "/"); ok {
		return rest
	}
	return name
}

// name maps a URI to its path in v's root. An unknown mount is service.ErrNotFound.
func (v view) name(uri mounts.URI) (string, error) {
	for _, m := range v.mounts {
		if m.Name == uri.Mount {
			n := path.Join(uri.Mount, uri.Path)
			if !fs.ValidPath(n) || (n != uri.Mount && !strings.HasPrefix(n, uri.Mount+"/")) {
				return "", fmt.Errorf("%w: %q", service.ErrInvalidPath, uri.Path)
			}
			return n, nil
		}
	}
	return "", fmt.Errorf("no such mount %q: %w", uri.Mount, service.ErrNotFound)
}

// Design reads the netlist IR.
func (h *Host) Design(ctx context.Context, uri mounts.URI, opts ...service.ReadOption) (*ir.Design, error) {
	v, n, err := h.at(ctx, uri)
	if err != nil {
		return nil, err
	}
	return service.LoaderIn(ctx, v.loader, opts...).ReadDesign(n)
}

// InputBytes is the size of the files a read of uri takes in, for the design cache's budget (agni
// issue 1972). archivefs.FSInputBytes says what it counts.
func (h *Host) InputBytes(ctx context.Context, uri mounts.URI) (int64, error) {
	v, n, err := h.at(ctx, uri)
	if err != nil {
		return 0, err
	}
	return archivefs.FSInputBytes(v.root, n)
}

// Geometry draws a netlist's companion schematic where it has one, else the design's own geometry or
// an auto-layout.
func (h *Host) Geometry(ctx context.Context, uri mounts.URI, layout string, faithfulSymbols bool, opts ...service.ReadOption) (*geom.SchematicGeometry, error) {
	v, n, err := h.at(ctx, uri)
	if err != nil {
		return nil, err
	}
	reader := service.LoaderIn(ctx, v.loader, opts...)
	if comp := reader.Companion(n); comp != "" {
		return reader.FaithfulGeometry(comp)
	}
	return reader.ResolveGeometry(n, layout, nil, formats.SymbolsFor(faithfulSymbols))
}

// Report classifies how an auto-layout draws each component.
func (h *Host) Report(ctx context.Context, uri mounts.URI, faithfulSymbols bool, opts ...service.ReadOption) (*graph.ConversionReport, error) {
	v, n, err := h.at(ctx, uri)
	if err != nil {
		return nil, err
	}
	return service.LoaderIn(ctx, v.loader, opts...).ConversionReport(n, formats.SymbolsFor(faithfulSymbols), nil)
}

// Bom reads a design's bill of materials under mapping, through the loader so a kept read records
// the file (agni issue 373).
func (h *Host) Bom(ctx context.Context, uri mounts.URI, mapping *configpb.BomMapping) ([]*ir.BomLine, error) {
	v, n, err := h.at(ctx, uri)
	if err != nil {
		return nil, err
	}
	return service.LoaderIn(ctx, v.loader).ReadBom(n, mapping)
}

// BoardProject applies a KiCad board companion's project to d, through the loader so a kept read
// records the `.kicad_pro` (agni issue 1107).
func (h *Host) BoardProject(ctx context.Context, d *ir.Design, uri mounts.URI) error {
	v, n, err := h.at(ctx, uri)
	if err != nil {
		return err
	}
	service.LoaderIn(ctx, v.loader).AnnotateFromBoardProject(d, n)
	return nil
}

// Expectations loads a `<design>.expect.yaml` sidecar, and (nil, nil) when there is none.
func (h *Host) Expectations(ctx context.Context, uri mounts.URI) (*expect.Expectations, error) {
	v, n, err := h.at(ctx, uri)
	if err != nil {
		return nil, err
	}
	b, err := fs.ReadFile(v.root, n+".expect.yaml")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return expect.Parse(b)
}

// Board reads the physical board sidecar for a format that carries one, and (nil, nil) otherwise.
func (h *Host) Board(ctx context.Context, uri mounts.URI) (*geom.BoardGeometry, error) {
	v, n, err := h.at(ctx, uri)
	if err != nil {
		return nil, err
	}
	return service.LoaderIn(ctx, v.loader).BoardGeometry(n)
}

// BoardMeshes reads model meshes by the keys in a board's model_instances (agni issue 1652).
func (h *Host) BoardMeshes(ctx context.Context, uri mounts.URI, keys []string) (map[string]*mesh.Mesh, map[string]string, error) {
	v, n, err := h.at(ctx, uri)
	if err != nil {
		return nil, nil, err
	}
	m, unread := service.LoaderIn(ctx, v.loader).BoardMeshes(n, keys)
	return m, unread, nil
}

// Manifest parses a review checklist. Absent is an error, since a manifest is a required input.
func (h *Host) Manifest(ctx context.Context, uri mounts.URI) (review.Manifest, error) {
	v, n, err := h.at(ctx, uri)
	if err != nil {
		return review.Manifest{}, err
	}
	// A manifest naming items_dir, or a folder of item files, reads as the server reads one (agni
	// issue 1836).
	return review.LoadFS(v.root, n)
}

// Convention parses a naming-convention config. Absent is an error once named.
func (h *Host) Convention(ctx context.Context, uri mounts.URI) (*configpb.NamingConvention, error) {
	v, n, err := h.at(ctx, uri)
	if err != nil {
		return nil, err
	}
	b, err := fs.ReadFile(v.root, n)
	if err != nil {
		return nil, err
	}
	return naming.Parse(b)
}

// DesignHash is FileSetHash over the folder that holds the design's entry, or "" for an unreadable
// entry inside the mount. The caller passes a resolved tier (see service.Loader).
func (h *Host) DesignHash(ctx context.Context, uri mounts.URI) (string, error) {
	v, n, err := h.at(ctx, uri)
	if err != nil {
		return "", err
	}
	root := v.root
	if h.hashRoot != nil {
		root = h.hashRoot
	}
	return FileSetHash(root, n, &h.sums), nil
}

// ContentHash is "sha256:<hex>" over one file, or "" when it cannot be read. A verdict link is
// checked against this revision identity, so every host computes it here.
func ContentHash(fsys fs.FS, name string) string {
	f, err := fsys.Open(name)
	if err != nil {
		return ""
	}
	defer f.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, f); err != nil {
		return ""
	}
	return "sha256:" + hex.EncodeToString(sum.Sum(nil))
}

// MountInfo lists the mounts for WorkspaceService. A mount held in memory has no host root, so Root
// holds its name.
func (h *Host) MountInfo() []service.MountInfo {
	ms := h.view().mounts
	out := make([]service.MountInfo, 0, len(ms))
	for _, m := range ms {
		out = append(out, service.MountInfo{Name: m.Name, Root: m.Name})
	}
	return out
}

// Workspace returns the service.Workspace over this host's mounts. It is also the host's
// service.FileReader.
func (h *Host) Workspace() interface {
	service.Workspace
	service.FileReader
} {
	return workspace{h}
}

type workspace struct{ h *Host }

func (w workspace) Mounts() []service.MountInfo { return w.h.MountInfo() }

// ListDir reads one directory level. An unknown mount or a missing directory is an error, and the
// service maps it to NotFound.
func (w workspace) ListDir(ctx context.Context, uri mounts.URI) ([]service.DirEntry, error) {
	v, n, err := w.h.at(ctx, uri)
	if err != nil {
		return nil, err
	}
	des, err := fs.ReadDir(v.root, n)
	if err != nil {
		return nil, fmt.Errorf("mount %q: %w", uri.Mount, err)
	}
	out := make([]service.DirEntry, 0, len(des))
	for _, de := range des {
		out = append(out, service.DirEntry{Name: de.Name(), IsDir: de.IsDir()})
	}
	return out, nil
}

// ReadFile reads one file inside its mount, for service.FileReader.
func (w workspace) ReadFile(ctx context.Context, uri mounts.URI) ([]byte, error) {
	v, n, err := w.h.at(ctx, uri)
	if err != nil {
		return nil, err
	}
	return fs.ReadFile(v.root, n)
}
