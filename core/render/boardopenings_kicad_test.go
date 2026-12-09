package render

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
	"github.com/panyam/agni/readers/ipc2581"
	"github.com/panyam/agni/readers/kicad"
	"github.com/panyam/agni/readers/odb"
)

// kicadWindow is one window in a kicadmask oracle (hack/kicad_mask_oracle.sh): a pad's opening on a
// mask or paste layer as kicad-cli plots it, its centre and the box around it, in mm.
type kicadWindow struct {
	layer      string
	x, y, w, h float64
	// turn is an agni window's angle on the board. The oracle's rows leave it 0.
	turn float64
}

func readKiCadWindows(t *testing.T, path string) []kicadWindow {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []kicadWindow
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		c := strings.Split(line, "\t")
		if len(c) != 6 || c[0] != "window" {
			t.Fatalf("%s: unreadable row %q", path, line)
		}
		w := kicadWindow{layer: c[1]}
		for i, p := range []*float64{&w.x, &w.y, &w.w, &w.h} {
			v, err := strconv.ParseFloat(c[i+2], 64)
			if err != nil {
				t.Fatalf("%s: row %q: %v", path, line, err)
			}
			*p = v
		}
		out = append(out, w)
	}
	return out
}

// agniWindows is each of agni's pad windows as kicadWindow: its centre, and the box around its shape
// worked out from the shape's word, size, corner radius and turn. The box is the curve's own, not the
// drawn polygon's, so the comparison holds the margins and shapes to KiCad's to a micrometre.
func agniWindows(b *geom.BoardGeometry) []kicadWindow {
	per := BoardUnitsPerMm(b)
	var out []kicadWindow
	for _, o := range padOpenings(b) {
		x, y := padWorld(o.pl, o.pad)
		turn := geomath.PadAngle(o.pl, o.pad)
		w, h := shapeBox(o.pad, turn)
		out = append(out, kicadWindow{o.layer, float64(x) / per, float64(y) / per, w / per, h / per, turn})
	}
	return out
}

// shapeBox is the width and height of the box around a pad's shape turned deg degrees: a rect of the
// pad's size less its corner radius on each side, turned, grown by the radius.
func shapeBox(pad *geom.Pad, deg float64) (float64, float64) {
	w, h := float64(pad.GetSize().GetX()), float64(pad.GetSize().GetY())
	r := 0.0
	switch pad.GetShape() {
	case "circle":
		return w, w
	case "oval":
		r = math.Min(w, h) / 2
	case "roundrect":
		r = geomath.RoundRadius("roundrect", w, h, pad.RoundRatio)
	}
	a := deg * math.Pi / 180
	c, s := math.Abs(math.Cos(a)), math.Abs(math.Sin(a))
	iw, ih := w-2*r, h-2*r
	return iw*c + ih*s + 2*r, iw*s + ih*c + 2*r
}

// windowTolMm is how far a window's centre or size may differ from KiCad's. The oracle states a
// nanometre, and agni's board units are nanometres too.
const windowTolMm = 0.001

// windowErrors holds agni's windows to an oracle's, both ways. Each KiCad window needs an agni window
// on its layer centred within windowTolMm and as large within it, and each agni window needs a KiCad
// one, so a window agni draws and KiCad does not plot fails too.
func windowErrors(oracle, drawn []kicadWindow) []string {
	return windowErrorsSized(oracle, drawn, nil)
}

