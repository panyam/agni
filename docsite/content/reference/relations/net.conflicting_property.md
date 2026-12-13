---
title: "net.conflicting_property"
description: "a name claim on a net that another assignment's claim contradicts, where neither beats the other, with the producer of each"
---

### What it is

`net.conflicting_property(net, key, value, producer, conflicts_with)` yields one row per name claim
on a net that another assignment's claim contradicts. `producer` made the claim, and
`conflicts_with` made a claim that sets the same key to a different value. Neither assignment
overrides the other, so neither claim counts. `net.property` lists neither, and the key has no
value from the name. The `assignment-overlap` rule reports each such pair of assignments once.

Two assignments that set a key to the same value do not conflict. They are two rows in
`net.property`. The design is in `architecture/names-intent-and-properties.md`, "When assignments
set the same key".

### For hardware engineers

A project adds an assignment, `rail-prefix`, that calls every net starting with a voltage a rail. On
`3V3_FB`, a regulator's feedback tap, the default pack's feedback assignment says `feedback`. Nothing
says which one is right, so both rows land here and the net is neither a rail nor a feedback tap
until the project resolves it. `yields_to: [feedback]` on `rail-prefix` resolves it, and then the
rail claim moves to `net.overridden_property`.

### For software engineers

The ingestion pass stamps every claim on `ir.Net.properties`. A claim in an unresolved overlap
carries `conflicts_with`, the producer of one claim that disagrees with it. With three assignments
setting three values, each row names one of the others. This relation reads the marked claims.

### Go projector

`propertyFacts` in `stdlib/relations/facts.go` sends each property to `net.property`,
`net.overridden_property` or this relation, by its `overridden_by` and `conflicts_with`.

### Datalog

Every net whose role is in dispute, and the two assignments that dispute it:

```
net.conflicting_property(?n, "role", ?v, ?p, ?with) => ?n, ?v, ?p, ?with
```
