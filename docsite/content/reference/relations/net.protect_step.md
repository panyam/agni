---
title: "net.protect_step"
description: "One step of the walk, across a crossing part to a net that is neither a supply rail nor bus-like."
---

### What it is

`net.protect_step(from, to)` yields one row per pair of nets a crossing part joins, where `to` is neither a supply rail nor bus-like. It is one step of the ESD discharge walk.

### For hardware engineers

The walk stops at a supply rail and at a ground or another bus-scale net. A discharge that reaches a rail meets the rail's own decoupling, and walking into it would visit half the board.

### For software engineers

Joins `component.net` across `net.protect_crossing`, keeping `to` out of `net.supply_rail` and `net.bus_like`. `net.protect_reach` walks it with `graph.closure`.

### Datalog

Where one step from a connector pin's net leads:

```
net.protect_step("USB_DP", ?to) => ?to
```

### How it is defined

`net.protect_step(a: net, b: net)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
protect_step(?a: net, ?b: net) :- component.net(?p, ?a), protect_crossing(?p), component.net(?p, ?b), ?a != ?b, not net.supply_rail(?b), not net.bus_like(?b);
```

`agni query --relations net.protect_step` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
