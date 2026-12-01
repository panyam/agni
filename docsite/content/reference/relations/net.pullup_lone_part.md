---
title: "net.pullup_lone_part"
description: "The one part on a line that only test points share, such as a multiplexer's unused channel. No second device uses the bus, so nothing on it needs a pull-up (agni issues 1911, 1956)."
---

### What it is

`net.pullup_lone_part(net, component)` yields one row per line with exactly one `net.pullup_part` and at least one fitted test point, naming that part.

### For hardware engineers

A multiplexer's unused channel is one case. No second device uses the bus, so nothing on it needs a pull-up, and `i2c-pull-up` steps down (agni issues 1911, 1956).

### For software engineers

Counts the distinct `net.pullup_part` rows per line and requires a fitted `test_point` on one of the `net.joined` nets.

### Datalog

The lines only one part uses:

```
net.pullup_lone_part(?n, ?p) => ?n, ?p
```

### How it is defined

`net.pullup_lone_part(n: net, p: component)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
pullup_lone_part(?n: net, ?p: component) :- pullup_part(?n, ?p), ?k = count(distinct ?q) : { pullup_part(?n, ?q) }, ?k = 1, joined(?n, ?o), component.net(?tp, ?o), component.class(?tp, "test_point"), not component.dnp(?tp);
```

`agni query --relations net.pullup_lone_part` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
