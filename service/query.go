package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/facts"
	"github.com/panyam/agni/core/num"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/query"
	"github.com/panyam/agni/core/timing"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/jaala/ns"
)

// QueryService evaluates ad-hoc datalog queries over a design's fact base (WS3-029) for the web
// query panel, over the same injected Loader the design and check services use (CONSTRAINTS C13).
// It answers what `agni query` answers and knows no transport. The evaluator sits behind
// query.Evaluator and defaults to query.Default, jaala's semi-naive evaluator.
type QueryService struct {
	// projects is documented on ProjectResolver.
	projects *ProjectResolver
	// boardParts gives a snapshot's board as parts, nil when the host reads the board itself (agni
	// issue 2302). See WithBoardParts.
	boardParts BoardPartsReader
	// sheetParts places answers on sheets from a snapshot's sheet index part, nil when the host
	// reads the drawing (agni issue 2334). See WithSheetParts.
	sheetParts SheetPartsReader
	loader     Loader
	eval       query.Evaluator
	// specs is the datasheet provider. The param.* and component.device_class relations read it
	// (WS9-048). It is nil when serve ran without --params. A project's own params are layered over
	// it per MPN (Overlay.SpecsOver).
	specs param.ParamProvider
}

// NewQueryService returns a QueryService backed by the given loader and an optional datasheet
// provider. It evaluates with query.Default, jaala's semi-naive evaluator. Pass a nil provider when
// no datasheet corpus is wired, and the model's param.* relations then yield no rows (never an
// error).
func NewQueryService(loader Loader, specs param.ParamProvider, projects *ProjectResolver) *QueryService {
	projects = orEmptyResolver(projects)
	return &QueryService{loader: loader, eval: query.Default, specs: specs, projects: projects}
}

// WithBoardParts has the service's queries read a board from its parts when r serves them (agni
// issue 2302), rather than restoring the parsed board. nil reads the board.
func (s *QueryService) WithBoardParts(r BoardPartsReader) *QueryService {
	s.boardParts = r
	return s
}

// WithSheetParts has the service place its query cells on sheets from a snapshot's sheet index part when
// r serves it (agni issue 2334), rather than restoring the drawing. nil reads the drawing.
func (s *QueryService) WithSheetParts(r SheetPartsReader) *QueryService {
	s.sheetParts = r
	return s
}

// RunQuery loads the design, parses and evaluates the datalog query over its fact base, and returns
// the projected columns and answer rows with provenance. A geometry-only file with no netlist and a
// malformed query are both invalid arguments, so the panel shows the parse error inline. A query
// that matches nothing returns an empty row set, not an error.
func (s *QueryService) RunQuery(ctx context.Context, req *webapi.RunQueryRequest) (*webapi.RunQueryResponse, error) {
	return withPartRun(ctx, func(ctx context.Context) (*webapi.RunQueryResponse, error) { return s.runQuery(ctx, req) })
}

