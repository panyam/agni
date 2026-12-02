package geomath

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

func pairs(data []float64) [][2]int64 {
	out := make([][2]int64, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		out = append(out, [2]int64{int64(data[i]), int64(data[i+1])})
	}
	return out
}

func TestUnslitSplitsASlitIntoItsHole(t *testing.T) {
	ring := [][2]int64{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 5}, {4, 5}, {4, 6}, {6, 6}, {6, 4}, {4, 4}, {4, 5}, {0, 5}}
	outer, holes, err := Unslit(ring)
	if err != nil {
		t.Fatal(err)
	}
	if want := [][2]int64{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 5}}; !reflect.DeepEqual(outer, want) {
		t.Errorf("outer %v, want %v", outer, want)
	}
	if want := [][][2]int64{{{4, 5}, {4, 6}, {6, 6}, {6, 4}, {4, 4}}}; !reflect.DeepEqual(holes, want) {
		t.Errorf("holes %v, want %v", holes, want)
	}
}

func TestUnslitLeavesARingWithNoSlit(t *testing.T) {
	ring := [][2]int64{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}}
	outer, holes, err := Unslit(ring)
	if err != nil || holes != nil || len(outer) != 4 {
		t.Errorf("got %v, %v, %v; want the four corners, no holes, no error", outer, holes, err)
	}
}

// Two squares joined by a slit both wind the same way, so neither is a hole of the other.
func TestUnslitRefusesTwoLobes(t *testing.T) {
	ring := [][2]int64{{0, 0}, {4, 0}, {4, 2}, {6, 2}, {6, 0}, {10, 0}, {10, 4}, {6, 4}, {6, 2}, {4, 2}, {4, 4}, {0, 4}}
	outer, holes, err := Unslit(ring)
	if !errors.Is(err, ErrSlitsUnsplit) || holes != nil || len(outer) != len(ring) {
		t.Errorf("got %d points, %d holes, %v; want the ring back with ErrSlitsUnsplit", len(outer), len(holes), err)
	}
}

// Jetson's inner plane comes apart into an outline and the holes its slits reached, and the pieces
// cover the ring's area.
func TestUnslitRebuildsJetsonsPlaneHoles(t *testing.T) {
	ring := pairs(jetsonPlaneRing(t))
	outer, holes, err := Unslit(ring)
	if err != nil {
		t.Fatal(err)
	}
	if len(holes) < 50 {
		t.Fatalf("%d holes, want the plane's antipads", len(holes))
	}
	got := math.Abs(ringSignedArea(outer))
	for _, h := range holes {
		got -= math.Abs(ringSignedArea(h))
	}
	if want := math.Abs(ringSignedArea(ring)); math.Abs(got-want) > 1e-9*want {
		t.Errorf("outline less holes covers %.0f, want %.0f", got, want)
	}
	if _, again, _ := Unslit(outer); again != nil {
		t.Errorf("the outline still has %d slits", len(again))
	}
}
