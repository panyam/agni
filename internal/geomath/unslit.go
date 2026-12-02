package geomath

import (
	"errors"
	"math"
)

// ErrSlitsUnsplit says a ring's slits did not split it into one outline around its holes, so
// Unslit returned the ring as it was.
var ErrSlitsUnsplit = errors.New("the ring's slits do not split it into one outline around its holes")

// Unslit splits a ring that reaches each of its holes through a zero-width slit into its outline
// and its holes (agni 2014). KiCad's ODB++ export writes a plane fill that way, as one ring with no
// hole rings, and a renderer pays for that shape in ear clipping.
//
// A slit is an edge the ring also walks in reverse. Unslit drops each such pair and walks the edges
// left into loops. The loop with the largest area is the outline, and every other loop must wind
// the other way, as a hole does.
//
// A ring with no slit comes back as it is, with no holes and no error. A ring whose loops are not
// one outline around holes, such as two lobes joined by a slit, also comes back as it is, with
// ErrSlitsUnsplit. A closing point that repeats the first is dropped. The result is deterministic.
func Unslit(ring [][2]int64) (outer [][2]int64, holes [][][2]int64, err error) {
	if n := len(ring); n > 1 && ring[0] == ring[n-1] {
		ring = ring[:n-1]
	}
	n := len(ring)
	if n < 3 {
		return ring, nil, nil
	}
	type edge [4]int64
	at := func(i int) edge {
		a, b := ring[i], ring[(i+1)%n]
		return edge{a[0], a[1], b[0], b[1]}
	}
	count := make(map[edge]int, n)
	for i := range n {
		count[at(i)]++
	}
	// A pair of opposite edges cancels, and so does each further pair. An edge with no partner left
	// stays.
	drop := make(map[edge]int)
	pairs := 0
	for e, c := range count {
		r := edge{e[2], e[3], e[0], e[1]}
		if m := min(c, count[r]); m > 0 && e != r {
			drop[e] = m
			pairs += m
		}
	}
	if pairs == 0 {
		return ring, nil, nil
	}
	// Each point's outgoing edges, in the ring's order, so the walk is the same on every run.
	next := make(map[[2]int64][]int, n)
	for i := range n {
		e := at(i)
		if e[0] == e[2] && e[1] == e[3] {
			continue
		}
		if drop[e] > 0 {
			drop[e]--
			continue
		}
		next[ring[i]] = append(next[ring[i]], i)
	}
	var loops [][][2]int64
	for i := range n {
		start := ring[i]
		if len(next[start]) == 0 {
			continue
		}
		var loop [][2]int64
		cur := start
		for {
			out := next[cur]
			if len(out) == 0 {
				break
			}
			j := out[0]
			next[cur] = out[1:]
			loop = append(loop, cur)
			cur = ring[(j+1)%n]
			if cur == start {
				break
			}
		}
		if cur != start || len(loop) < 3 {
			return ring, nil, ErrSlitsUnsplit
		}
		loops = append(loops, loop)
	}
	if len(loops) < 2 {
		return ring, nil, ErrSlitsUnsplit
	}
	areas := make([]float64, len(loops))
	big := 0
	for k, l := range loops {
		areas[k] = ringSignedArea(l)
		if math.Abs(areas[k]) > math.Abs(areas[big]) {
			big = k
		}
	}
	for k := range loops {
		if k != big && (areas[k] == 0 || (areas[k] > 0) == (areas[big] > 0)) {
			return ring, nil, ErrSlitsUnsplit
		}
	}
	for k, l := range loops {
		if k != big {
			holes = append(holes, l)
		}
	}
	return loops[big], holes, nil
}

// ringSignedArea is a ring's area by the shoelace formula, positive when it winds counterclockwise.
func ringSignedArea(r [][2]int64) float64 {
	var a float64
	for i := range r {
		p, q := r[i], r[(i+1)%len(r)]
		a += float64(p[0])*float64(q[1]) - float64(q[0])*float64(p[1])
	}
	return a / 2
}
