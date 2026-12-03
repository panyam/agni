package altium

import "testing"

// A fill turns about its middle (agni issue 2105). A 4 by 2 rectangle turned 90 degrees stands 2 wide
// and 4 tall on the same middle, as Altium draws it.
func TestAFillTurnsAboutItsMiddle(t *testing.T) {
	b := &boardBuilder{}
	got := b.fillCorners(fill{x1: 0, y1: 0, x2: 40000, y2: 20000, rot: 90})
	var x0, y0, x1, y1 int64 = 1 << 62, 1 << 62, -1 << 62, -1 << 62
	for _, p := range got {
		x0, y0, x1, y1 = min(x0, p.GetX()), min(y0, p.GetY()), max(x1, p.GetX()), max(y1, p.GetY())
	}
	if len(got) != 4 || x0 != nm(10000) || x1 != nm(30000) || y0 != nm(-10000) || y1 != nm(30000) {
		t.Errorf("corners %v span (%d, %d) to (%d, %d), want (%d, %d) to (%d, %d)", got, x0, y0, x1, y1, nm(10000), nm(-10000), nm(30000), nm(30000))
	}
}
