package service

import (
	"context"
	"errors"

	"github.com/panyam/agni/core/check"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"golang.org/x/sync/errgroup"
	"google.golang.org/protobuf/proto"
)

// BoardPartsReader gives a snapshot's board as the parts a check reads (agni issue 2302), so a
// service that runs rules builds its model over them and never restores the parsed board.
//
// AnalysisBoard answers ok false when the host does not serve the board from parts, or the snapshot
// has no board, and the caller then reads the board as before. An error is a board the host should
// serve from parts and could not, and the caller returns it.
type BoardPartsReader interface {
	AnalysisBoard(ctx context.Context, snap Snap) (src check.BoardPartsSource, unitsPerMm float64, ok bool, err error)
	// boardIndex is the board's index, what a finding or a pick badges on the board, built from the
	// board's parts. ok is false as for AnalysisBoard.
	boardIndex(ctx context.Context, snap Snap) (ix *boardIndex, ok bool, err error)
}

// modelBoardParts is a BoardPartsReader bound to one snapshot, as buildModelEntry takes it. nil
// means the model reads the board itself.
type modelBoardParts func(ctx context.Context) (check.BoardPartsSource, float64, bool, error)

// boardPartsFor binds r to snap, or answers nil when there is no r.
func boardPartsFor(r BoardPartsReader, snap Snap) modelBoardParts {
	if r == nil {
		return nil
	}
	return func(ctx context.Context) (check.BoardPartsSource, float64, bool, error) {
		return r.AnalysisBoard(ctx, snap)
	}
}

// AnalysisBoard implements BoardPartsReader over the board's catalog of parts. A design whose parts
// are not written yet has them written first, as a viewer's open writes them. Each part is decoded
// once into a design-cache entry of its own, keyed by its hash, so a run's rules share a decoded
// layer and the cache can drop one layer without the others.
func (s *DesignViewService) AnalysisBoard(ctx context.Context, snap Snap) (check.BoardPartsSource, float64, bool, error) {
	if !s.fromParts || snap.BoardRead().IsZero() {
		return check.BoardPartsSource{}, 0, false, nil
	}
	cat, err := s.boardPartCatalog(ctx, snap)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return check.BoardPartsSource{}, 0, false, nil
		}
		return check.BoardPartsSource{}, 0, false, err
	}
	copper := map[string]*webapi.PartRef{}
	for _, lp := range cat.GetLayers() {
		if lp.GetCopper() != nil {
			copper[lp.GetLayer()] = lp.GetCopper()
		}
	}
	src := check.BoardPartsSource{
		Index: func(ctx context.Context) (*geom.BoardNetIndex, error) {
			return analysisPart(ctx, s, snap, cat.GetNetIndex(), &geom.BoardNetIndex{})
		},
		Layers: analysisLayers{s: s, snap: snap, refs: copper},
		Drills: func(ctx context.Context) (*geom.BoardDrills, error) {
			return analysisPart(ctx, s, snap, cat.GetDrills(), &geom.BoardDrills{})
		},
		Placements: func(ctx context.Context) (*geom.BoardPlacements, error) {
			return analysisPart(ctx, s, snap, cat.GetPlacements(), &geom.BoardPlacements{})
		},
		Features: func(ctx context.Context) ([]*geom.BoardFeature, error) {
			var out []*geom.BoardFeature
			for _, lp := range cat.GetLayers() {
				if lp.GetFeatures() == nil {
					continue
				}
				set, err := analysisPart(ctx, s, snap, lp.GetFeatures(), &webapi.BoardFeatureSet{})
				if err != nil {
					return nil, err
				}
				out = append(out, set.GetFeatures()...)
			}
			return out, nil
		},
	}
	return src, cat.GetUnitsPerMm(), true, nil
}

