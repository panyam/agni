package geomath

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

// antipadPlane is a copper plane's shape (agni 2009): a 100 x 80 mm rectangle in nanometres, cut by
// n round holes of 32 vertices each on a jittered grid, as antipads cut an inner power plane.
func antipadPlane(n int) (data []float64, holes []int, want float64) {
	const w, h = 100e6, 80e6
	plane := [][2]float64{{0, 0}, {w, 0}, {w, h}, {0, h}}
	rings := [][][2]float64{plane}
	want = ringArea(plane)
	cols := int(math.Ceil(math.Sqrt(float64(n) * w / h)))
	rows := (n + cols - 1) / cols
	dx, dy := w/float64(cols), h/float64(rows)
	r := math.Min(dx, dy) * 0.3
	rng := rand.New(rand.NewSource(int64(n)))
	for i := 0; i < n; i++ {
		cx := (float64(i%cols) + 0.5 + (rng.Float64()-0.5)*0.2) * dx
		cy := (float64(i/cols) + 0.5 + (rng.Float64()-0.5)*0.2) * dy
		ring := circle(math.Round(cx), math.Round(cy), r, 32, false)
		for k := range ring {
			ring[k] = [2]float64{math.Round(ring[k][0]), math.Round(ring[k][1])}
		}
		rings = append(rings, ring)
		want -= ringArea(ring)
	}
	data, holes = flatten(rings...)
	return data, holes, want
}

// The triangles of a plane with 4,000 antipads cover the plane less its holes.
func TestEarcutCoversAPlaneWithThousandsOfHoles(t *testing.T) {
	data, holes, want := antipadPlane(4000)
	tris := Earcut(data, holes)
	if got := trianglesArea(data, tris); math.Abs(got-want) > 1e-9*want {
		t.Errorf("triangles cover %.0f, want %.0f", got, want)
	}
}

// Bridging holes into the outer ring walks a bounded part of the ring per hole, so the walk grows
// about linearly with the hole count (agni 2009). The old port walked the whole ring per hole.
func TestEarcutBridgeWalkGrowsLinearly(t *testing.T) {
	walked := func(n int) int {
		data, holes, _ := antipadPlane(n)
		var st earcutStats
		earcut(data, holes, &st)
		return st.bridgeWalk
	}
	small, large := walked(1000), walked(4000)
	if small == 0 {
		t.Fatal("no bridge walk counted at 1000 holes")
	}
	if ratio := float64(large) / float64(small); ratio > 6 {
		t.Errorf("bridge walk grew %.1fx from 1000 to 4000 holes (%d to %d nodes), want about 4x", ratio, small, large)
	}
}

func BenchmarkEarcutManyHoles(b *testing.B) {
	for _, n := range []int{125, 250, 500, 1000, 2000, 4000} {
		data, holes, _ := antipadPlane(n)
		b.Run(fmt.Sprintf("holes=%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				Earcut(data, holes)
			}
		})
	}
}

// jetsonPlaneRing is one inner plane fill from KiCad's ODB++ export of Antmicro's Jetson AGX Thor
// baseboard, in nanometres from its first point. KiCad writes a zone fill as one ring, with each
// clearance joined to the outline by a zero-width slit, so the ring has no holes (agni 2014).
func jetsonPlaneRing(t testing.TB) []float64 {
	raw, err := os.ReadFile(filepath.Join("testdata", "jetson-plane-ring.json"))
	if err != nil {
		t.Fatal(err)
	}
	var data []float64
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	if len(data) != 2*5962 {
		t.Fatalf("the ring holds %d points, want 5962", len(data)/2)
	}
	return data
}

// isEarHashed checks few points per ear on a ring of slits. It scans the z-order list both ways at
// once, so a point inside the ear on either side stops it early. Scanning all of one side first
// checked 246 points per ear on this ring, and the interleaved scan checks 177 (agni 2014).
func TestEarcutSlitRingChecksFewPointsPerEar(t *testing.T) {
	data := jetsonPlaneRing(t)
	var st earcutStats
	tris := earcut(data, nil, &st)
	ears := len(tris) / 3
	if ears == 0 {
		t.Fatal("no triangles")
	}
	if per := float64(st.earChecks) / float64(ears); per > 210 {
		t.Errorf("isEarHashed checked %.0f points per ear over %d ears, want at most 210", per, ears)
	}
}

func BenchmarkEarcutSlitRing(b *testing.B) {
	data := jetsonPlaneRing(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Earcut(data, nil)
	}
}
