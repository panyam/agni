package server

import (
	"context"
	"encoding/json"
	"io"
	"slices"
	"sync"
	"time"

	"connectrpc.com/connect"
	"github.com/panyam/agni/core/timing"
	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/memwatch"
	"github.com/panyam/agni/readers/edif"
	"github.com/panyam/agni/service"
)

// Diagnostics writes `agni serve --diagnostics` lines (agni issue 2123). At the end of each interval
// it writes one feedback.IntervalLine for the server, and one feedback.DesignLine for each design a
// request touched. A team sizes its pods from them without sending us a design.
//
// The Timing interceptor hands it every request once the request is done. A viewer's requests name
// a snapshot rather than a design, so it charges a request to the design the snapshot was ingested
// for. A request whose snapshot it never saw ingested, such as one another replica ingested, goes
// to the design its cached reads name.
type Diagnostics struct {
	// Out receives the lines, one JSON object each. Nil writes none, for a server that only hands
	// them to Observe.
	Out io.Writer
	// Observe, when set, is handed each interval's lines as the interval ends, after Out gets them,
	// so an exporter reads the numbers the file holds (agni issue 2145). It runs on the goroutine
	// that ends the interval, and must not keep the slice past the call.
	Observe func(interval feedback.IntervalLine, designs []feedback.DesignLine)
	// Interval is how often lines are written. Zero means a minute.
	Interval time.Duration
	// Keys numbers each design, as it numbers the routing key the server issues (agni issue 1827).
	// Replicas given one key number a design alike, so their lines join. Nil draws a random key, and
	// the numbers mean nothing past this process.
	Keys *service.DesignKeys
	// Cache is the server's design cache, for what it keeps of each design and its budget.
	Cache *service.DesignCache
	// Parts is the server's store of board parts held in memory, for an interval line's
	// parts_held_bytes. Nil counts none.
	Parts interface{ Held() int64 }
	// Board counts a kept board for a design line. Nil leaves a line's board out.
	Board func(*geom.BoardGeometry) *feedback.BoardShape

	mu       sync.Mutex
	start    time.Time
	last     time.Time
	idleLive int64
	// cpu is the process's CPU time at the end of the last interval (see memwatch.CPU).
	cpu      time.Duration
	watch    *memwatch.Watch
	evicted  int64
	refused  int64
	rereads  int64 // edif.SchematicRereads at the end of the last interval
	requests int
	// snapshotDesign names the stored design a snapshot's definition reads, or "" for none (see
	// NamesSnapshots).
	snapshotDesign func(ctx context.Context, snapshot string) string
	// snapshots maps a snapshot's name to the design it was ingested for, and reads maps the URI a
	// cached read names, a design's or its board's, to the design it was read for.
	snapshots map[string]string
	reads     map[string]string
	// designs is every design seen, and active the ones touched in this interval.
	designs map[string]*diagDesign
	active  map[string]*diagActivity
}

// diagDesign is what Diagnostics keeps of a design across intervals.
type diagDesign struct {
	// uris are the URIs its cached reads name, its own among them.
	uris    map[string]bool
	written bool
}

// diagActivity is one design's requests in the current interval.
type diagActivity struct {
	viewers map[string]bool
	steps   map[feedback.ViewerStep]*feedback.DiagStep
	order   []feedback.ViewerStep
}

// maxNames bounds the snapshot and read maps. Past it they start again, and a request whose snapshot
// was forgotten is charged by its reads, as one from another replica is.
const maxNames = 1 << 14

// Start reads the idle server's memory and begins sampling its peak. Call it before the server
// takes requests, then run Run.
func (d *Diagnostics) Start() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.Interval <= 0 {
		d.Interval = time.Minute
	}
	if d.Keys == nil {
		d.Keys = service.NewDesignKeys(nil)
	}
	d.start = time.Now()
	d.last = d.start
	d.idleLive = memwatch.Live()
	d.cpu = memwatch.CPU()
	d.watch = memwatch.Start()
	d.evicted, d.refused = d.Cache.Evictions(), d.Cache.Refusals()
	d.rereads = edif.SchematicRereads()
	d.snapshots = map[string]string{}
	d.reads = map[string]string{}
	d.designs = map[string]*diagDesign{}
	d.active = map[string]*diagActivity{}
}

// Run writes lines every Interval until ctx ends, then writes the last interval's and stops
// sampling.
func (d *Diagnostics) Run(ctx context.Context) {
	t := time.NewTicker(d.Interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			d.Flush()
			d.watch.Stop()
			return
		case <-t.C:
			d.Flush()
		}
	}
}

