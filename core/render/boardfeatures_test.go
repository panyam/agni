package render

import (
	"math"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

const nmPerMm = 1_000_000 // board units are nanometres here

func featureBoard() *geom.BoardGeometry {
	pt := func(x, y float64) *geom.Point { return &geom.Point{X: int64(x * nmPerMm), Y: int64(y * nmPerMm)} }
	square := func(x0, y0, side float64) *geom.Polyline {
		return &geom.Polyline{Points: []*geom.Point{pt(x0, y0), pt(x0+side, y0), pt(x0+side, y0+side), pt(x0, y0+side)}}
	}
	r := math.Sqrt2 / 2
	return &geom.BoardGeometry{
		Nets: []*geom.NetCopper{{
			Net: "N1",
			Segments: []*geom.TrackSegment{
				{A: pt(0, 0), B: pt(3, 4), Width: 200_000, Layer: "F.Cu"},
				// A quarter circle of radius 1 mm about the origin. Its mid point rounds to whole nanometres, so
				// the centre and the radius come out within a few nanometres.
				{A: pt(1, 0), Mid: pt(r, r), B: pt(0, 1), Width: 150_000, Layer: "B.Cu"},
			},
			Vias:   []*geom.Via{{At: pt(5, 5), Size: 600_000, Drill: 300_000, LayerFrom: "F.Cu", LayerTo: "B.Cu"}},
			Shapes: []*geom.CopperShape{{Layer: "B.Cu", Outline: square(20, 0, 10), Holes: []*geom.Polyline{square(22, 2, 2)}}},
		}},
		Placements: []*geom.ComponentPlacement{{
			RefDes: "J1", At: pt(40, 0),
			Pads: []*geom.Pad{
				{Number: "1", At: pt(0, 0), Size: &geom.Point{X: 1_700_000, Y: 1_700_000}, Shape: "circle", Layers: []string{"*.Cu"}, Drill: 1_000_000, Net: "N1"},
				{Number: "2", At: pt(5, 0), Size: &geom.Point{X: 1_000_000, Y: 500_000}, Shape: "rect", Layers: []string{"F.Cu"}, Net: "N1"},
			},
		}},
	}
}

func featuresByKind(fs []*geom.BoardFeature) map[geom.BoardFeature_Kind][]*geom.BoardFeature {
	out := map[geom.BoardFeature_Kind][]*geom.BoardFeature{}
	for _, f := range fs {
		out[f.GetKind()] = append(out[f.GetKind()], f)
	}
	return out
}

// Each feature carries the numbers the measuring tool reads, worked out from the board by hand
// (agni issue 2027).
func TestBoardFeaturesCarryWhatTheMeasuringToolReads(t *testing.T) {
	by := featuresByKind(BoardFeatures(featureBoard()))
	near := func(name string, got, want, tol float64) {
		t.Helper()
		if math.Abs(got-want) > tol {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
	if len(by[geom.BoardFeature_KIND_TRACK]) != 1 || len(by[geom.BoardFeature_KIND_ARC]) != 1 || len(by[geom.BoardFeature_KIND_VIA]) != 1 || len(by[geom.BoardFeature_KIND_PAD]) != 2 || len(by[geom.BoardFeature_KIND_POUR]) != 1 {
		t.Fatalf("features by kind %v, want a track, an arc, a via, two pads and a pour", by)
	}
	track := by[geom.BoardFeature_KIND_TRACK][0]
	near("track width", float64(track.GetWidth()), 0.2*nmPerMm, 0)
	near("track length", track.GetLength(), 5*nmPerMm, 1)
	if track.GetLayer() != "F.Cu" || track.GetNet() != "N1" {
		t.Errorf("track on %q net %q, want F.Cu and N1", track.GetLayer(), track.GetNet())
	}
	arc := by[geom.BoardFeature_KIND_ARC][0]
	near("arc radius", arc.GetRadius(), 1*nmPerMm, 10)
	near("arc length", arc.GetLength(), math.Pi/2*nmPerMm, 0.01*nmPerMm)
	near("arc centre x", float64(arc.GetCx()), 0, 10)
	near("arc centre y", float64(arc.GetCy()), 0, 10)
	via := by[geom.BoardFeature_KIND_VIA][0]
	if via.GetLayer() != "Through" || via.GetDrill() != 300_000 || via.GetFromLayer() != "F.Cu" || via.GetToLayer() != "B.Cu" || len(via.GetLands()) != 2 {
		t.Errorf("via on %q drill %d span %s-%s lands %v, want Through, 0.3 nmPerMm, F.Cu-B.Cu and two lands", via.GetLayer(), via.GetDrill(), via.GetFromLayer(), via.GetToLayer(), via.GetLands())
	}
	for _, f := range by[geom.BoardFeature_KIND_PAD] {
		switch f.GetPin() {
		case "1":
			if f.GetLayer() != "Through" || f.GetDrill() != 1_000_000 || f.GetAx() != 40*nmPerMm || f.GetRefDes() != "J1" {
				t.Errorf("pad J1.1 on %q drill %d at %d, want Through, 1 nmPerMm and x 40 nmPerMm", f.GetLayer(), f.GetDrill(), f.GetAx())
			}
		case "2":
			if f.GetLayer() != "F.Cu" || f.GetSizeX() != 1_000_000 || f.GetSizeY() != 500_000 || f.GetShape() != "rect" || f.GetAx() != 45*nmPerMm {
				t.Errorf("pad J1.2 on %q size %dx%d %q at %d, want F.Cu, 1 x 0.5 nmPerMm rect and x 45 nmPerMm", f.GetLayer(), f.GetSizeX(), f.GetSizeY(), f.GetShape(), f.GetAx())
			}
		}
	}
	pour := by[geom.BoardFeature_KIND_POUR][0]
	near("pour area", pour.GetArea(), 96*nmPerMm*nmPerMm, 1)
	if pour.GetPour() == nil || pour.GetLayer() != "B.Cu" {
		t.Errorf("pour on %q with outline %v, want B.Cu and its shape", pour.GetLayer(), pour.GetPour() != nil)
	}
}

// The Jetson cut's features hold its file's numbers: its via at (213.8, 76.2) with a 0.45 nmPerMm pad
// and a 0.1 nmPerMm drill.
func TestTheJetsonCutsFeaturesHoldItsFile(t *testing.T) {
	b := readSplitBoard(t, splitBoards[0])
	by := featuresByKind(BoardFeatures(b))
	if len(by[geom.BoardFeature_KIND_TRACK]) < 100 || len(by[geom.BoardFeature_KIND_VIA]) < 100 || len(by[geom.BoardFeature_KIND_PAD]) < 20 {
		t.Fatalf("the cut has %d tracks, %d vias and %d pads, want hundreds and dozens", len(by[geom.BoardFeature_KIND_TRACK]), len(by[geom.BoardFeature_KIND_VIA]), len(by[geom.BoardFeature_KIND_PAD]))
	}
	found := false
	for _, v := range by[geom.BoardFeature_KIND_VIA] {
		if v.GetAx() == 213_800_000 && math.Abs(float64(v.GetAy())) == 76_200_000 {
			found = true
			if v.GetDrill() != 100_000 || v.GetSizeX() != 450_000 {
				t.Errorf("the via at (213.8, 76.2) has drill %d and pad %d, want 0.1 and 0.45 nmPerMm", v.GetDrill(), v.GetSizeX())
			}
		}
	}
	if !found {
		t.Error("no via at (213.8, 76.2)")
	}
}
