---
title: "Properties in the viewer and the API"
description: "PropertyService, and a proposal for packs read part by part and edited through drafts, a Groups panel in place of Coverage, a colour-by lens, and a stack bar."
---

This page is a proposal. PropertyService and `agni explain` are built (agni issue 2420), and the rest
is not. It shows what
[Names, intent and properties](../names-intent-and-properties/) and
[Paths, interfaces and profiles](../paths-and-profiles/) look like to a person in the viewer and to a
client on the wire.

Picture an engineer who clicks `PMIC_IO_1V8` and asks why agni calls it a 1.8 V rail. The viewer
lists each claim with its source. The name says 1.8 V through the team pack's `rail-volts` pattern,
and the regulator gives 2.95 to 3.05 V. A finding says the two disagree, and the net is hatched on the
schematic. The engineer opens the team pack, adds an override in a draft, presses Try, and sees what
it changes on all 40 designs that attach the pack before anyone commits it.

## What exists today

Much of this extends work mission #1264 built.

| Today | What it does | What it becomes |
|---|---|---|
| Properties panel | a net's roles, each with its reason | a claims section for any entity |
| Lexicon panel | vocabularies with sources, edit, Try, Save as YAML | the Pack panel |
| Coverage panel, `GetInterfaceCoverage` | each detected interface, each required signal with its state | the Groups panel, and Coverage goes |
| Walk panel, `WalkDesign`, `ListWalkKinds` | a walk by kind from a pin, and goal questions | the Paths panel over `FindPaths` |
| Rules panel, `ListRules` | the catalog, selection, availability | the same, with each rule's template, params, pack and implementation |
| Project bar and convention bar | a project resolution error, and the vocabulary picker (agni issue 2573) | the stack bar |
| `LexiconService` | `GetLexicon`, `ExplainNet`, `CompareLexicons`, `RenderConvention` | a view over `PropertyService`, deprecated |
| `LibraryService`, `RuleSetService` | a library or a rule set as one `AnalysisConfig` with files (agni issue 2451) | the same document, read part by part, edited through drafts |

## PropertyService

`LexiconService` answers about naming, and most claims are not naming. An agent asking why U7's
output is 3.0 V would not look inside a service called Lexicon. So a new `PropertyService` answers
for every key, every entity and every kind of claim.

- `ExplainEntity(snapshot, entity)` returns every claim on a net, a pin or a component, with its
  source, its layer, the claims it shadowed, the agreement between claims and any unresolved
  overlap.
- `ListClaims(snapshot, filter)` pages through claims with an AIP-160 filter, such as
  `key = "volts" AND disagrees`. It answers as tables (C35).
- `CompareAssignments(designs, base, operations)` runs a candidate change to a pack's assignments
  over one or more designs and returns the claims and findings that change. It takes the change as a
  value (C22), so it works in the browser engine.

`LexiconService` stays, implemented over `PropertyService`. `ExplainNet` is `ExplainEntity` limited
to a net's `role` claims and the name patterns it matched, and `CompareLexicons` is
`CompareAssignments` over one design. The existing CLI and browser-engine tests keep passing
against the new code. `GetLexicon` becomes part of the stack bar's effective-config call.
`RenderConvention` becomes `LibraryService.RenderLibrary`.

The CLI gains `agni explain <design>`, which explains a net, a pin or a component. `agni lexicon`
stays as an alias for the role slice.

As built, a claim's layer comes from its origin. An assignment's claim has the layer of the pattern
that matched it, and a vocabulary's claim has the layer of the lexicon it was read under. Only volts
are compared for agreement until the key schema says how a text key compares (agni issue 2413), since
the name's `PMIC` and a declaration's `core` are two vocabularies and not a disagreement.
`CompareAssignments` applies its operations to the assignments of the convention each design reads
with. A base pack version comes with drafts (agni issue 2422). `CompareLexicons` answers through the
same comparison, and it waits for `CompareAssignments` to take vocabulary and rule changes before it
can go.

### Deprecation

