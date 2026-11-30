package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/panyam/agni/core/check/naming"
	"github.com/panyam/agni/core/graph"
	"github.com/panyam/agni/core/mesh"
	"github.com/panyam/agni/core/review"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/archivefs"
	"github.com/panyam/agni/internal/expect"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/readers/formats"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
)

// osLoader is the OS-backed service.Loader adapter. It resolves an mounts.URI to a host path under
// its mount root and reads it through the engine's formats.Loader, via service.LoaderIn, which also
// records the files a cached read depends on (agni issue 895).
type osLoader struct {
	mounts *mountset.Table
	loader *formats.Loader
	// guard refuses a read of a private source the caller can't read (agni issue 1728). Nil reads
	// everything, as the CLI and a server without --auth do.
	guard *service.AccessGuard
}

// resolve is the mount table's Resolve, after the guard lets the caller read uri.
func (l *osLoader) resolve(ctx context.Context, uri mounts.URI) (string, error) {
	if err := l.guard.URI(ctx, uri); err != nil {
		return "", err
	}
	return l.mounts.Resolve(uri)
}

func (l *osLoader) Design(ctx context.Context, uri mounts.URI, opts ...service.ReadOption) (*ir.Design, error) {
	abs, err := l.resolve(ctx, uri)
	if err != nil {
		return nil, err
	}
	return service.LoaderIn(ctx, l.loader, opts...).ReadDesign(abs)
}

func (l *osLoader) Geometry(ctx context.Context, uri mounts.URI, layout string, faithfulSymbols bool, opts ...service.ReadOption) (*geom.SchematicGeometry, error) {
	abs, err := l.resolve(ctx, uri)
	if err != nil {
		return nil, err
	}
	// Through LoaderIn, as in Design, because a project's declared symbol library changes what the
	// geometry read CONTAINS and arrives as a read option (agni issue 347).
	reader := service.LoaderIn(ctx, l.loader, opts...)
	// GetSummary, GetSheet and HighlightSheet draw the companion, so all three go through here
	// (WS1-047). The sibling sits in the SAME mount dir as the already-contained abs, so it needs
	// no extra containment check.
	if comp := reader.Companion(abs); comp != "" {
		return reader.FaithfulGeometry(comp)
	}
	return reader.ResolveGeometry(abs, layout, nil, symbolsFor(faithfulSymbols))
}

func (l *osLoader) Report(ctx context.Context, uri mounts.URI, faithfulSymbols bool, opts ...service.ReadOption) (*graph.ConversionReport, error) {
	abs, err := l.resolve(ctx, uri)
	if err != nil {
		return nil, err
	}
	return service.LoaderIn(ctx, l.loader, opts...).ConversionReport(abs, symbolsFor(faithfulSymbols), nil)
}

// Expectations loads the design's `<path>.expect.yaml` sidecar. No sidecar is the normal case, so a
// missing file returns (nil, nil). Only a bad URI or a malformed sidecar is an error.
func (l *osLoader) Expectations(ctx context.Context, uri mounts.URI) (*expect.Expectations, error) {
	abs, err := l.resolve(ctx, uri)
	if err != nil {
		return nil, err
	}
	sidecar := abs + ".expect.yaml"
	if _, err := os.Stat(sidecar); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return expect.Load(sidecar)
}

// symbolsFor is formats.SymbolsFor, named for the CLI's call sites.
func symbolsFor(faithful bool) string { return formats.SymbolsFor(faithful) }

// Board resolves the physical board sidecar (WS1-006) through the formats registry. A format
// without one yields (nil, nil), and the service then lists no board sheet.
func (l *osLoader) Board(ctx context.Context, uri mounts.URI) (*geom.BoardGeometry, error) {
	abs, err := l.resolve(ctx, uri)
	if err != nil {
		return nil, err
	}
	return service.LoaderIn(ctx, l.loader).BoardGeometry(abs)
}

