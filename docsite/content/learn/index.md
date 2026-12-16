---
title: "Learn the domain"
description: "Seven levels of hardware engineering knowledge, and a course that climbs them using the rule catalog."
---

The [tutorials](../tutorials/) teach the tool. These pages teach the domain the tool checks.

Read [`decoupling-present`](../reference/rules/decoupling-present/) and it says "the cap is the local charge reservoir that serves the chip's switching transients; the regulator is electrically far away." The sentence is correct, but it only makes sense if you already know why a few inches counts as far. The rule pages assume that instinct, and these pages build it.

**On a real board, most of the passive components do one of about twenty jobs.** Learn the twenty and the catalog stops being seventy-odd separate rules. It becomes a short list of engineering instincts, each with a few checks attached.

## The seven levels

A level is a question you can answer, not a topic you have read about. A level you cannot demonstrate is a level you have not got. Each one links to [its full definition](levels/) and the map of course sections at that level.

| | Level | The question you can answer | What is new at this level | Where the tool checks it |
|---|---|---|---|---|
| **[EE1](levels/#parts-ee1)** | Parts | "What is that component?" | Ohm's law. What a resistor, capacitor, inductor, diode and transistor each do on their own. | nothing yet; this is the floor |
| **[EE2](levels/#nets-ee2)** | Nets | "Are these two pins connected?" | The drawing is not the circuit. A schematic is a graph, and several things that look like connections are not. | the structural half of `connectivity`, and reader checks such as `symbol-unresolved` |
| **[EE3](levels/#roles-ee3)** | Roles | "Why is *that* resistor there?" | Every part has a job. There are about twenty recurring jobs and they cover most of a board. | most of `connectivity` and `power` |
| **[EE4](levels/#failure-modes-ee4)** | Failure modes | "How does this break, and what does the bench see?" | A defect has a symptom, not just a state. Some faults never appear at power-on. | severity, the `Impact` field, triage and review |
| **[EE5](levels/#numbers-ee5)** | Numbers | "Is this within spec, and which datasheet row says so?" | Absolute maximum versus recommended operating. Derating, tolerance, worst case. | the `datasheet` category and the parameter layer |
| **[EE6](levels/#systems-ee6)** | Systems | "What has to come up first, and what feeds what?" | A board is a power tree with a sequence, a current budget, and interfaces that carry requirements. | the design-intent layer and the `profile/` family |
| **[EE7](levels/#layout-ee7)** | Layout | "Why must that capacitor be *at* the pin?" | Where a part physically sits changes what it does electrically. | the `board` category and the geometry tier |

The levels are cumulative, and the numbering does not rank people. A working engineer operates at EE7 on the two subsystems they own and at EE3 on the rest of the board.

**EE3 matters most.** Most people arriving from software already have EE1 and EE2. Everything above EE3 refines "why is this part here" rather than asking a new kind of question.

## Asking for a level

Each section heading names its level, so you can read one page at several depths and stop where it stops helping. A chapter's headings run `The role (EE3)`, `The failure mode (EE4)`, `The numbers (EE5)`, and so on.

To get an explanation at a level, name it. "Explain `output-output-conflict` at EE4" asks for the failure mode and the bench symptom rather than the definition. It works like ELI15, calibrated to this domain instead of to an age.

## The course

Each page teaches a model, names the rules that encode it, and has you run them and read the output. The order climbs the levels, and each page states its prerequisites, so you can read straight through or jump in. Read the first twelve in order the first time.

- **[1. What a board is made of, and why](01-what-a-board-is-made-of/)** (EE1 → EE3) shows a board as a few kinds of part doing about twenty jobs, and how a part's connections tell you its job. Start here.
- **[2. The drawing is not the circuit](02-the-drawing-is-not-the-circuit/)** (EE2) shows a schematic as a rendering of a netlist, and how the two can disagree. One junction dot changes the circuit.
- **[3. Why every chip needs capacitors](03-why-every-chip-needs-capacitors/)** (EE3 → EE7) covers decoupling and bulk capacitors. The same capacitor is a different question at four levels, so this chapter shows the whole ladder best.
- **[4. Pull-ups and undefined states](04-pull-ups-and-undefined-states/)** (EE3 → EE5) starts from a wire that nothing drives, which has no voltage. It covers why that needs a resistor, why an open-drain bus fails without one, and what severity encodes.
- **[5. Who drives this net?](05-who-drives-this-net/)** (EE3 → EE4) explains why two outputs on one net make a short circuit. A rule also passes a broken net, and is right to.
- **[6. Parts that care which way round](06-parts-that-care-which-way-round/)** (EE3 → EE4) starts from parts with no orientation, then shows the same wiring as a defect on one part and correct on another.
- **[7. Reading a datasheet like a type signature](07-reading-a-datasheet/)** (EE5) separates two maximum voltages that look alike and license different things. The same defect reads as an error to one command and provisional to another.
- **[8. The power tree](08-the-power-tree/)** (EE6) reads a board as fed by a cascade. Here correctness first comes from a declaration rather than from physics.
- **[9. Sequencing and straps](09-sequencing-and-straps/)** (EE6) covers the order rails arrive in and the configuration parts read as each rail arrives. One board passes one declaration and fails another.
- **[10. Interfaces and what they require](10-interfaces-and-what-they-require/)** (EE6) treats a bus as a contract rather than two wires, and ends on a satisfied requirement that produces no output.
- **[11. Crystals and oscillators](11-crystals-and-oscillators/)** (EE3 → EE5) shows that a crystal produces nothing on its own, that two capacitors set its frequency, and that adding more of them is a defect.
- **[12. When the copper matters](12-when-the-copper-matters/)** (EE7) treats the board as a physical object. Two nets can pass every connectivity rule while the board is defective.

- **[13. Design for test](13-design-for-test/)** (EE3 → EE4) comes after the climb. It asks whether a built board can be shown to match its design, why in-circuit test needs both ends of a part, and what a coverage figure leaves out.

## The other direction

For the structural map rather than the engineering one, read [the software analogy](../reference/analogy/). It maps a `PartType` to a class and a `Net` to a shared channel. That gets you to EE2 quickly, and it says nothing about EE3 and up on purpose. It answers "what is this thing, in terms I know", and this section answers "why did an engineer put it there".
