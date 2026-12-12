package query

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/facts"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/jaala/datalog"
	"github.com/panyam/jaala/ns"
)

// modelSource is the engine's view of one design. A facts.Registry projects rows from a
// check.Model, and modelSource serves them as positional tuples. Below it everything is a facts.Row
// with named slots, and above it everything is a Datalog tuple.
//
// The registry's vocabulary defines what each relation IS, meaning its arity, labels and types. So
// Schema reads that from the vocabulary, and this type only serves rows. env passes the design to
// the generators registered in the fact layer (facts.EnvOf). A spec-library base and a validation
// base have no design, so env's Model is nil for them, and the circuit walks read nothing through
// it.
//
// A design's rows are projected LAZILY, one facts.Registry unit at a time, the first time the engine
// asks for a relation in that unit. A query over netlist relations then never projects the board or
// the datasheet tier, and never reads them from the Model (agni issue 739). A base is shared by
// every rule over one design, so the projection is guarded for concurrent rules.
type modelSource struct {
	reg   *facts.Registry
	vocab *ns.Vocabulary
	env   *facts.Env
	m     check.Model // nil once every row is filed, and for a spec-library base

	mu    sync.Mutex
	rows  map[string][]facts.Row
	units map[string]bool // the projection units already filed into rows
}

func newModelSource(reg *facts.Registry, m check.Model) *modelSource {
	return &modelSource{reg: reg, vocab: reg.Vocabulary(), env: facts.NewEnv(m), m: m, rows: map[string][]facts.Row{}, units: map[string]bool{}}
}

// rowsOf returns rel's rows, projecting the unit that yields them on first use. A projection that
// fails files nothing, so the next query that needs the unit projects it again.
func (s *modelSource) rowsOf(ctx context.Context, rel string) ([]facts.Row, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m == nil {
		return s.rows[rel], nil
	}
	unit, project, ok := s.reg.Unit(rel)
	if !ok || s.units[unit] {
		return s.rows[rel], nil
	}
	if unit == "" {
		// The registry cannot project rel alone, so the whole base is filed at once.
		rows, err := s.reg.Rows(ctx, s.m)
		if err != nil {
			return nil, err
		}
		clear(s.rows)
		fileRows(s.rows, rows)
		s.m = nil
		return s.rows[rel], nil
	}
	rows, err := project(ctx, s.m)
	if err != nil {
		return nil, err
	}
	s.units[unit] = true
	fileRows(s.rows, rows)
	return s.rows[rel], nil
}

// fileRows files rows under their relations. A model tier comes sorted by relation, so each
// relation's rows are a run of it, and the run is filed in place, capped so an append copies. Filing
// a row at a time regrew every relation's slice, about 26 MB on Jetson's check run (agni issue 2138).
// Rows in any other order, or for a relation already holding rows, are appended.
func fileRows(into map[string][]facts.Row, rows []facts.Row) {
	sorted := slices.IsSortedFunc(rows, func(a, b facts.Row) int { return strings.Compare(a.Relation, b.Relation) })
	for i := 0; i < len(rows); {
		j := i + 1
		for j < len(rows) && rows[j].Relation == rows[i].Relation {
			j++
		}
		rel := rows[i].Relation
		if sorted && len(into[rel]) == 0 {
			into[rel] = rows[i:j:j]
		} else {
			into[rel] = append(into[rel], rows[i:j]...)
		}
		i = j
	}
}

// Schema implements ns.Source with the vocabulary's own schema, so the Source and the vocabulary
// cannot disagree about a relation's shape.
func (s *modelSource) Schema(rel string) (ns.Schema, bool) {
	if !s.reg.IsRelation(rel) {
		return ns.Schema{}, false
	}
	return s.vocab.Schema(rel)
}