func (s *QueryService) runQuery(ctx context.Context, req *webapi.RunQueryRequest) (*webapi.RunQueryResponse, error) {
	ctx, snap, err := s.projects.Snapshot(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	q, err := query.Parse(req.GetQuery())
	if err != nil {
		// %w on both, so the transport finds the syntax error's position (TextPositionOf).
		return nil, fmt.Errorf("%w: %w", ErrInvalidArgument, err)
	}
	d, err := s.read(ctx, snap, q)
	if err != nil {
		return nil, err
	}
	if n := int(req.GetLimit()); n < 0 {
		return nil, fmt.Errorf("%w: limit %d is negative", ErrInvalidArgument, n)
	} else if n > 0 && (q.Limit == 0 || n < q.Limit) {
		// The smaller limit applies, so a request can narrow a query that writes its own.
		q.Limit = n
	}
	bind, err := BindingsFromProto(req.GetBindings())
	if err != nil {
		return nil, err
	}
	resp, err := s.answer(query.NarrowBudget(ctx, req.GetWorkBudget()), d, q, req.GetQuery(), bind, req.GetOmitLocations(), req.GetWitnesses())
	if err != nil {
		if stopped(err) {
			return nil, err
		}
		if overBudget(err) {
			return nil, fmt.Errorf("%w: %s", ErrResourceExhausted, err)
		}
		return nil, fmt.Errorf("%w: %s", ErrInvalidArgument, err)
	}
	return resp, nil
}

// overBudget reports whether an evaluation stopped at its work budget.
func overBudget(err error) bool {
	var be *query.BudgetExceeded
	return errors.As(err, &be)
}

// stopped reports whether an evaluation ended because its caller's context was cancelled or timed
// out. The engine checks the context it is handed, and so do the walks, so a query stops once nobody
// is waiting for it. Reporting that as the caller's mistake (ErrInvalidArgument) would misdescribe
// it, and in a set the same error would repeat for every query left.
func stopped(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// RunQueries answers every query of a set over one read of the design (agni issue 729). Each
// result matches what RunQuery would return for that query alone. A query may fail to parse or name
// something the design's relations lack. That failure is reported against the query's name, and the
// others still answer.
// A set that is unusable as a whole is an invalid argument, and a design that cannot be read fails
// the call as it would fail RunQuery.
func (s *QueryService) RunQueries(ctx context.Context, req *webapi.RunQueriesRequest) (*webapi.RunQueriesResponse, error) {
	return withPartRun(ctx, func(ctx context.Context) (*webapi.RunQueriesResponse, error) { return s.runQueries(ctx, req) })
}

func (s *QueryService) runQueries(ctx context.Context, req *webapi.RunQueriesRequest) (*webapi.RunQueriesResponse, error) {
	ctx, snap, err := s.projects.Snapshot(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	set, err := QuerySetFromProto(req.GetSet())
	if err != nil {
		return nil, err
	}
	if err := set.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidArgument, err)
	}
	// The board is read when any query in the set reads it, so the set still answers over one read.
	var qs []query.Query
	for i := range set.Queries {
		if q, err := set.Compile(i); err == nil {
			qs = append(qs, q)
		}
	}
	d, err := s.read(ctx, snap, qs...)
	if err != nil {
		return nil, err
	}
	ctx = query.NarrowBudget(ctx, req.GetWorkBudget())
	out := &webapi.RunQueriesResponse{Title: set.Title, Preamble: set.Preamble, Source: snap.Design.String()}
	for i, nq := range set.Queries {
		res := &webapi.NamedQueryResult{Name: nq.Name, Description: nq.Description}
		out.Results = append(out.Results, res)
		q, err := set.Compile(i)
		if err != nil {
			res.Error = err.Error()
			res.ErrorAt = TextPositionOf(err)
			continue
		}
		resp, err := s.answer(ctx, d, q, nq.Query, nq.Bind, req.GetOmitLocations(), req.GetWitnesses())
		if err != nil {
			if stopped(err) {
				return nil, err
			}
			res.Error = err.Error()
			continue
		}
		res.Result = resp
	}
	return out, nil
}

// QuerySetFromProto converts the wire form of a query set to the engine's. A binding holding a list
// inside a list is an ErrInvalidArgument naming its query.
func QuerySetFromProto(p *webapi.QuerySet) (query.QuerySet, error) {
	s := query.QuerySet{Title: p.GetTitle(), Preamble: p.GetPreamble()}
	for _, q := range p.GetQueries() {
		bind, err := BindingsFromProto(q.GetBindings())
		if err != nil {
			return query.QuerySet{}, fmt.Errorf("query %q: %w", q.GetName(), err)
		}
		s.Queries = append(s.Queries, query.NamedQuery{Name: q.GetName(), Query: q.GetQuery(), Description: q.GetDescription(), Bind: bind})
	}
	return s, nil
}

// BindingsFromProto converts a request's bindings to the values the engine binds (agni issue 793). A
// value that sets no field binds the empty text, as `""` written in the query would, and a list binds
// the variable to each of its values (agni issue 1121). A list inside a list is an InvalidArgument.
func BindingsFromProto(m map[string]*webapi.QueryValue) (query.Bindings, error) {
	if len(m) == 0 {
		return nil, nil
	}
	out := make(query.Bindings, len(m))
	for k, v := range m {
		l, ok := v.GetKind().(*webapi.QueryValue_List)
		if !ok {
			out[k] = []query.Value{valueFromProto(v)}
			continue
		}
		vals := make([]query.Value, 0, len(l.List.GetValues()))
		for _, e := range l.List.GetValues() {
			if _, nested := e.GetKind().(*webapi.QueryValue_List); nested {
				return nil, fmt.Errorf("%w: binding %s: a list holds text or numbers, not another list", ErrInvalidArgument, k)
			}
			vals = append(vals, valueFromProto(e))
		}
		out[k] = vals
	}
	return out, nil
}

func valueFromProto(v *webapi.QueryValue) query.Value {
	if n, ok := v.GetKind().(*webapi.QueryValue_Number); ok {
		return query.Number(n.Number)
	}
	return query.Text(v.GetText())
}

// BindingsProto converts bound values to their wire form: a value carrying a number is a number, any
// other is text, and a variable bound to anything but exactly one value is a list.
func BindingsProto(b query.Bindings) map[string]*webapi.QueryValue {
	if len(b) == 0 {
		return nil
	}
	out := make(map[string]*webapi.QueryValue, len(b))
	for k, vals := range b {
		if len(vals) == 1 {
			out[k] = valueProto(vals[0])
			continue
		}
		l := &webapi.QueryValueList{Values: make([]*webapi.QueryValue, len(vals))}
		for i, v := range vals {
			l.Values[i] = valueProto(v)
		}
		out[k] = &webapi.QueryValue{Kind: &webapi.QueryValue_List{List: l}}
	}
	return out
}

func valueProto(v query.Value) *webapi.QueryValue {
	if v.Num != nil {
		return &webapi.QueryValue{Kind: &webapi.QueryValue_Number{Number: *v.Num}}
	}
	return &webapi.QueryValue{Kind: &webapi.QueryValue_Text{Text: v.S}}
}

// ListQuerySets answers which query sets the design's project keeps, inherited ones first (agni
// issue 745). See ProjectResolver.QuerySets for what an absent project and an empty one answer.
func (s *QueryService) ListQuerySets(ctx context.Context, req *webapi.ListQuerySetsRequest) (*webapi.ListQuerySetsResponse, error) {
	ctx, snap, err := s.projects.Snapshot(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	sets, project, err := snap.ProjectsOr(s.projects).QuerySets(ctx, snap.Design)
	if err != nil {
		return nil, err
	}
	out := &webapi.ListQuerySetsResponse{Project: project}
	for _, n := range sets {
		out.QuerySets = append(out.QuerySets, &webapi.NamedQuerySet{Name: n.Name, Set: QuerySetProto(n.Set), Source: n.Source})
	}
	return out, nil
}

// ParseQuerySet reads a set file's text into its wire form, checked as `agni query --set` checks it.
// A set that does not parse is an invalid argument, so a viewer shows the reason beside the file.
func (s *QueryService) ParseQuerySet(_ context.Context, req *webapi.ParseQuerySetRequest) (*webapi.ParseQuerySetResponse, error) {
	set, err := query.ParseQuerySet([]byte(req.GetText()))
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidArgument, err)
	}
	return &webapi.ParseQuerySetResponse{Set: QuerySetProto(set)}, nil
}

