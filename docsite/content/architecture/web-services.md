---
title: "Web service contract"
description: "Which Connect service behind agni serve owns which RPC, and the contract details a caller has to know."
---

This page is the reference for the wire contract of `agni serve`.
[Web app and presenter](../web-app/) covers how those calls reach the engine, and how a design
reaches the browser in the first place.

## The services

Every service is Connect, proto-first, in JSON or binary, with a generated TypeScript client. The
server speaks HTTP/1.1 and HTTP/2, cleartext HTTP/2 included. So every rpc also answers gRPC and
gRPC-Web on the same port (agni issue 1626). A client built with tonic, grpc-java or gRPC's C++
library calls it as a gRPC server, and a failed rpc's details arrive as gRPC status details. The
services split by resource lifetime.

{{ includeFile "figures/web-services-map.svg" }}

### Snapshots

Every question about a design names a snapshot of it, `snapshots/{id}`, rather than its files (agni
issue 1061). `SnapshotService.Ingest` takes the design's URI, any board or drawing override,
`as_named` and the overlay config. It resolves the design's tiers and composes its config once. It
reads no design file. A KiCad design draws from its schematic's geometry, and its netlist is parsed
only at the first check or query. So a design that cannot be read fails at its first question. No
later question resolves a companion, a project or a convention again (C22, C32).

Each ingest is a new snapshot with a random id. Two snapshots of one design share the cache beneath
them. A snapshot records every file its questions read, and a question after one of those files
changes is refused rather than answered from files it never read.

{{ includeFile "figures/web-services-snapshot-recovery.svg" }}

- The host keeps each definition in a `SnapshotStore`, apart from the snapshot (agni issue 1639).
  `agni serve --store <url>` keeps the definitions on disk, so a restarted server recovers too.
  Without it they live in memory.
- A snapshot of uploaded files recovers after a restart only when the server has `--uploads`, which
  keeps the files by hash (agni issue 1739). Otherwise it answers NOT_FOUND.
- A repeat `Ingest` still reads what its `read_board` asks. So a client can send `Ingest` again
  without first asking whether the host holds the snapshot.
- `UpdateSnapshot` reads the snapshot again, whole or by `update_mask`.
- `ServerService.GetServerInfo` names `snapshot_recovery` and `snapshot_store` among the host's
  features ([wire compatibility](../../build/compatibility/)). The viewer keeps its own recovery for
  a host that lacks them.

### Sending a design as files

A client can send a design's files instead of naming files the host serves (agni issue 1061, step
4b). `agni <command> --remote` sends designs this way. The definition carries a manifest that lists
each file's path within the design's mount, its SHA-256 and its size. The contents travel
separately.

{{ includeFile "figures/web-services-upload.svg" }}

- The paths and mount name are the client's own, so every locator in an answer reads as it would on
  the client (C28).
- Each manifest gets a host of its own. A cache keyed on the URI would otherwise serve one upload's
  reads, or the reads of the host's own mount of the same name, for another.
- A snapshot keeps its own files however many uploads come after it.
- The browser engine takes no manifests. Dropped files already reach it through its `local` mount.

### The rpcs

Rows for stored designs, series and packs are short here.
[Series and revisions](../series-and-revisions/), [Viewer and APIs for properties](../viewer-and-apis-for-properties/)
and [Server designs](../../guide/server-designs/) carry their detail.

