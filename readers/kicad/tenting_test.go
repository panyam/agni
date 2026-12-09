package kicad

import (
	"strings"
	"testing"
)

// A board's tenting reads from each way KiCad has written it (agni issue 2231). KiCad 10 writes yes or
// no per side, KiCad 9 lists the tented sides, and KiCad 8 and before set the plot option viasonmask,
// as KiCad 10 reads such a file. A via's own tenting overrides the board's per side.
func TestTentingReadsEveryKiCadSpelling(t *testing.T) {
	cases := []struct {
		setup       string
		via         string
		front, back bool
	}{
		{`(setup (tenting (front yes) (back no)))`, ``, true, false},
		{`(setup (tenting front))`, ``, true, false},
		{`(setup (tenting front back))`, ``, true, true},
		{`(setup (pcbplotparams (viasonmask true)))`, ``, false, false},
		{`(setup (pcbplotparams (viasonmask false)))`, ``, true, true},
		{`(setup)`, ``, true, true},
		{`(setup (tenting (front yes) (back no)))`, `(tenting (front no))`, false, false},
		{`(setup (tenting (front yes) (back no)))`, `(tenting (back yes))`, true, true},
	}
	for _, c := range cases {
		setup, err := parse(strings.NewReader(c.setup))
		if err != nil {
			t.Fatal(err)
		}
		got := boardTenting(setup)
		if c.via != "" {
			v, err := parse(strings.NewReader(c.via))
			if err != nil {
				t.Fatal(err)
			}
			got = got.over(v)
		}
		if got.front != c.front || got.back != c.back {
			t.Errorf("%s %s tents front %v and back %v, want %v and %v", c.setup, c.via, got.front, got.back, c.front, c.back)
		}
	}
}
