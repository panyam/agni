package check

import (
	"context"
	"errors"
	"sync"
)

// A Go rule or a Spec can read a relation defined in a query engine's library, such as
// net.connectors_unfitted in stdlib/lib/net.dl (agni issue 739). Go extends the query language with
// facts.RegisterRelation, and this is the other direction. The hook lives here rather than in
// core/facts because a Spec fact reads it, and core/facts imports this package. It names no query
// engine (C29). core/query registers the datalog reader at init.

// DerivedReader answers the rows of a relation a query engine defines over a Model.
type DerivedReader interface {
	// DerivedRows returns every row of rel over m, each one value per argument, in the order the
	// relation declares them. Values are the engine's text form. The order of the rows is the
	// engine's, so a caller that renders them sorts them first. An error wraps ErrUnknownDerived
	// when the engine defines no relation named rel.
	DerivedRows(ctx context.Context, m Model, rel string) ([][]string, error)
}

// ErrNoDerivedReader means no query engine registered a DerivedReader, so a relation defined in a
// library cannot be read at all. A caller reports it rather than treating it as an empty relation,
// since an empty answer would read as "no net matched" on a design nobody evaluated.
var ErrNoDerivedReader = errors.New(`check: no query engine is installed to read a derived relation. Add: import _ "github.com/panyam/agni/core/query"`)

// ErrUnknownDerived means the installed engine defines no relation by the name asked for. A
// library not composed into the binary is the usual cause.
var ErrUnknownDerived = errors.New("check: no derived relation by that name")

var (
	derivedMu     sync.RWMutex
	derivedReader DerivedReader
)

// RegisterDerivedReader installs the engine that answers DerivedRows. One engine answers for a
// binary, so a second registration panics, as review.RegisterQueryCompiler does. A nil reader
// panics too.
func RegisterDerivedReader(r DerivedReader) {
	derivedMu.Lock()
	defer derivedMu.Unlock()
	if r == nil {
		panic("check: RegisterDerivedReader with nil reader")
	}
	if derivedReader != nil {
		panic("check: RegisterDerivedReader called twice; one engine reads derived relations")
	}
	derivedReader = r
}

// DerivedReaderInstalled reports whether an engine has registered a DerivedReader, for a
// composition check at startup.
func DerivedReaderInstalled() bool {
	derivedMu.RLock()
	defer derivedMu.RUnlock()
	return derivedReader != nil
}

// DerivedRows returns the rows of the derived relation rel over m through the installed engine. It
// returns ErrNoDerivedReader when no engine is installed, and never an empty answer in its place.
func DerivedRows(ctx context.Context, m Model, rel string) ([][]string, error) {
	derivedMu.RLock()
	r := derivedReader
	derivedMu.RUnlock()
	if r == nil {
		return nil, ErrNoDerivedReader
	}
	return r.DerivedRows(ctx, m, rel)
}

// derivedIndexKey memoizes one derived relation's rows on a model, keyed by their first argument.
type derivedIndexKey struct{ rel string }

type derivedIndex struct {
	rows map[string][][]string
	err  error
}

// derivedByFirst returns rel's rows over m grouped by their first value, built once per model.
// A shape keyed by net reads its net's rows from here, so a rule asking per net evaluates the
// relation once rather than once per net. The build ignores ctx's cancellation, because the model
// keeps the result, and a later run on the same model must not read one run's cancelled error.
func derivedByFirst(ctx context.Context, m Model, rel string) (map[string][][]string, error) {
	idx := Memo(m, derivedIndexKey{rel}, func() any {
		rows, err := DerivedRows(context.WithoutCancel(ctx), m, rel)
		if err != nil {
			return &derivedIndex{err: err}
		}
		by := map[string][][]string{}
		for _, r := range rows {
			if len(r) > 0 {
				by[r[0]] = append(by[r[0]], r)
			}
		}
		return &derivedIndex{rows: by}
	}).(*derivedIndex)
	return idx.rows, idx.err
}
