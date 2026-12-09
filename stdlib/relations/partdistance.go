package relations

import (
	"context"
	"math"
	"sort"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/facts"
	"github.com/panyam/agni/internal/geomath"
	"github.com/panyam/jaala/ns"
)

// RelPartDistance measures how far one placed part sits from another on the board (agni issue 2177).
// It is worked out from the board's features when asked, never stored, so a design holds no row per
// pair of parts. See docsite/content/reference/relations/board.part_distance.md.
const RelPartDistance = "board.part_distance"

// partDistanceModes require `from` bound. With nothing bound the predicate would measure every pair
// of parts on the board, so a rule that cannot bind `from` first is refused when it is checked.
var partDistanceModes = [][]bool{{true, false, false, false, false}}

func init() {
	partArg := ns.ArgType{Kind: check.KindComponent}
	facts.RegisterPredicate(RelPartDistance, ns.Builtin{
		Arity: 4, MaxArity: 5, Gen: genPartDistance, Modes: partDistanceModes,
		Labels: []string{"from", "part", "centre_mm", "copper_mm", "courtyard_mm?"},
		Types:  []ns.ArgType{partArg, partArg, {}, {}, {}},
		Doc:    "how far `part` sits from `from` on the board: the distance between their centres and the gap between their nearest pads' copper, shown in mm and compared with a unit (`?g <= 2mm`); the optional fifth argument binds the gap between their courtyards, and a pair where either part has no courtyard then yields no row. `from` must be bound",
	})
}

// genPartDistance binds board.part_distance(from, part, centre, copper[, courtyard]). from is bound,
// and part binds each other part with a pad on the board, in designator order.
func genPartDistance(ctx context.Context, src ns.Source, args []ns.Arg, emit func([]ns.Value, []string) error) error {
	env := facts.EnvOf(src)
	if env == nil || env.Model == nil || !args[0].Bound {
		return nil
	}
	m := env.Model
	per := m.BoardUnitsPerMm()
	if per <= 0 {
		return nil
	}
	parts, err := boardParts(ctx, env, m)
	if err != nil {
		return err
	}
	from := parts[args[0].Value.S]
	if from == nil {
		return nil
	}
	others := make([]string, 0, len(parts))
	if args[1].Bound {
		if parts[args[1].Value.S] != nil {
			others = append(others, args[1].Value.S)
		}
	} else {
		for ref := range parts {
			others = append(others, ref)
		}
		sort.Strings(others)
	}
	withYard := len(args) > 4
	vals := make([]ns.Value, 0, 5)
	cites := []string{RelPartDistance + " from " + from.Ref}
	for _, ref := range others {
		if err := ctx.Err(); err != nil {
			return err
		}
		if ref == from.Ref {
			continue
		}
		to := parts[ref]
		if err := env.Spend(ctx, int64(len(from.Pads)*len(to.Pads))); err != nil {
			return err
		}
		g := geomath.Apart(from, to)
		if withYard && !g.HasCourtyard {
			continue
		}
		vals = append(vals[:0], ns.Value{S: from.Ref}, ns.Value{S: ref}, length(g.Centre/per), length(g.Copper/per))
		if withYard {
			vals = append(vals, length(g.Courtyard/per))
		}
		if err := emit(vals, cites); err != nil {
			return err
		}
	}
	return nil
}

// length is a distance as the board relations hold one: in metres, shown in millimetres, so a rule
// compares it with a unit (`?g <= 2mm`). It rounds to the micrometre, the value the viewer shows.
func length(mm float64) ns.Value {
	mm = math.Round(mm*1000) / 1000
	return ns.Value{S: mmStr(mm), Num: metres(mm), BaseUnit: unitMetre}
}

// boardParts is each part on the board with its pads and courtyard, worked out once per fact base. A
// board whose features could not be read returns the error and memoizes nothing, so the next query
// reads them again.
func boardParts(ctx context.Context, env *facts.Env, m check.Model) (map[string]*geomath.Part, error) {
	fs, err := m.Board().Features(ctx)
	if err != nil {
		return nil, err
	}
	return env.Memo("relations.boardParts", func() any { return geomath.PartsOf(fs) }).(map[string]*geomath.Part), nil
}
