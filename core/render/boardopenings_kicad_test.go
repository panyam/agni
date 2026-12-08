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
	"github.com/panyam/agni/readers/kicad"
)

// kicadWindow is one window in a kicadmask oracle (hack/kicad_mask_oracle.sh): a pad's opening on a
// mask or paste layer as kicad-cli plots it, its centre and the box around it, in mm.
type kicadWindow struct {
	layer      string
	x, y, w, h float64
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
		w, h := shapeBox(o.pad, geomath.PadAngle(o.pl, o.pad))
		out = append(out, kicadWindow{o.layer, float64(x) / per, float64(y) / per, w / per, h / per})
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
		if math.Abs(g.w-k.w) > windowTolMm || math.Abs(g.h-k.h) > windowTolMm {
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
	oracle := readKiCadWindows(t, oraclePath)
	if len(oracle) < want {
		t.Fatalf("%s holds %d windows, want at least %d; regenerate it with hack/kicad_mask_oracle.sh", oraclePath, len(oracle), want)
	}
	drawn := agniWindows(b)
	errs := windowErrors(oracle, drawn)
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
