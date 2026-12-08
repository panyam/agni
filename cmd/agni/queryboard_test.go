package main

import (
	"strings"
	"testing"
)

// agni query on a design folder reads the folder's declared board for a query that reaches the board
// only through a Go predicate (agni issue 2227). R120 sits beside R119 on Jetson's cut.
func TestQueryOnADesignFolderAnswersBoardPredicates(t *testing.T) {
	freshWorkspace(t)
	const design = "../../examples/cross-probe-project/boards/jetson-cut"
	for _, q := range []string{
		`board.part_distance("R119", ?p, ?c, ?g) => ?p, ?c`,
		`board.footprint_size("R119", ?l, ?w) => ?l, ?w`,
	} {
		out, err := runAgni(t, "query", design, q)
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		if strings.Contains(out, "no results") || !strings.Contains(out, "result(s)") {
			t.Errorf("%s answered nothing:\n%s", q, out)
		}
	}
	if out, _ := runAgni(t, "query", design, `board.part_distance("R119", ?p, ?c, ?g) => ?p`); !strings.Contains(out, "R120") {
		t.Errorf("R119's neighbours leave out R120:\n%s", out)
	}
}
