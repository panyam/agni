---
title: "net.protect_damageable"
description: "A fitted part a discharge could damage: anything else, an IC, an LED or a part with no class."
---

### What it is

`net.protect_damageable(component)` yields one row per fitted part a discharge could damage: every part on a net that is neither harmless nor a connector the walk allows, a virtual power symbol aside.

### For hardware engineers

An IC, an LED and a part with no class all count. So does a connector declared internal, since the module across it holds parts the board cannot see.

### For software engineers

A part on some net that `component.dnp`, `net.protect_harmless` and `net.protect_connector` all leave out, and whose ref-des does not start with `#`.

### Datalog

The parts a discharge into a net could reach and damage:

```
net.protect_reach("USB_DP", ?o), component.net(?p, ?o), net.protect_damageable(?p) => ?p
```

### How it is defined

`net.protect_damageable(p: component)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
protect_damageable(?p: component) :- component.net(?p, _), not component.dnp(?p), not str.prefix(?p, "#"), not protect_harmless(?p), not protect_connector(?p);
```

`agni query --relations net.protect_damageable` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
