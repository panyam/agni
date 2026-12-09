package composetest

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/panyam/agni"
	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/query"
	"github.com/panyam/agni/readers/formats"
)

var errStoreDown = errors.New("store unreachable")

// jetsonCutModel is the Jetson cut with its board, every board read failing from the nth on.
func jetsonCutModel(t *testing.T, failFrom int) check.Model {
	t.Helper()
	l := &formats.Loader{}
	d, err := l.ReadDesign(boardGoldenCases[0].design)
	if err != nil {
		t.Fatal(err)
	}
	bg, err := l.BoardGeometry(boardGoldenCases[0].board)
	if err != nil {
		t.Fatal(err)
	}
	return check.FailingBoardReads(check.NewModel(d, check.WithBoard(bg)), failFrom, errStoreDown)
}

// A rule that reads the board and cannot read it says so, and never answers as if the board had no
// copper (agni issue 2302). Every rule in the composed catalog that reads a board.* fact is held to
// it, so a board rule added later is too.
func TestEveryBoardRuleSaysWhenItCannotReadTheBoard(t *testing.T) {
	e, err := agni.New()
	if err != nil {
		t.Fatal(err)
	}
	var board []*check.Rule
	for _, r := range e.Catalog().Rules() {
		for _, read := range r.Reads {
			if strings.HasPrefix(read, "board.") {
				board = append(board, r)
				break
			}
		}
	}
	if len(board) < 5 {
		t.Fatalf("only %d rules read the board; the catalog lost its board rules", len(board))
	}
	ctx := context.Background()
	for _, r := range board {
		t.Run(r.Name, func(t *testing.T) {
			if ok, why := check.Available(r, jetsonCutModel(t, 1)); !ok {
				t.Skipf("not applicable on the Jetson cut: %s", why)
			}
			vs := r.Eval(ctx, jetsonCutModel(t, 1))
			if len(vs) == 0 {
				t.Fatal("a failed board read answered no verdicts, which reads as nothing to report")
			}
			for _, v := range vs {
				if v.Outcome != check.Inconclusive || v.Finding == nil || !strings.Contains(v.Finding.Message, errStoreDown.Error()) {
					t.Errorf("a failed board read answered %s %q, want inconclusive naming %q", v.Outcome, message(v), errStoreDown)
				}
			}
		})
	}
}

func message(v check.Verdict) string {
	if v.Finding == nil {
		return ""
	}
	return v.Finding.Message
}

// A query over a board relation, and a board builtin, fail when the board cannot be read, rather than
// answering no rows.
func TestABoardQueryFailsWhenItCannotReadTheBoard(t *testing.T) {
	if _, err := agni.New(); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{
		`board.copper(?n, ?l, ?k) => ?n`,
		`board.track_width(?n, ?w) => ?n, ?w`,
		`board.footprint_size("R119", ?l, ?w) => ?l, ?w`,
		`board.part_distance("R119", ?p, ?c, ?g) => ?p`,
	} {
		t.Run(text, func(t *testing.T) {
			ok, err := (query.Naive{}).Eval(context.Background(), query.MustParse(text), query.NewBase(jetsonCutModel(t, 1<<30)))
			if err != nil || len(ok) == 0 {
				t.Fatalf("with the board readable: %d rows, %v; the control must answer", len(ok), err)
			}
			rows, err := (query.Naive{}).Eval(context.Background(), query.MustParse(text), query.NewBase(jetsonCutModel(t, 1)))
			if !errors.Is(err, errStoreDown) {
				t.Errorf("with the board unreadable: %d rows, %v; want the store's error", len(rows), err)
			}
		})
	}
}
