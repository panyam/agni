//go:build !js && !wasip1

// Package otelexport exports `agni serve`'s diagnostics as OpenTelemetry metrics and each request's
// timing as a trace (agni issue 2145). It hangs off internal/server's Diagnostics.Observe and
// Timing.OnRequest hooks, and only cmd/agni imports it, so the browser engine, which links
// internal/server, never links the OpenTelemetry SDK.
//
// The metrics are the numbers the --diagnostics lines hold, read from the same lines, so the file and
// the collector agree. Like the lines, nothing exported names a design. Every attribute key is one of
// AttributeKeys, and every string value comes from a fixed list: a procedure of an agni service, a
// stage or cache kind the engine names, a tier word, a viewer step, or a connect error code. A design
// is the keyed number the lines give it. TestExportedAttributesNameNoDesign walks every metric and
// span to hold this.
package otelexport

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"connectrpc.com/connect"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	"github.com/panyam/goapplib/telemetry"

	"github.com/panyam/agni/core/timing"
	"github.com/panyam/agni/feedback"
)

// The attribute keys the exporter sets. AttributeKeys lists them for the guard test.
const (
	keyDesign    = attribute.Key("agni.design")
	keyStep      = attribute.Key("agni.step")
	keyCacheKind = attribute.Key("agni.cache.kind")
	keyTier      = attribute.Key("agni.cache.tier")
	keyMethod    = attribute.Key("rpc.method")
	keySystem    = attribute.Key("rpc.system")
	keyCode      = attribute.Key("rpc.connect_rpc.error_code")
	keyStage     = attribute.Key("agni.stage")
	keyMillis    = attribute.Key("agni.request.ms")
)

// AttributeKeys are every attribute key the exporter sets on a metric, a span or an event.
var AttributeKeys = []attribute.Key{keyDesign, keyStep, keyCacheKind, keyTier, keyMethod, keySystem, keyCode, keyStage, keyMillis}

// The log messages the exporter writes, each a fixed word, so a log body names no design either.
const (
	msgFailed = "request failed"
	msgSlow   = "slow request"
)

// Exporter turns diagnostics lines into metrics and timed requests into spans. Observe and OnRequest
// are its two hooks, and both are safe for concurrent use.
type Exporter struct {
	tracer trace.Tracer
	// log writes a record for each failed request, and for each request over slow when slow is set
	// (agni issue 2360). Nil writes none.
	log  *slog.Logger
	slow time.Duration

	mu       sync.Mutex
	interval feedback.IntervalLine
	seen     bool
	// The counters' running totals, since an interval line counts its own interval alone.
	requests, evictions, refusals, rereads int64
	cpu                                    time.Duration
	designs                                map[uint64]*designTotals
}

// designTotals is what the exporter keeps of one design: its last line's gauges and its steps'
// running totals.
type designTotals struct {
	held, viewers int64
	steps         map[feedback.ViewerStep]*stepTotals
}

type stepTotals struct {
	requests, failed int64
	total            time.Duration
}

// New returns an Exporter whose metrics are observed through mp and whose spans start on tp. A test
// passes the SDK's in-memory reader and span recorder. Start passes OTLP exporters.
func New(mp metric.MeterProvider, tp trace.TracerProvider) (*Exporter, error) {
	e := &Exporter{tracer: tp.Tracer("agni.serve"), designs: map[uint64]*designTotals{}}
	if err := e.register(mp.Meter("agni.serve")); err != nil {
		return nil, err
	}
	return e, nil
}

// LogTo has e write a log record to h for each request that fails, and for each that takes longer
// than slow when slow is above zero (agni issue 2360). A record holds the request's procedure, its
// connect code or its total time and slowest stage, all from the fixed lists, and nothing else, so
// it names no design as agni's stderr lines can. It is written inside the request's span, so a
// collector links it to the trace.
func (e *Exporter) LogTo(h slog.Handler, slow time.Duration) {
	e.log, e.slow = slog.New(h), slow
}

// Observe takes one interval's diagnostics lines, as Diagnostics.Observe hands them.
func (e *Exporter) Observe(interval feedback.IntervalLine, designs []feedback.DesignLine) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.interval, e.seen = interval, true
	e.requests += int64(interval.Requests)
	e.evictions += interval.Evictions
	e.refusals += interval.Refusals
	e.rereads += interval.SchematicRereads
	e.cpu += interval.CPU
	for _, l := range designs {
		d := e.designs[l.Design]
		if d == nil {
			d = &designTotals{steps: map[feedback.ViewerStep]*stepTotals{}}
			e.designs[l.Design] = d
		}
		d.held, d.viewers = l.Held, int64(l.Viewers)
		for _, s := range l.Steps {
			st := d.steps[s.Step]
			if st == nil {
				st = &stepTotals{}
				d.steps[s.Step] = st
			}
			st.requests += int64(s.Requests)
			st.failed += int64(s.Failed)
			st.total += s.Total
		}
	}
}

