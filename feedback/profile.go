package feedback

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Profile is what serving one design costs a server, measured by `agni trial --profile` (agni issue
// 2123). A team sizes its pods from it without sending us the design. Like the rest of the Report,
// every field is a count, a byte size, a duration or a value from a fixed vocabulary here.
//
// Memory is the trial process's own, read through runtime/metrics while it serves the design to
// itself on a loopback port. Live is the heap a forced collection leaves, above the idle server's.
// Peak is the most memory the runtime held from the OS at any 10 ms sample during the step, and it
// counts the idle server too, as a pod's limit would.
type Profile struct {
	Inputs Inputs `json:"inputs"`
	// Pins counts every pin a net connects, which sets most of what a design keeps.
	Pins  int         `json:"pins"`
	Board *BoardShape `json:"board,omitempty"`
	// IdleLive and IdlePeak are the server before it opened anything.
	IdleLive int64 `json:"idle_live_bytes"`
	IdlePeak int64 `json:"idle_peak_bytes"`
	// MaxRSS is the most resident memory the OS counted for the process across the whole profile,
	// or 0 where the OS will not say. It runs above the steps' peaks, which count only the Go
	// runtime's memory.
	MaxRSS int64 `json:"max_rss_bytes"`
	// SeedsOff says the server ran with --warm-seeds=false, as the Helm chart's pods do, so no viewer
	// step built a browser-engine seed.
	SeedsOff bool `json:"seeds_off,omitempty"`
	// BoardPartsOn says the server ran with --parts, so the board's layers, keys and features
	// were answered from its parts (agni issue 2237).
	BoardPartsOn bool          `json:"board_parts,omitempty"`
	Steps        []ProfileStep `json:"steps"`
	Viewers      []ViewerRun   `json:"viewers"`
	// Held is what the server's design cache held once one viewer had walked every step, a line per
	// kind of entry (agni issue 2198).
	Held []HeldKind `json:"held,omitempty"`
	// Roles is the design prepared by an ingest process and served by another, under --roles (agni
	// issue 2265).
	Roles *RolesRun `json:"roles,omitempty"`
	// HeldDrawn is what the cache held once that viewer had drawn the board's layers, before its
	// check. A viewer that only looks at a board stops there (agni issue 2297).
	HeldDrawn []HeldKind `json:"held_drawn,omitempty"`
	// BoardSize is the board's size as a file, as a proto and in the heap, or nil for a design with
	// no board.
	BoardSize *BoardSize `json:"board_size,omitempty"`
	// Layers are the board's packed layer chunks, and Sheets the schematic's drawn sheets.
	Layers []LayerSize `json:"layers,omitempty"`
	Sheets []SheetSize `json:"sheets,omitempty"`
	// Measure is the work the viewer's Measure readout does on each cursor move over the board, or
	// nil for a design with no board (agni issue 2181).
	Measure *MeasureLoad `json:"measure,omitempty"`
}

// MeasureLoad counts what the viewer's Measure readout tests on a cursor move over the board (agni
// issue 2181). Each move hit-tests every copper feature whose bounding box holds the cursor, and a
// pour's test walks its outline's edges, then each hole's until one holds the cursor. The counts come
// from the features the viewer reads, at a grid of cursor points over the board's edge, so they
// compare across boards whatever browser runs the viewer.
type MeasureLoad struct {
	Pads   int `json:"pads"`
	Vias   int `json:"vias"`
	Tracks int `json:"tracks"`
	Arcs   int `json:"arcs"`
	Pours  int `json:"pours"`
	// PourRings and PourVertices spread over the pours: each pour's rings, its outline and holes, and
	// its vertices across them.
	PourRings    Spread `json:"pour_rings"`
	PourVertices Spread `json:"pour_vertices"`
	// Points is how many cursor points the grid sampled. Candidates spreads over them the features a
	// move hit-tests, PourCandidates the pours among them, and PourEdges the pour edges the tests walk.
	Points         int    `json:"points"`
	Candidates     Spread `json:"candidates"`
	PourCandidates Spread `json:"pour_candidates"`
	PourEdges      Spread `json:"pour_edges"`
}

// Spread is a count's median, 95th percentile and most over a set of samples.
type Spread struct {
	Median int64 `json:"median"`
	P95    int64 `json:"p95"`
	Max    int64 `json:"max"`
}

// SpreadOf is the spread of samples, which it sorts. It is zero for none.
func SpreadOf(samples []int64) Spread {
	if len(samples) == 0 {
		return Spread{}
	}
	slices.Sort(samples)
	at := func(q float64) int64 { return samples[min(len(samples)-1, int(q*float64(len(samples))))] }
	return Spread{Median: at(0.5), P95: at(0.95), Max: samples[len(samples)-1]}
}

// HeldKind is the cache's entries of one kind, such as "board" or "model".
type HeldKind struct {
	Kind    CacheKind `json:"kind"`
	Entries int       `json:"entries"`
	// Bytes is the entries' heap by the cache's estimate, not a measurement.
	Bytes int64 `json:"bytes"`
}

// BoardSize is the board three ways. Heap over Proto is how much a parsed board inflates in memory.
type BoardSize struct {
	File  int64 `json:"file_bytes"`
	Proto int64 `json:"proto_bytes"`
	// Heap is the live heap after the board is read less the live heap before, each after a
	// collection.
	Heap int64 `json:"heap_bytes"`
}

// LayerSize is one packed layer chunk of the board. Layer is the row's kind with its place among
// rows of that kind, such as "copper 1" or "silk front", since a layer's own name is whatever its
// designer typed.
type LayerSize struct {
	Layer      LayerLabel `json:"layer"`
	Bytes      int64      `json:"bytes"`
	Vertices   int64      `json:"vertices"`
	Primitives int64      `json:"primitives"`
	Labels     int64      `json:"labels"`
}

// CacheKind is a kind of entry a server's design cache holds, from a fixed list (agni issue 2198).
type CacheKind string

// CompressedAnswers is the server's cache of answers marked immutable, such as a board's layers, and
// their brotli copies. Its bytes are measured rather than estimated (agni issue 2207).
const CompressedAnswers CacheKind = "compressed answers"

// BoardParts is the server's store of board parts held in memory (agni issue 2237). Its bytes are
// measured rather than estimated.
const BoardParts CacheKind = "board parts"

// CacheOther is any kind the list does not name, so a new kind in the engine never carries text
// into a report unchecked.
const CacheOther CacheKind = "other"

// cacheKinds are the design cache's kinds, as the service package keys its entries, and the line
// HeldByKind gives a model's own copy of its board.
var cacheKinds = map[CacheKind]bool{
	"parse": true, "design": true, "geometry": true, "board": true, "boardindex": true,
	"viewrenames": true, "model": true, "model's board copy": true, "packedboard": true,
	"packedboardkeys": true, "packedboardread": true, "packedboardrows": true,
	"packedboardstackkeys": true, "boardparts": true,
	// A check on a server with parts holds the board's decoded analysis parts and the board index
	// built from them, not the board (agni issue 2302).
	"analysispart": true, "boardindexparts": true,
	// A server with parts places answers on sheets from the sheets' index part, and a question about
	// one sheet holds that sheet's part while it answers (agni issue 2334).
	"sheetindexpart": true, "sheetpart": true, "sheetsparts": true,
}

// CacheKindOf is kind when the list names it, and CacheOther when it does not.
func CacheKindOf(kind string) CacheKind {
	if k := CacheKind(kind); cacheKinds[k] {
		return k
	}
	return CacheOther
}

// LayerLabel names a board layer by its kind and place, such as "copper 2" or "silk front", since
// its own name is whatever its designer typed. BoardLayerLabels makes them.
type LayerLabel string

// boardRowKinds and boardSides are a board layer row's kinds and sides, as geom.BoardLayerRow lists
// them.
var (
	boardRowKinds = map[string]bool{"copper": true, "edge": true, "through": true, "zones": true, "silk": true, "fab": true, "courtyard": true, "graphic": true}
	boardSides    = map[string]bool{"front": true, "back": true, "inner": true}
)

// BoardLayerLabels labels a board's layer rows, given each row's kind and side in stack order.
// Copper is numbered from the front. Another kind takes its side, and a number when two rows would
// read alike. A kind or side outside the lists reads as "other".
func BoardLayerLabels(kinds, sides []string) []LayerLabel {
	out := make([]LayerLabel, len(kinds))
	seen := map[string]int{}
	copper := 0
	for i, kind := range kinds {
		if !boardRowKinds[kind] {
			kind = "other"
		}
		label := kind
		switch {
		case kind == "copper":
			copper++
			label = fmt.Sprintf("copper %d", copper)
		case i < len(sides) && boardSides[sides[i]]:
			label += " " + sides[i]
		}
		seen[label]++
		if n := seen[label]; n > 1 {
			label = fmt.Sprintf("%s %d", label, n)
		}
		out[i] = LayerLabel(label)
	}
	return out
}

// SheetSize is one drawn schematic sheet, by its place in the design from 1, since a sheet's own
// name is the designer's.
type SheetSize struct {
	Sheet int   `json:"sheet"`
	Bytes int64 `json:"bytes"`
	Parts int   `json:"parts"`
}

// Inputs are the files the design's analysis reads, as the server lists them for a browser. The
// board is its own tier. Design counts the rest: schematics, netlists, descriptors and config.
type Inputs struct {
	DesignFiles int   `json:"design_files"`
	DesignBytes int64 `json:"design_bytes"`
	BoardFiles  int   `json:"board_files"`
	BoardBytes  int64 `json:"board_bytes"`
}

// BoardShape is the board as `agni board` counts it, with its pads.
type BoardShape struct {
	Layers int `json:"layers"`
	Parts  int `json:"parts"`
	Nets   int `json:"nets"`
	Tracks int `json:"tracks"`
	Vias   int `json:"vias"`
	Zones  int `json:"zones"`
	Pads   int `json:"pads"`
}

// ViewerStep is one thing the viewer asks a server for when it opens a design, from a fixed list.
type ViewerStep string

// The steps one viewer's open walks, in order.
const (
	ViewOpen ViewerStep = "open the design"
	// ViewSeed is the browser engine's seed, which a server builds in the background whenever a
	// request names a design, when the build can name its version (agni issues 1525, 1572).
	ViewSeed   ViewerStep = "build the browser engine's seed"
	ViewSheets ViewerStep = "draw every sheet"
	ViewBoard  ViewerStep = "read the board"
	ViewLayers ViewerStep = "pack the board's layers"
	ViewCheck  ViewerStep = "run every rule"
	// ViewOther is any other request a server answers for a design. Only a DesignLine has it.
	ViewOther ViewerStep = "any other request"
)

// ProfileStep is one viewer step on a server that had not read the design before.
type ProfileStep struct {
	Step     ViewerStep    `json:"step"`
	Status   Status        `json:"status"`
	Error    ErrorKind     `json:"error,omitempty"`
	Duration time.Duration `json:"duration_ns"`
	// Answer is the bytes of the step's answers, as binary protobuf.
	Answer int64 `json:"answer_bytes"`
	Live   int64 `json:"live_bytes"`
	Peak   int64 `json:"peak_bytes"`
	// Built, Restored and Kept count the step's cached reads by the tier that answered them: read
	// from the files, restored from the answers store, or already in memory.
	Built    int `json:"built"`
	Restored int `json:"restored"`
	Kept     int `json:"kept"`
}

// Warmth is whether a viewer run found the design already read.
type Warmth string

// A warm run follows the first viewer's open, and a cold run starts on a server that has read
// nothing. A restored run starts on a server that has read nothing but restores the design from an
// --answers-store another server filled, as a replica does when a router sends it a design another
// replica prepared (agni issue 1827).
const (
	Warm     Warmth = "warm"
	Cold     Warmth = "cold"
	Restored Warmth = "restored"
)

// ViewerRun is several viewers opening the design at the same moment, each with its own snapshot,
// each walking every ViewerStep.
type ViewerRun struct {
	Warmth   Warmth        `json:"warmth"`
	Viewers  int           `json:"viewers"`
	Failed   int           `json:"failed"`
	Duration time.Duration `json:"duration_ns"`
	Live     int64         `json:"live_bytes"`
	Peak     int64         `json:"peak_bytes"`
	// Built and Restored count the cached reads the run's viewers built from the files and restored
	// from an answers store, as a step's counts do.
	Built    int `json:"built"`
	Restored int `json:"restored"`
}

// markdown renders the profile for Report.Markdown.
func (p *Profile) markdown(b *strings.Builder) {
	in := p.Inputs
	fmt.Fprintf(b, "\nInputs: %s in %s, board %s in %s, %d pins", mib(in.DesignBytes), files(in.DesignFiles), mib(in.BoardBytes), files(in.BoardFiles), p.Pins)
	if bs := p.Board; bs != nil {
		fmt.Fprintf(b, "; board %d layers, %d parts, %d nets, %d tracks, %d vias, %d zones, %d pads", bs.Layers, bs.Parts, bs.Nets, bs.Tracks, bs.Vias, bs.Zones, bs.Pads)
	}
	fmt.Fprintf(b, ".\n\nIdle server: %s live, %s held. Live below is the heap a collection leaves, above the idle server's. Peak is the most the process held from the OS.\n\n", mib(p.IdleLive), mib(p.IdlePeak))
	b.WriteString("| viewer step | status | time | answer | live | peak | built | restored | kept |\n|---|---|---|---|---|---|---|---|---|\n")
	for _, s := range p.Steps {
		status := string(s.Status)
		if s.Error != ErrorNone {
			status += " (" + string(s.Error) + ")"
		}
		fmt.Fprintf(b, "| %s | %s | %s | %s | %s | %s | %d | %d | %d |\n", s.Step, status, s.Duration.Round(time.Millisecond), mib(s.Answer), mib(s.Live), mib(s.Peak), s.Built, s.Restored, s.Kept)
	}
	for _, s := range p.Steps {
		if s.Step == ViewSeed && s.Status == StatusSkipped && p.SeedsOff {
			b.WriteString("\nThe server ran with --warm-seeds=false, as the Helm chart's pods do, so a viewer on the server engine built no browser-engine seed.\n")
		} else if s.Step == ViewSeed && s.Status == StatusSkipped {
			b.WriteString("\nThis build warms no browser-engine seeds, since it cannot name its version. A release build, or one from `make agni`, warms one per design it opens, which costs more.\n")
		}
	}
	if p.BoardPartsOn {
		b.WriteString("\nThe server ran with --parts, so it answered the board's layers, keys and features and the sheets from their parts.\n")
	}
	if p.MaxRSS > 0 {
		fmt.Fprintf(b, "\nThe OS counted at most %s resident across the whole profile.\n", mib(p.MaxRSS))
	}
	if len(p.Held) > 0 {
		b.WriteString("\nAfter one viewer, the design cache held these, by its own estimate. The first column is once the board was drawn, and the second once every rule had run.\n\n| kind | after the draw | after the check |\n|---|---|---|\n")
		drawn := map[CacheKind]HeldKind{}
		for _, h := range p.HeldDrawn {
			drawn[h.Kind] = h
		}
		cell := func(h HeldKind, ok bool) string {
			if !ok {
				return "none"
			}
			return fmt.Sprintf("%d, %s", h.Entries, size(h.Bytes))
		}
		seen := map[CacheKind]bool{}
		for _, h := range p.Held {
			d, ok := drawn[h.Kind]
			seen[h.Kind] = true
			fmt.Fprintf(b, "| %s | %s | %s |\n", h.Kind, cell(d, ok), cell(h, true))
		}
		for _, d := range p.HeldDrawn {
			if !seen[d.Kind] {
				fmt.Fprintf(b, "| %s | %s | none |\n", d.Kind, cell(d, true))
			}
		}
	}
	if bs := p.BoardSize; bs != nil {
		fmt.Fprintf(b, "\nThe board is %s as files, %s as a proto, and %s in the heap once parsed.\n", mib(bs.File), mib(bs.Proto), mib(bs.Heap))
	}
	if len(p.Layers) > 0 {
		b.WriteString("\n| board layer | packed | vertices | primitives | labels |\n|---|---|---|---|---|\n")
		for _, l := range p.Layers {
			fmt.Fprintf(b, "| %s | %s | %d | %d | %d |\n", l.Layer, size(l.Bytes), l.Vertices, l.Primitives, l.Labels)
		}
	}
	if len(p.Sheets) > 0 {
		b.WriteString("\n| sheet | drawing | parts |\n|---|---|---|\n")
		for _, s := range p.Sheets {
			fmt.Fprintf(b, "| %d | %s | %d |\n", s.Sheet, size(s.Bytes), s.Parts)
		}
	}
	if m := p.Measure; m != nil {
		fmt.Fprintf(b, "\nMeasure reads %d pads, %d vias, %d tracks, %d arcs and %d pours. Over %d cursor points on the board, each move hit-tests the features whose box holds the cursor, and a pour's test walks its edges.\n\n", m.Pads, m.Vias, m.Tracks, m.Arcs, m.Pours, m.Points)
		b.WriteString("| measure | median | p95 | most |\n|---|---|---|---|\n")
		for _, r := range []struct {
			name string
			s    Spread
		}{{"rings per pour", m.PourRings}, {"vertices per pour", m.PourVertices}, {"features tested per move", m.Candidates}, {"pours tested per move", m.PourCandidates}, {"pour edges walked per move", m.PourEdges}} {
			fmt.Fprintf(b, "| %s | %d | %d | %d |\n", r.name, r.s.Median, r.s.P95, r.s.Max)
		}
	}
	if r := p.Roles; r != nil {
		fmt.Fprintf(b, "\nWith --roles, an ingest process took the design through --ingest-mount and prepared %d design(s) in %s. Then a serve process started over the same stores, with no mount, and one viewer walked the stored design on it. Each process is its own, so neither's heap counts in the other's.\n\n", r.Designs, r.PrepareTook.Round(time.Millisecond))
		b.WriteString("| process | peak | live at the end | most live | CPU | cache at the end | most cache | built | restored |\n|---|---|---|---|---|---|---|---|---|\n")
		for _, row := range []struct {
			name string
			run  ProcessRun
		}{{"ingest", r.Ingest}, {"serve, viewing", r.ServeViewing}, {"serve, after a check", r.Serve}} {
			fmt.Fprintf(b, "| %s | %s | %s | %s | %s | %s | %s | %d | %d |\n", row.name, mib(row.run.Peak), mib(row.run.Live), mib(row.run.LivePeak), row.run.CPU.Round(time.Millisecond), mib(row.run.CacheHeld), mib(row.run.CachePeak), row.run.Built, row.run.Restored)
		}
		if len(r.ServeViewing.BuiltLayers) == 0 {
			b.WriteString("\nWhile viewing, the serve process built no cache layer, so it read only what ingest wrote.\n")
		} else {
			fmt.Fprintf(b, "\nWhile viewing, the serve process built these cache layers rather than restoring them: %s.\n", kindList(r.ServeViewing.BuiltLayers))
		}
		if extra := newKinds(r.ServeViewing.BuiltLayers, r.Serve.BuiltLayers); len(extra) > 0 {
			fmt.Fprintf(b, "The check then built: %s.\n", kindList(extra))
		}
		if len(r.ServeSteps) > 0 {
			b.WriteString("\n| serve step | status | time | answer | built | restored | kept |\n|---|---|---|---|---|---|---|\n")
			for _, s := range r.ServeSteps {
				fmt.Fprintf(b, "| %s | %s | %s | %s | %d | %d | %d |\n", s.Step, statusCell(s), s.Duration.Round(time.Millisecond), mib(s.Answer), s.Built, s.Restored, s.Kept)
			}
		}
	}
	if len(p.Viewers) > 0 {
		b.WriteString("\n| viewers at once | design | failed | time | live | peak | built | restored |\n|---|---|---|---|---|---|---|---|\n")
		for _, v := range p.Viewers {
			fmt.Fprintf(b, "| %d | %s | %d | %s | %s | %s | %d | %d |\n", v.Viewers, v.Warmth, v.Failed, v.Duration.Round(time.Millisecond), mib(v.Live), mib(v.Peak), v.Built, v.Restored)
		}
	}
}

// files is a count of files, in words.
func files(n int) string {
	if n == 1 {
		return "1 file"
	}
	return fmt.Sprintf("%d files", n)
}

// size is n bytes in mebibytes, or in kibibytes below one mebibyte, so a small layer does not read
// as nothing.
func size(n int64) string {
	if n < 1<<20 {
		return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
	}
	return mib(n)
}

// mib is n bytes in mebibytes, to one decimal.
func mib(n int64) string { return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20)) }

