package formats

import (
	"bufio"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestAltiumCopperFillsMatchTheASCIISave holds the OSP carrier's copper fills to the ASCII save
// Altium wrote of the same board (agni issue 2105). Each Fill record on BOTTOM is a four-corner
// copper shape on B.Cu, in the net its NET index names among the save's Net records, with the
// record's corners.
func TestAltiumCopperFillsMatchTheASCIISave(t *testing.T) {
	const pcb = "../../tools/samples/altium/osp-carrier-v8/OSP_Carrier_V8.PcbDoc"
	ascii, _ := filepath.Glob(filepath.Join(filepath.Dir(pcb), "Outputs", "Assembly", "*.PcbDoc"))
	if len(ascii) != 1 {
		t.Fatalf("%s: %d ASCII saves, want 1; run `make samples-oracle`", pcb, len(ascii))
	}
	board := asciiBoard(t, ascii[0])
	ox, oy := mils(t, board["ORIGINX"]), mils(t, board["ORIGINY"])
	um := func(nm int64) int64 { return int64(math.Round(float64(nm) / 1000)) }
	type copperFill struct {
		net            string
		x0, y0, x1, y1 int64 // um
	}
	f, err := os.Open(ascii[0])
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	var nets []string
	type raw struct {
		net            string
		x0, y0, x1, y1 int64
	}
	var raws []raw
	for sc.Scan() {
		line := sc.Text()
		isNet, isFill := strings.HasPrefix(line, "|RECORD=Net|"), strings.HasPrefix(line, "|RECORD=Fill|")
		if !isNet && !isFill {
			continue
		}
		rec := map[string]string{}
		for _, kv := range strings.Split(line, "|") {
			if k, v, ok := strings.Cut(kv, "="); ok {
				if _, seen := rec[k]; !seen {
					rec[k] = v
				}
			}
		}
		if isNet {
			nets = append(nets, rec["NAME"])
			continue
		}
		if rec["LAYER"] != "BOTTOM" {
			continue
		}
		raws = append(raws, raw{rec["NET"], um(mils(t, rec["X1"]) - ox), um(mils(t, rec["Y1"]) - oy), um(mils(t, rec["X2"]) - ox), um(mils(t, rec["Y2"]) - oy)})
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if len(raws) != 5 {
		t.Fatalf("the ASCII save has %d copper fills on BOTTOM, want the carrier's 5", len(raws))
	}
	want := map[copperFill]int{}
	for _, r := range raws {
		i, err := strconv.Atoi(r.net)
		if err != nil || i < 0 || i >= len(nets) {
			t.Fatalf("fill NET=%q names no Net record of the save's %d", r.net, len(nets))
		}
		want[copperFill{nets[i], min(r.x0, r.x1), min(r.y0, r.y1), max(r.x0, r.x1), max(r.y0, r.y1)}]++
	}

	_, g := readBoth(t, pcb)
	for _, nc := range g.GetNets() {
		for _, sh := range nc.GetShapes() {
			pts := sh.GetOutline().GetPoints()
			if sh.GetLayer() != "B.Cu" || len(pts) != 4 || len(sh.GetHoles()) > 0 {
				continue
			}
			x0, y0, x1, y1 := pts[0].GetX(), pts[0].GetY(), pts[0].GetX(), pts[0].GetY()
			for _, p := range pts {
				x0, y0, x1, y1 = min(x0, p.GetX()), min(y0, p.GetY()), max(x1, p.GetX()), max(y1, p.GetY())
			}
			k := copperFill{nc.GetNet(), um(x0), um(y0), um(x1), um(y1)}
			if want[k] > 0 {
				want[k]--
			}
		}
	}
	for k, n := range want {
		if n > 0 {
			t.Errorf("no copper shape on B.Cu in net %q spans (%d, %d) to (%d, %d) um, as an ASCII fill does", k.net, k.x0, k.y0, k.x1, k.y1)
		}
	}
}