// QuerySetProto converts a query set to its wire form, for a caller that read one from a file.
func QuerySetProto(s query.QuerySet) *webapi.QuerySet {
	p := &webapi.QuerySet{Title: s.Title, Preamble: s.Preamble}
	for _, q := range s.Queries {
		p.Queries = append(p.Queries, &webapi.NamedQuery{Name: q.Name, Query: q.Query, Description: q.Description, Bindings: BindingsProto(q.Bind)})
	}
	return p
}

// designRead is one read of a design, shared by every query asked of it. It holds the model, one
// fact base over it, and the schematic geometry, which loads once and only when some answer has a
// cell to place on a sheet.
type designRead struct {
	// The snapshot reads through loader, which is an upload's or the service's.
	loader Loader
	u      mounts.URI
	source string
	model  check.Model
	base   *query.Base
	reg    *facts.Registry // the vocabulary base answers over, the project's library included
	ov     Overlay
	snap   Snap
	// parts gives the board's index from its parts, nil when the host reads the board (agni issue
	// 2302).
	parts BoardPartsReader
	// sheetParts gives the sheet index part, nil when the host reads the drawing (agni issue 2334).
	sheetParts SheetPartsReader

	geomLoaded bool
	ix         sheetIndex
	drawnComps map[string]bool
	drawnNets  map[string]bool
}

// read builds the snapshot's model and fact base once, with the board tier only when one of qs reads
// it (agni issue 987).
func (s *QueryService) read(ctx context.Context, snap Snap, qs ...query.Query) (*designRead, error) {
	// The READ was stamped with a lexicon, and the snapshot's overlay holds it (see readopt.go). That
	// lexicon decides what `net.rail`, `net.feedback` and their derivatives answer (WS3-113). A query
	// composes no catalog, so the overlay's rules are not read here.
	//
	// One FULL Model backs the board.* and param.* relations and the per-cell locate classifier
	// (WS9-039). It holds the netlist, the board and the params (WS9-048). The snapshot's tiers come
	// from the design's
	// declaration, so a query of a schematic companion counts the netlist's 1617 nets rather than the
	// drawing's 4572 per-sheet segments (agni issue 656).
	u, ov, nu, bu, source := snap.Design, snap.Overlay, snap.Netlist, snap.Board, snap.Design.String()
	// The project's own library joins the vocabulary here, so every query surface that reads through
	// this function sees it (agni issue 773). A library that does not compose fails the read rather
	// than answering without it.
	reg, err := ov.Registry()
	if err != nil {
		return nil, err
	}
	// Kept between requests when the loader caches (agni issue 895), so a second query on a design
	// costs its evaluation rather than a read and a projection of every relation.
	model, baseOver, err := buildModelCachedTier(ctx, LoaderOr(snap, s.loader), nu, bu, ov, s.specs, boardTierFor(reg, qs...), boardPartsFor(s.boardParts, snap))
	if err != nil {
		return nil, err
	}
	d := &designRead{loader: LoaderOr(snap, s.loader), u: u, source: source, model: model, base: baseOver(reg), reg: reg, ov: ov, snap: snap, parts: s.boardParts, sheetParts: s.sheetParts}
	if drawingTierFor(reg, qs...) {
		if err := d.attachDrawing(ctx); err != nil {
			return nil, err
		}
	}
	return d, nil
}

