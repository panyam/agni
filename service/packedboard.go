package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"google.golang.org/protobuf/proto"
)

// packedBoardVersion names the layout of a kept packed board. Change it when PackBoard or
// BoardLayers writes something new, so a store written by an older build reads as a miss. Version 4
// added each row's thickness and the board's stack (agni 1603). Version 5 added the stack's drill
// spans, outline and colours (agni 1593).
// Version 6 added each body's class and colour, and the board look (agni 1653). Version 7 kept a
// board's layers one at a time, with their runs (agni 2010). Version 8 marked the rows a viewer
// opens hidden, and kept every layer's chunk in one entry (agni issue 2016).
const packedBoardVersion = "8"

var packedBoardCodec = &protoCodec{empty: func() proto.Message { return &webapi.GetSheetResponse{} }}

// packedBoard answers GetSheet for the board in the packed format, through the design cache (agni
// issue 1522). Packing restores the board, copies it, restores the netlist's design for net ids and
// packs every primitive, about 240 ms on Jetson in wasm. The answer is kept as a layer of its own,
// persisted like the board, so a reload restores the packed answer instead.
//
// The layer is built inside the cache, so it records the board and netlist files it read through
// their own layers. A change to either makes it stale. Its key also names the render style and
// packedBoardVersion.
//
// The kept answer is shared by every request that hits it, so a caller must not change it.
func (s *DesignViewService) packedBoard(ctx context.Context, snap Snap) (*webapi.GetSheetResponse, error) {
	return s.keptBoardAnswer(ctx, snap, "packedboard", "", func(ctx context.Context) (any, error) {
		b, err := s.boardFor(ctx, snap)
		if err != nil {
			return nil, err
		}
		style := render.WithStyle(s.styleOrDefault())
		return &webapi.GetSheetResponse{
			Content:     &webapi.GetSheetResponse_Packed{Packed: render.PackBoard(b, style, s.boardNetIDs(ctx, snap))},
			BoardLayers: render.BoardLayers(b, style),
			BoardStack:  render.BoardStack(b, style, s.boardPartClasses(ctx, snap)),
		}, nil
	})
}

// packedBoardRows answers GetSheet's layers_only for the board: its layer rows and stack with no
// geometry (agni issue 2010), kept like the packed board.
func (s *DesignViewService) packedBoardRows(ctx context.Context, snap Snap) (*webapi.GetSheetResponse, error) {
	return s.keptBoardAnswer(ctx, snap, "packedboardrows", "", func(ctx context.Context) (any, error) {
		b, err := s.boardFor(ctx, snap)
		if err != nil {
			return nil, err
		}
		style := render.WithStyle(s.styleOrDefault())
		return &webapi.GetSheetResponse{
			BoardLayers: render.BoardLayers(b, style),
			BoardStack:  render.BoardStack(b, style, s.boardPartClasses(ctx, snap)),
		}, nil
	})
}

// packedBoardFirst answers GetSheet's first_layers for the board: its rows, its stack and the chunks
// the viewer shows first, in one answer (agni issue 2016). It saves the viewer a round trip between
// asking for the rows and asking for the chunks they show. render.FirstChunks picks the chunks.
func (s *DesignViewService) packedBoardFirst(ctx context.Context, snap Snap, first *webapi.FirstLayers) (*webapi.GetSheetResponse, error) {
	rows, err := s.packedBoardRows(ctx, snap)
	if err != nil {
		return nil, err
	}
	chunks, err := s.packedBoardLayers(ctx, snap, render.FirstChunks(rows.GetBoardLayers(), first.GetChosen(), first.GetHidden()))
	if err != nil {
		return nil, err
	}
	return &webapi.GetSheetResponse{BoardLayers: rows.GetBoardLayers(), BoardStack: rows.GetBoardStack(), LayerSheets: chunks}, nil
}

// packedBoardLayers answers GetSheet for the board's named layers, one chunk each (agni issue 2010).
// The first request packs every layer of the board in one pass and keeps the chunks as one entry, so
// a later request for any mix of layers packs nothing. One entry matters because the design cache
// keeps a count of entries, and an entry per layer pushed a design's drawing and model out of it on a
// board with dozens of layers (agni issue 2016). A layer with nothing to draw is left out.
func (s *DesignViewService) packedBoardLayers(ctx context.Context, snap Snap, layers []string) ([]*geom.PackedSheet, error) {
	all, err := s.keptBoardAnswer(ctx, snap, "packedlayers", "", func(ctx context.Context) (any, error) {
		b, err := s.boardFor(ctx, snap)
		if err != nil {
			return nil, err
		}
		style := render.WithStyle(s.styleOrDefault())
		every := render.FirstChunks(render.BoardLayers(b, style), true, nil)
		return &webapi.GetSheetResponse{LayerSheets: render.PackBoardLayers(b, every, style, s.boardNetIDs(ctx, snap))}, nil
	})
	if err != nil {
		return nil, err
	}
	byLayer := map[string]*geom.PackedSheet{}
	for _, c := range all.GetLayerSheets() {
		byLayer[c.GetLayer()] = c
	}
	var out []*geom.PackedSheet
	seen := map[string]bool{}
	for _, layer := range layers {
		if c := byLayer[layer]; c != nil && !seen[layer] {
			out = append(out, c)
		}
		seen[layer] = true
	}
	return out, nil
}

// keptBoardAnswer builds a board answer through the design cache, persisted like the packed board,
// under kind and a key naming the board and netlist files, the style, packedBoardVersion and what.
// The kept answer is shared, so a caller must not change it.
func (s *DesignViewService) keptBoardAnswer(ctx context.Context, snap Snap, kind, what string, build func(context.Context) (any, error)) (*webapi.GetSheetResponse, error) {
	l, ok := LoaderOr(snap, s.loader).(*CachingLoader)
	var key string
	if ok {
		ok, key = l.key(kind, cacheKey(snap.BoardRead().String(), snap.Netlist.String(), styleKey(s.styleOrDefault()), packedBoardVersion, what), snap.Overlay.ReadOptions())
	}
	var v any
	var err error
	if ok {
		v, err = l.cache.getPersisted(ctx, key, packedBoardCodec, build)
	} else {
		v, err = build(ctx)
	}
	if err != nil {
		return nil, err
	}
	resp, _ := v.(*webapi.GetSheetResponse)
	if resp == nil {
		return nil, fmt.Errorf("%w: no board geometry for this file", ErrNotFound)
	}
	return resp, nil
}

// styleKey names a render style for a cache key. A style is a comparable value, so its printed form
// names it.
func styleKey(st render.Style) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%#v", st)))
	return hex.EncodeToString(sum[:8])
}
