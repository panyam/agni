---
title: "Series and revisions"
description: "A project holds series, a series holds a board's revisions, and each revision is one design."
---

Agni issues 2429 to 2436, 2441, 2442 and 2451 built this page. A section says so when a part of it
is still a proposal. [Projects and designs](../projects-and-designs/) describes the folders a local
read uses.

Picture a team with a board called MotherBoard. They save revisions of the first generation, DV0,
up to rev 17, then start DV1 from DV0 rev 17's files. DV0 carries on to rev 19 for a test build.
The same project holds a RAM controller board. Series and revisions name the project, each
generation, each saved revision, and the link from DV1 back to DV0 rev 17.

## The model

{{ includeFile "figures/series-and-revisions-model.svg" }}

| Resource | What it is |
|---|---|
| **design** | One revision. The engine reads it as before, one netlist, one schematic and one board under its read config and rule sets. It holds its artifacts, its own intent and its reports. The viewer's crumb shows "MotherBoard / DV0 @12", with steps to either side (agni issue 2436). |
| **series** | An ordered list of designs, such as DV0. Saving a revision appends to it. `series/{series}` names its project, so moving a series changes that one field. |
| **project** | Always present. Series name it, and it names default rule sets. A design created with no series gets a series of its own, titled after it, in `projects/global`, so two unrelated boards never read as each other's predecessor. |

A one-file read on a laptop builds the same model in memory and writes nothing.

## Ids and labels

The server assigns every id, and an id never changes. An assigned id is its kind's letter, `p`, `s`
or `d`, then seven random characters, so a bare id in a ticket says what it names (`service/ids.go`).
A request may still give an id, and a taken one is refused. A resource's AIP `name` is its path,
such as `designs/d3hc5w2k`.

A person gives each record a label, the `title` field. A title can change, need not be unique, and
works only as a search string. A rename moves no link, report, snapshot or predecessor. The CLI and
the viewer accept a title wherever they take an id, resolve it at once, and refuse a title that
matches more than one record, naming the matches. Everything the server stores names ids.

The server numbers a design within its series when it is appended, from 1. The number never
changes and is never reused, even after an archive or a delete. A team's own scheme, such as "1.1.3"
or "DV0-r17", goes in the title. One design has two addresses, and both are ids.

| Address | Names |
|---|---|
| `designs/{design}` | the design directly |
| `series/{series}@{n}` | the nth revision. `GetDesign`, `UpdateDesign`, `DeleteDesign`, a snapshot and an artifact's parent (`series/{series}@{n}/artifacts/{artifact}`) take it, and every answer carries the design's own name (agni issue 2441) |

Each series belongs to one project, and each design to one series. A project keeps no list of
designs. `ListDesigns` with `project = "projects/p"` returns the designs in p's series (agni issue
2441). This reverses agni issue 1694, where a stored design belonged to no project.

## A design's predecessor

Every design names at most one `predecessor`. A diff from "the previous revision" reads it, and so
does a mark carried forward (agni issue 1611). The server fills it with the series' latest design
unless the request names another, which may sit in another series. A series-level link would say
only that DV1 came after DV0, and a diff would then pick DV0 rev 19, which DV1 never saw.

- `predecessor` is stored on the record, never derived from series order. Deleting, archiving or
  reordering a design changes no other design's predecessor without a write that says so.
- "Series B follows series A" is derived, never stored. B follows A when B's first design has its
  predecessor in A. The viewer offers "Compare with DV0 @17" on DV1 @1 (agni issue 2436).
- One predecessor or none keeps history a line, like a git main where every branch merges by
  rebase or squash.
- The server refuses a predecessor that would make a cycle (`service/seriesrevisions.go`).

## Deleting a design that has successors

Picture an engineer who deletes DV0 rev 17 to tidy the list. DV1 rev 1's "compare with previous"
would have nothing to read. So `DeleteDesign` refuses while any design names this one as its
predecessor or lists it as related (agni issue 2431). Two requests get through.

{{ includeFile "figures/series-and-revisions-delete.svg" }}

- Archiving is an update, so every resource keeps to C23's standard methods. `show_archived`
  follows AIP-164's `show_deleted`. An archived design still counts toward storage.
- The records hold no lock across designs. A delete first marks the design as one an append
  skips, so a revision saved into the same series cannot default to it. A design in another series
  that names it at that moment can still race the delete.
