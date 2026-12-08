---
title: "board.part_distance"
description: "how far `part` sits from `from` on the board: the distance between their centres and the gap between their nearest pads' copper, shown in mm and compared with a unit (`?g <= 2mm`); the optional fifth argument binds the gap between their courtyards, and a pair where either part has no courtyard then yields no row. `from` must be bound"
---

### What it is

`board.part_distance(from, part, centre, copper)` says how far `part` sits from `from` on the board.
`centre` is the distance between the two parts' centres. `copper` is the gap between the nearest
edges of their pads. Both are lengths, shown in millimetres and compared with a unit, as the other
`board.*` lengths are (`?g <= 2mm`).

`board.part_distance(from, part, centre, copper, courtyard)` adds the gap between the two parts'
courtyards. A pair where either part has no courtyard yields no row in this form, since there is no
courtyard gap to bind.

A part's centre is the middle of the box around its pads' centres. For a two-pad part that is the
point halfway between the pads, so a reader can check it with two Measure clicks in the viewer. A
footprint's own origin can sit on pin 1, so it is not used.

The copper gap is measured in the board's plane, from each pad's real outline: a rectangle, a
roundrect's rounded corners, an oval, a circle or a chamfered land. A gap of 0 means the pads touch
or overlap. The viewer's Properties panel gives the same numbers for two parts selected together, and
`testdata/featuregap.json` holds cases both must agree on.

### Binding

`from` must be bound. With it unbound, the predicate would measure every pair of parts on the
board, so a rule that cannot bind `from` first is refused when it is checked. `part` may be bound
or free. Free, it binds each other part with a pad, in designator order.

The predicate is worked out from the board's features when a rule asks. Nothing is stored per pair
of parts. Without a board it yields nothing.

### For hardware engineers

Placement reviews ask how far one part is from another: a decoupling capacitor from its IC, a
crystal from its MCU, a TVS diode from the connector it protects. The answer that matters is usually
the copper gap or the courtyard gap rather than the distance between centres, since the parts' sizes
differ.

### Examples

How far each part sits from U1:

```
board.part_distance("U1", ?p, ?c, ?g) => ?p, ?c, ?g
```

Each capacitor on one of U1's nets whose pads sit more than 2 mm from U1's:

```
component.net("U1", ?n), component.net(?c, ?n), component.class(?c, "capacitor"),
board.part_distance("U1", ?c, ?d, ?g), ?g > 2mm => ?c, ?n, ?g
```

Courtyards that overlap:

```
board.part_distance("U1", ?p, ?c, ?g, ?y), ?y <= 0mm => ?p
```
