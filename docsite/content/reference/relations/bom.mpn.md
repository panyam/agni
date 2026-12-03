---
title: "bom.mpn"
description: "the manufacturer part number a bill of materials line orders (agni issue 373)"
---

### What it is

`bom.mpn(line, mpn)` yields the manufacturer part number a bill of materials line orders, one row
per line that states one. `line` is the same id `bom.line` uses, so the two join on it.

### For hardware engineers

The part number on the BOM is the one that gets bought, so it is the most authoritative copy of
what a part is. A schematic symbol often carries a generic value, or a part number someone copied
from another design. When a design declares a BOM, agni's datasheet checks look parts up by the
BOM's number rather than the symbol's.

### For software engineers

`component.mpn` already prefers the BOM's number where a line covers the designator, so most queries
want that. This relation is the BOM's own column, for a query that compares it with the schematic's
`component.attr(?ref, "MPN", ?v)` or lists what the BOM orders.

### Go projector

`bomFacts` in `stdlib/relations/facts.go` emits one row per `Model.BomLines()` entry with a part
number.

### Datalog

What each designator is ordered as:

```
bom.line(?line, ?ref), bom.mpn(?line, ?mpn) => ?ref, ?mpn
```
