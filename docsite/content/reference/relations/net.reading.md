---
title: "net.reading"
description: "one key of a net read from its counting claims as effective, max or min, with the producer of the claim it used"
---

### What it is

`net.reading(net, key, reading, value, num, producer)` yields one key of a net, read from the claims
that count in the way a rule states. `reading` is `effective`, `max` or `min`, and `producer` made the
claim the reading used. `value` is the reading as text. `num` is the same reading as a number for a
numeric key, so a query can compare it, and it is absent for a key such as `role`. Every key with a counting claim has an `effective` row. A numeric key such as
`volts` also has `max` and `min` rows.

- `effective` takes the first claim present: derived from a datasheet, then declared, then the
  name.
- `max` takes the highest value across every claim and its range.
- `min` takes the lowest.

A rule that needs one value reads it through one of these, so the reading is visible in the rule and
in its findings. Claims that disagree are the `volts-agreement` rule's question, so a rule reading a
value never has to report the disagreement. The design is in
`architecture/names-intent-and-properties.md`, "Validation".

### For hardware engineers

Rev 2b of the properties example keeps the name `PMIC_IO_1V8` on a 3.0 V LDO whose datasheet says
2.94 to 3.06 V. `effective` reads 3, from `datasheet:SYN-LDO-3V0`. `max` reads 3.06 from the same
claim, and an absolute-maximum rule reads that. `min` reads 1.8, from the name, and a brown-out rule
reads that.

### For software engineers

The relation reads `Model.NetClaims` through `classify.ReadProperty`, the same reading a Go rule
calls. A claim an override beat, or one in an unresolved overlap, is never read.

### Go projector

`readingFacts` in `stdlib/relations/facts.go`.

### Datalog

Every net whose highest voltage claim is above 5 V, and the claim it came from:

```
net.reading(?n, "volts", "max", ?t, ?v, ?p), ?v > 5 => ?n, ?v, ?p
```
