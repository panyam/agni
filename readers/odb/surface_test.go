package odb

import (
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

func surfaceBuilder() *boardBuilder {
	return &boardBuilder{p: &parsedJob{job: &job{step: "pcb"}}, g: &geom.BoardGeometry{}}
}

func contourOf(pts ...pt) contour { return contour{pts: pts} }

// KiCad's export writes a plane fill as one contour that reaches each clearance through a zero-width
// slit. The shape comes back as its outline and a hole per clearance (agni 2014).
func TestASlitSurfaceReadsWithItsHoles(t *testing.T) {
	b := surfaceBuilder()
	slit := contourOf(pt{0, 0}, pt{10, 0}, pt{10, 10}, pt{0, 10}, pt{0, 5}, pt{4, 5}, pt{4, 6}, pt{6, 6}, pt{6, 4}, pt{4, 4}, pt{4, 5}, pt{0, 5})
	sh := b.copperShape("L2", "In1.Cu", []contour{slit})
	if n := len(sh.GetOutline().GetPoints()); n != 6 {
		t.Errorf("the outline has %d points, want the five corners and its closing point", n)
	}
	if len(sh.GetHoles()) != 1 || len(sh.GetHoles()[0].GetPoints()) != 6 {
		t.Errorf("holes %v, want the one clearance as a closed ring", sh.GetHoles())
	}
	if len(b.g.GetReadNotes()) != 0 {
		t.Errorf("notes %v, want none", b.g.GetReadNotes())
	}
}

// A surface that already lists its holes keeps them, and an outline with no slit is left as written.
func TestASurfaceWithHoleContoursKeepsThem(t *testing.T) {
	b := surfaceBuilder()
	outer := contourOf(pt{0, 0}, pt{10, 0}, pt{10, 10}, pt{0, 10}, pt{0, 0})
	hole := contourOf(pt{4, 4}, pt{4, 6}, pt{6, 6}, pt{6, 4}, pt{4, 4})
	sh := b.copperShape("L2", "In1.Cu", []contour{outer, hole})
	if len(sh.GetOutline().GetPoints()) != 5 || len(sh.GetHoles()) != 1 {
		t.Errorf("outline %d points with %d holes, want the 5 written and its 1 hole", len(sh.GetOutline().GetPoints()), len(sh.GetHoles()))
	}
}

// Two lobes joined by a slit are not an outline around a hole, so the contour stays as written and
// the read says why.
func TestASurfaceWhoseSlitsDoNotSplitIsNoted(t *testing.T) {
	b := surfaceBuilder()
	lobes := contourOf(pt{0, 0}, pt{4, 0}, pt{4, 2}, pt{6, 2}, pt{6, 0}, pt{10, 0}, pt{10, 4}, pt{6, 4}, pt{6, 2}, pt{4, 2}, pt{4, 4}, pt{0, 4})
	sh := b.copperShape("L2", "In1.Cu", []contour{lobes})
	if len(sh.GetHoles()) != 0 || len(sh.GetOutline().GetPoints()) != 13 {
		t.Errorf("outline %d points with %d holes, want the 12 written, closed, and no holes", len(sh.GetOutline().GetPoints()), len(sh.GetHoles()))
	}
	notes := b.g.GetReadNotes()
	if len(notes) != 1 || notes[0].GetFile() != "steps/pcb/layers/l2/features" || notes[0].GetField() != "surface" {
		t.Errorf("notes %v, want one surface note on l2's features", notes)
	}
}
