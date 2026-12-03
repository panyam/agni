package altium

import (
	"encoding/binary"
	"math"
	"strconv"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
)

// slotPad is one Pads6 record of a multilayer pad with a slotted hole, laid out as KiCad's Altium
// importer reads it. comp is the owning component's index, or -1 for none. Lengths are Altium's
// units, a ten-thousandth of a mil.
func slotPad(name string, comp int, x, y int32, rot float64, hole, slot int32, slotDeg float64) []byte {
	geomRec := make([]byte, 120)
	geomRec[0] = layerMulti
	binary.LittleEndian.PutUint16(geomRec[3:], none16)
	binary.LittleEndian.PutUint16(geomRec[7:], uint16(comp)) // #nosec G115 -- -1 is none16
	for off, v := range map[int]int32{13: x, 17: y, 21: 800000, 25: 400000, 45: hole} {
		binary.LittleEndian.PutUint32(geomRec[off:], uint32(v)) // #nosec G115 -- a test coordinate
	}
	geomRec[49] = 1
	binary.LittleEndian.PutUint64(geomRec[52:], math.Float64bits(rot))
	// The size-and-shape subrecord: 29 inner sizes as x then y words, 29 inner shapes and a pad
	// byte, then the hole shape (2 a slot) at 262, the slot size at 263 and its rotation at 267.
	shape := make([]byte, 596)
	shape[262] = 2
	binary.LittleEndian.PutUint32(shape[263:], uint32(slot)) // #nosec G115 -- a test length
	binary.LittleEndian.PutUint64(shape[267:], math.Float64bits(slotDeg))
	subs := [][]byte{append([]byte{byte(len(name))}, name...), nil, nil, nil, geomRec, shape}
	out := []byte{0x02}
	for _, s := range subs {
		out = binary.LittleEndian.AppendUint32(out, uint32(len(s))) // #nosec G115 -- a short test subrecord
		out = append(out, s...)
	}
	return out
}

// A Pads6 record whose size-and-shape subrecord names a slot hole reads as a slot (agni 2084). The
// pad's hole size is the slot's width, the slot size its length, and the slot rotation turns it
// within the pad. On the board it runs at the pad's angle plus the slot's, on either side. A
// drilled pad no part owns is a via, whose slot turns in the board's frame. The OSP carrier's
// slots all have rotation 0, so a turned slot and a bottom part stand on this synthetic record.
func TestAPadsSlotReadsItsWidthLengthAndTurn(t *testing.T) {
	const mil = 10000 // Altium units
	var pads6 []byte
	for i := range 2 {
		pads6 = append(pads6, slotPad("1", i, int32(1000*mil*(i+1)), 500*mil, 50, 16*mil, 40*mil, 30)...)
	}
	pads6 = append(pads6, slotPad("", -1, 3000*mil, 500*mil, 50, 16*mil, 40*mil, 30)...)
	// A slot size shorter than its hole runs across the pad.
	pads6 = append(pads6, slotPad("2", 0, 1100*mil, 500*mil, 50, 40*mil, 16*mil, 30)...)

	p := &pcb{board: props{}, stack: []int{layerTop, layerBottom}}
	for i, side := range []string{"TOP", "BOTTOM"} {
		p.comps = append(p.comps, comp{ref: "J" + strconv.Itoa(i+1), p: props{
			"LAYER": side, "X": strconv.Itoa(1000*(i+1)) + "mil", "Y": "500mil", "ROTATION": "20",
		}})
	}
	if err := p.readPads(func(name string, _ bool) ([]byte, error) { return pads6, nil }); err != nil {
		t.Fatal(err)
	}
	g, err := p.toBoard("slots.PcbDoc")
	if err != nil {
		t.Fatal(err)
	}
	const width, length = 16 * 254 * 100, 40 * 254 * 100 // nm
	checked := 0
	for _, pl := range g.GetPlacements() {
		for _, pad := range pl.GetPads() {
			want := 80.0 // the pad's 50 degrees and the slot's 30
			if pad.GetNumber() == "2" {
				want = 170
			}
			sl := pad.GetDrillSlot()
			if pad.GetDrill() != width || sl.GetLength() != length {
				t.Errorf("%s.%s: drill %d, slot %v, want %d wide and %d long", pl.GetRefDes(), pad.GetNumber(), pad.GetDrill(), sl, width, length)
			}
			if got := geomath.SlotAngle(pl, pad); sl == nil || math.Abs(math.Remainder(got-want, 180)) > 1e-9 {
				t.Errorf("%s.%s: slot runs at %g degrees on the board, want %g", pl.GetRefDes(), pad.GetNumber(), got, want)
			}
			checked++
		}
	}
	var via *geom.Via
	for _, nc := range g.GetNets() {
		for _, v := range nc.GetVias() {
			via = v
		}
	}
	if via.GetDrill() != width || via.GetDrillSlot().GetLength() != length || math.Abs(via.GetDrillSlot().GetRotationDeg()-80) > 1e-9 {
		t.Errorf("free pad: via drill %d, slot %v, want %d wide, %d long, at 80 degrees", via.GetDrill(), via.GetDrillSlot(), width, length)
	}
	if checked != 3 {
		t.Fatalf("checked %d pads, want 3", checked)
	}
}