// drawingTierFor reports whether any of qs names a drawing relation, its own rules and the library
// members it calls included, as boardTierFor reads them (agni issue 2591).
func drawingTierFor(reg *facts.Registry, qs ...query.Query) bool {
	for _, q := range qs {
		for _, rel := range query.Calls(reg, q) {
			if check.TierOf(rel) == check.TierDrawing {
				return true
			}
		}
	}
	return false
}

// boardTierFor returns ReadBoard when any of qs names a board.* relation or predicate. A query's own
// rules and the library members it calls count too, since query.Calls links them over reg first. A
// Go predicate such as board.part_distance counts, though it is no stored relation (agni issue 2227).
func boardTierFor(reg *facts.Registry, qs ...query.Query) BoardTier {
	for _, q := range qs {
		for _, rel := range query.Calls(reg, q) {
			if check.TierOf(rel) == check.TierBoard {
				return ReadBoard
			}
		}
	}
	return SkipBoard
}

// geometry loads the schematic geometry on first use and returns the sheet index and the entities it
// draws. Empty maps mean no geometry, in which case no locate reasons are emitted (the design renders
// on an auto-layout that draws every entity).
func (d *designRead) geometry(ctx context.Context, loader Loader) (sheetIndex, map[string]bool, map[string]bool) {
	if !d.geomLoaded {
		d.geomLoaded = true
		src := sheetsOf(ctx, d.sheetParts, d.snap, func() (*geom.SchematicGeometry, bool) {
			return snapGeometry(ctx, loader, d.snap, d.ov.ReadOptions()...)
		})
		d.ix = src.index(d.model)
		// A board-only design's cells locate on its board, its only drawing (agni issue 1466).
		if d.snap.BoardOnly() {
			d.ix.board = locateBoard(ctx, loader, d.snap, nil, d.parts)
		}
		if src.drawn() {
			d.drawnComps, d.drawnNets = src.drawnEntities()
		}
	}
	return d.ix, d.drawnComps, d.drawnNets
}

// answer evaluates one query over a read and assembles its response, echoing queryText as the
// response's query. With witnesses each row records how it was derived (agni issue 794). Without
// them the evaluation runs unchanged. An error comes from the evaluator (a malformed or unanswerable
// query), and the caller decides what it means for the call.
func (s *QueryService) answer(ctx context.Context, d *designRead, q query.Query, queryText string, bind query.Bindings, omitLocations, witnesses bool) (*webapi.RunQueryResponse, error) {
	// Work is measured on this read's own fact base, so it counts this query alone. It is reported so
	// a deployment can see what its queries cost before it sets a budget (agni issue 792).
	before := query.Work(d.base)
	opts := query.EvalOptions(ctx)
	if len(bind) > 0 {
		opts = append(opts, query.Bind(bind))
	}
	if witnesses {
		opts = append(opts, query.Witnesses())
	}
	// When a timed request asks for plans, it gets this evaluation's plan (agni issue 914). The plan
	// is recorded even when the evaluation stops at its budget, since a stopped evaluation is where a
	// reader most wants one.
	var plan *query.ExplainReport
	if timing.Explaining(ctx) {
		plan = &query.ExplainReport{}
		opts = append(opts, query.Explain(plan))
	}
	// An author who expected rows asks why there are none (agni issue 1965). jaala fills the absence
	// only when the answer is empty, so a query that answers rows pays nothing.
	var absent *query.Absence
	if timing.AskingWhyNot(ctx) {
		absent = &query.Absence{}
		opts = append(opts, query.WhyNot(absent))
	}
	// A page of the answer says how many rows it left out (agni issue 896). Without an offset or a
	// limit every row is returned, so nothing is counted.
	total := -1
	if q.Limit > 0 || q.Offset > 0 || len(q.After) > 0 {
		opts = append(opts, query.Total(&total))
	}
	endEval := timing.Begin(ctx, "evaluate")
	table, err := s.eval.EvalTable(ctx, q, d.base, opts...)
	endEval()
	if plan != nil {
		timing.Planned(ctx, queryText, plan.String())
	}
	if absent != nil && absent.Rows == 0 && (absent.Goal != nil || absent.Error != "") {
		timing.Absent(ctx, queryText, absent.String())
	}
	if err != nil {
		return nil, err
	}
	resp := d.present(ctx, q, queryText, table, 0, len(table.Rows), bind, omitLocations)
	resp.Work = query.Work(d.base) - before
	if total >= 0 {
		resp.Total = int32(total)
	}
	resp.Warnings = append(QueryWarnings(q), d.ov.LibraryWarnings()...)
	resp.Warnings = append(resp.Warnings, unconvertedWarnings(d.reg, q, queryText, d.model)...)
	return resp, nil
}

