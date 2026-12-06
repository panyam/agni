package kicad

import (
	"sort"
	"strings"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/netgraph"
)

// The design read keeps its wire->net map in one fidelity fragment, tagged with this format and note,
// and the geometry read takes it from there (agni issue 2136).
const (
	wireNetsFormat = "kicad-sch"
	wireNetsNote   = "wire_nets"
)

// wireNetsFragment encodes the solve's wire->net map, keyed "<sheet id>\x00<uuid>" as
// sheetScope.wireID writes it, as a geom.WireNets fragment. The wires go in key order, so two reads
// of one design give the same bytes. An empty map gives nil.
func wireNetsFragment(m map[string]netgraph.NetRef, src string) *ir.FidelityFragment {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	wn := &geom.WireNets{Wires: make([]*geom.WireNet, 0, len(keys))}
	for _, k := range keys {
		sheet, wire, ok := strings.Cut(k, "\x00")
		if !ok {
			sheet, wire = "", k
		}
		r := m[k]
		wn.Wires = append(wn.Wires, &geom.WireNet{Sheet: sheet, Wire: wire, Net: r.Name, NetId: r.ID})
	}
	raw, err := proto.Marshal(wn)
	if err != nil {
		return nil
	}
	return &ir.FidelityFragment{Prov: &ir.Provenance{SourceFile: src}, Format: wireNetsFormat, Note: wireNetsNote, Raw: raw}
}

// designWireNets decodes the map wireNetsFragment kept on d. It returns nil when d is nil, or keeps no
// map, or its map does not decode. The geometry read then solves the nets itself.
func designWireNets(d *ir.Design) map[string]netgraph.NetRef {
	for _, f := range d.GetFidelity() {
		if f.GetFormat() != wireNetsFormat || f.GetNote() != wireNetsNote {
			continue
		}
		var wn geom.WireNets
		if proto.Unmarshal(f.GetRaw(), &wn) != nil {
			return nil
		}
		m := make(map[string]netgraph.NetRef, len(wn.GetWires()))
		for _, w := range wn.GetWires() {
			k := w.GetWire()
			if w.GetSheet() != "" {
				k = w.GetSheet() + "\x00" + k
			}
			m[k] = netgraph.NetRef{Name: w.GetNet(), ID: w.GetNetId()}
		}
		return m
	}
	return nil
}

// DropWireNets removes the wire->net map the design read kept on d for the geometry read. Only the
// geometry read uses it, so a design that analyses read, or that goes out on the wire, leaves it
// out. formats.DeriveDesign calls it.
func DropWireNets(d *ir.Design) {
	kept := d.GetFidelity()[:0]
	for _, f := range d.GetFidelity() {
		if f.GetFormat() != wireNetsFormat || f.GetNote() != wireNetsNote {
			kept = append(kept, f)
		}
	}
	if len(kept) == 0 {
		kept = nil
	}
	if d != nil {
		d.Fidelity = kept
	}
}
