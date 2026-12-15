---
title: "board.mount_layer"
description: "the copper layer a part's body is mounted on, which names its side in board.layer's layer names"
---

### What it is

`board.mount_layer(ref_des, layer)` yields one row for each placed part, naming the copper layer its
body is mounted on. `layer` uses the names `board.layer` uses, such as `F.Cu` for the top of a KiCad
board and `B.Cu` for its bottom. A part's side is this layer, so the board relations share one layer
vocabulary.

### For hardware engineers

This tells you which side of the board a part sits on. `board.mount_layer(?r, "B.Cu")` lists the
bottom-side parts, which matters for assembly, for a second reflow pass and for probing. A
through-hole part's pads reach every copper layer, so its pads cannot say which side its body is on,
and this relation can.

### For software engineers

The relation is a 1:1 index from a placed part to its placement's layer. It answers the copper layer
LocateSubjects reports for a part on the board, because both read the same placement layer. A part
with no footprint, or a placement that names no layer, yields no row. A design without a board
yields no rows.

### Go projector

`mountLayerFacts` in `stdlib/relations/facts.go` reads `Model.Board().Placements` and emits one row
per reference designator, from the placement's `Layer`. It runs with the rest of the board tier, which
the engine projects only when a query names a `board.*` relation.

### Datalog

The parts on the bottom of the board:

```
board.mount_layer(?r, "B.Cu") => ?r
```

Bottom-side parts drawn on the `/Power` sheet:

```
board.mount_layer(?r, "B.Cu"), component.sheet(?r, "/Power") => ?r
```
