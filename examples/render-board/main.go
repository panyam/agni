// Command render-board is the board rung of the Agni examples ladder. It reads a KiCad board
// (.kicad_pcb) into the WS1-006 board geometry sidecar and renders the physical outline, per-layer
// copper, pads, and vias, plus a highlight overlay joining a net to its routed copper (the same
// join the web viewer's findings use). Narration lives in the sidecar walkthrough.md, and this file
// only binds the steps that run engine code.
//
// Run modes (see the Makefile): `make run` (plain text), `make demo` (TUI boxes),
// `make runquiet` (non-interactive defaults, CI-safe), `make doc` (render to markdown).
package main

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/panyam/demokit"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/mesh"
	"github.com/panyam/agni/core/query"
	"github.com/panyam/agni/core/render"
	"github.com/panyam/agni/examples/common"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/readers/formats"
	"github.com/panyam/agni/readers/ipc2581"
	"github.com/panyam/agni/readers/kicad"
	_ "github.com/panyam/agni/stdlib/relations"
)

//go:embed walkthrough.md
var walkthroughMD []byte

// loadBoard reads a .kicad_pcb into the board sidecar with os.Open and the bare KiCad reader, not
// through formats.Loader.
func loadBoard(path string) (*geom.BoardGeometry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return kicad.ReadBoardGeometry(f, path)
}

