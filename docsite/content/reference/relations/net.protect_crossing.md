---
title: "net.protect_crossing"
description: "A part a discharge walk crosses: a fitted part on two nets that is a passive other than a test point, or a net tie. A series capacitor counts, since it passes a fast edge."
---

### What it is

`net.protect_crossing(component)` yields one row per part the ESD discharge walk crosses: a fitted part on exactly two nets that is a passive other than a test point, or a net tie.

### For hardware engineers

A series resistor, a ferrite or an AC-coupling capacitor sits between a connector pin and what it feeds. A fast edge goes through all three, so the walk crosses them. A test point is a pad with one side, so it is no crossing.

### For software engineers

Reads `net.protect_passive`, `component.class`, `component.dnp` and `component.net_count`. A part on three nets is no crossing, since the walk could not tell which side the edge leaves by.

### Datalog

The parts the walk can cross:

```
net.protect_crossing(?p) => ?p
```

### How it is defined

`net.protect_crossing(p: component)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
protect_crossing(?p: component) :- protect_passive(?p), not component.class(?p, "test_point"), not component.dnp(?p), component.net_count(?p, 2);
protect_crossing(?p) :- component.class(?p, "net_tie"), not component.dnp(?p), component.net_count(?p, 2);
```

`agni query --relations net.protect_crossing` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
