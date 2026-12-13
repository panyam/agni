---
title: "pin-claims-agree"
description: "A pin assignment overrides what the part's datasheet says of a pin."
---

### Remedy

Confirm the override is meant. Remove the pin assignment if the datasheet is right for this board.

### What it means

A pin assignment overrides what a part's datasheet says of one of its pins, and the two differ. A
dual CAN transceiver's pin table says its STB pin is the CAN standby control. A board drives STB
from a microcontroller's GPIO and says so with a pin assignment:

```yaml
lexicon:
  assign:
    - name: stb-gpio
      applies_to: pin
      pin: {part: SYN-CAN-DUAL, pin: STB}
      sets: {interface: GPIO}
```

The rule reports the override at info severity, naming the declared claim and the datasheet's.

![a pin assignment that sets STB's interface to GPIO against a datasheet saying CAN is reported; an assignment the datasheet agrees with is fine]({{.Site.PathPrefix}}/static/images/catalog/rules/pin-claims-agree.svg)

### Why engineers want it

A part's pin table is a fact about the part, the same on every board. A board sometimes uses a pin
another way, and the override is how it says so (agni issue 2417). Every rule that reads the pin
reads the override from then on, so a reviewer should see that the board departed from the
datasheet, and where.

### What it skips rather than guesses

- A pin with no declared claim is not considered.
- A declared key the datasheet states nothing about passes, since there is nothing to compare.
- Values compare without regard to case.
- Without a params tier there are no datasheet pin claims, so every override passes.

### Query structure

    select P in pins where declared_claims(P) is not empty
      exists key k where declared(P, k) != datasheet(P, k) -> info finding naming both

Reads: pin.property. Tier R.

### For software readers

A library documents a function's contract, and a caller wraps it to behave differently in one place.
That is fine, and a code review still wants to see every such wrapper. This rule lists them.
