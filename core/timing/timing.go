// Package timing records where one request's time went (agni issue 914): its stages, which cache
// layer answered each read, how long each rule took, and the plan of each query evaluated.
//
// A Recorder travels in the request's context. Every recording call here is a no-op when the
// context holds none, so a request nobody is timing costs one context lookup per call and nothing
// else.
// The package imports only the standard library, so the rule loop in core/check can record into it.
package timing

import (
	"context"
	"fmt"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// Recorder collects one request's timings. Its methods are safe for concurrent use, since a request
// may read its tiers in parallel.
type Recorder struct {
	// Explain asks query evaluations to record their plans (jaala's Explain), which costs time in
	// proportion to the rules and literals a query runs.
	Explain bool
	// WhyNot asks a query evaluation that answers no rows to record why (jaala's WhyNot, agni issue
	// 1965). It costs one more evaluation per literal, and only on an empty answer.
	WhyNot bool
	// Memory asks each stage to record the process's memory as it ends (agni issue 994). Reading it
	// stops the world briefly, so only a request that asks for it is slowed. In wasm, memory only
	// grows. So when a stage's end first shows a higher Sys, that stage raised the peak.
	Memory bool

	mu      sync.Mutex
	start   time.Time
	stages  []Stage
	lookups []Lookup
	rules   []RuleTime
	plans   []Plan
	absent  []Plan
	tiled   []TiledShape
}

// Stage is one named span of a request. Stages nest, so a parent's duration includes its children's.
type Stage struct {
	Name string
	// Start is the span's offset from the start of the request.
	Start time.Duration
	Dur   time.Duration
	// Sys and HeapAlloc are runtime.MemStats' figures as the stage ended, zero unless the Recorder
	// asked for Memory. Sys counts what the runtime has obtained, and in wasm that is the memory's
	// size. HeapAlloc includes garbage not yet collected, since no collection is forced.
	Sys       uint64
	HeapAlloc uint64
}

// Lookup is which tier answered one cached read: "memory" (kept in this process), "store" (the
// persistent tier, such as the browser's), "built" (read and built now) or "uncached" (no cache).
//
// URI is the design or board the read was of, for `agni serve --diagnostics` to charge the request to
// (agni issue 2123). It never leaves the process: the Agni-Timing header and the slow-request log
// carry the layer and the source alone. A read that names no design leaves it empty.
type Lookup struct {
	Layer  string
	Source string
	URI    string
}

// RuleTime is how long one rule's evaluation took, and, when the Recorder asked for Memory, how many
// bytes it allocated, collected or not. Allocation is read process-wide, so a rule run while another
// request allocates is charged for both.
type RuleTime struct {
	Name  string
	Dur   time.Duration
	Alloc uint64
}

// Plan is one query evaluation's plan, as jaala's Explain renders it.
type Plan struct {
	Query string
	Text  string
}

// New returns a Recorder whose clock starts now.
func New() *Recorder { return &Recorder{start: time.Now()} }

type key struct{}

// With returns a context that records into r.
func With(ctx context.Context, r *Recorder) context.Context { return context.WithValue(ctx, key{}, r) }

// From returns the context's Recorder, nil when the request is not being timed.
func From(ctx context.Context) *Recorder {
	r, _ := ctx.Value(key{}).(*Recorder)
	return r
}

// Begin starts a stage and returns the function that ends it, for `defer timing.Begin(ctx, "x")()`.
func Begin(ctx context.Context, name string) func() {
	r := From(ctx)
	if r == nil {
		return func() {}
	}
	t := time.Now()
	return func() {
		st := Stage{Name: name, Start: t.Sub(r.start), Dur: time.Since(t)}
		if r.Memory {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			st.Sys, st.HeapAlloc = m.Sys, m.HeapAlloc
		}
		r.mu.Lock()
		r.stages = append(r.stages, st)
		r.mu.Unlock()
	}
}

// Cached records which tier answered a read of layer.
func Cached(ctx context.Context, layer, source string) { CachedURI(ctx, layer, source, "") }

// CachedURI records which tier answered a read of layer for the design or board at uri.
func CachedURI(ctx context.Context, layer, source, uri string) {
	if r := From(ctx); r != nil {
		r.mu.Lock()
		r.lookups = append(r.lookups, Lookup{Layer: layer, Source: source, URI: uri})
		r.mu.Unlock()
	}
}

// Ruled records that rule took d to evaluate.
func Ruled(ctx context.Context, rule string, d time.Duration) {
	if r := From(ctx); r != nil {
		r.mu.Lock()
		r.rules = append(r.rules, RuleTime{Name: rule, Dur: d})
		r.mu.Unlock()
	}
}

// BeginRule starts timing one rule and returns the function that records it under name, with the
// bytes it allocated when the Recorder asked for Memory (agni issue 994). It is Ruled for a caller
// that wants allocation too.
func BeginRule(ctx context.Context) func(name string) {
	r := From(ctx)
	if r == nil {
		return func(string) {}
	}
	t := time.Now()
	var before uint64
	if r.Memory {
		before = totalAlloc()
	}
	return func(name string) {
		rt := RuleTime{Name: name, Dur: time.Since(t)}
		if r.Memory {
			rt.Alloc = totalAlloc() - before
		}
		r.mu.Lock()
		r.rules = append(r.rules, rt)
		r.mu.Unlock()
	}
}

func totalAlloc() uint64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.TotalAlloc
}