This is the repo's first deprecated service, so it sets the policy. A deprecated rpc says so in its
proto comment, with a removal trigger. `LexiconService`'s trigger is the viewer, the CLI and the
`verify-lexicon` skill reading `PropertyService`. It is removed after the trigger and not before,
since generated clients in other languages call it from outside the repo.
[Web services](../web-services/) has the policy, and `lexicon.proto` names each rpc's successor.

## Packs: one document, read part by part

Since agni issue 2451 a pack is one of two kinds. Assignments and keys say how to read a design, so
they live in a library, `libraries/{library}`. Edge classes, group kinds and asserts say what to
check, so they live in a rule set, `rulesets/{rule_set}`. On this page "pack" means either kind, and
each kind's parts sit under its own name.

A pack stays one versioned document. Most packs are written in git and pushed or linked, and a
linked pack is a mirror of its repo, so editing parts of it on the server would fight the next sync.
One document also keeps one hash per version.

Each part has a stable id within the pack, and child resources address it.

- `libraries/{library}/assignments/{assignment}`
- `libraries/{library}/keys/{key}`
- `rulesets/{rule_set}/edge-classes/{class}`
- `rulesets/{rule_set}/group-kinds/{kind}`
- `rulesets/{rule_set}/asserts/{assert}`

Each has `Get` and `List`, ten rpcs in all, and each part's id is its name within the pack. Since agni
issues 2421 and 2491 they are built. `ExplainEntity` and `ListClaims` name the assignment behind each
claim in `Claim.assignment`, and `PropertyService.GetAssignment` returns it for the snapshot, with the
layer it is defined in and the layer of each pattern. The link is scoped to the snapshot, since a
claim's assignment may come from the default pack, a project's descriptor or a request, none of which
is a stored library. `RenderLibrary` and `RenderRuleSet` write a pack as a project.yaml, and
`RenderConvention` is deprecated in favour of the first. Edge classes, group kinds and asserts load
and are checked, and nothing evaluates them yet.

Since agni issues 2638 and 2647 each kind of part has a service of its own, with Get, List, BatchGet,
Create, Update, Delete and BatchUpdate: `LibraryAssignmentService`, `LibraryKeyService`,
`RuleSetEdgeClassService`, `RuleSetGroupKindService` and `RuleSetAssertService`, plus
`BomMappingService` for a library's one mapping. A write names a draft of the pack and adds an
operation to it, so five single edits still make one pack version when the draft commits. A write the
pack would not load with is refused where it is made. A linked pack's page edits nothing, since the
next sync would overwrite the edit, and a commit of a linked pack's draft returns YAML for its repo.

## Pack drafts

Trying a change and keeping it are different jobs.

**Trying is a value.** `CompareAssignments` takes the change as operations on named parts, against a
base pack version. It stores nothing.

**Keeping is a resource.** `libraries/{library}/drafts/{draft}`, or a rule set's, holds the base version, the operations, the
owner and an update time. `PackDraftService` serves it since agni issue 2422, and making a draft pins
the pack's version it is based on, so a commit can tell which parts someone else changed. A draft has a URL, so Bob can open Alice's draft, see its results and
comment before it reaches 40 designs.

- `TryPackDraft` runs the draft over every design that attaches the pack. It is a long-running
  operation, so closing the tab does not stop it.
- `CommitPackDraft` writes the next pack version as one write. When the pack moved since the draft's
  base, the operations apply again on the new version, and an operation on a part someone else
  changed stops the commit and names the part.
- A draft of a linked pack can be tried. Committing it produces a patch for the pack's repo, or a
  YAML download, and never writes the server copy.
- In the browser engine and the static demo, which have no store, the draft is a value in local
  storage, and Try sends it to `CompareAssignments`.
- A draft untouched for 30 days is listed as stale on its pack. It is never deleted by the server, and
  it counts toward storage.

## The Groups panel

Coverage does four things. It shows which interfaces agni recognized, which is the only sign that
"no findings" is not "never looked". It shows passes as well as failures. It groups signals by
interface, and it locates a signal's net. It computes its states again in a request of its own,
`GetInterfaceCoverage`, from the profiles' matcher and pull-up walk.

Groups give all four. So the Coverage panel and `GetInterfaceCoverage` go, and the Groups panel
takes their place.

