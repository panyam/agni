---
title: "bom.quantity"
description: "the quantity a bill of materials line states; no row when the BOM states none (agni issue 373)"
---

### What it is

`bom.quantity(line, quantity)` yields the quantity a bill of materials line states, one row per line
that states one. A BOM read with no quantity column, or a line with an empty quantity cell, gives no
row, since a quantity the BOM never stated is unknown rather than 1.

### For hardware engineers

A BOM line orders a number of parts and lists the designators they go to, and the two should agree.
A line that orders 3 capacitors for 4 designators leaves one place empty on the line. One that
orders 4 for 3 designators buys a spare that someone may fit by mistake. The bom-quantity-mismatch
rule reports either.

### For software engineers

The value is the integer the BOM states. Datalog aggregates only in a query's goal, so counting a
line's designators to compare with it belongs in a query or in the Go rule, not in a derived
relation.

### Go projector

`bomFacts` in `stdlib/relations/facts.go` emits one row per `Model.BomLines()` entry with a positive
quantity.

### Datalog

Each line's stated quantity and the part it orders:

```
bom.quantity(?line, ?q), bom.mpn(?line, ?mpn) => ?line, ?mpn, ?q
```
