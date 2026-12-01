---
title: "net.protect_reach"
description: "The nets a discharge into a net reaches: the net itself and up to two crossings out."
---

### What it is

`net.protect_reach(net, reached)` yields one row per net a discharge into `net` reaches: the net itself and every net up to two `net.protect_step` steps out.

### For hardware engineers

Two crossings cover a series resistor and an AC-coupling capacitor between a connector and the part behind them. That is the radius the ESD rules ask about (`ProtectionReachHops`).

### For software engineers

The net itself, plus `graph.closure("protect_step", ?n, ?o, 1, 2, _)`. jaala walks the step relation breadth-first, so each reached net answers once.

### Datalog

Every net a discharge into a connector net reaches:

```
net.protect_reach("USB_DP", ?o) => ?o
```

### How it is defined

`net.protect_reach(n: net, arg1: net)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
protect_reach(?n: net, ?n: net) :- entity(?n, "net");
protect_reach(?n, ?o) :- graph.closure("protect_step", ?n, ?o, 1, 2, _);
```

`agni query --relations net.protect_reach` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
