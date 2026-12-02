// This file ports mapbox's earcut (https://github.com/mapbox/earcut, v3.2.4) to Go, without its
// refine post-pass.
//
// ISC License
//
// Copyright (c) 2026, Mapbox
//
// Permission to use, copy, modify, and/or distribute this software for any purpose
// with or without fee is hereby granted, provided that the above copyright notice
// and this permission notice appear in all copies.
//
// THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES WITH
// REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY AND
// FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY SPECIAL, DIRECT,
// INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM LOSS
// OF USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR OTHER
// TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR PERFORMANCE OF
// THIS SOFTWARE.

package geomath

import (
	"math"
	"slices"
	"sort"
)

// Earcut triangulates a polygon with holes, the way a GPU fills one (agni 1357). data holds the
// vertices as x, y pairs, the outer ring first and each hole after it, and holes lists the vertex
// index where each hole starts. It returns the triangles as vertex indices, three per triangle.
//
// It is ear clipping, with each hole bridged into the outer ring first, and a z-order index that
// keeps a ring of thousands of vertices fast. A ring that crosses itself still triangulates, though
// the triangles may cover a little more or less than the ring. It is safe to call concurrently.
func Earcut(data []float64, holes []int) []int { return earcut(data, holes, nil) }

// earcutStats counts work for the tests. bridgeWalk is the ring nodes findHoleBridge visits, and
// earChecks is the points isEarHashed tests against a candidate ear.
type earcutStats struct{ bridgeWalk, earChecks int }

// earcutState is one call's scratch. Upstream keeps it in module globals, which Go callers on
// several goroutines would share.
type earcutState struct {
	// filteredOut is set when filterPoints removes a node, so earcutLinked retries clipping.
	filteredOut bool
	// indexActive is true while holes merge, so removeNode keeps the block index covering.
	indexActive bool
	// The block index findHoleBridge scans (agni 2009). Block b owns the edges leaving
	// blockNodes[blockAt[b]:blockAt[b+1]], up to ecBlock of them, inside the box
	// blockBBox[4b:4b+4]. Upstream walks a block as a run of the ring instead. A hole spliced into
	// a run then joins every later walk of that block, and on a plane whose outer ring is one block,
	// every hole walks every hole merged before it. A list visits a block's nodes in a different
	// order from a run, so in 3 of upstream's 59 fixtures a tie between coincident bridge vertices
	// breaks the other way. Either bridge is valid.
	blockBBox  []float64
	blockAt    []int
	blockNodes []*ecNode
	sortArr    []*ecNode
	sortBuf    []*ecNode
	stats      *earcutStats
	// pool hands out the call's nodes. EarcutTiled runs every cell of a shape through one state, so
	// the cells reuse the same blocks of nodes (agni issue 2066).
	pool ecPool
}

// ecPool hands out ring nodes from blocks it allocates and keeps. A block never moves once made,
// so a node's address stays valid, and reset hands the same nodes out again for the next call.
// Allocating a node at a time cost a heap object per vertex, and on Jetson's ODB++ planes the
// allocation and its collection outweighed the clipping (agni issue 2066).
type ecPool struct {
	blocks [][]ecNode
	b, n   int // the block in use, and the next free node in it
}

// ecPoolMin is the fewest nodes a new block holds, so a small ring does not allocate many blocks.
const ecPoolMin = 64

// reserve makes sure the pool can hand out want more nodes without allocating mid-call where it
// can, by adding one block of at least that size when the free nodes fall short.
func (p *ecPool) reserve(want int) {
	free := 0
	for b := p.b; b < len(p.blocks); b++ {
		free += len(p.blocks[b])
		if b == p.b {
			free -= p.n
		}
	}
	if free < want {
		p.blocks = append(p.blocks, make([]ecNode, max(want, ecPoolMin)))
	}
}