- A plain delete of a series refuses while it holds designs, and of a project while a series names
  it. A forced delete archives what they hold and keeps it, so every `series/{series}@{n}` still
  resolves. An archived series is hidden from `ListSeries` unless asked for, and takes no new
  revision.

## Resource names

Designs keep their flat names, `designs/{design}`, and a design's record gains `series`,
`predecessor` and `revision`. Every snapshot, report, artifact and link minted before keeps
resolving (C32). `series/{series}@{n}` is to take over from `designs/{d}@{rev}`, which names a git
ref on a linked design (agni issue 1725). Both resolve today (agni issue 2455). A git-linked series
creates one design per tag, titled with the tag name.

| Resource | Methods |
|---|---|
| `projects/{project}` | Create, Get, List, Update, Delete (refuses while a series names it; `force` archives its series) |
| `series/{series}` | Create, Get, List, Update (including `archived`), Delete (refuses while it holds designs; `force` archives them) |
| `designs/{design}` | Create (into a series), Get, List, Update (including `archived`), Delete (refuses with successors; `force` unlinks them) |

## How a revision is saved or replaced

**Saving a revision** creates a new design in the series. It copies the previous design's artifacts
forward by hash, and the request replaces the ones that changed. `agni designs push`, a node's push
(agni issue 2162) and a new tag on a git-linked series all save this way.

**Replacing a revision** updates a design's artifacts in place with `UpdateArtifact`. The store
builds a new view per write. Code and docs call that internal step a version, so "revision" means
only the saved one. Reports run before keep their hashes, and `design_changed` flags them.

## Read configs, rule sets, conventions and labels

Read configs, rule sets and copying a read config forward are built (agni issues 2433, 2451, 2678).
Ship reports and pinned versions are built (agni issue 2434). Revision title templates are still a
proposal. Three things get called "naming".

| Thing | Lives in | Changes findings |
|---|---|---|
| A label for any record | the record's `title` | no |
| A naming convention, such as what `+3V3_SYS` means to a rule | its lexicon, `lexicons/{lexicon}`, since it stamps net properties at read time; its naming rules in a rule set | yes |
| A revision title scheme, such as "DV0-r17" (proposal) | a template on the project, default `r{n}`, which a series can override and which fills a new design's title | no |

A read config says how a design is read, and a rule set says what it is checked for. A design and a
project each name a lexicon, a BOM mapping, a part list and symbol packs in a read config. A read
takes each field from the design, else its project, else the server's default read config. A project
names the rule sets all its designs use. [What a design reads under](../read-config/) has the
resolution.

{{ includeFile "figures/series-and-revisions-layers.svg" }}

- A project a mounted folder declares lists the rule sets linked from that folder (agni issue 2599).
- `ignore_default_rule_sets` on a snapshot or a report leaves the project's rule sets out. The
  design's read config still applies, since without it the design reads wrong.
- A new revision that names no read config copies its predecessor's, as a `.gitattributes` travels
  in each commit's tree. A series layer can be added later without changing any existing design.
- Nothing attaches a rule set to a design, since rules are a check-time choice.
- A design follows the latest version of each resource its read config names, and a check follows
  its rule sets' latest. A report records the version of each. A later change flags it with
  `read_config_changed` or `rule_sets_changed` and never rewrites it.

A shipped revision keeps following its rule sets. Picture a team that adds an ESD rule in June
after a field failure. They need to know which boards shipped in March have the same gap.

{{ includeFile "figures/series-and-revisions-ship.svg" }}

`FreezeDesign` takes a report on the revision, or runs one, and keeps it as the **ship report**. It
pins each resource the report read under as a version, the start of its hash, in the design's own
read config. `GetShipDelta` shows on the design page and
the series page. With one changed rule set its attribution is exact, with several it names them
all, and with none the server's own rules changed.

`pin_rule_sets` freezes the rules too, as `rulesets/team@<version>`, which a check or a report can
name. The startup sweep keeps a pinned version's view and files (agni issue 1746), and deleting the
rule set leaves them. The server counts no storage per project yet, so no project is charged for a
pinned version.

A `design.yaml` can carry its own conventions or checklists. A push makes them a lexicon and a rule
set of the design's own, so a board under an older naming scheme keeps it on the server.

## The local folder

