---
title: "net.joined"
description: "A net and every net joined to it through zero-ohm links, the net itself included."
---

### What it is

`net.joined(net, other)` yields one row per net joined to `net` through zero-ohm links, any number of them, the net itself included.

### For hardware engineers

It is one circuit node as the netlist splits it. A pull-up placed on the far side of a 0 Ohm link still pulls the line up.

### For software engineers

The net itself, plus `graph.closure("zero_link_step", ?n, ?o, 1, 0, _)`, which walks with no depth limit.

### Datalog

Every net that makes up one line:

```
net.joined("SDA", ?o) => ?o
```

### How it is defined

`net.joined(n: net, arg1: net)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
joined(?n: net, ?n: net) :- entity(?n, "net");
joined(?n, ?o) :- graph.closure("zero_link_step", ?n, ?o, 1, 0, _);
```

`agni query --relations net.joined` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
