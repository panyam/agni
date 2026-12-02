package render

import (
	"google.golang.org/protobuf/proto"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// PayloadStatsOf counts what a packed sheet holds: its encoded size, and its vertex pairs, primitive
// records and label records by the layout PackedSheet.layout_version names (agni issue 2038). A nil
// sheet counts nothing.
func PayloadStatsOf(sh *geom.PackedSheet) *geom.PayloadStats {
	if sh == nil {
		return &geom.PayloadStats{}
	}
	return &geom.PayloadStats{
		Bytes:      int64(proto.Size(sh)),
		Vertices:   int64(len(sh.GetVertices()) / 8),
		Primitives: int64(len(sh.GetPrimitives()) / 12),
		Labels:     int64(len(sh.GetLabelColumns().GetRecords()) / 44),
	}
}
