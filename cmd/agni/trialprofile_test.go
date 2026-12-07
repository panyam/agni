package main

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/feedback"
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
