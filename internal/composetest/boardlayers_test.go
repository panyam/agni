package composetest

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/render"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/readers/formats"
)

// layerText is every piece of l, one line each, with its net, rank and place.
func layerText(l check.Layer) string {
	var b strings.Builder
	for _, n := range l.Nets {
		for _, s := range n.Segments {
			fmt.Fprintf(&b, "seg %s %s %d %d %v %v %d %g\n", s.Layer, n.Net, n.Rank, s.Seq, s.A, s.B, s.Width, s.Run)
		}
		for _, s := range n.Shapes {
			fmt.Fprintf(&b, "shape %s %s %d %d %v %v\n", s.Layer, n.Net, n.Rank, s.Seq, s.Outline, s.Holes)
		}
	}
	return b.String()
}

// Each layer reads the same from the parsed board and through its parts, on every golden board, and
// the layers hold every piece Nets holds (agni issue 2302).
func TestALayerReadsTheSameParsedAndThroughParts(t *testing.T) {
	ctx := context.Background()
	for _, c := range boardGoldenCases {
		t.Run(c.name, func(t *testing.T) {
			l := &formats.Loader{}
			d := &ir.Design{}
			var err error
			if c.design != "" {
				if d, err = l.ReadDesign(c.design); err != nil {
					t.Fatal(err)
				}
			}
			bg, err := l.BoardGeometry(c.board)
			if err != nil {
				t.Fatal(err)
			}
			parsed := check.NewModel(d, check.WithBoard(bg)).Board()
			parts := check.NewModel(d, check.WithBoardParts(check.PartsFromPieces(stored(t, check.SplitBoard(bg)), nil), render.BoardUnitsPerMm(bg))).Board()
			want, err := parsed.CopperLayers(ctx)
			if err != nil {
				t.Fatal(err)
			}
			got, err := parts.CopperLayers(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(got, ",") != strings.Join(want, ",") {
				t.Fatalf("layers through parts %v, parsed %v", got, want)
			}
			nets, err := parsed.Nets(ctx)
			if err != nil {
				t.Fatal(err)
			}
			pieces := 0
			for _, n := range nets {
				pieces += len(n.Segments) + len(n.Shapes)
			}
			if pieces == 0 {
				t.Fatal("the board has no tracks or pours to compare")
			}
			for _, name := range want {
				pl, ok, err := parsed.Layer(ctx, name)
				if err != nil || !ok {
					t.Fatalf("parsed %s: ok %v, %v", name, ok, err)
				}
				gl, ok, err := parts.Layer(ctx, name)
				if err != nil || !ok {
					t.Fatalf("parts %s: ok %v, %v", name, ok, err)
				}
				if a, b := layerText(gl), layerText(pl); a != b {
					t.Errorf("%s through parts differs from parsed:\n%s\nwant\n%s", name, a, b)
				}
				for _, n := range pl.Nets {
					pieces -= len(n.Segments) + len(n.Shapes)
				}
			}
			if pieces != 0 {
				t.Errorf("the layers miss %d of the pieces Nets holds", pieces)
			}
			if _, ok, err := parts.Layer(ctx, "no such layer"); ok || err != nil {
				t.Errorf("an unknown layer: ok %v, %v", ok, err)
			}
		})
	}
}
