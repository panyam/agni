package main

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/panyam/goapplib/telemetry/telemetrytest"
	sdklog "go.opentelemetry.io/otel/sdk/log"
)

// logDesign is design text a line carries, which nothing exported may hold.
const logDesign = "designs/VDD_3V3-board"

func TestServeLogWritesEachLineAsFprintfDid(t *testing.T) {
	var got, want bytes.Buffer
	l := newServeLog(&got)
	l.export(sdklog.NewLoggerProvider(sdklog.WithProcessor(&telemetrytest.LogRecorder{})))
	l.Printf("%s: synced %s (%s)\n", "poll", logDesign, "schematic, layout")
	fmt.Fprintf(&want, "%s: synced %s (%s)\n", "poll", logDesign, "schematic, layout")
	l.Printf("note: poll: reading the poll lease: %v", fmt.Errorf("open %s: gone", logDesign))
	fmt.Fprintf(&want, "note: poll: reading the poll lease: %v\n", fmt.Errorf("open %s: gone", logDesign))
	fmt.Fprintf(l, "mountset: reading %s\n", logDesign)
	fmt.Fprintf(&want, "mountset: reading %s\n", logDesign)
	if got.String() != want.String() {
		t.Errorf("stderr got\n%s\nwant\n%s", got.String(), want.String())
	}
}

func TestServeLogExportsFormatsAndNoDesign(t *testing.T) {
	var stderr bytes.Buffer
	l := newServeLog(&stderr)
	l.Printf("note: written before export starts: %s", logDesign)
	rec := &telemetrytest.LogRecorder{}
	l.export(sdklog.NewLoggerProvider(sdklog.WithProcessor(rec)))
	l.Printf("%s: synced %s (%s)", "poll", logDesign, "schematic")
	l.Printf("note: poll: reading the poll lease: %v", fmt.Errorf("open %s: gone", logDesign))
	fmt.Fprintf(l, "mountset: reading %s\n", logDesign)
	l.Printf("%s", "slow request: "+logDesign)

	logs := rec.Records()
	type got struct {
		body  string
		level slog.Level
	}
	want := []got{
		{"%s: synced %s (%s)", slog.LevelInfo},
		{"note: poll: reading the poll lease: %v", slog.LevelWarn},
		{unlistedLine, slog.LevelInfo},
		{unlistedLine, slog.LevelInfo},
	}
	if len(logs) != len(want) {
		t.Fatalf("exported %d log records, want %d: the line before export starts goes only to stderr", len(logs), len(want))
	}
	for i, r := range logs {
		if r.Body().AsString() != want[i].body {
			t.Errorf("record %d has body %q, want %q", i, r.Body().AsString(), want[i].body)
		}
		if r.SeverityText() != want[i].level.String() {
			t.Errorf("record %d has severity %s, want %s", i, r.SeverityText(), want[i].level)
		}
	}
	w := telemetrytest.Walk(telemetrytest.Exported{Logs: logs}, l.allow())
	if w.Logs != len(want) || len(w.Problems) > 0 {
		t.Errorf("the name-free walk read %d records and found %d problems:\n%s", w.Logs, len(w.Problems), strings.Join(w.Problems, "\n"))
	}
	for _, r := range logs {
		if strings.Contains(fmt.Sprint(r), "VDD_3V3") {
			t.Errorf("an exported record holds design text: %v", r)
		}
	}
}
