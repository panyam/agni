---
title: "Properties in the viewer and the API"
description: "PropertyService, and a proposal for packs read part by part and edited through drafts, a Groups panel in place of Coverage, a colour-by lens, and a stack bar."
---

This page is a proposal, and part of it is built. It shows what
[Names, intent and properties](../names-intent-and-properties/) and
[Paths, interfaces and profiles](../paths-and-profiles/) look like to a person in the viewer and to a
client on the wire.

Picture an engineer who clicks `PMIC_IO_1V8` and asks why agni calls it a 1.8 V rail. The viewer
lists the name's 1.8 V from the team pack's `rail-volts` pattern, and the regulator's 2.95 to 3.05 V.
A finding says they disagree, and the net is hatched. The engineer adds an override in a draft of the
team pack, presses Try, and sees what it changes on all 40 designs that attach the pack.

## What exists today

Much of this extends mission #1264's work.

| Today | Becomes | State |
|---|---|---|
| `LexiconService` | `PropertyService`, and `agni explain` | built (agni 2420) |
| one `AnalysisConfig` per rule set (agni 2451) | `LexiconService`, `BomMappingService`, `PartListService` and the rule set part services, read part by part and edited through drafts | built (agni 2421, 2491, 2422, 2677) |
| Lexicon panel | the Pack panel | built (agni 2423) |
| no lens | the colour-by lens | built (agni 2425) |
| Properties panel, a net's roles | a claims section for any entity | proposed |
| Coverage panel, `GetInterfaceCoverage` | the Groups panel | proposed |
| Walk panel, `WalkDesign`, `ListWalkKinds` | the Paths panel over `FindPaths` | proposed |
| Rules panel, `ListRules` | the same, with each rule's template, params, pack and implementation | proposed |
| Project bar and convention bar (agni 2573) | the stack bar | proposed |

## PropertyService

Most claims are not naming, so `PropertyService` answers for every key, entity and kind of claim.

| rpc | Answers |
|---|---|
| `ExplainEntity` | every claim on a net, pin or component, with source, layer, shadowed claims, agreement and any unresolved overlap |
| `ListClaims` | claims under an AIP-160 filter such as `key = "volts" AND disagrees`, as tables (C35) |
| `CompareAssignments` | the claims and findings a change to a pack's assignments changes, over one or more designs. The change is a value (C22), so it runs in the browser engine. |
| `GetAssignment`, `ListAssignments` | the assignments in effect on a snapshot, with each one's layer |
| `ListLensKeys`, `ListKeyValues` | the lens's keys, and each net's effective value |

`agni explain <design>` explains a net, a pin or a component, and `agni lexicon` remains as an alias
for the role slice.

- A claim's layer is the layer of the pattern that matched it, or of the lexicon it was read under.
- Agreement compares volts only, since a name's `PMIC` and a declaration's `core` are two
  vocabularies.
- `CompareAssignments` changes the assignments of the convention each design reads with.

### Deprecation

`LexiconService` remains, implemented over `PropertyService`.

| LexiconService rpc | Successor |
|---|---|
| `ExplainNet` | `ExplainEntity`, limited to a net's `role` claims and matched patterns |
| `CompareLexicons` | `CompareAssignments`, once it takes vocabulary and rule changes |
| `GetEffectiveLexicon` | the stack bar's effective-config call |
| `RenderConvention` | `PackDraftService.RenderPack` |

A deprecated rpc says so in its proto comment, with a removal trigger. `LexiconService`'s trigger is
the viewer, the CLI and the `verify-lexicon` skill reading `PropertyService`, and it goes no sooner,
since generated clients call it from outside the repo. [Web services](../web-services/) has the
policy.

## Packs are one document, read part by part

A pack is one of two kinds (agni 2451, 2677). Assignments and keys say how to read a design, so they
live in a lexicon, `lexicons/{lexicon}`. Edge classes, group kinds and asserts say what to check, so
they live in a rule set, `rulesets/{rule_set}`. On this page "pack" means either kind.

A pack is one versioned document with one hash per version. A linked pack mirrors its git repo, so a
server-side edit to one part would fight the next sync, so a linked pack's page edits nothing. Child
resources address each part by its name.

- `lexicons/{lexicon}/assignments/{assignment}`
- `lexicons/{lexicon}/keys/{key}`
- `rulesets/{rule_set}/edge-classes/{class}`
- `rulesets/{rule_set}/group-kinds/{kind}`
- `rulesets/{rule_set}/asserts/{assert}`

Each has its own service (agni 2421, 2491, 2638, 2647, 2677): `LexiconService` serves a stored
lexicon's assignments and keys, and `RuleSetEdgeClassService`, `RuleSetGroupKindService` and
`RuleSetAssertService` a rule set's parts.

