---
title: "bom.line"
description: "a designator a line of the design's bill of materials orders; one row per designator (agni issue 373)"
---

### What it is

`bom.line(line, ref_des)` yields one row for each designator a line of the design's bill of materials
orders. A line that orders `C1, C2, C3` gives three rows, one per designator, so a query joins the
order to the parts by `ref_des`. `line` names the line by its file and row, such as `bom.csv:4`, or
as `bom line 3` when the reader recorded no row.

The rows exist only when the design carries a BOM: a design whose `design.yaml` names one under `bom:`,
or an IPC-2581 file, which carries its own. `reader.supplies("bom")` says which.

### For hardware engineers

The bill of materials is the list the purchasing team orders from, and it is kept beside the
design rather than inside it. A part on the board with no line is never ordered, and a line for a
part that is not on the board orders something nobody places. Both slip in when the schematic is
re-annotated and the BOM is not. These rows are the BOM's side of that comparison, and the bom-*
rules hold it to the netlist.

### For software engineers

The BOM contributes attributes, never identity (CONSTRAINTS C21). A row names a designator the BOM
claims, whether or not the netlist has a component by that name, which is how a query finds a line
that orders a part the board lacks. Join it to `entity(?ref, "component")` to keep only the designators that exist.

### Go projector

`bomFacts` in `stdlib/relations/facts.go` emits one row per designator of each
`Model.BomLines()` entry, with the line's provenance cited. `BomLineID` names the line.

### Datalog

Every designator the BOM orders:

```
bom.line(?line, ?ref) => ?line, ?ref
```

A part on the board that no line orders:

```
ordered(?ref) :- bom.line(?line, ?ref);
entity(?ref, "component"), not ordered(?ref) => ?ref
```
