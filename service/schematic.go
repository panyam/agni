package service

import (
	"context"
	"fmt"

	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// sheetPinKind is the kind a schematic's sheet parts pin under in a part run, with a share of the
// budget of their own, apart from the board's (agni issue 2334).
const sheetPinKind = "sheets"

// schematic is a design's schematic as its parts, under one layout and symbol source: the sheets'
// kind service and the index part (agni issue 2334, architecture/reading-parts.md). A question about
// one sheet's drawing decodes that sheet's part alone, and a question across every sheet, such as
// where a subject is drawn, reads the index part.
type schematic struct {
	s       *DesignViewService
	snap    Snap
	variant string
	cat     *webapi.SheetPartCatalog
}

// schematicOf is snap's schematic under variant, or an error when the design draws no schematic.
func (s *DesignViewService) schematicOf(ctx context.Context, snap Snap, variant string) (*schematic, error) {
	cat, err := s.sheetPartCatalog(ctx, snap, variant)
	if err != nil {
		return nil, err
	}
	return &schematic{s: s, snap: snap, variant: variant, cat: cat}, nil
}

// sheet decodes the sheet sel picks, as render.PickSheet reads a selector, from its part. Inside a
// part run it stays pinned under the sheets' share until the run ends, and leaves with it.
func (c *schematic) sheet(ctx context.Context, sel string) (*webapi.SheetPart, *geom.PackedSheet, error) {
	if sel == "" {
		sel = "0"
	}
	sh, err := pickSheetPart(c.cat, sel)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %s", ErrNotFound, err)
	}
	packed, err := runPart(ctx, c.s, c.snap, sheetParts{}, c.variant, "sheetpart", sheetPinKind, "sheet "+sh.GetId()+"'s part", sh.GetPacked(), &geom.PackedSheet{})
	if err != nil {
		return nil, nil, err
	}
	return sh, packed, nil
}

// nameOnly reports a schematic whose wires carry net names and no ids, as nameOnlyCanvas reads the
// drawing: its index part's wire_ids and drawn nets say the same.
func (c *schematic) nameOnly(ctx context.Context) (bool, error) {
	l, err := c.s.sheetIndexOf(ctx, c.snap, c.variant, c.cat)
	if err != nil {
		return false, err
	}
	return !l.ix.wireIDs && len(l.drawnNets) > 0, nil
}

// packedSheetFromParts answers GetSheet in PACKED from the sheet's part, decoded for this request
// alone.
func (s *DesignViewService) packedSheetFromParts(ctx context.Context, snap Snap, variant, sel string) (*webapi.GetSheetResponse, error) {
	return withPartRun(ctx, func(ctx context.Context) (*webapi.GetSheetResponse, error) {
		sc, err := s.schematicOf(ctx, snap, variant)
		if err != nil {
			return nil, err
		}
		_, packed, err := sc.sheet(ctx, sel)
		if err != nil {
			return nil, err
		}
		return &webapi.GetSheetResponse{Content: &webapi.GetSheetResponse_Packed{Packed: packed}}, nil
	})
}

// packedHighlightFromParts answers HighlightSheet in PACKED from the sheet's part, as the drawing
// answers it: a name two nets share joins a spec for one of them by name on the wires no id keys.
func (s *DesignViewService) packedHighlightFromParts(ctx context.Context, snap Snap, variant, sel string, specs []*geom.HighlightSpec) (*webapi.HighlightSheetResponse, error) {
	return withPartRun(ctx, func(ctx context.Context) (*webapi.HighlightSheetResponse, error) {
		sc, err := s.schematicOf(ctx, snap, variant)
		if err != nil {
			return nil, err
		}
		_, packed, err := sc.sheet(ctx, sel)
		if err != nil {
			return nil, err
		}
		only, err := sc.nameOnly(ctx)
		if err != nil {
			return nil, err
		}
		if only {
			names := s.readNetNames(ctx, snap)
			specs = specsForSharedNames(names, idlessPackedNames(names, packed), specs)
		}
		return &webapi.HighlightSheetResponse{Content: &webapi.HighlightSheetResponse_Packed{Packed: render.HighlightPacked(packed, specs)}}, nil
	})
}

// idlessPackedNames are the names two nets share that a packed sheet's wires carry with no id.
func idlessPackedNames(names netNames, packed *geom.PackedSheet) map[string]bool {
	out := map[string]bool{}
	if len(names.shared) == 0 {
		return out
	}
	for _, k := range render.PackedKeys(packed) {
		if k.GetNetId() == "" && k.GetPlacement() == 0 && names.shared[k.GetNet()] {
			out[k.GetNet()] = true
		}
	}
	return out
}

// sheetIndexOf is snap's index part under variant, from cat, decoded once and kept by its hash.
func (s *DesignViewService) sheetIndexOf(ctx context.Context, snap Snap, variant string, cat *webapi.SheetPartCatalog) (*sheetLocate, error) {
	ref := cat.GetIndex()
	if ref == nil {
		return nil, fmt.Errorf("the sheet catalog names no index part")
	}
	build := func(ctx context.Context) (any, error) {
		var p geom.SheetIndex
		if err := s.readPart(ctx, snap, sheetParts{}, variant, ref, &p); err != nil {
			return nil, err
		}
		return newSheetLocate(&p), nil
	}
	c := cacheOf(LoaderOr(snap, s.loader))
	if c == nil {
		v, err := build(ctx)
		if err != nil {
			return nil, err
		}
		return v.(*sheetLocate), nil
	}
	v, err := c.getByContent(ctx, cacheKey("sheetindexpart", ref.GetHash()), build)
	if err != nil {
		return nil, err
	}
	return v.(*sheetLocate), nil
}
