package ipc2581

import (
	"math"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
)

// IPC-2581 writes a slot as a SlotCavity: an Oval at a Location, turned by its Xform to its angle on
// the board (agni 2084). KiCad's export of board_arc_slot.kicad_pcb holds two. A pad on a slot takes
// the slot's width as its drill and its length in DrillSlot, with the angle in the pad's frame, so
// geomath.SlotAngle gives back the board angle. The KiCad reader reads the same board to the same
// slots (TestBoardGeometryArcTrackAndSlot).
func TestASlotCavityIsItsPadsSlot(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		g := readBoardGeom(t, "board_geom_slot.xml")
		want := map[string]struct {
			length int64
			deg    float64
		}{"J1": {1_200_000, 90}, "J2": {1_650_000, 30}}
		checked := 0
		for _, pl := range g.GetPlacements() {
			w, ok := want[pl.GetRefDes()]
			if !ok || len(pl.GetPads()) != 1 {
				t.Fatalf("%s: %d pads", pl.GetRefDes(), len(pl.GetPads()))
			}
			pad := pl.GetPads()[0]
			if pad.GetDrill() != 600_000 || pad.GetDrillSlot().GetLength() != w.length {
				t.Errorf("%s.%s: drill %d, slot %v, want 0.6mm wide and %d nm long", pl.GetRefDes(), pad.GetNumber(), pad.GetDrill(), pad.GetDrillSlot(), w.length)
			}
			if got := geomath.SlotAngle(pl, pad); pad.GetDrillSlot() == nil || math.Abs(got-w.deg) > 1e-9 {
				t.Errorf("%s.%s: slot runs at %g degrees on the board, want %g", pl.GetRefDes(), pad.GetNumber(), got, w.deg)
			}
			checked++
		}
		if checked != 2 {
			t.Fatalf("checked %d pads, want J1 and J2", checked)
		}
	})
}

// slotVia is a via drilled as a slot, with its Oval in the dictionary and taller than it is wide,
// and a part on the bottom with a slotted pin. The via's slot turns in the board's frame. The
// bottom pin's slot runs on the board where the SlotCavity says, through the placement's mirror.
const slotVia = `<?xml version="1.0" encoding="UTF-8"?>
<IPC-2581 revision="C" xmlns="http://webstds.ipc.org/2581">
  <Content>
    <DictionaryStandard units="MILLIMETER">
      <EntryStandard id="CIRCLE_1"><Circle diameter="2.0"/></EntryStandard>
      <EntryStandard id="SLOT_1"><Oval width="0.5" height="1.5"/></EntryStandard>
    </DictionaryStandard>
  </Content>
  <Ecad name="ecad">
    <CadData>
      <Layer name="TOP" layerFunction="CONDUCTOR" side="TOP" polarity="POSITIVE"/>
      <Layer name="BOTTOM" layerFunction="CONDUCTOR" side="BOTTOM" polarity="POSITIVE"/>
      <Layer name="DRILL" layerFunction="DRILL" side="ALL" polarity="POSITIVE"/>
      <Step name="pcb">
        <Package name="P1" type="OTHER">
          <Pin number="1" type="THRU"><Location x="1.0" y="0.0"/><StandardPrimitiveRef id="CIRCLE_1"/></Pin>
        </Package>
        <Component refDes="J1" packageRef="P1" layerRef="BOTTOM" part="HDR" mountType="THMT">
          <Xform rotation="20.0"/>
          <Location x="5.0" y="5.0"/>
        </Component>
        <LayerFeature layerRef="TOP">
          <Set net="N1">
            <Pad><Location x="8.0" y="4.0"/><StandardPrimitiveRef id="CIRCLE_1"/></Pad>
          </Set>
        </LayerFeature>
        <LayerFeature layerRef="DRILL">
          <Set net="N1">
            <SlotCavity name="S1" platingStatus="VIA" plusTol="0.0" minusTol="0.0">
              <Location x="8.0" y="4.0"/>
              <Xform rotation="10.0"/>
              <StandardPrimitiveRef id="SLOT_1"/>
            </SlotCavity>
          </Set>
          <Set>
            <SlotCavity name="S2" platingStatus="PLATED" plusTol="0.0" minusTol="0.0">
              <Location x="4.060307" y="5.342020"/>
              <Xform rotation="45.0"/>
              <Oval width="1.2" height="0.6"/>
            </SlotCavity>
          </Set>
        </LayerFeature>
      </Step>
    </CadData>
  </Ecad>
</IPC-2581>
`

func TestASlotCavityIsAViasSlot(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		g, err := ReadBoardGeometry(strings.NewReader(slotVia), "slot_via.xml")
		if err != nil {
			t.Fatal(err)
		}
		var via *geom.Via
		for _, nc := range g.GetNets() {
			for _, v := range nc.GetVias() {
				via = v
			}
		}
		// The Oval stands 1.5mm tall, so its axis is 90 degrees past the Xform's 10.
		if via.GetDrill() != 500_000 || via.GetDrillSlot().GetLength() != 1_500_000 || math.Abs(via.GetDrillSlot().GetRotationDeg()-100) > 1e-9 {
			t.Errorf("via drill %d, slot %v, want 0.5mm wide, 1.5mm long, at 100 degrees", via.GetDrill(), via.GetDrillSlot())
		}
		// J1 sits on the bottom at (5, 5) turned 20 degrees, so its pin 1 at (1, 0) mirrors and turns
		// to about (4.0603, 5.3420) on the board.
		if len(g.GetPlacements()) != 1 || len(g.GetPlacements()[0].GetPads()) != 1 {
			t.Fatalf("placements %v", g.GetPlacements())
		}
		pl := g.GetPlacements()[0]
		pad := pl.GetPads()[0]
		if pad.GetDrill() != 600_000 || pad.GetDrillSlot().GetLength() != 1_200_000 {
			t.Errorf("J1.1 drill %d, slot %v, want 0.6mm wide and 1.2mm long", pad.GetDrill(), pad.GetDrillSlot())
		}
		if got := geomath.SlotAngle(pl, pad); pad.GetDrillSlot() == nil || math.Abs(got-45) > 1e-9 {
			t.Errorf("J1.1's slot runs at %g degrees on the board, want 45", got)
		}
	})
}
