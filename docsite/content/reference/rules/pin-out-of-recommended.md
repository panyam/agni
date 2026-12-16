---
title: "pin-out-of-recommended"
description: "A supply pin sits on a rail whose nominal voltage is outside that pin's own recommended operating range."
---

### Remedy

Bring this terminal's supply inside the range the datasheet gives for it. Where a part has several supplies, each carries its own window.

### What it means

A component is joined to a seeded datasheet spec. One of its supply pins is on a rail, and the
rail's voltage falls outside **that pin's own** recommended operating range, above its maximum or
below its minimum. The rail's voltage is what its claims say: its name, or a voltage the design's
intent declares. A claimed range is judged at both ends, so `VCC_IN` declared 12 V with a quarter's
tolerance claims 9 to 15 V and fails a recommended 10 to 24 V at its bottom (agni issue 2614).

![a supply pin on a rail outside that pin's own recommended range is flagged; each pin inside its own range is fine]({{.Site.PathPrefix}}/static/images/catalog/rules/pin-out-of-recommended.svg)

### Why engineers want it

Outside the recommended operating range the datasheet's guaranteed specifications no longer hold.
The part may still function, but margin, accuracy and lifetime are no longer assured, and the
failure is the kind that survives the bench and appears in the field.

`rail-nominal-out-of-recommended` cannot answer this for a part with more than one supply. It
declines outright, because the range is two-sided and applying the wrong terminal's window invents
an over- or under-voltage that is not there. That rule therefore leaves multi-supply parts
unchecked. This rule reads the range per terminal, so those parts are checked rather than skipped.

### Relationship to rail-nominal-out-of-recommended

They never both fire. This rule acts only on a part whose spec carries pin bindings, and
`rail-nominal-out-of-recommended` defers on exactly those parts. Its single-recommended-row
restriction still governs everything else.

### What it skips rather than guesses

Every input that cannot be trusted is a skip, never a guess:
- no MPN, unseeded MPN, no seeded set, or a spec with no pin bindings -> this rule is silent and
  the alias path answers instead;
- a design pin that does not resolve to exactly one spec pin -> skipped, for the reasons on
  `pin-exceeds-abs-max`;
- a supply pin on no net, or one with no comparable row bound to it by the datasheet -> skipped;
- limit rows that are under-specified or carry text-only conditions are not compared;
- a bound the datasheet did not state is not invented, so a row with only a maximum is checked only
  above, and a row with only a minimum only below;
- a rail whose claims state no voltage, neither by its name nor by the design's intent, is not
  compared.

### Query structure

join components to specs by MPN, resolve each supply pin onto a spec pin, and compare the rail's
nominal against the recommended-operating rows bound to that pin.

    select C in components where spec(C) has pin bindings
      for P in pins(C) where electrical_type(P) == power_in
        S = resolve_pin(spec(C), name(P), designator(P), package(C))   -- may refuse
        for R in recommended rows bound to S
          nominal(net(P)) > max(R) or nominal(net(P)) < min(R) -> finding

Reads: param.pin, param.pin_range, pin.electrical_type, net.name, on_net. Tier R.
