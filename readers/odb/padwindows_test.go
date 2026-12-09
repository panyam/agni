package odb

import (
	"os"
	"slices"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// A pad's mask and paste windows come from the features eda/data ties to its pin (agni issue 2231).
// The mixer job's mask flashes are each land's own size, so each pad opens the mask with no margin.
func TestAPadOpensTheMaskLayersItsPinNames(t *testing.T) {
	b, err := ReadBoardGeometry(os.DirFS("testdata/mixer"), "mixer")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, pl := range b.GetPlacements() {
		for _, p := range pl.GetPads() {
			n++
			if !slices.Contains(p.GetLayers(), "F.Mask") {
				t.Errorf("%s.%s lists %v, want F.Mask among them", pl.GetRefDes(), p.GetNumber(), p.GetLayers())
			}
			if p.MaskMargin != nil {
				t.Errorf("%s.%s has mask margin %d, want none", pl.GetRefDes(), p.GetNumber(), p.GetMaskMargin())
			}
		}
	}
	if n != 7 {
		t.Fatalf("read %d pads, want 7", n)
	}
}

func TestAWindowIsAMarginOnlyWhenTheRendererGrowsTheLandToIt(t *testing.T) {
	land := func(shape string, w, h int64) *geom.Pad {
		return &geom.Pad{Number: "1", Shape: shape, Size: &geom.Point{X: w, Y: h}}
	}
	at := pt{x: 5_000_000, y: 2_000_000}
	off := pt{x: at.x + 50_000, y: at.y}
	cases := []struct {
		name     string
		pad      *geom.Pad
		win      padWindow
		layers   []string
		mask     int64
		paste    *geom.Point
		openings int
	}{
		{"a circle's mask grows by a margin", land("circle", 750_000, 750_000),
			padWindow{layer: "F.Mask", sym: symbolShape{w: 1_500_000, h: 1_500_000, shape: "circle"}, at: at},
			[]string{"F.Mask"}, 375_000, nil, 0},
		{"a rect's paste shrinks by a margin on each axis", land("rect", 1_000_000, 600_000),
			padWindow{layer: "F.Paste", sym: symbolShape{w: 900_000, h: 400_000, shape: "rect"}, at: at},
			[]string{"F.Paste"}, 0, &geom.Point{X: -50_000, Y: -100_000}, 0},
		{"a rect's mask grown keeps its own corners as an opening", land("rect", 1_000_000, 600_000),
			padWindow{layer: "F.Mask", sym: symbolShape{w: 1_100_000, h: 700_000, shape: "rect"}, at: at},
			nil, 0, nil, 1},
		{"an oval's mask grown more along x than y is an opening", land("oval", 1_000_000, 600_000),
			padWindow{layer: "F.Mask", sym: symbolShape{w: 1_200_000, h: 700_000, shape: "oval"}, at: at},
			nil, 0, nil, 1},
		{"a window off the land's centre is an opening", land("circle", 750_000, 750_000),
			padWindow{layer: "F.Mask", sym: symbolShape{w: 750_000, h: 750_000, shape: "circle"}, at: off},
			nil, 0, nil, 1},
		{"a window of another shape is an opening", land("circle", 750_000, 750_000),
			padWindow{layer: "F.Mask", sym: symbolShape{w: 750_000, h: 750_000, shape: "rect"}, at: at},
			nil, 0, nil, 1},
		{"a pad with no copper keeps every window as an opening", &geom.Pad{Number: "1"},
			padWindow{layer: "F.Paste", sym: symbolShape{w: 1_000_000, h: 700_000, shape: "roundrect"}, at: at},
			nil, 0, nil, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b := &boardBuilder{}
			opens := b.applyWindows(c.pad, []padWindow{c.win}, at)
			if !slices.Equal(c.pad.GetLayers(), c.layers) {
				t.Errorf("layers %v, want %v", c.pad.GetLayers(), c.layers)
			}
			if c.pad.GetMaskMargin() != c.mask {
				t.Errorf("mask margin %d, want %d", c.pad.GetMaskMargin(), c.mask)
			}
			if got := c.pad.GetPasteMargin(); got.GetX() != c.paste.GetX() || got.GetY() != c.paste.GetY() {
				t.Errorf("paste margin %v, want %v", got, c.paste)
			}
			if len(opens) != c.openings {
				t.Fatalf("%d openings, want %d", len(opens), c.openings)
			}
			for _, o := range opens {
				if o.GetSize().GetX() != c.win.sym.w || o.GetSize().GetY() != c.win.sym.h || o.GetShape() != c.win.sym.shape {
					t.Errorf("opening %s %v, want the window's own %s %dx%d", o.GetShape(), o.GetSize(), c.win.sym.shape, c.win.sym.w, c.win.sym.h)
				}
			}
		})
	}
}

// Two mask windows on a through pad's two sides take one margin only when they agree.
func TestAThroughPadTakesOneMaskMargin(t *testing.T) {
	at := pt{}
	pad := &geom.Pad{Number: "1", Shape: "circle", Size: &geom.Point{X: 1_000_000, Y: 1_000_000}}
	opens := (&boardBuilder{}).applyWindows(pad, []padWindow{
		{layer: "F.Mask", sym: symbolShape{w: 1_100_000, h: 1_100_000, shape: "circle"}, at: at},
		{layer: "B.Mask", sym: symbolShape{w: 1_200_000, h: 1_200_000, shape: "circle"}, at: at},
	}, at)
	if !slices.Equal(pad.GetLayers(), []string{"F.Mask"}) || pad.GetMaskMargin() != 50_000 {
		t.Errorf("layers %v margin %d, want [F.Mask] and 50000", pad.GetLayers(), pad.GetMaskMargin())
	}
	if len(opens) != 1 || opens[0].GetLayers()[0] != "B.Mask" {
		t.Errorf("openings %v, want the B.Mask window alone", opens)
	}
}
