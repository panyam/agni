package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/service"
)

// diagnosticsConfig is --diagnostics with its interval and key (agni issue 2123).
type diagnosticsConfig struct {
	path  string
	every time.Duration
	key   []byte
}

// diagnosticsOpts checks the --diagnostics flags and reads the key file. No path means no
// diagnostics, and nil.
func diagnosticsOpts(path string, every time.Duration, keyFile string) (*diagnosticsConfig, error) {
	if path == "" {
		if keyFile != "" {
			return nil, fmt.Errorf("--diagnostics-key-file keys the lines --diagnostics writes, so it needs --diagnostics")
		}
		return nil, nil
	}
	if every < time.Second {
		return nil, fmt.Errorf("--diagnostics-interval %s: want a second or more", every)
	}
	c := &diagnosticsConfig{path: path, every: every}
	if keyFile != "" {
		b, err := os.ReadFile(keyFile) // #nosec G304 -- the operator names the key file
		if err != nil {
			return nil, fmt.Errorf("--diagnostics-key-file: %w", err)
		}
		c.key = bytes.TrimSpace(b)
		if len(c.key) == 0 {
			return nil, fmt.Errorf("--diagnostics-key-file %s is empty", keyFile)
		}
	}
	return c, nil
}

// start opens the diagnostics file and starts writing to it on life, or returns nil when c is nil.
// "-" writes to stdout, which carries nothing else from agni serve.
func (c *diagnosticsConfig) start(life context.Context, spawn func(func()), cache *service.DesignCache, stdout io.Writer) (*server.Diagnostics, error) {
	if c == nil {
		return nil, nil
	}
	out := stdout
	var f *os.File
	if c.path != "-" {
		var err error
		f, err = os.OpenFile(c.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600) // #nosec G304 -- the operator names the file
		if err != nil {
			return nil, fmt.Errorf("--diagnostics: %w", err)
		}
		out = f
	}
	d := &server.Diagnostics{Out: out, Interval: c.every, Key: c.key, Cache: cache, Board: boardShape}
	d.Start()
	spawn(func() {
		d.Run(life)
		if f != nil {
			_ = f.Close()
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