// windowErrorsSized is windowErrors, with sized saying which agni windows are held to KiCad's size
// as well as its centre. A nil sized holds every one.
func windowErrorsSized(oracle, drawn []kicadWindow, sized func(kicadWindow) bool) []string {
	var errs []string
	match := func(want kicadWindow, in []kicadWindow) *kicadWindow {
		for i := range in {
			g := &in[i]
			if g.layer == want.layer && math.Abs(g.x-want.x) <= windowTolMm && math.Abs(g.y-want.y) <= windowTolMm {
				return g
			}
		}
		return nil
	}
	for _, k := range oracle {
		g := match(k, drawn)
		if g == nil {
			errs = append(errs, fmt.Sprintf("KiCad's %s window at (%.3f, %.3f) has no agni window", k.layer, k.x, k.y))
			continue
		}
		if (sized == nil || sized(*g)) && (math.Abs(g.w-k.w) > windowTolMm || math.Abs(g.h-k.h) > windowTolMm) {
			errs = append(errs, fmt.Sprintf("%s window at (%.3f, %.3f) is %.3f x %.3f mm, KiCad's %.3f x %.3f", k.layer, k.x, k.y, g.w, g.h, k.w, k.h))
		}
	}
	for _, g := range drawn {
		if match(g, oracle) == nil {
			errs = append(errs, fmt.Sprintf("agni's %s window at (%.3f, %.3f) is not in KiCad's plot", g.layer, g.x, g.y))
		}
	}
	sort.Strings(errs)
	return errs
}

func holdWindowsToKiCad(t *testing.T, b *geom.BoardGeometry, oraclePath string, want int) {
	t.Helper()
	holdWindowsToKiCadSized(t, b, oraclePath, want, nil)
}

func holdWindowsToKiCadSized(t *testing.T, b *geom.BoardGeometry, oraclePath string, want int, sized func(kicadWindow) bool) {
	t.Helper()
	oracle := readKiCadWindows(t, oraclePath)
	if len(oracle) < want {
		t.Fatalf("%s holds %d windows, want at least %d; regenerate it with hack/kicad_mask_oracle.sh", oraclePath, len(oracle), want)
	}
	drawn := agniWindows(b)
	errs := windowErrorsSized(oracle, drawn, sized)
	for i, e := range errs {
		if i == 20 {
			t.Errorf("... and %d more", len(errs)-i)
			break
		}
		t.Error(e)
	}
	if len(drawn) != len(oracle) {
		t.Errorf("agni draws %d windows, KiCad plots %d", len(drawn), len(oracle))
	}
}

