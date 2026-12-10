package edif

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/panyam/agni/core/render"
)

// rotated-fields.eds places one resistor at each of EDIF's eight orientation codes (R1 to R8), each
// with its designator and Value displayed at R0 in sheet coordinates. R9 sits at R0 and R10 at R90,
// with both fields displayed at R90.
//
// A renderer draws a field at the placement's rotation plus the field's own (core/render), as KiCad
// stores it. An instance's display states the text's angle on the sheet, so the reader stores it
// relative to the placement, and the sum comes back to what the display says (agni issue 2002).
func TestARotatedPartsFieldsKeepTheAngleTheirDisplayStates(t *testing.T) {
	bothReads(t, func(t *testing.T, readSchematic schematicRead) {
		want := map[string]int32{"R1": 0, "R2": 0, "R3": 0, "R4": 0, "R5": 0, "R6": 0, "R7": 0, "R8": 0, "R9": 90, "R10": 90}
		g, err := readSchematic(bytes.NewReader(readFixture(t, "rotated-fields.eds")), "rotated-fields.eds")
		if err != nil {
			t.Fatal(err)
		}
		checked := 0
		for _, sheet := range g.GetSheets() {
			for _, pl := range sheet.GetPlacements() {
				w, ok := want[pl.GetRefDes()]
				if !ok {
					t.Errorf("unexpected placement %q", pl.GetRefDes())
					continue
				}
				for _, f := range pl.GetFields() {
					if !f.GetVisible() {
						continue
					}
					drawn := ((pl.GetTransform().GetRotationDeg()+f.GetRotationDeg())%360 + 360) % 360
					if drawn != w {
						t.Errorf("%s %s draws at %d degrees (placement %d + field %d), want %d as its display states",
							pl.GetRefDes(), f.GetName(), drawn, pl.GetTransform().GetRotationDeg(), f.GetRotationDeg(), w)
					}
					if f.GetJustify() != "left bottom" {
						t.Errorf("%s %s justify %q, want the display's LOWERLEFT as \"left bottom\"", pl.GetRefDes(), f.GetName(), f.GetJustify())
					}
					checked++
				}
			}
		}
		if checked != 20 {
			t.Errorf("checked %d fields, want 20 (a designator and a Value on each of 10 placements)", checked)
		}
	})
}

// TestARotatedPartsFieldsRenderAsTheirDisplayStates renders rotated-fields.eds to SVG. Each field
// whose display says R0 draws level, whatever its part's orientation, and each R90 field draws
// turned. Before agni issue 2002, R2's designator drew as rotate(-90) and stacked with its Value.
func TestARotatedPartsFieldsRenderAsTheirDisplayStates(t *testing.T) {
	bothReads(t, func(t *testing.T, readSchematic schematicRead) {
		g, err := readSchematic(bytes.NewReader(readFixture(t, "rotated-fields.eds")), "rotated-fields.eds")
		if err != nil {
			t.Fatal(err)
		}
		if len(g.GetSheets()) != 1 {
			t.Fatalf("read %d sheets, want 1", len(g.GetSheets()))
		}
		out := render.SheetSVG(g, g.GetSheets()[0])
		text := regexp.MustCompile(`<text([^>]*)>(R[0-9]+)</text>`)
		turned := map[string]bool{}
		for _, m := range text.FindAllStringSubmatch(out, -1) {
			turned[m[2]] = strings.Contains(m[1], "rotate(")
		}
		want := map[string]bool{"R1": false, "R2": false, "R3": false, "R4": false, "R5": false, "R6": false, "R7": false, "R8": false, "R9": true, "R10": true}
		if len(turned) != len(want) {
			t.Fatalf("found designators %v in the SVG, want %d", turned, len(want))
		}
		for ref, w := range want {
			if turned[ref] != w {
				t.Errorf("%s drawn turned = %v, want %v", ref, turned[ref], w)
			}
		}
	})
}