// boardIndex implements BoardPartsReader. It builds the index from the net index and placements
// parts and the catalog's layer rows, once per cache under those parts' hashes, so it never goes
// stale and never reads the parsed board.
func (s *DesignViewService) boardIndex(ctx context.Context, snap Snap) (*boardIndex, bool, error) {
	if !s.fromParts || snap.BoardRead().IsZero() {
		return nil, false, nil
	}
	cat, err := s.boardPartCatalog(ctx, snap)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	build := func(ctx context.Context) (any, error) {
		idx, err := analysisPart(ctx, s, snap, cat.GetNetIndex(), &geom.BoardNetIndex{})
		if err != nil {
			return nil, err
		}
		placed, err := analysisPart(ctx, s, snap, cat.GetPlacements(), &geom.BoardPlacements{})
		if err != nil {
			return nil, err
		}
		return newBoardIndex(idx, placed, cat.GetBoardLayers()), nil
	}
	var v any
	if c := cacheOf(LoaderOr(snap, s.loader)); c != nil {
		v, err = c.getByContent(ctx, cacheKey("boardindexparts", cat.GetNetIndex().GetHash(), cat.GetPlacements().GetHash(), cat.GetGeometryKey()), build)
	} else {
		v, err = build(ctx)
	}
	if err != nil {
		return nil, false, err
	}
	return v.(*boardIndex), true, nil
}

// analysisPart decodes the part ref names into m, once per cache. A failed read is not kept, so the
// next asks the store again. Inside a part run (beginPartRun) the part stays pinned until the run
// ends.
func analysisPart[T proto.Message](ctx context.Context, s *DesignViewService, snap Snap, ref *webapi.PartRef, m T) (T, error) {
	var zero T
	if ref == nil {
		return zero, errors.New("the board's catalog names no such part")
	}
	read := func(ctx context.Context) (any, error) {
		if err := s.readPart(ctx, snap, boardParts{}, "", ref, m); err != nil {
			return nil, err
		}
		return m, nil
	}
	c := cacheOf(LoaderOr(snap, s.loader))
	if c == nil {
		v, err := read(ctx)
		if err != nil {
			if run := partRunOf(ctx); run != nil {
				run.fail(err)
			}
			return zero, err
		}
		return v.(T), nil
	}
	key := cacheKey("analysispart", ref.GetHash())
	run := partRunOf(ctx)
	if run == nil || run.holds(key) {
		v, err := c.getByContent(ctx, key, read)
		if err != nil {
			if run != nil {
				run.fail(err)
			}
			return zero, err
		}
		return v.(T), nil
	}
	// Inside a part run the part is pinned until the run ends, within the board's share of the
	// budget, and a part that cannot fit is refused before it is decoded.
	release, err := c.reservePin(key, boardPinKind, protoHeapFactor*ref.GetSize(), "the board's "+string(m.ProtoReflect().Descriptor().Name())+" part")
	if err != nil {
		run.fail(err)
		return zero, err
	}
	defer release()
	v, err := c.getByContent(ctx, key, read)
	if err != nil {
		run.fail(err)
		return zero, err
	}
	run.keep(key, c.pin(key, boardPinKind))
	return v.(T), nil
}

// boardPinKind is the kind a board's analysis parts pin under, sharing one part of the budget.
const boardPinKind = "board"

// analysisLayers is the layers' kind service over a board's copper parts, keyed by layer name.
type analysisLayers struct {
	s    *DesignViewService
	snap Snap
	refs map[string]*webapi.PartRef
}

func (l analysisLayers) Get(ctx context.Context, layer string) (*geom.BoardLayerCopper, error) {
	ref := l.refs[layer]
	if ref == nil {
		return nil, errors.New("the board's catalog has no copper part for layer " + layer)
	}
	return analysisPart(ctx, l.s, l.snap, ref, &geom.BoardLayerCopper{})
}

// BatchGet fetches the layers in parallel and answers them in the order asked, or the first error.
func (l analysisLayers) BatchGet(ctx context.Context, layers []string) ([]*geom.BoardLayerCopper, error) {
	out := make([]*geom.BoardLayerCopper, len(layers))
	g, gctx := errgroup.WithContext(ctx)
	for i, name := range layers {
		g.Go(func() error {
			lc, err := l.Get(gctx, name)
			out[i] = lc
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return out, nil
}
