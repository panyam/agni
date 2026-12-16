---
title: "6. Parts that care which way round"
description: "Most components have no orientation. The ones that do fail in obvious ways, and the same wiring is a defect on one part and correct on another."
---

This is the shortest chapter in the course, and its failure mode is the most visible.

Read [chapter 1](../01-what-a-board-is-made-of/) first, for how to read a part from what it connects to.

This page teaches at [EE3](../levels/#roles-ee3) and [EE4](../levels/#failure-modes-ee4), and the [levels page](../levels/) says what each level means.

## Most parts do not care (EE3)

A resistor, a ceramic capacitor, an inductor, a fuse and most connector shells work either way round. A minority care, and the symbol marks one pin differently. The recurring ones are **diodes** of every kind, **polarised capacitors** (electrolytic and tantalum), and anything with a keyed connector body.

{{ includeFile "figures/learn-06-which-parts-care.svg" }}

A backwards tantalum matters most. Tantalums fail *short* and can vent or burn, taking the part and sometimes its neighbours.

## Here is one, wired backwards (EE3)

![An LED with its anode on ground and its cathode on the supply rail]({{.Site.PathPrefix}}/static/images/learn/ledpol.svg)

Current flows through a diode from anode to cathode only. This one has its anode on ground and its cathode on the rail.

{{ agniRun "content/learn/runs/led-polarity.yaml" }}

Read the witness. **"It can never conduct"** is the whole finding, and you can check it against the drawing. The severity is `error`, as in [chapter 4](../04-pull-ups-and-undefined-states/#why-this-one-is-an-error-ee4), because the LED will never light on any unit.

The mistake is obvious and still expensive. The part **passes every connectivity check**, because both pins are wired to something. It survives assembly, shows up at bring-up as a dead indicator, and costs a part-level rework.

## The same wiring, on a different part, is correct (EE4)

`led-polarity` is deliberately **LED-only**, not "diode reversed", and the tutorial board shows why:

{{ agniRun "content/learn/runs/polarity-scope.yaml" }}

{{ includeFile "figures/learn-06-led-vs-tvs.svg" }}

`D1` is a TVS diode between `GND` and the 12V rail, in the *same topology* the rule just called a defect. On a TVS that orientation is the point. It conducts only when a spike arrives, and clamps it. A TVS that conducted normally would short the rail. Zeners are the same. A zener is *used* in reverse breakdown, a region ordinary diodes must never enter.

So the second command reports nothing, because the rule's scope is `component.class == led` and the board has no LED. A general "diode reversed" rule would fire on every TVS and zener on every design, get muted, and then catch nothing. **A topology means different things on different parts.** Correctness depends on what the part is, so the tool settles part identity before any other question.

## What the tool has to know (EE3)

The judgement needs two facts, and both come from outside the connectivity graph.

| Fact | Where it comes from | Without it |
|---|---|---|
| Which pin is the anode | the pin role, from the symbol (two anonymous passive pins carry none) | the rule reads the LED not-considered and names the end it could not identify |
| Which net is ground and which is a rail | naming conventions ([chapter 1](../01-what-a-board-is-made-of/), tutorial [rung 4](../../tutorials/04-your-names/)) | the rule has no rail to compare, since `GND` is ground by convention only |

Take either away and the check cannot run. The rule reasons from rail *names*, not current direction, because no netlist says which way current should flow through an arbitrary diode.

## What you can now answer

- Which parts have an orientation, and which of them are dangerous rather than merely broken. *(EE3)*
- Why a reversed LED passes every connectivity check on the board. *(EE4)*
- Why the same diode-across-a-rail topology is a defect on one part and correct on another. *(EE4)*
- What two facts a polarity check needs, and where each comes from. *(EE3)*

## The rules this page explains

| Rule | Severity | What it catches |
|---|---|---|
| [`led-polarity`](../../reference/rules/led-polarity/) | error | an LED whose anode is on ground and cathode on a rail |

One rule, hence the short chapter. The general version, covering rectifiers and polarised capacitors, needs a fact about intended current direction that no netlist carries.

The next chapter, [reading a datasheet like a type signature](../07-reading-a-datasheet/), crosses from what a netlist can tell you into what only a document can.
