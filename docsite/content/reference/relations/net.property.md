---
title: "net.property"
description: "a property stamped on a net at ingestion (role, volts), with the kind of claim that set it (name, declared, datasheet) and its producer"
---

### What it is

`net.property(net, key, value, source, producer)` yields one row per claim on a net that counts. The
default pack claims two keys. `role` has one row per role the net carries, and `volts` has the
voltage its name states. A project's assignments add their own keys, such as `domain`. A claim that
another assignment beat is listed in `net.overridden_property` instead. A claim that another
assignment contradicts, where neither beats the other, is listed in `net.conflicting_property`, and
the key has no value from the name. `source` says what kind of claim set the row: `name`, `declared` or `datasheet`.
`producer` names what made the claim, such as `assign:voltage`, `datasheet:SYN-LDO-1V8` or
`format:ipc2581`. Two producers that agree on a value give two rows.

The design is in `architecture/names-intent-and-properties.md`. A name, a format declaration and a
datasheet are separate claims. Each one is kept with its source, so a rule can compare them.

### For hardware engineers

Take the net `PMIC_IO_3V3`. The lexicon reads it as a rail and reads 3.3 V off its name, so it has
two rows: `role` is `rail` and `volts` is `3.3`, both from `name`. If a datasheet also types a pin on
the net as a power input, the `role` row says `datasheet`, since a vendor's pin table is stronger
evidence than a name.

A regulator's feedback tap such as `12V_FB` gets one `role` row, `feedback`, and no `volts` row. The
12 in its name is the voltage of the rail the regulator makes, and the tap sits near the regulator's
internal reference. The default pack's feedback assignment overrides rail and voltage, so those two
claims are in `net.overridden_property`.

### For software engineers

The ingestion pass stamps `ir.Net.properties` once, and this relation reads them. Each property
also carries its origin (`builtin`, `conventions`, a source format or `datasheet`), a content hash
of the lexicon, and the pattern or pin that set it. Those are on the wire in `ir.Net.properties`, not
in this relation. The producer is a token for a query to match on, and the pattern is a sentence for
a person to read. `value` is text, so `volts` is `"3.3"`. A numeric comparison reads
`net.nominal_voltage` or `net.signal_level` until keys get types (agni 2413).

### Go projector

`propertyFacts` in `stdlib/relations/facts.go` walks `Model.Nets()` and emits a row per property.
It derives nothing, so a hand-built IR that skipped ingestion has no rows.

### Datalog

Every rail whose role came from a name alone:

```
net.property(?n, "role", "rail", "name", ?p) => ?n, ?p
```

Every net's stated voltage:

```
net.property(?n, "volts", ?v, ?s, ?p) => ?n, ?v, ?s, ?p
```
