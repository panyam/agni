---
title: "bulk-cap"
description: "A named power rail carries no capacitor at all (no bulk reservoir)."
---

### Remedy

Add a bulk reservoir capacitor where the rail enters, sized from the load step the rail has to absorb and from the regulator's own stability requirement.

### What it means

Every named power rail should carry at least one capacitor. A named power
rail is a net that an author gave a power symbol or asserted with a power flag,
or a net whose source declares it a power net.

### Why engineers want it

Decoupling is per-pin; bulk capacitance is per-rail. A rail with
no capacitance at all sags on every load step, and LDO datasheets require an output
capacitor for loop stability. This is the aggregate per-rail complement to
decoupling-present.

### Impact

Rail droop under transients, regulator instability, resets that only reproduce
under real load patterns.

![A power rail with no capacitor anywhere is flagged; a rail carrying bulk and decoupling caps is fine]({{.Site.PathPrefix}}/static/images/catalog/rules/bulk-cap.svg)

### Scope note

Rail identity is a rail role the source declares, a power flag, or a global label on a net whose
name reads as a rail, not pin directions, so a rail feeding only passives is still covered. A global label alone is
not enough, because many boards draw signals with global labels, and on three public boards those
signals were most of this rule's findings (agni issue 1252). decoupling-present quantifies over
power-input pins instead, and the two deliberately overlap on a rail that has power pins and no caps.
Ground nets are excluded, by role or by name where no role was stamped. Every rail's capacitors end
ON ground, so "ground has no bulk cap" is not a defect. Unresolved external nets are skipped (the cap
may live in an unread sheet).

Each format marks a rail in its own way, and the reader turns that mark into one IR fact, the net's
declared role (agni issues 426 and 1958). KiCad, xschem and gEDA draw a power symbol. An OrCAD
Capture design draws one too, and its EDIF export writes it as a page port. IPC-2581 declares a power
net with `netClass="POWER"`. An Allegro `.brd`, an ODB++ job and an Altium `.PcbDoc` each say which
net owns a power or ground plane (agni issue 1991). Many boards have no plane and pour their supplies
on signal layers instead. A pour counts only on a net whose name reads as a rail or ground, because a
sense line or a guard ring can own a pour too, and foxbms pours its cell-feedback nets on an inner
layer (agni issue 1996). Each becomes a declared rail, or a declared ground on a ground name or a
KiCad ground symbol such as `power:GND`. A plain EDIF netlist marks no rail at all. On a design where no net carries any of these marks the rule
reports not-applicable with a reason (the `named_rails` capability), because an empty considered set
there would claim that nothing was in scope. `net.named_rail` lists the nets the rule treats as
named, and `design.has_named_rails` is the capability's twin. Distinguishing
bulk from local decoupling by value is a datasheet-joined refinement (WS10).

A capacitor across a fitted zero-ohm link counts as on the rail, because the link joins two names
for one rail (agni issue 1015). A 0 Ohm resistor often splits a converter's output node from the
rail it feeds. The resistor sizes the current path or lets a bench measure it, and the capacitors sit
on the converter's side. A link counts when its value is zero ohms. That includes a library that
wrote the value as its part name, such as `R_0R_22.4A_0603`, which ingestion reads as 0 Ohm (agni
issue 1115). The walk
never crosses into a ground, and a series resistor of any other value still ends the rail. A pass
names the link beside the capacitor.

A rail whose only load sits across a connector the design declares internal is not considered,
and the reason names the connector (agni issue 1914). Jetson flags the module's backup-battery feed
with a power flag. A Schottky from `+3V3_AON` and 2k2 from the coin cell feed it, and its one load is
the module across J1, which holds its own reservoir. Passives, diodes and clamps on the net do not
count as loads. An IC on the net, or a load across an exposed connector such as a USB VBUS output,
keeps the rail judged.
[Circuit shapes a rule steps down on](https://panyam.github.io/agni/build/circuit-shapes/) lists this
shape beside the others.

### Query structure

select rails by fact, require a capacitor member.

    select N in nets where (power_symbol(N) or power_driven(N)
        or ((global(N) or declared_rail(N)) and rail(N)))
      and not ground_name(N) and not rail_capacitor(N)

Reads: component.class, net.attributes (global, power_driven, external, declared_role), net.names (the
ground-name skip), on_net, pin.electrical_type (a power symbol's virtual pin). Tier R.
