package relations

import (
	"context"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/facts"
	"github.com/panyam/agni/internal/geomath"
	"github.com/panyam/jaala/ns"
)

// RelFootprintSize gives a placed part's footprint size along its own axes and its height (agni issue
// 2173). It is worked out from the board's features and placements when asked, never stored. See
// docsite/content/reference/relations/board.footprint_size.md.
const RelFootprintSize = "board.footprint_size"

// footprintSizeModes require `part` bound, like board.part_distance's `from`, so a query names the
// part it asks about.
var footprintSizeModes = [][]bool{{true, false, false, false}}

func init() {
	facts.RegisterPredicate(RelFootprintSize, ns.Builtin{
		Arity: 3, MaxArity: 4, Gen: genFootprintSize, Modes: footprintSizeModes,
		Labels: []string{"part", "length_mm", "width_mm", "height_mm?"},
		Types:  []ns.ArgType{{Kind: check.KindComponent}, {}, {}, {}},
		Doc:    "how big `part`'s footprint is on the board, along its own axes: the length and width of the box around its pads' copper, the longer side first, shown in mm and compared with a unit (`?w <= 1mm`); the optional fourth argument binds the part's height off the board, and a part the board gives no height then yields no row. `part` must be bound",
	})
}

// genFootprintSize binds board.footprint_size(part, length, width[, height]) for the bound part.
// A part the board does not place, or places with no pad, yields nothing.
func genFootprintSize(ctx context.Context, src ns.Source, args []ns.Arg, emit func([]ns.Value, []string) error) error {
	env := facts.EnvOf(src)
	if env == nil || env.Model == nil || !args[0].Bound {
		return nil
	}
	m := env.Model
	per := m.BoardUnitsPerMm()
	if per <= 0 {
		return nil
	}
	ref := args[0].Value.S
	parts, err := boardParts(ctx, env, m)
	if err != nil {
		return err
	}
	p := parts[ref]
	if p == nil {
		return nil
	}
	placements, err := m.Board().Placements(ctx)
	if err != nil {
		return err
	}
	for _, pl := range placements {
		if pl.GetRefDes() != ref {
			continue
		}
		vals := []ns.Value{{S: ref}}
		size := geomath.FootprintExtent(p, pl.GetRotationDeg(), pl.GetMirror())
		vals = append(vals, length(size.Pads[0]/per), length(size.Pads[1]/per))
		if len(args) > 3 {
			if pl.Height == nil {
				return nil
			}
			vals = append(vals, length(float64(pl.GetHeight())/per))
		}
		return emit(vals, []string{RelFootprintSize + " of " + ref})
	}
	return nil
}
