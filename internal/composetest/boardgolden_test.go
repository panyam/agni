package composetest

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/panyam/agni"
	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/query"
	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/readers/formats"
	"google.golang.org/protobuf/proto"
)

var updateBoardGolden = flag.Bool("update-board-golden", false, "rewrite testdata/boardgolden from this build")

// boardGoldenCases are the boards the golden record covers: tracks and arcs, vias, pours with holes,
// zones, placements, and a board whose net names the schematic renames (agni issue 1946). A case with
// no design reads its board alone over an empty design, as a board-only check does.
var boardGoldenCases = []struct {
	name, design, board string
}{
	{"jetson-cut", "../../examples/cross-probe-project/boards/jetson-cut/jetson-cut.kicad_sch", "../../examples/cross-probe-project/boards/jetson-cut/jetson-cut.kicad_pcb"},
	{"arc-slot", "", "../../readers/kicad/testdata/board_arc_slot.kicad_pcb"},
	{"ipc-zone", "", "../../readers/ipc2581/testdata/board_geom_doc_zone.xml"},
	{"pourboard", "", "testdata/boardgolden/pourboard.xml"},
}

// boardGolden is what a run reads off a board: every finding and verdict of the composed catalog,
// every fact row whose relation reads the board, the answers of the board builtins that need a part
// bound, and the length table.
type boardGolden struct {
	Findings []check.Finding
	Verdicts []check.Verdict
	Rows     []any
	Queries  map[string][]string
	Lengths  []check.NetLength
}

// distanceParts is how many parts board.part_distance is asked from, in designator order. Each asks
// about every other part, so the record grows with the square of it.
const distanceParts = 10

// boardQueries asks the board builtins about each placed part.
func boardQueries(t *testing.T, m check.Model, refs []string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	ask := func(text string) {
		rows, err := (query.Naive{}).Eval(context.Background(), query.MustParse(text), query.NewBase(m))
		if err != nil {
			t.Fatalf("%s: %v", text, err)
		}
		var got []string
		for _, r := range rows {
			b, err := json.Marshal(r.Bind)
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, string(b))
		}
		sort.Strings(got)
		out[text] = got
	}
	for i, ref := range refs {
		ask(fmt.Sprintf(`board.footprint_size(%q, ?l, ?w, ?h) => ?l, ?w, ?h`, ref))
		ask(fmt.Sprintf(`board.footprint_size(%q, ?l, ?w) => ?l, ?w`, ref))
		if i < distanceParts {
			ask(fmt.Sprintf(`board.part_distance(%q, ?p, ?c, ?g, ?y) => ?p, ?c, ?g, ?y`, ref))
			ask(fmt.Sprintf(`board.part_distance(%q, ?p, ?c, ?g) => ?p, ?c, ?g`, ref))
		}
	}
	return out
}

