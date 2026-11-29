---
title: "bus-not-modeled"
description: "A bus's member signals are not resolved into distinct nets."
---

### Remedy

Resolve the bus into its member nets, usually by labelling each member at its tap or by declaring the bus on its hierarchical port. Until then, connectivity over those signals is unmodelled and any diff or highlight across them is unreliable.

### What it means

A bus on the schematic has member signals that are NOT all resolved into distinct nets. The bus may
be a gEDA `U` segment, a KiCad range-bus label, an xschem `NAME[n:0]` label, or an EDIF `array`
port. It names a set of members. A range `DATA[7:0]` expands to `DATA0..DATA7`, and KiCad spells it
`DATA[0..7]`. The finding fires when one or more of those members is not a net in the read, or when
the reader could not determine the members at all.

### Why engineers want it

A bus is a drawing shorthand, where one line stands for many signals. Every downstream answer, such
as a diff, a rule or a highlight, needs each member to end up as its own net. On a flat sheet that
already happens. KiCad requires a member label on every bus tap, so the members form nets by name
and the bus is effectively modeled. The finding is SILENT there. It fires
where the members are genuinely unresolved, so the read-gap is visible instead of silent.

### Impact

Corrupt or missing connectivity for the unresolved members, with no other symptom until
a rule misfires or a diff lies. Info severity because the cause is the reader, not the design.

![a bus whose members each resolve to a net is fine; one whose members are unresolved is flagged]({{.Site.PathPrefix}}/static/images/catalog/rules/bus-not-modeled.svg)

### Members are matched by name

Resolution is checked by member NAME. A flat sheet's member labels are bare
(`DATA0`), so they match the bus's expanded members and the bus reads as resolved. A hierarchy read
qualifies a sheet-local member per instance (`/amp1/DATA0`). Where the bus crosses a sheet pin, each
member joins the parent's net, so the reader renames it to the net that carries it, and the child's
`/sub/DATA0` reads as `/DATA0` (agni issue 1113). A member no net carries keeps its qualified name,
and the rule flags it, since that member's connectivity is lost. We verified both cases against
`kicad-cli sch export netlist`.

### Scope note

A KiCad `bus_alias` declaration is a member list, not a bus. Its members become nets only as
`PREFIX.MEMBER` where a group bus (`I2C7{I2C}`) uses it, so the declaration is not checked.
Checking it by its bare member names fired on every alias of the Jetson baseboard (agni issue 939).
Group buses are not checked either, since KiCad lets a group leave members unbroken-out.

The rule detects a bus and checks its members, and stops there. Drawing the bus trunk is the
renderer's job (WS7-042).

### Query structure

report each bus whose members are not all present as nets.

    select B in unmodeled_buses where exists M in members(B) : not net_exists(M)

Reads: bus.construct (a reader diagnostic), net.names. Tier P.
