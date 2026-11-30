---
title: "net.connector_fitted"
description: "A net carrying an exposed connector the assembled board fits, so a cable can reach it."
---

### What it is

`net.connector_fitted(net)` holds for each net with at least one exposed connector that the
assembled board fits. An exposed connector is one the design intent does not declare internal
(`component.exposed_connector`). A net with three fitted connectors answers once.

### For hardware engineers

A cable or a hand reaches the board through a fitted connector. A connector footprint the build
leaves empty is copper with no way in. This member separates the two, and
`net.connectors_unfitted` reads it to find the nets where every way in is left off.

### For software engineers

A semi-join of `component.net` with the exposed connectors, minus the ones `component.dnp` marks.
Negating it needs something else in the body to range over nets first.

### Datalog

Nets with a fitted exposed connector:

```
net.connector_fitted(?n) => ?n
```

### How it is defined

`net.connector_fitted(n: net)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
connector_fitted(?n: net) :- component.net(?j, ?n), component.exposed_connector(?j), not component.dnp(?j);
```

`agni query --relations net.connector_fitted` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
