---
title: "intent/selector-unmatched"
description: "A design intent row finds its net by a selector, and the selector finds no net."
---

### Remedy

Point the row's selector at a pin the design has, such as the part's supply pin as it is named in its symbol, or key the row by the net's name.

### What it means

A row of the design's intent finds its net by a selector rather than by the net's name, and the
selector finds no net. The row `io_rail: {select: {pin: U4.VDDIO}, nominal: 1.8}` reads the net on
U4's pin named VDDIO. If U4 has no such pin, or the pin is on no net, the row's declarations land
nowhere.

![a selector naming a pin the part does not have is flagged; a selector naming U4's VDDIO pin finds its rail and is fine]({{.Site.PathPrefix}}/static/images/catalog/rules/selector-unmatched.svg)

### Why engineers want it

A row keyed by a net's name stops working when the net is renamed. A selector keeps working,
because it finds the rail by where it is: the net on U4's VDDIO pin is the IO rail whatever it is
called (agni issue 2416). Rename `PMIC_IO_1V8` to `BLAH_3V0`, and the row still finds the rail and
declares 1.8 V on it, so `volts-agreement` reports the move to 3.0 V.

A selector can still miss. The part was replaced by one that names the pin `VIO`, or the pin was
left unconnected. Then the row says nothing about the design, and this rule says so rather than
letting the declaration vanish.

### Impact

A row that lands on no net compares nothing. A rail meant to be 1.8 V could move to any voltage,
and no rule would see a declaration to compare against.

### Scope note

- A pin selector is `REF.PIN`. `PIN` is the pin's name in the part type, or its designator.
- Several pins of that name on different nets select nothing, and the reason names the nets.
- A row that finds its net passes, and the witness names the net.
- A selector row declares `nominal` and `domain` today. A budget, a protection, a level or a pull-up
  reach on a selector row is a load error.
