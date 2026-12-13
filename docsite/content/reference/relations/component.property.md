---
title: "component.property"
description: "a property stamped on a component at ingestion (class), with the kind of claim that set it (name, declared, datasheet) and its producer"
---

### What it is

`component.property(ref_des, key, value, source, producer)` yields one row per property stamped on a
placed component. One key is stamped today. `class` has one row per device class the component
carries. `source` says what kind of claim set the row: `name` or `datasheet`. `producer` is
`vocab:class` for the classifier and `datasheet:<mpn>` for a datasheet.

It has the same shape as `net.property` and `pin.property`. The design is in
`architecture/names-intent-and-properties.md`.

### For hardware engineers

A diode `D3` that reads as a TVS has two `class` rows, `tvs` and `diode`, both from `name`, since
the lexicon read its designator and part text. When a seeded datasheet supplies the class, the row
says `datasheet` instead.

### For software engineers

The rows mirror `ir.Component.device_classes` with each tag's source. `component.class` answers the
same classes without the source, and it stays.

### Go projector

`propertyFacts` in `stdlib/relations/facts.go` walks `Model.Components()` and emits a row per
property. It derives nothing.

### Datalog

Components whose class only a datasheet established:

```
component.property(?c, "class", ?k, "datasheet", ?p) => ?c, ?k, ?p
```
