package kicad

import (
	"bytes"
	"testing"
)

// KiCad 9.0 writes each pad's teardrops as (curved_edges no)filter_ratio 0.9), one '(' short, and
// KiCad reads the board (agni issue 681). The reader reads it as KiCad does, every part and net
// intact, and the board's read notes say how many settings it read that way.
func TestKiCad9TeardropsWithoutTheirParenRead(t *testing.T) {
	bothBoardReads(t, func(t *testing.T) {
		src := readFixture(t, "board_teardrops_k9.kicad_pcb")
		d, err := Read(bytes.NewReader(src), "k9.kicad_pcb")
		if err != nil {
			t.Fatalf("netlist read: %v", err)
		}
		if len(d.GetComponents()) != 2 {
			t.Errorf("read %d parts, want R1 and C1", len(d.GetComponents()))
		}
		pins := map[string]int{}
		for _, n := range d.GetNets() {
			pins[n.GetName()] = len(n.GetConnections())
		}
		if pins["VCC"] != 2 || pins["GND"] != 1 {
			t.Errorf("pins per net %v, want VCC 2 and GND 1", pins)
		}
		g, err := ReadBoardGeometry(bytes.NewReader(src), "k9.kicad_pcb")
		if err != nil {
			t.Fatalf("board read: %v", err)
		}
		if len(g.GetPlacements()) != 2 {
			t.Errorf("placed %d parts, want 2", len(g.GetPlacements()))
		}
		var notes []string
		for _, n := range g.GetReadNotes() {
			if n.GetField() == "teardrops" {
				notes = append(notes, n.GetValue())
			}
		}
		if len(notes) != 1 || notes[0] != "2" {
			t.Errorf("teardrops read notes %v, want one counting 2 settings", notes)
		}
	})
}
