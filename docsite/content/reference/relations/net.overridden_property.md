---
title: "net.overridden_property"
description: "a claim on a net that another assignment's overrides beat, with the producer of each"
---

### What it is

`net.overridden_property(net, key, value, producer, overridden_by)` yields one row per claim on a net
that another assignment beat. `producer` made the claim and `overridden_by` beat it. The beaten claim
is kept so a reader can ask why it does not count. `net.property` lists the claims that count, and
the rules read those.

An assignment's `overrides:` names the assignments it beats. On a net that both match, every claim
of the beaten assignment lands here. The design is in `architecture/names-intent-and-properties.md`,
"When assignments set the same key".

### For hardware engineers

Take `12V_FB`, a buck converter's feedback tap. The default pack's rail assignment matches its `12V`
prefix and claims `role` is `rail`. The voltage assignment reads `12` off it. The feedback assignment
matches its `_FB` suffix and overrides both, since the tap sits near the regulator's internal
reference and the 12 is the voltage of the rail the regulator makes. So `12V_FB` has two rows here,
`role=rail` and `volts=12`, each overridden by `assign:feedback`, and `net.property` lists
`role=feedback` alone.

### For software engineers

The ingestion pass stamps every claim on `ir.Net.properties`, and a beaten one carries
`overridden_by`. This relation reads the marked ones. An override beats the whole assignment on that
net, every key it sets.

### Go projector

`propertyFacts` in `stdlib/relations/facts.go` sends each property to `net.property` or to this
relation by its `overridden_by`.

### Datalog

Every net whose name reads as a rail but is not one:

```
net.overridden_property(?n, "role", "rail", ?p, ?by) => ?n, ?by
```