func (p *ecPool) node(i int, x, y float64) *ecNode {
	for p.b < len(p.blocks) && p.n == len(p.blocks[p.b]) {
		p.b, p.n = p.b+1, 0
	}
	if p.b == len(p.blocks) {
		last := ecPoolMin
		if len(p.blocks) > 0 {
			last = len(p.blocks[len(p.blocks)-1])
		}
		p.blocks = append(p.blocks, make([]ecNode, max(last/2, ecPoolMin)))
	}
	nd := &p.blocks[p.b][p.n]
	*nd = ecNode{i: i, x: x, y: y}
	p.n++
	return nd
}

func (p *ecPool) reset() { p.b, p.n = 0, 0 }

// ecBlock is the edges per block of the hole-bridge index, upstream's tuned K.
const ecBlock = 16

func earcut(data []float64, holes []int, stats *earcutStats) []int {
	return earcutKeeping(data, holes, nil, stats)
}

// earcutKeeping is earcut with keep marking outer-ring vertices that filterPoints must not drop
// even where they are collinear, as upstream keeps a Steiner point. EarcutTiled keeps the points on a
// cut, so a corner the piece across the cut has stays a corner here (agni 2014).
func earcutKeeping(data []float64, holes []int, keep []bool, stats *earcutStats) []int {
	s := &earcutState{stats: stats}
	return s.run(data, holes, keep, nil)
}

// run triangulates one polygon through s and appends its triangles to tris. A state runs one
// polygon at a time, and each run reuses the nodes and buffers the last one left.
func (s *earcutState) run(data []float64, holes []int, keep []bool, tris []int) []int {
	const dim = 2
	s.filteredOut, s.indexActive = false, false
	s.pool.reset()
	// A ring of n points takes n nodes, and each hole's bridge takes two more.
	s.pool.reserve(len(data)/dim + 2*len(holes))
	outerLen := len(data)
	if len(holes) > 0 {
		outerLen = holes[0] * dim
	}
	outer := s.linkedList(data, 0, outerLen, dim, true)
	if outer == nil || outer.next == outer.prev {
		return tris
	}
	if keep != nil {
		for p := outer; ; {
			if p.i < len(keep) && keep[p.i] {
				p.steiner = true
			}
			if p = p.next; p == outer {
				break
			}
		}
	}
	if len(holes) > 0 {
		outer = s.eliminateHoles(data, holes, outer, dim)
	}
	var minX, minY, invSize float64
	// A ring past 80 points gets the z-order index.
	if len(data) > 80*dim {
		minX, minY = data[0], data[1]
		maxX, maxY := minX, minY
		for i := dim; i < outerLen; i += dim {
			x, y := data[i], data[i+1]
			minX, minY = math.Min(minX, x), math.Min(minY, y)
			maxX, maxY = math.Max(maxX, x), math.Max(maxY, y)
		}
		invSize = math.Max(maxX-minX, maxY-minY)
		if invSize != 0 {
			invSize = 32767 / invSize
		}
	}
	s.earcutLinked(outer, &tris, minX, minY, invSize)
	return tris
}

type ecNode struct {
	i            int // the vertex's index in data, in vertices
	x, y         float64
	prev, next   *ecNode
	z            uint32
	prevZ, nextZ *ecNode
	block        int // the block of the hole-bridge index that owns the edge from this node
	steiner      bool
}

// linkedList makes a circular doubly linked list from the ring's points, in the winding asked for.
func (s *earcutState) linkedList(data []float64, start, end, dim int, clockwise bool) *ecNode {
	var last *ecNode
	if clockwise == (signedArea(data, start, end, dim) > 0) {
		for i := start; i < end; i += dim {
			last = s.insertNode(i/dim, data[i], data[i+1], last)
		}
	} else {
		for i := end - dim; i >= start; i -= dim {
			last = s.insertNode(i/dim, data[i], data[i+1], last)
		}
	}
	if last != nil && equals(last, last.next) {
		unlink(last)
		last = last.next
	}
	return last
}

