---
title: "bom-quantity-mismatch"
description: "A bill of materials line's quantity differs from the number of designators it lists."
---

### Remedy

Make the quantity equal the number of designators on the line, or move the designators that belong to another part to that part's line.

### What it means

A bill of materials line orders a quantity that differs from the number of designators it lists.

### Why engineers want it

A line that orders 3 capacitors for 4 designators leaves one footprint empty. One that orders 4 for 3
buys a spare someone may fit by mistake. The quantity is what purchasing orders, and the designators
are where the parts go, so the two should match.

### What it reads

Each line's stated quantity is compared with its designators, each counted once. A line that states
no quantity is not considered, since assuming 1 would invent a disagreement, and a BOM read with no
`quantity_column` in its `bom_mapping:` states none. A design with no BOM reads **not-applicable**.

![The board's parts beside the BOM's lines, with the four disagreements the bom rules report]({{.Site.PathPrefix}}/static/images/catalog/rules/bom-reconcile.svg)

### Query structure

    select L in BOM lines where L.quantity != count(L.designators)

Reads: bom.line, bom.quantity. Tier P.