// present builds the response for rows [lo, hi) of table and echoes queryText as the response's
// query. q produced table by evaluating over d's base with bind. RunQuery presents every row of its
// own evaluation, and a QueryRead presents a page of an evaluation someone else ran, so both answer
// in one shape.
func (d *designRead) present(ctx context.Context, q query.Query, queryText string, table *query.Table, lo, hi int, bind query.Bindings, omitLocations bool) *webapi.RunQueryResponse {
	cols := q.Columns()
	kinds, kindVars, refTerms := columnKindsIn(d.reg, q)
	// Query and Source come from the request rather than being re-derived, so a saved response
	// cannot describe a different run than the one that produced these rows.
	resp := &webapi.RunQueryResponse{
		Columns: make([]string, len(cols)), ColumnKinds: kinds,
		Query: queryText, Source: d.source, Bindings: BindingsProto(bind),
	}
	for i, c := range cols {
		resp.Columns[i] = string(c)
	}
	// Entity cells get their sheets so the panel can badge them and navigate on click (WS9-038).
	// Nets resolve from the netlist alone; components need schematic geometry, loaded best-effort, so
	// a netlist-only file yields no component badges rather than an error. A scalar-only query loads
	// no geometry.
	var ix sheetIndex
	navigable := false
	for i := range kinds {
		if kinds[i] != "" || kindVars[i] != "" {
			navigable = true
			break
		}
	}
	// A navigable cell missing from drawnComps/drawnNets gets a locate reason (WS9-039). A caller
	// that draws nothing asks for no locations, which skips the drawing and most of the response's
	// bytes (omit_locations).
	// A witness names entities too (agni issue 794), so a witnessed answer is located even when its
	// columns are all scalars.
	locate := (navigable || table.Witness != nil) && !omitLocations
	var drawnComps, drawnNets map[string]bool
	if locate {
		ix, drawnComps, drawnNets = d.geometry(ctx, d.loader)
	}
	// Each entity the cells name is located once and kept in resp.Entities, and each citation once
	// in resp.Sources, so a net on a thousand rows costs one entry rather than a thousand copies of
	// its sheets (agni issue 916). Rows point into both.
	entityAt := map[string]int32{}
	entity := func(kind, ref, pin string) int32 {
		key := kind + "\x00" + ref + "\x00" + pin
		if n, ok := entityAt[key]; ok {
			return n
		}
		e := &webapi.AnswerEntity{Kind: kind, Ref: ref, Pin: pin}
		if locate {
			e.SheetIds = ix.sheetsFor(&checkspb.Subject{Kind: kind, Ref: ref, Pin: pin})
			e.Reason = ix.undrawn(cellReason(d.model, kind, ref, drawnComps, drawnNets, len(e.SheetIds) > 0))
		}
		resp.Entities = append(resp.Entities, e)
		n := num.Int32(len(resp.Entities))
		entityAt[key] = n
		return n
	}
	// The table's columns are the query's. So when a kind or a pin's ref is read from a variable, the
	// code finds that variable by its column.
	colAt := make(map[query.Var]int, len(table.Columns))
	for i, c := range table.Columns {
		colAt[c] = i
	}
	sources := NewSourceTable(resp)
	var witnesses *witnessPresenter
	if table.Witness != nil {
		witnesses = newWitnessPresenter(d.reg, q, entity, sources, d.u.Path)
	}
	for ri := lo; ri < hi; ri++ {
		values := table.Rows[ri]
		bound := func(v query.Var) query.Value {
			if i, ok := colAt[v]; ok {
				return values[i]
			}
			return query.Value{}
		}
		cells := make([]string, len(cols))
		for i, c := range cols {
			cells[i] = query.Display(bound(c))
		}
		row := &webapi.QueryRow{Cells: cells}
		if table.Why != nil && table.Why[ri] != nil {
			row.CellWhy = make([]string, len(cols))
			for i, c := range cols {
				if j, ok := colAt[c]; ok {
					row.CellWhy[i] = table.Why[ri][j]
				}
			}
		}
		sources.Cite(row, portableCites(table.Cites[ri], d.u.Path))
		if witnesses != nil {
			row.Witnesses = witnesses.nodes(table.Witness[ri])
		}
		if navigable {
			for i := range cols {
				// A polymorphic column takes its kind from THIS row's binding of the kind variable
				// and puts it on the wire so the client types the cell the same way (agni issue 338).
				kind := kinds[i]
				if v := kindVars[i]; v != "" {
					kind = entityKind(bound(v).S)
					if row.CellKinds == nil {
						row.CellKinds = make([]string, len(cols))
					}
					row.CellKinds[i] = kind
				}
				// A pin cell carries the ref this row bound, and the ref answers which sheets the pin
				// is on and whether it is drawn.
				ref := cells[i]
				if kind == check.KindPin {
					ref = termValue(refTerms[i], bound)
					if row.CellRefs == nil {
						row.CellRefs = make([]string, len(cols))
					}
					row.CellRefs[i] = ref
					// A pin is left a scalar when its component did not resolve.
					if ref == "" {
						kind = ""
					}
				}
				if kind != "" {
					pin := ""
					if kind == check.KindPin {
						pin = cells[i]
					}
					if row.CellEntity == nil {
						row.CellEntity = make([]int32, len(cols))
					}
					row.CellEntity[i] = entity(kind, ref, pin)
				}
			}
		}
		resp.Rows = append(resp.Rows, row)
	}
	return resp
}

