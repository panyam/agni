---
title: "design.has_named_rails"
description: "one row when any net carries a named-rail mark (the named_rails capability)"
---

### What it is

`design.has_named_rails(present)` yields exactly one row, with the value `true`, when any net in the
design carries a named-rail mark (`net.named_rail`), and zero rows otherwise. It is a design-level
flag, the queryable twin of the `named_rails` capability.

### For hardware engineers

A KiCad schematic draws its rails with power symbols, and an IPC-2581 file declares them by net
class. A plain EDIF netlist with no power ports marks none, so a check asking about named rails has
nothing to judge there. This flag says which case a design is in. An empty answer from a rail check
means something different on a design with no row here.

### For software engineers

This is a capability probe over the whole design, like `design.has_nc_channel`. A rule reads it as
`design.has_named_rails(?_)`. An absent row makes the enclosing conjunction yield nothing, so the
guard fails closed. `bulk-cap` uses the same test through its `named_rails` capability, and reports
not-applicable rather than a clean pass on a design that names no rail.

### Go projector

`namedRailFacts` in `stdlib/relations/facts.go` emits this row beside the `net.named_rail` rows,
whenever it emits at least one of them. It reads `check.MarksNamedRail`, the same test
`check.NamesRails` makes for the capability.

### Datalog

Probe the flag directly (one row `true`, or empty):

```
design.has_named_rails(?present) => ?present
```

Gate a rail question on it, so the question stays silent on a netlist that names no rail:

```
net.named_rail(?n), not component.net(?_, ?n), design.has_named_rails(?present) => ?n
```
