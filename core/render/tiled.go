package render

import (
	"time"

	"github.com/panyam/agni/core/timing"
	geomath "github.com/panyam/agni/internal/geomath"
)

// TiledFunc receives the copper shapes a pack cut into cells, one call per shape (agni 2014).
// Packing may call it from several goroutines.
type TiledFunc func(timing.TiledShape)

// WithTiled reports each copper shape the pack cut into cells to f.
func WithTiled(f TiledFunc) Option { return func(dst *Style) { dst.tiled = &f } }

// reportTiled passes one shape's tiling to the WithTiled hook, when the shape was large enough to
// tile.
func (s Style) reportTiled(layer, net string, st geomath.TileStats, d time.Duration) {
	if s.tiled == nil || (st.Cells <= 1 && st.Uncut == 0 && st.SlitPairs == 0) {
		return
	}
	(*s.tiled)(timing.TiledShape{
		Layer: layer, Net: net, Vertices: st.Vertices, Holes: st.Holes, Cells: st.Cells,
		LargestCell: st.LargestCell, Uncut: st.Uncut, SlitPairs: st.SlitPairs, Dur: d,
	})
}
