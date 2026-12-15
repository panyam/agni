---
title: "net.sheet"
description: "a schematic sheet draws the net, by a wire, a label or a power symbol"
---

### What it is

`net.sheet(net, sheet)` yields one row for each schematic sheet that draws a net. `sheet` is the id
a viewer opens the sheet with, such as `/Power`. A net that crosses a hierarchical port yields a row
for each sheet it is drawn on.

### For hardware engineers

This tells you which pages a signal crosses. A power net such as GND lists every sheet with a ground
symbol or a ground wire, so `net.sheet("GND", ?s)` lists the pages that tie into ground.

### For software engineers

The relation is an index from a net name to the sheets its wires, labels and power symbols sit on,
1:many. It answers exactly the sheets a finding about the net badges, because both read the host's
sheet index. Two nets sharing a name answer their sheets together, since the name is the key. A
design with no drawn schematic, a board-only design included, yields no rows.

### Go projector

`drawingFacts` in `stdlib/relations/facts.go` walks `Model.Nets()` and asks
`check.DrawingOf(m).SheetsOf` for each net, keyed by its id where it has one. The host attaches the
drawing only for a query that names a drawing relation. A model without a drawing yields no rows.

### Datalog

The sheets GND crosses:

```
net.sheet("GND", ?s) => ?s
```

Nets drawn on `/Power` that a part on another sheet also sits on:

```
net.sheet(?n, "/Power"), component.net(?r, ?n), component.sheet(?r, ?s), ?s != "/Power" => ?n, ?r, ?s
```
