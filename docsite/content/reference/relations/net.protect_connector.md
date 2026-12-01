---
title: "net.protect_connector"
description: "A fitted connector a cable or a probe reaches, which the walk allows once."
---

### What it is

`net.protect_connector(component)` yields one row per fitted connector a cable or a probe reaches: an exposed connector or a test connector, when it is not also harmless.

### For hardware engineers

The discharge comes in through a connector, so the walk allows one. A second connector on the same reach carries the discharge on to whatever mates with it, and the board cannot see that part.

### For software engineers

`component.exposed_connector` or the `test_connector` class, fitted, and not in `net.protect_harmless`.

### Datalog

The connectors a discharge can enter through:

```
net.protect_connector(?j) => ?j
```

### How it is defined

`net.protect_connector(p: component)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
protect_connector(?p: component) :- component.exposed_connector(?p), not component.dnp(?p), not protect_harmless(?p);
protect_connector(?p) :- component.class(?p, "test_connector"), not component.dnp(?p), not protect_harmless(?p);
```

`agni query --relations net.protect_connector` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
