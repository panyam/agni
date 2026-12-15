---
title: "Series and revisions"
description: "A project holds series, a series holds a board's revisions, and each revision is one design."
---

Everything on this page is built, by agni issues 2429 to 2436, 2441, 2442 and 2451. That covers
series, revision numbers, predecessors, related links and server-assigned ids. It covers deleting,
archiving and moving a store written before series. It covers push writing the series id, libraries
copied forward, ship reports, the library pages, and the viewer's series line and compare picker.
Each section below says when a part of it is still a proposal. [Projects and designs](../projects-and-designs/) describes the folders a local
read uses.

Picture a team that starts a board called MotherBoard. They build the first generation, DV0, and
save a revision every time a stretch of work is done. DV0 reaches rev 17. Then they start DV1 from
DV0 rev 17's files. DV0 carries on too, and gets rev 18 and rev 19 for a test build. The same
project also holds a RAM controller board, with revisions of its own.

The team names four things here. There is the project, the generation, the saved revision, and the
link from DV1 back to the DV0 revision it started from. Before series, agni named only a design
and a project, and a stored design changed in place when its files were replaced. A saved revision
had no name, and the link from DV1 to DV0 had no place to live. Series and revisions give each of
the four a name.

## The model

```
projects/p7k2qd9x              "MotherBoard"      always present
series/s4qd2m7x                "DV0"              project: projects/p7k2qd9x
├── @1 ... @17   designs/d81c5w3k ...             labels "r1" ... "r17"
└── @18, @19     designs/d9ef ..., designs/da02 ...  saved after DV1 started
series/s5mn6t2a                "DV1"              project: projects/p7k2qd9x
└── @1           designs/db77 ...                 predecessor: DV0 @17
series/s6tt4r2b                "RAM controller V1"  project: projects/p7k2qd9x
└── @1 ... @29                                    labels "rev2" ... "rev30"
```

A **design** is one revision. It is the same design the engine reads today: one netlist, one
schematic and one board, read under libraries and checked against rule sets. It holds its artifacts,
its own intent and its reports, as it does now. The code keeps the name `Design`, and the viewer's
crumb shows a design by its project, series and number, "MotherBoard / DV0 @12", with steps to the
revisions on either side (agni issue 2436).

A **series** is an ordered list of designs. It is the generation the team works on for a while,
such as DV0. Saving a revision appends a design to the series. It is a resource of its own,
`series/{series}`, and names the project it belongs to. Moving a series to another project changes
that one field.

A **project** is always present. Series name it, and it names default rule sets. A design created with
no series gets a series of its own, titled after it, in the implicit project `projects/global`. Two
unrelated boards in one series would each read as the other's predecessor. A one-file read on a
laptop works off the same model in memory, and writes nothing.

## Ids and labels

The server assigns every id, and an id never changes. That holds for a project, a series, a design
and a library or a rule set. An assigned id starts with its kind's letter, `p`, `s` or `d`, then seven random letters
and digits, so a bare id read in a ticket says what it names. A request may still give an id, and a
taken one is refused. The id is canonical. A resource's `name`, as AIP uses the word, is its path with that
id, such as `designs/d81c`. A person gives each one a label, the `title` field the records already
carry. A title can change at any time and is a search string only. A label
is for display and lookup only. Renaming a project, a series or a design changes its label alone,
so no link, report, snapshot or predecessor moves.

A design also has a **revision number** within its series. The server assigns it when the design is
appended, starting at 1. It never changes, and it is never reused, even after a design is
archived or deleted. So `series/s4qd@17` always means the same design. A team's own revision
scheme, such as "1.1.3" or "DV0-r17", goes in the design's label, since teams name revisions in
their own ways.

So one design has two addresses, and both are ids.

- `designs/{design}` names it directly.
- `series/{series}@{n}` names the nth revision of a series, and resolves to the same design.
  `GetDesign`, `UpdateDesign`, `DeleteDesign` and a snapshot's design take it, and every answer
  carries the design's own name. It is an artifact's parent too, as in
  `series/{series}@{n}/artifacts/{artifact}` (agni issue 2441).

The series id `s` is never a design id. A series is the list, and `@n` picks one design from it.

A person types labels, so the CLI and the viewer accept a label wherever they accept an id. They
resolve it to an id at once and refuse a label that matches more than one record, naming the
matches. Everything the server stores names ids. Labels need not be unique, but the server warns
when a new label repeats one already in use in the same project or series.

Each series belongs to one project, and each design belongs to one series. A project keeps no list
of designs. `ListDesigns` with `project = "projects/p"` returns the designs in p's series (agni issue
2441). Before series, a stored design belonged to no project, and many projects could list it (agni
issue 1694). This model gives that up.

## A design's predecessor