`agni designs push` does what this section says, apart from its last paragraph (agni issue 2432).
A folder's `project.yaml` becomes the resources its sections name and a rule set. Each folder holding a `design.yaml` is
one revision, and its `name:` becomes a title. A `design.yaml` may add `title:` and `predecessor:`.
`agni check <folder>` reads the folder as before.

A second push has to find the series it pushed to before, and a title cannot. So the series id lives
in `design.yaml`, committed with the board, and every clone appends to the same series.

```mermaid
flowchart TB
  A["agni designs push folder"] --> B{"design.yaml?"}
  B -- "none" --> R["refuse, ask for --series or --new-series"]
  B -- "names no series" --> N["make a series, write its id into design.yaml after asking"]
  B -- "names a series" --> C{"looks like another board?"}
  C -- "yes" --> Q["ask whether to append or start a new series"]
  C -- "no" --> M{"matches the latest revision?"}
  M -- "yes" --> Z["append nothing"]
  M -- "no" --> P["print the plan, append revision n"]
  N --> P
```

- The first push writes `series: series/s4qd2m7x` and changes nothing else in the file. It asks
  first, or takes `--yes` with no terminal. A plain label from before series titles the new series.
- A `design.yaml` push can't write, such as in a read-only mount, can't keep the id. Push stores the
  design anyway and prints the `--series` for next time (agni issue 2557). The compose bundle
  mounts design folders that way.
- Push prints its plan, such as "append revision 18 to DV0 (`series/s4qd2m7x`) in MotherBoard".
- `agni designs replace` changes an artifact in place, so a push never does.

Copying a folder copies its id, so a DV1 started from a copy of `boards/mb-dv0` would append to
DV0. Push treats a folder as another board when the file the latest revision reads is gone, or more
than half the files are new. A new series then names DV0's latest as its first predecessor. Without
a terminal, `--append` or `--new-series` answers. A DV1 that keeps DV0's file names passes the
test, and the printed plan is the last guard.

Agni issue 2455 proposes one more case. A series linked to a git repo needs no id in the folder. Its
artifacts record their `source`, the mount, path and ref, and that source names the series.

## Moving existing designs

`agni serve` moves a store written before series at startup, under a lease. One of several servers
sharing the store does the move while the rest serve (agni issue 2435, `MoveIntoSeries` in
`service/seriesmove.go`).

- Existing designs and projects keep their ids. A record with no `title` shows its id.
- Designs sharing one series label join one series titled with the label. Its id is the label when
  that is a free id, such as `series/jetson`. A design with no label gets a series of its own.
- A series belongs to the one stored project whose record listed its designs. Otherwise it goes
  into `projects/global`, and the server logs each design several projects list, for an operator
  to move with `UpdateSeries`.
- Revision numbers follow each design's update time, then its name. Each design's predecessor is
  the one before. The move stamps each record's update time.
- A rerun, or a run after a crash, moves only what is left and numbers no design twice.

## Constraints this touches

C23 says a series holds an ordered list of designs, and a design names its predecessor. The server
assigns a new stored project's or design's id, and the user picks a title. Existing ids stay (agni
issues 2429, 2430). The rest of C23 holds. This model reverses agni issue 1694's rule that a design
belongs to no project.

## Not covered here

A checkout is a user's private working copy of a revision. It holds artifact replacements and
design-level assignments, such as intent rows and pin-role overrides. Saving it appends a revision
after the checked-out one, or replaces that one. A checkout records its base's hash, and asks
whether to rebase when someone replaced the base. A rule set change is a rule set draft, tried
against every design checked under it. Marks get a draft state in the markup mission (agni issue
1611). Checkouts get a page of their own when they are built.

A design never has two predecessors. When DV1 integrates a power board, PWR rev 5, DV1 rev 1 lists
PWR rev 5 under `related`. A related link is a design id and a kind, such as `incorporates` or
`variant_of`.

- The viewer's compare picker offers the predecessor, then related designs, then the rest of the
  series and the predecessor's series, with archived revisions on request (agni issue 2436).
- Nothing carries forward through a related link, since PWR's U1 is not DV1's U1 after a merge.
  Mapping identities across a merge waits on agni issue 971.
- A related design gets the same delete rule as a predecessor.

## Open questions

None at the moment. The decisions on this page were taken in review on 2026-12-12.
