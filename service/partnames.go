package service

import (
	"crypto/rand"
	"slices"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A partItem is one part a catalog lists, with what it is within its producer's parts, such as
// "F.Cu/geometry" or a sheet's id (agni issue 2265).
type partItem struct {
	item string
	ref  *webapi.PartRef
}

// boardItems lists a board catalog's parts: each layer's geometry, keys, features and copper, then
// the stack, its keys, the outline, the footprints, the net index, the drills and the placements.
func boardItems(cat *webapi.BoardPartCatalog) []partItem {
	var out []partItem
	add := func(item string, r *webapi.PartRef) {
		if r != nil {
			out = append(out, partItem{item, r})
		}
	}
	for _, lp := range cat.GetLayers() {
		add(lp.GetLayer()+"/geometry", lp.GetGeometry())
		add(lp.GetLayer()+"/keys", lp.GetKeys())
		add(lp.GetLayer()+"/features", lp.GetFeatures())
		add(lp.GetLayer()+"/copper", lp.GetCopper())
	}
	add("stack", cat.GetStack())
	add("stack-keys", cat.GetStackKeys())
	add("outline", cat.GetOutline())
	add("footprints", cat.GetFootprints())
	add("net-index", cat.GetNetIndex())
	add("drills", cat.GetDrills())
	add("placements", cat.GetPlacements())
	return out
}

// sheetItems lists a sheet catalog's parts, each sheet's drawing by the sheet's id, and the index
// part as "#index".
func sheetItems(cat *webapi.SheetPartCatalog) []partItem {
	var out []partItem
	for _, sh := range cat.GetSheets() {
		if sh.GetPacked() != nil {
			out = append(out, partItem{sh.GetId(), sh.GetPacked()})
		}
	}
	// A sheet id starts with "/" in KiCad and names a page elsewhere, so "#index" names no sheet.
	if cat.GetIndex() != nil {
		out = append(out, partItem{"#index", cat.GetIndex()})
	}
	return out
}

// itemsOf lists cat's parts for the producer that made it.
func itemsOf(cat proto.Message) []partItem {
	switch c := cat.(type) {
	case *webapi.BoardPartCatalog:
		return boardItems(c)
	case *webapi.SheetPartCatalog:
		return sheetItems(c)
	}
	return nil
}

// nameParts records in m the names of the parts a build of producer's variant made (agni issue
// 2265). An item the manifest already names keeps its name and create time, and its update time
// moves only when its bytes did. A new item gets a name minted now. An item this build no longer
// makes loses its name. Names under other producers and variants are left alone.
func nameParts(m *webapi.PartsManifest, producer, variant string, items []partItem, now *timestamppb.Timestamp) {
	old := map[string]*webapi.PartName{}
	var others []*webapi.PartName
	taken := map[string]bool{}
	for _, n := range m.GetParts() {
		taken[n.GetPart()] = true
		if n.GetProducer() == producer && n.GetVariant() == variant {
			old[n.GetItem()] = n
		} else {
			others = append(others, n)
		}
	}
	mine := make([]*webapi.PartName, 0, len(items))
	for _, it := range items {
		if n, ok := old[it.item]; ok {
			if n.GetRef().GetHash() != it.ref.GetHash() {
				n.UpdateTime = now
			}
			n.Ref = it.ref
			mine = append(mine, n)
			continue
		}
		id := mintPartID(taken)
		taken[id] = true
		mine = append(mine, &webapi.PartName{Part: id, Producer: producer, Variant: variant, Item: it.item, CreateTime: now, UpdateTime: now, Ref: it.ref})
	}
	m.Parts = append(others, mine...)
	sortPartNames(m.Parts)
}

// dropPartNames removes the names of parts whose producer and variant keep says the design no
// longer has.
func dropPartNames(m *webapi.PartsManifest, keep map[[2]string]bool) {
	m.Parts = slices.DeleteFunc(m.Parts, func(n *webapi.PartName) bool { return !keep[[2]string{n.GetProducer(), n.GetVariant()}] })
}

func sortPartNames(ns []*webapi.PartName) {
	slices.SortStableFunc(ns, func(a, b *webapi.PartName) int {
		if c := strings.Compare(a.GetProducer(), b.GetProducer()); c != 0 {
			return c
		}
		if c := strings.Compare(a.GetVariant(), b.GetVariant()); c != 0 {
			return c
		}
		return strings.Compare(a.GetItem(), b.GetItem())
	})
}

// mintPartID is a new part's id within its design: 12 lowercase letters and digits, from the
// lowercase base32 alphabet, so it reads in a URL and a file name, and not one taken holds.
func mintPartID(taken map[string]bool) string {
	for {
		id := strings.ToLower(rand.Text()[:12])
		if !taken[id] {
			return id
		}
	}
}
