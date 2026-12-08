package geomath

import (
	"encoding/json"
	"math"
	"os"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"google.golang.org/protobuf/encoding/protojson"
)

// TestFootprintExtentMeasuresAlongThePartsOwnAxes reads testdata/footprintsize.json: one 0402 at four
// placements, front and back, and a header with no courtyard.
func TestFootprintExtentMeasuresAlongThePartsOwnAxes(t *testing.T) {
	raw, err := os.ReadFile("testdata/footprintsize.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		UnitsPerMm float64 `json:"unitsPerMm"`
		Cases      []struct {
			Name        string            `json:"name"`
			RotationDeg float64           `json:"rotationDeg"`
			Side        string            `json:"side"`
			Features    []json.RawMessage `json:"features"`
			Pads        [2]float64        `json:"pads"`
			Courtyard   *[2]float64       `json:"courtyard"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &table); err != nil {
		t.Fatal(err)
	}
	if len(table.Cases) < 5 {
		t.Fatalf("the table holds %d cases, want at least 5", len(table.Cases))
	}
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-5 }
	for _, c := range table.Cases {
		var fs []*geom.BoardFeature
		for _, m := range c.Features {
			var f geom.BoardFeature
			if err := protojson.Unmarshal(m, &f); err != nil {
				t.Fatalf("%s: %v", c.Name, err)
			}
			fs = append(fs, &f)
		}
		parts := PartsOf(fs)
		if len(parts) != 1 {
			t.Fatalf("%s: %d parts, want 1", c.Name, len(parts))
		}
		for _, p := range parts {
			got := FootprintExtent(p, c.RotationDeg, c.Side == "back")
			pads := [2]float64{got.Pads[0] / table.UnitsPerMm, got.Pads[1] / table.UnitsPerMm}
			if !near(pads[0], c.Pads[0]) || !near(pads[1], c.Pads[1]) {
				t.Errorf("%s: pads %.6f x %.6f mm, want %v x %v", c.Name, pads[0], pads[1], c.Pads[0], c.Pads[1])
			}
			if got.HasCourtyard != (c.Courtyard != nil) {
				t.Fatalf("%s: courtyard present %v, want %v", c.Name, got.HasCourtyard, c.Courtyard != nil)
			}
			if c.Courtyard != nil {
				yard := [2]float64{got.Courtyard[0] / table.UnitsPerMm, got.Courtyard[1] / table.UnitsPerMm}
				if !near(yard[0], c.Courtyard[0]) || !near(yard[1], c.Courtyard[1]) {
					t.Errorf("%s: courtyard %.6f x %.6f mm, want %v x %v", c.Name, yard[0], yard[1], c.Courtyard[0], c.Courtyard[1])
				}
			}
		}
	}
}
