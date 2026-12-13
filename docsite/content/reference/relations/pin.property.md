---
title: "pin.property"
description: "a property stamped on a pin of a placed component at ingestion (role), with the kind of claim that set it (name, declared, datasheet) and its producer"
---

### What it is

`pin.property(ref_des, pin, key, value, source, producer)` yields one row per property stamped on a
pin of a placed component. `source` says what kind of claim set it, and `producer` names what made
it. Three kinds land here.

- A `name` claim: `role` as the pin's name reads, `power`, `ground`, `anode`, `cathode`, `gate`,
  `source` or `drain`, with a producer such as `vocab:anode`.
- A `datasheet` claim, with a params tier (agni issue 2417): `role` from the pin table's function,
  such as `power_in` or `bidirectional`, and `interface`, `signal` and `channel` where the table
  states them, producer `datasheet:<mpn>`.
- A `declared` claim from a pin assignment, `applies_to: pin`, which overrides the datasheet for a
  pack or a design, producer `assign:<name>`. `pin-claims-agree` reports one that differs.

It has the same shape as `net.property` and `component.property`, with the pin designator as a
second key. The design is in `architecture/names-intent-and-properties.md`.

### For hardware engineers

On `U1`, a pin named `VDD` reads as `power` and a pin named `GND` as `ground`. On a diode `D1`, a pin
named `A` reads as `anode`. The diode-only and transistor-only roles are read only on those classes,
since a bare `A` or `S` means something else on most parts.

### For software engineers

The rows hold the same answer as `pin.role`, with a source. The ingestion pass stamps
`ir.Component.pin_properties`, keyed by designator. A pin whose name reads no role has no entry.

### Go projector

`propertyFacts` in `stdlib/relations/facts.go` walks `Model.Components()` and emits a row per pin
property. It derives nothing.

### Datalog

Every power pin and the net it sits on:

```
pin.property(?c, ?p, "role", "power", ?s, ?by), pin.net(?c, ?p, ?n) => ?c, ?p, ?n
```