// Explaining reports whether the request asked for query plans.
func Explaining(ctx context.Context) bool {
	r := From(ctx)
	return r != nil && r.Explain
}

// Planned records the plan that one query evaluation ran.
func Planned(ctx context.Context, query, plan string) {
	if r := From(ctx); r != nil {
		r.mu.Lock()
		r.plans = append(r.plans, Plan{Query: query, Text: plan})
		r.mu.Unlock()
	}
}

// AskingWhyNot reports whether the request asked why an empty answer is empty.
func AskingWhyNot(ctx context.Context) bool {
	r := From(ctx)
	return r != nil && r.WhyNot
}

// Absent records why one query evaluation answered no rows, as jaala's Absence renders it.
func Absent(ctx context.Context, query, why string) {
	if r := From(ctx); r != nil {
		r.mu.Lock()
		r.absent = append(r.absent, Plan{Query: query, Text: why})
		r.mu.Unlock()
	}
}

// TiledShape is one copper shape that packing cut into cells before triangulating, because it had
// too many vertices to triangulate whole quickly (agni 2014). render.WithTiled reports it, so a slow
// board shows which shape cost the time and whether tiling worked on it.
//
// Uncut counts cells left larger than the target because every cut across them would have crossed
// a hole. Such a cell costs what the whole shape cost before tiling. SlitPairs counts outline edges
// the ring walks both ways, the zero-width slits of a format whose reader did not split them into
// holes. Either one above zero means the shape's format needs a look.
type TiledShape struct {
	Layer, Net  string
	Vertices    int // outline and holes
	Holes       int
	Cells       int
	LargestCell int // vertices in the biggest cell, holes included
	Uncut       int
	SlitPairs   int
	Dur         time.Duration // triangulating the shape, cells and cuts included
}

// Flagged reports whether the shape hit a case tiling handles badly, an uncut cell or a slit.
func (s TiledShape) Flagged() bool { return s.Uncut > 0 || s.SlitPairs > 0 }

// Tiled records one shape that packing cut into cells.
func Tiled(ctx context.Context, s TiledShape) {
	if r := From(ctx); r != nil {
		r.mu.Lock()
		r.tiled = append(r.tiled, s)
		r.mu.Unlock()
	}
}

// Snapshot is a Recorder's contents at one moment, in the order a reader wants them.
type Snapshot struct {
	Total   time.Duration
	Stages  []Stage    // by start
	Lookups []Lookup   // in the order the reads happened
	Rules   []RuleTime // slowest first
	Plans   []Plan     // in the order the queries ran
	// Absent holds why each empty answer is empty, in the order the queries ran. Text is jaala's
	// Absence as text.
	Absent []Plan
	Tiled  []TiledShape // in the order they finished
}

