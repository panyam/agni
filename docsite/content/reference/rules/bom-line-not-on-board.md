---
title: "bom-line-not-on-board"
description: "A bill of materials line orders a designator the netlist does not have."
---

### Remedy

Find the part the line was meant for and correct its designator, or remove the line if the part left the design.

### What it means

A line of the bill of materials orders a designator the netlist does not have.

### Why engineers want it

The line buys a part nobody places. More often the part was renumbered in the schematic, so the
BOM orders it under its old designator, and the part it was meant for shows up in
bom-part-not-ordered under its new one. Read the two rules' findings together.

### What it reads

Each designator a BOM line lists is checked against the netlist's parts. The BOM never adds a part
to the design (CONSTRAINTS C21), so a designator only the BOM names is reported here rather than
read as a part. A design with no BOM reads **not-applicable**.

![The board's parts beside the BOM's lines, with the four disagreements the bom rules report]({{.Site.PathPrefix}}/static/images/catalog/rules/bom-reconcile.svg)

### Query structure

    select R in BOM designators where no component is R

Reads: bom.line. Tier P.
