package odb

import (
	"io/fs"
	"math"
	"os"
	"testing"
	"testing/fstest"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
)

// jobWith copies a testdata job into memory and replaces the named files.
func jobWith(t *testing.T, dir string, files map[string]string) fs.FS {
	t.Helper()
	src := os.DirFS(dir)
	out := fstest.MapFS{}
	err := fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(src, p)
		out[p] = &fstest.MapFile{Data: b}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for p, s := range files {
		if out[p] == nil {
			t.Fatalf("%s has no %s to replace", dir, p)
		}
		out[p] = &fstest.MapFile{Data: []byte(s)}
	}
	return out
}

// An oval drill symbol is a slot (agni 2068). KiCad's ODB++ export writes Jetson's shield slots as
// oval600.0x1650.0 on the plated drill layer. The hole keeps the slot's width as its diameter, and
// its length and angle go in DrillSlot. The symbol stands upright, and the hit turns it 30 degrees
// clockwise, so the slot runs at 60 degrees on the board.
func TestAnOvalDrillHitReadsAsASlot(t *testing.T) {
	const um = 1000
	fsys := jobWith(t, "testdata/inch-job", map[string]string{
		// U2's pin 2 at (1.25, 0.2) inch, which takes its hole by position.
		"steps/pcb/layers/npth/features": "UNITS=MM\n$0 oval600.0x1650.0\nP 31.75 5.08 0 P 0 8 30\n",
		// VIN's via at (0.9, 0.65) inch, which eda/data ties to its drill hit.
		"steps/pcb/layers/drill/features": "UNITS=MM\n$0 oval600.0x1650.0\nP 22.86 16.51 0 P 0 8 30\n",
	})
	_, g := readJob(t, fsys)

	var pad *geom.Pad
	u2 := placement(t, g, "U2")
	for _, p := range u2.GetPads() {
		if p.GetNumber() == "2" {
			pad = p
		}
	}
	if pad == nil {
		t.Fatal("no U2.2")
	}
	if pad.GetDrill() != 600*um || pad.GetDrillSlot().GetLength() != 1650*um {
		t.Errorf("U2.2 drill %d, slot %v, want 0.6mm wide and 1.65mm long", pad.GetDrill(), pad.GetDrillSlot())
	}
	if got := geomath.SlotAngle(u2, pad); math.Abs(got-60) > 1e-6 {
		t.Errorf("U2.2's slot runs at %v degrees on the board, want 60", got)
	}

	var via *geom.Via
	for _, nc := range g.GetNets() {
		if nc.GetNet() == "VIN" && len(nc.GetVias()) == 1 {
			via = nc.GetVias()[0]
		}
	}
	if via == nil {
		t.Fatal("no VIN via")
	}
	if via.GetDrill() != 600*um || via.GetDrillSlot().GetLength() != 1650*um || math.Abs(via.GetDrillSlot().GetRotationDeg()-60) > 1e-6 {
		t.Errorf("VIN via drill %d, slot %v, want 0.6mm wide, 1.65mm long, at 60 degrees", via.GetDrill(), via.GetDrillSlot())
	}
}

// A mirrored drill hit (orient 9) turns its symbol clockwise and then mirrors it in x, so its slot
// runs at the symbol's axis plus the angle, as a mirrored pad does (agni 2105). The upright slot of
// TestAnOvalDrillHitReadsAsASlot, mirrored at 30 degrees, runs at 120 degrees on the board, where
// the plain hit runs at 60.
func TestAMirroredOvalDrillHitTurnsTheOtherWay(t *testing.T) {
	fsys := jobWith(t, "testdata/inch-job", map[string]string{
		"steps/pcb/layers/npth/features":  "UNITS=MM\n$0 oval600.0x1650.0\nP 31.75 5.08 0 P 0 9 30\n",
		"steps/pcb/layers/drill/features": "UNITS=MM\n$0 oval600.0x1650.0\nP 22.86 16.51 0 P 0 9 30\n",
	})
	_, g := readJob(t, fsys)

	u2 := placement(t, g, "U2")
	var pad *geom.Pad
	for _, p := range u2.GetPads() {
		if p.GetNumber() == "2" {
			pad = p
		}
	}
	if pad == nil || pad.GetDrillSlot() == nil {
		t.Fatalf("U2.2 = %v, want a slotted pad", pad)
	}
	if got := geomath.SlotAngle(u2, pad); math.Abs(got-120) > 1e-6 {
		t.Errorf("U2.2's mirrored slot runs at %v degrees on the board, want 120", got)
	}
	var via *geom.Via
	for _, nc := range g.GetNets() {
		if nc.GetNet() == "VIN" && len(nc.GetVias()) == 1 {
			via = nc.GetVias()[0]
		}
	}
	if via == nil {
		t.Fatal("no VIN via")
	}
	if got := via.GetDrillSlot().GetRotationDeg(); math.Abs(got-120) > 1e-6 {
		t.Errorf("VIN via's mirrored slot runs at %v degrees, want 120", got)
	}
}
