package render

import (
	"encoding/binary"

	"google.golang.org/protobuf/proto"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// A board's packed layers split into two parts (agni issue 2048). The geometry, the vertices,
// primitive records and labels, comes from the board file alone. The keys say which part, net, net id
// and pin each primitive draws, and two of those come from the schematic: a net the board names
// differently takes the schematic's name (RenameBoardNets), and a net's schematic id comes from the
// netlist (WithNetIDs). Packing walks the board in the file's own order, so neither changes a
// primitive or its place. So a board packed once, as read, gives the geometry for every netlist it
// is joined with, and JoinBoardKeys rewrites its keys for each one without packing again.

// RenameBoardNets returns a copy of b whose nets, pads and zones take the names renames maps them to.
// A net renames lists is left as it is. b itself is not changed.
func RenameBoardNets(b *geom.BoardGeometry, renames map[string]string) *geom.BoardGeometry {
	if len(renames) == 0 || b == nil {
		return b
	}
	out := proto.Clone(b).(*geom.BoardGeometry)
	name := func(n string) string {
		if to, ok := renames[n]; ok {
			return to
		}
		return n
	}
	for _, pl := range out.GetPlacements() {
		for _, pad := range pl.GetPads() {
			pad.Net = name(pad.GetNet())
		}
	}
	for _, nc := range out.GetNets() {
		nc.Net = name(nc.GetNet())
	}
	for _, z := range out.GetZones() {
		z.Net = name(z.GetNet())
	}
	return out
}

// KeyJoin rewrites a board's raw keys, the keys of a board packed as read, into the keys of the same
// board joined with a schematic.
type KeyJoin struct {
	rename func(string) string
	netID  func(string) string
}

// NewKeyJoin prepares the join of board b, as read, with a schematic: renames maps a board net's name
// to the schematic's, and opts may carry WithNetIDs. With no renames and no net ids it leaves keys as
// they are.
func NewKeyJoin(b *geom.BoardGeometry, renames map[string]string, opts ...Option) *KeyJoin {
	return &KeyJoin{
		rename: func(n string) string {
			if to, ok := renames[n]; ok {
				return to
			}
			return n
		},
		netID: boardNetIDs(RenameBoardNets(b, renames), resolveStyle(opts)),
	}
}

// Keys returns raw rewritten: each key's net renamed, and its net id the joined net's. The records
// keep their order, and the string table is built again in that order, so the result is the bytes
// packing the joined board would write.
func (j *KeyJoin) Keys(raw *geom.PackedKeys) *geom.PackedKeys {
	keys := unpackKeys(raw)
	for _, k := range keys {
		if k.GetNet() != "" {
			k.Net = j.rename(k.GetNet())
			k.NetId = j.netID(k.GetNet())
		}
	}
	return packKeys(keys)
}

// unpackKeys reads PackedKeys columns back into keys, in record order.
func unpackKeys(kc *geom.PackedKeys) []*geom.PrimitiveKey {
	rec := kc.GetRecords()
	str := kc.GetStrings()
	at := func(i uint32) string {
		if int(i) < len(str) {
			return str[i]
		}
		return ""
	}
	const size = keyRecordWords * 4
	out := make([]*geom.PrimitiveKey, 0, len(rec)/size)
	for i := 0; i+size <= len(rec); i += size {
		w := func(n int) uint32 { return binary.LittleEndian.Uint32(rec[i+n*4:]) }
		out = append(out, &geom.PrimitiveKey{
			Primitive: w(0), RefDes: at(w(1)), Net: at(w(2)), NetId: at(w(3)), Pin: at(w(4)), BusId: at(w(5)), Placement: w(6),
		})
	}
	return out
}
