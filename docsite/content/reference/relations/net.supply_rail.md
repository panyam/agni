---
title: "net.supply_rail"
description: "a power rail that is no regulator internal (no feedback tap, switch node or enable), the rails the Go rules judge"
---

### What it is

`net.supply_rail(net)` yields one row per net that carries the rail role and is no regulator
internal. It is the set `Model.IsRailNet` accepts, and the Go rules judge rails over the same set.

### For hardware engineers

A regulator's feedback tap, switch node, bootstrap node and enable input are often named after the
rail they serve, such as `VCC1V2_FB`. None of them carries that rail's voltage. This relation leaves
them out, so a question about what pulls a line up to a supply sees real supplies only.

### For software engineers

A unary predicate over nets. `net.rail` is wider, since it also holds grounds, global nets and
power-driven nets, and it keeps a regulator's internals. Use this one when the question is "is this
a supply", and `net.rail` when it is "is this any distribution net".

### Go projector

`netSupplyRailFacts` in `stdlib/relations/facts.go` walks `Model.Nets()` and emits a row where
`Model.IsRailNet` holds. One row per supply rail, and none on a design whose names the lexicon reads
as no rail.

### Datalog

Every supply rail:

```
net.supply_rail(?n) => ?n
```

The rail-named nets that are a regulator's internals instead:

```
net.rail(?n), not net.supply_rail(?n), not net.ground(?n) => ?n
```
