package fshost

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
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
	mounts []Mount
	root   fs.FS
	loader *formats.Loader
	sums   SumCache
	// hashRoot is what DesignHash walks, when it differs from root. WithHashMounts says why.
	hashRoot fs.FS
}

// New serves ms. Every read goes through one formats.Loader over the composed Root, and provenance
// records each file's path within its mount, as the server records it.
func New(ms ...Mount) *Host {
	h := &Host{mounts: ms, root: Root(ms)}
	h.loader = &formats.Loader{FS: h.root, SourceName: withinMount}
	return h
}

// WithHashMounts has DesignHash walk ms in place of the mounts New was given. ms names the same
// files. A browser engine holds a board back until a question reads it, and opening the placeholder
// marks the question as needing the board, so it hashes the mounts beneath that layer.
func (h *Host) WithHashMounts(ms ...Mount) *Host {
	h.hashRoot = Root(ms)
	return h
}

// Root is the composed tree, for a caller that needs the same name space the reads use.
func (h *Host) Root() fs.FS { return h.root }

// Mounts returns the mount table New was given.
func (h *Host) Mounts() []Mount { return h.mounts }

// withinMount drops a name's leading mount directory, so a locator names the file within its mount
// and never which mount served it (C28).
func withinMount(name string) string {
	if _, rest, ok := strings.Cut(name, "/"); ok {
		return rest
	}
	return name
}

// name maps a URI to its path in Root. An unknown mount is service.ErrNotFound.
func (h *Host) name(uri mounts.URI) (string, error) {
	for _, m := range h.mounts {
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
	n, err := h.name(uri)
	if err != nil {
		return nil, err
	}
	return service.LoaderIn(ctx, h.loader, opts...).ReadDesign(n)
}

// InputBytes is the size of the files a read of uri takes in, for the design cache's budget (agni
// issue 1972). archivefs.FSInputBytes says what it counts.
func (h *Host) InputBytes(_ context.Context, uri mounts.URI) (int64, error) {
	n, err := h.name(uri)
	if err != nil {
		return 0, err
	}
	return archivefs.FSInputBytes(h.root, n)
}

// Geometry draws a netlist's companion schematic where it has one, else the design's own geometry or
// an auto-layout.
func (h *Host) Geometry(ctx context.Context, uri mounts.URI, layout string, faithfulSymbols bool, opts ...service.ReadOption) (*geom.SchematicGeometry, error) {
	n, err := h.name(uri)
	if err != nil {
		return nil, err
	}
	reader := service.LoaderIn(ctx, h.loader, opts...)
	if comp := reader.Companion(n); comp != "" {
		return reader.FaithfulGeometry(comp)
	}
	return reader.ResolveGeometry(n, layout, nil, formats.SymbolsFor(faithfulSymbols))
}

// Report classifies how an auto-layout draws each component.
func (h *Host) Report(ctx context.Context, uri mounts.URI, faithfulSymbols bool, opts ...service.ReadOption) (*graph.ConversionReport, error) {
	n, err := h.name(uri)
	if err != nil {
		return nil, err
	}
	return service.LoaderIn(ctx, h.loader, opts...).ConversionReport(n, formats.SymbolsFor(faithfulSymbols), nil)
}

// Bom reads a design's bill of materials under mapping, through the loader so a kept read records
// the file (agni issue 373).
func (h *Host) Bom(ctx context.Context, uri mounts.URI, mapping *configpb.BomMapping) ([]*ir.BomLine, error) {
	n, err := h.name(uri)
	if err != nil {
		return nil, err
	}
	return service.LoaderIn(ctx, h.loader).ReadBom(n, mapping)
}

// BoardProject applies a KiCad board companion's project to d, through the loader so a kept read
// records the `.kicad_pro` (agni issue 1107).
func (h *Host) BoardProject(ctx context.Context, d *ir.Design, uri mounts.URI) error {
	n, err := h.name(uri)
	if err != nil {
		return err
	}
	service.LoaderIn(ctx, h.loader).AnnotateFromBoardProject(d, n)
	return nil
}

// Expectations loads a `<design>.expect.yaml` sidecar, and (nil, nil) when there is none.
func (h *Host) Expectations(_ context.Context, uri mounts.URI) (*expect.Expectations, error) {
	n, err := h.name(uri)
	if err != nil {
		return nil, err
	}
	b, err := fs.ReadFile(h.root, n+".expect.yaml")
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
	n, err := h.name(uri)
	if err != nil {
		return nil, err
	}
	return service.LoaderIn(ctx, h.loader).BoardGeometry(n)
}

// BoardMeshes reads model meshes by the keys in a board's model_instances (agni issue 1652).
func (h *Host) BoardMeshes(ctx context.Context, uri mounts.URI, keys []string) (map[string]*mesh.Mesh, map[string]string, error) {
	n, err := h.name(uri)
	if err != nil {
		return nil, nil, err
	}
	m, unread := service.LoaderIn(ctx, h.loader).BoardMeshes(n, keys)
	return m, unread, nil
}

// Manifest parses a review checklist. Absent is an error, since a manifest is a required input.
func (h *Host) Manifest(_ context.Context, uri mounts.URI) (review.Manifest, error) {
	n, err := h.name(uri)
	if err != nil {
		return review.Manifest{}, err
	}
	// A manifest naming items_dir, or a folder of item files, reads as the server reads one (agni
	// issue 1836).
	return review.LoadFS(h.root, n)
}

// Convention parses a naming-convention config. Absent is an error once named.
func (h *Host) Convention(_ context.Context, uri mounts.URI) (*configpb.NamingConvention, error) {
	n, err := h.name(uri)
	if err != nil {
		return nil, err
	}
	b, err := fs.ReadFile(h.root, n)
	if err != nil {
		return nil, err
	}
	return naming.Parse(b)
}

// DesignHash is FileSetHash over the folder that holds the design's entry, or "" for an unreadable
// entry inside the mount. The caller passes a resolved tier (see service.Loader).
func (h *Host) DesignHash(_ context.Context, uri mounts.URI) (string, error) {
	n, err := h.name(uri)
	if err != nil {
		return "", err
	}
	root := h.root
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
	out := make([]service.MountInfo, 0, len(h.mounts))
	for _, m := range h.mounts {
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
func (w workspace) ListDir(_ context.Context, uri mounts.URI) ([]service.DirEntry, error) {
	n, err := w.h.name(uri)
	if err != nil {
		return nil, err
	}
	des, err := fs.ReadDir(w.h.root, n)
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
func (w workspace) ReadFile(_ context.Context, uri mounts.URI) ([]byte, error) {
	n, err := w.h.name(uri)
	if err != nil {
		return nil, err
	}
	return fs.ReadFile(w.h.root, n)
}