// filterPoints removes collinear and coincident points. With end == start it sweeps the whole ring
// until nothing more is removable. With another end it heals only the run from start to end, the
// window around a bridge or diagonal cut.
func (s *earcutState) filterPoints(start, end *ecNode) *ecNode {
	full := end == start
	p := start
	for {
		again := false
		if p != p.next && !p.steiner && (equals(p, p.next) || area(p.prev, p, p.next) == 0) {
			if full || p == end {
				end = p.prev
			}
			s.filteredOut = true
			s.removeNode(p)
			p = p.prev
			again = true
		} else if full || p != end {
			p = p.next
			again = !full
		}
		if !again && p == end {
			return end
		}
	}
}

// earcutLinked clips ears off the ring until one triangle is left. When a lap finds no ear it
// filters points and retries, then cures small self-intersections once, then splits the ring.
func (s *earcutState) earcutLinked(ear *ecNode, tris *[]int, minX, minY, invSize float64) {
	if invSize != 0 {
		s.indexCurve(ear, minX, minY, invSize)
	}
	stop, cured := ear, false
	for ear.prev != ear.next {
		prev, next := ear.prev, ear.next
		if area(prev, ear, next) < 0 && (invSize != 0 && isEarHashed(ear, minX, minY, invSize, s.stats) || invSize == 0 && isEar(ear)) {
			*tris = append(*tris, prev.i, ear.i, next.i)
			s.removeNode(ear)
			ear, stop = next, next
			continue
		}
		ear = next
		if ear == stop {
			s.filteredOut = false
			ear = s.filterPoints(ear, ear)
			if s.filteredOut {
				stop = ear
				continue
			}
			if !cured {
				ear = s.cureLocalIntersections(ear, tris)
				stop, cured = ear, true
				continue
			}
			s.splitEarcut(ear, tris, minX, minY, invSize)
			return
		}
	}
}

// isEar reports whether the convex corner at ear has no other point of the ring inside it.
func isEar(ear *ecNode) bool {
	a, b, c := ear.prev, ear, ear.next
	ax, bx, cx, ay, by, cy := a.x, b.x, c.x, a.y, b.y, c.y
	x0, y0 := math.Min(ax, math.Min(bx, cx)), math.Min(ay, math.Min(by, cy))
	x1, y1 := math.Max(ax, math.Max(bx, cx)), math.Max(ay, math.Max(by, cy))
	for p := c.next; p != a; p = p.next {
		if p.x >= x0 && p.x <= x1 && p.y >= y0 && p.y <= y1 && !(ax == p.x && ay == p.y) &&
			pointInTriangle(ax, ay, bx, by, cx, cy, p.x, p.y) && area(p.prev, p, p.next) >= 0 {
			return false
		}
	}
	return true
}

// isEarHashed is isEar over the z-order list, looking only at points whose z falls in the
// corner's bounding box.
func isEarHashed(ear *ecNode, minX, minY, invSize float64, stats *earcutStats) bool {
	a, b, c := ear.prev, ear, ear.next
	ax, bx, cx, ay, by, cy := a.x, b.x, c.x, a.y, b.y, c.y
	x0, y0 := math.Min(ax, math.Min(bx, cx)), math.Min(ay, math.Min(by, cy))
	x1, y1 := math.Max(ax, math.Max(bx, cx)), math.Max(ay, math.Max(by, cy))
	minZ := zOrder(x0, y0, minX, minY, invSize)
	maxZ := zOrder(x1, y1, minX, minY, invSize)
	inside := func(q *ecNode) bool {
		if stats != nil {
			stats.earChecks++
		}
		return q.x >= x0 && q.x <= x1 && q.y >= y0 && q.y <= y1 && q != c && !(ax == q.x && ay == q.y) &&
			pointInTriangle(ax, ay, bx, by, cx, cy, q.x, q.y) && area(q.prev, q, q.next) >= 0
	}
	// Scan down and up the z-order list at once, then finish whichever side is left. Points near
	// the ear in z order lie near it in the plane, so a point inside the ear turns up early on one
	// side or the other. Upstream v3 scans all of one side first. On the plane rings of KiCad's
	// Jetson ODB++ export that checked 1.55 times as many points per ear, and packing the board took
	// 0.4 s longer (agni 2014). The answer is the same either way.
	p, n := ear.prevZ, ear.nextZ
	for p != nil && p.z >= minZ && n != nil && n.z <= maxZ {
		if inside(p) || inside(n) {
			return false
		}
		p, n = p.prevZ, n.nextZ
	}
	for ; p != nil && p.z >= minZ; p = p.prevZ {
		if inside(p) {
			return false
		}
	}
	for ; n != nil && n.z <= maxZ; n = n.nextZ {
		if inside(n) {
			return false
		}
	}
	return true
}

