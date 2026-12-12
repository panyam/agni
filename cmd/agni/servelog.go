package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/panyam/goapplib/telemetry"
	"go.opentelemetry.io/otel/log"

	"github.com/panyam/agni/internal/otelexport"
)

// unlistedLine is the log body OpenTelemetry gets for a line that came through serveLog's Write.
// Such a line was formatted before serveLog saw it, so it may name a design.
const unlistedLine = "agni serve wrote a line from another package"

// serveLog writes agni serve's lines to stderr, and sends each to OpenTelemetry's logs once export
// starts (agni issue 2362). Stderr gets each line exactly as fmt.Fprintf wrote it before.
//
// A collector gets a line's format string as the log body, and none of its arguments. The format
// comes from agni's code, and the arguments name designs, folders, packs and errors. A line that
// reaches serveLog already formatted, through Write, goes to OpenTelemetry as unlistedLine.
type serveLog struct {
	local io.Writer
	otel  atomic.Pointer[slog.Logger]
	// formats holds each format Printf has sent, which the allowlist passes as a log body.
	formats sync.Map
}

func newServeLog(local io.Writer) *serveLog { return &serveLog{local: local} }

// Printf writes one line to stderr, with a newline added when format has none. Once export
// starts, format goes to OpenTelemetry as the log body, at warning level when it starts with
// "note:". format must be a constant, and go vet's printf check enforces that. A format of a lone
// %s or %v goes as unlistedLine, as a line through Write does.
func (l *serveLog) Printf(format string, args ...any) {
	format = strings.TrimSuffix(format, "\n")
	_, _ = io.WriteString(l.local, fmt.Sprintf(format, args...)+"\n")
	if o := l.otel.Load(); o != nil {
		body := format
		if format == "%s" || format == "%v" {
			// The line came formatted, so it may name a design, and its format says nothing.
			body = unlistedLine
		}
		l.formats.Store(body, true)
		o.Log(context.Background(), level(format), body)
	}
}

// Write passes p to stderr, for a package that takes an io.Writer for its log. Once export starts,
// each line in p goes to OpenTelemetry as unlistedLine.
func (l *serveLog) Write(p []byte) (int, error) {
	n, err := l.local.Write(p)
	if o := l.otel.Load(); o != nil {
		for line := range bytes.Lines(p) {
			o.Log(context.Background(), level(string(line)), unlistedLine)
		}
	}
	return n, err
}

// export starts sending lines to logs. A line written before it starts goes only to stderr.
func (l *serveLog) export(logs log.LoggerProvider) {
	h := telemetry.FilterSlog(nil, logs, "agni-serve", l.allow(), telemetry.FilterOptions{Placeholder: unlistedLine})
	l.otel.Store(slog.New(h))
}

// allow passes otelexport's fixed words, the formats Printf has sent, and unlistedLine.
func (l *serveLog) allow() telemetry.Allow {
	return telemetry.Allow{Keys: otelexport.AttributeKeys, Value: func(v string) bool {
		if _, ok := l.formats.Load(v); ok {
			return true
		}
		return v == unlistedLine || otelexport.FixedWord(v)
	}}
}

func level(line string) slog.Level {
	if strings.HasPrefix(line, "note:") {
		return slog.LevelWarn
	}
	return slog.LevelInfo
}