- `ListGroups(snapshot, kind)` returns each group in use, its members by role, and the template
  verdicts on each member, passes included. It reads the verdicts of the check run, so the panel
  cannot disagree with the findings.
- A group below its kind's in-use rule, such as one stray net named `CAN1_TX`, is listed under
  "partial matches, not checked". It is never shown as a failure and never hidden.
- A kind can have its own renderer. Interfaces keep Coverage's signal chips. Domains get a
  crossings table and differential pairs a pairs list, later. A kind with no renderer, a team's own
  included, gets a generic table.
- `GetInterfaceCoverage` stays as a view over `ListGroups` until the viewer and its tests read
  `ListGroups`, under the deprecation policy above. `TestCoverageReadsTheProjectsProfiles` becomes a
  groups test.

## Paths and rules

`FindPaths(snapshot, pattern, from, max_matches)` returns matches with their steps, each crossing as
a pin pair, and says when it hit its cap. The Paths panel runs a pattern from the selected entity,
offers the edge classes its packs define, and draws the route. `WalkDesign` and `ListWalkKinds`
become views over `FindPaths` and the default pack's edge classes. `ListTemplates` lists each
template with its parameter schema and its implementations. The Rules panel shows, for each rule,
its template, its parameters, the pack that made it and which implementation ran.

## Disagreements on the drawing

A disagreement is a finding of the agreement rule. It highlights, shows with every other finding,
and locates through the paths the viewer already has, so it needs no new drawing code.

A colour-by lens answers "where are my 1.8 V nets". The engineer picks a key, and nets are coloured
by its effective value, with a legend.

- It offers keys with a closed set of values, such as `domain`, `role`, `interface` and `bus`.
  Numeric keys such as `volts` are not offered at first.
- It uses at most eight colours. Past eight values it shows the eight most common and puts the rest
  under "other", and the legend says so.
- A net with no value is grey. A net whose claims disagree is hatched as well as coloured, so the
  mark does not rely on colour alone.
- The focus highlighter's magenta is never in the lens palette.
- On copper, the lens colours net labels and the highlighted path, not every trace, so a dense board
  stays readable. With net labels on, a label can add the lens key's value, `PMIC_IO_1V8 · io`.

The lens is view state, kept per browser like the highlight style.

Since agni issue 2425 it is built. `PropertyService.ListLensKeys` lists the keys it offers, every key
a net has a counting claim for whose declared type is not a voltage or a current, and
`ListKeyValues` gives each net its effective value and whether its claims disagree, from the same
`ReadProperty` and `Agree` the rules use. The page draws one PATH layer per value under every other
highlight, and a disagreement as a new `HATCH` layer, dashes as wide as the path, in both the SVG
overlay and WebGL. The layers stay off a board's copper, and a board's net labels carry the value.

## The stack bar

A findings list cannot say which config produced it, which is why the project bar and the
convention bar exist (`web/src/project.ts`). The stack bar replaces both.

- It shows the stack in one line, such as `default · team@h8 · dv1-naming@h3`. Clicking it opens
  the layers in order, each with its version. A pack that changed since the revision's ship report is
  marked. Clicking a pack opens it in the Pack panel.
- A checkbox on each layer views the design without it. Every layer off but the default is today's
  "built-in catalog". Another set of packs is another snapshot, so a toggle reads the design again
  and the bar says it is reading.
- A layer that is off is stated in the bar, such as "viewing without `rulesets/team`", in the place
  where "built-in catalog" shows today. A screenshot of a view with fewer findings then carries the
  reason.

A question about one entity, such as "which layer made `12V_FB` a feedback net", is answered in the
Properties panel. Each claim names its layer and lists the claims it shadowed.

## Constraints this touches

C23 holds. Explanations, listings, path matches and comparisons derive from a snapshot and are
verb-shaped. Packs, their parts and drafts persist and are resources. C22 holds, since a Try sends its
change as a value. C31 holds, since `agni explain --format json` emits the wire message. C35 holds,
since `ListClaims` and the comparison answer as tables.

## Open questions

None at the moment. The decisions on this page were taken in review on 2026-12-12.
