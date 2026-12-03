package altium

import (
	"strconv"
	"strings"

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

// mechClassV7 is the high word of a mechanical layer's V7 layer id. Mechanical n is
// mechClassV7<<16 | n, so Mechanical 31 is 0x0102001F.
const mechClassV7 = 0x0102

// extendedMech reports whether a V7 layer id names a mechanical layer past 16, which a V6 layer byte
// cannot name.
func extendedMech(id uint32) bool {
	return id>>16 == mechClassV7 && id&0xFFFF > layerMech16-layerMech1+1
}

// extendedDocLayers names each enabled mechanical layer past 16 by its V7 layer id (agni issue
// 2093). Board6 lists them as LAYERV7_<i>LAYERID, NAME and MECHENABLED, and a newer Board6 repeats
// them as LAYER_V8_<i>. The V7 list is read first, and the V8 list names an id the V7 list lacks.
// A disabled layer is left out, as for a V6 mechanical layer.
func extendedDocLayers(board props) map[uint32]string {
	out := map[uint32]string{}
	seen := map[uint32]bool{}
	for _, family := range []string{"LAYERV7_", "LAYER_V8_"} {
		for k, v := range board {
			idx, ok := strings.CutSuffix(k, "LAYERID")
			if !ok || !strings.HasPrefix(idx, family) {
				continue
			}
			if _, err := strconv.Atoi(strings.TrimPrefix(idx, family)); err != nil {
				continue
			}
			id64, err := strconv.ParseUint(v, 10, 32)
			if err != nil {
				continue
			}
			id := uint32(id64)
			if !extendedMech(id) || seen[id] {
				continue
			}
			seen[id] = true
			if board[idx+"MECHENABLED"] != "TRUE" {
				continue
			}
			n := board[idx+"NAME"]
			if n == "" {
				n = "Mechanical " + strconv.Itoa(int(id&0xFFFF))
			}
			out[id] = boardlayer.DocName(boardlayer.DocKindOf(n), boardlayer.DocSide(n), n)
		}
	}
	return out
}
