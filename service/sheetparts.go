package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/goapplib/storage/mounts"
)

// packedSheetVersion changes whenever PackSheet, withWireNetIDs or the index part writes something
// new for the same drawing, so a kept sheet catalog and its parts are made again. sheet-2 added the
// index part (agni issue 2334).
const packedSheetVersion = "sheet-2"

// sheetParts is the schematic's producer (agni issue 2240): one part per sheet, holding the
// PackedSheet GetSheet answers in PACKED, and the index part that says where each subject is drawn
// (agni issue 2334). Its variant is the layout and symbol source, since each
// draws the sheets differently. It packs and hands on one sheet at a time, so it never holds more
// than one packed sheet.
type sheetParts struct{}

// sheetVariant names a layout and symbol source as a sheetParts variant.
func sheetVariant(layout string, faithful bool) string {
	sym := "glyph"
	if faithful {
		sym = "faithful"
	}
	return layout + "|" + sym
}

// parseSheetVariant is sheetVariant's inverse.
func parseSheetVariant(v string) (layout string, faithful bool) {
	layout, sym, _ := strings.Cut(v, "|")
	return layout, sym == "faithful"
}

// defaultSheetVariant is the variant a viewer opens snap's sheets in: the file's own layout, drawn
// with agni's symbols, as GetSheet draws them when a request names neither.
func defaultSheetVariant(snap Snap) string {
	return sheetVariant(layoutForFile(snap.Geometry.Path, ""), false)
}

func (sheetParts) name() string { return "sheets" }

func (sheetParts) version() string { return packedSheetVersion }

func (sheetParts) tiers(snap Snap) []mounts.URI { return []mounts.URI{snap.Geometry, snap.Netlist} }

func (sheetParts) prepare(snap Snap) []string {
	if snap.BoardOnly() {
		return nil
	}
	return []string{defaultSheetVariant(snap)}
}

func (sheetParts) key(s *DesignViewService, snap Snap, variant string) string {
	return cacheKey(snap.Geometry.String(), snap.Netlist.String(), variant, styleKey(s.styleOrDefault()), packedSheetVersion)
}

func (sheetParts) newCatalog() proto.Message { return &webapi.SheetPartCatalog{} }

func (sheetParts) produce(ctx context.Context, s *DesignViewService, snap Snap, variant string, emit func(designPart) error) (proto.Message, error) {
	if snap.BoardOnly() {
		return nil, nil
	}
	layout, faithful := parseSheetVariant(variant)
	g, err := readOnlyGeometry(ctx, LoaderOr(snap, s.loader), snap.Geometry, layout, faithful, snap.Overlay.ReadOptions()...)
	if err != nil {
		return nil, ClassifyLoadErr(err)
	}
	symbols := webapi.SymbolSource_SYMBOL_SOURCE_UNSPECIFIED
	if faithful {
		symbols = webapi.SymbolSource_SYMBOL_SOURCE_FAITHFUL
	}
	cat := &webapi.SheetPartCatalog{Layout: layout, Symbols: symbols, DesignName: g.GetDesignRef(), Undrawn: g.GetUndrawn(), BackAnnotated: g.GetBackAnnotated()}
	add := partEmitter(emit)
	style := render.WithStyle(s.styleOrDefault())
	for _, sh := range g.GetSheets() {
		packed := render.PackSheet(g, s.withWireNetIDs(ctx, snap, g, sh), style)
		ref, err := add(packed)
		if err != nil {
			return nil, err
		}
		cat.Sheets = append(cat.Sheets, &webapi.SheetPart{Id: sh.GetId(), Name: sh.GetName(), ParentId: sh.GetParentId(), Packed: ref, Stats: render.PayloadStatsOf(packed)})
	}
	if cat.Index, err = add(sheetIndexPart(g, s.readNetNames(ctx, snap))); err != nil {
		return nil, err
	}
	return cat, nil
}

func (sheetParts) refs(cat proto.Message) []*webapi.PartRef {
	var out []*webapi.PartRef
	c := cat.(*webapi.SheetPartCatalog)
	for _, sh := range c.GetSheets() {
		if sh.GetPacked() != nil {
			out = append(out, sh.GetPacked())
		}
	}
	if c.GetIndex() != nil {
		out = append(out, c.GetIndex())
	}
	return out
}

// sources drops the drawing once its sheets are parts. Only SVG, highlights and analysis read it
// after that, and they restore it from the persistent tier or read it again.
func (sheetParts) sources(snap Snap, _ string) (string, []string) {
	return snap.Geometry.String(), []string{"geometry"}
}