// Flush ends the current interval: it writes its lines and starts the next.
func (d *Diagnostics) Flush() {
	live := memwatch.Live()
	peak := d.watch.Reset()
	cpu := memwatch.CPU()
	held, budget := d.Cache.Held()
	if budget <= 0 {
		// With no budget the cache sizes nothing as it goes, so the line estimates what it holds.
		held = d.Cache.Kept(nil).Bytes
	}
	evicted, refused := d.Cache.Evictions(), d.Cache.Refusals()
	rereads := edif.SchematicRereads()
	var parts int64
	if d.Parts != nil {
		parts = d.Parts.Held()
	}

	d.mu.Lock()
	now := time.Now()
	interval := feedback.IntervalLine{
		Kind: feedback.DiagInterval, Time: now.Unix(),
		Interval: now.Sub(d.last), Uptime: now.Sub(d.start),
		IdleLive: d.idleLive, Live: live, Peak: peak,
		CacheHeld: held, CacheBudget: budget, PartsHeld: parts, CacheKinds: cacheKinds(d.Cache.HeldByKind()),
		CPU:       max(cpu-d.cpu, 0),
		Evictions: evicted - d.evicted, Refusals: refused - d.refused,
		Requests: d.requests, Designs: len(d.active),
		SchematicRereads: rereads - d.rereads,
	}
	type pending struct {
		line *feedback.DesignLine
		uris map[string]bool
	}
	var designs []pending
	for uri, a := range d.active {
		dd := d.designs[uri]
		line := &feedback.DesignLine{
			Kind: feedback.DiagDesign, Time: now.Unix(),
			Design: d.number(uri), FirstRead: !dd.written,
			Viewers: len(a.viewers),
		}
		for _, s := range a.order {
			line.Steps = append(line.Steps, *a.steps[s])
		}
		dd.written = true
		uris := make(map[string]bool, len(dd.uris))
		for u := range dd.uris {
			uris[u] = true
		}
		designs = append(designs, pending{line, uris})
	}
	d.last, d.requests, d.cpu = now, 0, cpu
	d.evicted, d.refused, d.rereads = evicted, refused, rereads
	d.active = map[string]*diagActivity{}
	d.mu.Unlock()

	// What the cache keeps is read outside the lock, since it takes the cache's own.
	lines := make([]any, 0, len(designs)+1)
	lines = append(lines, interval)
	designLines := make([]feedback.DesignLine, 0, len(designs))
	for _, p := range designs {
		d.shape(p.line, d.Cache.Kept(p.uris))
		lines = append(lines, p.line)
		designLines = append(designLines, *p.line)
	}
	if d.Out != nil {
		var buf []byte
		for _, l := range lines {
			b, err := json.Marshal(l)
			if err != nil {
				continue
			}
			buf = append(append(buf, b...), '\n')
		}
		_, _ = d.Out.Write(buf)
	}
	if d.Observe != nil {
		d.Observe(interval, designLines)
	}
}

// shape fills a design line from what the cache keeps of the design.
func (d *Diagnostics) shape(line *feedback.DesignLine, k service.KeptReads) {
	line.Held = k.Bytes
	line.Inputs = feedback.Inputs{DesignFiles: k.DesignFiles, DesignBytes: k.DesignBytes, BoardFiles: k.BoardFiles, BoardBytes: k.BoardBytes}
	if k.Design != nil {
		line.Sheets, line.Parts, line.Nets = len(k.Design.GetSheets()), len(k.Design.GetComponents()), len(k.Design.GetNets())
		for _, n := range k.Design.GetNets() {
			line.Pins += len(n.GetConnections())
		}
	}
	if k.Board != nil && d.Board != nil {
		line.Board = d.Board(k.Board)
	}
}

// NamesSnapshots has d ask names for the stored design a snapshot reads, when d never saw it
// ingested, as a replica doesn't for a snapshot another replica made (agni issue 2155). names
// answers "" for a snapshot of no stored design, and d then goes by what its reads name. d asks once
// per snapshot. It may be called after Start.
func (d *Diagnostics) NamesSnapshots(names func(ctx context.Context, snapshot string) string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.snapshotDesign = names
}

// storedDesign is the identity of the stored design snapshot reads, by asking NamesSnapshots' names
// outside d.mu, or "" when d knows the snapshot already, has no names, or the snapshot reads none.
func (d *Diagnostics) storedDesign(snapshot string) string {
	if snapshot == "" {
		return ""
	}
	d.mu.Lock()
	_, known := d.snapshots[snapshot]
	names := d.snapshotDesign
	d.mu.Unlock()
	if known || names == nil {
		return ""
	}
	return names(context.Background(), snapshot)
}

// number is a design's number in the lines.
func (d *Diagnostics) number(uri string) uint64 { return d.Keys.Number(uri) }

