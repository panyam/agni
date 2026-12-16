---
title: "2. The drawing is not the circuit"
description: "A schematic is a rendering of a netlist, and the two can disagree. The ways they do, and which ones a tool can catch."
---

Here is a question that sounds trivial: **are these two pins connected?**

Two wires meeting on the page look joined. A wire running from a pin looks like it puts the pin on that net. Neither is reliably true. A schematic *looks like* one thing and *means* another, and a class of expensive bug lives in the gap.

Read [EE1](../levels/#parts-ee1) first, and [chapter 1](../01-what-a-board-is-made-of/) for what the parts are doing.

This page teaches at [EE2](../levels/#nets-ee2), and the [levels page](../levels/) says what each level means.

## The drawing is a rendering (EE2)

A CAD tool exports a **netlist**, and the board gets built from it. A netlist lists the nets and, for each one, the pins that share it. The picture on screen is one rendering of that netlist, drawn by a human for other humans.

The two usually agree, so people trust the picture. Imagine the drawing shows a connection the netlist lacks. Every reviewer reads the same picture and sees it, and the board comes back without it. A tool reading the netlist sees what gets built.

## One dot changes the circuit (EE2)

Two schematics, three components each, the same wires in the same places. They differ by one junction dot where a tap wire meets a horizontal one. (Their title blocks differ too, so you can tell which file you are looking at.) Look for the difference:

![A tap wire meeting a horizontal wire with no junction dot]({{.Site.PathPrefix}}/static/images/learn/tjunc.svg)

![The same three parts and the same wires, with a junction dot at the meeting point]({{.Site.PathPrefix}}/static/images/learn/tjunc-dotted.svg)

On a dense sheet, a dot like that goes through review unnoticed.

{{ agniRun "content/learn/runs/tjunc-nets.yaml" }}

Same parts, five nets against four.

**In KiCad, a wire crossing another, or ending on the middle of one, is not a connection.** Only a junction dot makes it one. That lets a wire cross a busy sheet without shorting to everything it passes, and it trips up nearly everyone once.

{{ agniRun "content/learn/runs/tjunc-diff.yaml" }}

`/TAP` merged into `/BUS`, and `/BUS` gained `R3.1`. The author drew a T meaning "connect these", and the reviewer read it the same way. Without the dot, R3 sits on a net of its own and does nothing.

The rule's verdict on each file:

{{ agniRun "content/learn/runs/tjunc-verdicts.yaml" }}

The dotted file reports a **pass** rather than nothing, and that needed a reader change (agni issue 420). One step in the reader makes a dot electrically real, and the same step erases the evidence of the tap. The reader used to throw that half away, so a sheet with every tap dotted was as silent as a sheet with no taps. Review cannot see this defect, so a countable pass matters more here than almost anywhere in the catalog.

## Names are wires too (EE2)

A schematic can also **hide** a connection that is there. Two pins on opposite corners of a sheet carry the same label, with no wire between them, and they are connected. Every power symbol works this way, so twenty `GND` triangles are one net, and renaming a net can rewire the board. Give two unrelated nets the same label and they merge. Change one label of a pair and they split.

{{ includeFile "figures/learn-02-names-are-wires.svg" }}

So names are checkable, and two rules are mirror images:

{{ agniRun "content/learn/runs/name-conflicts.yaml" }}

Each is one net with two claims on its identity. `label-alias-conflict` reports two ordinary labels in the same scope, and `power-tap-conflict` reports two design-wide names, `+3.3V` and `+3V3`. A human reads those as the same rail. A tool must not, because that guess merges two nets nobody meant to merge.

And the mirror:

{{ agniRun "content/learn/runs/dupname.yaml" }}

One name, two unconnected nets. Somebody has two things called `VCC` and believes they are one. Typo or deliberate reuse across scopes, it is worth knowing before the board is built.

The third variant is the tap fixture with a label in place of the dot. A label at the meeting point joins tap and through-wire as firmly as a dot, because naming a point puts it on that net. That is correct KiCad behaviour. A label is also easier to delete by accident, so `wire-no-junction`'s pass says *which* construct holds the tap together.

## Wires that reach nothing (EE2)

A wire runs from a pin into empty space and ends on no pin, junction or label. Whatever it was meant to reach is unconnected. Usually somebody started drawing it and got interrupted, or moved the part it pointed at and left the stub (you will do this yourself, and the check is how you find out).

`dangling-endpoint` reports these. Its subject is a coordinate, because a wire end that reaches nothing has nothing else to be named after. `wire-no-junction` does the same, and those two are the only rules in the catalog whose findings name a location on a sheet. Both check the drawing rather than the board.

## What the reader can and cannot see (EE2)

**Nothing in this chapter survives into the netlist.** A junction dot, a wire ending in space and a label mid-span are facts about the *drawing*. In the netlist the dot has done its work and gone, and the dangling wire has left no trace. A missing dot looks like two nets that were always separate.

{{ includeFile "figures/learn-02-reader-sees.svg" }}

So these checks run in the **reader** as it parses the file, and the reader attaches its answers to the design as diagnostics. They are input diagnostics rather than analysis checks. `wire-no-junction` reports not-applicable on a netlist format like EDIF, because EDIF has no wires to examine and a pass there would mean nothing.

A tool reading a netlist can tell you what the netlist says. Whether the netlist matches what the designer meant is a question about intent. This chapter's defects are catchable because the drawing keeps enough evidence of intent for a reader to notice the mismatch.

## What you can now answer

- Why "are these two pins connected" cannot be answered by looking at the picture. *(EE2)*
- Why a junction dot is not decoration, and what happens to the netlist without one. *(EE2)*
- Why renaming a net can rewire a board, and why two spellings of one rail is a finding rather than a tidy-up. *(EE2)*
- Why these particular checks live in the reader and report not-applicable on some formats. *(EE2)*

## The rules this page explains

| Rule | What it catches |
|---|---|
| [`wire-no-junction`](../../reference/rules/wire-no-junction/) | a tap that looks connected and is not |
| [`dangling-endpoint`](../../reference/rules/dangling-endpoint/) | a wire ending on nothing |
| [`label-alias-conflict`](../../reference/rules/label-alias-conflict/) | one net, two rival labels |
| [`power-tap-conflict`](../../reference/rules/power-tap-conflict/) | one net, two rival design-wide names |
| [`duplicate-net-name`](../../reference/rules/duplicate-net-name/) | one name, two unconnected nets |
| [`single-pin-net`](../../reference/rules/single-pin-net/) | a net reaching only one pin, which is often the downstream symptom of the above |

The next chapter, [Why every chip needs capacitors](../03-why-every-chip-needs-capacitors/), moves from "is it connected" to "why is that part there at all".
