---
title: "pin.sheet"
description: "a schematic sheet draws the unit the pin belongs to"
---

### What it is

`pin.sheet(ref_des, pin, sheet)` yields the schematic sheet that draws a pin. `pin` is the package
designator, as in `pin.net`. A multi-unit part draws each unit on its own sheet, so a pin answers the
sheet of its own unit, and its part may answer more sheets in `component.sheet`.

### For hardware engineers

This tells you which page shows one pin of a part split across pages, such as the power unit of an
FPGA drawn on its own sheet. Join it to `pin.net` to find the page where a pin's net is drawn.

### For software engineers

The relation is an index from a (part, pin) pair to the sheets that draw the pin's unit, usually one
row. A pin no placed symbol names, such as one on an unresolved symbol, answers its part's sheets. It
answers exactly what a finding about the pin badges, because both read the host's sheet index. A
design with no drawn schematic, a board-only design included, yields no rows.

### Go projector

`drawingFacts` in `stdlib/relations/facts.go` walks `Model.Pins()` and asks
`check.DrawingOf(m).SheetsOf` for each pin. The host attaches the drawing only for a query that names
a drawing relation. A model without a drawing yields no rows.

### Datalog

The sheet that draws each of U1's pins:

```
pin.sheet("U1", ?p, ?s) => ?p, ?s
```

Power pins drawn on a different sheet from the part's first unit:

```
pin.role(?r, ?p, "power"), pin.sheet(?r, ?p, ?s), component.sheet(?r, ?t), ?s != ?t => ?r, ?p, ?s
```
