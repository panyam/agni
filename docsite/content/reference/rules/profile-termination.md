---
title: "profile/termination"
description: "A bus that requires termination has no terminating device across its pair."
---

### Remedy

Fit the termination the bus calls for across the pair, at the physical end of the bus rather than partway along it.

### What it means

A profile's bus needs termination, as a differential pair like CAN's CANH/CANL or RS-485 does. The
profile is in use, but nothing bridges its two designated signal nets through series passives, so
the terminating resistor is missing.

![a differential pair with nothing bridging its two nets is flagged; one with a resistor across them is fine]({{.Site.PathPrefix}}/static/images/catalog/rules/profile-termination.svg)

### Why engineers want it

A differential bus with no termination reflects its own signal off the unterminated end. At low
speed the link often works, so the omission survives bring-up; under load or at rate the reflections
corrupt data and the fault reads as intermittent, hard-to-localize bus errors rather than an obvious
dead link. Termination is easy to forget precisely because its absence is not immediately fatal.

### How it is checked

`terminated(?h)` is derived when one of the high signal's nets `net.reaches` one of the low
signal's nets through the series-passive walk. That walk crosses only 2-net R/L/ferrite/fuse
elements, so it finds the terminating resistor across the pair but does NOT cross the multi-pin
transceiver that legitimately drives both lines. The walk is transitive, so it also accepts a split
termination (two 60Ω resistors with a midpoint). When the interface is in use (the confidence gate
holds) and a high net reaches no low net, that high net is reported as unterminated. Each high net
answers for itself, so a terminator on one bus does not clear another.

The requirement's `high`/`low` params name the two signals, as CAN's `{high: CANH, low: CANL}`. Each
bridged net then matches exactly as that signal's nets do, with its prefix, glob or regex, and with
any naming map applied. A param that names no signal is read as a bare net-name suffix such as
`_CANH`. An instance-keyed profile builds each bus's two nets from the bus's stem, so both signals it
names must declare a suffix.

### For software readers

It is the topology assertion "somewhere in the graph, one node must connect these two specific edges."
The signals can each be present and fully wired (presence and dangling checks pass) while the
bridging element between them is absent, like two services that are both up and reachable but with
no configured link between them.