// Snapshot returns what r has recorded, with the request's total taken now.
func (r *Recorder) Snapshot() Snapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := Snapshot{
		Total:   time.Since(r.start),
		Stages:  append([]Stage(nil), r.stages...),
		Lookups: append([]Lookup(nil), r.lookups...),
		Rules:   append([]RuleTime(nil), r.rules...),
		Plans:   append([]Plan(nil), r.plans...),
		Absent:  append([]Plan(nil), r.absent...),
		Tiled:   append([]TiledShape(nil), r.tiled...),
	}
	sort.SliceStable(s.Stages, func(i, j int) bool { return s.Stages[i].Start < s.Stages[j].Start })
	sort.SliceStable(s.Rules, func(i, j int) bool { return s.Rules[i].Dur > s.Rules[j].Dur })
	return s
}

// Slowest returns the stage taking the most time, so a log line can name what dominated. A stage
// that only wraps others still counts, so the answer is the widest span, and a reader goes from it to
// the stages inside it.
func (s Snapshot) Slowest() (Stage, bool) {
	var best Stage
	for _, st := range s.Stages {
		if st.Dur > best.Dur {
			best = st
		}
	}
	return best, best.Name != ""
}

// Text renders the snapshot for a terminal: the total, each stage, each cache lookup, the slowest
// rules (at most topRules, all of them when topRules is 0), and each plan.
func (s Snapshot) Text(topRules int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "total %s\n", round(s.Total))
	for _, st := range s.Stages {
		fmt.Fprintf(&b, "  %-24s %10s  at %s", st.Name, round(st.Dur), round(st.Start))
		if st.Sys > 0 {
			fmt.Fprintf(&b, "  sys %d MB, heap %d MB", st.Sys>>20, st.HeapAlloc>>20)
		}
		b.WriteString("\n")
	}
	if len(s.Lookups) > 0 {
		parts := make([]string, len(s.Lookups))
		for i, l := range s.Lookups {
			parts[i] = l.Layer + "=" + l.Source
		}
		fmt.Fprintf(&b, "  cache: %s\n", strings.Join(parts, " "))
	}
	rules := s.Rules
	if topRules > 0 && len(rules) > topRules {
		rules = rules[:topRules]
	}
	if len(rules) > 0 {
		fmt.Fprintf(&b, "  slowest rules (%d of %d):\n", len(rules), len(s.Rules))
		for _, r := range rules {
			fmt.Fprintf(&b, "    %-40s %10s", r.Name, round(r.Dur))
			if r.Alloc > 0 {
				fmt.Fprintf(&b, "  allocated %d MB", r.Alloc>>20)
			}
			b.WriteString("\n")
		}
	}
	for _, p := range s.Plans {
		fmt.Fprintf(&b, "  plan for %s\n", p.Query)
		for _, line := range strings.Split(strings.TrimRight(p.Text, "\n"), "\n") {
			fmt.Fprintf(&b, "    %s\n", line)
		}
	}
	for _, p := range s.Absent {
		fmt.Fprintf(&b, "  no rows for %s\n", p.Query)
		for _, line := range strings.Split(strings.TrimRight(p.Text, "\n"), "\n") {
			fmt.Fprintf(&b, "    %s\n", line)
		}
	}
	if len(s.Tiled) > 0 {
		fmt.Fprintf(&b, "  tiled shapes (%d):\n", len(s.Tiled))
		for _, t := range s.Tiled {
			fmt.Fprintf(&b, "    %s\n", t)
		}
	}
	return b.String()
}

// String is one line naming the shape, its size, its cells and its time, with uncut cells and slits
// when there are any.
func (s TiledShape) String() string {
	line := fmt.Sprintf("%s %s: %d vertices, %d holes, %d cells, largest %d, %s", s.Layer, s.Net, s.Vertices, s.Holes, s.Cells, s.LargestCell, round(s.Dur))
	if s.Uncut > 0 {
		line += fmt.Sprintf(", %d uncut", s.Uncut)
	}
	if s.SlitPairs > 0 {
		line += fmt.Sprintf(", %d slits", s.SlitPairs)
	}
	return line
}

// round drops a duration's digits past what a reader compares by.
func round(d time.Duration) time.Duration {
	switch {
	case d >= time.Second:
		return d.Round(10 * time.Millisecond)
	case d >= time.Millisecond:
		return d.Round(10 * time.Microsecond)
	default:
		return d.Round(time.Microsecond)
	}
}