| Service | RPC | What it does |
|---|---|---|
| Workspace | ListMounts | the mount names. `opens` drops each mount holding nothing the client can open and counts the drops. `can_create_mounts` is true with `--store` and `--uploads`. `source_hidden` hides a private mount's root, source, ref and commit from a caller who can't read its repo (agni issue 1772) |
| Workspace | GetMount | one mount by name; NOT_FOUND for a name the server does not serve |
| Connection | CreateConnection, GetConnection, ListConnections, DeleteConnection | `connections/{connection}`, a GitHub App installation or a token a private source is read through, naming where its secret is and never the secret. DeleteConnection is FAILED_PRECONDITION while a mount uses it (agni issue 1724) |
| Connection | RotateConnection | replaces a server connection's sealed secret while mounts keep reading through it. FAILED_PRECONDITION for a connection that names its secret by reference (agni issue 1802) |
| Workspace | CreateMount | a runtime mount over `github://<owner>/<repo>` at a ref's commit, or an `s3://`, `gs://` or `msgraph://` folder pinned per file (agni issues 1729, 1730), kept in `--uploads` and `--store`. FAILED_PRECONDITION without both flags, ALREADY_EXISTS for a name in use, INVALID_ARGUMENT for `file://`, a ref on a bucket or drive, or a Graph source with no connection |
| Workspace | CreateMountWebhook | a github mount's push webhook, signed with `--github-webhook-secret` and updated rather than doubled (agni issue 1726), or a SharePoint mount's Graph subscription with `--msgraph-client-state`, renewed by the server (agni issue 1729) |
| Workspace | DeleteMount | forgets a CreateMount mount; FAILED_PRECONDITION for a flag mount or one an artifact links to |
| Workspace | ListDir | one directory level, each file with its reader `format` and opening `kind`. Given `opens`, a bounded walk drops each folder with nothing openable beneath it |
| Workspace | ListDesignFiles | every file a design's analysis reads, with size and hash. Refused over 256 MB |
| Workspace | ProposeDesigns | the designs in a folder, each with the `design.yaml` that would declare it, and each unread file with the reason. An archive reads as a folder |
| Workspace | DeclareCompanion | the `design.yaml` that declares a file as one of a design's companions, such as a board a page attached. Writes nothing (agni issue 1367) |
| Workspace | WriteMountFiles, ListMountWrites | publishes files into a mount's source for a caller holding a write grant, records who wrote what, and lists those writes newest first (agni issue 1910) |
| Workspace | StatMountFiles | the current version of each file under a mount folder, to pass back as `if_match` on a publish (agni issue 2006) |
| Snapshot | Ingest | names a design `snapshots/{id}`, by `uri` or `designs/{d}` (agni issue 1695). `read_board` builds the model with its board, except where the server serves the board from parts (agni issue 2297) |
| Snapshot | UploadBlobs | a manifest's file contents, keyed by SHA-256 |
| Snapshot | GetSnapshot, ListSnapshots, UpdateSnapshot, DeleteSnapshot | the standard methods; an update reads the design again, whole or by `update_mask` |
| Snapshot | PrepareSnapshot | builds a snapshot's parts in the background and answers the `prepare-snapshot` operation. A serve replica passes it on to the ingest role (agni issue 2628) |
| DesignView | GetSummary | the sheet list, effective layout, available layouts and native availability |
| DesignView | GetSheet | one sheet as PACKED (WebGL), SVG (verification) or NATIVE (the format's own tool) |
| DesignView | HighlightSheet | highlight layers on one sheet, as primitive-index groups or a same-frame SVG overlay |
| DesignView | GetLayoutReport | how an auto-layout drew each component |
| DesignView | GetBoardGeometry, GetBoardMeshes | the board's `BoardGeometry` (agni issue 1634, [Drawing a board](../../build/board-geometry/)) and its parts' 3D meshes fitted to a triangle budget (agni issue 1652), each paged |
| DesignView | GetBoardCatalog | a board's layer rows and its `geometry_key` and `keys_key`, asked on every open (agni issues 2044, 2048) |
| DesignView | GetBoardLayers, GetBoardKeys, GetBoardFeatures | a set of layers' geometry, their keys joined with the schematic, and their copper features and courtyards, each by its key and cached as immutable. A stale key is FAILED_PRECONDITION, so the client asks GetBoardCatalog again (agni issues 2027, 2048, 2051) |
| DesignView | GetParts | the stored parts that hold the board's and the sheets' answers, each fetched at `/parts/{hash}` by SHA-256 (agni issue 2265) |
| DesignView | LocateSubjects | the sheets drawing each part, pin, net or bus, with a reason for one drawn nowhere (agni issue 1325), and the board's side and layer rows when the board is read (agni issue 1635) |
| DesignView | TraceDesign, ReachablePins | `agni trace` and `agni trace --reachable` (agni issue 1541) |
| DesignView | WalkDesign, ListWalkKinds | a walk out from a start, hop by hop, with the parts it crossed and the ones it stopped at, and the walk kinds it takes. `agni walk` prints the same answer (agni issue 1339) |
| DesignView | MeasureNetLengths | each net's routed length, via count, skew and delay estimate. `agni lengths` prints the same answer (agni issue 2028) |
| Lexicon | GetEffectiveLexicon, ExplainNet, CompareLexicons, RenderConvention | a snapshot's effective naming lexicon as `agni lexicon` prints it, one net's roles, a candidate convention's `role_changes` and `finding_changes`, and a convention as YAML. ExplainNet is deprecated for ExplainEntity, RenderConvention for RenderPack |
| Property | ExplainEntity, ListClaims | every claim on one entity with its layer and whether it counts, or every claim as a paged row filtered by AIP-160 |
| Property | CompareAssignments | assignment edits tried over snapshots, returning `claim_changes`, `role_changes` and `finding_changes` |
| Property | ListLensKeys, ListKeyValues | the colour-by lens keys and every net's value of one (agni issue 2425). A voltage or current key is INVALID_ARGUMENT |
| Property | GetAssignment, ListAssignments | the assignments in effect, each with its layer and stored lexicon (agni issues 2421, 2677) |
| Check | ListRules | the catalog with tags. A rule is available exactly when a whole CheckDesign runs it. Reads the netlist, never the board |
| Check | CheckDesign | findings for a rule subset, each subject joined to packed primitive keys |
| Check | GetExpectations | the expectation sidecar, reconciled against findings client-side |
| Check | GetCheckReport | the shape of `agni check --format report` |
| Check | GetInterfaceCoverage | each detected profile's required signals with matched net and state. A project's profiles replace the built-ins they supersede |
| Check | GetComponentParams | each component whose MPN resolves to a seeded PartSpec; empty with no corpus |
| Check | GetNamingConvention | a stored convention config as an OverlayConfig value |
| Check | RenderCheckReport | a check run the caller holds, written as the file `agni check` writes. It runs no rules (agni issue 127) |
| Diff | DiffDesigns | the semantic diff of two snapshots, as `agni diff --format json` |
| Query | RunQuery, RunQueries | one datalog query, or a named set over one read, as `agni query` |
| Query | ListRelations | the relation catalog, or one `path` in the namespace one level deep |
| Query | ListQuerySets, ParseQuerySet | the project's `queries/` sets, inherited first, and a set file's text parsed |
| Review | GetReviewManifest | a checklist file as a validated manifest value |
| Review | ListChecklists | a design's checklists in its project's order, the first being the default (agni issue 859) |
| Review | CreateReview, GetReview, ListReviews, DeleteReview | stored checklist runs on a snapshot, newest first, paged |
| Review | RenderReviewReport | the caller's review as `agni review --format html` writes it; runs and reads nothing |
| Project | GetProject, ListProjects | declared and stored projects, each listing its designs |
| Project | CreateProject, UpdateProject, DeleteProject | a stored project's title and default rule sets (agni issue 2441); mounted ones are read-only (agni issues 1694, 1704). DeleteProject refuses one a series names (agni issue 2429) |
| Project | CreateSeries, GetSeries, ListSeries, UpdateSeries, DeleteSeries | `series/{series}`, a board's revisions in order. DeleteSeries refuses one holding designs (agni issue 2429). A forced delete archives instead (agni issue 2431) |
| Project | ResolveDesign | which declared design a file belongs to; none is a normal answer |
| Design | GetDesign, ListDesigns | `designs/{design}` or `series/{series}@{n}`, its revision and predecessor (agni issues 2430, 2431) |
| Design | CreateDesign, UpdateDesign, DeleteDesign | a stored design, appended to a series with its predecessor's artifacts copied by hash (agni issues 1694, 2429, 2430). DeleteDesign refuses one another names unless `force` (agni issue 2431) |
| Design | AddDesigns, ImportDesignFiles | designs from boards picked in a mount (agni issue 1736), or a folder's files grouped into artifacts in one write (agni issue 1719) |
| Design | GetArtifact, ListArtifacts, UpdateArtifact, BatchUpdateArtifacts, DeleteArtifact | a stored design's artifacts, each sent as a manifest and replaced whole (agni issue 1696) |
| Design | LinkArtifact, UnlinkArtifact, SyncDesign | an artifact followed at a mount path and ref. A put over a linked one is FAILED_PRECONDITION (agni issue 1723). `/hooks/github` or `--poll` runs the sync (agni issue 1726) |
| Design | CreateReport, GetReport, ListReports, DeleteReport | a stored full check, recording the hashes it read and saying on each read whether one changed (agni issues 1704, 2433, 2451). A listing needs the FULL view for runs (agni issue 1753) |
| Design | FreezeDesign, GetShipDelta | a shipped revision with its ship report and pinned versions, and the findings changed since (agni issue 2434) |
| Design | GetPartsManifest, ListParts, GetPart | which version of a design's files its parts were made from, the parts, and one part by name. FAILED_PRECONDITION where the server keeps no parts (agni issue 2265) |
| Design | ListDesignRevisions | a design's revisions newest first, or with `source` set the linked repo's tags or a branch's commits (agni issue 1725) |
| Design | ImportDesign | a design from a GitHub repo folder at a ref, pinned at its commit. FAILED_PRECONDITION with a ConnectGitHub detail when no connection reads the repo |
| Design | ListDatasheetWork | the datasheet facts checks asked for and the corpus lacked, across the designs the caller may read, ordered by how many checks each blocks |
| Lexicon | Get, List, BatchGet, Create, Update, Delete; and per assignment and key Get, List, BatchGet, Create, Update, Delete, BatchUpdate | `lexicons/{lexicon}`, a stored naming lexicon, with `.../assignments/{a}` and `.../keys/{k}`; each write goes into the lexicon's draft, which PackDraft tries and commits (agni issues 2638, 2677) |
| Lexicon | ResetDefaultLexicon | the server's built-in vocabulary written into a draft of `lexicons/default`, or `lexicons/default` made from it when the server holds none (agni issue 2679) |
| BomMapping | Get, List, BatchGet, Create, Update, Delete | `bomMappings/{mapping}`, how a BOM's columns read; Update goes into the mapping's draft (agni issue 2677) |
| PartList | CreatePartList, GetPartList, ListPartLists, BatchGetPartLists, DeletePartList; and per part Get, List, BatchGet, Create, Update, Delete, BatchUpdate | `partLists/{list}`, the parts a team approves, at `partLists/{list}/parts/{p}`; each part write goes into the list's draft (agni issues 2645, 2677) |
| SymbolPack | Get, List, BatchGet, Create, Update, Delete, ImportSymbolPackFiles; and per symbol Get, BatchGet, List, Create, Update, Delete, BatchUpdate | `symbolPacks/{pack}`, which answers the key a schematic writes for a symbol from its own files or a mount folder, at `symbolPacks/{pack}/symbols/{key}`; each write goes into the pack's draft (agni issue 2644, architecture/read-config.md) |
| Module | Get, List, BatchGet, Create, Update, Delete | `modules/{module}`, one Datalog module of derived relations, refused where written when it does not parse; Update goes into the module's draft (agni issue 2644) |
| RuleSet | CreateRuleSet, GetRuleSet, ListRuleSets, UpdateRuleSet, DeleteRuleSet, ImportRuleSetFiles, LinkRuleSet, UnlinkRuleSet, SyncRuleSet | `rulesets/{rule_set}`, what to check a design for, with its files and a hash (agni issue 2451) |
| RuleSet | RenderRuleSet | the rule set as a project.yaml (agni issue 2421) |
| RuleSetEdgeClass, RuleSetGroupKind, RuleSetAssert | Get, List, BatchGet, Create, Update, Delete, BatchUpdate | a rule set's parts, `rulesets/{rule_set}/edge-classes/{e}`, `.../group-kinds/{g}` and `.../asserts/{a}`, unevaluated yet; each write goes into a named draft, which PackDraft tries and commits (agni issues 2491, 2647) |
| PackDraft | CreatePackDraft, GetPackDraft, ListPackDrafts, UpdatePackDraft, DeletePackDraft, TryPackDraft, CommitPackDraft | a pack's uncommitted change, tried over stored designs and committed as one version (agni issue 2422) |
| PackDraft | RenderPack | a lexicon, a BOM mapping, a part list or a rule set as the project.yaml that holds it, as a named draft leaves it. `agni config push` reads the file back (agni issue 2692) |
| Mark | CreateMark, GetMark, ListMarks, UpdateMark, DeleteMark, BatchCreateMarks, RenameMarkList, DeleteMarkList | notes anchored to one place in a design and read again on each revision of its series. FAILED_PRECONDITION with no `--store` (agni issue 1613, [design marks](../design-marks/)) |
| Operation | GetOperation, ListOperations, WaitOperation | the background work a write starts, such as preparing a design, kept in `--store` so any replica answers. WaitOperation returns once it is done or failed, or at its timeout (agni issue 2318) |
| Table | Tabulate, Encode | an answer the caller holds, as tables, and tables written as the csv the CLI writes. Reads no design (agni issue 956) |
| ViewerRoom | JoinViewerRoom | the room name for a design and a relay token scoped to it. Served only with `--viewer-rooms` |
| Server | GetServerInfo | the release, the proto package and the optional features this host has on (agni issue 1629) |

`agnids` serves `DatasheetService`, the datasheet producer's API (`agni.v1.dsapi`), rather than
`agni serve` (C34, agni issue 744). It covers the doc-IR and the `--pdf2doc` producer
(`GetDocument`, `ExtractDocIR`), drafts keyed by MPN (`GetDraft`, `ListDrafts`, `SaveDraft`,
`PublishDraft`) and per-author annotations (`GetAnnotations`, `SaveAnnotations`). Every write needs
`agnids serve --corpus`, since annotation mounts are only read. `agnids` also serves the engine's
`WorkspaceService` over its mounts, and the workbench lists its folder tree through it (agni issue
1734).

### Contract details

- **Effective values echo back.** GetSummary returns the layout and sheet ids actually used, and the
  client adopts them. It navigates by those ids, never by index. Sheet ids are non-numeric on
  purpose, because a numeric selector means a positional index.
- **A highlight must mirror its sheet.** The sheet, layout and symbols in a HighlightSheet call must
  match the GetSheet it overlays.
- **The board is a sheet.** A board renders as a synthetic "board" sheet, so navigation, deep links
  and both highlight paths need no board-specific client code.
- **A board with no drawn schematic lists the board alone** (agni issue 1466). An ODB++ job, an
  Altium or Allegro board, an IPC-2581 file or a lone `.kicad_pcb` lists only the Board sheet.
  `Snap.BoardOnly` decides it, and every finding, cell, trace and walk then names the board. A
  netlist with no board keeps its auto-layout.
- **Diff is all-or-nothing.** If either side fails to load, the call fails.
- **Query runs the CLI's evaluator.** It is the dependency-free Go of the `jaala` module, so the
  browser engine runs it unchanged. The datasheet parameter relation returns rows only when the
  run has a corpus, from `--datasheets` or the project's `datasheets:`.
- **A design is named, a checklist is sent.** CreateReview names the design by snapshot and carries
  the checklist as a value. A design is megabytes and read across many calls. A checklist is small,
  and the caller holds it. `ListChecklists` returns a project's checklists as values.
  GetReviewManifest reads a loose checklist file for a client with no filesystem. The CLI reads the
  file itself (`cmd/agni/reviewchecklist.go`).

A caller handles these errors.

| Code | Detail | When |
|---|---|---|
| FAILED_PRECONDITION | `SnapshotUnavailable` | a file the snapshot read has changed |
| NOT_FOUND | `SnapshotUnavailable` | the host no longer holds the snapshot |
| FAILED_PRECONDITION | `BlobsMissing` | the host lacks a manifest's file, or the browser engine withheld the board |
| INVALID_ARGUMENT | `TextPosition` | a query does not parse |
| RESOURCE_EXHAUSTED | none | a read cannot fit the cache's byte budget |
| FAILED_PRECONDITION | none | a stored review method on a server without `--store` |

- **A row can say how it was derived** (agni issue 794). `witnesses` on a query request records, per
  row, the fact or rule that proved each literal, as a `QueryWitness` tree in `QueryRow.witnesses`.
  It points into the answer's `entities` and `sources` rather than copying them. It is off by default
  because it costs evaluation memory.
- **A query that does not parse says where.** RunQuery fails with `invalid_argument` and a
  `TextPosition` detail, a byte `offset` plus a 1-based `line` and character `column`. RunQueries
  answers the rest of the set and marks the bad query with `error` and `error_at`. The CLI's
  `--format json` writes the same Connect error JSON (C31).
- **Stored things are resources, and questions are verbs** (C23). A review run, a project, a
  series, a design and a pack outlive the call that made them, so each has a name and the standard
  methods. A question's arguments are its whole identity.
- **Stored runs need a volume.** `--store <url>` names a writable store apart from the design
  mounts. Without it the stored review methods fail with a failed precondition rather than dropping
  the result. `validate_only` scores a run without storing it.
- **The viewer can ask under its own vocabulary.** A convention picked from the mount goes on every
  rule-running request as an `OverlayConfig`. It replaces the design's convention rather than adding
  to it. Replacement can stop a rule, so the top bar names the vocabulary in use.
- **A stored run embeds the checklist it scored.** A checklist is an editable file. A run that kept
  only its name would re-render against today's questions.

## Deprecating an rpc

LexiconService is the first deprecated service (agni issue 2420), and it sets the policy.

- A `Deprecated:` paragraph in the proto comment names the successor and the removal trigger.
- A deprecated rpc keeps answering, often through its successor, until the trigger fires.
- Clients in other languages call it from outside the repo, so removal waits for the trigger.
- A removal follows the [wire compatibility](../../build/compatibility/) rules.

## Kept reads

`service.DesignCache` keeps what a request read (agni issues 895, 1061). The server and the browser
engine run the same cache, and the wire contract is still stateless.

{{ includeFile "figures/web-services-kept-reads.svg" }}

- `CachingLoader` hands every caller a copy of a proto layer, since `check.NewModel` stamps
  datasheet classes into the design it gets.
- The parse reads no configuration. So another project's conventions derive from the kept parse,
  about 22 ms on Jetson against 200 ms for the parse.
- The overlay identity leaves out output-only fields such as `update_time` and `routing_key`
  (`designInput` in `service/overlay.go`, agni issue 2293).
- The model and fact base are shared. Rules only read a model, and its memo is safe for concurrent
  use.
- The timing stages are `build.parse`, `restore.parse`, `derive.design` and `build.design`.

`CheckDesign` keeps each rule's findings on the model's entry (agni issue 390), and a later check
evaluates only rules the model has not run. The entry's key already covers the tiers, the overlay
and every touched file, so results need no key. An inconclusive rule under a work budget is not
kept. `check.RunAll` sorts stably, so kept and new results join as one run would. On Jetson a second
full check spends 17 ms in the engine rather than 103 ms.

A host reads through `service.LoaderIn`, whose `formats.Touched` recorder stamps every name a read
opens, walks or fails to find. So a sub-sheet or a symbol library invalidates an entry without
anyone listing it.

1. Read options carry an identity only when `Overlay.ReadOptions` could compute one
   (`WithIdentity`). A read without one keeps only its parse.
2. A read that recorded nothing went around the Loader and is never kept. A new host must read
   through `LoaderIn`, or nothing it reads is cached.

A warm open checks each kept entry it reuses, and each check stats every name the entry recorded.
Three rules hold down the number of stats (agni issue 2724).

- A member of an archive has no stamp of its own, so the recorder stamps the archive file for it.
  It finds the file beneath the mount's expanding layer through `archivefs.Beneath`. A check of a
  packed ODB++ board then makes one stat. Its 127 members took about 20 ms of stats through a served
  mount.
- One request stamps each name once. The API's interceptors and `SnapshotService.Ingest` put a
  memo on the request's context (`formats.WithStampMemo`), and a check reads it through
  `Touched.UnchangedIn`.
- `ListDesignFiles` keeps each file's hash under its stamp, and an archive member stamps with its
  own size and its archive's modification time. A warm listing then reads no member's bytes.

`TestAWarmOpenOfAStoredDesignReadsNoFileBytes` holds a warm open to reading none of the design's
bytes. It inverts every stored file at the size and time it had, and the second open must answer as
the first did.

### Memory budget

The cache bounds its entries by count, and by bytes when the host sets a budget (agni issue 1972,
`DesignCache.WithBudget`). Go cannot cheaply measure a value, so each entry carries an estimate,
with factors measured on Glasgow revC3 and Jetson.

| Entry | Estimate |
|---|---|
| a proto layer | `protoHeapFactor` times its `proto.Size` |
| a model | `modelHeapFactor` times its design's and board's `proto.Size` |
| a fact base built later | adds `factbaseHeapFactor` times the same sizes (agni issue 1988) |

- `DesignCache.Admit` reserves a read's room before it runs. The host sizes inputs through
  `InputSizer`, since the package opens no files.
- A read that cannot fit fails with `ErrResourceExhausted`, answered as `resource_exhausted`.
- The browser engine collects garbage after each layer (`DesignCache.AfterLoad`, agni issue 1000),
  shown as `collect.<layer>` under `Agni-Timing`. Wasm memory never shrinks, and without it a Jetson
  check peaked at 1343 MB rather than 805. A server sets no hook.

### Past the process

`--answers-store` keeps a server's entries past the process (agni issue 2045), opened by
`storeurl.OpenAnswers` as a folder or a bucket.

- `formats.Touched.Fingerprint` refuses a host path, since another process may resolve it to
  another file. So the server calls `DesignCache.PersistHost`, which records each host name by path
  and content (`Touched.FingerprintHost`, `formats.CheckHostFingerprint`).
- A replica restores entries only when it mounts the same folders at the same paths.
- The version is `serve` and `wasmengine.StoreVersion`, so a new release never restores an older
  one's entries.

`service.Preparer` prepares each design written to the store in the background. It hears writes
through `DesignCatalog.OnChange`, ingests with `read_board`, and calls `GetBoardCatalog`. It runs one
design at a time, and a design written during its preparation is prepared once more. A test reads
`DesignCache.Tally` to tell a restored layer from a built one.

## The same contract in the browser

`agni serve` is one host for these services and the browser is another. `cmd/agni-wasm` builds the
engine as WebAssembly, and Web Workers answer the same Connect paths with the same messages. The
page's clients reach a worker through a Connect transport's `fetch` function, so no panel knows which
host answered (agni issue 178). The host is goapplib's `wasmhost` with `ServeRebuild`, reached
through `@panyam/tsappkit/wasmhost` (agni issue 863).

### Choosing the engine

A design keeps one URL whichever engine reads it (agni issue 853). `agni serve --engine wasm` sets
the default, and `?engine=` overrides it.

```
make wasm serve EXTRA_MOUNTS="--mount tut=examples/tutorial-project"
open http://localhost:8080/mounts/tut/boards/gateway/view?engine=wasm
```

{{ includeFile "figures/web-services-engine-choice.svg" }}

- `--wasm-max-bytes` defaults to 128 MB, and `?wasm-max-bytes=` overrides it. `over_cap` marks a
  design past `--design-files-max-bytes`, archive members counted unpacked (agni issue 1998).
- `make wasm-bench` set the default (agni issue 852). A 97 MB KiCad board of 1834 components read in
  2.4 s, ran the catalog in 8.8 s and peaked at 451 MB in Chromium, four to five times native.
- KiCad calibrated the byte count, and its board file is most of a design. An EDIF netlist of the
  same size may cost more.

### Bringing the files over

On `wasm` the page fetches the files `ListDesignFiles` names from the read-only `/raw/<mount>/<path>`
route, the first time a request names the design. The worker mounts them under the same name. After
that only listings and file reads reach the server.

- A transfer silent for 30 s is retried, three attempts in all, and the top bar names the file
  (`web/src/wasm/fetchfile.ts`, agni issue 1002). `?timing` logs each as `agni fetch <file>`.
- `agni.wasm` is about 55 MB. `make wasm` and `make ui` write brotli and gzip copies
  (`tools/precompress`), and a remote browser fetches about 9.5 MB (agni issue 2040). A request
  through a proxy counts as remote. A local browser gets the raw file, since decoding brotli costs
  Chrome about 100 ms on every load.
- Static files carry a strong ETag and `Cache-Control: no-cache`, so a reload gets a 304.
- A page compiles `agni.wasm` once with `compileWasm` and hands the module to every worker (agni
  issue 2078).

### A project's datasheets

Imagine the tutorial checked with `?engine=wasm`. Its project names `datasheets: file://./params`.
On a server, agni starts agnids over that folder and reads it as a client. No agnids runs in a
browser, so the worker asks the host that served the page instead (agni issue 2542).

- The worker GETs `specs/<mount>/<folder>.json` under the app's base. The base is the worker
  script's address up to its `static/` folder (`wasmengine.AppBase`).
- `agni serve` answers that route with the folder service's `ListPartSpecs` answer
  (`cmd/agni/specsroute.go`). `agni site` writes the same answer to the same path.
- The worker reads the answer through `param.Snapshot`, as a client of the service. The engine
  reads no folder, so the rule from agni issue 2523 holds in the browser too.
- A folder with no snapshot is left out and named in `run.datasheets_left_out`. A dropped zip's
  folder is one, since no host serves it.
- A page is never handed the team's token, so the worker reads a service URL through the host too
  (agni issue 2684). For a design it GETs `specs-relay?design={its folder's mount URI}&url={service}`
  (agni issue 2696), and for a project's own config `specs-relay?project=projects/{p}&url={service}`.
  `agni serve` answers with the service's `ListPartSpecs` answer (`cmd/agni/specsrelay.go`).
- The server holds the token, so it dials only a URL the named config lists under `datasheets:`. A
  project's config counts its `extends` chain. A design's is what a run on it reads, its project's
  with its own on top (`service.DesignConfig`), so a URL the design names itself is relayed, in a
  project or in none. The caller must also be able to read the folder. Any other request gets a 400,
  403 or 404 and causes no dial.
- `agni site` writes nothing at `specs-relay`, so a static page reads a 404 and leaves the URL out.

### Dropped files and static hosts

Files dropped on the Load page (`/mounts/local/load/`) go into the browser mount `local` and
IndexedDB, and nowhere else (agni issues 854, 1072). An archive reads as its folder. The worker's
`ProposeDesigns` offers each design as an editable `design.yaml`, written under `.agni-overlay/`
(`fshost.OverlayDir`), since a zip's path is a file and can hold no file beneath it. Every request
naming `local` goes to the worker, and the server engine refuses one rather than upload it.

`agni site` writes the same pages for a host with no agni server (agni issue 856). The shell carries
`data-host` and `data-base`, and workspace calls go to the worker. The worker knows no mounts, so
`agni site` writes `mounts.json`, `dirs/<mount>.json` and `files/<mount>.json` from its own
`WorkspaceService` (`web/src/staticworkspace.ts`, agni issue 978). The public demo is this build,
deployed with the docs by `make docs-site`, which runs `web/browser/site.spec.ts` over every seed in
`DEMO_SEEDS`.

### Lanes

{{ includeFile "figures/web-services-browser-lanes.svg" }}

A request running the rule catalog holds its worker until it finishes, so the page starts lanes with
`startLane` (agni issue 911).

| Lane | Answers | Worker |
|---|---|---|
| `serve` | every request not in `JOB_RPCS` | starts first, replaced past its 512 MB limit |
| `jobs` | `CheckDesign`, `GetCheckReport`, `GetInterfaceCoverage`, `CreateReview`, `DiffDesigns` and `CompareLexicons`, the set `JOB_RPCS` in `web/src/wasm/client.ts` | starts after the first sheet draws or on the first jobs request (`deferredLane`, agni issue 2040) |
| `prepare` | an `Ingest` with `read_board` | one per request, ended once it answers |

- Each lane holds its own copy of the design. On the Jetson AGX Thor baseboard a query during the
  first check answered in about 140 ms on two lanes against 2.6 to 5.9 s on one, for 850 MB against
  455 MB.
- **Files are pushed in before a request, never read during one** (`globalThis.agni.add`). An
  `fs.FS` read is synchronous and browser bytes arrive asynchronously, so a mid-request read would
  block Go on a promise that needs the paused event loop.
- **A request is answered as a promise, on its own goroutine** (`globalThis.agni.http`), for the same
  reason.
- **A mount change recomposes the engine** through `wasmengine.Build` and `agni.New`. `agni.New`
  refuses a build without the rule catalog, which would report every design clean.
- **Every worker keeps its own snapshots.** `mountingFetch` replays each `Ingest`, without
  `read_board`, to a worker before its first question on that snapshot.

Cancel in the Checks or Review panel ends the lane's worker and starts an empty one (agni issue
918). The run's `AbortController` signal goes on every call, and `mountingFetch` rejects at once,
because a request waiting for files has not reached the lane yet. The button returns in about 10 ms.
A queued selection check dies with the worker, so Properties asks again. Dropped files are copied
into every new worker (`WasmEngine.add`). On a server the signal cancels the HTTP request (agni issue
795).