// register makes the metrics, each read from the last lines Observe took.
func (e *Exporter) register(m metric.Meter) error {
	var errs []error
	gauge := func(name, unit, desc string) metric.Int64ObservableGauge {
		g, err := m.Int64ObservableGauge(name, metric.WithUnit(unit), metric.WithDescription(desc))
		errs = append(errs, err)
		return g
	}
	counter := func(name, unit, desc string) metric.Int64ObservableCounter {
		c, err := m.Int64ObservableCounter(name, metric.WithUnit(unit), metric.WithDescription(desc))
		errs = append(errs, err)
		return c
	}
	seconds := func(name, desc string) metric.Float64ObservableCounter {
		c, err := m.Float64ObservableCounter(name, metric.WithUnit("s"), metric.WithDescription(desc))
		errs = append(errs, err)
		return c
	}
	live := gauge("agni.server.heap.live", "By", "the live heap the last collection left")
	idle := gauge("agni.server.heap.idle", "By", "the live heap as the server started")
	peak := gauge("agni.server.memory.peak", "By", "the most memory the runtime held from the OS in the last interval")
	held := gauge("agni.server.cache.held", "By", "what the design cache's kept reads hold, by estimate")
	budget := gauge("agni.server.cache.budget", "By", "the design cache's byte budget, 0 for none")
	byKind := gauge("agni.server.cache.held_by_kind", "By", "what the design cache holds, by the kind of entry")
	parts := gauge("agni.server.parts.held", "By", "what the store of board parts holds in memory")
	requests := counter("agni.server.requests", "{request}", "requests served")
	evictions := counter("agni.server.cache.evictions", "{read}", "kept reads dropped to make room")
	refusals := counter("agni.server.cache.refusals", "{read}", "reads refused because they could not fit")
	rereads := counter("agni.server.schematic.rereads", "{read}", "EDIF schematic reads that read their file twice")
	cpu := seconds("agni.server.cpu.time", "CPU time the process used")
	dHeld := gauge("agni.design.held", "By", "what a design's kept reads hold")
	dViewers := gauge("agni.design.viewers", "{snapshot}", "distinct snapshots that asked for a design in the last interval")
	dRequests := counter("agni.design.requests", "{request}", "a design's requests, by viewer step")
	dFailed := counter("agni.design.requests.failed", "{request}", "a design's failed requests, by viewer step")
	dTime := seconds("agni.design.request.time", "time a design's requests took, by viewer step")
	if err := errors.Join(errs...); err != nil {
		return err
	}
	_, err := m.RegisterCallback(func(_ context.Context, o metric.Observer) error {
		e.mu.Lock()
		defer e.mu.Unlock()
		if !e.seen {
			return nil
		}
		l := e.interval
		o.ObserveInt64(live, l.Live)
		o.ObserveInt64(idle, l.IdleLive)
		o.ObserveInt64(peak, l.Peak)
		o.ObserveInt64(held, l.CacheHeld)
		o.ObserveInt64(budget, l.CacheBudget)
		o.ObserveInt64(parts, l.PartsHeld)
		for k, v := range l.CacheKinds {
			o.ObserveInt64(byKind, v, metric.WithAttributes(keyCacheKind.String(string(feedback.CacheKindOf(string(k))))))
		}
		o.ObserveInt64(requests, e.requests)
		o.ObserveInt64(evictions, e.evictions)
		o.ObserveInt64(refusals, e.refusals)
		o.ObserveInt64(rereads, e.rereads)
		o.ObserveFloat64(cpu, e.cpu.Seconds())
		for n, d := range e.designs {
			design := metric.WithAttributes(designAttr(n))
			o.ObserveInt64(dHeld, d.held, design)
			o.ObserveInt64(dViewers, d.viewers, design)
			for s, st := range d.steps {
				at := metric.WithAttributes(designAttr(n), keyStep.String(stepWord(s)))
				o.ObserveInt64(dRequests, st.requests, at)
				o.ObserveInt64(dFailed, st.failed, at)
				o.ObserveFloat64(dTime, st.total.Seconds(), at)
			}
		}
		return nil
	}, live, idle, peak, held, budget, byKind, parts, requests, evictions, refusals, rereads, cpu, dHeld, dViewers, dRequests, dFailed, dTime)
	return err
}

// designAttr is a design's number as an attribute. The lines' numbers are cut to 48 bits, so each
// fits an int64.
func designAttr(n uint64) attribute.KeyValue { return keyDesign.Int64(int64(n & (1<<48 - 1))) }

