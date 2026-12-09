# render-board

The board rung of the examples ladder. Read a KiCad board (`.kicad_pcb`) into the WS1-006
board geometry sidecar and render the physical board (outline, per-layer copper, pads,
vias, zones) plus a net-highlight overlay. It is the walkthrough form of the viewer's
"Board" sheet and of `agni render <file>.kicad_pcb`, which draws the board by default.

## What it shows

- `kicad.ReadBoardGeometry` → `geom.BoardGeometry`, a peer sidecar to the schematic geometry
  holding layers, outline, placements with footprint-local pads, and copper grouped per net.
- `render.BoardSVG`, the SVG backend, which stratifies the document into classed layer
  groups so layer visibility is a CSS toggle (the web viewer's front/back/all selector).
- `render.HighlightBoardSVG`, the board face of the highlight contract. It maps a net to its
  routed copper and connected pads, and a ref_des to its pads, framed exactly like the base
  document.
- `DesignViewService.GetBoardParts` and `/parts/{hash}`, the board served as parts the way
  `agni serve` serves it (agni issue 2237). The parts sit in a goapplib `blobs.Dir`, each fetch
  needs the token the catalog came with, and a part over 1 KiB also goes out as its brotli copy.

This example reads `.kicad_pcb` through `kicad.ReadBoardGeometry`. IPC-2581 is the board
sidecar's second producer (`ipc2581.ReadBoardGeometry`), and `core/render/packboard.go` packs a
board for the WebGL viewer (WS7-035).

## Run it

```bash
make run        # plain text, interactive
make demo       # TUI boxes
make runquiet   # non-interactive defaults (CI-safe)
make doc        # render the walkthrough to markdown
```

## How it is built

The narration lives in [`walkthrough.md`](walkthrough.md), loaded by demokit's
`FromMarkdown`. `main.go` binds the four steps that run engine code (`pick`, `read`, `svg`,
`highlight`) and wires the renderer. See [`../CONVENTIONS.md`](../CONVENTIONS.md) for the layout
every example follows.
