---
title: "net.no_connect"
description: "the net is one pin the design marks unconnected on purpose, such as a KiCad pin under a no-connect X"
---

### What it is

`net.no_connect(net)` yields one row for each net that holds one pin the design marks as left
unconnected on purpose. KiCad draws that mark as an X on the pin. A net of two or more pins never
holds a row, since a flagged pin wired to another pin is a design error rather than a statement.

### For hardware engineers

Say a regulator's spare VDD pin sits under a no-connect X, because its datasheet allows it. A rule
that demands something of a net, such as a driver, a pull-up or a capacitor, has nothing to judge
there. The designer already said the pin is unused. A rule skips a net with a row here, as the Go
rules do (agni issue 1244).

### For software engineers

The relation projects `check.DeliberatelyOpen` over `Nets()`, so a Go rule and a datalog rule agree
on which nets the designer left open. Write `not net.no_connect(?net)` in a rule body to leave such a
net out of both the findings and the considered set.
