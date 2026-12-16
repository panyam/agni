---
title: "7. Reading a datasheet like a type signature"
description: "A datasheet is a contract with two very different kinds of number in it. Which one you are reading changes what a violation means."
---

Every chapter so far was answerable from the netlist. This one needs answers from a second document, outside the design.

Read [chapter 1](../01-what-a-board-is-made-of/) first, and [chapter 3](../03-why-every-chip-needs-capacitors/#the-numbers-ee5) for a first look at a rating.

This page teaches at [EE5](../levels/#numbers-ee5), and the [levels page](../levels/) says what each level means.

## A part is a contract (EE5)

A datasheet is a **type signature** for a part. It states what the part promises and what it requires in return. Meet the requirements and the promises hold. Go outside them and the vendor claims nothing.

The analogy breaks at the violation. A type error refuses to compile. A datasheet violation refuses nothing. The board gets built, and the part does something the vendor never characterised, perhaps "fine on this unit today".

## Two numbers that look alike (EE5)

Here is the seeded data for the two regulators on the tutorial board:

{{ agniRun "content/learn/runs/datasheet-rows.yaml" }}

`U1` has **two** VIN numbers, from different pages of the same document.

| Number | Page | What it means |
|---|---|---|
| 36 V, **absolute maximum** | 3 | A damage threshold. Beyond it you may destroy the part, and the vendor never evaluated its other promises up there. It is not a design target. |
| 32 V, **recommended operating maximum** | 4 | The contract. Inside it, every other number in the datasheet applies: efficiency, output accuracy, thermal figures. |

The gap is deliberate margin. Use the bigger number and the board works on the bench and fails in the field. This is probably the most common datasheet mistake, so the parameter layer records `limit_kind` on every row.

{{ includeFile "figures/absolute-maximum-rating.svg" }}

The rows also carry **conditions**, `TA = 25C` here, unprinted by the query above. A number holds only under the conditions of its measurement, so 25°C says little about 85°C in a sealed enclosure.

## A third number, which promises nothing (EE5)

Both numbers above are promises. A datasheet prints a third kind that promises nothing, and readers most often mistake it for a fact.

Both regulators state an output voltage:

{{ agniRun "content/learn/runs/typical-values.yaml" }}

`U1` outputs 3.3 V, the number on the `+3V3` rail label and in your power budget. It is a **typical** value, roughly what a mid-run part does at room temperature with a modest load. Your part is in spec anywhere inside the tolerance, and this row does not state the tolerance.

{{ includeFile "figures/learn-07-typical-spread.svg" }}

Use a typical where an average serves, such as estimating draw, sizing a heatsink, or checking a rail label. Never design a threshold against it.

Ask for it as a limit, and the layer refuses:

{{ agniRun "content/learn/runs/typical-not-a-limit.yaml" }}

Two rows, no number. `param.max` reports ceilings, and a typical is not one. The row shows no number rather than zero, and ordering refuses to compare an absent value with a present one. A threshold written against a missing number cannot silently pass.

`U2`'s 1.8 V also comes from an untranscribed placeholder at confidence 0.3. The provenance section below covers that second reason for doubt.

## The comparison (EE5)

With ratings available, `supply-exceeds-abs-max` can compare them against the rails:

{{ agniRun "content/learn/runs/abs-max-verdicts.yaml" }}

`U1` sits on 12 V against a 36 V maximum and passes. `U2` sits on the 3.3 V rail against a 3 V maximum and fails.

`U3`, `U4` and `U5` have supply pins and no seeded spec. The rule says so for each pin rather than skipping the part, and a review lists them as missing datasheet values.

Both judged verdicts state both numbers. Nobody can check "exceeds its rating". Anyone can check "3.3 V exceeds the absolute maximum of 3 V" against the document, and that habit is EE5 in miniature.

## Where did the number come from? (EE5)

Every parameter carries **provenance**: the document, the page, the table, how the row got there, and how much to trust it. `U1`'s rows cite *page 3, "Absolute Maximum Ratings" (hand, confidence 1)*. `U2`'s cite *page 0, "" (mock, confidence 0.3)*. Somebody typed `U2`'s rating as a stand-in. It might be right, and nothing has checked it.

The same finding reads differently to different commands:

{{ agniRun "content/learn/runs/datasheet-trust.yaml" }}

{{ includeFile "figures/learn-07-trust-floor.svg" }}

`agni check` reported an `error`. A **review** reports `provisional`, because the evidence sits below the trust floor. The engine declines to call a defect on an unverified number, and still shows the finding.

A corpus fills over months, mostly with rows typed in a hurry. Trusting every row turns placeholders into confident accusations, and engineers stop believing such a tool. Ignoring unverified rows makes the tool go quiet. Provisional reports the finding and marks its evidence unverified.

## What this layer does not cover (EE5)

Count the verdicts above: **two**, on a board with nineteen parts.

{{ includeFile "figures/learn-07-coverage.svg" }}

A part with no seeded datasheet is *not a subject*, because it has no stated rating. Only the two regulators have parameter files, and no output claims the rest were examined.

At EE5 your parameter corpus bounds coverage, not your design. A connectivity rule sees the whole netlist. A datasheet rule sees what somebody typed in, and extending it takes transcription, not cleverness.

[Chapter 3's](../03-why-every-chip-needs-capacitors/#the-numbers-ee5) closing point sets the next limit. A number can pass transcription and comparison and still differ from your circuit. A ceramic capacitor's value falls with applied voltage, so a part that passes on paper can be short of capacitance on the bench.

## What you can now answer

- Why a datasheet has two maximum voltages and what each one licenses. *(EE5)*
- Why a rating is meaningless without its conditions. *(EE5)*
- Why a typical value is not a promise, and what it is still good for. *(EE5)*
- Why the same defect reads as an error to one command and as provisional to another. *(EE5)*
- Why a datasheet rule judged two subjects on a nineteen-part board, and why that is the correct count. *(EE5)*

## The rules this page explains

| Rule | Severity | What it catches |
|---|---|---|
| [`supply-exceeds-abs-max`](../../reference/rules/supply-exceeds-abs-max/) | error | a supply pin above the part's absolute-maximum input |
| [`cap-voltage`](../../reference/rules/cap-voltage/) | error | a capacitor's rated voltage below its rail, with derating |
| [`fet-vdss-below-switched-rail`](../../reference/rules/fet-vdss-below-switched-rail/) | error | a FET on a rail at or above its drain-source breakdown voltage |
| [`fet-vgs-gate-rail`](../../reference/rules/fet-vgs-gate-rail/) | error | a FET whose gate rail puts its gate-source voltage at or above VGSS |
| [`regulator-output-exceeds-abs-max`](../../reference/rules/regulator-output-exceeds-abs-max/) | error | a regulator driving a rail above what a part it feeds can survive |
| [`load-switch-trip-above-fet-rating`](../../reference/rules/load-switch-trip-above-fet-rating/) | error | a load switch that trips above its pass FET's continuous rating |

In the next chapter, [the power tree](../08-the-power-tree/), the question moves from one part to how the whole board is fed.