Every design names at most one `predecessor`, which is another design. A diff from "the previous
revision" reads it. So does a mark carried forward to the next revision (agni issue 1611).

The server fills `predecessor` when a design is created. A design appended to a series takes the
series' last design, unless the request names another. A request can name a design in another
series. That is how DV1 rev 1 names DV0 rev 17, and that link records the actual branch point. A
series-level link would say only that DV1 came after DV0, and a diff would then pick DV0 rev 19,
which DV1 never saw.

The server stores `predecessor` on the record. It never derives it from series order at read
time. So deleting, archiving or reordering a design never changes another design's predecessor
without a write that says so.

"Series B follows series A" is never stored. It is derived. B follows A when B's first design has
its predecessor in A. The viewer offers "Compare with DV0 @17" on DV1 @1, which diffs DV1 @1
against DV0 @17 in one click (agni issue 2436).

The designs form a graph with one parent each, much like git commits. A series is a named, ordered
run through that graph, much like a branch. Three rules hold.

- A design has one predecessor or none. History stays a line, as a git main does when every branch
  lands by rebase or squash.
- A predecessor can never be one of the design's own descendants. The server refuses a write that
  would make a cycle.
- A design that another design names as its predecessor cannot be deleted by a plain delete. The
  next section covers that.

## Deleting a design that has successors

Picture an engineer who deletes DV0 rev 17 to tidy the list. DV1 rev 1 names it as its
predecessor. If the delete went through, DV1's "compare with previous" would have nothing to read.
A diff that silently picked another revision would be worse.

So `DeleteDesign` refuses while any design names this one as its predecessor or lists it as related
(agni issue 2431). The error names each one. A request can take one of two ways through, and each
call does what its name says.

**Archive** with `UpdateDesign`, update_mask `archived`. The design stays, with its record, its
artifacts and its reports. It drops out of `ListDesigns` unless the request sets `show_archived`,
as AIP-164's `show_deleted`. It still resolves by its name and as `series/{series}@{n}`, so a
successor's predecessor link and a diff against it keep working. It changes nothing until it is
unarchived: no artifact write, no new report. No new design may name it as its predecessor, and an
append's default predecessor skips it. Archiving is an update, so every resource keeps to C23's
standard methods. An archived design still counts toward storage, since its files stay.

**Delete with `force`.** The server clears the link on every design that names this one, then
deletes it. Each records what it lost, `removed_predecessor` or `removed_related`, with the removed
design's name, title, a content hash over its artifacts, and the time. A diff against "the previous
revision" on a successor then says the predecessor was deleted. It never falls back to some other
revision. A forced delete cannot be undone.

The records hold no lock across designs, so a delete first marks the design in its series as one an
append skips. A design saved into the same series at that moment cannot take it as its default
predecessor. A design in another series that names it at that moment can still race the delete.

Deleting a series or a project follows the same rule. A plain delete refuses while the series holds
designs, or while a series names the project. A forced delete archives the series and every
design in it, or every series naming the project, and keeps them, so every `series/{series}@{n}`
still resolves. An archived series drops out of `ListSeries` unless the request asks for it, and
takes no new revision.

## Resource names

Designs keep their flat names, `designs/{design}`. A design's record gains `series`, `predecessor`
and `revision`, the number within its series. A snapshot, a report, an artifact and every link
minted today keep resolving unchanged (C32).

`series/{series}@{n}` is to take over from `designs/{d}@{rev}` (agni issue 1725), which names a git
ref on a linked design, and both resolve today (agni issue 2455). A git-linked series creates one design per tag. The tag name
becomes the design's label, so a person can still type the tag, and the CLI resolves it.

| Resource | Methods |
|---|---|
| `projects/{project}` | Create, Get, List, Update, Delete (refuses while a series names it; `force` archives its series) |
| `series/{series}` | Create, Get, List, Update (including `archived`), Delete (refuses while it holds designs; `force` archives them) |
| `designs/{design}` | Create (into a series), Get, List, Update (including `archived`), Delete (refuses with successors; `force` unlinks them) |

## How a revision is saved or replaced

**Saving a revision** creates a new design in the series. It copies the previous design's
artifacts forward by hash, so nothing is uploaded twice, and the request replaces the artifacts
that changed. `agni designs push` from a folder appends a revision this way. So does a node's push
in the nodes mission (agni issue 2162), and so does a new tag on a git-linked series.

**Replacing a revision** updates an existing design's artifacts in place, as `UpdateArtifact` does
today. The store already builds a new view per write and never changes an old one. Code and docs
call that internal step a version from now on, so that "revision" means only the saved one.
Reports run before the replacement keep their hashes, and `design_changed` flags them, as it does
today.

## Libraries, rule sets, conventions and labels

