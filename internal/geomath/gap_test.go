package geomath

import (
	"encoding/json"
	"math"
	"os"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"google.golang.org/protobuf/encoding/protojson"
)

type gapCase struct {
	Name string          `json:"name"`
	A    json.RawMessage `json:"a"`
	B    json.RawMessage `json:"b"`
	Gap  float64         `json:"gap"`
}

// TestGapAgreesWithTheSharedTable reads the cases web/src/measurefeatures.test.ts reads too.
func TestGapAgreesWithTheSharedTable(t *testing.T) {
	raw, err := os.ReadFile("testdata/featuregap.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		UnitsPerMm float64   `json:"unitsPerMm"`
		Cases      []gapCase `json:"cases"`
	}
	if err := json.Unmarshal(raw, &table); err != nil {
		t.Fatal(err)
	}
	if len(table.Cases) < 9 {
		t.Fatalf("the table holds %d cases, want at least 9", len(table.Cases))
	}
	feature := func(c gapCase, m json.RawMessage) Outline {
		var f geom.BoardFeature
		if err := protojson.Unmarshal(m, &f); err != nil {
			t.Fatalf("%s: %v", c.Name, err)
		}
		o, ok := FeatureOutline(&f)
		if !ok {
			t.Fatalf("%s: %v has no outline", c.Name, f.GetKind())
		}
		return o
	}
	for _, c := range table.Cases {
		a, b := feature(c, c.A), feature(c, c.B)
		for _, got := range []float64{Gap(a, b) / table.UnitsPerMm, Gap(b, a) / table.UnitsPerMm} {
			if math.Abs(got-c.Gap) > 1e-6 {
				t.Errorf("%s: gap = %.9f mm, want %.9f", c.Name, got, c.Gap)
			}
		}
	}
}

func TestApartMeasuresPadsCentresAndCourtyards(t *testing.T) {
	pad := func(ref string, x, y, s int64) *geom.BoardFeature {
		return &geom.BoardFeature{Kind: geom.BoardFeature_KIND_PAD, RefDes: ref, Ax: x, Ay: y, SizeX: s, SizeY: s, Shape: "rect"}
	}
	yard := func(ref string, x0, y0, x1, y1 int64) *geom.BoardFeature {
		ring := []*geom.Point{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}, {X: x0, Y: y0}}
		return &geom.BoardFeature{Kind: geom.BoardFeature_KIND_COURTYARD, RefDes: ref, Paths: []*geom.Polyline{{Points: ring}}}
	}
	parts := PartsOf([]*geom.BoardFeature{
		pad("U1", -1000, 0, 1000), pad("U1", 1000, 0, 1000), yard("U1", -2000, -1000, 2000, 1000),
		pad("C1", 4500, 0, 600), pad("C1", 5500, 0, 600), yard("C1", 4000, -500, 6000, 500),
		yard("NOPADS", 0, 0, 1, 1),
	})
	if len(parts) != 2 {
		t.Fatalf("parts = %d, want U1 and C1, since a part with no pad has no centre", len(parts))
	}
	g := Apart(parts["U1"], parts["C1"])
	if g.Centre != 5000 || g.Copper != 2700 || !g.HasCourtyard || g.Courtyard != 2000 {
		t.Errorf("U1 to C1 = %+v, want centres 5000, copper 2700 and courtyards 2000", g)
	}
}