// cureLocalIntersections removes a small self-intersection by cutting its triangle off.
func (s *earcutState) cureLocalIntersections(start *ecNode, tris *[]int) *ecNode {
	p, cured := start, false
	for {
		a, b := p.prev, p.next.next
		if intersects(a, p, p.next, b, false) && locallyInside(a, b) && locallyInside(b, a) {
			*tris = append(*tris, a.i, p.i, b.i)
			s.removeNode(p)
			s.removeNode(p.next)
			p, start, cured = b, b, true
		}
		p = p.next
		if p == start {
			break
		}
	}
	if cured {
		return s.filterPoints(p, p)
	}
	return p
}

// splitEarcut splits the ring along a valid diagonal and triangulates each half.
func (s *earcutState) splitEarcut(start *ecNode, tris *[]int, minX, minY, invSize float64) {
	a := start
	for {
		for b := a.next.next; b != a.prev; b = b.next {
			if a.i != b.i && isValidDiagonal(a, b) {
				c := s.splitPolygon(a, b)
				a = s.filterPoints(a, a.next)
				c = s.filterPoints(c, c.next)
				s.earcutLinked(a, tris, minX, minY, invSize)
				s.earcutLinked(c, tris, minX, minY, invSize)
				return
			}
		}
		a = a.next
		if a == start {
			return
		}
	}
}

// eliminateHoles bridges each hole into the outer ring, leftmost hole first, and returns one ring.
func (s *earcutState) eliminateHoles(data []float64, holes []int, outer *ecNode, dim int) *ecNode {
	queue := make([]*ecNode, 0, len(holes))
	for i := range holes {
		start := holes[i] * dim
		end := len(data)
		if i < len(holes)-1 {
			end = holes[i+1] * dim
		}
		list := s.linkedList(data, start, end, dim, false)
		if list == nil {
			continue
		}
		if list == list.next {
			list.steiner = true
		}
		queue = append(queue, getLeftmost(list))
	}
	sort.SliceStable(queue, func(i, j int) bool { return compareXYSlope(queue[i], queue[j]) < 0 })

	// The index starts with the outer ring, and each merged hole appends its run.
	n := len(data)/dim + 2*len(holes)
	blocks := (n+ecBlock-1)/ecBlock + len(holes) + 2
	s.blockBBox = slices.Grow(s.blockBBox[:0], 4*blocks)
	s.blockAt = append(slices.Grow(s.blockAt[:0], blocks+1), 0)
	s.blockNodes = slices.Grow(s.blockNodes[:0], n)
	s.indexSegment(outer, outer)

	s.indexActive = true
	for _, h := range queue {
		outer = s.eliminateHole(h, outer)
	}
	s.indexActive = false
	return s.filterPoints(outer, outer)
}

// compareXYSlope orders holes by their leftmost point. Two holes whose leftmost points meet go
// counterclockwise, so each bridges to the point where they meet.
func compareXYSlope(a, b *ecNode) float64 {
	if d := a.x - b.x; d != 0 && !math.IsNaN(d) {
		return d
	}
	if d := a.y - b.y; d != 0 && !math.IsNaN(d) {
		return d
	}
	return (a.next.y-a.y)/(a.next.x-a.x) - (b.next.y-b.y)/(b.next.x-b.x)
}