Libraries, rule sets, their layering and copying libraries forward are built (agni issues 2433,
2451). Ship reports and pinned versions are built (agni issue 2434). Revision label templates are
still a proposal.

Three different things get called "naming", and they live in different places.

- **Labels** name a project, a series, a design, a library or a rule set for people. They live on
  each record, and they change nothing a check reads.
- **Naming conventions** decide what a net called `+3V3_SYS` means to a rule. Their lexicon lives in
  a library, next to symbols, derived relations and the BOM mapping, since it stamps properties on nets
  as the design is read. Their naming rules live in a rule set, next to profiles, params, rules,
  query sets and checklists. Both change findings.
- **A revision label scheme** is how a team labels its revisions, such as "DV0-r17" or "1.1.3".
  It lives on the project as a template, with `r{n}` as the default, and a series can override
  it. The server fills a new design's label from the template unless the request gives one. It
  changes no finding, so it goes in neither.

A library answers "how is this design read", a rule set "what is it checked for", and the grouping
"what belongs together". A design names the libraries it reads under, and a project names the
libraries and rule sets every one of its designs reads and is checked under. Each has a server-assigned id and a label, like everything else
here. A read layers them in this order. Each later layer replaces the lexicon, the naming rules and
params, and adds profiles, symbols and derived relations.

1. The design's own intent.
2. The design's libraries.
3. The project's rule sets: the default rule sets of the project the design's series names. A
   project a mounted folder declares lists the rule sets linked from that folder (agni issue 2599).
4. The rule sets the request names.

A rule set named in two layers applies once, at its first place. A snapshot or a report that sets
`ignore_default_rule_sets` leaves the project's out, such as to try one rule set by itself. The
design's libraries still apply, since without them it reads wrong.

A new revision copies its predecessor's libraries forward, as it copies artifacts and intent. So a
library named on DV1 rev 1 reaches every later DV1 revision, and a RAM controller series that reads
under its own team's library keeps it. Git works the same way. It has no per-branch config, and a
`.gitattributes` travels in each commit's tree. Each revision records when its libraries changed in
`libraries_update_time`. A series has neither of its own. One can be added later as a layer between
the project and the design without changing any existing design. Rules are a check-time choice, so
nothing attaches a rule set to a design.

A library or a rule set changes over time, and its content hash moves with it. A design follows its
libraries' latest content by default, and a check follows its rule sets', as a snapshot does today.
A report pins the hash of every library and rule set it ran under, so a later change flags the
report with `libraries_changed` or `rule_sets_changed` and never rewrites it.

A shipped revision keeps following its rule sets. Picture a team that adds an ESD rule in June after
a field failure. They need to know which boards shipped in March have the same gap, so the new rule
has to reach them. The record of what a board shipped with is its **ship report**. `FreezeDesign`
takes a report on the revision, or runs one, and keeps it as the ship report. It pins each library
the report read the design under, so the frozen revision reads as it shipped, and its libraries name
versions such as `libraries/mb@3f2a9c1b7d0e`. A version is the start of the library's hash. A frozen
revision takes no artifact write, and no change but its title, its related designs and being
archived. Its next revision copies the libraries without their versions, so it follows the latest
again.

`GetShipDelta` checks the frozen revision again under its ship report's rule sets as they are now.
The design page and the series page show its line: "ship report under `rulesets/team@2d1dc4965d8f`,
4 new findings since, from `rulesets/team` changes". Each new finding names the changed rule sets
that can have brought it. With one change that is exact. With several it names them all, and with
none the server's own rules changed.

A team that wants its rules frozen with the board freezes with `pin_rule_sets`. That keeps each rule
set the ship report read as `rulesets/team@<version>`, which a check or a report can name. The
startup sweep keeps a pinned version's view and files (agni issue 1746), and deleting the rule set
leaves its pinned versions. Pinning is opt-in. The server counts no storage per project yet, so a
pinned version is not counted against one.

Each design sits in one project, so a report no longer needs to name a project to find its default
rule sets. A revision never needs its own copy of a library or a rule set.

A `design.yaml` can carry its own conventions or checklists today, and a stored design keeps only
its intent. In this model a push makes those sections a library and a rule set of the design's
own. So a board kept under an older naming scheme keeps its scheme on the server.

## The local folder

`agni designs push` does what this section says, apart from its last paragraph (agni issue 2432).

The folder layout already has this shape. A folder's `project.yaml` becomes a library and a rule
set, as `agni designs push` keeps it today. Each `design.yaml` names its series, and that becomes the series in
the project. Each folder holding a `design.yaml` is one revision. A `design.yaml` gains an optional
`title:` and an optional `predecessor:`, which names another design. `agni check <folder>` reads the
folder as it does now.