// sheetPartCatalog is the schematic's catalog of sheet parts under variant, built and kept by
// partCatalog.
func (s *DesignViewService) sheetPartCatalog(ctx context.Context, snap Snap, variant string) (*webapi.SheetPartCatalog, error) {
	cat, err := s.partCatalog(ctx, snap, sheetParts{}, variant)
	if err != nil {
		if errors.Is(err, errNoCatalog) {
			return nil, fmt.Errorf("%w: this design draws no schematic sheet", ErrNotFound)
		}
		return nil, err
	}
	return cat.(*webapi.SheetPartCatalog), nil
}

// sheetPartsAnswer is GetParts for the schematic's sheets under kind's layout and symbols, with
// every part in the store.
func (s *DesignViewService) sheetPartsAnswer(ctx context.Context, snap Snap, kind *webapi.SheetPartsKind) (*webapi.GetPartsResponse, error) {
	variant := sheetVariant(layoutForFile(snap.Geometry.Path, kind.GetLayout()), kind.GetSymbols() == webapi.SymbolSource_SYMBOL_SOURCE_FAITHFUL)
	cat, err := s.sheetPartCatalog(ctx, snap, variant)
	if err != nil {
		return nil, err
	}
	if err := s.ensureParts(ctx, snap, sheetParts{}, variant, cat); err != nil {
		return nil, err
	}
	tokens, err := s.partTokens(sheetParts{}.refs(cat))
	if err != nil {
		return nil, err
	}
	return &webapi.GetPartsResponse{Catalog: &webapi.GetPartsResponse_Sheets{Sheets: cat}, Tokens: tokens}, nil
}

// pickSheetPart finds sel in cat as render.PickSheet finds it in a drawing: by id or name, then by
// index.
func pickSheetPart(cat *webapi.SheetPartCatalog, sel string) (*webapi.SheetPart, error) {
	for _, sh := range cat.GetSheets() {
		if sh.GetId() == sel || sh.GetName() == sel {
			return sh, nil
		}
	}
	if i, err := strconv.Atoi(sel); err == nil {
		if i < 0 || i >= len(cat.GetSheets()) {
			return nil, fmt.Errorf("sheet index %d out of range (0..%d)", i, len(cat.GetSheets())-1)
		}
		return cat.GetSheets()[i], nil
	}
	return nil, fmt.Errorf("no sheet with id/name %q", sel)
}

// packedSheetFromParts is GetSheet's PACKED answer read from the sheet's part.
func (s *DesignViewService) packedSheetFromParts(ctx context.Context, snap Snap, variant, sel string) (*webapi.GetSheetResponse, error) {
	cat, err := s.sheetPartCatalog(ctx, snap, variant)
	if err != nil {
		return nil, err
	}
	if sel == "" {
		sel = "0"
	}
	sh, err := pickSheetPart(cat, sel)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, err)
	}
	packed := &geom.PackedSheet{}
	if err := s.readPart(ctx, snap, sheetParts{}, variant, sh.GetPacked(), packed); err != nil {
		return nil, err
	}
	return &webapi.GetSheetResponse{Content: &webapi.GetSheetResponse_Packed{Packed: packed}}, nil
}

// drawingSummary is what GetSummary reads off a drawing.
type drawingSummary struct {
	sheets        []*webapi.SheetRef
	designRef     string
	undrawn       []*geom.UndrawnPlacement
	backAnnotated []*geom.BackAnnotatedPlacement
}

// drawingSummary reads GetSummary's part of snap's drawing in layout: from the sheet parts when the
// service serves from parts, and from the drawing the cache keeps otherwise.
func (s *DesignViewService) drawingSummary(ctx context.Context, snap Snap, layout string, opts []ReadOption) (*drawingSummary, error) {
	if s.fromParts {
		cat, err := s.sheetPartCatalog(ctx, snap, sheetVariant(layout, false))
		if err != nil {
			return nil, err
		}
		out := &drawingSummary{designRef: cat.GetDesignName(), undrawn: cat.GetUndrawn(), backAnnotated: cat.GetBackAnnotated()}
		for _, sh := range cat.GetSheets() {
			out.sheets = append(out.sheets, &webapi.SheetRef{Id: sh.GetId(), Name: sh.GetName(), ParentId: sh.GetParentId()})
		}
		return out, nil
	}
	g, err := readOnlyGeometry(ctx, LoaderOr(snap, s.loader), snap.Geometry, layout, false, opts...)
	if err != nil {
		return nil, ClassifyLoadErr(err)
	}
	out := &drawingSummary{designRef: g.GetDesignRef(), undrawn: g.GetUndrawn(), backAnnotated: g.GetBackAnnotated()}
	for _, sh := range g.GetSheets() {
		out.sheets = append(out.sheets, &webapi.SheetRef{Id: sh.GetId(), Name: sh.GetName(), ParentId: sh.GetParentId()})
	}
	return out, nil
}
