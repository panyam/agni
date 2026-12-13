---
title: "pin.property"
description: "a property stamped on a pin of a placed component at ingestion (role), with the kind of claim that set it (name, declared, datasheet) and its producer"
---

### What it is

`pin.property(ref_des, pin, key, value, source, producer)` yields one row per property stamped on a
pin of a placed component. One key is stamped today. `role` is the role the pin's name reads as:
`power`, `ground`, `anode`, `cathode`, `gate`, `source` or `drain`. `source` says what kind of claim
set it, and `producer` names the vocabulary that matched, such as `vocab:anode`.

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
