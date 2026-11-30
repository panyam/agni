---
title: "component.value"
description: "a part's value as a number in its SI base unit (farads, ohms, henries), read from its value field or its part name"
---

### What it is

`component.value(ref_des, value)` yields one row per part with a value agni can read as a number. The
value is in its unit's SI base, so a 22uF capacitor answers 2.2e-05 with unit F and a 4k7 resistor
answers 4700 with unit Ω. A part with no value field, one that does not parse, or a bare number with
no unit answers nothing.

### For hardware engineers

A rule that adds up capacitance on a rail, or compares a pull-up against a datasheet's range, needs
the value as a number. Schematics write values as text (`4u7`, `100nF`, `C_4u7_25V_0402`), and agni
reads them the way the Go rules do, from the value field first and the part name second.

### For software engineers

A numeric projection keyed by ref-des, so it joins `component.class` and `component.net`. The unit
travels with each value, so `num.unit(?v, "F")` keeps the capacitors and a sum over farads never
adds ohms by accident.

### Go projector

`componentValueFacts` in `stdlib/relations/facts.go` walks `Model.Components()` and emits a row
where `check.ComponentValue` reads a number with a unit. The Go rules read the same function, so a
query and a rule see the same value.

### Datalog

The capacitance on each rail:

```
net.rail(?n), ?f = sum(?v) : { component.net(?c, ?n), component.class(?c, "capacitor"), component.value(?c, ?v) } => ?n, ?f
```
