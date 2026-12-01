---
title: "net.pullup_internal_connector"
description: "A connector on the line that the design declares internal, such as a module socket. The module across it may carry the pull-up, so a pull-up rule steps down (agni issues 1911, 1956)."
---

### What it is

`net.pullup_internal_connector(net, connector)` yields one row per connector on a line that the design declares internal.

### For hardware engineers

A module socket such as a Jetson board-to-board connector carries the line to a module that may hold the pull-up, and the baseboard alone cannot say. `i2c-pull-up` steps down on such a line and names the connectors (agni issues 1911, 1956). A connector a cable plugs into stays judged.

### For software engineers

A `net.pullup_part` of class `connector` that `component.exposed_connector` leaves out, which is how a design's `exposure: internal` intent reads. `check.PullUpOffBoard` names the connectors in natural order.

### Datalog

The lines that leave the board through a module socket:

```
net.pullup_internal_connector(?n, ?j) => ?n, list(distinct ?j)
```

### How it is defined

`net.pullup_internal_connector(n: net, j: component)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
pullup_internal_connector(?n: net, ?j: component) :- pullup_part(?n, ?j), component.class(?j, "connector"), not component.exposed_connector(?j);
```

`agni query --relations net.pullup_internal_connector` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
