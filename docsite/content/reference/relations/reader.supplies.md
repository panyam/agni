---
title: "reader.supplies"
description: "a capability the reader declared it computed, such as dnp, ref_des_collisions or junction_taps, so an absent row means the reader never looked rather than found nothing (agni issue 1964)"
---

### What it is

`reader.supplies(capability)` yields one row for each capability the reader declared it computed
while it read the design. The names are the reader's own, such as `dnp`, `ref_des_collisions`,
`junction_taps`, `range_labels`, `resolved_symbols` and `nets_missing_pins`. A row means the reader
looked. An absent row means it never looked, which is different from looking and finding nothing.

### For hardware engineers

Picture a board read from a netlist format with no do-not-populate flag. Every part then looks
fitted, because nothing said otherwise. A check that credits a pull-up resistor would count one
the assembly house never places. `reader.supplies("dnp")` says whether the reader kept the
format's own DNP flag. When it holds, a part with no DNP mark really is fitted. When it is absent,
the read cannot tell, and a careful check says so instead of trusting the silence.

Three readers declare `dnp`. A KiCad schematic carries a `dnp` token on each symbol. A KiCad board
from version 20230410 on carries one in each footprint's `attr` list. An IPC-2581 file with a BOM
marks each designator `populate`. A house field named DNP still reaches `component.dnp` on any
format whose reader keeps properties, but the reader cannot say it looked for one.

### For software engineers

This is a capability probe, like `design.has_nc_channel`, keyed by name. A negation over another
relation means "absent from the read", and Datalog cannot tell that from "absent from the board".
So a rule that reads `not component.dnp(?c)` as "fitted" guards on `reader.supplies("dnp")` first,
and the conjunction fails closed on a read that never looked. The same gate covers the other
reader-computed lists, such as `reader.ref_des_collision`, which is empty both when the reader
found no duplicate and when it never checked.

### Go projector

`readerSuppliesFacts` in `stdlib/relations/facts.go` emits one row per entry of
`Model.Supplied()`, which returns `ir.InputDiagnostics.supplied` as the reader wrote it. Each reader
declares its names where it builds its `InputDiagnostics`. `check.Capability` names the ones a rule
can gate on, such as `CapDNP` and `CapRefDesCollisions`, and `design.supplies_dnp` is the Spec
fact for `dnp`.

### Datalog

List what the reader looked for:

```
reader.supplies(?c) => ?c
```

Count a resistor as fitted only on a read whose format carries the DNP flag:

```
component.class(?r, "resistor"), not component.dnp(?r), reader.supplies("dnp") => ?r
```
