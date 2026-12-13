---
title: "assignment-overlap"
description: "Two name assignments set one key on a net to different values, and neither overrides the other."
---

### Remedy

Resolve the pair once in the conventions. Add overrides: to the assignment that should win, or yields_to: to the one that should lose, or narrow a pattern with exclude:.

### What it means

Two name assignments set one key on a net to different values, and neither overrides the other. A
project adds `rail-prefix`, which calls every net starting with a voltage a rail. The default pack's
feedback assignment calls `3V3_FB` a feedback tap. Both match `3V3_FB`, and nothing says which one
is right.

![two assignments that set role on 3V3_FB to rail and feedback are flagged; with yields_to on the project's assignment, feedback wins and the net is fine]({{.Site.PathPrefix}}/static/images/catalog/rules/assignment-overlap.svg)

This is a read-health tripwire, not a design defect. Nothing here says the board is wrong.

### Why engineers want it

Before this rule, both claims counted. `3V3_FB` was a rail and a feedback tap at once, and every rail
rule judged a regulator's sense node as a supply. List order cannot settle it, since a pack and a
project are written apart and neither knows the other's order.

So an unresolved overlap leaves the key with no value from the name. The net drops out of every rail
rule, and this rule says why, once per pair of assignments rather than once per net. One convention
can overlap on a hundred nets, and the fix is one line.

### How to resolve it

- `overrides: [rail-prefix]` on the assignment that should win, when you can edit it.
- `yields_to: [feedback]` on the assignment that should lose. A project uses this to let the default
  pack's assignment win, since it cannot edit the pack.
- `exclude:` on a pattern, when the two should never have matched the same names.

### What it skips rather than guesses

- Two assignments that set a key to the same value agree. `PMIC_IO_1V8` gets `role=rail` from the
  pack's rail assignment and from a project's `rail-volts`, and both count.
- A disagreement an override settled passes, and its witness says which assignment beat which.
- Only name assignments overlap. A datasheet or a declared claim that disagrees with the name is the
  `volts-agreement` rule's question.
- A net built without the ingestion pass carries no stamped claims, so this rule has nothing to read
  on it.

### Query structure

    select N in nets where count(distinct producer of name claims on one key) >= 2
      conflicting(N, key) -> fail, with the pair
      otherwise           -> pass, saying which agree or which beat which
    one finding per pair of assignments, naming every net it covers

Reads: net.property, net.conflicting_property, net.overridden_property. Tier P.

### For software readers

Two config files both set a default for one setting, and neither imports the other. A loader that
lets the last file win hides the clash, and a build that depends on load order breaks when someone
reorders the includes. This rule refuses to pick and asks for an explicit precedence, the way a
dependency resolver reports two pinned versions instead of choosing one.
