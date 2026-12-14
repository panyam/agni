---
title: "Marks and acknowledgements"
description: "A note anchored in a design, kept beside it on the server, and read again on each revision."
---

Agni issue 1613 decided this design, and mission #1611's tickets build it. Agni issue 2397 built
MarkService, the store, the part, pin, net and finding anchors, and team acknowledgements in the
Checks panel. Agni issues 1594 and 1616 built marks on a part, a pin or a net in the viewer, with
their changed and missing readings, and `agni open`'s per-user marks folder. Personal marks wait on
#2398, resolving on #1615, links on #1614, and points and areas on #1617. Each section below says when a part of it is still a proposal.
`make -C exercises markup` walks the mission, and each step still to come waits on its ticket.

Picture a review of Jetson's cut. The engineer marks C38 with "suspect, check its value", and marks
GND and the debug UART's TX net. A check flags `bulk-cap` on `/Power/USBPD1_HV`, and the team knows
the load cap is fitted at assembly. So the engineer acknowledges that finding with the reason "load
cap fitted at assembly". The finding moves into an Acknowledged section, and it stops counting as a
failure. The next day the design's next revision changes C38 from 100 nF to 220 nF, removes C34,
and renames the TX net. The C38 mark now says changed, and it names the value. The C34 mark says
missing. The acknowledgement goes back to red, because C38 sits on the net the check judged.

A **mark** is a note anchored to one place in a design. It is kept outside the design's files, and
it is read again on every revision of the design's series. An acknowledgement is a mark anchored to
a finding, with a reason. It keeps the finding and its verdict, and it only groups the finding
apart, as the verdicts tutorial's "no waived" asks. One resource holds both, so a reader finds
every note on a design in one list.

## Anchors

A mark carries one anchor. Each anchor kind has a key that names it the same way on every revision.

| Anchor | Key | Ticket |
|---|---|---|
| A part | its ref-des, `C38` | #1594 |
| A pin | its part's ref-des and the pin number, `R123.1` | #1594 |
| A net | its name, `/Power/USBPD1_HV` | #1594 |
| A point or an area on a sheet | the sheet's path and the point or box in the sheet's millimetres | #1617 |
| A point or an area on a board layer | the layer's name and the point or box in board millimetres | #1617 |
| A finding | its verdict id, `bulk-cap:(net:/Power/USBPD1_HV)` | #2397, #2398 |

A finding's verdict id is `check.VerdictID`, the rule and its subjects spelled by name. A finding
from a rule that states no considered set carries no verdict id. Its key is then spelled by
`check.VerdictID` from its rule and subject.

A checklist item is no anchor. A checklist note belongs to one outcome in one review run, and the
run keeps it (see "What agni keeps already").

## What a mark records

- The note, plain text.
- A status, open or resolved, which people set.
- A scope, team or personal. A team mark shows to everyone who can read the design. A personal mark
  shows only to its author.
- The author, from `service.CallerFrom`. A server with no sign-in has one caller with an empty
  subject, so every mark there is that one person's, and a personal mark shows to everyone who
  reaches the server.
- When it was made and last changed.
- The design it was made on, and that design's series.
- For an acknowledgement, the reason.
- What the anchor looked like when the mark was made, as a few named fields (next section).

Replies wait for threads, which mission #1611 leaves out.

## Reading a mark on another revision

Each anchor kind records a few fields when the mark is made. The server reads them again from the
revision being viewed, and compares.

| Anchor | Fields it records |
|---|---|
| A part | value, footprint, MPN, do-not-populate, and each pin's net |
| A pin | its net, and its part's value |
| A net | each member pin, and each member part's value, footprint and do-not-populate |
| A finding | the fields of its subject and of each context entity, by their kinds above |
| A point or an area | none, since the sheet or the layer either exists or not |

A mark then reads one of three things.

- **Missing** when its key names nothing in the revision. C34's mark reads missing after C34 is
  removed. A renamed net's mark reads missing too, since a guess at the new name could land on the
  wrong net. When the semantic diff pairs the old name with a new one by identical pins, the reason
  names that pairing, and the mark stays where it was.
- **Changed** when the key resolves and a field differs. The reason names each field, its old value
  and its new one, such as "value C_100n_0402 to C_220n_0402".
- **Unchanged** otherwise.

These fields match what the [semantic diff](../semantic-diff/) counts as a component change and a
hard net change. A soft net change, an attribute alone, changes no mark. A net mark records its
member parts' values, so a value change on a capacitor reads as a change on every net that
capacitor touches. That is deliberate for an acknowledgement. `bulk-cap` judged the capacitors on
the rail, so a new capacitor value has to send the finding back to red.

The status sits apart from what the comparison reads. A resolved mark stays resolved on a later
revision, and the viewer shows it as resolved whether its anchor changed or not.

On the made-on revision every mark reads unchanged. On another revision of the same series, the
mark reads against that revision. A stored series orders its revisions by number. A folder series
has no numbers, so a mark there reads against every other folder that names the series.

## Acknowledgements

