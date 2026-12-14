package service

import (
	"context"
	"fmt"
	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/timing"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/readers/formats"
)

// ModelLoader is the file surface BuildModel needs: the netlist design and its board sidecar, both
// mount-scoped by the impl. The fat service.Loader and the review ReviewLoader both satisfy it, so
// every service reaches BuildModel through the loader it already holds.
type ModelLoader interface {
	Design(ctx context.Context, uri mounts.URI, opts ...ReadOption) (*ir.Design, error)
	Board(ctx context.Context, uri mounts.URI) (*geom.BoardGeometry, error)
}

// GeometryLoader is the file surface BuildGeometry needs. The fat service.Loader and DiffService's
// DesignLoader both satisfy it.
type GeometryLoader interface {
	Geometry(ctx context.Context, uri mounts.URI, layout string, faithfulSymbols bool, opts ...ReadOption) (*geom.SchematicGeometry, error)
}

// BuildGeometry loads a design's default-layout, glyph-symbol schematic geometry for LOCATING results
// on sheets (AnnotateSheets badges, indexSheets query-cell navigation). It never feeds a rule, so
// surfaces that run rules without locating them (GetComponentParams, scalar-only queries) skip it.
// It is best-effort. A netlist-only file or an unresolvable layout yields nil, NOT an error, and the
// caller shows no sheet badges. The drawing is the cache's own, so the caller must not change it. So geometry is not a BuildModel tier, since a bad board or params
// tier there fails the run.
//
// Pass the same ReadOptions the Model was built with (agni issue 347). A geometry read without them
// misses a project's declared symbol library, so findings are placed on sheets that lack the
// components they name.
func BuildGeometry(ctx context.Context, loader GeometryLoader, uri mounts.URI, opts ...ReadOption) *geom.SchematicGeometry {
	g, _ := locateGeometry(ctx, loader, uri, opts...)
	return g
}

// locateGeometry is BuildGeometry that also says whether the schematic failed to read. A netlist-only
// file draws an auto-layout rather than failing. So a read error means the file meant to draw the
// design failed to read. The locate answer says so rather than calling every entity drawn nowhere
// (agni issue 1230).
//
// The drawing is the one the cache keeps (readOnlyGeometry), since every caller only indexes it to
// place answers on sheets. A copy cost every sheet's drawing per check, query or trace (agni issue
// 2259). A caller must not change it.
func locateGeometry(ctx context.Context, loader GeometryLoader, uri mounts.URI, opts ...ReadOption) (g *geom.SchematicGeometry, unreadable bool) {
	defer timing.Begin(ctx, "read.geometry")()
	g, err := readOnlyGeometry(ctx, loader, uri, layoutForFile(uri.Path, ""), false, opts...)
	if err != nil {
		return nil, true
	}
	return g, false
}

// snapGeometry is locateGeometry over a snapshot's geometry tier. A board-only design draws no
// schematic sheet (agni issue 1466), so it has none to locate on, and its answers locate on the
// board alone through locateBoard.
func snapGeometry(ctx context.Context, loader GeometryLoader, snap Snap, opts ...ReadOption) (*geom.SchematicGeometry, bool) {
	if snap.BoardOnly() {
		return nil, false
	}
	return locateGeometry(ctx, loader, snap.Geometry, opts...)
}

// BuildModel constructs the FULL check Model for a design (netlist, board tier, params tier), so every
// rule-running service surface builds the same Model and none drops a tier (WS9-048). A plain
// check.NewModel gates every board-DRC and datasheet rule to not-applicable. The board tier reads the
// design's own sidecar, or boardURI when set (WS3-089's --board-path). specs is the datasheet provider
// and may be nil when serve ran without --params. The CLI's counterpart is readModelWithParams.
//
// A boardURI that yields no board geometry is an error. Without that error, an explicit board
// request that read nothing would report the board items clean without checking them. When a
// design's OWN path has no board (a netlist), that is the normal nil-board case.
func BuildModel(ctx context.Context, loader ModelLoader, uri, boardURI mounts.URI, specs param.ParamProvider, opts ...ReadOption) (check.Model, error) {
	return BuildModelTier(ctx, loader, uri, boardURI, specs, ReadBoard, opts...)
}

