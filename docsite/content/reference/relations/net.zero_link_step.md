---
title: "net.zero_link_step"
description: "One step across a zero-ohm link on two nets, never into a ground."
---

### What it is

`net.zero_link_step(from, to)` yields one row per pair of nets a zero-ohm link on exactly two nets joins, where `to` is not a ground.

### For hardware engineers

A 0 Ohm link that ties a rail's return to a chassis net does not make the ground part of the line, so the step never enters a ground.

### For software engineers

Joins `component.net` across `net.zero_ohm_link` and `component.net_count`, keeping `to` out of `net.ground`. `net.joined` walks it.

### Datalog

The nets one zero-ohm link away:

```
net.zero_link_step("SDA", ?to) => ?to
```

### How it is defined

`net.zero_link_step(a: net, b: net)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
zero_link_step(?a: net, ?b: net) :- component.net(?r, ?a), zero_ohm_link(?r), component.net_count(?r, 2), component.net(?r, ?b), ?a != ?b, not net.ground(?b);
```

`agni query --relations net.zero_link_step` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
