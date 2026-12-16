---
title: "5. Who drives this net?"
description: "Every net needs exactly one thing deciding its voltage. What happens when two do, when none does, and why a pass on one rule proves nothing about the others."
---

[Chapter 4](../04-pull-ups-and-undefined-states/) covered a net with nothing driving it. This chapter covers a net with two things driving it, and ends on what a passing rule does and does not tell you.

Read [chapter 4](../04-pull-ups-and-undefined-states/) first, particularly the open-drain section.

This page teaches at [EE3](../levels/#roles-ee3) and [EE4](../levels/#failure-modes-ee4), and the [levels page](../levels/) says what each level means.

## One net, one decider (EE3)

An output pin decides a net's voltage through a transistor, by connecting the wire to the supply rail or to ground. The rest of the net follows.

Put two outputs on one net and let them disagree, and only two transistors in series sit between rail and ground. A fully-on transistor is tens of ohms, not a wire.

{{ includeFile "figures/output-contention.svg" }}

That is tens to hundreds of milliamps through pins usually rated for a few. Both parts heat, and if it persists one eventually fails. Suspect this when a prototype chip runs hot with nothing obviously wrong.

[Chapter 4's](../04-pull-ups-and-undefined-states/) open-drain outputs avoid it. An open-drain pin only pulls toward ground, so two of them never fight. Shared buses use that, or tri-state outputs that can switch off and let another pin decide.

## Two nets, opposite problems (EE3)

Here is a fixture with one of each, run through three rules at once:

{{ agniRun "content/learn/runs/drivers.yaml" }}

{{ includeFile "figures/learn-05-driver-count.svg" }}

| Net | `output-output-conflict` | `floating-input` | `single-pin-net` |
|---|---|---|---|
| `FIGHT`, two drivers | fail | no verdict | pass |
| `FLOAT`, no driver | pass, correctly | fail | pass |

**`output-output-conflict` passes `FLOAT`, and that pass is correct.** Nothing drives the net, so nothing contends. **`FLOAT` is still broken**, because every pin on it is an input.

Each verdict correctly answers its own rule's question. A pass means "this specific thing is fine here", not "this net is fine", and the whole tool behaves this way. A green run says the questions asked came back clean. The [considered set](../../tutorials/09-read-the-verdicts/) says which questions those were, and usually more rules had nothing to say about your board than had something.

## The same fault on a rail (EE4)

Two supplies feeding one rail is the same defect with more energy behind it:

{{ agniRun "content/learn/runs/power-contention.yaml" }}

It is an `error`, like [chapter 4's](../04-pull-ups-and-undefined-states/) I2C rule. Two regulators at slightly different voltages do not average out. The higher one pushes current backwards into the lower one, and regulators are not built to accept that.

{{ includeFile "figures/learn-05-or-ing.svg" }}

A deliberate version combines the supplies through diodes or an OR-ing controller. It has the parts to show for it, and this rule tells it apart from two outputs wired together.

## Pins the designer said to leave alone (EE3)

The tool could never work out this last fault alone. A designer marks a pin **no-connect** to say it is unused on purpose. An unconnected pin is normally worth flagging and a no-connect one is not, so the mark changes what other checks mean. Wiring something to a no-connect pin is an error, because the design contradicts itself.

The tool sees this only because a human annotated it, following [chapter 1's](../01-what-a-board-is-made-of/) pattern of declaring what a netlist cannot infer. Pin direction works the same way. The symbol says whether a pin is an input, an output or a supply. If it never says, none of this chapter's questions can be answered for that pin, and `unspecified-pin-with-driver` reports that instead of guessing. `dl/power-pin-mistyped` catches a related slip. A pin is named like a supply, the symbol never typed it as one, and it sits on a net of its own.

## What you can now answer

- Why two outputs on one net is a short circuit rather than a disagreement, and roughly how much current flows. *(EE3)*
- Why open-drain and tri-state exist, and what problem each solves. *(EE3)*
- Why a rule passing a net says nothing about whether the net is correct. *(EE4)*
- Why two regulators on a rail is a defect, and what the deliberate version looks like instead. *(EE4)*
- Why a no-connect annotation is information rather than decoration. *(EE3)*

## The rules this page explains

| Rule | Severity | What it catches |
|---|---|---|
| [`output-output-conflict`](../../reference/rules/output-output-conflict/) | error | two or more pins driving one net |
| [`nc-pin-connected`](../../reference/rules/nc-pin-connected/) | error | a pin marked no-connect wired into a net |
| [`unspecified-pin-with-driver`](../../reference/rules/unspecified-pin-with-driver/) | warning | a pin whose type the symbol never stated, on a driven net |
| [`unconnected-pin`](../../reference/rules/unconnected-pin/) | warning | a pin on no net, without the no-connect annotation that would explain it |
| [`dl/power-pin-mistyped`](../../reference/rules/dl-power-pin-mistyped/) | warning | a pin named like a supply but not typed as one, sitting alone |

The next chapter, [parts that care which way round](../06-parts-that-care-which-way-round/), is about parts with an orientation.
