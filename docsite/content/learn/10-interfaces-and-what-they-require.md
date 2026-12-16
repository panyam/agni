---
title: "10. Interfaces and what they require"
description: "A bus is a contract, not two wires. Declaring what it requires once, and what a satisfied requirement should say."
---

The last of three system chapters. [Chapter 8](../08-the-power-tree/) covered how a board is fed, [chapter 9](../09-sequencing-and-straps/) covered when and in what configuration, and this one covers how it talks to anything else.

Read [chapter 8](../08-the-power-tree/) first, for the idea of a declaration.

This page teaches at [EE6](../levels/#systems-ee6), and the [levels page](../levels/) says what each level means.

## A bus is a contract (EE6)

"This board has CAN on it" sounds like a statement about two wires. It is a statement about a specification, and the specification requires things.

CAN needs a {{ explainable "differential-pair" }}, {{ explainable "termination" }} at each end of the bus, a {{ explainable "transceiver" }} between the bus and the processor, and {{ explainable "port-protection" }} on anything leaving the board through a connector. [Chapter 1](../01-what-a-board-is-made-of/) taught all four as jobs a part does. CAN *requires* them, and requires them together.

{{ includeFile "figures/can-interface-contract.svg" }}

A board with CAN wired wrongly is still a valid netlist. The tool cannot infer the requirement, so somebody has to declare what the interface is and what it demands.

## Declared once, checked everywhere (EE6)

That declaration is a **profile**. You write it once, and it applies to every design with the interface:

```yaml
name: CAN
host: {attr: interface, value: CAN}
signals:
  - {name: CANH, suffix: _CANH, anchor: true}
  - {name: CANL, suffix: _CANL}
  - {name: TXD,  suffix: _TXD}
  - {name: RXD,  suffix: _RXD}
  - {name: STB,  suffix: _STB}
requirements:
  - {type: signal-missing}
  - {type: host-incomplete}
  - {type: termination, params: {high: CANH, low: CANL}}
  - {type: signal-dangling}
  - {type: esd}
```

`host` says how a part gets recognised as a CAN device. [Chapter 1](../01-what-a-board-is-made-of/) noted that the tool could not tell what kind of chip `U4` was. The design puts an `interface: CAN` attribute on `U4`, and the profile treats any part carrying it as a host.

{{ agniRun "content/learn/runs/interface-profile.yaml" }}

`U4` declares itself a CAN host and has no `_STB` net, so `host-incomplete` fires. STB is a **house** requirement. This organisation uses standby to put a bus to sleep, and the CAN standard has no opinion about it. A profile lives in your project so that a house can add a requirement like this one.

The ESD finding applies to anything with a connector. Both CAN nets leave the board through `J1` with no clamp in reach.

<details>
<summary>When J1 does not face the outside world</summary>

That assumes `J1` faces the outside world, and the tool cannot know. Suppose the board plugs into a carrier through `J1`. The CAN pins then meet the carrier's copper inside the enclosure, and the cable touches the carrier's own connector. The design says which case applies in its intent, with `components: {J1: {exposure: internal}}`. The exposure rules then leave alone any net that reaches only `J1` (see [Design intent](../../guide/design-intent/)).

</details>

## The trap in that file (EE6)

This one costs real boards.

This project's profile is named `CAN`, and so is the built-in one. Because the names match, the project's version **supersedes** the built-in rather than running alongside it. That is deliberate, and it lets a house add its STB requirement.

{{ includeFile "figures/learn-10-supersede.svg" }}

It also means that **anything the built-in checked and this file omits stops being checked, silently**. The file's own comment says so, and its lists repeat the built-in set rather than only the delta. The same trap recurs anywhere configuration replaces rather than merges. The run gets quieter and nothing says why.

## What a satisfied requirement says (EE6)

[Chapter 1](../01-what-a-board-is-made-of/) opened the course with `R1`, a 120 Ω part bridging `CAN1_CANH` and `CAN1_CANL`. The profile's `termination` requirement asks for exactly that part.

{{ agniRun "content/learn/runs/termination-witnessed.yaml" }}

R1 is there, the requirement is satisfied, and the rule **says so, naming the net and why**.

For most of this tool's life the rule said nothing here. A datalog goal yields the rows that *satisfy* it, so `unterminated(?h)` produces unterminated buses and nothing about the buses that were fine.

{{ includeFile "figures/learn-10-silence.svg" }}

**Such a rule produces identical output for a correctly terminated bus and for a board with no CAN on it.** Silence cannot tell those apart, so a reader cannot either. The fix leaves the query alone. The rule now declares the set it examined, separately from the answer it reached, and the tool reports the difference.

<details>
<summary>Why the examined set is declared, not derived from the query</summary>

Nothing infers the scope from the goal, because for these rules the goal does not hold enough to recover it. `signal-missing` carries two negated conditions and only one of them is the test. `signal-dangling` ends in a comparison with no negation at all. An author knows which half is which. A derivation would guess, and a wrong guess reports the failures as the coverage.

</details>

Several fussy habits of this tool share that idea. [Chapter 5](../05-who-drives-this-net/#two-nets-opposite-problems-ee3) insisted that a pass is a pass about one question. [Chapters 4](../04-pull-ups-and-undefined-states/) and [8](../08-the-power-tree/) showed `not-considered` verdicts. The summary line counts what a run considered. A report is only worth something if you can tell what it looked at.

Try it on the interface as a whole. A house requirement and a protocol one answer in the same voice:

```
agni check --verdicts --rule gateway-profiles/can-host-incomplete boards/gateway/gateway.edn
```

`U4` gets one verdict per required signal. A host wired to four of its five lines is four right answers and one wrong one, and each is addressable, so you can type `gateway-profiles/can-host-incomplete:(component:U4,signal:STB)` before running anything. [Chapter 9](../09-sequencing-and-straps/) used the same pair-shaped subject for strap collisions. The answer belongs to a relation, not to either thing in it.

## What you can now answer

- Why "this board has CAN" is a claim about a specification rather than about two wires. *(EE6)*
- How a part gets recognised as an interface host when a netlist cannot say what a chip is. *(EE6)*
- Why a profile that lists only what it adds silently switches off everything it omits. *(EE6)*
- Why a satisfied requirement used to produce no output, and why that made a clean run and an absent bus indistinguishable. *(EE6)*
- Why the set a rule examined has to be declared by its author rather than inferred from the check it runs. *(EE6)*

## The rules this page explains

| Rule | Severity | What it catches |
|---|---|---|
| [`profile/signal-missing`](../../reference/rules/profile-signal-missing/) | error | a signal the interface declares, absent from the design |
| `profile/host-incomplete` | error | a declared interface host missing one of the signals the profile requires |
| [`profile/termination`](../../reference/rules/profile-termination/) | warning | a bus needing termination with none across its pair |
| [`profile/esd`](../../reference/rules/profile-esd/) | warning | an interface signal leaving the board with no clamp |
| [`profile/signal-dangling`](../../reference/rules/profile-signal-dangling/) | warning | an interface net reaching fewer than two connections |
| [`profile/missing-pullup`](../../reference/rules/profile-missing-pullup/) | warning | an interface signal needing a pull-up and reaching no rail |

A project's own profile compiles these under its own name. So the board above reports `gateway-profiles/can-esd-missing` rather than `profile/esd`.

The next chapter, [crystals and oscillators](../11-crystals-and-oscillators/), is a short one on the part whose value matters as much as its presence.
