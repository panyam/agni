package query

import (
	"context"
	"fmt"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/facts"
	"github.com/panyam/jaala/ns"
)

// derivedReader answers check.DerivedRows by evaluating a library member over the design's shared
// fact base (agni issue 739). It reads the process vocabulary, so a Go rule sees the shipped
// library and whatever a binary registered at init. A project's lib/ composes per run, and a Go
// rule never reads it.
type derivedReader struct{}

func init() { check.RegisterDerivedReader(derivedReader{}) }

// DerivedRows evaluates `rel(?a0, ..., ?aN)` and returns each row's values in argument order.
func (derivedReader) DerivedRows(ctx context.Context, m check.Model, rel string) ([][]string, error) {
	reg := facts.DefaultRegistry()
	e, err := reg.Vocabulary().Lookup(rel)
	if err != nil || e.Kind != ns.EntryDerived {
		return nil, fmt.Errorf("%w: %s", check.ErrUnknownDerived, rel)
	}
	args := make([]Term, len(e.Args))
	for i := range e.Args {
		args[i] = V(fmt.Sprintf("a%d", i))
	}
	q := Build(nil, []Literal{Pos(Rel(rel, args...))}, args...)
	rows, err := Default.Eval(ctx, q, sharedBase(reg, m))
	if err != nil {
		return nil, fmt.Errorf("evaluating %s: %w", rel, err)
	}
	out := make([][]string, 0, len(rows))
	for _, r := range rows {
		vals := make([]string, len(args))
		for i, a := range args {
			vals[i] = r.Bind[a.Var].S
		}
		out = append(out, vals)
	}
	return out, nil
}
