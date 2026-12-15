package check

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/panyam/agni/core/model"
	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// Board is the board aggregate rules read through (agni issue 2302). See model.Board.
type Board = model.Board

// memParts is a kind service over parts already in memory, keyed by ref. It serves the board a model
// was built from, so its reads only fail for a ref it never held.
type memParts[T any] struct {
	by map[string]T
}

func (p memParts[T]) Get(_ context.Context, ref string) (T, error) {
	v, ok := p.by[ref]
	if !ok {
		var zero T
		return zero, fmt.Errorf("no part %q", ref)
	}
	return v, nil
}

func (p memParts[T]) BatchGet(ctx context.Context, refs []string) ([]T, error) {
	out := make([]T, 0, len(refs))
	for _, ref := range refs {
		v, err := p.Get(ctx, ref)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// eagerBoard is the Board over a board the model parsed whole, as the CLI and a small board read it.
// Its nets are a kind service keyed by net name. Features are worked out on the first read, so a run
// that never asks for them builds none.
type eagerBoard struct {
	names      []string
	nets       memParts[BoardNet]
	zones      []BoardZone
	placements []*geom.ComponentPlacement
	bg         *geom.BoardGeometry

	featuresOnce sync.Once
	features     []*geom.BoardFeature

	layersOnce sync.Once
	layers     []string
}

// newEagerBoard serves nets, in the board's order, and zones built from bg.
func newEagerBoard(bg *geom.BoardGeometry, nets []BoardNet, zones []BoardZone) *eagerBoard {
	b := &eagerBoard{zones: zones, placements: bg.GetPlacements(), bg: bg}
	by := make(map[string]BoardNet, len(nets))
	for _, n := range nets {
		if _, dup := by[n.Net]; !dup {
			b.names = append(b.names, n.Net)
		}
		by[n.Net] = n
	}
	b.nets = memParts[BoardNet]{by: by}
	return b
}

func (b *eagerBoard) NetNames(context.Context) ([]string, error) { return b.names, nil }

func (b *eagerBoard) Nets(ctx context.Context) ([]BoardNet, error) {
	return b.nets.BatchGet(ctx, b.names)
}

func (b *eagerBoard) Net(ctx context.Context, name string) (BoardNet, bool, error) {
	if _, ok := b.nets.by[name]; !ok {
		return BoardNet{}, false, nil
	}
	n, err := b.nets.Get(ctx, name)
	return n, err == nil, err
}

func (b *eagerBoard) BatchNets(ctx context.Context, names []string) ([]BoardNet, error) {
	refs := make([]string, 0, len(names))
	for _, n := range names {
		if _, ok := b.nets.by[n]; ok {
			refs = append(refs, n)
		}
	}
	return b.nets.BatchGet(ctx, refs)
}

func (b *eagerBoard) Zones(context.Context) ([]BoardZone, error) { return b.zones, nil }

func (b *eagerBoard) Features(context.Context) ([]*geom.BoardFeature, error) {
	b.featuresOnce.Do(func() { b.features = render.BoardFeatures(b.bg) })
	return b.features, nil
}

func (b *eagerBoard) Placements(context.Context) ([]*geom.ComponentPlacement, error) {
	return b.placements, nil
}

func (b *eagerBoard) CopperLayers(context.Context) ([]string, error) {
	b.layersOnce.Do(func() {
		seen := map[string]bool{}
		reach := func(l string) {
			if !seen[l] {
				seen[l] = true
				b.layers = append(b.layers, l)
			}
		}
		for _, name := range b.names {
			n := b.nets.by[name]
			for _, s := range n.Segments {
				reach(s.Layer)
			}
			for _, sh := range n.Shapes {
				reach(sh.Layer)
			}
		}
	})
	return b.layers, nil
}

func (b *eagerBoard) LayerTable(context.Context) ([]*geom.BoardLayer, error) {
	return b.bg.GetLayers(), nil
}

// Layer picks the layer's pieces out of every net the model holds, numbering each by its place in
// its net, as SplitBoard numbers the parts.
func (b *eagerBoard) Layer(ctx context.Context, name string) (Layer, bool, error) {
	layers, _ := b.CopperLayers(ctx)
	if !slices.Contains(layers, name) {
		return Layer{}, false, nil
	}
	l := Layer{Name: name}
	for rank, net := range b.names {
		n := b.nets.by[net]
		ln := LayerNet{Net: net, Rank: rank}
		for i, s := range n.Segments {
			if s.Layer == name {
				ln.Segments = append(ln.Segments, LayerSeg{BoardSeg: s, Seq: uint32(i)}) // #nosec G115 -- a net has far fewer than 2^32 pieces
			}
		}
		for i, sh := range n.Shapes {
			if sh.Layer == name {
				ln.Shapes = append(ln.Shapes, LayerShape{BoardShape: sh, Seq: uint32(i)}) // #nosec G115 -- as above
			}
		}
		if len(ln.Segments) > 0 || len(ln.Shapes) > 0 {
			l.Nets = append(l.Nets, ln)
		}
	}
	return l, true, nil
}

// noBoard is the Board of a model built without one. Every read answers empty and never fails.
type noBoard struct{}

func (noBoard) NetNames(context.Context) ([]string, error) { return nil, nil }
func (noBoard) Nets(context.Context) ([]BoardNet, error)   { return nil, nil }
func (noBoard) Net(context.Context, string) (BoardNet, bool, error) {
	return BoardNet{}, false, nil
}
func (noBoard) BatchNets(context.Context, []string) ([]BoardNet, error)        { return nil, nil }
func (noBoard) Zones(context.Context) ([]BoardZone, error)                     { return nil, nil }
func (noBoard) Features(context.Context) ([]*geom.BoardFeature, error)         { return nil, nil }
func (noBoard) Placements(context.Context) ([]*geom.ComponentPlacement, error) { return nil, nil }
func (noBoard) CopperLayers(context.Context) ([]string, error)                 { return nil, nil }
func (noBoard) LayerTable(context.Context) ([]*geom.BoardLayer, error)         { return nil, nil }
func (noBoard) Layer(context.Context, string) (Layer, bool, error)             { return Layer{}, false, nil }

// ReadsBoard adapts a rule body that reads the board and can fail to read it. When the body returns
// an error, the rule answers one inconclusive verdict saying it could not read the board, in the
// shape a query rule's engine failure takes (agni issue 540). So a failed read never reads as zero
// failures, and a body that can carry on past a failed read, judging the copper it did read, returns
// those verdicts and a nil error instead.
func ReadsBoard(body func(context.Context, Model) ([]Verdict, error)) func(context.Context, Model) []Verdict {
	return func(ctx context.Context, m Model) []Verdict {
		vs, err := body(ctx, m)
		if err != nil {
			return []Verdict{BoardReadFailed(err)}
		}
		return vs
	}
}

// BoardReadFailed is the inconclusive verdict a rule answers when it could not read the board. Its
// one subject is empty, since the failure is the rule's and not any entity's.
func BoardReadFailed(err error) Verdict {
	f := Finding{Inconclusive: true, Message: fmt.Sprintf("could not read the board: %v", err)}
	return Verdict{Outcome: Inconclusive, Subjects: []Entity{{}}, Finding: &f}
}

// FailingBoardReads wraps m so that its board's reads fail from the nth on, counting from 1, with
// err. Every Board method counts as one read. It exists so a test can show a rule reporting a failed
// read rather than an empty answer, since a local run almost never fails one.
func FailingBoardReads(m Model, n int, err error) Model {
	return &failingModel{Model: m, board: &failingBoard{Board: m.Board(), n: n, err: err}}
}

type failingModel struct {
	Model
	board *failingBoard
}

func (f *failingModel) Board() Board { return f.board }

type failingBoard struct {
	Board
	n, reads int
	err      error
}

func (f *failingBoard) fail() error {
	f.reads++
	if f.reads >= f.n {
		return f.err
	}
	return nil
}

func (f *failingBoard) NetNames(ctx context.Context) ([]string, error) {
	if err := f.fail(); err != nil {
		return nil, err
	}
	return f.Board.NetNames(ctx)
}

func (f *failingBoard) Nets(ctx context.Context) ([]BoardNet, error) {
	if err := f.fail(); err != nil {
		return nil, err
	}
	return f.Board.Nets(ctx)
}

func (f *failingBoard) Net(ctx context.Context, name string) (BoardNet, bool, error) {
	if err := f.fail(); err != nil {
		return BoardNet{}, false, err
	}
	return f.Board.Net(ctx, name)
}

func (f *failingBoard) BatchNets(ctx context.Context, names []string) ([]BoardNet, error) {
	if err := f.fail(); err != nil {
		return nil, err
	}
	return f.Board.BatchNets(ctx, names)
}

func (f *failingBoard) Zones(ctx context.Context) ([]BoardZone, error) {
	if err := f.fail(); err != nil {
		return nil, err
	}
	return f.Board.Zones(ctx)
}

func (f *failingBoard) Features(ctx context.Context) ([]*geom.BoardFeature, error) {
	if err := f.fail(); err != nil {
		return nil, err
	}
	return f.Board.Features(ctx)
}

func (f *failingBoard) Placements(ctx context.Context) ([]*geom.ComponentPlacement, error) {
	if err := f.fail(); err != nil {
		return nil, err
	}
	return f.Board.Placements(ctx)
}

func (f *failingBoard) CopperLayers(ctx context.Context) ([]string, error) {
	if err := f.fail(); err != nil {
		return nil, err
	}
	return f.Board.CopperLayers(ctx)
}

func (f *failingBoard) LayerTable(ctx context.Context) ([]*geom.BoardLayer, error) {
	if err := f.fail(); err != nil {
		return nil, err
	}
	return f.Board.LayerTable(ctx)
}

func (f *failingBoard) Layer(ctx context.Context, name string) (Layer, bool, error) {
	if err := f.fail(); err != nil {
		return Layer{}, false, err
	}
	return f.Board.Layer(ctx, name)
}
