---
title: "net.protect_harmless"
description: "A part a discharge cannot harm: a passive, a TVS or a Zener clamp."
---

### What it is

`net.protect_harmless(component)` yields one row per part a discharge cannot damage: a passive, a TVS diode or a Zener.

### For hardware engineers

A TVS or a Zener is there to take the discharge, and a passive passes it on. So a net whose reach holds only these, plus one connector, has nothing to protect.

### For software engineers

`net.protect_passive` plus the `tvs` and `zener` classes of `component.class`.

### Datalog

The clamps on a net:

```
net.protect_harmless(?p), component.net(?p, "USB_DP"), component.class(?p, "tvs") => ?p
```

### How it is defined

`net.protect_harmless(p: component)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
protect_harmless(?p: component) :- protect_passive(?p);
protect_harmless(?p) :- component.class(?p, "tvs");
protect_harmless(?p) :- component.class(?p, "zener");
```

`agni query --relations net.protect_harmless` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