The `name:` in a `project.yaml` or a `design.yaml` becomes a title. A second push of the same folder
has to find the series it pushed to before, and a title cannot find it, since a title can change and
need not be unique. So the series id lives in `design.yaml`, committed with the board.

- The first push creates the series and writes `series: series/s4qd2m7x` into `design.yaml`. It
  shows that one-line change and asks before writing, or takes `--yes` with no terminal, and it
  changes nothing else in the file. A label from before series titles the series it makes.
- A folder with no `design.yaml` has nowhere to keep the id, so each push would start a new series.
  Push refuses it, and asks for `--series` to append or `--new-series` to start one.
- A `design.yaml` push can't write, such as one in a folder mounted read-only, can't keep the id
  either. Push stores the design anyway, and prints the `--series` that appends to it next time
  (agni issue 2557). The compose bundle mounts design folders that way.
- Every clone carries the name, so a teammate's push appends to the same series. A rename on the
  server changes nothing.
- Every push prints what it will do, such as "append revision 18 to DV0 (`series/s4qd2m7x`) in
  MotherBoard". A folder the latest revision matches, in its files and in what its `design.yaml`
  declares, appends nothing.
- `agni designs replace` changes a revision's artifact in place, so a push never does.

Copying a folder copies its id. Picture an engineer who starts DV1 by copying `boards/mb-dv0`. The
copy still names `s4qd`, and its first push would append DV1 to DV0's history. So push compares the
folder with the series' latest revision first. When the entry file's name changed, or more than half
the files have new names, push stops and asks whether to append to DV0 or start a new series after
it, whose first revision names DV0's latest as its predecessor. Without a terminal, `--append` or
`--new-series` answers. That test is a heuristic, and a DV1 that keeps DV0's file names passes it.
The printed line is the last guard.

This last part is still a proposal, with agni issue 2455: a series linked to a git repo needs no id in the folder. Its artifacts record their `source`, the
mount, path and ref, and that source names the series.

## Moving existing designs

`agni serve` moves a store written before series at startup, under a lease, so one of several
servers sharing the store does it while the rest serve (agni issue 2435).

- Existing designs and projects keep the ids they have, since those ids already never
  change. A record with no `title` shows its id. Only new records get server-assigned ids.
- Designs sharing one series label join one series titled with the label. Its id is the label when
  that is a free id, such as `series/jetson`. A design with no label gets a series of its own,
  titled after the design.
- A series belongs to the one stored project whose record listed its designs, as records did before
  agni issue 2441. A series whose designs no project lists, or several do, goes into `projects/global`, and the server logs a design several projects
  list, for an operator to move with `UpdateSeries`.
- Revision numbers follow each design's update time, then its name. Each design's predecessor is the
  one before, written onto its record. The move stamps each record's update time.
- Running the move again, or after a crash part way, moves only what is left and numbers no design
  twice.

## Constraints this touches

C23 says "designs that name one `series` group as its versions". That sentence would say a series
is a resource that holds an ordered list of designs, and that a design names its predecessor. C23
also says a user "still picks its id (AIP-122)" for a stored project or design. In this model the
server assigns new ids, which never change, and the user picks a title, which is a search string.
Existing ids stay as they are. C23 now says so (agni issues 2429, 2430). The rest of C23 holds. This model also reverses agni issue 1694's rule that a design belongs to no
project.

## Not covered here

A checkout is a user's private working copy of a revision. It holds artifact replacements and
design-level assignments, such as intent rows and pin-role overrides, and nothing else. Saving it
appends a revision whose predecessor is the checked-out one, or replaces that revision. A checkout
records its base's hash, so when someone replaces the base while the checkout is open, the checkout
says so and asks whether to rebase before saving. A change to a rule set is a rule set draft, tried
against every design checked under it, since a rule set reaches beyond one revision. Marks get a draft
state in the markup mission (agni issue 1611). Checkouts get a page of their own when they are built.

A design never has two predecessors. Picture DV1 integrating a separate power board, PWR rev 5,
onto the mainboard. DV1 rev 1 names DV0 rev 17 as its predecessor and lists PWR rev 5 under
`related`, as `incorporates`. A related link is a design id and a kind, such as `incorporates` or
`variant_of`. The viewer's compare picker offers the predecessor first and the related designs
next, then the rest of the series and the predecessor's series, with archived revisions on request
(agni issue 2436). Nothing carries
forward through a related link, since the merged board renumbers its parts and PWR's U1 is not
DV1's U1. Mapping identities across a merge waits on agni issue 971. A plain delete of a design that
another design lists as related is refused, with the same archive and unlink paths as a predecessor.

## Open questions

None at the moment. The decisions on this page were taken in review on 2026-12-12.