### The board placeholder

Opening a design, a query naming no `board.*` relation, a coverage and a trace build no board (agni
issue 987). The Jetson board file is 85 of its 92 MB. So `ListDesignFiles` flags a board file
(`DesignFile.board`), and the serve lane gets a short placeholder at its path (agni issue 992).

- Opening the placeholder makes the engine answer `FAILED_PRECONDITION` with `BlobsMissing`,
  whatever the service made of the read (`internal/wasmengine/withheld.go`). A reader might
  otherwise treat it as absent and answer, and the cache keep, a design without copper.
- The page then brings the board in and asks again.
- The engine decides, not the page, because a query's library member can read a board relation the
  query text never names.

### Parses kept in the browser

The proto layers also go to the origin's private file system through goapplib's
`wasmhost.BrowserCache` (agni issue 911). Every worker shares it, and it survives a reload. A
reloaded Jetson open took 100 to 140 ms against 2.1 to 2.7 s for a read. The model and fact base are
rebuilt, since they have no serialized form (C8).

- An entry carries a size and CRC-64 per touched file, so an edited, added or removed file is read
  again.
- The store is keyed on `wasmengine.StoreVersion`, which `make wasm` stamps. A dirty build without
  the stamp persists nothing.
- A replacement serve worker past the limit raises it to what it holds plus 256 MB. A successor
  would restore the same size (agni issue 974).

