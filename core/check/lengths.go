package check

import (
	"math"
	"slices"
	"sort"

	"github.com/panyam/agni/core/stackup"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// MaxLengthCrossings bounds how many series parts a length chain crosses. A matched-length signal
// passes one or two (a series resistor, an AC-coupling capacitor), and a longer chain is more likely
// a walk off the signal than a signal.
const MaxLengthCrossings = 3

// NetLength is one row of the lengths table (agni issue 2028). Lengths are millimetres along the
// copper from pad centre to pad centre, as RoutedLength adds them.
type NetLength struct {
	Net string
	// Length is the net's own routed length, and ByLayer splits it by copper layer.
	Length  float64
	ByLayer map[string]float64
	Vias    int
	// Chain is the nets the signal runs through, Net first, crossing the series parts in Through.
	// ChainLength and ChainVias add up the chain's copper. A net with no series part has a chain of
	// itself alone.
	Chain       []string
	Through     []string
	ChainLength float64
	ChainVias   int
	// Skew is ChainLength minus the reference row's ChainLength, and nil without a reference.
	Skew *float64
	// DelayPs estimates the chain's propagation delay from the stack, layer by layer, through
	// stackup.Delay. It is nil when any layer the chain routes on lacks a value the estimate needs,
	// so a partial sum never passes for the whole.
	DelayPs *float64
}

// NetLengths measures each named net on the board, follows it through series parts, and states its
// skew against ref when ref is one of nets. A net the board does not route answers a row with zero
// length, so a misspelled or unrouted net shows up in the table rather than vanishing. st may be
// nil, and then no row has a delay.
//
// A chain continues from a net across one fitted two-pin resistor, capacitor, inductor, ferrite or
// net tie to a net that is not a ground, a rail (IsRailNet or IsPowerRail) or a shared bus
// (IsBusLike). It continues past a net only when that net touches nothing but the two series parts
// on either side of it, as the node between a series resistor and a capacitor does. So a fork, a
// load or a supply ends the chain, and the table never guesses which branch a signal takes. A
// capacitor counts, unlike in the reach walk, because a series AC-coupling capacitor is part of a
// high-speed signal's length.
func NetLengths(m Model, st *geom.Stackup, nets []string, ref string) []NetLength {
	board := map[string]BoardNet{}
	for _, bn := range m.BoardNets() {
		board[bn.Net] = bn
	}
	byName := map[string]*ir.Net{}
	partNets := map[string][]*ir.Net{}
	for _, n := range m.Nets() {
		byName[n.Name] = n
		for _, c := range n.Connections {
			if len(partNets[c.ComponentRef]) == 0 || partNets[c.ComponentRef][len(partNets[c.ComponentRef])-1] != n {
				partNets[c.ComponentRef] = append(partNets[c.ComponentRef], n)
			}
		}
	}
	out := make([]NetLength, 0, len(nets))
	for _, name := range nets {
		row := NetLength{Net: name, ByLayer: map[string]float64{}}
		bn := board[name]
		row.Length, row.ByLayer = lengthMM(bn)
		row.Vias = len(bn.Vias)
		row.Chain, row.Through = lengthChain(m, byName, partNets, name)
		delay, known := 0.0, st != nil
		for _, c := range row.Chain {
			cn := board[c]
			l, _ := lengthMM(cn)
			row.ChainLength += l
			row.ChainVias += len(cn.Vias)
			if known {
				d, ok := chainDelay(st, cn)
				delay, known = delay+d, ok
			}
		}
		if known && row.ChainLength > 0 {
			row.DelayPs = &delay
		}
		out = append(out, row)
	}
	for i := range out {
		if out[i].Net == ref {
			for j := range out {
				s := out[j].ChainLength - out[i].ChainLength
				out[j].Skew = &s
			}
			break
		}
	}
	return out
}

// lengthMM is RoutedLength in millimetres, from the board's nanometres.
func lengthMM(bn BoardNet) (float64, map[string]float64) {
	total, byLayer := RoutedLength(bn)
	mm := map[string]float64{}
	for l, v := range byLayer {
		mm[l] = v / 1e6
	}
	return total / 1e6, mm
}

// chainDelay adds each segment's delay at its own layer and width. ok is false when any segment's
// layer lacks a value stackup.Delay needs.
func chainDelay(st *geom.Stackup, bn BoardNet) (ps float64, ok bool) {
	for _, s := range bn.Segments {
		l := s.Run
		if l == 0 && s.A != nil && s.B != nil {
			l = math.Hypot(float64(s.B.X-s.A.X), float64(s.B.Y-s.A.Y))
		}
		per, ok := stackup.Delay(st, 1, s.Layer, s.Width)
		if !ok {
			return 0, false
		}
		ps += per * l / 1e6
	}
	return ps, true
}

// seriesLengthClass reports whether a part of this class carries a signal through in series.
func seriesLengthClass(c ComponentClass) bool {
	switch c {
	case ClassResistor, ClassCapacitor, ClassInductor, ClassFerrite, ClassNetTie:
		return true
	}
	return false
}

// lengthChain follows a net through series parts, as NetLengths describes. The start net may lead on
// both ways when it sits between two series parts and touches nothing else. A later net leads on only
// when it touches nothing but the part the chain entered by and the one it leaves by, so a chain
// stops at a supply or a load an unmarked netlist does not call a rail. It returns the nets in order along the signal and the parts crossed between them.
func lengthChain(m Model, byName map[string]*ir.Net, partNets map[string][]*ir.Net, start string) ([]string, []string) {
	seen := map[string]bool{start: true}
	type step struct{ net, part string }
	onward := func(at *ir.Net) []step {
		parts := map[string]bool{}
		for _, c := range at.Connections {
			parts[c.ComponentRef] = true
		}
		refs := make([]string, 0, len(parts))
		for r := range parts {
			refs = append(refs, r)
		}
		sort.Strings(refs)
		var out []step
		for _, r := range refs {
			if !m.IsFitted(r) || !seriesLengthClass(m.ComponentClass(r)) || len(partNets[r]) != 2 {
				continue
			}
			other := partNets[r][0]
			if other == at {
				other = partNets[r][1]
			}
			if seen[other.Name] || IsBusLike(m, other) || m.IsRailNet(other) || m.IsPowerRail(other.Name) {
				continue
			}
			out = append(out, step{other.Name, r})
		}
		return out
	}
	at := byName[start]
	if at == nil {
		return []string{start}, nil
	}
	// only reports whether every part on n is one of parts, so n is a node in the middle of a series
	// chain rather than a fork, a load or a supply.
	only := func(n *ir.Net, parts ...string) bool {
		for _, c := range n.Connections {
			if !slices.Contains(parts, c.ComponentRef) {
				return false
			}
		}
		return true
	}
	first := onward(at)
	if len(first) == 2 && !only(at, first[0].part, first[1].part) {
		first = nil
	}
	if len(first) > 2 {
		first = nil
	}
	for _, f := range first {
		seen[f.net] = true
	}
	// Each direction runs from the start outwards.
	var dirs [][]step
	crossed := 0
	for _, f := range first {
		dir := []step{f}
		crossed++
		for n := byName[f.net]; n != nil && crossed < MaxLengthCrossings; {
			next := onward(n)
			if len(next) != 1 || !only(n, dir[len(dir)-1].part, next[0].part) {
				break
			}
			seen[next[0].net] = true
			dir = append(dir, next[0])
			crossed++
			n = byName[next[0].net]
		}
		dirs = append(dirs, dir)
	}
	chain, through := []string{}, []string{}
	if len(dirs) == 2 {
		for i := len(dirs[1]) - 1; i >= 0; i-- {
			chain = append(chain, dirs[1][i].net)
			through = append(through, dirs[1][i].part)
		}
	}
	chain = append(chain, start)
	if len(dirs) > 0 {
		for _, s := range dirs[0] {
			through = append(through, s.part)
			chain = append(chain, s.net)
		}
	}
	return chain, through
}