// eliminateHole joins one hole to the outer ring through a bridge, and indexes the merged run.
func (s *earcutState) eliminateHole(hole, outer *ecNode) *ecNode {
	bridge := s.findHoleBridge(hole, outer)
	if bridge == nil {
		return outer
	}
	bridgeReverse := s.splitPolygon(bridge, hole)
	// In ring order the splice runs bridge, the hole, bridgeReverse, bridge2, then bridge's old
	// next. filterPoints only drops points, so these boxes still cover what is left.
	bridge2 := bridgeReverse.next
	s.indexSegment(bridge, bridge2.next)
	s.filterPoints(bridgeReverse, bridgeReverse.next)
	return s.filterPoints(bridge, bridge.next)
}

// indexSegment indexes the run from head up to stop, or the whole ring when head == stop, as
// blocks of up to ecBlock edges. A block's box covers both ends of every edge in it.
func (s *earcutState) indexSegment(head, stop *ecNode) {
	p := head
	for {
		b := len(s.blockAt) - 1
		minX, minY, maxX, maxY := p.x, p.y, p.x, p.y
		for k := 0; ; {
			c := p.next
			p.block = b
			s.blockNodes = append(s.blockNodes, p)
			minX, maxX = math.Min(minX, c.x), math.Max(maxX, c.x)
			minY, maxY = math.Min(minY, c.y), math.Max(maxY, c.y)
			p = c
			if k++; k >= ecBlock || p == stop {
				break
			}
		}
		s.blockAt = append(s.blockAt, len(s.blockNodes))
		s.blockBBox = append(s.blockBBox, minX, minY, maxX, maxY)
		if p == stop {
			return
		}
	}
}

// growBlock widens head's block to cover tail, when removing the node between them makes the
// edge head to tail, whose far end may lie outside the box.
func (s *earcutState) growBlock(head, tail *ecNode) {
	g := head.block * 4
	if g+3 >= len(s.blockBBox) {
		return
	}
	bb := s.blockBBox[g : g+4]
	bb[0], bb[1] = math.Min(bb[0], tail.x), math.Min(bb[1], tail.y)
	bb[2], bb[3] = math.Max(bb[2], tail.x), math.Max(bb[3], tail.y)
}

// live reports whether p is still in the ring. A removed node keeps its own links.
func live(p *ecNode) bool { return p.prev.next == p }

// nearestCrossing returns the greatest x at or left of hx where an edge of the ring crosses the
// row y = hy, or -Inf when none does. Holes are indexed left to right, so the newest blocks lie
// nearest the hole. Scanning them first finds a near crossing early, and its x rules out the older
// blocks further left without walking them.
func (s *earcutState) nearestCrossing(hx, hy float64) float64 {
	best := math.Inf(-1)
	for b := len(s.blockAt) - 2; b >= 0; b-- {
		bb := s.blockBBox[4*b : 4*b+4]
		if hy < bb[1] || hy > bb[3] || bb[0] > hx || bb[2] <= best {
			continue
		}
		for _, p := range s.blockNodes[s.blockAt[b]:s.blockAt[b+1]] {
			if s.stats != nil {
				s.stats.bridgeWalk++
			}
			if live(p) && hy <= p.y && hy >= p.next.y && p.next.y != p.y {
				if x := p.x + (hy-p.y)*(p.next.x-p.x)/(p.next.y-p.y); x <= hx && x > best {
					best = x
				}
			}
		}
	}
	return best
}