// drawnEntities collects the ref_des with a symbol placement and the nets with a wire in the
// faithful geometry. Membership answers whether highlighting an entity paints anything, in either
// render mode, since SVG and WebGL draw the same geometry.
func drawnEntities(g *geom.SchematicGeometry) (comps, nets map[string]bool) {
	comps, nets = map[string]bool{}, map[string]bool{}
	for _, sh := range g.GetSheets() {
		for _, pl := range sh.GetPlacements() {
			comps[pl.GetRefDes()] = true
		}
		for _, w := range sh.GetWires() {
			if n := w.GetNet(); n != "" {
				nets[n] = true
			}
		}
	}
	return comps, nets
}

// cellReason returns why a navigable cell will not highlight in the faithful view (WS9-039), or
// UNSPECIFIED when the entity IS drawn. An undrawn entity is explained by its netlist facts
// (virtual `#` symbol, power rail, unknown ref/net); an undrawn entity with no such fact is
// NO_GEOMETRY (drawn nowhere for no more specific reason). A drawn entity never gets a reason, so a
// rail that happens to carry a wire (e.g. VBUS) reports UNSPECIFIED.
//
// onSheet reports whether the cell resolved to any sheet. A BUS has no other drawn-test, since a
// bus is neither a placement nor a named wire. Keep it identical to AnnotateSheets' rule for a bus
// finding.
func cellReason(m check.Model, kind, subject string, drawnComps, drawnNets map[string]bool, onSheet bool) checkspb.LocateReason {
	if kind == check.KindBus {
		if onSheet {
			return checkspb.LocateReason_LOCATE_REASON_UNSPECIFIED
		}
		return checkspb.LocateReason_LOCATE_REASON_BUS_NOT_DRAWN
	}
	drawn := drawnComps[subject]
	if kind == check.KindNet {
		drawn = drawnNets[subject]
	}
	// A pin is drawn if its COMPONENT is, and is explained by its component's facts. Asking about the
	// pin designator instead would answer about a thing called "5".
	if kind == check.KindPin {
		kind = check.KindComponent
	}
	if drawn {
		return checkspb.LocateReason_LOCATE_REASON_UNSPECIFIED
	}
	switch check.LocateReason(m, kind, subject) {
	case check.LocateVirtual:
		return checkspb.LocateReason_LOCATE_REASON_VIRTUAL_SYMBOL
	case check.LocatePowerRail:
		return checkspb.LocateReason_LOCATE_REASON_POWER_RAIL_NO_WIRE
	case check.LocateNotInDesign:
		return checkspb.LocateReason_LOCATE_REASON_NOT_IN_DESIGN
	default:
		return checkspb.LocateReason_LOCATE_REASON_NO_GEOMETRY
	}
}

// columnKinds derives each answer column's entity kind for the panel's click-to-locate (WS9-038):
// "component" (a ref_des), "net", "bus", or "" (a scalar or unresolved column). The engine reads it
// from what each relation and predicate DECLARES about its arguments, never their labels (agni issue
// 548), and follows derived relations into their bodies (agni issue 654). An aggregate column is
// scalar even when it reduces an entity variable, since count(?ref) is a number.
//
// kindVars[i] names the variable whose per-row binding types column i, for a relation like
// `entity(?name, ?kind)` whose answer set mixes components, nets and buses (agni issue 338). It is
// "" for an ordinary column, and where it is set, kinds[i] is "". refs[i] is the term locating a
// column whose entity is found only through another, such as a pin through its component.
//
// A query the engine cannot type answers with plain columns rather than failing, since typing only
// decides which cells are clickable.
func columnKinds(q query.Query) (kinds []string, kindVars []query.Var, refs []query.Term) {
	return columnKindsIn(facts.DefaultRegistry(), q)
}

// columnKindsIn is columnKinds over an explicit vocabulary. A design's read composes that
// vocabulary with its project's own library, so a project member's columns type as clickable as a
// shipped one's.
func columnKindsIn(reg *facts.Registry, q query.Query) (kinds []string, kindVars []query.Var, refs []query.Term) {
	n := len(q.Select)
	if n == 0 {
		n = len(q.Columns())
	}
	kinds = make([]string, n)
	kindVars = make([]query.Var, n)
	refs = make([]query.Term, n)
	cks, err := query.ColumnKindsFrom(reg, q)
	if err != nil {
		return kinds, kindVars, refs
	}
	for i, ck := range cks {
		if i >= n {
			break
		}
		kinds[i], kindVars[i], refs[i] = ck.Kind, ck.KindFrom, ck.Owner
	}
	return kinds, kindVars, refs
}

