---
title: "board.pin_layer"
description: "a copper layer the pin's pad touches; a through-hole pad touches every copper layer"
---

### What it is

`board.pin_layer(ref_des, pin, layer)` yields one row for each copper layer a pin's pad touches.
`pin` is the pad's number, the pin designator the other pin relations key on. `layer` uses the
names `board.layer` uses. An SMD pin yields one row, its side's outer layer. A through-hole pin
yields one row for each copper layer of the board.

### For hardware engineers

This tells you which copper layers a single pin reaches. A through-hole pin's barrel passes through
every layer, so a pin on a ground net touches the inner ground plane even where no track runs to
it. An SMD pin sits on its own side's outer layer alone. Join it with `pin.net` to see which nets
reach a layer through a pad.

### For software engineers

The relation is the per-pin form of `board.part_layer`, a 1:many index from a (part, pin) pair to
the copper layers its pad touches, each listed once. A footprint with two pads of one number lists
the union of their layers. The layers expand as `board.part_layer` describes. A pad with no number,
such as a mounting hole, is no pin and yields no row here, though it counts toward its part's
`board.part_layer`. A design without a board yields no rows.

### Go projector

`padLayerFacts` in `stdlib/relations/facts.go` reads `check.BoardPadLayers` and emits one row per
part, pad number and layer. It runs with the rest of the board tier, which the engine projects only
when a query names a `board.*` relation.

### Datalog

The copper layers pin 1 of J1 touches:

```
board.pin_layer("J1", "1", ?l) => ?l
```

The nets that reach the In1.Cu layer through a pad:

```
board.pin_layer(?r, ?p, "In1.Cu"), pin.net(?r, ?p, ?n) => ?n
```