### Load, then view

A design has a `/load` and a `/view` page with the same query (agni issue 1072).

{{ includeFile "figures/web-services-load-then-view.svg" }}

- The record in `localStorage` names the engine, the page's build, the design and its files' content
  hashes (`web/src/loaded.ts`). `loaded=1` keeps a browser that stores no record from bouncing
  between the pages.
- The viewer opens a design with a matching record at once (`web/src/admit.ts`). It reads any other
  design itself first, then opens it (`web/src/designload.ts`).
- A dropped design, or a read that fails, goes to the Load page, which takes drops and says why a
  read failed.

The engine checks every stored read against the files, so a stale record costs a slower open and
never a wrong answer. A server answers the same `Ingest` and keeps the model for the next check. A
request waiting on a cancelled read builds it again.

### Both hosts answer alike

The browser and the server both read through `fshost.Host` (agni issue 864). The server's mounts
come from its mount table, and the browser's from the files the page sent it. The two trees can
still differ, as a lazy mount or an archive can, with nothing erroring (C32). `TestWasmEngineAnswersAsTheServerDoes` asks both hosts
the viewer's opening questions and requires identical answers. `make wasm-test` runs the exports
under Node. The browser suite requires the same findings under both engines, and on `wasm` only
listings and file reads on the network.