// termValue resolves a term against one answer row. A constant yields itself and a variable yields
// its binding, which the row keeps even when the projection dropped the column.
func termValue(t query.Term, bound func(query.Var) query.Value) string {
	if t.Const != nil {
		return t.Const.S
	}
	if t.Var != "" {
		return bound(t.Var).S
	}
	return ""
}

// entityKind passes through the kinds a POLYMORPHIC column can take and rejects everything else.
// The vocabulary is check's. Pins are left out because entity() does not enumerate them. A pin
// cell is clickable through a pin column and its cell_refs instead (see columnKinds).
func entityKind(s string) string {
	switch s {
	case check.KindComponent, check.KindNet, check.KindBus:
		return s
	}
	return ""
}

// ListRelations returns the queryable relation catalog (WS9-037) for the panel's relation picker:
// the built-in relations, the shipped library's derived relations and the predicates, plus any
// overlay-registered relations, pre-sorted by kind then name (query.Catalog). It loads no design, so
// it never fails on a bad path and the client can fetch it once at startup.
//
// A request naming a path answers that one place in the namespace tree instead (describeEntry), and
// an unknown path is ErrInvalidArgument carrying the engine's suggestion.
func (s *QueryService) ListRelations(ctx context.Context, req *webapi.ListRelationsRequest) (*webapi.ListRelationsResponse, error) {
	reg, err := s.catalogRegistry(ctx, req.GetSnapshot(), req.GetOverlay())
	if err != nil {
		return nil, err
	}
	if p := req.GetPath(); p != "" {
		e, err := describeEntry(reg, p)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", ErrInvalidArgument, err)
		}
		return &webapi.ListRelationsResponse{Entry: e}, nil
	}
	resp := &webapi.ListRelationsResponse{}
	for _, r := range query.CatalogFrom(reg) {
		info := &webapi.RelationInfo{
			Name:       r.Name,
			Args:       r.Args,
			Summary:    r.Summary,
			Kind:       r.Kind,
			Detail:     r.Detail,
			Definition: r.Definition,
		}
		if e, err := query.DescribeFrom(reg, r.Name); err == nil {
			info.Signature = e.Signature()
		}
		resp.Relations = append(resp.Relations, info)
	}
	for _, e := range query.EntityQueries() {
		resp.EntityQueries = append(resp.EntityQueries, &webapi.EntityQuery{Kind: e.Kind, Label: e.Label, Query: e.Query, Teaches: e.Teaches, Binds: e.Binds})
	}
	for _, e := range query.Examples() {
		resp.Examples = append(resp.Examples, &webapi.ExampleQuery{Label: e.Label, Query: e.Query, Teaches: e.Teaches})
	}
	sq := query.Search()
	resp.SearchQuery = &webapi.SearchQuery{Query: sq.Query, Teaches: sq.Teaches, Bind: sq.Bind, Pattern: sq.Pattern}
	return resp, nil
}

// portableCites rewrites a fact's provenance so it names the design the way the CALLER did, rather
// than the ABSOLUTE host path the loader handed the reader (agni issue 242). It keys on the design's
// own URI path, so it holds however the design was addressed. A cite not containing that path, such
// as a datasheet citation, is left alone.
func portableCites(cites []string, designPath string) []string {
	if designPath == "" || len(cites) == 0 {
		return cites
	}
	out := make([]string, len(cites))
	for i, c := range cites {
		if j := strings.Index(c, designPath); j > 0 {
			out[i] = c[j:]
		} else {
			out[i] = c
		}
	}
	return out
}

// catalogRegistry returns the vocabulary a catalog request describes. With no snapshot named, it is
// the shipped vocabulary with overlay's libraries. With a snapshot named, the snapshot's project
// library and its own library join the shipped one, exactly as a query of that snapshot reads them.
func (s *QueryService) catalogRegistry(ctx context.Context, name string, overlay *webapi.OverlayConfig) (*facts.Registry, error) {
	_, snap, ok, err := s.projects.OptionalSnapshot(ctx, name)
	if err != nil {
		return nil, err
	}
	if ok && overlay != nil {
		return nil, fmt.Errorf("%w: ListRelations takes a snapshot or an overlay, not both; the snapshot's config is its vocabulary", ErrInvalidArgument)
	}
	if !ok {
		ov, err := ComposeOverlay(overlay, "")
		if err != nil {
			return nil, err
		}
		return ov.Registry()
	}
	return snap.Overlay.Registry()
}