// findHoleBridge finds a vertex of the outer ring that the hole's leftmost point can join with a
// segment crossing nothing (David Eberly's algorithm). Both scans skip each block whose box cannot
// hold a candidate, so a hole walks only the blocks near its row rather than the whole ring.
func (s *earcutState) findHoleBridge(hole, outer *ecNode) *ecNode {
	hx, hy := hole.x, hole.y
	qx := math.Inf(-1)
	var m *ecNode
	if equals(hole, outer) {
		return outer
	}
	// The ray from the hole's leftmost point to the left: the segment it meets nearest the hole
	// gives the candidate, its endpoint with the lesser x, or the vertex the ray meets. This is
	// upstream's scan in upstream's block order, which settles ties and early returns. It skips a
	// block whose box ends left of the nearest crossing, since such a block can neither return
	// early nor hold the winning crossing.
	near := s.nearestCrossing(hx, hy)
	for b := 0; b+1 < len(s.blockAt); b++ {
		bb := s.blockBBox[4*b : 4*b+4]
		if hy < bb[1] || hy > bb[3] || bb[0] > hx || bb[2] <= qx || bb[2] < near {
			continue
		}
		for _, p := range s.blockNodes[s.blockAt[b]:s.blockAt[b+1]] {
			if s.stats != nil {
				s.stats.bridgeWalk++
			}
			if live(p) {
				if equals(hole, p.next) {
					return p.next
				}
				if hy <= p.y && hy >= p.next.y && p.next.y != p.y {
					x := p.x + (hy-p.y)*(p.next.x-p.x)/(p.next.y-p.y)
					if x <= hx && x > qx {
						qx = x
						if p.x < p.next.x {
							m = p
						} else {
							m = p.next
						}
						if x == hx {
							return m // the hole touches the outer segment
						}
					}
				}
			}
		}
	}
	if m == nil {
		return nil
	}

	// A ring point inside the triangle of the hole point, the ray's hit and the candidate blocks
	// the bridge. Among such points take the one at the least angle to the ray.
	mx, my := m.x, m.y
	tminY, tmaxY := math.Min(hy, my), math.Max(hy, my)
	tanMin := math.Inf(1)
	ax, cx := qx, hx
	if hy < my {
		ax, cx = hx, qx
	}
	for b, g := 0, 0; b+1 < len(s.blockAt); b, g = b+1, g+4 {
		bb := s.blockBBox[g : g+4]
		if bb[2] < mx || bb[0] > hx || bb[3] < tminY || bb[1] > tmaxY {
			continue
		}
		for _, p := range s.blockNodes[s.blockAt[b]:s.blockAt[b+1]] {
			if s.stats != nil {
				s.stats.bridgeWalk++
			}
			if live(p) && hx >= p.x && p.x >= mx && hx != p.x && pointInTriangle(ax, hy, mx, my, cx, hy, p.x, p.y) {
				tan := math.Abs(hy-p.y) / (hx - p.x)
				// A hole point on p's horizontal edge, a T-junction, bridges along that edge.
				// locallyInside rejects it as collinear, but the bridge is valid.
				if (locallyInside(p, hole) || (p.y == hy && p.next.y == hy && p.next.x > hx)) &&
					(tan < tanMin || (tan == tanMin && (p.x > m.x || (p.x == m.x && sectorContainsSector(m, p))))) {
					m = p
					tanMin = tan
				}
			}
		}
	}
	return m
}

func sectorContainsSector(m, p *ecNode) bool {
	return area(m.prev, m, p.prev) < 0 && area(p.next, m, m.next) < 0
}

// indexCurve sets each node's z-order value and links the nodes in z order.
func (s *earcutState) indexCurve(start *ecNode, minX, minY, invSize float64) {
	arr := s.sortArr[:0]
	p := start
	for {
		p.z = zOrder(p.x, p.y, minX, minY, invSize)
		arr = append(arr, p)
		if p = p.next; p == start {
			break
		}
	}
	arr = s.sortNodes(arr)
	var prev *ecNode
	for _, node := range arr {
		node.prevZ = prev
		if prev != nil {
			prev.nextZ = node
		}
		prev = node
	}
	prev.nextZ = nil
	clear(arr)
	s.sortArr = arr[:0]
}

