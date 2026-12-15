---
title: "Seeing the board's layer stack"
description: "Draw a board's layers apart in stack order, see which inner layer carries a net and which layers a via joins, and click a track on any layer to find its net on the schematic."
---

Say a net leaves a connector on the top copper and vanishes. A flat board view draws every layer on
top of the others, so an inner track hides under the layers above it. The stack view draws the
layers apart, and shows which inner layer the net runs on and which layers its vias join.

![Jetson's layer stack, drawn apart, with the In2.Cu track of a selected net lit]({{.Site.PathPrefix}}/static/images/guide/board-stack.png)

## Open the stack view

Open the board beside the schematic, as [Cross-probing](../cross-probing/) describes, and press
**Stack** in the board view's bar.

- Each layer draws as a plane, from the top silkscreen down to the bottom one, in the file's stack
  order.
- Each dielectric and solder mask draws as a pale slab between the copper.
- Each plated hole draws as a barrel between the layers it joins. A blind via from F.Cu to In1.Cu
  stops at In1.Cu, and a through via runs the whole board.

Press **Stack** again to go back. The flat board comes back with the same pan, zoom, side, hidden
layers and renderer. The button is off in a browser without WebGL2. It is off too for a board whose
file states no stack, such as a hand-written ODB++ job with no layer thicknesses.

## Move around it

- Drag to turn the stack, and Shift-drag to move it.
- Scroll to zoom in on a point.
- **Top**, **Iso**, **Front** and **Side** look from above, from a corner, at the front edge and at
  the left edge.
- The slider spreads the layers apart. At 0 the stack draws at the board's true thickness. On Jetson
  that is 1.711 mm against some 100 mm of width, so it reads as one sheet. Further right, every gap
  grows by the same factor, so a 0.2 mm core still draws twice as tall as a 0.1 mm prepreg.
- **L** opens the layer list, which hides and shows layers as it does on the flat board. Hide the
  top copper and the layers under it show through.

## Click a track on any layer

Click a track on an inner plane, and the schematic selects its net. The click goes to the nearest
plane with something under the pointer. A click on a via's barrel selects its net too. A selected net
lights on every layer it runs on, its vias' barrels included.

Silkscreen text reads from its own side, so neither side's shows through. Once the view stops, a
label behind a part's block hides. Every label shows while the view turns, and when **Parts** is
off.

## See the parts on the board

Each placed part stands on its side of the board as a solid block. Front parts stand on the top
face, and back parts hang off the bottom one. Click a block, on its top or on a side, and the
schematic selects that part. Untick **Parts** to hide the blocks.

![Parts standing on the top face of Jetson's cut at the board's true thickness, with the selected R119 lit]({{.Site.PathPrefix}}/static/images/guide/board-stack-parts.png)

A block's outline is the part's courtyard, its fab outline, or the area its pads cover.

- An ODB++ part's fab outline is its package outline. An ODB++ job from Altium or Allegro draws the
  body there, and one from KiCad draws the area the pads cover.
- An Altium part stands on its 3D bodies' outlines, and an Allegro part on its place-bound outline.
  Both match what their tools export.

A block stands as tall as the board's file says. A part keeps that height when the slider spreads
the layers.

| Format | Where the height comes from |
|---|---|
| IPC-2581, ODB++ | the file |
| Altium | the component's height, or its tallest 3D body's |
| Allegro | the place-bound outline |
| KiCad | the 3D model, read through `--model-path`, and `--model-var` for a library under its own variable (the [CLI reference](../cli-reference/)) |

A part with no model to read stands at 1 mm in a paler grey. The note beside **Parts** counts those,
as "(3 of 19 at a default 1 mm)".

Each block takes a colour from its part's type, in both looks:

| Type | Colour |
|---|---|
| ICs and transistors | near black |
| resistors | dark grey |
| capacitors | tan |
| connectors | ivory |
| LEDs | white |
| test points | gold |
| anything agni can't classify | plain grey |

## See the board as it is made

The stack view opens in the **Layers** look, which draws each layer apart in the editor's colours.
**Board** draws the board as it is made:

- an opaque green mask on each face, with the tracks a lighter green through it,
- gold pads, and white silkscreen and text,
- a darker wall round the outline and each hole, from one face to the other,
- no inner layers or dielectrics.

The slider, the camera and clicks work the same in both looks. Both cut each slot and each drilled
hole 1 mm or wider out of the board. A mounting hole stands no block. agni takes a footprint for a
mounting hole when its pads are all one drilled pin, at least 2 mm wide.

![Glasgow revC3 in the Board look, with its parts coloured by type]({{.Site.PathPrefix}}/static/images/guide/board-stack-look.png)

In the Board look, a part with a 3D model draws as that model, as KiCad's 3D viewer shows it. A KiCad
part draws its library's `.wrl` mesh, and a part on Jetson the glTF model Antmicro publishes. A part
with no model keeps its block. Models load the first time you choose Board.

![Glasgow revC3 in the Board look, with each part drawn as its 3D model]({{.Site.PathPrefix}}/static/images/guide/board-stack-models.png)

**Quality** sets a triangle budget for the whole board. Low, Medium and High allow about 75,000,
300,000 and a million, and the default comes from the device's memory. Over the budget, agni first
draws the most detailed models with fewer triangles, then draws the smallest parts as blocks. The
note beside it counts them, as "(models: 1 simplified)". Heights and checks always use the full
model.

## When the file leaves a thickness out

A layer with no thickness draws at a typical value, 0.035 mm for copper and 0.1 mm for a dielectric.
The **Stack** table under the layer list says so on that row, as "(drawn at 0.1 mm)". Silkscreen and
paste draw on the surface, since KiCad gives them no thickness.

## Fill in what the file leaves out

Say a board file gives no dielectric constant for the bottom prepreg. The **Stack** table shows that
row with no εr. The lengths table leaves the delay blank for every net on B.Cu, since the estimate
needs the εr next to it. The fab house's stackup sheet usually has the value (agni issue 2030).

{{ includeFile "figures/board-stack-fill.svg" }}

Write the stack out as a table:

```bash
agni stackup examples/cross-probe-project/boards/jetson-cut --format csv > jetson-cut.kicad_pcb.stackup.csv
```

1. The table has one row per layer, with the columns `layer`, `kind`, `thickness_mm`, `material`,
   `type`, `epsilon_r` and `loss_tangent`. Cells the file leaves out are empty.
2. Fill the empty cells from the fab's sheet.
3. Save it next to the board as `<board file>.stackup.csv`. For an ODB++ archive, save it beside the
   archive, as `job.odb.7z.stackup.csv`. For an unpacked job, save it beside the job's folder.

The CLI, a server and the browser engine all pick the table up. It fills only empty cells, and the
file's values win. `agni stackup` marks each filled value with `*`, and prints a line where the table
disagrees with the file. The **Stack** table marks the same values, and the lengths table's delays use
the filled stack.

- A row finds its layer by the name in the first column.
- KiCad can name two sublayers of one dielectric alike, such as `dielectric 1`. Rows sharing a name
  fill the stack's rows of that name in order.
- A row naming a layer the stack lacks, or giving a layer a different kind, fails the read with its
  line number.
- A board whose file states no stack takes the table as its whole stack. Each row then needs its
  kind.
