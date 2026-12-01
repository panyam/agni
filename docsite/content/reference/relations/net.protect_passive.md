---
title: "net.protect_passive"
description: "A passive part by any of its classes: a resistor, capacitor, inductor, ferrite, fuse, thermistor or test point."
---

### What it is

`net.protect_passive(component)` yields one row per part that carries a passive class: a resistor, capacitor, inductor, ferrite, fuse, thermistor or test point.

### For hardware engineers

A passive part passes a discharge on or soaks it up, and nothing in it breaks the way an IC input does. The discharge walk crosses passives and counts them as harmless.

### For software engineers

One clause per class over `component.class`, so a part answers when any of its class tags is passive. A ferrite answers through `ferrite` and through `inductor`.

### Datalog

Every passive on a net:

```
net.protect_passive(?p), component.net(?p, "SDA") => ?p
```

### How it is defined

`net.protect_passive(p: component)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
protect_passive(?p: component) :- component.class(?p, "resistor");
protect_passive(?p) :- component.class(?p, "capacitor");
protect_passive(?p) :- component.class(?p, "inductor");
protect_passive(?p) :- component.class(?p, "ferrite");
protect_passive(?p) :- component.class(?p, "fuse");
protect_passive(?p) :- component.class(?p, "thermistor");
protect_passive(?p) :- component.class(?p, "test_point");
```

`agni query --relations net.protect_passive` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