// A BoardTier says whether a model reads the design's board. On a large board, most of a model's
// memory is the board's geometry and the per-net copper built from it (385 of 547 MB on the Jetson
// seed, agni issue 987). So a request that asks nothing of the copper skips it.
type BoardTier bool

const (
	// ReadBoard reads the board tier, as every rule run does.
	ReadBoard BoardTier = true
	// SkipBoard builds the model without one, so it reports HasBoard false and every board.*
	// relation is empty. Use it only for a request that reads no board fact, such as a query naming
	// no board.* relation (see boardTierFor), interface coverage, or a part's parameters.
	SkipBoard BoardTier = false
)

// boardReadURI returns the artifact to read a model's board from. That is the separate board when
// the request names one. Otherwise it is the design itself, and the loader finds the design's
// sidecar or declared companion.
func boardReadURI(uri, boardURI mounts.URI) mounts.URI {
	if !boardURI.IsZero() {
		return boardURI
	}
	return uri
}

// boardKeeper is a loader that lends the board it keeps, with no copy. CachingLoader is one.
type boardKeeper interface {
	KeptBoard(ctx context.Context, uri mounts.URI) (*geom.BoardGeometry, *formats.Touched, error)
}

// geometryKeeper is a loader that can hand out the drawing it keeps rather than a copy.
type geometryKeeper interface {
	KeptGeometry(ctx context.Context, uri mounts.URI, layout string, faithfulSymbols bool, opts ...ReadOption) (*geom.SchematicGeometry, error)
}

// readOnlyGeometry is the drawing at uri for a caller that only reads it, as readOnlyBoard is the
// board (agni issue 2240). It is the cache's own drawing when the loader keeps one, so the caller
// copies any sheet it changes, as withWireNetIDs does.
func readOnlyGeometry(ctx context.Context, loader GeometryLoader, uri mounts.URI, layout string, faithfulSymbols bool, opts ...ReadOption) (*geom.SchematicGeometry, error) {
	if k, ok := loader.(geometryKeeper); ok {
		return k.KeptGeometry(ctx, uri, layout, faithfulSymbols, opts...)
	}
	return loader.Geometry(ctx, uri, layout, faithfulSymbols, opts...)
}

// readOnlyBoard is the board at uri for a caller that only reads it, such as a model, a packer or a
// page of the board's geometry. A loader that keeps the board lends it, and shared says so (agni
// issues 2195, 2207). A 112 MB board file parses to about 450 MB of heap, and each copy held that
// again. The kept board's files join ctx's, so an entry built on it goes stale with them. A loader
// that keeps no board, or did not keep this one, reads a copy.
//
// The board may be the cache's own, so the caller must not change it. render.RenameBoardNets copies
// before it renames.
func readOnlyBoard(ctx context.Context, loader boardReader, uri mounts.URI) (bg *geom.BoardGeometry, shared bool, err error) {
	if k, ok := loader.(boardKeeper); ok {
		b, t, err := k.KeptBoard(ctx, uri)
		if err != nil {
			return nil, false, err
		}
		if b != nil {
			touchedFrom(ctx).Merge(t)
			return b, true, nil
		}
	}
	bg, err = loader.Board(ctx, uri)
	return bg, false, err
}

// BuildModelTier is BuildModel with the board tier chosen by the caller. With SkipBoard the loader is
// never asked for a board, boardURI included.
//
// The netlist and the board are read at the same time, since neither read needs the other. On
// Jetson's first read each takes about 175 ms on a server (agni issue 2040).
func BuildModelTier(ctx context.Context, loader ModelLoader, uri, boardURI mounts.URI, specs param.ParamProvider, board BoardTier, opts ...ReadOption) (check.Model, error) {
	m, _, err := buildModelTier(ctx, loader, uri, boardURI, specs, board, nil, opts...)
	return m, err
}

