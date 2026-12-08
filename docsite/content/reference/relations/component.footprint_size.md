---
title: "component.footprint_size"
description: "how big `part`'s footprint is on the board, along its own axes: the length and width of the box around its pads' copper, the longer side first, shown in mm and compared with a unit (`?w <= 1mm`); the optional fourth argument binds the part's height off the board, and a part the board gives no height then yields no row. `part` must be bound"
---

### What it is

`component.footprint_size(part, length, width)` says how big `part`'s footprint is on the board.
`length` and `width` are the sides of the box around its pads' copper, measured along the
footprint's own axes, the longer side first. Both are lengths, shown in millimetres and compared
with a unit, as the `board.*` lengths are (`?w <= 1mm`).

`component.footprint_size(part, length, width, height)` adds how far the part's body stands off the
board. A part the board gives no height yields no row in this form, since there is no height to
bind. KiCad states no heights in the board file. Its reader measures each part's 3D model instead,
so a board read without its model library has no heights. IPC-2581 states a height on each package.

The box is measured along the footprint's axes, not the board's. The board turns a footprint by its
placement's rotation, and mirrors it when it sits on the back. The predicate turns the pads back
first, so an 0402 turned 45 degrees reads 1.56 x 0.64 mm rather than 1.1 mm square.

The viewer's Properties panel gives the same size for a selected part, with the courtyard's size
beside it. The host and the predicate measure with the same code, and
`internal/geomath/testdata/footprintsize.json` holds its cases.

### Binding

`part` must be bound. A part the board does not place, or places with no pad, yields nothing.
Without a board the predicate yields nothing.

The predicate is worked out from the board's features when a rule asks. Nothing is stored per part.

### For hardware engineers

A reviewer checks a part's size against a keep-out, a height limit under a heatsink or an enclosure
lid, or the package the BOM names. The pads give the footprint's extent on the board. The body can
overhang the pads, so a height limit reads the height and an overhang reads the courtyard, which
Properties shows.

### Examples

How big U1's footprint is:

```
component.footprint_size("U1", ?l, ?w) => ?l, ?w
```

Whether U1 stands more than 2 mm off the board:

```
component.footprint_size("U1", ?l, ?w, ?h), ?h > 2mm => ?h
```
