package allegro

import (
	"encoding/binary"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// slotBoard builds the blocks a placed pad and a via read through, in one release's layout: a
// placed pad (0x32) naming a footprint pad (0x0D) turned padDeg, a via (0x33), and the padstack
// (0x1C) both name, with its drill and its slot's x and y sides. The board unit is a thousandth of
// a mil, as on the BeagleBone AI.
func slotBoard(l *layout, drill, sx, sy uint32, padDeg float64) *boardBuilder {
	const placed, fp, via, ps = 0, 512, 1024, 1536
	b := make([]byte, 4096)
	put := func(off, field int, v uint32) { binary.LittleEndian.PutUint32(b[off+field:], v) }
	b[placed], b[fp], b[via], b[ps] = 0x32, tagPad, tagVia, tagPadstack
	put(placed, l.ppPad, 2)
	put(fp, 24, 4)
	put(fp, l.padRot, uint32(padDeg*1000))
	put(via, l.viaPadstack, 4)
	put(ps, l.psDrill, drill)
	put(ps, l.psSlotX, sx)
	put(ps, l.psSlotY, sy)
	p := &board{b: b, l: l, units: 1, divisor: 1000, strs: map[uint32]string{}, keys: map[uint32]int{1: placed, 2: fp, 3: via, 4: ps}}
	return &boardBuilder{p: p, g: &geom.BoardGeometry{}, layers: []copperLayer{{name: "F.Cu"}, {name: "B.Cu"}}, stacks: map[stackKey]string{}}
}

// A padstack's slot fields give the hole's two sides (agni 2084). The hole's drill is the narrow
// side and its DrillSlot the long one, with its axis 0 degrees in the pad's frame when x is the
// long side and 90 when y is. The pad's own turn stays on the pad. Every slot on the BeagleBone AI
// runs along y, and TestAllegroSlotsMatchTheExtract holds them to its extract. No board read here
// has a slot along x, so that case stands on this synthetic padstack alone.
func TestAPadstackSlotReadsItsWidthLengthAndAxis(t *testing.T) {
	const mil = 25400 // nm, one board unit being a thousandth of one
	cases := []struct {
		name          string
		drill, sx, sy uint32
		wantDrill     int64
		wantLen       int64
		wantDeg       float64
	}{
		{"along y", 20000, 20000, 59843, 20 * mil, 59843 * mil / 1000, 90},
		{"along x", 30000, 70000, 30000, 30 * mil, 70 * mil, 0},
	}
	for _, l := range []*layout{layout172, layout166} {
		for _, c := range cases {
			b := slotBoard(l, c.drill, c.sx, c.sy, 30)
			pad := b.pad(0, false)
			if pad.GetDrill() != c.wantDrill || pad.GetDrillSlot().GetLength() != c.wantLen || pad.GetDrillSlot().GetRotationDeg() != c.wantDeg {
				t.Errorf("%s %s: pad drill %d, slot %v, want %d wide, %d long, at %g degrees in the pad's frame", l.release, c.name, pad.GetDrill(), pad.GetDrillSlot(), c.wantDrill, c.wantLen, c.wantDeg)
			}
			if pad.GetRotationDeg() != 30 {
				t.Errorf("%s %s: pad turned %g, want its own 30", l.release, c.name, pad.GetRotationDeg())
			}
			nc := &geom.NetCopper{}
			b.via(1024, nc)
			v := nc.GetVias()[0]
			if v.GetDrill() != c.wantDrill || v.GetDrillSlot().GetLength() != c.wantLen || v.GetDrillSlot().GetRotationDeg() != c.wantDeg {
				t.Errorf("%s %s: via drill %d, slot %v, want %d wide, %d long, at %g degrees", l.release, c.name, v.GetDrill(), v.GetDrillSlot(), c.wantDrill, c.wantLen, c.wantDeg)
			}
		}
	}

	// A round hole has no slot, and an equal-sided one is round.
	for _, sides := range [][2]uint32{{0, 0}, {25000, 25000}} {
		pad := slotBoard(layout172, 25000, sides[0], sides[1], 0).pad(0, false)
		if pad.GetDrill() != 25*mil || pad.GetDrillSlot() != nil {
			t.Errorf("slot %v: pad drill %d, slot %v, want a round 25 mil hole", sides, pad.GetDrill(), pad.GetDrillSlot())
		}
	}
}
