package formats

import (
	"testing"
	"testing/fstest"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

func boardRulesOf(d *ir.Design) []string {
	var got []string
	for _, c := range d.GetConstraints() {
		if c.GetKind() == "board_rules" {
			got = append(got, c.GetParams()["min_clearance"])
		}
	}
	return got
}

// A KiCad board companion's project reaches a design from another format, and only that case (agni
// issue 1107). A design that already declares board rules or net classes keeps its own, a board in
// another format brings nothing, and a board with no project leaves the design as read.
func TestAnnotateFromBoardProject(t *testing.T) {
	l := &Loader{FS: fstest.MapFS{
		"board.kicad_pro": {Data: []byte(`{"board": {"design_settings": {"rules": {"min_clearance": 0.05}}}}`)},
	}}
	cases := []struct {
		name   string
		design *ir.Design
		board  string
		want   []string
	}{
		{"an EDIF design takes the board's minimum", &ir.Design{}, "board.kicad_pcb", []string{"0.05"}},
		{"a design's own board rules win", &ir.Design{Constraints: []*ir.Constraint{{Kind: "board_rules", Params: map[string]string{"min_clearance": "0.2"}}}}, "board.kicad_pcb", []string{"0.2"}},
		{"a design's own net classes win", &ir.Design{Nets: []*ir.Net{{Name: "A", NetClasses: []string{"Power"}}}}, "board.kicad_pcb", nil},
		{"a board in another format brings nothing", &ir.Design{}, "board.xml", nil},
		{"a board with no project brings nothing", &ir.Design{}, "other.kicad_pcb", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l.AnnotateFromBoardProject(c.design, c.board)
			if got := boardRulesOf(c.design); len(got) != len(c.want) || (len(got) > 0 && got[0] != c.want[0]) {
				t.Errorf("min_clearance = %v, want %v", got, c.want)
			}
		})
	}
}
