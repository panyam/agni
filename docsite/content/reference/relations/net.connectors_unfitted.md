---
title: "net.connectors_unfitted"
description: "An exposed connector on a net whose exposed connectors are all marked do-not-populate, one row per connector. The assembled board has no way in through any of them, so an ESD rule steps down."
---

### What it is

`net.connectors_unfitted(net, connector)` yields one row per exposed connector on a net whose
exposed connectors are all marked do-not-populate. A net with no exposed connector answers nothing,
and so does a net with any fitted one.

### For hardware engineers

A board can carry a socket footprint it never fits, while the IC behind the socket is fitted.
Glasgow's J6 to J9 are one case. The assembled board has no way in through an empty socket, so an
ESD rule has nothing to judge on that net. `esd-protection` and `esd-clamp-not-tvs` read this member
and answer not-considered, naming the connectors (agni issue 1912).

### For software engineers

The exposed connectors on a net that also carry `component.dnp`, kept only where
`net.connector_fitted` does not hold. Rows are one per (net, connector), so a Go rule groups them by
net. This is the first circuit shape a Go rule reads from the library rather than from a Go helper
(agni issue 1956).

### Datalog

The nets an ESD rule steps down on, with their connectors:

```
net.connectors_unfitted(?n, ?j) => ?n, list(distinct ?j)
```

### How it is defined

`net.connectors_unfitted(n: net, j: component)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
connectors_unfitted(?n: net, ?j: component) :- component.net(?j, ?n), component.exposed_connector(?j), component.dnp(?j), not connector_fitted(?n);
```

`agni query --relations net.connectors_unfitted` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
