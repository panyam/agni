package geomath

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// The fixtures and expected.json in testdata/earcut are mapbox earcut v3.2.4's own test suite, under
// its ISC license (testdata/earcut/LICENSE). Each fixture is a polygon as rings of [x, y] points,
// the outer ring first.
type earcutExpected struct {
	Triangles          map[string]int     `json:"triangles"`
	Errors             map[string]float64 `json:"errors"`
	ErrorsWithRotation map[string]float64 `json:"errors-with-rotation"`
}

// deviation is upstream's check: the relative difference between the polygon's area less its holes
// and the area its triangles cover. Near 0 means a correct triangulation.
func deviation(data []float64, holes []int, tris []int) float64 {
	outerLen := len(data)
	if len(holes) > 0 {
		outerLen = holes[0] * 2
	}
	polygonArea := math.Abs(signedArea(data, 0, outerLen, 2))
	for i := range holes {
		end := len(data)
		if i < len(holes)-1 {
			end = holes[i+1] * 2
		}
		polygonArea -= math.Abs(signedArea(data, holes[i]*2, end, 2))
	}
	trianglesArea := 0.0
	for i := 0; i < len(tris); i += 3 {
		a, b, c := tris[i]*2, tris[i+1]*2, tris[i+2]*2
		trianglesArea += math.Abs((data[a]-data[c])*(data[b+1]-data[a+1]) - (data[a]-data[b])*(data[c+1]-data[a+1]))
	}
	if trianglesArea == 0 {
		mx := 0.0
		for _, v := range data {
			mx = math.Max(mx, math.Abs(v))
		}
		if math.Abs(polygonArea) <= float64(len(data))*mx*mx*2.220446049250313e-16 {
			return 0
		}
		return 1
	}
	return math.Abs((trianglesArea - polygonArea) / polygonArea)
}

// Each upstream fixture triangulates into upstream's triangle count, and covers its area within
// upstream's tolerance at every quarter turn, as upstream's test.js checks.
func TestEarcutMatchesUpstreamFixtures(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "earcut", "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	var want earcutExpected
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, len(want.Triangles))
	for id := range want.Triangles {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	if len(ids) < 59 {
		t.Fatalf("expected.json lists %d fixtures, want at least 59", len(ids))
	}
	for _, id := range ids {
		raw, err := os.ReadFile(filepath.Join("testdata", "earcut", id+".json"))
		if err != nil {
			t.Fatal(err)
		}
		var rings [][][2]float64
		if err := json.Unmarshal(raw, &rings); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		for _, rot := range []int{0, 90, 180, 270} {
			th := float64(rot) * math.Pi / 180
			xx, xy := math.Round(math.Cos(th)), math.Round(-math.Sin(th))
			yx, yy := math.Round(math.Sin(th)), math.Round(math.Cos(th))
			turned := make([][][2]float64, len(rings))
			for i, r := range rings {
				turned[i] = make([][2]float64, len(r))
				for j, p := range r {
					turned[i][j] = [2]float64{xx*p[0] + xy*p[1], yx*p[0] + yy*p[1]}
				}
			}
			data, holes := flatten(turned...)
			tris := Earcut(data, holes)
			if rot == 0 && len(tris)/3 != want.Triangles[id] {
				t.Errorf("%s: %d triangles, want %d", id, len(tris)/3, want.Triangles[id])
			}
			tol := want.Errors[id]
			if e, ok := want.ErrorsWithRotation[id]; ok && rot != 0 {
				tol = e
			}
			if want.Triangles[id] > 0 {
				if d := deviation(data, holes, tris); d > tol {
					t.Errorf("%s rotated %d: deviation %g, want at most %g", id, rot, d, tol)
				}
			}
		}
	}
}