// sortNodes sorts nodes by z, keeping equal z in order: an insertion sort for a short ring, and an
// LSD radix sort over 8-bit digits otherwise.
func (s *earcutState) sortNodes(arr []*ecNode) []*ecNode {
	n := len(arr)
	if n <= 32 {
		for i := 1; i < n; i++ {
			node, z := arr[i], arr[i].z
			j := i - 1
			for j >= 0 && arr[j].z > z {
				arr[j+1] = arr[j]
				j--
			}
			arr[j+1] = node
		}
		return arr
	}
	if cap(s.sortBuf) < n {
		s.sortBuf = make([]*ecNode, n)
	}
	src, dst := arr, s.sortBuf[:n]
	var counts [256]int
	for shift := 0; shift < 32; shift += 8 {
		clear(counts[:])
		for _, p := range src {
			counts[(p.z>>shift)&0xff]++
		}
		sum := 0
		for b := range counts {
			counts[b], sum = sum, sum+counts[b]
		}
		for _, p := range src {
			d := (p.z >> shift) & 0xff
			dst[counts[d]] = p
			counts[d]++
		}
		src, dst = dst, src
	}
	clear(s.sortBuf[:n])
	return src // four passes land the result back in arr
}

// zOrder interleaves a point's scaled coordinates into a Morton code.
func zOrder(x0, y0, minX, minY, invSize float64) uint32 {
	x := uint32((x0 - minX) * invSize)
	y := uint32((y0 - minY) * invSize)
	x = (x | (x << 8)) & 0x00FF00FF
	x = (x | (x << 4)) & 0x0F0F0F0F
	x = (x | (x << 2)) & 0x33333333
	x = (x | (x << 1)) & 0x55555555
	y = (y | (y << 8)) & 0x00FF00FF
	y = (y | (y << 4)) & 0x0F0F0F0F
	y = (y | (y << 2)) & 0x33333333
	y = (y | (y << 1)) & 0x55555555
	return x | (y << 1)
}

func getLeftmost(start *ecNode) *ecNode {
	p, leftmost := start, start
	for {
		if p.x < leftmost.x || (p.x == leftmost.x && p.y < leftmost.y) {
			leftmost = p
		}
		if p = p.next; p == start {
			return leftmost
		}
	}
}

func pointInTriangle(ax, ay, bx, by, cx, cy, px, py float64) bool {
	return float64((cx-px)*(ay-py)) >= float64((ax-px)*(cy-py)) &&
		float64((ax-px)*(by-py)) >= float64((bx-px)*(ay-py)) &&
		float64((bx-px)*(cy-py)) >= float64((cx-px)*(by-py))
}

// isValidDiagonal reports whether a diagonal from a to b lies inside the ring and crosses nothing.
func isValidDiagonal(a, b *ecNode) bool {
	zeroLength := equals(a, b) && area(a.prev, a, a.next) > 0 && area(b.prev, b, b.next) > 0
	return a.next.i != b.i && (zeroLength || locallyInside(a, b) && locallyInside(b, a) &&
		(area(a.prev, a, b.prev) != 0 || area(a, b.prev, b) != 0)) &&
		!intersectsPolygon(a, b) && (zeroLength || middleInside(a, b))
}

// area is twice the signed area of the triangle p, q, r. Each product converts to float64 on its
// own, which keeps Go from fusing them into one multiply-add on arm64 (agni 2009). A fused product
// skips a rounding, so a degenerate corner such as a spike between two coincident points measures
// a hair from 0, is not filtered, and the triangulation differs from amd64's and upstream's.
func area(p, q, r *ecNode) float64 {
	return float64((q.y-p.y)*(r.x-q.x)) - float64((q.x-p.x)*(r.y-q.y))
}

func equals(p1, p2 *ecNode) bool { return p1.x == p2.x && p1.y == p2.y }

