---
title: "8. The power tree"
description: "A board is fed by a cascade, not a supply. The first level where correctness comes from a declaration rather than from physics."
---

Every chapter so far asked about one thing, such as a capacitor, a net, a pin or a rating. This one asks about the board.

Read [chapter 3](../03-why-every-chip-needs-capacitors/) first for rails, and [chapter 7](../07-reading-a-datasheet/) for ratings.

This page teaches at [EE6](../levels/#systems-ee6), and the [levels page](../levels/) says what each level means.

## A board is fed by a cascade (EE6)

Power arrives at a connector as one voltage and has to become several. A processor core might run at 1.8 V, its I/O at 3.3 V, and a motor driver at 12 V. The tutorial board names its rails the other way round, `PMIC_CORE_3V3` and `PMIC_IO_1V8`.

So a board carries a chain of regulators, called the **power tree**. Read the tutorial board's tree off its regulators:

{{ agniRun "content/learn/runs/power-tree.yaml" }}

`U1` touches `PMIC_MAIN_12V0` and `PMIC_CORE_3V3`, and `U2` touches `PMIC_CORE_3V3` and `PMIC_IO_1V8`. Each stage takes the previous one's output as its input. The cascade is a deliberate trade. An efficient, noisy switcher takes the big step, and a quiet linear part cleans up a small one for a sensitive load.

{{ includeFile "figures/learn-08-voltage-staircase.svg" }}

[Chapter 1](../01-what-a-board-is-made-of/) already met two other nets in that output. R2 pulls the enable `PMIC_EN` high to turn the tree on. R3 feeds the power-good output `PMIC_PG` to the processor's reset. Neither carries power, and [chapter 9](../09-sequencing-and-straps/) covers both.

```mermaid
flowchart TB
  IN(["12 V at the connector"]) --> M["PMIC_MAIN_12V0"]
  M --> U1["U1, the switching stage"]
  U1 --> C["PMIC_CORE_3V3"]
  C --> U2["U2, the linear stage"]
  U2 --> IO["PMIC_IO_1V8"]
  EN["PMIC_EN, pulled high by R2"] -. "turns the tree on" .-> U1
  U1 -. "says it came up" .-> PG["PMIC_PG, through R3 to the processor reset"]
```

## Nothing here is a fact about the world (EE6)

Until now the netlist or a datasheet said what "correct" meant. Physics and the vendor had already decided.

A power tree has no such referent. **Nothing anywhere states that `PMIC_CORE_3V3` was supposed to be 3.3 V.** The name says so, and a name is a convention, not a measurement. A board with that rail at 5 V is self-consistent. Nobody meant to build it.

So the tool has to be *told* the intent, in a declaration beside the design:

```yaml
intent:
  nets:
    PMIC_MAIN_12V0: {nominal: 12.0, domain: main}
    PMIC_CORE_3V3:  {nominal: 3.3,  domain: io}
    PMIC_IO_1V8:    {nominal: 3.3,  domain: core}
```

and then it can check the board against it:

{{ agniRun "content/learn/runs/voltage-domains.yaml" }}

The third declaration is wrong on purpose. Its name says `PMIC_IO_1V8` is 1.8 V, and the declaration puts it at 3.3 V. `intent/voltage-domain-mismatch` confirms each declared rail is on the board. `volts-agreement` compares the declared 3.3 V with the 1.8 V in the name and reports the disagreement without picking a side.

{{ includeFile "figures/learn-08-two-sources.svg" }}

An intent file gives you checks the netlist cannot. In return you write down what you meant and keep it true as the design moves, so the layer is optional.

## Enough current to go round (EE6)

A rail has to supply everything hanging off it. A netlist does not say how much a part draws. The catalog splits this into two rules. This run uses a smaller fixture whose rails are `3V3` and `1V8`:

{{ agniRun "content/learn/runs/rail-budgets.yaml" }}

{{ includeFile "figures/learn-08-rail-budget.svg" }}

**Capacity** asks whether the supply meets the declared peak at all. `3V3`'s supply is rated 0.5 A against a declared 0.8 A, so it fails outright.

**Margin** asks whether it meets the peak with headroom. `1V8`'s supply is rated 0.9 A and clears the 0.8 A peak. A 1.2× margin factor asks for 0.96 A, and 0.9 A misses it. A rail sized to its exact worst case leaves nothing for tolerance, temperature, or next revision's extra load.

The margin rule reports `3V3` as **not-considered**, with the reason *"the supply is rated below the 0.8A peak itself, which rail-current-capacity reports rather than this rule"*. A rail that misses its peak also misses it with margin. Two naive rules would report one problem twice, at two severities. The margin rule declines and names the rule that owns the answer.

## What you can now answer

- Why a board has a chain of regulators rather than one supply, and why the chain usually starts with a switcher. *(EE6)*
- Why nothing in a netlist can tell you a rail is at the wrong voltage. *(EE6)*
- What a voltage-domain finding does *not* tell you, and why it cannot. *(EE6)*
- Why capacity and margin are two questions, and what a not-considered verdict is doing between them. *(EE6)*

## The rules this page explains

| Rule | Severity | What it checks against |
|---|---|---|
| [`intent/voltage-domain-mismatch`](../../reference/rules/intent-voltage-domain-mismatch/) | warning | each rail a declared domain names, against the board |
| [`volts-agreement`](../../reference/rules/volts-agreement/) | warning | a rail's declared voltage against its name and its regulator |
| [`intent/rail-current-capacity`](../../reference/rules/intent-rail-current-capacity/) | error | a rail's supply against the declared peak draw |
| [`intent/rail-current-margin`](../../reference/rules/intent-rail-current-margin/) | warning | the same, with a declared margin factor |
| [`rail-not-classified`](../../reference/rules/rail-not-classified/) | info | a rail the naming vocabulary could not classify at all |

The three `intent/` rules need a declaration, and needing one defines this level. Without an intent file a run reports them as needing design intent, not as passing. `rail-not-classified` is the exception. It checks read health of the naming conventions, not intent.

The next chapter, [sequencing and straps](../09-sequencing-and-straps/), covers the order the rails come up in, and what the parts read as they do.