// Every board rule's and board relation's results stay the same while the model's board methods move
// onto handles (agni issue 2302). The record was written from the code before the move, with
// -update-board-golden.
func TestBoardResultsMatchTheGoldenRecord(t *testing.T) {
	e, err := agni.New()
	if err != nil {
		t.Fatal(err)
	}
	rules := e.Catalog().Rules()
	for _, c := range boardGoldenCases {
		t.Run(c.name, func(t *testing.T) {
			l := &formats.Loader{}
			d := &ir.Design{}
			if c.design != "" {
				if d, err = l.ReadDesign(c.design); err != nil {
					t.Fatal(err)
				}
			}
			bg, err := l.BoardGeometry(c.board)
			if err != nil {
				t.Fatal(err)
			}
			if bg == nil || len(bg.GetNets()) == 0 {
				t.Fatalf("%s read no board copper", c.board)
			}
			sources := []struct {
				name     string
				newModel func() check.Model
			}{
				{"parsed", func() check.Model { return check.NewModel(d, check.WithBoard(bg)) }},
				// The same board cut into the parts a server writes, read back one part at a time
				// (agni issue 2302). Each piece goes through its wire form, as a store holds it, and features come
				// back grouped by layer, as the parts serve them.
				{"parts", func() check.Model {
					return check.NewModel(d, check.WithBoardParts(check.PartsFromPieces(stored(t, check.SplitBoard(bg)), storedFeatures(t, featuresByLayer(render.BoardFeatures(bg)))), render.BoardUnitsPerMm(bg)))
				}},
			}
			for _, src := range sources {
				t.Run(src.name, func(t *testing.T) {
					newModel := src.newModel
					m := newModel()
					fs, vs, err := check.RunAll(context.Background(), m, rules)
					if err != nil {
						t.Fatal(err)
					}
					g := boardGolden{Findings: fs, Verdicts: vs}
					rows, err := e.Registry().Rows(context.Background(), newModel())
					if err != nil {
						t.Fatal(err)
					}
					for _, r := range rows {
						if strings.HasPrefix(r.Relation, "board.") {
							g.Rows = append(g.Rows, r)
						}
					}
					if len(g.Rows) == 0 {
						t.Fatal("no board.* fact rows; an empty record proves nothing")
					}
					var refs, nets []string
					for _, pl := range bg.GetPlacements() {
						refs = append(refs, pl.GetRefDes())
					}
					sort.Strings(refs)
					g.Queries = boardQueries(t, newModel(), refs)
					for _, nc := range bg.GetNets() {
						nets = append(nets, nc.GetNet())
					}
					if g.Lengths, err = check.NetLengths(context.Background(), newModel(), bg.GetStackup(), nets, ""); err != nil {
						t.Fatal(err)
					}
					got, err := json.MarshalIndent(g, "", " ")
					if err != nil {
						t.Fatal(err)
					}
					path := filepath.Join("testdata", "boardgolden", c.name+".json")
					if *updateBoardGolden && src.name == "parsed" {
						if err := os.WriteFile(path, append(got, '\n'), 0o644); err != nil {
							t.Fatal(err)
						}
						return
					}
					want, err := os.ReadFile(path)
					if err != nil {
						t.Fatalf("%v (run go test ./internal/composetest -run BoardResults -update-board-golden on the code before a change)", err)
					}
					if !bytes.Equal(append(got, '\n'), want) {
						t.Errorf("%s: results differ from %s (%d findings, %d verdicts, %d board rows)", c.name, path, len(fs), len(vs), len(g.Rows))
					}
				})
			}
		})
	}
}

// featuresByLayer orders features as the board's parts serve them: grouped by layer, the layers in
// the order the features first reach them, each layer's features in their own order.
func featuresByLayer(fs []*geom.BoardFeature) []*geom.BoardFeature {
	by := map[string][]*geom.BoardFeature{}
	var order []string
	for _, f := range fs {
		if _, ok := by[f.GetLayer()]; !ok {
			order = append(order, f.GetLayer())
		}
		by[f.GetLayer()] = append(by[f.GetLayer()], f)
	}
	var out []*geom.BoardFeature
	for _, l := range order {
		out = append(out, by[l]...)
	}
	return out
}

// stored is p as a part store hands it back: each piece marshalled and read again. The wire drops
// what a proto3 scalar cannot carry, such as a negative zero.
func stored(t *testing.T, p check.BoardPieces) check.BoardPieces {
	t.Helper()
	again := func(m, into proto.Message) {
		b, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		if err := proto.Unmarshal(b, into); err != nil {
			t.Fatal(err)
		}
	}
	out := check.BoardPieces{Index: &geom.BoardNetIndex{}, Drills: &geom.BoardDrills{}, Placements: &geom.BoardPlacements{}}
	again(p.Index, out.Index)
	again(p.Drills, out.Drills)
	again(p.Placements, out.Placements)
	for _, l := range p.Layers {
		c := &geom.BoardLayerCopper{}
		again(l, c)
		out.Layers = append(out.Layers, c)
	}
	return out
}

// storedFeatures is fs as the board's feature parts hand them back, each through its wire form.
func storedFeatures(t *testing.T, fs []*geom.BoardFeature) []*geom.BoardFeature {
	t.Helper()
	out := make([]*geom.BoardFeature, len(fs))
	for i, f := range fs {
		b, err := proto.Marshal(f)
		if err != nil {
			t.Fatal(err)
		}
		out[i] = &geom.BoardFeature{}
		if err := proto.Unmarshal(b, out[i]); err != nil {
			t.Fatal(err)
		}
	}
	return out
}
