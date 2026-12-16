---
title: "What a design reads under"
description: "How a design names each artifact it reads under by kind, and how a read resolves each one from the request, the design or its project."
---

This page sets out mission #2637's model. It replaces the library as a stored container with typed
references, one per kind of artifact. Its questions are decided, under "Decided" at the end. agni
issues 2677 and 2678 built the resources, `ReadConfig` and `CheckConfig`, their resolution, `agni
config push`, and a page per resource. Libraries still work beside them, and a read layers what a
`ReadConfig` names after its libraries. Converting stored libraries and removing `libraries/` is
agni issue 2692, and `lexicons/default` is agni issue 2679. "What exists today" says what changes.

## Two libraries, one BOM

Picture a board that reads under two libraries, `lab` and `erp-bom`, and both map a BOM. The board
reads its BOM under `erp-bom`'s mapping, because that library comes later in the list. Nothing on
the design says so. When `erp-bom` names a column the BOM lacks, the check fails, and until agni
issue 2646 the error named neither library.

A library holds every model-changing kind in one record, and a design lists several libraries. Two
libraries can then each hold a BOM mapping, and the list's order decides which one applies.

## Two kinds of artifact

An artifact either changes the model a read builds, or calculates over the finished model.

| Kind | Artifacts | Applies |
|---|---|---|
| Changes the model | symbol packs, lexicon, BOM mapping, approved parts | during the read |
| Calculates over it | rule sets, Datalog modules | at check or query time |

A symbol pack changes the model for xschem and gEDA. Their schematics name a `.sym` file, and the
reader takes each pin's position and number from it before it can join pins to wires
(`readers/xschem/netlist.go`). KiCad copies its symbols into the schematic, and a netlist carries its
pins, so for those formats a symbol pack changes only the drawing.

The lexicon stamps net roles and properties into the model once per read (C20). The BOM mapping
attaches the BOM tier, and approved parts stamp each placement's alternates. A rule set and a module
change nothing in the model. They only ask questions of it.

## One step per kind, in a fixed order

A read runs the model-changing kinds as steps in a fixed order:

1. Parse the design, opening symbols through its symbol packs.
2. Derive roles and properties under its lexicon.
3. Attach its BOM under its BOM mapping.
4. Stamp its approved parts.

Steps 3 and 4 do not depend on each other. Steps 1 and 2 must come first. So nobody orders the
kinds. Order matters only inside a kind that holds several values. Two symbol packs can both answer
one key, and the first one listed wins. Two module files can both define one relation. A lexicon,
a BOM mapping and an approved-parts list are one value each, so no order arises.

## Each artifact is a resource

| Resource | Holds | Kind |
|---|---|---|
| `symbolPacks/{pack}` | symbols by the key a schematic writes, from its own files or a mount folder | changes |
| `lexicons/{lexicon}` | vocabulary patterns, keys and assignments | changes |
| `bomMappings/{mapping}` | which BOM column holds what | changes |
| `partLists/{list}` | each team part number with the maker parts it may be built with, at `partLists/{list}/parts/{part_number}` | changes |
| `rulesets/{rule_set}` | asserts, edge classes, group kinds, rules, profiles, params, checklists | calculates |
| `modules/{module}` | Datalog files of derived relations | calculates |

Each resource has a hash per version, and drafts of its own, `lexicons/{lexicon}/drafts/{draft}`.

A resource that holds a list names each item under it as `/{collection}/{list}/{item type}/{key}`:
`partLists/{list}/parts/{part_number}`, `symbolPacks/{pack}/symbols/{key}`, and a lexicon's
`lexicons/{lexicon}/assignments/{assignment}` and `.../keys/{key}`. Each item type has Get, List,
Create, Update and Delete, and BatchGet and BatchUpdate for reading or writing many items in one
call. A write to an item goes into a draft of the resource that holds it.
The part rpcs #2638 and #2647 built keep their shapes and change parent. For example,
`LexiconService` serves `lexicons/{lexicon}/assignments/{assignment}`. Try on a draft reads every
design whose resolved config names that resource.

