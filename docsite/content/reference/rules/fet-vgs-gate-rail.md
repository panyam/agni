---
title: "fet-vgs-gate-rail"
description: "A MOSFET's gate sits on a rail that puts its gate-source voltage at or above its datasheet rating."
---

### Remedy

Fit a FET whose gate-source rating clears the rail, or drive the gate through a divider or a clamp that keeps VGS inside the rating.

### What it means

A MOSFET's gate sits on a power rail, and the rail's voltage against the FET's source is at or above
the part's datasheet **gate-source** rating (VGSS). When a rail's voltage comes from a datasheet, the
finding cites that value as well as the FET's rating.

![a FET whose gate rail puts VGS at or above VGSS is flagged; a gate rail inside the rating is fine]({{.Site.PathPrefix}}/static/images/catalog/rules/fet-vgs-gate-rail.svg)

### For hardware engineers

VGSS rates how much voltage the gate oxide holds against the source. Past it the oxide breaks down,
the gate leaks or shorts to the channel, and the part stops switching. Say a level shifter ties a
BSS138's gate to `+24V` with its source on ground. VGS is 24 V, past the part's ±20 V, and the rule
flags it. A P-FET with its gate pulled to its own source rail reads 0 V and passes.

VGSS is usually far below VDSS, often ±20 V or ±12 V, and ±8 V on a logic-level part, so a gate on a
rail is the common way to exceed it. `fet-vdss-below-switched-rail` judges the drain and source
rails, and this rule judges the gate rail (agni issues 1960 and 2012).

### Which pairs it judges

Each (FET, rail on its gate) pair is one verdict. The pin-role vocabulary names the gate and source
from the part's pin names (WS3-117). A FET with numbered pins names no gate, so it is not a subject.

VGS is the gate rail's voltage less the source's. A source on ground is at 0 V, and a source on a
rail is at that rail's voltage. A rail's voltage comes from a driving part's datasheet output, else
from the net's name, as `fet-vdss-below-switched-rail` reads it.

### Silences

- **No seeded datasheet, or no gate-source row**: not-considered. A missing document is a gap in the
  corpus, not a bound nobody stated.
- **No voltage on the gate rail or the source net**: no-limit.
- **No source pin named**: no-limit, since VGS has no reference.
- **With no seeded datasheet set**, the rule has no params tier, so `check.Available` gates it off.

### For software readers

The rule joins `check.FetGateSourceLimits` (VGSS rows, kind absolute max, in volts; VGS(th) is a
characteristic and is left out) with the gate and source pin roles and the rail voltage
`fet-vdss-below-switched-rail` uses. The lowest VGSS row binds.