// RolesRun is agni trial --profile --roles: the design prepared by an ingest process, then served by
// another over the same stores, each its own process (agni issue 2265). It names no design.
type RolesRun struct {
	// Designs counts the designs the ingest process added from the folder, and PrepareTook is how
	// long it took to add and prepare them all.
	Designs     int           `json:"designs"`
	PrepareTook time.Duration `json:"prepare_took_ns"`
	// Ingest and Serve are each process's run, from its own --diagnostics lines. ServeViewing is the
	// serve process once the viewer had walked the design, before a check, and Serve the same
	// process after the check.
	Ingest       ProcessRun `json:"ingest"`
	ServeViewing ProcessRun `json:"serve_viewing"`
	Serve        ProcessRun `json:"serve"`
	// ServeSteps are the viewer's steps on the serve process, with what each built, restored and
	// kept.
	ServeSteps []ProfileStep `json:"serve_steps,omitempty"`
}

// kindList joins cache kinds for a sentence.
func kindList(ks []CacheKind) string {
	out := ""
	for i, k := range ks {
		if i > 0 {
			out += ", "
		}
		out += string(k)
	}
	return out
}

// statusCell is a step's status, with its error's kind when it failed.
func statusCell(s ProfileStep) string {
	if s.Error != ErrorNone {
		return string(s.Status) + " (" + string(s.Error) + ")"
	}
	return string(s.Status)
}

// newKinds are the kinds in after that before lacks, in after's order.
func newKinds(before, after []CacheKind) []CacheKind {
	seen := map[CacheKind]bool{}
	for _, k := range before {
		seen[k] = true
	}
	var out []CacheKind
	for _, k := range after {
		if !seen[k] {
			out = append(out, k)
		}
	}
	return out
}
