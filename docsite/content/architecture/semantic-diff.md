---
title: "Semantic diff"
description: "Comparing two design revisions at the level of meaning rather than text."
---

Every export renumbers internal ids and reflows the file, so a line diff of two schematic
revisions marks almost everything changed. The diff engine compares the two revisions' IR designs
instead, so it works over every format that reads into the IR. Three passes say what changed and
how much it matters.

```mermaid
flowchart TB
  B["pass 1: match by name"] --> C["Equal, Soft, or Hard"]
  B -- "leftovers" --> E["pass 2: pair by connection signature<br/>non-empty and unique signatures only"]
  E --> F["Renamed"]
  E -- "--rename-approx" --> J["pass 3: score, then assign best-first and one-to-one"]
  E -- "by default" --> I["Deleted and New"]
  J --> K["RenamedApprox, with its evidence"]
  J -- "unassigned" --> I
```

## Identity strategy

Matching uses semantic keys, never the format-native id, which every export regenerates.
Components match by {{ explainable "reference-designator" }}, and nets match by name. A net's
connection signature is the canonical sorted set of `refdes.pin` endpoints on it. Equal endpoints
under a new name mean the same net renamed, as with a renamed variable.

{{ includeFile "figures/semantic-diff-identity.svg" }}

## Change taxonomy

The classes mirror a hand-run {{ explainable "netlist" }} comparison.

| Class | Meaning | Impact |
|---|---|---|
| Equal | net matched by name, identical connectivity and attributes | none, not reported |
| **Soft** | matched, connectivity identical, only attributes differ (for example `net_class`) | cosmetic |
| **Hard** | matched, connectivity (pin membership) changed | electrical |
| **Renamed** | same connectivity, different name | a rename, not a delete plus add |
| **New** / **Deleted** | present on only one side, and not a rename | structural |

Components report Added, Removed or Changed. Changed covers the part-reference set and the `Value`,
`dnp` and `Footprint` attributes. A field is compared only when both sides record it, and the part
references only between two reads of one format (`componentFieldChanges` in `core/diff/diff.go`). A
[rule](../rules-and-checks/) evaluating the diff decides whether a change is acceptable. The diff
never does.

## Rename detection

After matching by name, the leftover deleted and added nets are paired by connection signature.

```
delBySig = { signature -> name }  for deleted nets, keeping only signatures that are
                                   non-empty AND unique within the deleted set
addBySig = same, for added nets
for each signature in delBySig that also appears in addBySig:
    -> Renamed{ from: delBySig[sig], to: addBySig[sig] }
leftover deleted -> Deleted ;  leftover added -> New
```

Two unrelated nets can share a connection set, and two empty nets share the empty one. The
non-empty and unique rule stops either pair from reading as a rename. On an ambiguous signature
this pass declines to guess.

### Near matches, off by default

A rename often comes with a small change, such as a
{{ explainable "decoupling-capacitor" "decoupling cap" }} added or a {{ explainable "test-point" }}
dropped. The signature no longer matches, and the rename reads as an unrelated delete and add.

`--rename-approx` adds a ranked assignment over the nets the exact pass could not place. It runs
after the exact pass, so a rename with no connectivity change still reports as `renamed`.

```
for each leftover deleted net with enough SIGNIFICANT endpoints:
    candidates = new nets sharing at least ceil(min_old_coverage_significant * n) of them
    score each candidate, rejecting any that fails a threshold
rank every surviving pair, assign best-first, one-to-one, no reuse
    -> RenamedApprox{ from, to, added, removed, evidence }
```

{{ includeFile "figures/net-rename-approx.svg" }}

A test point coming or going is routine churn and should not cost a net its identity. A device
pin moving should. So the thresholds come in significant and all-endpoint pairs. Significance comes
from `Component.device_classes`, stamped at ingestion, never from how a ref des is spelled.

The pass is **off by default** because it ASSIGNS a best match rather than recovering a fact. A
wrong pairing would mislead every downstream reading. So `renamed-approx` is a distinct kind a
consumer can filter on, and it carries its arithmetic, so a reader can disagree.

| knob | default | what moving it trades |
|---|---|---|
| `MinOldCoverage` | 0.70 | fraction of the old net's endpoints that must survive. Lower catches heavier rewires and starts pairing nets that merely overlap. |
| `MinOldCoverageSignificant` | 0.80 | the same over significant endpoints. This threshold does most of the work, because probe churn cannot move it. |
| `MinNewCoverage` | 0.35 | fraction of the new net made of old endpoints. Guards a large net swallowing a small one. |
| `MinNewCoverageSignificant` | 0.60 | that guard over significant endpoints. |
| `MaxAddedSignificantFloor` | 2 | how much a net may grow and still read as itself, when half its old significant count is smaller. The floor lets a two-endpoint net become four. |
| `MinSignificantEndpoints` | 2 | below this a net has no shape to match on. |
| `InsignificantClasses` | `[test_point]` | which device classes are excluded from the overlap arithmetic. |

These numbers are a calibrated starting point, not a proven one. Produce a precision number on a
revision pair that matters before trusting the pass on it, per [evidence](../../build/evidence/).

<details>
<summary>Where the numbers came from, and the one threshold that behaves unlike the rest</summary>

They are the settled values of a netlist comparison tool that has run against real revision pairs
for years. Both failure directions showed up while those values were tuned. Looser values
mis-paired unrelated {{ explainable "rail" "power rails" }}, and tighter values missed obvious
renames where one decoupling capacitor had been added or removed.

`MinNewCoverage` counts ALL endpoints, so a small net that gains enough test points can fall under
it even though every significant threshold is satisfied. On a two-endpoint net, three added probes
pair and four do not. The significant thresholds insulate the pass from probe churn and this one
does not.

</details>

## Provenance-annotated findings

Every net finding carries the net's `source_file` and `native_id` in each revision, nil on a side
without the net, so a reader can find it in both files. The semantic match keys the annotation.

## Hard cases

- A reroute through different copper with the same endpoints is electrically identical. A netlist
  diff cannot see it, since routing is geometry, not connectivity.
- Power and ground nets have no reference designator. They are stable only if the reader emits
  stable keys for them, and so are {{ explainable "bus" }} or member pins. Unstable keys would
  surface as false Hard changes.

## Comparing a design's schematic with its board

The same matcher compares one design's two views as well as two revisions (agni issue 1590).
`diff.Views` reads the board as a netlist with `diff.BoardNetlist`, then runs `Designs` with the
schematic as the old side.

{{ includeFile "figures/semantic-diff-views.svg" }}

Allegro cuts a net's name to 31 characters, so on Clay R6 the rename join reaches 24 nets that the
cross-probe used to miss.

`DiffDesigns` takes `views_snapshot` for this mode, and `agni diff <design>` with one argument asks
it. A design with no board, or a board read as its own netlist, answers `compared: false` with the
reason, so a viewer can say why it shows no count.

## How it is checked

A hand-built revision pair in the unit tests exercises every class and the provenance
annotation. `agni diff` also runs on a real corpus pair with genuine rewires.

## Not handled yet

- Provenance on component findings. Nets carry it, components do not.
- Component rename detection, such as `R1` renumbered to `R5` with the same part and connections.
  It is the same scoring problem with a different key. When a second caller appears, generalise the near-match pass over "entity with a
  signature" rather than reimplementing it.
- Per-house near-match thresholds. `DiffDesigns` carries each one in `near_renames`, and unset
  fields keep `diff.DefaultRenameOptions`. The CLI and the MCP tool set only whether the pass runs,
  and no project config tier carries the thresholds yet.
