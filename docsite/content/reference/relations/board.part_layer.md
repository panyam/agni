---
title: "board.part_layer"
description: "a copper layer one of the part's pads touches; a through-hole pad touches every copper layer"
---

### What it is

`board.part_layer(ref_des, layer)` yields one row for each copper layer that one of a placed part's
pads touches. `layer` uses the names `board.layer` and `board.mount_layer` use, such as `F.Cu`,
`In1.Cu` and `B.Cu`. An SMD part on the top yields one row, `F.Cu`. A through-hole part yields one
row for each copper layer of the board.

### For hardware engineers

This tells you which copper layers a part reaches. A through-hole connector's pins pass through the
whole stack, so it touches every inner plane as well as both outer layers. A part with pads on both
sides, such as an edge connector, touches both outer layers. `board.mount_layer` names the side the
body sits on, and this relation names where the copper is. Ask for the parts that touch an inner
layer when you check clearances to a plane, or for the parts on the bottom copper when you plan a
second soldering pass.

### For software engineers

The relation is a 1:many index from a placed part to the copper layers its pads touch, each listed
once. A pad names its layers as the board file prints them. A wildcard such as `*.Cu` or KiCad's
`F&B.Cu` expands to the board's copper layers, the layer table's names that end in `.Cu`. A pad with
a drill passes through every copper layer, since an IPC-2581 file names only the placed side for a
plated pin. A mask or paste layer is not copper. A part with no footprint, or with no pad on copper,
yields no row, and so does a design without a board.

### Go projector

`padLayerFacts` in `stdlib/relations/facts.go` reads `check.BoardPadLayers`, which reads
`Model.Board().Placements` and `Model.Board().LayerTable`. It emits one row per part and layer. It
runs with the rest of the board tier, which the engine projects only when a query names a `board.*`
relation. A server that holds a board's parts reads the placements and the index part, and never
parses the board.

### Datalog

The parts with copper on the bottom layer:

```
board.part_layer(?r, "B.Cu") => ?r
```

The parts whose pads reach the bottom while their body sits on the top, the through-hole parts on a
top-side board:

```
board.part_layer(?r, "B.Cu"), board.mount_layer(?r, "F.Cu") => ?r
```
