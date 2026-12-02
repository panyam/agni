---
title: "board.length"
description: "a net's routed copper length along its tracks (metres, shown in mm)"
---

### What it is

`board.length(net, mm)` yields one row per net that has routed copper, giving the length of the
net's tracks added end to end, held in metres and shown in mm. `net` is the net name, the join key
to `ir.Net.name`. `mm` is a number, so a query compares it with a unit (`?l > 50mm`).

### For hardware engineers

A signal's travel time follows its routed length, so matched-length interfaces (a DDR byte lane, a
USB or PCIe pair, an RGMII bus) keep their members within a tolerance of each other. This is the
length along the copper from one pad's centre to the next, the length a layout tool's length tuner
reports. It is the sum over every track, so a net that branches reports the branches together, and
a via's barrel adds nothing. The viewer's lengths table (`agni lengths`) shows the same number per
layer, with the skew against a reference net and a delay estimate.

### For software engineers

`board.length` is `check.RoutedLength` of the board net. It adds each segment's `Run`, and an arc's
chords share the arc's length from `geomath.TrackLength`, so an arc counts along its curve. The viewer's lengths table and
`agni lengths` call the same function, so a check written on this fact and the table cannot drift
apart (agni issue 2028). A net with pads or vias but no track contributes no row. The board tier is
empty on a netlist-only design, so the relation returns nothing there.

### Datalog

Every routed net and its length:

```
board.length(?n, ?l) => ?n, ?l
```

Nets longer than 100 mm:

```
board.length(?n, ?l), ?l > 100mm => ?n, ?l
```

Write the length with its unit. A length is held in metres and shown in millimetres, so a bare
`100` would mean 100 m.
