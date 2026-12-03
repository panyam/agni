package altium

import (
	"strconv"

	"github.com/panyam/agni/internal/boardlayer"
)

// The layer ids of Altium's documentation layers.
const (
	layerDrillGuide   = 55
	layerMech1        = 57
	layerMech16       = 72
	layerDrillDrawing = 73
)

// docLayers names each documentation layer by its V6 layer id, through boardlayer.DocName (agni
// issue 2079). Board6 names each layer in LAYER<n>NAME. A mechanical layer's id says only that it is
// mechanical, so its kind and side come from its name, as "Assembly Text Top" is a front assembly
// drawing. A mechanical layer Board6 does not mark MECHENABLED is left out, as Altium does not show
// it. The drill guide and the drill drawing are drill drawings.
func docLayers(board props) map[byte]string {
	name := func(id int, fallback string) string {
		if n := board["LAYER"+strconv.Itoa(id)+"NAME"]; n != "" {
			return n
		}
		return fallback
	}
	out := map[byte]string{}
	for id := layerMech1; id <= layerMech16; id++ {
		if board["LAYER"+strconv.Itoa(id)+"MECHENABLED"] != "TRUE" {
			continue
		}
		n := name(id, "Mechanical "+strconv.Itoa(id-layerMech1+1))
		out[byte(id)] = boardlayer.DocName(boardlayer.DocKindOf(n), boardlayer.DocSide(n), n) // #nosec G115 -- a mechanical layer id is at most 72
	}
	out[layerDrillGuide] = boardlayer.DocName(boardlayer.KindDrillDrawing, "", name(layerDrillGuide, "Drill Guide"))
	out[layerDrillDrawing] = boardlayer.DocName(boardlayer.KindDrillDrawing, "", name(layerDrillDrawing, "Drill Drawing"))
	return out
}