// TestPadWindowsSitWhereKiCadPlotsThem holds each pad's mask and paste windows on a fixture with
// board, footprint and pad margins, turned pads and a back part to kicad-cli's own Gerber plot of the
// same board (agni issue 2226).
func TestPadWindowsSitWhereKiCadPlotsThem(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "openings.kicad_pcb"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	b, err := kicad.ReadBoardGeometry(f, "openings.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	holdWindowsToKiCad(t, b, filepath.Join("testdata", "openings.kicadmask.tsv"), 24)
}

// TestGlasgowPadWindowsSitWhereKiCadPlotsThem holds Glasgow revC3's windows, its U1's four paste-only
// windows among them, to kicad-cli's plot (agni issue 2226).
func TestGlasgowPadWindowsSitWhereKiCadPlotsThem(t *testing.T) {
	holdWindowsToKiCad(t, glasgowBoard(t), filepath.Join("testdata", "glasgow.kicadmask.tsv"), 2000)
}

// TestGlasgowODBWindowsSitWhereKiCadPlotsThem reads Glasgow revC3 from the ODB++ job kicad-cli
// exports, and holds the windows its mask and paste layers draw to kicad-cli's Gerber plot of the
// same board (agni issue 2231).
func TestGlasgowODBWindowsSitWhereKiCadPlotsThem(t *testing.T) {
	b := readSplitBoard(t, filepath.Join("..", "..", "tools", "samples", "odb", "kicad", "glasgow-revC3.odb.tgz"))
	holdWindowsToKiCad(t, b, filepath.Join("testdata", "glasgow.kicadmask.tsv"), 2000)
}

// TestIPC2581WindowsSitWhereKiCadPlotsThem reads the openings fixture from the IPC-2581 file
// kicad-cli exports, and holds its windows to kicad-cli's Gerber plot of the same board (agni issue
// 2231). Each window sits where KiCad plots it. Its size is held at a right-angle turn only. KiCad's
// IPC-2581 export writes a rect pad's grown window as a square-cornered rect, and its Gerber rounds
// the corners. Turned to 45 degrees, the two shapes' boxes differ, and agni draws the file's.
func TestIPC2581WindowsSitWhereKiCadPlotsThem(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "openings.ipc2581.xml"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	b, err := ipc2581.ReadBoardGeometry(f, "openings.ipc2581.xml")
	if err != nil {
		t.Fatal(err)
	}
	rightAngle := func(w kicadWindow) bool { return math.Mod(math.Abs(w.turn), 90) < 0.01 }
	holdWindowsToKiCadSized(t, b, filepath.Join("testdata", "openings.kicadmask.tsv"), 24, rightAngle)
	sized := 0
	for _, w := range agniWindows(b) {
		if rightAngle(w) {
			sized++
		}
	}
	if sized < 16 {
		t.Errorf("%d windows sit at a right angle and are held to KiCad's size, want at least 16", sized)
	}
	// U2 turns 45 degrees, and its pin 1's mask window is the file's RECT_20, 2.2 by 1.2 mm.
	for _, pl := range b.GetPlacements() {
		if pl.GetRefDes() != "U2" {
			continue
		}
		for _, o := range pl.GetOpenings() {
			if o.GetNumber() == "1" && o.GetLayers()[0] == "F.Mask" {
				if o.GetShape() != "rect" || o.GetSize().GetX() != 2_200_000 || o.GetSize().GetY() != 1_200_000 {
					t.Errorf("U2.1's F.Mask window is %s %v, want the file's rect 2200000 x 1200000", o.GetShape(), o.GetSize())
				}
				return
			}
		}
	}
	t.Error("U2.1 has no F.Mask opening")
}

// TestViaWindowsSitWhereKiCadPlotsThem holds the windows of a board's untented vias to kicad-cli's
// plot (agni issue 2231). The board tents its front alone. One via takes that, one opens its front
// and tents its back, and one opens both, each grown by the board's 0.05 mm mask clearance.
func TestViaWindowsSitWhereKiCadPlotsThem(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "vias.kicad_pcb"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	b, err := kicad.ReadBoardGeometry(f, "vias.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	holdWindowsToKiCad(t, b, filepath.Join("testdata", "vias.kicadmask.tsv"), 4)
}

// TestViaWindowsFromKiCadsExportsSitWhereKiCadPlotsThem reads the vias board from the IPC-2581 file
// and the ODB++ job kicad-cli exports, and holds each untented via's window to kicad-cli's plot by
// its layer and centre (agni issue 2231). Both exports write the window at the via's own 0.8 mm,
// leaving out the 0.05 mm mask clearance the plot adds, so each window is held to the file's size.
func TestViaWindowsFromKiCadsExportsSitWhereKiCadPlotsThem(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "vias.ipc2581.xml"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ipc, err := ipc2581.ReadBoardGeometry(f, "vias.ipc2581.xml")
	if err != nil {
		t.Fatal(err)
	}
	job, err := odb.ReadBoardGeometry(os.DirFS(filepath.Join("testdata", "vias.odb")), "vias.odb")
	if err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string]*geom.BoardGeometry{"IPC-2581": ipc, "ODB++": job} {
		t.Run(name, func(t *testing.T) {
			holdWindowsToKiCadSized(t, b, filepath.Join("testdata", "vias.kicadmask.tsv"), 4, func(kicadWindow) bool { return false })
			drawn := agniWindows(b)
			if len(drawn) != 4 {
				t.Fatalf("drew %d via windows, want 4", len(drawn))
			}
			for _, w := range drawn {
				if math.Abs(w.w-0.8) > windowTolMm || math.Abs(w.h-0.8) > windowTolMm {
					t.Errorf("%s window at (%.3f, %.3f) is %.3f x %.3f mm, want the file's 0.800", w.layer, w.x, w.y, w.w, w.h)
				}
			}
		})
	}
}
