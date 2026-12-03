---
title: "bom-designator-twice"
description: "Two bill of materials lines both order the same designator."
---

### Remedy

Keep the designator on the line for the part that belongs there and remove it from the other.

### What it means

Two lines of the bill of materials both list the same designator.

### Why engineers want it

One place on the board gets two parts ordered for it, usually two different part numbers. Which one
the assembler fits depends on which line they read first, and the other part is bought for nothing.
It often follows a copy and paste between BOM revisions.

### What it reads

Each designator the BOM lists is checked for a second line that lists it too. A design with no BOM
reads **not-applicable**.

![The board's parts beside the BOM's lines, with the four disagreements the bom rules report]({{.Site.PathPrefix}}/static/images/catalog/rules/bom-reconcile.svg)

### Query structure

    select R in BOM designators where more than one line lists R

Reads: bom.line. Tier P.
