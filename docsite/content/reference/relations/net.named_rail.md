---
title: "net.named_rail"
description: "the source marks the net a rail, by a power symbol, power port, power flag, declared role or a global label on a rail name"
---

### What it is

`net.named_rail(net)` yields one row for each net the source marks as a rail. A source marks a rail
by a power symbol, a power port, a board plane, a power flag or a declared role, or by a global label on a net whose
name reads as a rail or a ground. A rail the naming lexicon guesses from the name alone holds no row.

### For hardware engineers

Say a KiCad schematic draws a `+3V3` power symbol, an OrCAD export drops a `P5V` power port, and an
IPC-2581 file puts `N$17` in its POWER net class. An Allegro board gives `VDD_CORE` a plane of its
own (agni issue 1991), and an Altium board pours `+3V3_A` on an inner layer (agni issue 1996). Each one is a rail the designer drew as a rail, and each holds a row here. A signal drawn with a global label, such as `DATA0`, holds none. `bulk-cap`
judges these nets and leaves the rest alone (agni issues 426 and 1958).

### For software engineers

The relation projects `check.MarksNamedRail` over `Nets()`, so a datalog rule and the Go rules agree
on which nets the source names as rails. Each reader turns its own format's mark into one IR
attribute, `declared_role`, and this relation reads that attribute instead of a list of formats. It
differs from `net.rail`, which also holds a net whose name only looks like a rail.

### Go projector

`namedRailFacts` in `stdlib/relations/facts.go` calls `check.MarksNamedRail` for each net. It emits
one row per marked net, and none on a netlist that marks no rail, such as a plain EDIF netlist with no
power ports.

### Datalog

The named rails a design marks:

```
net.named_rail(?n) => ?n
```

A rail the lexicon reads from its name that the source never drew as a rail:

```
net.rail(?n), not net.ground(?n), not net.named_rail(?n) => ?n
```