// buildModelTier is BuildModelTier, and says whether the model reads the board its loader keeps
// rather than a copy (readOnlyBoard). When parts answers ok, the model reads the board's parts and
// the board is never read (agni issue 2302).
func buildModelTier(ctx context.Context, loader ModelLoader, uri, boardURI mounts.URI, specs param.ParamProvider, board BoardTier, parts modelBoardParts, opts ...ReadOption) (check.Model, bool, error) {
	var bg *geom.BoardGeometry
	var shared bool
	var boardErr error
	var fromParts check.BoardPartsSource
	var unitsPerMm float64
	partsOK := false
	if board == ReadBoard && parts != nil {
		src, units, ok, err := parts(ctx)
		if err != nil {
			return nil, false, err
		}
		fromParts, unitsPerMm, partsOK = src, units, ok
	}
	boardRead := make(chan struct{})
	if board == ReadBoard && !partsOK {
		go func() {
			defer close(boardRead)
			endBoard := timing.Begin(ctx, "read.board")
			bg, shared, boardErr = readOnlyBoard(ctx, loader, boardReadURI(uri, boardURI))
			endBoard()
		}()
	} else {
		close(boardRead)
	}
	endRead := timing.Begin(ctx, "read.netlist")
	d, err := loader.Design(ctx, uri, opts...)
	endRead()
	<-boardRead
	if err != nil {
		return nil, false, ClassifyLoadErr(err)
	}
	if d == nil {
		return nil, false, fmt.Errorf("%w: %s carries no netlist", ErrInvalidArgument, uri)
	}
	if boardErr != nil {
		return nil, false, ClassifyLoadErr(boardErr)
	}
	if board == ReadBoard && !partsOK && !boardURI.IsZero() && bg == nil {
		return nil, false, fmt.Errorf("%w: board_uri %q carries no board geometry", ErrInvalidArgument, boardURI)
	}
	// A corpus reached over a network fetches the design's parts here, where a failure can be an
	// error. Its Lookup cannot report one, and a nil from it reads as "not seeded", which would make
	// every datasheet rule skip the part silently (agni issue 749).
	if p, ok := specs.(param.Prefetcher); ok {
		// The model joins on a BOM line's MPN before the component's own, so the prefetch asks for
		// the same numbers. A part numbered only by its BOM was otherwise never fetched (agni issue 2524).
		parts := check.PartNumbers(d)
		mpns := make([]string, 0, len(d.GetComponents()))
		for _, c := range d.GetComponents() {
			if mpn := parts[c.GetRefDes()]; mpn != "" {
				mpns = append(mpns, mpn)
			}
		}
		endFetch := timing.Begin(ctx, "prefetch.params")
		err := p.Prefetch(ctx, mpns)
		endFetch()
		if err != nil {
			return nil, false, fmt.Errorf("%w: %v", ErrUnavailable, err)
		}
	}
	// The read's lexicon also reaches the MODEL. Some name matches hold no net (spec name FFIs,
	// pin-role derivation), and they use the same vocabulary the design was stamped with.
	mopts := []check.ModelOption{check.WithBoard(bg), check.WithParamProvider(specs)}
	if partsOK {
		mopts = append(mopts, check.WithBoardParts(fromParts, unitsPerMm))
	}
	ro := ReadOpts(opts...)
	if ro.Lexicon != nil {
		mopts = append(mopts, check.WithLexicon(ro.Lexicon))
	}
	if ro.Intent != nil {
		mopts = append(mopts, check.WithIntent(ro.Intent))
	}
	defer timing.Begin(ctx, "model")()
	return check.NewModel(d, mopts...), shared, nil
}