An acknowledgement's state comes from two places. The mark's comparison says whether its finding's
subject is missing, changed or unchanged. The reader's current check run says whether the finding
is raised.

| Finding raised | Comparison | The finding shows as |
|---|---|---|
| yes | unchanged | Acknowledged, apart from the failing findings, with the reason, author and time |
| yes | changed | failing, red, with "acknowledged before, and what it judged changed" and the fields |
| no | unchanged or changed | not listed. The mark says the finding is no longer raised |
| no | missing | not listed. The mark says missing |

Counts of failing findings leave out the acknowledged ones. The verdict itself never changes, so a
consumer reading the check-result document sees the same verdicts with or without marks. A review
run kept by `ReviewService` records the acknowledgements in effect when it ran, beside its results,
so the saved run still says why a finding sat apart.

A personal acknowledgement groups the finding apart for its author alone. Everyone else sees it
red.

## The resource

Marks are a top-level collection, `marks/{mark}`. A mark follows its series across revisions, and a
design served from a mount has no resource name to nest under, so the collection can't sit under a
design. The server assigns each id, as it does for designs and series (C23).

`protos/agni/v1/webapi/marks.proto` holds the service. Its rpcs name a snapshot, as the other
viewer services do, and the server reads the snapshot's design and series from it.

| rpc | What it does |
|---|---|
| `ListMarks` | the series' marks the caller can see, each with its `reading` and `reading_reason` on the snapshot's design |
| `GetMark` | one mark by name, unread |
| `CreateMark` | records the anchor's fields from the snapshot's design, and stamps the author and times |
| `UpdateMark` | changes `note`, `status` or `acknowledgement.reason` under an update mask |
| `DeleteMark` | removes a mark, which takes an acknowledgement back |

A mark carries its anchor (`component`, `pin`, `net` or `finding`), note, status, scope, an
optional acknowledgement with its reason, author, times, and the `recorded` fields. An anchor the
design does not hold is NOT_FOUND at CreateMark, since a mark on nothing could only ever read
missing. Points and areas join the anchor as fields 4 and 5 with #1617. Export and import of a
series' marks are still a proposal, with #2174.

A stored design's series is its own. A mount design's series is the mount and the `series:` label
its `design.yaml` gives, so `series` holds `mount://probe#jetson-cut`. A design in no series is its
own series.

## Where marks are kept

Marks are one more kind of record under `agni serve --store`, beside review runs, snapshots and
design records. `service.MarkStore` is the port. `cmd/agni` adapts it over `internal/records.Store`,
made with `storeRecords(store, "marks")`, as `osReviewStore` is. So marks run on every backend the
store runs on, a folder, sqlite, Postgres and Datastore, and `make test-stores` covers them. A
server with no `--store` keeps no marks. Its MarkService answers FAILED_PRECONDITION and names
`--store`, as ReviewService does.

- Each mark is one protojson record. On a folder store it is a JSON file under the store's `marks`
  folder, at `{series key}/{id}.json`. The key is the first 16 hex digits of the series name's
  SHA-256, so a label never steers a key. A mark's name carries the key, `marks/{key}.{id}`, so the
  store finds a mark without an index.
- One record per mark means two people marking at once write two keys. An update reads the record
  with its version and writes it back with `Replace`, so a race answers ABORTED rather than losing
  an edit.
- Design mounts stay read-only. A mark never writes into a project folder, an archive or an upload.
- The serve role keeps the mark writes, since a mark changes no design.
- Still a proposal, with #2174: an export as one file of the series' marks, so marks travel between
  machines.

`agni open` has no store, so it keeps marks in a folder of records under the user's state folder,
one per project root, named by a hash of the root's path. `--marks-dir` picks another folder.

The browser engine answers every mark rpc UNIMPLEMENTED, so a viewer with no server offers no mark
and no Acknowledge. Its IndexedDB store is #2512.

## What agni keeps already

- **Review runs** (`service.ReviewStore`, `agni reports`) keep a check run's results. A run is
  evidence, so it never changes after it is kept. Marks stay out of it. Still a proposal, with
  #1618: a kept run lists the acknowledgements in effect when it ran, and a report renders the
  marks beside it.
- **Checklist notes** (`ItemOutcome.note`) say why one item in one run came out as it did. They
  stay with the run, for the same reason.
- **Saved query sets** live in a project's files, under its `queries:` tier, and travel with the
  project through git. They are read-only on a server, and a mark holds no query. Named lists of
  marks (#2174) are a different thing, and come later.
- **Datasheet annotations** (`dsservice.AnnotationStore`) mark places in a datasheet PDF, keyed by
  the document. They stay apart, since a datasheet belongs to a part, not to a design.

## Constraints this touches

C1 and C13 hold, since the service reads marks through a port and `cmd/agni` owns the storage. C23
holds, since a mark is a stateful resource with AIP names, standard methods and an update mask. C30
is untouched, since a mark never changes a rule or a verdict.

## Open questions

None. The decisions here were taken on agni issue 1613, in review of the mission's plan, on
2026-12-13.