Imagine a draft that sets `quantity_column: Qty`. A try of it reads each design's BOM twice, under
the mapping the design reads under now and under the draft's. The draft's `bom` table lists each
designator whose line changed, as `R1 quantity "" → 3`. A design that takes its mapping from its own
descriptor or from another resource adds no rows, since the draft changes nothing it reads. A draft
mapping that names a column the BOM lacks gives one `read` row with the error, and the try goes on
with the other designs. A library's draft that puts a mapping gets the same table (agni 2648).

A lexicon's assignments set only keys it declares, and both sit in one resource. Approved parts look
up a BOM line by the mapping's `part_number_column`, which crosses two resources. A read with an
approved-parts list and a mapping that names no team part number column fails, naming both.

## A design names them by kind

A project, a design and a request each carry the same record:

```proto
message ReadConfig {
  string lexicon = 1;                // "lexicons/{lexicon}", or "lexicons/{lexicon}@{version}"
  string bom_mapping = 2;
  string part_list = 3;              // "partLists/{list}"
  repeated string symbol_packs = 4;  // the first to answer a key wins
}

message CheckConfig {
  repeated string rule_sets = 1;
  repeated string modules = 2;
}
```

None of the fields is required. A design is created with an empty record, and it reads, draws and
diffs with none of them. An activity that needs a missing one skips it and says why, as a design
with no BOM skips the `bom-*` rules today.

## A read resolves each field

Each read resolves each field from the nearest place that sets it:

1. the request, for one run
2. the design
3. the design's project
4. the server's default `ReadConfig`, whose lexicon is `lexicons/default`

A repeated field resolves the same way, as a whole list. A design that lists symbol packs replaces
its project's list rather than adding to it. A design that wants its project's packs plus one of its
own copies the project's list and edits the copy, and the design page offers to start from the
project's list. There is no marker that means "the project's list here", since that came from
layering files on a file system.

The read records each resolved reference at its version. A snapshot's identity is the design's
content and those versions. A check's results are keyed by the snapshot and the versions of its
rule sets and modules. A report records both, so a later read can say what changed since. Freezing a
design pins every resolved reference at its version, as freezing pins libraries today.

A change to a project's lexicon reaches every design that does not set its own. Nothing is copied
into the design on first use.

## What exists today

| Today | Proposed |
|---|---|
| `libraries/{library}` holds symbols, modules, BOM mapping, lexicon and approved parts | each is a resource of its own |
| `Design.libraries` and `Project.default_libraries`, in order | `ReadConfig` on each, one field per kind |
| a later library's single-valued section silently replaces an earlier one's | one reference per single-valued kind, so no conflict can arise |
| `rulesets/{rule_set}`, named by `Project.default_rule_sets` and a request | the same resource, named by `CheckConfig` |
| `lib:` modules live in a library | `modules/{module}`, named by `CheckConfig` |
| a library's draft spans its sections | a draft belongs to one resource |

agni has no public clients, so the change takes no deprecation release.
- Each library becomes one resource per section it holds, named after the library: `lab`'s
  lexicon becomes `lexicons/lab`.
- A design's `libraries` become its `ReadConfig`. Where two libraries held one single-valued
  section, the later one's reference is kept, which is what the read uses today, and the migration
  lists each such design.
- A `project.yaml` keeps its sections. A push or an import writes each section into its resource.

The library page's sections become one page per resource, on the same `packpage.tsx` frame. The
design page's "Reads under" section shows the resolved `ReadConfig`, with where each field came
from.

## Decided

- **A part list's name.** `partLists/{list}`, with its parts at `partLists/{list}/parts/{part_number}`.
  A list is a resource a `ReadConfig` names, and one a person opens to see its parts. The
  approved part rpcs from agni issue 2645 move onto `PartListService` unchanged.
- **No inherit marker.** A design's list replaces its project's whole, as "A read resolves each
  field" says.
- **The built-in lexicon is a stored lexicon.** `lexicons/default` holds the built-in vocabulary, and
  the server's default `ReadConfig` names it.
  - On start, the server makes it from the built-in vocabulary when it is missing, and never
    overwrites one that exists, so a team's edits survive a deploy.
  - An admin can make it or reset it by a command. The command writes a draft, so a release's newer
    built-in vocabulary is tried against the team's designs before it is committed.
  - A team changes it by editing it, or replaces it by naming another lexicon in a `ReadConfig`.
