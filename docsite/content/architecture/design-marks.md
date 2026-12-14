---
title: "Marks and acknowledgements"
description: "A note anchored in a design, kept beside it on the server, and read again on each revision."
---

Nothing on this page is built yet. Mission #1611's tickets build it, and agni issue 1613 decided
it. `make -C exercises markup` walks the mission, and each of its steps waits on
the ticket that builds it.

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

```proto
service MarkService {
  // ListMarks returns the marks on a design's series that the caller can see, each read against
  // that design. design is required, a design's name or a mount:// URI.
  rpc ListMarks(ListMarksRequest) returns (ListMarksResponse);
  rpc GetMark(GetMarkRequest) returns (Mark);
  // CreateMark records the anchor's fields, read from the request's design.
  rpc CreateMark(CreateMarkRequest) returns (Mark);
  // UpdateMark changes the note, the status or the reason, under an update mask. Two updates that
  // race leave one, and the other is ABORTED.
  rpc UpdateMark(UpdateMarkRequest) returns (Mark);
  rpc DeleteMark(DeleteMarkRequest) returns (google.protobuf.Empty);
  // ExportMarks writes a series' marks as one MarksFile, and ImportMarks adds them to a series on
  // this server, with new ids.
  rpc ExportMarks(ExportMarksRequest) returns (MarksFile);
  rpc ImportMarks(ImportMarksRequest) returns (ImportMarksResponse);
}

message Mark {
  string name = 1;                // marks/{mark}
  string design = 2;              // the design it was made on
  string series = 3;              // the series it carries across
  Anchor anchor = 4;
  string note = 5;
  Status status = 6;              // OPEN, RESOLVED
  Scope scope = 7;                // TEAM, PERSONAL
  Acknowledgement acknowledgement = 8;  // set on a finding's mark that acknowledges it
  string author = 9;
  google.protobuf.Timestamp create_time = 10;
  google.protobuf.Timestamp update_time = 11;
  map<string, string> recorded = 12;    // the anchor's fields when the mark was made
  Reading reading = 13;           // output only: UNCHANGED, CHANGED or MISSING on the design asked about
  string reading_reason = 14;     // output only: the fields that differ, or the diff's pairing
}

message Anchor {
  oneof kind {
    string component = 1;
    PinRef pin = 2;
    string net = 3;
    SheetSpot sheet = 4;
    BoardSpot board = 5;
    FindingRef finding = 6;
  }
}

message FindingRef {
  string verdict_id = 1;
  string rule = 2;
  agni.v1.checks.Subject subject = 3;
}

message Acknowledgement {
  string reason = 1;
}
```

A mount design's series is the mount and the `series:` label its `design.yaml` gives. `series` then
holds `mount://probe#jetson-cut`.

## Where marks are kept

Marks are one more kind of record under `agni serve --store`, beside review runs, snapshots and
design records. `service.MarkStore` is the port. `cmd/agni` adapts it over `internal/records.Store`,
made with `storeRecords(store, "marks")`, as `osReviewStore` is. So marks run on every backend the
store runs on, a folder, sqlite, Postgres and Datastore, and `make test-stores` covers them. A
server with no `--store` keeps no marks. Its MarkService answers FAILED_PRECONDITION and names
`--store`, as ReviewService does.

- Each mark is one protojson record. On a folder store it is a JSON file under the store's `marks`
  folder, keyed by series and then by id. A series' key is its id, or a hash of a mount series'
  mount and label, so a label never steers a key.
- One record per mark means two people marking at once write two keys. An update reads the record
  with its version and writes it back with `Replace`, so a race answers ABORTED rather than losing
  an edit.
- Design mounts stay read-only. A mark never writes into a project folder, an archive or an upload.
- An export is a `MarksFile`, the series' marks as protojson, so marks travel between machines as a
  file.

The browser engine, a viewer with no server, keeps marks through the same port over IndexedDB.
#1594 decides whether that comes with the first marks or after them.

## What agni keeps already

- **Review runs** (`service.ReviewStore`, `agni reports`) keep a check run's results. A run is
  evidence, so it never changes after it is kept. Marks stay out of it. A kept run lists the
  acknowledgements in effect when it ran, and a report renders the marks beside it (#1618).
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