// Tuples implements ns.Source, reading each row's slots in the relation's declared order.
//
// The engine reads through TuplesContext instead, since a modelSource is an ns.ContextSource. A read
// that fails here panics, because an empty answer would read as a relation with no rows.
func (s *modelSource) Tuples(rel string) []ns.Tuple {
	t, err := s.TuplesContext(context.Background(), rel)
	if err != nil {
		panic(fmt.Sprintf("reading %s: %v", rel, err))
	}
	return t
}

// TuplesContext implements ns.ContextSource. A tier that cannot read its part of the design, such as
// a board whose parts the host could not fetch (agni issue 2302), fails the query that asked.
func (s *modelSource) TuplesContext(ctx context.Context, rel string) ([]ns.Tuple, error) {
	fields, _ := s.reg.SchemaOf(rel)
	rows, err := s.rowsOf(ctx, rel)
	if err != nil {
		return nil, err
	}
	out := make([]ns.Tuple, len(rows))
	for i, f := range rows {
		vals := make([]Value, len(fields))
		for j, fld := range fields {
			vals[j] = fieldValue(f, fld)
		}
		out[i] = ns.Tuple{Vals: vals, Cites: f.Cites}
	}
	return out, nil
}

// Relations implements ns.Source with the vocabulary's base relations, in the order a did-you-mean
// hint uses to break ties.
func (s *modelSource) Relations() []string { return s.vocab.BaseRelations() }

// FactsEnv implements facts.EnvSource. A generator registered in the fact layer reaches the design
// through it.
func (s *modelSource) FactsEnv() *facts.Env { return s.env }

// fieldValue reads one fact Row field as a query Value (string + optional number). The numeric
// field holds both, so a bound term serves equality and comparison alike.
func fieldValue(f facts.Row, fld facts.Field) Value {
	switch fld {
	case facts.FieldSubject:
		return Value{S: f.Subject}
	case facts.FieldObject:
		return Value{S: f.Object}
	case facts.FieldValue:
		return Value{S: f.Value}
	case facts.FieldNum:
		if f.Num != nil {
			return Value{S: ftoa(*f.Num), Num: f.Num, BaseUnit: f.BaseUnit}
		}
		return Value{Absent: true}
	case facts.FieldConditions:
		return Value{S: f.Conditions}
	case facts.FieldQualifier:
		return Value{S: f.Qualifier}
	case facts.FieldTag:
		return Value{S: f.Tag}
	case facts.FieldMin:
		if f.Min != nil {
			return Value{S: ftoa(*f.Min), Num: f.Min, BaseUnit: f.BaseUnit}
		}
		return Value{Absent: true}
	}
	return Value{Absent: true}
}

func ftoa(f float64) string { return strconv.FormatFloat(f, 'g', -1, 64) }

// Work reports the cost of evaluation over b, in the units a work budget charges. It adds the
// engine's own count (Base.Work) to what the circuit walks charged for their own steps
// (facts.Env.Spend). The engine counts the walks' charge against a budget, but it reports that
// charge apart from its work.
func Work(b *Base) int64 {
	w := b.Work()
	if env := facts.EnvOf(b.Source()); env != nil {
		w += env.Spent()
	}
	return w
}

// NewBase projects a Model into its fact base over the process-default relation vocabulary. Use
// NewBaseFrom to supply one explicitly.
//
// A binary that installs no relation catalog gets an EMPTY base, which looks like a query that
// matched nothing. Registry.Installed separates the two.
func NewBase(m check.Model) *Base { return NewBaseFrom(facts.DefaultRegistry(), m) }

// NewBaseFrom projects a Model into its fact base over the given relation vocabulary and indexes it
// for querying. The registry is captured, so what this base can answer is fixed at construction.
//
// Rows are projected when a query first reads a relation, not here (see modelSource).
func NewBaseFrom(reg *facts.Registry, m check.Model) *Base {
	return mustBase(newModelSource(reg, m))
}

