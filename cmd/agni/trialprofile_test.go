package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/goapplib/storage/mounts"
)

// profileOf profiles one design of a project under examples/, served as mount m.
func profileOf(t *testing.T, project, m, design string, viewers int) *feedback.Profile {
	t.Helper()
	freshWorkspace(t)
	cliMountSpecs = []string{m + "=" + filepath.Join("..", "..", "examples", project)}
	p, err := profileDesign(context.Background(), "mount://"+m+"/"+design, profileOptions{viewers: viewers})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// A profile opens the design as the viewer does on the server engine, every step of it, and measures
// what each step answered and held (agni issue 2123).
func TestTrialProfileMeasuresTheViewerPath(t *testing.T) {
	p := profileOf(t, "tutorial-project", "tut", "boards/gateway", 2)

	var steps []feedback.ViewerStep
	for _, s := range p.Steps {
		steps = append(steps, s.Step)
		// A build that cannot name its version warms no seed, as `go test` builds, so that step may
		// be skipped. Every other step must work on the tutorial board.
		if s.Status != feedback.StatusOK && (s.Step != feedback.ViewSeed || s.Status != feedback.StatusSkipped) {
			t.Errorf("step %q: %s (%s)", s.Step, s.Status, s.Error)
		}
		if s.Peak <= 0 {
			t.Errorf("step %q measured no peak", s.Step)
		}
	}
	want := []feedback.ViewerStep{feedback.ViewOpen, feedback.ViewSeed, feedback.ViewSheets, feedback.ViewBoard, feedback.ViewLayers, feedback.ViewCheck}
	if !slices.Equal(steps, want) {
		t.Fatalf("steps = %q, want %q", steps, want)
	}
	byStep := map[feedback.ViewerStep]feedback.ProfileStep{}
	for _, s := range p.Steps {
		byStep[s.Step] = s
	}
	for _, s := range []feedback.ViewerStep{feedback.ViewSheets, feedback.ViewLayers, feedback.ViewCheck} {
		if byStep[s].Answer <= 0 {
			t.Errorf("step %q answered no bytes", s)
		}
	}
	if s := byStep[feedback.ViewOpen]; s.Built == 0 {
		t.Errorf("the first open built nothing, so it was not read from the files: %+v", s)
	}
	if s := byStep[feedback.ViewCheck]; s.Live <= 0 {
		t.Errorf("after the check the server holds %d bytes above idle, want the design it read", s.Live)
	}
	if p.Inputs.BoardFiles != 1 || p.Inputs.BoardBytes == 0 || p.Inputs.DesignBytes == 0 {
		t.Errorf("inputs = %+v, want the schematic's files and one board", p.Inputs)
	}
	if p.Pins == 0 || p.Board == nil || p.Board.Tracks == 0 || p.Board.Pads == 0 {
		t.Errorf("pins %d, board %+v, want the design's counts", p.Pins, p.Board)
	}
	if len(p.Viewers) != 3 {
		t.Fatalf("viewer runs = %+v, want one warm, one cold and one restored", p.Viewers)
	}
	for i, warmth := range []feedback.Warmth{feedback.Warm, feedback.Cold} {
		if v := p.Viewers[i]; v.Warmth != warmth || v.Viewers != 2 || v.Failed != 0 || v.Peak <= 0 {
			t.Errorf("viewer run %d = %+v, want 2 %s viewers, none failed", i, v, warmth)
		}
	}
	// One viewer on a server that restores the design from an answers store another server filled,
	// as a replica opens a design another prepared (agni issue 1827).
	if v := p.Viewers[2]; v.Warmth != feedback.Restored || v.Viewers != 1 || v.Failed != 0 || v.Peak <= 0 || v.Live <= 0 || v.Restored == 0 {
		t.Errorf("viewer run 2 = %+v, want 1 restored viewer, none failed, that restored reads and holds the design", v)
	}
	if v := p.Viewers[1]; v.Restored != 0 {
		t.Errorf("the cold run restored %d reads, want none, since its server has no answers store", v.Restored)
	}
}

// Two designs profile as two shapes. This is the positive control for the test above: a profile
// that measured nothing of the design would report the same counts for both.
func TestTrialProfilesOfTwoDesignsDiffer(t *testing.T) {
	gateway := profileOf(t, "tutorial-project", "tut", "boards/gateway", 0)
	cut := profileOf(t, "cross-probe-project", "xp", "boards/jetson-cut", 0)
	if gateway.Pins == cut.Pins || gateway.Inputs.BoardBytes == cut.Inputs.BoardBytes || *gateway.Board == *cut.Board {
		t.Errorf("gateway %d pins, %d board bytes, %+v; jetson-cut %d pins, %d board bytes, %+v; want two shapes",
			gateway.Pins, gateway.Inputs.BoardBytes, *gateway.Board, cut.Pins, cut.Inputs.BoardBytes, *cut.Board)
	}
	if len(gateway.Viewers) != 0 {
		t.Errorf("--viewers 0 measured %d viewer runs, want none", len(gateway.Viewers))
	}
}

// With --warm-seeds=false the profile's server builds no seed for a viewer, as the chart's pods run,
// so the seed step is skipped and the report says why (agni issue 2122).
func TestTrialProfileOfAServerThatDoesNotWarmSeeds(t *testing.T) {
	freshWorkspace(t)
	cliMountSpecs = []string{"tut=" + filepath.Join("..", "..", "examples", "tutorial-project")}
	p, err := profileDesign(context.Background(), "mount://tut/boards/gateway", profileOptions{noWarmSeeds: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range p.Steps {
		if s.Step == feedback.ViewSeed && s.Status != feedback.StatusSkipped {
			t.Errorf("the seed step: %s, want skipped on a server that does not warm seeds", s.Status)
		}
		if s.Step != feedback.ViewSeed && s.Status != feedback.StatusOK {
			t.Errorf("step %q: %s (%s)", s.Step, s.Status, s.Error)
		}
	}
	md := (feedback.Report{Profile: p}).Markdown()
	if !p.SeedsOff || !strings.Contains(md, "--warm-seeds=false") {
		t.Errorf("seeds off %v; the report should say the server warmed none:\n%s", p.SeedsOff, md)
	}
}

// A profile says what the server's cache held, by kind, the board's size three ways, and each packed
// layer and drawn sheet, and none of those lines carries a name from the design (agni issue 2198).
// A layer, sheet, net or part name is whatever its designer typed.
func TestTrialProfileSizesWhatTheServerHoldsAndNamesNothing(t *testing.T) {
	p := profileOf(t, "cross-probe-project", "xp", "boards/jetson-cut", 0)

	held := map[feedback.CacheKind]feedback.HeldKind{}
	for _, h := range p.Held {
		held[h.Kind] = h
	}
	for _, kind := range []feedback.CacheKind{"parse", "design", "board", "model"} {
		if h := held[kind]; h.Entries == 0 || h.Bytes <= 0 {
			t.Errorf("held %q = %+v, want the entry sized", kind, h)
		}
	}
	// The board is drawn before the check, so what the cache held then is measured apart (agni issue
	// 2297). Without parts, drawing the board reads it.
	drawn := map[feedback.CacheKind]feedback.HeldKind{}
	for _, h := range p.HeldDrawn {
		drawn[h.Kind] = h
	}
	if h := drawn["board"]; h.Entries == 0 || h.Bytes <= 0 {
		t.Errorf("held after the draw = %+v, want the board the packer read", p.HeldDrawn)
	}
	// The viewer fetches the board's layers by GET, which the server keeps compressed (agni issue
	// 2207).
	if h := held[feedback.CompressedAnswers]; h.Entries == 0 || h.Bytes <= 0 {
		t.Errorf("compressed answers = %+v, want the board's layers", h)
	}
	// The model reads the board the cache keeps, so the server holds the board once (agni issue
	// 2195).
	if h, ok := held["model's board copy"]; ok {
		t.Errorf("the server holds the model's own copy of the board, %+v", h)
	}
	if bs := p.BoardSize; bs == nil || bs.File <= 0 || bs.Proto <= 0 || bs.Heap <= bs.Proto {
		t.Errorf("board size = %+v, want the file, the proto and a heap above the proto", bs)
	}
	if len(p.Layers) < 5 || p.Layers[0].Layer != "copper 1" || p.Layers[0].Primitives == 0 {
		t.Errorf("layers = %+v, want Jetson's copper first, numbered", p.Layers)
	}
	// Measure's load comes from the features the viewer reads (agni issue 2181).
	if m := p.Measure; m == nil || m.Pads == 0 || m.Tracks == 0 || m.Points != measureGrid*measureGrid || m.Candidates.Max == 0 {
		t.Errorf("measure = %+v, want the cut's pads and tracks hit-tested over the grid", m)
	}
	parts := 0
	for _, s := range p.Sheets {
		parts += s.Parts
	}
	if len(p.Sheets) < 2 || parts == 0 {
		t.Errorf("sheets = %+v, want the schematic's sheets and their parts", p.Sheets)
	}

	ws, err := workspace()
	if err != nil {
		t.Fatal(err)
	}
	src, err := newDesignResolver(ws).Resolve(context.Background(), "mount://xp/boards/jetson-cut")
	if err != nil {
		t.Fatal(err)
	}
	b, err := newLoader().BoardGeometry(localOf(src.BoardURI))
	if err != nil || b == nil {
		t.Fatalf("board: %v", err)
	}
	d, err := newLoader().ReadDesign(localOf(src.NetlistURI))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, l := range b.GetLayers() {
		names = append(names, l.GetName())
	}
	for _, n := range b.GetNets() {
		names = append(names, n.GetNet())
	}
	for _, c := range d.GetComponents() {
		names = append(names, c.GetRefDes())
	}
	for _, s := range d.GetSheets() {
		names = append(names, s.GetName())
	}
	out, err := json.Marshal(struct {
		Held    []feedback.HeldKind
		Size    *feedback.BoardSize
		Layers  []feedback.LayerSize
		Sheets  []feedback.SheetSize
		Measure *feedback.MeasureLoad
	}{p.Held, p.BoardSize, p.Layers, p.Sheets, p.Measure})
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, n := range names {
		// A two-letter name such as R1 can turn up inside a number, so only longer ones are checked.
		if len(n) < 4 {
			continue
		}
		checked++
		if strings.Contains(string(out), n) {
			t.Errorf("the profile's new lines carry %q from the design:\n%s", n, out)
		}
	}
	if checked < 20 {
		t.Fatalf("checked %d names from Jetson's cut, want its layers, nets, parts and sheets", checked)
	}
}

// An IPC-2581 file is both the design and the board, and the profile counts it as the board too
// (agni issue 2198).
func TestTrialProfileCountsAnIPC2581FileAsTheBoard(t *testing.T) {
	dir := t.TempDir()
	data, err := os.ReadFile(filepath.Join("..", "..", "examples", "common", "boards", "demo-board.ipc2581.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "demo-board.ipc2581.xml"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	freshWorkspace(t)
	cliMountSpecs = []string{"b=" + dir}
	p, err := profileDesign(context.Background(), "mount://b/demo-board.ipc2581.xml", profileOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if in := p.Inputs; in.BoardFiles != 1 || in.BoardBytes == 0 || in.DesignFiles != 1 {
		t.Errorf("inputs = %+v, want the one file counted as the design and as the board", in)
	}
}

// With --parts and no --answers-store, a server that has drawn the board holds neither the parsed
// board nor a model, since an open builds no model and the cache keeps the board in its temp folder
// (agni issue 2297). The check after it builds its model over the board's parts and reads no board
// either (agni issue 2302). The model it leaves is the positive control.
func TestTrialProfileOfAServerWithPartsHoldsNoBoardOnceDrawn(t *testing.T) {
	freshWorkspace(t)
	cliMountSpecs = []string{"xp=" + filepath.Join("..", "..", "examples", "cross-probe-project")}
	p, err := profileDesign(context.Background(), "mount://xp/boards/jetson-cut", profileOptions{boardParts: true})
	if err != nil {
		t.Fatal(err)
	}
	kinds := func(hs []feedback.HeldKind) map[feedback.CacheKind]int {
		out := map[feedback.CacheKind]int{}
		for _, h := range hs {
			out[h.Kind] = h.Entries
		}
		return out
	}
	drawn, checked := kinds(p.HeldDrawn), kinds(p.Held)
	if drawn["boardparts"] == 0 {
		t.Fatalf("held after the draw = %+v, want the board's part catalog", p.HeldDrawn)
	}
	for _, kind := range []feedback.CacheKind{"board", "model"} {
		if drawn[kind] != 0 {
			t.Errorf("after the draw the cache holds %d %s entries; want none", drawn[kind], kind)
		}
	}
	// Before agni issue 2302 the model read the board whether or not a rule did. Now no board is
	// read, and the model is the positive control.
	if checked["board"] != 0 {
		t.Errorf("after the check the cache holds %d boards; want none, since the check's model reads the board's parts", checked["board"])
	}
	if checked["model"] == 0 {
		t.Error("after the check the cache holds no model; the check above would pass for nothing")
	}
}

// A stopped server lets its design cache go, so a trial's restored run does not count the servers
// that ran before it (agni issue 2317). Closing the listener alone left the viewer's keep-alive
// connections served, and each one held the handler and the cache behind it.
func TestStoppedProfileServerLetsItsCacheGo(t *testing.T) {
	freshWorkspace(t)
	cliMountSpecs = []string{"tut=" + filepath.Join("..", "..", "examples", "tutorial-project")}
	ws, err := workspace()
	if err != nil {
		t.Fatal(err)
	}
	src, err := newDesignResolver(ws).Resolve(context.Background(), "mount://tut/boards/gateway")
	if err != nil {
		t.Fatal(err)
	}
	u, err := mounts.ParseURI(src.NetlistURI)
	if err != nil {
		t.Fatal(err)
	}
	m, ok := mountset.Find(ws.Mounts(), u.Mount)
	if !ok {
		t.Fatalf("no mount %q", u.Mount)
	}
	srv, err := startServing(m, viewerOpts{noWarmSeeds: true})
	if err != nil {
		t.Fatal(err)
	}
	steps := 0
	(&profileViewer{srv: srv, def: &webapi.Snapshot{Uri: src.NetlistURI}, id: "stop"}).walk(context.Background(), func(s feedback.ViewerStep, _ stepCost, err error) {
		if err != nil && !errors.Is(err, errStepSkipped) {
			t.Errorf("step %q: %v", s, err)
		}
		steps++
	})
	if steps == 0 {
		t.Fatal("the viewer walked no step, so the server held nothing to let go")
	}
	freed := make(chan struct{})
	runtime.AddCleanup(srv.cache(), func(ch chan struct{}) { close(ch) }, freed)
	srv.stop()
	srv.held.Store(nil)
	for range 50 {
		runtime.GC()
		select {
		case <-freed:
			return
		case <-time.After(20 * time.Millisecond):
		}
	}
	t.Fatal("the stopped server's design cache is still reachable")
}
