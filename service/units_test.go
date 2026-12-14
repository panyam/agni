package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/panyam/agni/internal/paramtest"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A relation whose numbers all share a unit declares it, so the engine refuses an ordering
// comparison between two units before the query runs rather than answering nothing.
func TestComparingTwoDeclaredUnitsIsRefused(t *testing.T) {
	svc, uri := tutorialQueries()
	snap := snapOf(t, svc.Snapshots(), uri)
	ask := func(q string) error {
		_, err := svc.RunQuery(context.Background(), &webapi.RunQueryRequest{Snapshot: snap, Query: q})
		return err
	}
	err := ask(`net.max_voltage(?n, ?v), board.track_width(?n, ?w), ?v < ?w => ?n`)
	if !errors.Is(err, ErrInvalidArgument) || !strings.Contains(err.Error(), "number[V]") || !strings.Contains(err.Error(), "number[m]") {
		t.Errorf("volts < metres: err = %v, want an invalid argument naming both units", err)
	}
	if err := ask(`net.max_voltage(?n, ?v), net.nominal_voltage(?n, ?w), ?v < ?w => ?n`); err != nil {
		t.Errorf("volts < volts: err = %v, want it answered", err)
	}
}

// A sum over one part's limits in volts and amps has no single unit, so the cell is absent and the
// row says why, through RunQuery and through the table every csv encodes.
func TestAnAbsentAggregateSaysWhy(t *testing.T) {
	project := filepath.Join("..", "examples", "tutorial-project")
	specs, err := paramtest.LoadDir(os.DirFS(filepath.Join(project, "params")))
	if err != nil {
		t.Fatal(err)
	}
	svc := NewQueryService(fsQueryLoader{base: project}, specs, nil)
	uri := "mount://m/boards/gateway/gateway.edn"
	resp, err := svc.RunQuery(context.Background(), &webapi.RunQueryRequest{Snapshot: snapOf(t, svc.Snapshots(), uri), Query: `param.max(?m, ?s, ?v) => ?m, sum(?v)`})
	if err != nil {
		t.Fatal(err)
	}
	mixed, single := 0, 0
	for _, r := range resp.GetRows() {
		why := r.GetCellWhy()
		if r.GetCells()[1] == "" {
			mixed++
			if len(why) != 2 || !strings.Contains(why[1], "mixed units") {
				t.Errorf("%s: absent sum has cell_why %q, want its reason in column 1", r.GetCells()[0], why)
			}
		} else {
			single++
			if len(why) != 0 {
				t.Errorf("%s: sum %s carries cell_why %q", r.GetCells()[0], r.GetCells()[1], why)
			}
		}
	}
	if mixed == 0 || single == 0 {
		t.Fatalf("%d mixed-unit and %d single-unit sums on the fixture; want at least one of each", mixed, single)
	}
	for _, r := range QueryTable("query", resp).GetRows() {
		if r.GetCells()[1] == "" && (len(r.GetCellWhy()) != len(r.GetCells()) || r.GetCellWhy()[1] == "") {
			t.Errorf("table row %q lost the reason: cell_why %q", r.GetCells()[0], r.GetCellWhy())
		}
	}
}

// A bare query over a datasheet value seeded in a unit agni cannot convert answers nothing for that
// value, so the response warns and names the unit, as a review item's note does (agni issue 1960). A
// query naming a symbol hears about that symbol alone, and a query that reads no numeric param
// relation gets no such warning.
func TestAQueryOverAnUnconvertedValueWarns(t *testing.T) {
	project := filepath.Join("..", "examples", "tutorial-project")
	specs, err := paramtest.LoadDir(os.DirFS(filepath.Join(project, "params")))
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range specs {
		for _, p := range spec.GetParameters() {
			p.Unit = "K"
		}
	}
	svc := NewQueryService(fsQueryLoader{base: project}, specs, nil)
	snap := snapOf(t, svc.Snapshots(), "mount://m/boards/gateway/gateway.edn")
	warned := func(q string) string {
		resp, err := svc.RunQuery(context.Background(), &webapi.RunQueryRequest{Snapshot: snap, Query: q})
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		for _, w := range resp.GetWarnings() {
			if strings.Contains(w.GetMessage(), "cannot convert") {
				return w.GetMessage()
			}
		}
		return ""
	}
	all := warned(`param.max(?m, ?s, ?v), ?v > 1 => ?m`)
	parts := strings.Split(strings.TrimSuffix(all, ", which agni cannot convert to an SI base unit, so nothing was compared"), "; ")
	if len(parts) < 2 || !strings.Contains(all, `seeded in "K"`) {
		t.Fatalf("warning = %q, want at least two values seeded in K named", all)
	}
	sym := strings.SplitN(parts[0], " on ", 2)[0]
	for _, part := range strings.Split(strings.TrimSuffix(warned(`param.max(?m, "`+sym+`", ?v), ?v > 1 => ?m`), ", which agni cannot convert to an SI base unit, so nothing was compared"), "; ") {
		if !strings.HasPrefix(part, sym+" on ") {
			t.Errorf("a query naming %s was warned about %q", sym, part)
		}
	}
	if msg := warned(`net.max_voltage(?n, ?v) => ?n`); msg != "" {
		t.Errorf("a query that reads no param value warned %q", msg)
	}
}
