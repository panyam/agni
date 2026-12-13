---
title: "intent/voltage-domain-mismatch"
description: "A rail a declared voltage domain names is absent from the design."
---

### Remedy

Add the declared rail, or key the intent row by a selector such as select: {pin: U4.VDDIO}, so the row finds the rail whatever it is called.

### What it means

The design intent declares voltage domains, named rails pinned to a nominal voltage ("these rails are
the 3.3V domain"). This rule fails when a rail the intent names is absent from the design.

Whether a present rail is at its declared voltage is `volts-agreement`'s question (agni issue 2416).
Each intent row's nominal is a declared claim on its rail, and that rule compares it with what the
rail's name says and what its regulator's datasheet says.

### Why engineers want it

A wrong assumption costs the most in the power tree. A domain rail that never got routed, or one that
was renamed, can leave a block unpowered or leave the declaration describing a rail that is not
there. The rule says which declared rails the design lacks.

### Impact

A power rail the intent names is missing, so the power tree does not match the intended
architecture, and the declaration's voltage lands on no net.

![a declared rail the design lacks is flagged; a declared rail on the design is fine]({{.Site.PathPrefix}}/static/images/catalog/rules/voltage-domain-mismatch.svg)

### Scope note

- A row keyed by a net name finds the net of that name. A rename makes the rail read as absent.
- A row keyed by a selector, such as `select: {pin: U4.VDDIO}`, finds its rail by where it is, so a
  rename keeps working. A selector that finds nothing is `selector-unmatched`'s finding, and this rule
  leaves that row not considered.
- A present rail passes. Its voltage is compared by `volts-agreement`, which does not consider a rail
  whose name states no voltage and no regulator claims one, since there is nothing to compare.
- The domains come from the declaration and are never derived from the netlist.
