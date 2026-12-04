package main

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// An EDIF drawing of two nets that share the name DUP keys each net's wire with that net's own id,
// as the netlist read gives it, and a highlight of one net lights its wire alone (agni issue 1208).
// The wire joining R1 to R2 sits at y=100, and the one joining R3 to R4 at y=300.
func TestASharedNetNameLightsOneNetOnAnEDIFDrawing(t *testing.T) {
	const file = "shared-net-name.eds"
	d, err := newLoader().ReadDesign(filepath.Join("..", "..", "readers", "edif", "testdata", file))
	if err != nil {
		t.Fatal(err)
	}
	idOf := map[string]string{} // the component a DUP net joins at its pin 1 -> the net's id
	for _, n := range d.GetNets() {
		for _, c := range n.GetConnections() {
			if n.GetName() == "DUP" && c.GetPinRef() == "1" {
				idOf[c.GetComponentRef()] = n.GetId()
			}
		}
	}
	if idOf["R2"] == "" || idOf["R4"] == "" || idOf["R2"] == idOf["R4"] {
		t.Fatalf("the netlist read gives DUP ids %v; want two distinct nets, one at R2 and one at R4", idOf)
	}

	svc := designFixtureSvc(t)
	snap := snapOf(t, svc.Snapshots(), uriStr("t", file))
	ctx := context.Background()
	sheet, err := svc.GetSheet(ctx, &webapi.GetSheetRequest{Snapshot: snap, Format: webapi.SheetFormat_SHEET_FORMAT_PACKED})
	if err != nil {
		t.Fatal(err)
	}
	keys := map[uint32]*geom.PrimitiveKey{}
	ids := map[string]bool{}
	for _, k := range render.PackedKeys(sheet.GetPacked()) {
		keys[k.GetPrimitive()] = k
		if k.GetNet() == "DUP" {
			ids[k.GetNetId()] = true
		}
	}
	if len(ids) != 2 || !ids[idOf["R2"]] || !ids[idOf["R4"]] {
		t.Errorf("the DUP wires are keyed %v; want the two ids the netlist read gives, %s and %s", ids, idOf["R2"], idOf["R4"])
	}

	lit, err := svc.HighlightSheet(ctx, &webapi.HighlightSheetRequest{
		Snapshot: snap, Format: webapi.SheetFormat_SHEET_FORMAT_PACKED,
		Specs: []*geom.HighlightSpec{{NetIds: []string{idOf["R2"]}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, grp := range lit.GetPacked().GetGroups() {
		for _, p := range grp.GetPrimitives() {
			got[keys[p].GetNetId()]++
		}
	}
	if got[idOf["R2"]] == 0 || got[idOf["R4"]] != 0 {
		t.Errorf("highlighting the DUP net at R2 lit %v; want its own wire alone", got)
	}
}
