package formats

import (
	"bufio"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/panyam/agni/internal/geomath"
)

// asciiSlot is a slotted pad in an ASCII .PcbDoc: its board position and angle, and its hole. A Pad
// record with HOLETYPE=2 is a slot. HOLESIZE is its width, HOLEWIDTH its length, and HOLEROTATION
// turns it within the pad.
type asciiSlot struct {
	x, y, width, length int64 // nm, x and y from the board's origin
	padDeg, slotDeg     float64
}

// asciiSlots reads every slotted Pad record of an ASCII .PcbDoc.
func asciiSlots(t *testing.T, path string, ox, oy int64) []asciiSlot {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	var out []asciiSlot
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "|RECORD=Pad|") || !strings.Contains(line, "|HOLETYPE=2|") {
			continue
		}
		rec := map[string]string{}
		for _, kv := range strings.Split(line, "|") {
			if k, v, ok := strings.Cut(kv, "="); ok {
				if _, seen := rec[k]; !seen {
					rec[k] = v
				}
			}
		}
		out = append(out, asciiSlot{
			x: mils(t, rec["X"]) - ox, y: mils(t, rec["Y"]) - oy,
			width: mils(t, rec["HOLESIZE"]), length: mils(t, rec["HOLEWIDTH"]),
			padDeg: extractNum(t, strings.TrimSpace(rec["ROTATION"])), slotDeg: extractNum(t, strings.TrimSpace(rec["HOLEROTATION"])),
		})
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestAltiumSlotsMatchItsASCIISave holds each slotted pad of the OSP carrier, read from the binary
// .PcbDoc, to the ASCII save Altium wrote of the same board (agni 2084). The hole's drill is the
// slot's width and its DrillSlot the length. On the board the slot runs at the pad's angle plus its
// hole rotation. Every slot on the carrier has hole rotation 0 on pads turned 0, 90, 180 and 270,
// each along its land's long side, so this holds the slot to the pad's frame. An axis is compared
// modulo 180 degrees.
func TestAltiumSlotsMatchItsASCIISave(t *testing.T) {
	const pcb = "../../tools/samples/altium/osp-carrier-v8/OSP_Carrier_V8.PcbDoc"
	ascii, _ := filepath.Glob(filepath.Join(filepath.Dir(pcb), "Outputs", "Assembly", "*.PcbDoc"))
	if len(ascii) != 1 {
		t.Fatalf("%s: %d ASCII saves, want 1; run `make samples-oracle`", pcb, len(ascii))
	}
	rec := asciiBoard(t, ascii[0])
	want := asciiSlots(t, ascii[0], mils(t, rec["ORIGINX"]), mils(t, rec["ORIGINY"]))
	if len(want) != 28 {
		t.Fatalf("the ASCII save has %d slotted pads, want the carrier's 28", len(want))
	}
	_, g := readBoth(t, pcb)
	axis := func(a, b float64) bool {
		d := math.Mod(math.Abs(a-b), 180)
		return d < 1e-6 || 180-d < 1e-6
	}
	matched, slotted := 0, 0
	for _, pl := range g.GetPlacements() {
		for _, pad := range pl.GetPads() {
			if pad.GetDrillSlot() != nil {
				slotted++
			}
			x, y := boardPoint(pl, pad.GetAt())
			for _, w := range want {
				if math.Abs(x-float64(w.x)) > 30 || math.Abs(y-float64(w.y)) > 30 {
					continue
				}
				matched++
				sl := pad.GetDrillSlot()
				if abs(pad.GetDrill()-w.width) > 30 || abs(sl.GetLength()-w.length) > 30 {
					t.Errorf("%s.%s: drill %d nm, slot %v, the ASCII save has %d wide and %d long", pl.GetRefDes(), pad.GetNumber(), pad.GetDrill(), sl, w.width, w.length)
				}
				if got := geomath.SlotAngle(pl, pad); sl == nil || !axis(got, w.padDeg+w.slotDeg) {
					t.Errorf("%s.%s: slot runs at %g degrees on the board, the ASCII save turns its pad %g and its hole %g", pl.GetRefDes(), pad.GetNumber(), got, w.padDeg, w.slotDeg)
				}
			}
		}
	}
	if matched != len(want) {
		t.Errorf("found %d of the ASCII save's %d slotted pads on the board", matched, len(want))
	}
	if slotted != len(want) {
		t.Errorf("the board has %d slotted pads, the ASCII save %d", slotted, len(want))
	}
}
