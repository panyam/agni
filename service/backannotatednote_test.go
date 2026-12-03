package service

import (
	"context"
	"testing"

	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// The design summary carries the back-annotation sentence the CLI prints, so the viewer's strip and
// `agni render`'s stderr name the replaced designators in one wording (agni issue 154).
func TestSummarySaysWhichDesignatorsBackAnnotationReplaced(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name string
		ba   []*geom.BackAnnotatedPlacement
		want string
	}{
		{"hier.edn", []*geom.BackAnnotatedPlacement{{RefDes: "R1001", DrawnRefDes: "R4", SheetId: "s1"}, {RefDes: "U101", SheetId: "s2"}},
			"hier.edn back-annotates 2 placement(s) under a designator its page does not draw, and they are read by the back-annotated one (R4 is R1001, U101 has no designator drawn)."},
		{"hier.edn", nil, ""},
	} {
		l := readFixture(t, c.name)
		l.geom.BackAnnotated = c.ba
		svc := NewDesignViewService(l, noNative{}, render.Style{}, nil)
		d, err := svc.GetSummary(ctx, &webapi.GetSummaryRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://m/"+c.name)})
		if err != nil {
			t.Fatal(err)
		}
		if got := d.GetBackAnnotatedNote(); got != c.want {
			t.Errorf("with %d replaced: note\n got %q\nwant %q", len(c.ba), got, c.want)
		}
	}
}