func main() {
	board := common.AskPath("board", "../common/boards/demo-board.kicad_pcb")

	demo := demokit.New("render-board").
		Dir("render-board").
		FromMarkdownBytes(walkthroughMD)

	demo.Bind("pick").Input(board.Def()).Run(func(ctx demokit.StepContext) *demokit.StepResult {
		board.Capture(ctx)
		fmt.Printf("Selected %s.\n", board.Path())
		return nil
	})

	demo.Bind("read").Run(func(ctx demokit.StepContext) *demokit.StepResult {
		b, err := loadBoard(board.Path())
		if err != nil {
			return demokit.Errf("load %s: %v", board.Path(), err)
		}
		segs, vias, pours := 0, 0, 0
		for _, nc := range b.GetNets() {
			segs += len(nc.GetSegments())
			vias += len(nc.GetVias())
			pours += len(nc.GetShapes())
		}
		fmt.Printf("Board %q: %d layers, %d placements, %d routed nets (%d segments, %d vias, %d pours), %d zones.\n",
			b.GetDesignRef(), len(b.GetLayers()), len(b.GetPlacements()), len(b.GetNets()), segs, vias, pours, len(b.GetZones()))
		return nil
	})

	demo.Bind("svg").Run(func(ctx demokit.StepContext) *demokit.StepResult {
		b, err := loadBoard(board.Path())
		if err != nil {
			return demokit.Errf("load %s: %v", board.Path(), err)
		}
		svg := render.BoardSVG(b)
		if err := os.WriteFile("board.svg", []byte(svg), 0o644); err != nil {
			return demokit.Errf("write board.svg: %v", err)
		}
		fmt.Printf("Wrote board.svg (%d bytes) — outline, copper per layer, pads, vias.\n", len(svg))
		return nil
	})

	demo.Bind("highlight").Run(func(ctx demokit.StepContext) *demokit.StepResult {
		b, err := loadBoard(board.Path())
		if err != nil {
			return demokit.Errf("load %s: %v", board.Path(), err)
		}
		if len(b.GetNets()) == 0 {
			fmt.Println("No routed copper to highlight on this board.")
			return nil
		}
		net := b.GetNets()[0].GetNet()
		overlay := render.HighlightBoardSVG(b, []*geom.HighlightSpec{{Nets: []string{net}}})
		if err := os.WriteFile("board-highlight.svg", []byte(overlay), 0o644); err != nil {
			return demokit.Errf("write board-highlight.svg: %v", err)
		}
		fmt.Printf("Wrote board-highlight.svg: net %q re-stroked on its copper, connected pads ringed.\n", net)
		fmt.Println("Stack it over board.svg (same frame) — the join the web viewer's findings use.")
		return nil
	})

	demo.Bind("bodies").Run(func(ctx demokit.StepContext) *demokit.StepResult {
		const path = "../common/boards/parts-board.ipc2581.xml"
		f, err := os.Open(path)
		if err != nil {
			return demokit.Errf("open %s: %v", path, err)
		}
		defer f.Close()
		b, err := ipc2581.ReadBoardGeometry(f, path)
		if err != nil {
			return demokit.Errf("read %s: %v", path, err)
		}
		v := render.BoardStack(b)
		for _, body := range v.GetBodies() {
			height := "no height in the file, so a viewer draws a default"
			if body.HeightMm != nil {
				height = fmt.Sprintf("%.2f mm tall", body.GetHeightMm())
			}
			fmt.Printf("%-3s on the %s, a %d-point footprint, %s\n", body.GetRefDes(), body.GetSide(), len(body.GetOutline())/2, height)
		}
		return nil
	})

	demo.Bind("apart").Run(func(ctx demokit.StepContext) *demokit.StepResult {
		b, err := loadBoard(board.Path())
		if err != nil {
			return demokit.Errf("load %s: %v", board.Path(), err)
		}
		m := check.NewModel(&ir.Design{}, check.WithBoard(b))
		q := query.MustParse(`board.part_distance("R1", ?p, ?centre, ?copper) => ?p, ?centre, ?copper`)
		rows, err := (query.Naive{}).Eval(context.Background(), q, query.NewBase(m))
		if err != nil {
			return demokit.Errf("ask: %v", err)
		}
		for _, r := range rows {
			fmt.Printf("R1 to %s: %s between centres, %s between the nearest pads' copper\n", r.Bind["p"].S, r.Bind["centre"].S, r.Bind["copper"].S)
		}
		return nil
	})

	demo.Bind("model-heights").Run(func(ctx demokit.StepContext) *demokit.StepResult {
		const path = "../common/boards/model-heights/model-heights.kicad_pcb"
		// No ModelPaths, so KiCad's library does not resolve. A host passes --model-path. DEMOLIB maps
		// the variable U3's footprint names to the folder beside the board, as --model-var does.
		l := &formats.Loader{ModelVars: map[string]string{"DEMOLIB": "../common/boards/model-heights/demolib"}}
		b, err := l.BoardGeometry(path)
		if err != nil {
			return demokit.Errf("read %s: %v", path, err)
		}
		for _, p := range b.GetPlacements() {
			height := "no height"
			if p.Height != nil {
				height = fmt.Sprintf("%.2f mm tall", float64(p.GetHeight()*b.GetUnitNm())/1e6)
			}
			fmt.Printf("%-3s %s\n", p.GetRefDes(), height)
		}
		for _, u := range b.GetUnreadModels() {
			fmt.Printf("unread: %s (%d part): %s\n", u.GetPath(), u.GetParts(), u.GetReason())
		}
		return nil
	})

	demo.Bind("footprint-size").Run(func(ctx demokit.StepContext) *demokit.StepResult {
		const path = "../common/boards/model-heights/model-heights.kicad_pcb"
		l := &formats.Loader{ModelVars: map[string]string{"DEMOLIB": "../common/boards/model-heights/demolib"}}
		b, err := l.BoardGeometry(path)
		if err != nil {
			return demokit.Errf("read %s: %v", path, err)
		}
		m := check.NewModel(&ir.Design{}, check.WithBoard(b))
		for _, p := range b.GetPlacements() {
			ref := p.GetRefDes()
			size, err := (query.Naive{}).Eval(context.Background(), query.MustParse(`board.footprint_size("`+ref+`", ?l, ?w) => ?l, ?w`), query.NewBase(m))
			if err != nil {
				return demokit.Errf("ask: %v", err)
			}
			tall, err := (query.Naive{}).Eval(context.Background(), query.MustParse(`board.footprint_size("`+ref+`", ?l, ?w, ?h) => ?h`), query.NewBase(m))
			if err != nil {
				return demokit.Errf("ask: %v", err)
			}
			height := "no height"
			if len(tall) > 0 {
				height = tall[0].Bind["h"].S + " tall"
			}
			for _, r := range size {
				fmt.Printf("%-3s %s x %s over its pads, %s\n", ref, r.Bind["l"].S, r.Bind["w"].S, height)
			}
		}
		return nil
	})

	demo.Bind("model-meshes").Run(func(ctx demokit.StepContext) *demokit.StepResult {
		const path = "../common/boards/model-heights/model-heights.kicad_pcb"
		l := &formats.Loader{ModelVars: map[string]string{"DEMOLIB": "../common/boards/model-heights/demolib"}}
		b, err := l.BoardGeometry(path)
		if err != nil {
			return demokit.Errf("read %s: %v", path, err)
		}
		// Each part names its meshes by key. Parts that share a model share the key, so the meshes are
		// read once each, as DesignViewService.GetBoardMeshes reads them.
		var keys []string
		seen := map[string]bool{}
		for _, p := range b.GetPlacements() {
			for _, in := range p.GetModelInstances() {
				t := in.GetTransform()
				fmt.Printf("%-3s draws %s, Z scaled %.0fx and lifted %.1f mm\n", p.GetRefDes(), in.GetMesh(), t[10], t[11])
				if !seen[in.GetMesh()] {
					seen[in.GetMesh()] = true
					keys = append(keys, in.GetMesh())
				}
			}
		}
		meshes, unread := l.BoardMeshes(path, keys)
		var items []mesh.Item
		for _, k := range keys {
			if m := meshes[k]; m != nil {
				fmt.Printf("%s: %d triangles\n", k, m.Triangles())
				items = append(items, mesh.Item{Key: k, Mesh: m, Footprint: 1})
			} else {
				fmt.Printf("%s: unread: %s\n", k, unread[k])
			}
		}
		// A weak device asks for a small budget. Below mesh.MinTriangles per mesh, parts draw as blocks.
		plan := mesh.Fit(items, 20000, 12)
		fmt.Printf("at a budget of 12 triangles: %d kept, blocks %v\n", plan.Triangles, plan.Blocks)
		return nil
	})

	demo.Bind("read-notes").Run(func(ctx demokit.StepContext) *demokit.StepResult {
		const path = "../common/boards/odb/record-ids-layout/matrix/matrix"
		b, err := (&formats.Loader{}).BoardGeometry(path)
		if err != nil {
			return demokit.Errf("read %s: %v", path, err)
		}
		for _, p := range b.GetPlacements() {
			height := "no height"
			if p.Height != nil {
				height = fmt.Sprintf("%.2f mm tall", float64(p.GetHeight()*b.GetUnitNm())/1e6)
			}
			fmt.Printf("%-3s %s\n", p.GetRefDes(), height)
		}
		for _, n := range b.GetReadNotes() {
			fmt.Printf("skipped: %s line %d: %s %q: %s\n", n.GetFile(), n.GetLine(), n.GetField(), n.GetValue(), n.GetReason())
		}
		return nil
	})

	demo.Bind("parts").Run(func(ctx demokit.StepContext) *demokit.StepResult {
		if _, err := serveParts(context.Background(), os.Stdout, filepath.Dir(board.Path()), filepath.Base(board.Path())); err != nil {
			return demokit.Errf("serve the board's parts: %v", err)
		}
		return nil
	})

	common.SetupRenderer(demo)
	demo.Execute()
}