// describeEntry is one place in the namespace tree as the wire carries it, with a module's direct
// children described one level deep. The CLI's `--relations <path>` prints this same message, so the
// two surfaces cannot describe a member differently.
func describeEntry(reg *facts.Registry, path string) (*webapi.RelationEntry, error) {
	if path == "." {
		path = "" // the wire's spelling of the root, since an empty path asks for the flat catalog
	}
	e, err := query.DescribeFrom(reg, path)
	if err != nil {
		return nil, err
	}
	out := entryProto(reg, e)
	for _, m := range e.Members {
		c, err := query.DescribeFrom(reg, m)
		if err != nil {
			return nil, err
		}
		out.Members = append(out.Members, entryProto(reg, c))
	}
	return out, nil
}

// entryProto converts one entry without its members. A member's reference markdown is attached
// where one exists, as the flat catalog attaches it.
func entryProto(reg *facts.Registry, e query.Entry) *webapi.RelationEntry {
	out := &webapi.RelationEntry{
		Path:       e.Path,
		EntryKind:  string(e.Kind),
		Doc:        e.Doc,
		Module:     e.Module,
		Definition: e.Definition,
	}
	if e.Kind == ns.EntryModule {
		return out
	}
	out.Signature = e.Signature()
	out.Detail = reg.Doc(e.Path)
	for _, a := range e.Args {
		out.Args = append(out.Args, a.Name)
		if a.Inferred {
			out.Inferred = append(out.Inferred, a.Name)
		}
	}
	return out
}

// RunSpecLibQuery answers a query over a datasheet corpus with no design (`agni query --speclib`):
// the param.* and part.* relations range over every spec in fs rather than one design's parts. It
// answers through the same projection RunQuery does, so its rows, kinds, citations and work are a
// RunQueryResponse built one way (agni issue 1045). source names the corpus for the response. A
// query that does not parse is an invalid argument, carrying its position as RunQuery's does. With
// witnesses each row carries how it was derived, as RunQueryRequest.witnesses asks.
func (s *QueryService) RunSpecLibQuery(ctx context.Context, fs param.FactSource, queryText, source string, bind query.Bindings, witnesses bool) (*webapi.RunQueryResponse, error) {
	q, err := query.Parse(queryText)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidArgument, err)
	}
	reg := facts.DefaultRegistry()
	d := &designRead{source: source, base: query.NewSpecLibBaseFrom(reg, fs), reg: reg}
	// A corpus is drawn nowhere, so nothing is located.
	return s.answer(ctx, d, q, queryText, bind, true, witnesses)
}

// TextPositionOf returns the place err points to in its query's text when err is a query that would
// not parse, and nil otherwise. The Connect transport attaches it to a RunQuery failure as an error
// detail, and RunQueries sets it on the query that failed, so a client can point at the place.
func TextPositionOf(err error) *webapi.TextPosition {
	p, ok := query.ErrorPosition(err)
	if !ok {
		return nil
	}
	return &webapi.TextPosition{Offset: num.Int32(p.Offset), Line: num.Int32(p.Line), Column: num.Int32(p.Column), Caret: p.Caret}
}

// QueryWarnings is q's lint as the wire carries it (agni issue 1963). A warning names what the query
// likely got wrong although it ran, and changes no row. It is nil when the lint finds nothing.
func QueryWarnings(q query.Query) []*webapi.QueryWarning {
	var out []*webapi.QueryWarning
	for _, w := range query.Lint(q) {
		out = append(out, &webapi.QueryWarning{Rule: w.Rule, Message: w.Message})
	}
	return out
}

// numericParamRelations publish a datasheet value as a number. A value seeded in a unit with no SI
// conversion publishes an empty number in each of them.
var numericParamRelations = map[string]bool{"param.max": true, "param.range": true, "param.typ": true, "param.pin_range": true}

// unconvertedWarnings names each seeded value with no number that a query over a numeric param
// relation reads (agni issue 1960). A threshold over such a value answers no rows, and a review item
// says why in a note, so a bare query says the same in a warning. When the query text names a symbol
// as a quoted string, only that symbol's values are named.
func unconvertedWarnings(reg *facts.Registry, q query.Query, queryText string, m check.Model) []*webapi.QueryWarning {
	if m == nil {
		return nil
	}
	reads := false
	for _, rel := range query.ReadsFrom(reg, q) {
		reads = reads || numericParamRelations[rel]
	}
	if !reads {
		return nil
	}
	bad := check.UnconvertedParams(m)
	var named []check.UnconvertedParam
	for _, b := range bad {
		if strings.Contains(queryText, strconv.Quote(b.Symbol)) {
			named = append(named, b)
		}
	}
	if len(named) > 0 {
		bad = named
	}
	if len(bad) == 0 {
		return nil
	}
	return []*webapi.QueryWarning{{Message: check.UnconvertedNote(bad)}}
}
