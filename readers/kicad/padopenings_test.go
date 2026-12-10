package kicad

import (
	"strings"
	"testing"
)

// A pad's solder mask and paste margins resolve from the pad, then its footprint, then the board's
// setup, as KiCad resolves them, and the paste ratio adds a fraction of the pad's size per axis (agni
// issue 2226). A pad with no copper keeps no margin, since KiCad sizes a mask-only or paste-only pad
// by its own size.
func TestPadMarginsResolveFromPadThenFootprintThenBoard(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		const board = `(kicad_pcb (version 20240108) (generator "pcbnew")
	(setup (pad_to_mask_clearance 0.05) (pad_to_paste_clearance -0.02) (pad_to_paste_clearance_ratio -0.1))
	(footprint "x:Board" (layer "F.Cu") (at 10 10)
		(property "Reference" "U1" (at 0 0) (layer "F.SilkS"))
		(pad "1" smd rect (at 0 0) (size 2 1) (layers "F.Cu" "F.Paste" "F.Mask")))
	(footprint "x:Own" (layer "F.Cu") (at 20 10)
		(property "Reference" "U2" (at 0 0) (layer "F.SilkS"))
		(solder_mask_margin 0.1) (solder_paste_margin 0.03)
		(pad "1" smd rect (at 0 0) (size 2 1) (layers "F.Cu" "F.Paste" "F.Mask"))
		(pad "2" smd rect (at 3 0) (size 2 1) (layers "F.Cu" "F.Paste" "F.Mask") (solder_mask_margin 0.2) (solder_paste_margin -0.05) (solder_paste_margin_ratio 0)))
	(footprint "x:Win" (layer "B.Cu") (at 30 10)
		(property "Reference" "U3" (at 0 0) (layer "B.SilkS"))
		(pad "1" thru_hole circle (at 0 0) (size 1.5 1.5) (drill 0.8) (layers "*.Cu" "*.Mask"))
		(pad "" smd rect (at 0 3) (size 1 1) (layers "B.Paste"))))`
		g, err := ReadBoardGeometry(strings.NewReader(board), "margins.kicad_pcb")
		if err != nil {
			t.Fatal(err)
		}
		type want struct{ mask, pasteX, pasteY int64 }
		// U1.1 takes the board's: mask 0.05, paste -0.02 plus -0.1 of 2 mm and of 1 mm.
		// U2.1 takes its footprint's mask 0.1 and paste 0.03, and the board's ratio.
		// U2.2 sets its own mask and paste margins. Its ratio of 0 counts as unset, as KiCad reads it, so it
		// takes the board's -0.1: -0.05 - 0.2 on x and -0.05 - 0.1 on y.
		// U3.1 takes the board's mask margin and lists no paste layer, so it keeps no paste margin.
		wants := map[string]want{
			"U1.1": {50_000, -220_000, -120_000},
			"U2.1": {100_000, -170_000, -70_000},
			"U2.2": {200_000, -250_000, -150_000},
			"U3.1": {50_000, 0, 0},
		}
		got := map[string]want{}
		for _, pl := range g.GetPlacements() {
			for _, p := range pl.GetPads() {
				got[pl.GetRefDes()+"."+p.GetNumber()] = want{p.GetMaskMargin(), p.GetPasteMargin().GetX(), p.GetPasteMargin().GetY()}
			}
		}
		for k, w := range wants {
			if got[k] != w {
				t.Errorf("%s margins %+v, want %+v", k, got[k], w)
			}
		}
		var u3 []string
		for _, pl := range g.GetPlacements() {
			if pl.GetRefDes() != "U3" {
				continue
			}
			for _, o := range pl.GetOpenings() {
				u3 = append(u3, strings.Join(o.GetLayers(), "+"))
				if o.MaskMargin != nil || o.GetPasteMargin() != nil {
					t.Errorf("U3's opening on %v keeps margins %v and %v, want none", o.GetLayers(), o.MaskMargin, o.GetPasteMargin())
				}
			}
		}
		if strings.Join(u3, ",") != "B.Paste" {
			t.Errorf("U3 openings %q, want its B.Paste window", u3)
		}
	})
}

// TestAPasteWindowIsAnOpening reads the footprint TestAPasteWindowIsNotAPad reads. The paste-only and
// mask-only pads are openings, so a placement's pads stay its copper (agni issues 133 and 2226).
func TestAPasteWindowIsAnOpening(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		const board = `(kicad_pcb (version 20240108) (generator "pcbnew")
	(footprint "x:Y" (layer "F.Cu") (at 10 10)
		(property "Reference" "U1" (at 0 0) (layer "F.SilkS"))
		(pad "1" smd rect (at 0 0) (size 1 1) (layers "F.Cu" "F.Paste" "F.Mask"))
		(pad "" smd rect (at 0 2) (size 1 1) (layers "F.Paste"))
		(pad "" smd rect (at 0 4) (size 1 1) (layers "F.Mask"))
		(pad "2" smd rect (at 2 0) (size 1 1))))`
		g, err := ReadBoardGeometry(strings.NewReader(board), "paste.kicad_pcb")
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, o := range g.GetPlacements()[0].GetOpenings() {
			got = append(got, strings.Join(o.GetLayers(), "+"))
		}
		if strings.Join(got, ",") != "F.Paste,F.Mask" {
			t.Errorf("openings %q, want the F.Paste window and the F.Mask opening", got)
		}
	})
}