// OnRequest turns one finished request into a span, as Timing.OnRequest hands it: the request's
// procedure, its stages as child spans at their offsets, and each cached read as an event with its
// cache kind and the tier that answered it. A failed request carries its connect code and no
// message, since an error's text can name a file.
func (e *Exporter) OnRequest(procedure string, end time.Time, s timing.Snapshot, err error) {
	start := end.Add(-s.Total)
	_, root := e.tracer.Start(context.Background(), procedureWord(procedure), trace.WithTimestamp(start),
		trace.WithSpanKind(trace.SpanKindServer),
		trace.WithAttributes(keySystem.String("connect_rpc"), keyMethod.String(procedureWord(procedure))))
	ctx := trace.ContextWithSpan(context.Background(), root)
	for _, st := range s.Stages {
		_, span := e.tracer.Start(ctx, stageWord(st.Name), trace.WithTimestamp(start.Add(st.Start)))
		span.End(trace.WithTimestamp(start.Add(st.Start + st.Dur)))
	}
	for _, l := range s.Lookups {
		root.AddEvent("cache", trace.WithAttributes(keyCacheKind.String(string(feedback.CacheKindOf(l.Layer))), keyTier.String(tierWord(l.Source))))
	}
	if err != nil {
		root.SetAttributes(keyCode.String(connect.CodeOf(err).String()))
		root.SetStatus(codes.Error, "")
	}
	if e.log != nil {
		method := slog.String(string(keyMethod), procedureWord(procedure))
		switch {
		case err != nil:
			e.log.WarnContext(ctx, msgFailed, method, slog.String(string(keyCode), connect.CodeOf(err).String()))
		case e.slow > 0 && s.Total > e.slow:
			attrs := []any{method, slog.Int64(string(keyMillis), s.Total.Milliseconds())}
			if st, ok := s.Slowest(); ok {
				attrs = append(attrs, slog.String(string(keyStage), stageWord(st.Name)))
			}
			e.log.InfoContext(ctx, msgSlow, attrs...)
		}
	}
	root.End(trace.WithTimestamp(end))
}

// procedures are the full procedure names of agni's own services, read from the registered protos.
var procedures = sync.OnceValue(func() map[string]bool {
	out := map[string]bool{}
	protoregistry.GlobalFiles.RangeFiles(func(f protoreflect.FileDescriptor) bool {
		if !strings.HasPrefix(string(f.Package()), "agni.") {
			return true
		}
		svcs := f.Services()
		for i := 0; i < svcs.Len(); i++ {
			ms := svcs.Get(i).Methods()
			for j := 0; j < ms.Len(); j++ {
				out["/"+string(svcs.Get(i).FullName())+"/"+string(ms.Get(j).Name())] = true
			}
		}
		return true
	})
	return out
})

// procedureWord is a procedure of an agni service, or "other".
func procedureWord(p string) string {
	if procedures()[p] {
		return p
	}
	return "other"
}

// stages are the stage names timing.Begin is called with, apart from the ones named by cache kind.
var stages = map[string]bool{
	"availability": true, "coverage": true, "derive.design": true, "evaluate": true, "factbase": true,
	"ingest": true, "locate": true, "model": true, "prefetch.params": true, "read.board": true,
	"read.geometry": true, "read.netlist": true, "resolve.overlay": true, "resolve.tiers": true,
	"rules": true, "wait.cold": true,
}

// layerStages are the stage prefixes whose rest is a cache layer.
var layerStages = map[string]bool{"build": true, "restore": true, "collect": true}

// stageWord is a stage's name, with a cache layer passed through CacheKindOf, or "other".
func stageWord(name string) string {
	if stages[name] {
		return name
	}
	if prefix, layer, ok := strings.Cut(name, "."); ok && layerStages[prefix] {
		return prefix + "." + string(feedback.CacheKindOf(layer))
	}
	return "other"
}

// tierWord is the tier that answered a cached read, or "other".
func tierWord(source string) string {
	switch source {
	case "memory", "store", "built", "uncached":
		return source
	}
	return "other"
}

// steps are the viewer steps a design line counts by.
var steps = map[feedback.ViewerStep]bool{
	feedback.ViewOpen: true, feedback.ViewSeed: true, feedback.ViewSheets: true, feedback.ViewBoard: true,
	feedback.ViewLayers: true, feedback.ViewCheck: true, feedback.ViewOther: true,
}

// stepWord is a viewer step, or "other".
func stepWord(s feedback.ViewerStep) string {
	if steps[s] {
		return string(s)
	}
	return "other"
}

// Allow is agni's allowlist: the attribute keys the exporter sets, and its fixed words. Every
// export passes it, and a log record goes out through telemetry.FilterSlog under it (agni issue
// 2362). The name-free tests walk what the exporter makes against it.
var Allow = telemetry.Allow{Keys: AttributeKeys, Value: FixedWord}

// FixedWord reports whether a string value comes from one of the exporter's fixed lists. None of
// them can name a design.
func FixedWord(v string) bool {
	if v == "connect_rpc" || v == "other" || v == "cache" || v == msgFailed || v == msgSlow || procedureWord(v) == v || stageWord(v) == v || tierWord(v) == v ||
		stepWord(feedback.ViewerStep(v)) == v || string(feedback.CacheKindOf(v)) == v {
		return true
	}
	if prefix, layer, ok := strings.Cut(v, "."); ok && layerStages[prefix] && string(feedback.CacheKindOf(layer)) == layer {
		return true
	}
	for c := connect.Code(1); c <= connect.CodeUnauthenticated; c++ {
		if c.String() == v {
			return true
		}
	}
	return false
}
