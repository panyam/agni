package check

import (
	"context"
	"errors"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// viewBoard has three nets in an order that is not alphabetical, a zone, and one placement.
func viewBoard() *geom.BoardGeometry {
	seg := func(layer string) *geom.TrackSegment {
		return &geom.TrackSegment{A: &geom.Point{}, B: &geom.Point{X: 1000}, Width: 100, Layer: layer}
	}
	return &geom.BoardGeometry{UnitNm: 1,
		Nets: []*geom.NetCopper{
			{Net: "VBUS", Segments: []*geom.TrackSegment{seg("F.Cu")}},
			{Net: "GND", Segments: []*geom.TrackSegment{seg("B.Cu")}},
			{Net: "CLK", Segments: []*geom.TrackSegment{seg("F.Cu"), seg("In1.Cu")}},
		},
		Zones:      []*geom.Zone{{Net: "GND", Layer: "B.Cu", Outline: &geom.Polyline{Points: []*geom.Point{{}, {X: 10}, {X: 10, Y: 10}}}}},
		Placements: []*geom.ComponentPlacement{{RefDes: "U1"}},
	}
}

func TestTheBoardListsNetsInTheBoardsOrder(t *testing.T) {
	b := NewModel(&ir.Design{}, WithBoard(viewBoard())).Board()
	ctx := context.Background()
	names, err := b.NetNames(ctx)
	if got := strings.Join(names, " "); err != nil || got != "VBUS GND CLK" {
		t.Errorf("NetNames = %q, %v, want the board's order VBUS GND CLK", got, err)
	}
	all, err := b.Nets(ctx)
	if err != nil || len(all) != 3 || all[0].Net != "VBUS" || all[2].Net != "CLK" {
		t.Errorf("Nets = %+v, %v, want every net in the board's order", all, err)
	}
	n, ok, err := b.Net(ctx, "CLK")
	if err != nil || !ok || len(n.Segments) != 2 {
		t.Errorf("Net(CLK) = %+v, %v, %v, want its two segments", n, ok, err)
	}
	if _, ok, err := b.Net(ctx, "NOPE"); ok || err != nil {
		t.Errorf("Net(NOPE) = %v, %v, want not ok and no error", ok, err)
	}
	ns, err := b.BatchNets(ctx, []string{"CLK", "NOPE", "VBUS"})
	if err != nil || len(ns) != 2 || ns[0].Net != "CLK" || ns[1].Net != "VBUS" {
		t.Errorf("BatchNets = %+v, %v, want CLK then VBUS, the unknown name left out", ns, err)
	}
	if zs, err := b.Zones(ctx); err != nil || len(zs) != 1 || zs[0].Net != "GND" {
		t.Errorf("Zones = %+v, %v", zs, err)
	}
	if ps, err := b.Placements(ctx); err != nil || len(ps) != 1 {
		t.Errorf("Placements = %+v, %v", ps, err)
	}
}

func TestAModelWithoutABoardAnswersAnEmptyBoard(t *testing.T) {
	b := NewModel(&ir.Design{}).Board()
	ctx := context.Background()
	ns, err := b.BatchNets(ctx, []string{"GND"})
	fs, ferr := b.Features(ctx)
	names, nerr := b.NetNames(ctx)
	all, aerr := b.Nets(ctx)
	if len(names) != 0 || nerr != nil || len(all) != 0 || aerr != nil || len(ns) != 0 || err != nil || len(fs) != 0 || ferr != nil {
		t.Errorf("an empty board answered nets %v, %v and features %d, %v", ns, err, len(fs), ferr)
	}
}

func TestAFailedBoardReadIsAnErrorAndNotAnEmptyAnswer(t *testing.T) {
	boom := errors.New("store unreachable")
	m := FailingBoardReads(NewModel(&ir.Design{}, WithBoard(viewBoard())), 2, boom)
	ctx := context.Background()
	if _, _, err := m.Board().Net(ctx, "GND"); err != nil {
		t.Fatalf("the first read failed: %v", err)
	}
	if ns, err := m.Board().BatchNets(ctx, []string{"GND"}); !errors.Is(err, boom) || ns != nil {
		t.Errorf("the second read = %v, %v, want no nets and the store's error", ns, err)
	}
}

func TestARuleThatCannotReadTheBoardSaysSo(t *testing.T) {
	boom := errors.New("store unreachable")
	eval := ReadsBoard(func(ctx context.Context, m Model) ([]Verdict, error) {
		if _, err := m.Board().Nets(ctx); err != nil {
			return nil, err
		}
		return []Verdict{{Outcome: Pass, Subjects: []Entity{{Kind: KindNet, Ref: "GND"}}}}, nil
	})
	ok := eval(context.Background(), NewModel(&ir.Design{}, WithBoard(viewBoard())))
	if len(ok) != 1 || ok[0].Outcome != Pass {
		t.Errorf("a clean read = %+v, want the body's one pass", ok)
	}
	vs := eval(context.Background(), FailingBoardReads(NewModel(&ir.Design{}, WithBoard(viewBoard())), 1, boom))
	if len(vs) != 1 || vs[0].Outcome != Inconclusive || vs[0].Finding == nil || !strings.Contains(vs[0].Finding.Message, "could not read the board: store unreachable") {
		t.Errorf("a failed read = %+v, want one inconclusive verdict naming the error", vs)
	}
}

// boardNets reads every net's copper through m's Board, failing the test on a read error.
func boardNets(t *testing.T, m Model) []BoardNet {
	t.Helper()
	ns, err := m.Board().Nets(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return ns
}
