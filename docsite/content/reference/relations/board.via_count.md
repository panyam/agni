---
title: "board.via_count"
description: "how many vias a net's copper uses"
---

### What it is

`board.via_count(net, n)` yields one row per net that has vias, giving how many vias its copper
uses. `net` is the net name, the join key to `ir.Net.name`, and `n` is a plain number.

### For hardware engineers

Each via adds a stub and a small discontinuity, so a high-speed pair keeps its via count low and
matched between its two legs. Compare the two legs of a pair, or find nets that change layer more
often than their class allows. The viewer's lengths table (`agni lengths`) shows the same count
beside each net's length.

### For software engineers

The count is the length of the board net's via list, as the model holds it after a board read. A
net with no vias contributes no row. The board tier is empty on a netlist-only design, so the
relation returns nothing there.

### Datalog

Every net and how many vias it uses:

```
board.via_count(?n, ?v) => ?n, ?v
```

Nets with more than four vias:

```
board.via_count(?n, ?v), ?v > 4 => ?n, ?v
```
