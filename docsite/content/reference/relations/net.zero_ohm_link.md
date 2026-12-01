---
title: "net.zero_ohm_link"
description: "A fitted zero-ohm resistor. The netlist splits a net at it, and the circuit does not."
---

### What it is

`net.zero_ohm_link(component)` yields one row per fitted resistor whose value is zero ohms.

### For hardware engineers

A 0 Ohm resistor is a jumper. The netlist gives each side its own net, while the circuit has one node, so a question about a line has to follow it across.

### For software engineers

A `resistor` that is not a `thermistor`, not `component.dnp`, and whose `component.value` reads 0 in `Ω` through `num.unit` and `num.value`.

### Datalog

The zero-ohm links on a board:

```
net.zero_ohm_link(?r) => ?r
```

### How it is defined

`net.zero_ohm_link(r: component)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
zero_ohm_link(?r: component) :- component.class(?r, "resistor"), not component.class(?r, "thermistor"), not component.dnp(?r), component.value(?r, ?v), num.unit(?v, "Ω"), num.value(?v, ?x), ?x = 0;
```

`agni query --relations net.zero_ohm_link` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