// NewSpecLibBase builds a fact base over a whole seeded datasheet corpus with NO design (WS10-010).
// The datasheet relations (`param.max`, `part.audience`) project over every PartSpec the FactSource
// yields, so `agni query --speclib` searches the spec library rather than one design's parts.
// Model-dependent relations and predicates (net.*, component.*, net.reaches) yield nothing.
func NewSpecLibBase(fs param.FactSource) *Base {
	return NewSpecLibBaseFrom(facts.DefaultRegistry(), fs)
}

// NewSpecLibBaseFrom is NewSpecLibBase over an explicit relation vocabulary.
func NewSpecLibBaseFrom(reg *facts.Registry, fs param.FactSource) *Base {
	s := newModelSource(reg, nil)
	for _, f := range reg.SpecLibRows(fs.AllSpecs()) {
		s.rows[f.Relation] = append(s.rows[f.Relation], f)
	}
	return mustBase(s)
}

// mustBase pairs the registry's vocabulary with s. The engine refuses a Source that does not serve
// every base relation of the vocabulary. Both halves here come from one registry, so a refusal
// means a programming error in this file.
func mustBase(s *modelSource) *Base { return datalog.MustBase(s.vocab, s) }

// Validate reports why a query cannot run, reading only the query and the relation vocabulary it
// would run against. No design, no rows.
//
// Without it, a rule compiled from a query fails only when it runs, and the run swallows the
// failure into a clean pass (agni issue 540). A registry with no relation installed still validates
// everything that needs no vocabulary. stdlib/profiles needs that, because it compiles its built-in
// profiles in an init() that runs before any relation catalog has registered.
func Validate(q Query, reg *facts.Registry) error {
	return datalog.Validate(q, reg.Vocabulary())
}

// Reads returns the fact-base relations a query references, sorted and deduped. A query-backed rule
// declares these as the facts it reads, and check.Available gates on them for params and board.
func Reads(q Query) []string { return ReadsFrom(facts.DefaultRegistry(), q) }

// ReadsFrom is Reads over an explicit relation vocabulary, for a caller composing its own.
func ReadsFrom(reg *facts.Registry, q Query) []string {
	return datalog.Reads(q, reg.Vocabulary())
}

// Calls returns every relation and predicate a query's atoms name, after linking its library
// members, sorted and deduped (agni issue 2227). ReadsFrom lists only the stored relations, so a
// caller asking whether a query needs the board also asks here, since a Go predicate such as
// board.part_distance reads the board without a stored board relation.
func Calls(reg *facts.Registry, q Query) []string {
	if linked, err := datalog.Link(q, reg.Vocabulary()); err == nil {
		q = linked
	}
	seen := map[string]bool{}
	var visit func(b datalog.Body)
	visit = func(b datalog.Body) {
		for _, l := range b.Literals {
			switch {
			case l.Pos != nil:
				seen[l.Pos.Relation] = true
			case l.Neg != nil:
				seen[l.Neg.Relation] = true
			case l.Agg != nil:
				visit(l.Agg.Body)
			case l.Opt != nil:
				visit(*l.Opt)
			}
		}
	}
	for _, r := range q.Rules {
		visit(r.Body)
	}
	visit(q.Goal)
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// ColumnKind says what one answer column denotes. See the engine's documentation.
type ColumnKind = datalog.ColumnKind

// ColumnKinds reports what each answer column of q denotes over the process-default vocabulary. It
// reads the signatures declared by q's relations and predicates, and infers kinds through the
// query's rules.
func ColumnKinds(q Query) ([]ColumnKind, error) {
	return ColumnKindsFrom(facts.DefaultRegistry(), q)
}

// ColumnKindsFrom is ColumnKinds over an explicit relation vocabulary.
func ColumnKindsFrom(reg *facts.Registry, q Query) ([]ColumnKind, error) {
	return datalog.ColumnKinds(q, reg.Vocabulary())
}

// didYouMean is the engine's unknown-name hint over a relation vocabulary, for the checks in this
// package that name relations outside an evaluation.
func didYouMean(reg *facts.Registry, rel string) string {
	return ns.DidYouMean(reg.Vocabulary(), rel)
}