// intersects reports whether segments p1 q1 and p2 q2 cross. With includeBoundary it also counts
// an end of one lying on the other.
func intersects(p1, q1, p2, q2 *ecNode, includeBoundary bool) bool {
	o1, o2 := area(p1, q1, p2), area(p1, q1, q2)
	o3, o4 := area(p2, q2, p1), area(p2, q2, q1)
	if ((o1 > 0 && o2 < 0) || (o1 < 0 && o2 > 0)) && ((o3 > 0 && o4 < 0) || (o3 < 0 && o4 > 0)) {
		return true
	}
	if !includeBoundary {
		return false
	}
	return o1 == 0 && onSegment(p1, p2, q1) || o2 == 0 && onSegment(p1, q2, q1) ||
		o3 == 0 && onSegment(p2, p1, q2) || o4 == 0 && onSegment(p2, q1, q2)
}

func onSegment(p, q, r *ecNode) bool {
	return q.x <= math.Max(p.x, r.x) && q.x >= math.Min(p.x, r.x) && q.y <= math.Max(p.y, r.y) && q.y >= math.Min(p.y, r.y)
}

// intersectsPolygon reports whether the diagonal a, b crosses an edge of the ring. An edge whose
// box misses the diagonal's box is skipped without the orientation tests.
func intersectsPolygon(a, b *ecNode) bool {
	minX, maxX := math.Min(a.x, b.x), math.Max(a.x, b.x)
	minY, maxY := math.Min(a.y, b.y), math.Max(a.y, b.y)
	p := a
	for {
		n := p.next
		if !((p.x > maxX && n.x > maxX) || (p.x < minX && n.x < minX) ||
			(p.y > maxY && n.y > maxY) || (p.y < minY && n.y < minY)) &&
			p.i != a.i && n.i != a.i && p.i != b.i && n.i != b.i && intersects(p, n, a, b, true) {
			return true
		}
		if p = n; p == a {
			return false
		}
	}
}

func locallyInside(a, b *ecNode) bool {
	if area(a.prev, a, a.next) < 0 {
		return area(a, b, a.next) >= 0 && area(a, a.prev, b) >= 0
	}
	return area(a, b, a.prev) < 0 || area(a, a.next, b) < 0
}

// middleInside reports whether the middle of the diagonal a, b is inside the ring.
func middleInside(a, b *ecNode) bool {
	p := a
	inside := false
	px, py := (a.x+b.x)/2, (a.y+b.y)/2
	for {
		n := p.next
		if (p.y > py) != (n.y > py) && px < (n.x-p.x)*(py-p.y)/(n.y-p.y)+p.x {
			inside = !inside
		}
		if p = n; p == a {
			return inside
		}
	}
}

// splitPolygon links a to b with a bridge, splitting the ring in two or joining a hole to it.
func (s *earcutState) splitPolygon(a, b *ecNode) *ecNode {
	a2 := s.pool.node(a.i, a.x, a.y)
	b2 := s.pool.node(b.i, b.x, b.y)
	an, bp := a.next, b.prev
	a.next = b
	b.prev = a
	a2.next = an
	an.prev = a2
	b2.next = a2
	a2.prev = b2
	bp.next = b2
	b2.prev = bp
	return b2
}

func (s *earcutState) insertNode(i int, x, y float64, last *ecNode) *ecNode {
	p := s.pool.node(i, x, y)
	if last == nil {
		p.prev = p
		p.next = p
	} else {
		p.next = last.next
		p.prev = last
		last.next.prev = p
		last.next = p
	}
	return p
}

// removeNode takes p out of the ring and the z-order list, and keeps the hole-bridge index's box
// covering the edge that replaces it.
func (s *earcutState) removeNode(p *ecNode) {
	unlink(p)
	if s.indexActive {
		s.growBlock(p.prev, p.next)
	}
}

func unlink(p *ecNode) {
	p.next.prev = p.prev
	p.prev.next = p.next
	if p.prevZ != nil {
		p.prevZ.nextZ = p.nextZ
	}
	if p.nextZ != nil {
		p.nextZ.prevZ = p.prevZ
	}
}

func signedArea(data []float64, start, end, dim int) float64 {
	sum := 0.0
	for i, j := start, end-dim; i < end; i += dim {
		sum += float64((data[j] - data[i]) * (data[i+1] + data[j+1]))
		j = i
	}
	return sum
}
