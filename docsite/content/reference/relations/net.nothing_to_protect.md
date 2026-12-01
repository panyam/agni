---
title: "net.nothing_to_protect"
description: "A net where a discharge reaches no part it could damage: only passives, clamps, its one connector and the rails beyond them. An ESD rule steps down on it (agni issues 1913, 1956)."
---

### What it is

`net.nothing_to_protect(net)` yields one row per net where a discharge reaches no part it could damage. Its reach holds only passives, TVS or Zener clamps, at most one connector and the rails beyond them.

### For hardware engineers

A USB-C shell tied to ground through a capacitor and a resistor is one case. A connector pin strapped to a rail by one resistor, like an SFP module's rate select, is another. `esd-protection` and `esd-clamp-not-tvs` read this member and answer not-considered on such a net, since there is nothing behind the pin to protect (agni issues 1913, 1956).

### For software engineers

Every net that `net.protect_harmed` leaves out. It replaced a Go walk in `core/check`, and `stdlib/lib/shapes_parity_test.go` holds it to a copy of that walk on Glasgow and Jetson.

### Datalog

The connector-facing nets an ESD rule steps down on:

```
net.connector_signal(?n), net.nothing_to_protect(?n) => ?n
```

### How it is defined

`net.nothing_to_protect(n: net)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
nothing_to_protect(?n: net) :- entity(?n, "net"), not protect_harmed(?n);
```

`agni query --relations net.nothing_to_protect` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
