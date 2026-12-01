---
title: "net.protect_harmed"
description: "A net whose reach holds a part a discharge could damage, or a second connector, which carries the discharge on to whatever mates with it."
---

### What it is

`net.protect_harmed(net)` yields one row per net whose discharge reach holds a part that `net.protect_damageable` names, or a second connector.

### For hardware engineers

It is the opposite of `net.nothing_to_protect`, and it names the nets an ESD rule goes on to judge.

### For software engineers

Two clauses. One joins `net.protect_reach` to `net.protect_damageable`, and one counts the distinct connectors on the reach and holds when there are two or more.

### Datalog

The connector-facing nets with something to protect:

```
net.connector_signal(?n), net.protect_harmed(?n) => ?n
```

### How it is defined

`net.protect_harmed(n: net)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
protect_harmed(?n: net) :- protect_reach(?n, ?o), component.net(?p, ?o), protect_damageable(?p);
protect_harmed(?n) :- entity(?n, "net"), ?k = count(distinct ?j) : { protect_reach(?n, ?o), component.net(?j, ?o), protect_connector(?j) }, ?k > 1;
```

`agni query --relations net.protect_harmed` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
