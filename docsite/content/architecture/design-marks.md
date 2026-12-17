---
title: "Marks and acknowledgements"
description: "A note anchored in a design, kept beside it on the server, and read again on each revision."
---

Agni issue 1613 decided this design, and mission #1611's tickets build it. These parts are built.

- MarkService, the store, the part, pin, net and finding anchors, and acknowledgements in the
  Checks panel (#2397).
- Who sees a mark: everyone, its author alone, or users and groups by name (#2398).
- Marks on a part, a pin or a net in the viewer, with their changed and missing readings, and
  `agni open`'s per-user marks folder (#1594, #1616).
- Resolving and reopening a mark, and hiding the resolved ones in the Marks panel (#1615).
- A link to a mark, `?mark=marks/<id>`, that opens the design at it (#1614).
- Named lists of marks, imported and exported as CSV, with the acknowledgements as one more list
  (#2174).

Points and areas wait on #1617. `make -C exercises markup` walks the mission as alice, with bob as
the teammate, and each step still to come waits on its ticket.

Picture a review of Jetson's cut. The engineer marks C38, C34 and the debug UART's TX net. A check
flags `bulk-cap` on `/Power/USBPD1_HV`, and the load cap is fitted at assembly. So the engineer
acknowledges the finding with that reason, and it stops counting as a failure. The next revision
changes C38 from 100 nF to 220 nF, removes C34, and renames the TX net.

{{ includeFile "figures/design-marks-reading.svg" }}

A **mark** is a note anchored to one place in a design, kept outside the design's files and read
again on every revision of its series. An acknowledgement is a mark on a finding, with a reason. It
keeps the verdict and only groups the finding apart, as the verdicts tutorial's "no waived" asks.
One resource holds both.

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

The finding key is `check.VerdictID`, the rule and its subjects by name. For a rule with no
considered set, `check.VerdictID` spells it from the rule and subject.

A checklist item is no anchor, since its note belongs to one run.

## What a mark records

- The note, plain text.
- The list it belongs to, such as `bring-up`. The empty list is the default, and an acknowledgement
  is in no list.
- A status, open or resolved, which people set.
- Who sees it besides its author, `visible_to`. See [Who sees a mark](#who-sees-a-mark).
- The author, from `service.CallerFrom`. With no sign-in every mark has the same empty author.
- Its create and update times, the design it was made on, and that design's series.
- For an acknowledgement, the reason.
- What the anchor looked like when the mark was made, as a few named fields.

Replies wait for threads, which mission #1611 leaves out.

## Reading a mark on another revision

Each anchor kind records a few fields when the mark is made, and the server compares them with the
revision being viewed.

| Anchor | Fields it records |
|---|---|
| A part | value, footprint, MPN, do-not-populate, and each pin's net |
| A pin | its net, and its part's value |
| A net | each member pin, and each member part's value, footprint and do-not-populate |
| A finding | the fields of its subject and of each context entity, by their kinds above |
| A point or an area | none, since the sheet or the layer either exists or not |

A mark then reads one of three things.

- **Missing** when its key names nothing in the revision. A renamed net reads missing too, since a
  guess at the new name could land on the wrong net. A proposal names the pairing in the reason
  when the semantic diff pairs the old name with a new one by identical pins. Today the reason says
  only that nothing in the revision matches.
- **Changed** when the key resolves and a field differs. The reason names each field, its old value
  and its new one, such as "value C_100n_0402 to C_220n_0402".
- **Unchanged** otherwise.

The fields match the [semantic diff](../semantic-diff/)'s component change and hard net change. A
soft net change, an attribute alone, changes no mark. A capacitor's new value reads as a change on
every net it touches, on purpose, since `bulk-cap` judged the capacitors on the rail.

The status sits apart from the reading. A resolved mark stays resolved on a later revision, whether
its anchor changed or not.

On the made-on revision every mark reads unchanged. A stored series orders its revisions by number. A
folder series has no numbers, so a mark there reads against every other folder that names the series.

## Acknowledgements

An acknowledgement's state comes from the mark's reading and from whether the reader's current check
run raises the finding.

| Finding raised | Comparison | The finding shows as |
|---|---|---|
| yes | unchanged | Acknowledged, apart from the failing findings, with the reason, author and time |
| yes | changed | failing, red, with "acknowledged before, and what it judged changed" and the fields |
| no | unchanged or changed | not listed. The mark says the finding is no longer raised |
| no | missing | not listed. The mark says missing |

Counts of failing findings leave out the acknowledged ones. The verdict itself never changes, so a
consumer of the check-result document sees the same verdicts with or without marks. An
acknowledgement groups the finding apart only for the readers who see it, and everyone else sees it
red. The viewer lists the two "not listed" rows under "No longer raised", for the rules the run
answered.

## Who sees a mark

Say alice acknowledges `single-pin-net` on the debug UART's TX net for herself. She sees it under
Acknowledged. bob sees the finding failing, and no sign that alice acknowledged it.

`visible_to` lists who sees a mark besides its author. Each entry is one of three things.

- `"*"` is everyone who can read the design. The design's own access check still comes first.
- A user's subject, such as `alice`.
- A claim their sign-in carries, such as `oidc:group:hw` or `github:org:acme`. These match as an
  operator's source grants match them.

`CreateMark` keeps an empty list as the author alone, so a mark that names no audience stays
private. A pattern such as `oidc:*` is refused. A server with no sign-in tells nobody apart, so it
keeps every mark as `["*"]` and refuses any other entry. `agni open` is such a server.

List, Get, Update and Delete treat a mark the caller cannot see as absent, NOT_FOUND. Nobody can
change `visible_to` after a mark is made.

The viewer shell names the signed-in reader and their claims in `data-person` and `data-groups`. The
acknowledge form offers everyone, only me, and each of those groups. Naming another person waits on
a list of the server's users.

## The resource

Marks are a top-level collection, `marks/{mark}`, since a mark follows its series and a mount design
has no resource name to nest under. The server assigns each id (C23).

`protos/agni/v1/webapi/marks.proto` holds the service. Its rpcs name a snapshot, and the server reads
the design and series from it.

| rpc | What it does |
|---|---|
| `ListMarks` | the series' marks the caller can see, each with its `reading` and `reading_reason` on the snapshot's design |
| `GetMark` | one mark by name, unread |
| `CreateMark` | records the anchor's fields from the snapshot's design, and stamps the author and times |
| `UpdateMark` | changes `note`, `status` or `acknowledgement.reason` under an update mask |
| `DeleteMark` | removes a mark, which takes an acknowledgement back |
| `BatchCreateMarks` | makes up to 1,000 marks on one snapshot's design, and lists the index of each anchor the design lacks |
| `RenameMarkList` | moves every mark in one list of the series into another list |
| `DeleteMarkList` | deletes every mark in one list of the series |

CreateMark answers NOT_FOUND for an anchor the design does not hold, since such a mark could only
read missing. It answers RESOURCE_EXHAUSTED past 2,000 marks in one list or 10,000 on one series,
so a bad import can't fill the store. A pin anchor is found when the pin is on a net, or when its
part's type declares it (#2720).

An import sends its rows in BatchCreateMarks, so the server reads the design and lists the series
once a batch to count against the caps. When a batch would pass a cap, it makes nothing. When the design
lacks a row's anchor, the batch leaves the row out and puts its index in `not_found`. The import
shows that row with the rows that matched nothing. Any other refusal refuses the whole batch. Points and areas join the anchor as fields 4 and 5 with #1617.

A stored design's series is its own. A mount design's series is the mount plus the `series:` label in
its `design.yaml`, such as `mount://probe#jetson-cut`. A design in no series is its own series.

## A link to a mark

A mark's link is the address of the design the reader has open, plus `mark=marks/<id>`. It keeps
the page's own knobs, such as an attached board or a flattened netlist, and leaves out the sheet and
the renderer. The viewer reads the series' marks on that design as it opens, and finds the mark
among them by name. No other rpc is needed.

- When the anchor resolves, the viewer selects and frames it, and highlights its row.
- When the anchor reads missing, the design opens with nothing selected, and a note on the drawing
  says so. A mark made on another mount design also offers a link to that design, where it resolves.
  A stored design's page has no address of its own, so that offer waits on one.
- When no mark has the name, the note says the mark was deleted.

A link opens the revision it was copied on, rather than the one the mark was made on, so a teammate
sees the reading the reviewer saw.

## Where marks are kept

{{ includeFile "figures/design-marks-store.svg" }}

Marks are one more kind of record under `agni serve --store`. `service.MarkStore` is the port.
`cmd/agni/markstore.go` adapts it over `internal/records.Store`, made with
`storeRecords(store, "marks")`, as `osReviewStore` is. `make test-stores` covers every backend.

- Each mark is one protojson record, so two people marking at once write two keys.
- An update reads the record with its version and writes it back with `Replace`. A race answers
  ABORTED rather than losing an edit.
- Design mounts stay read-only. A mark never writes into a project folder, an archive or an upload.
- The serve role keeps the mark writes, since a mark changes no design.

## Lists and CSV

A test engineer sends forty test points to probe as a spreadsheet, and wants it back with each one
ticked. The viewer reads and writes that file, and the server keeps only the marks (#2174).

- A row is `mark,note,status`. The mark is a part's reference, a pin as REF.PIN or by its
  functional name, or a net's name. The browser matches it against the names Properties loaded,
  without regard to case, in that order, and sends the design's own spelling to BatchCreateMarks.
  Those names hold only pins on a net. So a known part's other pin goes to the server as typed, and
  the server says whether the part's type declares it.
- An imported file becomes a list named after it. When the list already marks a row's anchor, the
  row adds nothing, so a second import of the same file adds nothing.
- An export writes the list on show in the same columns, with each mark's status, so a resolved
  mark imports resolved.
- The acknowledgements export as one more list. Their first column is the verdict id, and the note
  is the reason. An import matches the verdict ids of the last check run.
- A list exists while a mark is in it. The page also offers a list it made and has not filled yet.
  RenameMarkList and DeleteMarkList act on a whole list. An acknowledgement is in no list, so
  neither moves or deletes one, even from the default list.

Nothing yet moves every mark of a series to another server in one file. A list's CSV has the
anchor, the note and the status, and leaves the author and times behind.

## What agni keeps already

| Kept thing | Where | Why marks stay out of it |
|---|---|---|
| Review runs | `service.ReviewStore`, `agni reports` | A run is evidence and never changes. #1618 proposes that a kept run list the acknowledgements in effect. |
| Checklist notes | `ItemOutcome.note` | They explain one item in one run, and stay with the run. |
| Saved query sets | a project's `queries:` tier | They travel with the project through git, and a mark holds no query. |
| Datasheet annotations | `dsservice.AnnotationStore` | They are keyed by the PDF, and a datasheet belongs to a part, not a design. |

## Constraints this touches

C1 and C13 hold, since the service reads marks through a port. C23 holds, since a mark has AIP names,
standard methods and an update mask. C30 holds, since a mark never changes a rule or a verdict.

## Open questions

None. The decisions here were taken on agni issue 1613, in review of the mission's plan, on
2026-12-13.
