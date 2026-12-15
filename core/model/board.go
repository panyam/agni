package model

import (
	"context"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// Board is how a rule or a relation reads a board: as handles fetched from parts, never as one parsed
// blob (agni issue 2302, docsite architecture/reading-parts.md). It is the aggregate over a board's
// part catalog. It holds the catalog and no geometry of its own, and every read goes through a kind
// service, so a host decides where each part comes from and what it keeps.
//
// Every read takes the caller's context and can fail, since a host may fetch a part from a store or
// refuse one its budget cannot hold. A failed read returns an error and never an empty answer, so a
// caller can tell "no copper" from "could not read it". A rule that cannot adapt to the error reports
// it through check.ReadsBoard.
//
// A model built without a board answers an empty Board: no nets, no zones, no features, no
// placements, and 0 units per millimetre. Its reads never fail.
type Board interface {
	// NetNames lists the nets with copper on the board, in the board's own order. The order is the
	// file's, and a rule that breaks ties by board order reads it here. A host that keeps the list in a
	// part fetches it, so the read can fail.
	NetNames(ctx context.Context) ([]string, error)
	// Nets returns every net's copper in the board's order, as BatchNets(NetNames) would, fetched
	// together. A host that keeps copper per layer reads each layer once.
	Nets(ctx context.Context) ([]BoardNet, error)
	// Net returns one net's copper. ok is false for a name NetNames does not list.
	Net(ctx context.Context, name string) (n BoardNet, ok bool, err error)
	// BatchNets returns the named nets' copper in the order named, fetched together. A name NetNames
	// does not list is left out.
	BatchNets(ctx context.Context, names []string) ([]BoardNet, error)
	// Zones returns the regions the designer drew to be filled, each with its net and layer (agni
	// 1410). A zone is intent, and a net's copper is in Net.
	Zones(ctx context.Context) ([]BoardZone, error)
	// Features returns the board's features as the measuring tool reads them: each track, arc, pad,
	// via and pour, and each part's courtyard (agni issue 2177), in the board's own units.
	Features(ctx context.Context) ([]*geom.BoardFeature, error)
	// Placements returns each placed part as the board file places it: its side, rotation and height,
	// and its pads in the footprint's own frame (agni issue 2173).
	Placements(ctx context.Context) ([]*geom.ComponentPlacement, error)
	// CopperLayers lists the layers that hold any net's tracks or pours, in the order the board first
	// reaches each. It reads the board's index and decodes no layer.
	CopperLayers(ctx context.Context) ([]string, error)
	// LayerTable returns the board's layer table, BoardGeometry.layers, in the file's order (agni
	// issue 2598). It lists a copper layer that holds no copper too, so a through-hole pad's "*.Cu"
	// reaches every layer of the stack. It reads the board's index and decodes no layer.
	LayerTable(ctx context.Context) ([]*geom.BoardLayer, error)
	// Layer returns one layer's copper, read from that layer alone, so a rule that sweeps the board a
	// layer at a time never holds two layers' copper of its own. ok is false for a layer
	// CopperLayers does not list.
	Layer(ctx context.Context, name string) (l Layer, ok bool, err error)
}

// Layer is one copper layer's tracks and pours, grouped by net (agni issue 2302). It is a projection
// of the layer's part under C8, and holds nothing a read of another layer would need.
type Layer struct {
	Name string
	// Nets are the nets with copper on the layer, in the order NetNames lists them. Each net carries
	// the name NetNames gives it, after the schematic's renames.
	Nets []LayerNet
}

// LayerNet is one net's copper on one layer. Rank and Seq place each piece in the board's own order
// across every layer, so a rule that reads one layer at a time can still break a tie the way a rule
// that reads the whole board breaks it.
type LayerNet struct {
	Net string
	// Rank is the net's place in NetNames, counting from 0.
	Rank int
	// Segments are the net's track pieces on the layer, in the board's order.
	Segments []LayerSeg
	// Shapes are the net's pours on the layer, in the board's order.
	Shapes []LayerShape
}

// LayerSeg is a track piece with Seq, its place among its net's pieces in BoardNet.Segments.
type LayerSeg struct {
	BoardSeg
	Seq uint32
}

// LayerShape is a pour with Seq, its place among its net's pours in BoardNet.Shapes.
type LayerShape struct {
	BoardShape
	Seq uint32
}

// Parts is a kind service: it reads one kind of part by its ref, for every design a host holds. The
// ref is the part's key in its board's catalog. Get returns one part, and BatchGet returns several in
// the order asked, fetched together, failing as a whole if any one fails.
//
// A part is immutable under its ref, so a kind service has no update. Writing parts and dropping them
// belong to the host's producers and its cache (agni issue 2302, step 2).
type Parts[T any] interface {
	Get(ctx context.Context, ref string) (T, error)
	BatchGet(ctx context.Context, refs []string) ([]T, error)
}
