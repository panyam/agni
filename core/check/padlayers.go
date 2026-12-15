package check

import (
	"context"
	"slices"
	"strings"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// PadLayers is one placed pad and the copper layers it touches (agni issue 2598). Ref is the part's
// reference designator and Pad the pad's number, which is the pin's designator. Layers run top to
// bottom in the board's layer table, in the names board.layer uses.
type PadLayers struct {
	Ref    string
	Pad    string
	Layers []string
}

// BoardPadLayers lists every placed pad with the copper layers it touches, in placement order and
// then pad order. A pad names its layers as the file prints them, so a wildcard such as "*.Cu" or
// KiCad's "F&B.Cu" is expanded here to the board's copper layers. A pad with a drill passes through
// every copper layer, since a reader such as IPC-2581's names only the placed side for a plated
// pin. A pad that touches no copper is left out.
//
// The board's copper layers are the layer table's names that end in ".Cu", the names every board
// reader gives its copper (F.Cu, In1.Cu and so on, B.Cu). A board whose table names none falls back
// to CopperLayers, the layers its tracks and pours reach. It reads the placements and the index, so
// a model built from a board's parts answers it without the parsed board.
func BoardPadLayers(ctx context.Context, b Board) ([]PadLayers, error) {
	placed, err := b.Placements(ctx)
	if err != nil {
		return nil, err
	}
	table, err := b.LayerTable(ctx)
	if err != nil {
		return nil, err
	}
	copper := CopperOf(table)
	if len(copper) == 0 {
		if copper, err = b.CopperLayers(ctx); err != nil {
			return nil, err
		}
	}
	var out []PadLayers
	for _, pl := range placed {
		for _, pad := range pl.GetPads() {
			if ls := PadCopperLayers(pad, copper); len(ls) > 0 {
				out = append(out, PadLayers{Ref: pl.GetRefDes(), Pad: pad.GetNumber(), Layers: ls})
			}
		}
	}
	return out, nil
}

// CopperOf lists a layer table's copper layers in the table's order: the names that end in ".Cu".
func CopperOf(table []*geom.BoardLayer) []string {
	var out []string
	for _, l := range table {
		if n := l.GetName(); strings.HasSuffix(n, ".Cu") && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// PadCopperLayers is the copper layers pad touches, in copper's order, with a layer the pad names
// and copper lacks after them. copper is the board's copper layers, top to bottom. "*.Cu" and a
// drill reach every one of them, and "F&B.Cu" reaches F.Cu and B.Cu. A mask or paste layer is not
// copper and is left out.
func PadCopperLayers(pad *geom.Pad, copper []string) []string {
	on := map[string]bool{}
	if pad.GetDrill() > 0 {
		for _, c := range copper {
			on[c] = true
		}
	}
	for _, l := range pad.GetLayers() {
		switch {
		case l == "*.Cu":
			for _, c := range copper {
				on[c] = true
			}
		case l == "F&B.Cu":
			on["F.Cu"], on["B.Cu"] = true, true
		case strings.HasSuffix(l, ".Cu"):
			on[l] = true
		}
	}
	var out []string
	for _, c := range copper {
		if on[c] {
			out = append(out, c)
			delete(on, c)
		}
	}
	rest := make([]string, 0, len(on))
	for l := range on {
		rest = append(rest, l)
	}
	slices.Sort(rest)
	return append(out, rest...)
}
