---
title: "net.pullup_part"
description: "A fitted part on a net or on a net joined to it, leaving out virtual parts, the zero-ohm links themselves and test points."
---

### What it is

`net.pullup_part(net, component)` yields one row per fitted part on a net or on a net `net.joined` joins to it, leaving out virtual power symbols, the zero-ohm links themselves and test points.

### For hardware engineers

These are the parts that use a bus line. A test point probes the line and uses nothing, and a jumper is part of the wire.

### For software engineers

Joins `net.joined` to `component.net`, then drops `component.dnp`, a `#` ref-des, `net.zero_ohm_link` and the `test_point` class.

### Datalog

The parts on an I2C line:

```
net.pullup_part("SDA", ?p) => ?p
```

### How it is defined

`net.pullup_part(n: net, p: component)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
pullup_part(?n: net, ?p: component) :- joined(?n, ?o), component.net(?p, ?o), not component.dnp(?p), not str.prefix(?p, "#"), not zero_ohm_link(?p), not component.class(?p, "test_point");
```

`agni query --relations net.pullup_part` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
