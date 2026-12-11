package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/panyam/agni/core/timing"
	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/otelexport"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
)

// diagnosticsConfig is --diagnostics with its interval, and the key that numbers designs for it and
// for routing (agni issues 2123, 1827).
type diagnosticsConfig struct {
	path  string
	every time.Duration
	keys  *service.DesignKeys
}

// diagnosticsOpts checks the --diagnostics flags and reads the key file. The key file alone keys the
// routing keys the server issues, with no lines written. No key file draws a key for this process.
func diagnosticsOpts(path string, every time.Duration, keyFile string) (*diagnosticsConfig, error) {
	if path != "" && every < time.Second {
		return nil, fmt.Errorf("--diagnostics-interval %s: want a second or more", every)
	}
	c := &diagnosticsConfig{path: path, every: every}
	var key []byte
	if keyFile != "" {
		b, err := os.ReadFile(keyFile) // #nosec G304 -- the operator names the key file
		if err != nil {
			return nil, fmt.Errorf("--diagnostics-key-file: %w", err)
		}
		key = bytes.TrimSpace(b)
		if len(key) == 0 {
			return nil, fmt.Errorf("--diagnostics-key-file %s is empty", keyFile)
		}
	}
	c.keys = service.NewDesignKeys(key)
	return c, nil
}

// designKeys numbers designs for routing and diagnostics. A nil config, as a test builds, draws a key.
func (c *diagnosticsConfig) designKeys() *service.DesignKeys {
	if c == nil || c.keys == nil {
		return service.NewDesignKeys(nil)
	}
	return c.keys
}

// start opens the diagnostics file and starts writing to it on life, or returns nil when there is
// no --diagnostics.
// "-" writes to stdout, which carries nothing else from agni serve.
//
// observe, when set, hears each interval's lines, and the lines run with no --diagnostics too, every
// --diagnostics-interval, writing nowhere (agni issue 2145). stopped runs once the last interval's
// lines are out, after life ends.
func (c *diagnosticsConfig) start(life context.Context, spawn func(func()), cache *service.DesignCache, parts service.PartStore, stdout io.Writer, observe func(feedback.IntervalLine, []feedback.DesignLine), stopped func()) (*server.Diagnostics, error) {
	if observe == nil && (c == nil || c.path == "") {
		return nil, nil
	}
	if c == nil {
		c = &diagnosticsConfig{every: time.Minute}
	}
	out := stdout
	var f *os.File
	switch {
	case c.path == "":
		out = nil
	case c.path != "-":
		var err error
		f, err = os.OpenFile(c.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600) // #nosec G304 -- the operator names the file
		if err != nil {
			return nil, fmt.Errorf("--diagnostics: %w", err)
		}
		out = f
	}
	d := &server.Diagnostics{Out: out, Interval: c.every, Keys: c.keys, Cache: cache, Board: boardShape, Observe: observe}
	// Only a store in memory holds anything a heap counts. A folder's parts are on disk.
	if held, ok := parts.(interface{ Held() int64 }); ok {
		d.Parts = held
	}
	d.Start()
	spawn(func() {
		d.Run(life)
		if f != nil {
			_ = f.Close()
		}
		if stopped != nil {
			stopped()
		}
	})
	return d, nil
}

// boardShape is a board as `agni board` counts it, with its pads, for a profile or a diagnostics
// line.
func boardShape(b *geom.BoardGeometry) *feedback.BoardShape {
	c := CountBoard(b)
	s := &feedback.BoardShape{Layers: c.Layers, Parts: c.Parts, Nets: c.Nets, Tracks: c.Tracks, Vias: c.Vias, Zones: c.Zones}
	for _, pl := range b.GetPlacements() {
		s.Pads += len(pl.GetPads())
	}
	return s
}

// pageDesignKeys gives a page the routing key of the design it opens, as a snapshot's is numbered
// (agni issue 1827). A page naming a stored design, `design=designs/{d}`, is keyed by that name.
// Otherwise it is keyed by the netlist its path reads. The folder, the entry and a companion name one
// design, so all three get one key. A path that names no design here is keyed as named.
func pageDesignKeys(res *service.ProjectResolver, keys *service.DesignKeys) func(context.Context, mounts.URI, string) string {
	return func(ctx context.Context, u mounts.URI, design string) string {
		if design != "" {
			return keys.Key(design)
		}
		netlist, _, _, err := res.TierURIs(ctx, u, mounts.URI{}, false)
		if err != nil || netlist.IsZero() {
			netlist = u
		}
		return keys.Key(netlist.String())
	}
}

// onRequest is e's span hook for the timing interceptor, nil when --otel is off.
func onRequest(e *otelexport.Exporter) func(string, time.Time, timing.Snapshot, error) {
	if e == nil {
		return nil
	}
	return e.OnRequest
}

// interval is how often the diagnostics lines are written, a minute when c is nil.
func (c *diagnosticsConfig) interval() time.Duration {
	if c == nil || c.every <= 0 {
		return time.Minute
	}
	return c.every
}
