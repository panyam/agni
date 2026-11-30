package netgraph

import (
	"slices"
	"testing"
)

// A pin lost to an unresolved symbol leaves whatever was drawn to it alone at its point (agni issue
// 88). Each case puts one thing at the lost pin's point and asks whether LoneNets names its net.
func TestLoneNetsNamesWhatALostPinLeftAlone(t *testing.T) {
	p := func(x int64) Point { return Point{x, 0} }
	for _, tc := range []struct {
		name      string
		wires     []Wire
		anchors   []Anchor
		pins      []Pin
		terminals []Point
		want      []string
	}{
		{"a wire end", []Wire{{A: p(0), B: p(10)}}, nil, []Pin{{At: p(10), Comp: "R1", Pin: "1"}}, nil, []string{"N$1"}},
		{"a label on nothing", nil, []Anchor{{At: p(0), Label: "SDA"}}, nil, nil, []string{"SDA"}},
		{"a pin abutting the lost pin", nil, nil, []Pin{{At: p(0), Comp: "R1", Pin: "1"}}, nil, []string{"N$1"}},
		{"two wire ends meeting", []Wire{{A: p(0), B: p(10)}, {A: p(10), B: p(20)}}, []Anchor{{At: p(0), Label: "A"}, {At: p(20), Label: "A"}}, nil, nil, nil},
		{"a wire end on a junction", []Wire{{A: p(0), B: p(10)}}, []Anchor{{At: p(10), Label: "B"}}, nil, []Point{p(0)}, nil},
		{"a wire end on a pin", []Wire{{A: p(0), B: p(10)}}, nil, []Pin{{At: p(0), Comp: "R1", Pin: "1"}, {At: p(10), Comp: "R2", Pin: "1"}}, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, points := BuildWithPoints(tc.wires, tc.anchors, tc.pins, tc.terminals)
			if got := LoneNets(tc.wires, tc.anchors, tc.pins, tc.terminals, points); !slices.Equal(got, tc.want) {
				t.Errorf("LoneNets = %v, want %v", got, tc.want)
			}
		})
	}
}

// A pin drawn onto a junction dot leaves the dot when its symbol is lost (agni issue 1978). LoneNets
// cannot see the point, since the dot marks it finished. Each case puts a dot inside or outside the
// box around the lost placement and asks whether StrandedJunctionNets names its net.
func TestStrandedJunctionNetsNamesALostPinsDot(t *testing.T) {
	p := func(x int64) Point { return Point{x, 0} }
	box := []Box{{Min: Point{0, -5}, Max: Point{20, 5}}}
	through := []Wire{{A: p(0), B: p(10)}, {A: p(10), B: p(20)}}
	labels := []Anchor{{At: p(0), Label: "SIG"}, {At: p(20), Label: "SIG"}}
	stub := Point{10, 4}
	for _, tc := range []struct {
		name    string
		wires   []Wire
		anchors []Anchor
		dots    []Point
		boxes   []Box
		want    []string
	}{
		{"a dot two wire ends share", through, labels, []Point{p(10)}, box, []string{"SIG"}},
		{"the same dot outside every box", through, labels, []Point{p(10)}, []Box{{Min: Point{100, 100}, Max: Point{120, 120}}}, nil},
		{"a dot three wire ends share", append(slices.Clone(through), Wire{A: p(10), B: stub}), append(slices.Clone(labels), Anchor{At: stub, Label: "SIG"}), []Point{p(10)}, box, nil},
		{"no lost placement", through, labels, []Point{p(10)}, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, points := BuildWithPoints(tc.wires, tc.anchors, nil, tc.dots)
			if got := StrandedJunctionNets(tc.wires, tc.anchors, nil, tc.dots, points, tc.boxes); !slices.Equal(got, tc.want) {
				t.Errorf("StrandedJunctionNets = %v, want %v", got, tc.want)
			}
			if got := LoneNets(tc.wires, tc.anchors, nil, tc.dots, points); len(got) != 0 {
				t.Errorf("LoneNets = %v, want none, since the dot marks the point finished", got)
			}
		})
	}
}