// observe charges one finished request to its design.
func (d *Diagnostics) observe(req connect.AnyRequest, resp connect.AnyResponse, err error, s timing.Snapshot) {
	design, viewer := "", ""
	msg := req.Any()
	ingest, isIngest := msg.(*webapi.IngestRequest)
	stored := ""
	if m, ok := msg.(interface{ GetSnapshot() string }); ok && !isIngest {
		stored = d.storedDesign(m.GetSnapshot())
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.designs == nil {
		return
	}
	d.requests++
	switch {
	case isIngest:
		design, viewer = ingest.GetSnapshot().GetUri(), ingest.GetSnapshotId()
		if resp != nil {
			if snap, ok := resp.Any().(*webapi.Snapshot); ok && snap.GetName() != "" {
				// A design is charged by its identity, as its routing key numbers it (agni issue
				// 1827): a stored design by its name, and any other by its netlist's URI, which its
				// reads name too.
				if n := snap.GetTiers().GetNetlistUri(); n != "" {
					design = service.DesignIdentity(snap.GetDesign(), n)
				}
				viewer = snap.GetName()
				d.remember(d.snapshots, viewer, design)
			}
		}
	default:
		if m, ok := msg.(interface{ GetSnapshot() string }); ok {
			viewer = m.GetSnapshot()
			design = d.snapshots[viewer]
			if design == "" && stored != "" {
				design = stored
			}
		}
	}
	if design == "" {
		for _, l := range s.Lookups {
			if to, ok := d.reads[l.URI]; ok {
				design = to
				break
			}
		}
	}
	if design == "" {
		design = readOf(s.Lookups)
	}
	if design == "" {
		return
	}
	if viewer != "" && d.snapshots[viewer] == "" {
		// Later requests on the snapshot go by what this one found, without asking the store again.
		d.remember(d.snapshots, viewer, design)
	}
	dd := d.designs[design]
	if dd == nil {
		dd = &diagDesign{uris: map[string]bool{design: true}}
		d.designs[design] = dd
	}
	d.remember(d.reads, design, design)
	for _, l := range s.Lookups {
		if l.URI != "" {
			dd.uris[l.URI] = true
			d.remember(d.reads, l.URI, design)
		}
	}
	a := d.active[design]
	if a == nil {
		a = &diagActivity{viewers: map[string]bool{}, steps: map[feedback.ViewerStep]*feedback.DiagStep{}}
		d.active[design] = a
	}
	if viewer != "" {
		a.viewers[viewer] = true
	}
	step := stepOf(msg)
	st := a.steps[step]
	if st == nil {
		st = &feedback.DiagStep{Step: step}
		a.steps[step] = st
		a.order = append(a.order, step)
	}
	st.Requests++
	if err != nil {
		st.Failed++
	}
	st.Total += s.Total
	st.Slowest = max(st.Slowest, s.Total)
	for _, l := range s.Lookups {
		switch l.Source {
		case "built", "uncached":
			st.Built++
			if k := feedback.CacheKindOf(l.Layer); !slices.Contains(st.BuiltLayers, k) {
				st.BuiltLayers = append(st.BuiltLayers, k)
			}
		case "store":
			st.Restored++
		case "memory":
			st.Kept++
		}
	}
}

// readOf is the design a request's reads were of, for a request no snapshot places. A design, a
// drawing or a model is read for the netlist's URI, and only a board read names the board's.
func readOf(lookups []timing.Lookup) string {
	first := ""
	for _, l := range lookups {
		switch {
		case l.URI == "":
		case l.Layer == "design" || l.Layer == "geometry" || l.Layer == "model":
			return l.URI
		case first == "":
			first = l.URI
		}
	}
	return first
}

// remember sets m[k] = v, starting m again once it holds maxNames.
func (d *Diagnostics) remember(m map[string]string, k, v string) {
	if _, ok := m[k]; !ok && len(m) >= maxNames {
		clear(m)
	}
	m[k] = v
}

// stepOf is the viewer step a request belongs to, by its message.
func stepOf(msg any) feedback.ViewerStep {
	switch r := msg.(type) {
	case *webapi.IngestRequest:
		if r.GetReadBoard() {
			return feedback.ViewBoard
		}
		return feedback.ViewOpen
	case *webapi.GetSummaryRequest:
		return feedback.ViewOpen
	case *webapi.GetSheetRequest:
		return feedback.ViewSheets
	case *webapi.GetBoardCatalogRequest, *webapi.GetBoardLayersRequest:
		return feedback.ViewLayers
	case *webapi.CheckDesignRequest:
		return feedback.ViewCheck
	}
	return feedback.ViewOther
}

// cacheKinds sums held by the kinds an interval line names, as a profile groups them, and leaves out
// a kind that holds nothing. Nil when nothing is held.
func cacheKinds(held []service.KindHeld) map[feedback.CacheKind]int64 {
	var out map[feedback.CacheKind]int64
	for _, k := range held {
		if k.Bytes <= 0 {
			continue
		}
		if out == nil {
			out = map[feedback.CacheKind]int64{}
		}
		out[feedback.CacheKindOf(k.Kind)] += k.Bytes
	}
	return out
}