- Each has Get, List, BatchGet, Create, Update, Delete and BatchUpdate.
- A write names a draft of the pack and adds an operation to it, so five single edits still make one
  pack version when the draft commits. A write the pack would not load with is refused where it is
  made.
- `Claim.assignment` names a claim's assignment. `PropertyService.GetAssignment` returns it per
  snapshot, since it may come from the default pack, a descriptor or a request.
- `PackDraftService.RenderPack` writes a lexicon, a BOM mapping, a part list or a rule set as a
  project.yaml, as its draft leaves it when one is named (agni 2692).
- Edge classes, group kinds and asserts load and are checked. Nothing evaluates them yet.

## Pack drafts

Trying a change is a value. `CompareAssignments` takes the change as operations on named parts and
stores nothing. Keeping a change is a resource, a draft such as `lexicons/{lexicon}/drafts/{draft}`.
`PackDraftService` serves it (agni 2422).

{{ includeFile "figures/viewer-and-apis-for-properties-drafts.svg" }}

- A draft holds its base version, operations, owner and update time. A reviewer opens it by URL
  and comments before it reaches 40 designs.
- `TryPackDraft` returns an operation, so closing the tab does not stop it.
- When the pack moved since the base, commit applies the operations again. One on a part someone
  else changed stops the commit and names the part.
- A linked pack's commit returns YAML for its repo and never writes the server copy.
- With no store, in the browser engine and the static demo, the draft lives in local storage and
  Try calls `CompareAssignments`.
- A draft untouched for 30 days is listed as stale. The server never deletes it.

## The Groups panel

This section is proposed. Coverage shows which interfaces agni recognized, the only sign that "no
findings" is not "never looked". It shows passes, groups signals and locates their nets. It also
computes its states a second time in `GetInterfaceCoverage`. Groups give all of that from the check
run, so the Groups panel replaces Coverage.

- `ListGroups(snapshot, kind)` returns each group in use, its members by role, and the template
  verdicts on each member, passes included. It reads the check run's verdicts, so the panel cannot
  disagree with the findings.
- A group below its kind's in-use rule, such as one stray net named `CAN1_TX`, is listed under
  "partial matches, not checked". It is never shown as a failure and never hidden.
- Interfaces keep Coverage's signal chips. Domains and differential pairs get their own renderers
  later, and any other kind gets a generic table.
- `GetInterfaceCoverage` remains a view over `ListGroups` under the deprecation policy, until the
  viewer and its tests read `ListGroups`. `TestCoverageReadsTheProjectsProfiles` becomes a groups
  test.

## Paths and rules

This section is proposed. `FindPaths(snapshot, pattern, from, max_matches)` returns matches with
their steps as pin pairs, and says when it hit its cap. The Paths panel runs a pattern from the
selected entity and draws the route. `WalkDesign`
and `ListWalkKinds` become views over `FindPaths` and the default pack's edge classes.
`ListTemplates` lists each template with its parameter schema and implementations. The Rules panel
shows each rule's template, parameters, pack, and the implementation that ran.

## Disagreements on the drawing

A disagreement is an agreement-rule finding, so it highlights and locates with no new drawing code.

A colour-by lens colours nets by one key's effective value, with a legend.

- It offers keys with a closed set of values, such as `domain`, `role` and `bus`, and no numeric
  keys.
- It uses at most eight colours. Past eight values it shows the eight most common, puts the rest
  under "other", and the legend says so.
- A net with no value is grey. A net whose claims disagree is hatched as well as coloured, so the
  mark does not rely on colour alone.
- The focus highlighter's magenta is never in the lens palette.
- The lens is view state, kept per browser.

`ListKeyValues` reads the same `ReadProperty` and `Agree` the rules use. The page draws one PATH
layer per value under every other highlight, and a `HATCH` layer for disagreement, in the SVG overlay
and in WebGL. On a board the layers never draw on copper, and net labels carry the value.

## The stack bar

This section is proposed. A findings list cannot say which config produced it, so the project bar and
the convention bar (`web/src/project.ts`) say it. The stack bar replaces both.

{{ includeFile "figures/viewer-and-apis-for-properties-stack-bar.svg" }}

- A pack that changed since the revision's ship report is marked. Clicking a pack opens the Pack
  panel.
- Every layer off but the default is today's "built-in catalog".
- Another set of packs is another snapshot, so a toggle reads the design again.
- The bar states each layer that is off, so a screenshot with fewer findings carries the reason.

The Properties panel answers per entity, such as "which layer made `12V_FB` a feedback net".

## Constraints this touches

- C23 holds. Explanations, listings, path matches and comparisons derive from a snapshot and are
  verbs. Packs, their parts and drafts persist and are resources.
- C22 holds, since a Try sends its change as a value.
- C31 holds, since `agni explain --format json` emits the wire message.
- C35 holds, since `ListClaims` and the comparison answer as tables.

## Open questions

None at the moment. The decisions on this page were taken in review on 2026-12-12.
