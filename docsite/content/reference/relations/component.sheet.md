---
title: "component.sheet"
description: "a schematic sheet draws one of the part's units"
---

### What it is

`component.sheet(ref_des, sheet)` yields one row for each schematic sheet that draws a part. `sheet`
is the id a viewer opens the sheet with, such as `/Power` on a KiCad hierarchy. A multi-unit part
drawn with unit A on one sheet and unit B on another yields a row for each sheet.

### For hardware engineers

This tells you which page of the schematic to turn to for a part. Join it to other relations to ask
about a page, such as every regulator drawn on `/Power`, or every part drawn on two sheets.

### For software engineers

The relation is an index from a part to the sheets its symbol placements sit on, 1:many. It answers
exactly the sheets a finding about the part badges, because both read the host's sheet index. The
board is not a sheet here. A design with no drawn schematic, a board-only design included, yields no
rows, and `board.*` relations say where a part sits on the board.

### Go projector

`drawingFacts` in `stdlib/relations/facts.go` walks `Model.Components()` and asks
`check.DrawingOf(m).SheetsOf` for each part's sheets. The host attaches the drawing with
`check.WithDrawing`, and only for a query that names a drawing relation. A model without a drawing,
as in a check run, yields no rows.

### Datalog

Every part and the sheets that draw it:

```
component.sheet(?r, ?s) => ?r, ?s
```

Parts drawn on more than one sheet:

```
component.sheet(?r, ?a), component.sheet(?r, ?b), ?a < ?b => ?r, ?a, ?b
```