// BoardMeshes reads model meshes by the keys in a board's model_instances, and resolves each as the
// board read resolved its model (agni issue 1652).
func (l *osLoader) BoardMeshes(ctx context.Context, uri mounts.URI, keys []string) (map[string]*mesh.Mesh, map[string]string, error) {
	abs, err := l.resolve(ctx, uri)
	if err != nil {
		return nil, nil, err
	}
	m, unread := service.LoaderIn(ctx, l.loader).BoardMeshes(abs, keys)
	return m, unread, nil
}

// Manifest resolves and parses a review checklist manifest (YAML) under the mount (WS9-047). Unlike
// Expectations, a manifest is a required input, so an absent or malformed file is an error rather
// than a review over no items reporting a hollow pass.
func (l *osLoader) Manifest(ctx context.Context, uri mounts.URI) (review.Manifest, error) {
	abs, err := l.resolve(ctx, uri)
	if err != nil {
		return review.Manifest{}, err
	}
	// Rooted at the manifest's own folder, inside the mount, so an items_dir it names stays there too
	// (agni issue 1836).
	return review.LoadFS(os.DirFS(filepath.Dir(abs)), filepath.Base(abs))
}

// Convention resolves and parses a naming-convention config (YAML) under the mount (WS9-128). Like a
// review manifest it is a required input once named, so an absent or malformed file is an error
// rather than silently falling back to the server's vocabulary.
func (l *osLoader) Convention(ctx context.Context, uri mounts.URI) (*configpb.NamingConvention, error) {
	abs, err := l.resolve(ctx, uri)
	if err != nil {
		return nil, err
	}
	return naming.Load(abs)
}

// DesignHash hashes a mounted design's entry file for a stored run's provenance (WS9-053). A URI
// escaping its mount is an error, since containment is a security boundary. An unreadable file
// inside the mount yields "", as hashSource documents.
func (l *osLoader) DesignHash(ctx context.Context, uri mounts.URI) (string, error) {
	abs, err := l.resolve(ctx, uri)
	if err != nil {
		return "", err
	}
	return hashSource(abs), nil
}

// inputBytesMaxEntries bounds the walk InputBytes makes of a folder, so a mount root named as a design
// costs a bounded walk.
const inputBytesMaxEntries = 5000

// InputBytes is the size of the files a read of uri takes in, for the design cache's budget (agni
// issue 1972). A file counts with its siblings of the same extension, since a hierarchical design's
// sheets sit beside its root. A folder, or an archive, counts every file under it, and an archive's
// members count at their expanded size. It overcounts a folder holding several designs, so it can
// refuse early and never late.
func (l *osLoader) InputBytes(ctx context.Context, uri mounts.URI) (int64, error) {
	abs, err := l.resolve(ctx, uri)
	if err != nil {
		return 0, err
	}
	st, err := archivefs.OSStat(abs)
	if err != nil {
		return 0, err
	}
	if !st.IsDir() {
		ext := filepath.Ext(abs)
		des, err := archivefs.OSReadDir(filepath.Dir(abs))
		if err != nil || ext == "" {
			// The file alone is the estimate when its folder will not list.
			return st.Size(), nil
		}
		var n int64
		for _, de := range des {
			if de.IsDir() || filepath.Ext(de.Name()) != ext {
				continue
			}
			if fi, err := de.Info(); err == nil {
				n += fi.Size()
			}
		}
		return max(n, st.Size()), nil
	}
	var n int64
	seen := 0
	var walk func(dir string) error
	walk = func(dir string) error {
		des, err := archivefs.OSReadDir(dir)
		if err != nil {
			return err
		}
		for _, de := range des {
			if seen++; seen > inputBytesMaxEntries {
				return nil
			}
			p := filepath.Join(dir, de.Name())
			if de.IsDir() {
				if err := walk(p); err != nil {
					return err
				}
				continue
			}
			if fi, err := de.Info(); err == nil {
				n += fi.Size()
			}
		}
		return nil
	}
	if err := walk(abs); err != nil {
		return 0, err
	}
	return n, nil
}
