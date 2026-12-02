package render

import (
	"testing"

	"google.golang.org/protobuf/proto"
)

// A packed sheet's stats count its vertex pairs, primitive records and label records, and its
// encoded size (agni issue 2038).
func TestPayloadStatsCountAPackedSheet(t *testing.T) {
	sh := PackBoard(shapeBoard())
	st := PayloadStatsOf(sh)
	if want := int64(len(sh.GetVertices()) / 8); st.GetVertices() != want || want == 0 {
		t.Errorf("vertices %d, want %d", st.GetVertices(), want)
	}
	if want := int64(len(sh.GetPrimitives()) / 12); st.GetPrimitives() != want || want == 0 {
		t.Errorf("primitives %d, want %d", st.GetPrimitives(), want)
	}
	if want := int64(len(sh.GetLabelColumns().GetRecords()) / 44); st.GetLabels() != want {
		t.Errorf("labels %d, want %d", st.GetLabels(), want)
	}
	if want := int64(proto.Size(sh)); st.GetBytes() != want {
		t.Errorf("bytes %d, want %d", st.GetBytes(), want)
	}
	if PayloadStatsOf(nil).GetBytes() != 0 {
		t.Error("a nil sheet counts bytes")
	}
}
