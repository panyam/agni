---
title: "net.unfitted_pull"
description: "An unfitted resistor from the net to a supply rail (up) or to ground (down), one half of a strap."
---

### What it is

`net.unfitted_pull(net, resistor, dir)` yields one row per resistor marked do-not-populate that runs
from the net to ground (`dir` is `down`) or to a supply rail (`dir` is `up`). A supply rail is a net
`net.supply_rail` holds for and that is not ground.

### For hardware engineers

A strap is a resistor footprint that sets a pin's level, and a designer often draws both
positions and fits one. This member lists the positions the build leaves empty.
`net.unfitted_strap_pair` pairs them.

### For software engineers

A join of a resistor's two `component.net` rows, with the far net classified by `net.ground` or
`net.supply_rail`. A resistor on three nets can answer twice.

### Datalog

Every unfitted pull-up:

```
net.unfitted_pull(?n, ?r, "up") => ?n, ?r
```

### How it is defined

`net.unfitted_pull(n: net, r: component, arg2: string)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
unfitted_pull(?n: net, ?r: component, ?dir: string) :- component.net(?r, ?n), component.class(?r, "resistor"), component.dnp(?r), component.net(?r, ?far), ?far != ?n, net.ground(?far), ?dir = "down";
unfitted_pull(?n, ?r, ?dir) :- component.net(?r, ?n), component.class(?r, "resistor"), component.dnp(?r), component.net(?r, ?far), ?far != ?n, net.supply_rail(?far), not net.ground(?far), ?dir = "up";
```

`agni query --relations net.unfitted_pull` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
