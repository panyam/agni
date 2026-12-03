---
title: "bom-part-not-ordered"
description: "A part on the board has no line in the bill of materials, so it is never ordered."
---

### Remedy

Add the designator to the BOM line for its part, or add a line for it. If the part is meant to be left off, mark it do-not-populate in the schematic.

### What it means

A part is on the board, and no line of the design's bill of materials orders it.

### Why engineers want it

The BOM is the list purchasing orders from, and it is kept beside the schematic rather than inside
it. When a part is added or renumbered in the schematic and the BOM is not updated, the part is never
bought. The board comes back from assembly with an empty footprint, and nothing in the schematic says
why.

### What it reads

The netlist says which parts exist, and the BOM says what each is ordered as (CONSTRAINTS C21). Each
designator on the board is checked for a BOM line that lists it. A part marked do-not-populate is not
considered, since a BOM leaves it out on purpose.

The design declares its BOM with `bom:` in its `design.yaml`, and the project's `bom_mapping:` says
which columns hold the designators. An IPC-2581 file carries a BOM of its own. A design with no BOM
reads **not-applicable**, with that reason, rather than every part failing as unordered.

![The board's parts beside the BOM's lines, with the four disagreements the bom rules report]({{.Site.PathPrefix}}/static/images/catalog/rules/bom-reconcile.svg)

### Query structure

    select C in components where no BOM line lists C

Reads: bom.line, component.dnp. Tier P.
