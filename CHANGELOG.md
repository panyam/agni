# Changelog

All notable changes to this project are recorded here.  The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project follows
[semantic versioning](https://semver.org).  Pre-1.0, breaking changes may ride a minor release; the
process and the versioning rules are in `RELEASING.md`.

Each entry summarizes.  The full per-release write-up lives in `RELEASES/<tag>.md` and is what the
GitHub Release body carries.

## [v0.21.1] - 2026-12-24

This release only moves dependencies. Its two commits add a build-artifact check to CI and move two tests to oneauth's `entratest`, since goapplib v0.8.48 deleted its own copy (PR 2739). A caller can see neither.

## Dependencies

- protokit v0.6.0 to v0.8.0. This crosses two pre-1.0 minors and may need code changes downstream.
- jaala v0.1.119 to v0.1.121, mcpkit and its rooms and events modules v0.8.35 to v0.8.38, and the `@panyam/mcpkit-rooms` npm package to 0.8.38.
- goapplib and `@panyam/tsappkit*` v0.8.45 to v0.8.48, massrelay v0.3.17 to v0.3.19, servicekit v0.2.15 to v0.2.19, oneauth v0.4.6 to v0.4.8.
- s3gen v0.1.13 to v0.1.18, templar v0.1.10 to v0.1.11, goutils v0.1.19 to v0.1.21, gocurrent v0.1.7 to v0.1.8.

## [v0.21.0] - 2026-12-18

This release adds `make dev` for running agni locally the way a team install does, and plays the demo journeys through goapplib's `tsappkit-walk` in place of agni's own runner. Its 16 changes alone would also call for a minor bump. It moves to jaala v0.1.119 and the latest goapplib, mcpkit and oneauth.

## Added

- `make dev` runs devloop over the checkout, with `--role ingest` and `--role serve` as two processes over goapplib devstack's shared Postgres, behind a dev ingress on :8080. A Go edit rebuilds and restarts both in about 15 s (PR 2730).
- `make dev-seed`, `make dev-reset`, `make dev-wasm` and `DEV_AUTH=1` for that setup, and `make try AGNI_URL=...` plays a journey against a running server (PR 2730).

## Changed

- The gate plays each demo journey through `tsappkit-walk` in check mode, and `make try` plays one in live or record mode. The steps in `journeys.ts` are unchanged (PR 2726).
- The `make dockserve` and `make demo` targets are removed. Use `make dev`, or open `demo/` with `agni open`. The `demo/` files remain as a fixture, so their published URLs keep working (PR 2730).

## Fixed

- The viewer's loader no longer covers the prepare prompt on a serve-role host or swallows its click (PR 2730).
- `make dev`'s sign-in password and a relative `SEED_DIR` (PR 2730).
- The first seed warm is awaited until it finishes, not only until it keeps its seed (PR 2726).

## Dependencies

- protokit v0.4.1 to v0.6.0, a pre-1.0 minor jump. agni's copy of `options.proto` gains protokit's `snake_words` file option, and the TypeScript, Python, Rust and Java clients are regenerated (PR 2737).
- jaala v0.1.115 to v0.1.119, in `go.mod` and `datasheet`.
- goapplib v0.8.42 to v0.8.45 (dsmigrate v0.8.25), mcpkit v0.8.28 to v0.8.35, oneauth v0.4.1 to v0.4.6, massrelay v0.3.17, servicekit v0.2.15, templar v0.1.10, demokit v0.0.36, goutils v0.1.19 and gocurrent v0.1.7.

## [v0.20.2] - 2026-12-17

A warm open of a stored design reads none of its files again, and agni moves onto goapplib v0.8.40. Full write-up in [`RELEASES/v0.20.2.md`](RELEASES/v0.20.2.md).

### Fixed

- A warm `Ingest` stamps a packed board by its archive file, and a warm `ListDesignFiles` keeps a member's hash under its archive's stamp. On Jetson's ODB++ board a warm `Ingest` takes 5.4 ms rather than 22 ms (issue 2724, PR 2725).
- Every host gives a design one identity when its folder holds an archive (PR 2725).

### Changed

- A seed warm-up builds from the listing in hand, once per design at a time (PR 2725).
- goapplib v0.8.40, Go modules and npm packages (PR 2725).

## [v0.20.1] - 2026-12-17

On Windows, `agni serve` no longer keeps each mounted folder open, and agni moves onto goapplib v0.8.39. Full write-up in [`RELEASES/v0.20.1.md`](RELEASES/v0.20.1.md).

### Fixed

- A served folder opens its `os.Root` per read, so Windows can remove or rename it while `agni serve` runs (PR 2721).

### Changed

- goapplib v0.8.39, Go modules and npm packages (PRs 2721, 2723).

## [v0.20.0] - 2026-12-17

Libraries are gone: a design reads under lexicons, BOM mappings, part lists, symbol packs and modules, each a resource with drafts, and a server converts its stored libraries at first start. Marks come in named lists that import and export as CSV, and each says who sees it. Full write-up in [`RELEASES/v0.20.0.md`](RELEASES/v0.20.0.md).

### Breaking

- `LibraryService`, `agni libraries`, `agni projects libraries` and `agni serve --default-library`, `--conventions` and `--profile-path` are removed. A server converts each stored library at its first start (PR 2711).
- `LexiconService.GetLexicon` reads a stored lexicon, and the snapshot read is `GetEffectiveLexicon` (PR 2687). LIBRARY is LEXICON in `LexiconSource` and `ClaimLayer` (PR 2715).
- `Mark.scope` is replaced by `Mark.visible_to` (PR 2719).

### Added

- Read config and check config, with a resource per kind, `agni config push`, and pages for symbol packs and modules (PRs 2687, 2709, 2711).
- A BOM mapping draft's try lists each designator whose BOM line changes (PR 2705).
- Marks in named lists, CSV import and export, and `BatchCreateMarks` (PR 2718).
- Who sees a mark or acknowledgement, and a "No longer raised" list in the Checks panel (PR 2719).
- Parts panel links into the workbench, and a derive run's gaps in it (PR 2717).

### Changed

- One corpus's datasheet services merge by symbol and limit kind (PR 2714).
- `agni serve` reads through one loader over the mount table, and a design's identity hashes its whole folder (PR 2710).

### Fixed

- A served finding names its file by its mount path, and the browser engine relays a design's own datasheet URL (PR 2698).
- The verdict golden test ignores boards an exercise copies in (PR 2719).

### Known issue

- On Windows, `agni serve` holds each mounted folder open until it stops. v0.20.1 fixes it.

## [v0.19.9] - 2026-12-16

Ships what v0.19.8 described: its release workflows failed before building its binaries, agnids image, Python package and docs. Marks can be resolved and linked. Full write-up in [`RELEASES/v0.19.9.md`](RELEASES/v0.19.9.md).

### Added

- Resolving marks, hiding the resolved ones, and a link to a mark (PR 2685).

### Fixed

- An `agnids serve` role starts on a store it cannot write, so the agnids image starts (PR 2702).
- The docs site's demo builds agnids for its datasheet service (PR 2702).

## [v0.19.8] - 2026-12-16

A team edits its libraries and rule sets on the server through drafts it tries and commits, and in the browser on the library, rule set, project, series and design pages. Symbol packs and Datalog modules are resources of their own. A datasheet citation names its revision. Full write-up in [`RELEASES/v0.19.8.md`](RELEASES/v0.19.8.md).

### Added

- Section services for a library's BOM mapping, assignments, keys and approved parts, and for a rule set's edge classes, group kinds and asserts, each writing through drafts (PRs 2649, 2662, 2664).
- `symbolPacks/` and `modules/`, each with drafts of its own (PR 2680).
- `agnids serve --role prepare`, with operations, a parsed-document cache and tracing (PR 2636).
- The browser engine reads a project's datasheet service (PRs 2675, 2689).

### Changed

- The library, project, series and design pages show read-only content with New and Edit in modals (PRs 2663, 2671, 2672, 2674).
- A datasheet citation names the listing's literature number and revision, or the file's hash (PR 2686).
- A part approved with alternates is judged against each maker's entry (PRs 2636, 2662).
- `pin-out-of-recommended` judges a declared range at both ends (PR 2686).
- `agni libraries import` writes approved parts instead of refusing them (PR 2662).

### Fixed

- A bad pin-table pattern fails the recipe load, and the HTML verdict report names each verdict's datasheet (PR 2694).
- Placeholder designators in OrCAD and Telesis, and SVG boards with a selection's side (PRs 2688, 2693).
- Windows doc-command and figure checks, and a circuit-shape ordering flake (PRs 2659, 2668, 2695).

## [v0.19.7] - 2026-12-15

A split team install opens what its serve pods never had prepared: compare reads a stored design picked from the tree by name, and a view nobody prepared offers to prepare it through ingest. Serve pods offer no Files. Ten guide pages are shorter, with figures. Full write-up in [`RELEASES/v0.19.7.md`](RELEASES/v0.19.7.md).

### Added

- `SnapshotService.PrepareSnapshot`, passed on to ingest by a serve pod, and `prepare_on_demand` (PR 2630).
- The `PartsUnprepared` detail and the TypeScript client's `partsUnprepared` (PR 2630).
- The viewer's "Prepare it?" prompt for a view a serve pod refused (PR 2630).

### Changed

- `Ingest` reads a stored design's entry path as the design by name (PR 2629).
- A `--role serve` pod offers no Files (PR 2622).
- The guide is shorter with more figures, and a code block caps at about 25 lines (PRs 2618, 2619, 2620, 2623).

### Fixed

- The docsite deploys again, with KiCad's models in one samples tarball (PR 2626).
- The sizing guide's telemetry figure no longer draws an arrow through a caption.

## [v0.19.6] - 2026-12-15

A project names the libraries its designs read under, and a server names default ones. The datasheet corpus lives in the store, and the team install moves its corpus there. The canvas bar is one row with a status bar, and Windows CI passes. Full write-up in [`RELEASES/v0.19.6.md`](RELEASES/v0.19.6.md).

### Added

- A project's default libraries, `agni projects libraries`, and the project page's list (PR 2611).
- `agni serve --default-library` (PR 2611).
- An upload says when its `design.yaml` extends a project it did not hold (PR 2611).
- `agnids serve --store` keeps the corpus in the store, with `agnids corpus import`, `export` and `delete` (PRs 2610, 2615).

### Changed

- On a Postgres or Datastore store, the chart runs the workbench and read pods on the store's corpus, and imports an existing corpus once (PR 2615).
- The canvas bar is one row, with arrow selection steps, a status bar under the drawing, and the one-off notes as toasts that close (PRs 2609, 2616).
- A frozen design reads its pinned libraries alone (PR 2611).

### Fixed

- The Windows workflow passes (PR 2605).

## [v0.19.5] - 2026-12-15

Datasheets push from a laptop as per-page parts, the workbench opens on a landing page with the parts boards need data for, queries ask where something is drawn and which layers a part touches, and a board pushed into a mounted folder's project gets its checklist. Full write-up in [`RELEASES/v0.19.5.md`](RELEASES/v0.19.5.md).

### Added

- `agnids datasheets create` and `agnids push --pages A-B`, one part per page, ranges in parallel (PR 2579).
- The workbench landing page, a datasheet's page with its gaps, Upload pages, and `DesignService.ListDatasheetWork` (PRs 2589, 2592, 2596).
- `component.sheet`, `net.sheet`, `pin.sheet`, `board.mount_layer`, `board.part_layer` and `board.pin_layer` (PRs 2594, 2602).
- `deploy/team/publish_specs.sh` (PR 2580).
- A rule and a drawing mark for a part whose part number differs from its library cell's (PRs 2583, 2597, 2601).

### Changed

- A mounted folder's project applies the rule sets linked from that folder, and push and designs add file a new series in it rather than make a second project (PRs 2600, 2606).
- Locating an entity opens a sheet that draws it and frames it (PR 2593).

### Fixed

- A board pushed into a mounted folder's project gets its checklist (PR 2600).
- A stored design's name reaches its viewer tab (PR 2590).
- Windows CI (PR 2583).

## [v0.19.4] - 2026-12-15

A panel's ⋯ menu fits a narrow drawer. Full write-up in [`RELEASES/v0.19.4.md`](RELEASES/v0.19.4.md).

### Changed

- A panel's ⋯ menu is three rows: actions as icons, an edge, then the drawers on that edge. The viewer builds against tsappkit 0.8.36 (PR 2576).

## [v0.19.3] - 2026-12-15

A comparison from a design's page works on a replicated server, the designs pages lead with View and Open in viewer, and the viewer opens another stored design or sets a design's files from its top bar. Full write-up in [`RELEASES/v0.19.3.md`](RELEASES/v0.19.3.md).

### Added

- The viewer's Open menu opens another stored design, and its Files menu sets a design's schematic, board or netlist and adds a symbol library (PR 2570).
- A design's page has a revision picker, Open in viewer and New revision (PR 2571).

### Changed

- New forms ask for no id, New design asks for a folder and an optional title, and a design list row has View and Details buttons (PR 2571).
- agni builds against goapplib v0.8.36 (PR 2575).
- An acknowledgement's reason is optional (PR 2572).
- The viewer's top bar drops the project bar and the vocabulary picker's second label (PR 2574).

### Fixed

- Open the diff on a design's page reads both designs by name, so a serving replica no longer refuses it (PR 2572).

## [v0.19.2] - 2026-12-14

The release workflow publishes the Helm chart again, the Datasheets link opens the workbench, a chart install serves MCP at `/mcp`, and `regulator-output-exceeds-abs-max` no longer reads an absolute-maximum row as an output. Full write-up in [`RELEASES/v0.19.2.md`](RELEASES/v0.19.2.md).

### Added

- The chart serves MCP at `/mcp` by default, open to `mcp.trustedNetworks` (PR 2561).
- `AGNI_WORKBENCH_URL` in the enterprise bundle (PR 2563).

### Changed

- `regulator-output-exceeds-abs-max` reads a regulator's output rows and the load's pin on the rail (PR 2560).
- MCP links use `--public-url`, and the `designs` tool names stored designs as `designs/{design}` (PR 2561).
- The acknowledge form requires a reason (PR 2565).

### Fixed

- `agni designs push` stores a design whose `design.yaml` can't be written (PR 2558).
- The Datasheets link no longer doubles `/datasheets` (PR 2563).
- A click under Acknowledged selects the finding (PR 2565).
- `make team-up` links the workbench and restarts dev pods after a rebuild (PR 2564).

## [v0.19.1] - 2026-12-14

A part whose maker matches no datasheet entry says so, agni's image carries `agnids`, the datasheet pods fit a platform's chart, and EDIF back-annotation in the top cell is read. Full write-up in [`RELEASES/v0.19.1.md`](RELEASES/v0.19.1.md).

### Added

- `agni lexicon --makers` and `GetLexicon`'s `maker_misses`, with the `manufacturer` entry that joins two spellings of a maker (PR 2556).
- `agnids` in agni's image (PR 2556).
- Platform values for the datasheet pods under `render.only={datasheets}`, `datasheets.image.full` and `datasheets.connectionsKey` (PR 2556).

### Changed

- A needs-data cell names both makers when a part's maker matches no entry (PR 2556).

### Fixed

- EDIF back-annotation in the top cell's `viewMap` (PR 2556).
- `make team-up` refuses a `TEAM_BLOBS` switch that would leave the designs' files behind (PR 2550).

## [v0.19.0] - 2026-12-14

Each push keeps a numbered revision in a series, packs split into libraries and rule sets, agni reads datasheet facts only through a datasheet service, claims carry their sources, and a reader can mark a part or acknowledge a finding across revisions. Full write-up in [`RELEASES/v0.19.0.md`](RELEASES/v0.19.0.md).

### Breaking

- A project's `params:` is refused. Write `datasheets: [file://./params]` or an `http(s)://` service (PR 2527).
- `--datasheets <url|dir>` replaces `--params` and `--params-url` on every command (PR 2527).
- A pushed project, `--remote` and the browser engine leave a `file://` datasheets entry out. Give the server `--datasheets` (PR 2527).
- `param.LoadSet`, `DirFetcher` and the listing readers move from `core/param` to `github.com/panyam/agni/datasheet/folder` (PR 2538).
- `Design.series` takes a series name, `series/{s}`, and `series_latest` is gone (PR 2440).
- Deleting a design that has a successor is refused, and the upgrade makes designs that shared a series label each other's predecessors. Archive the design, or delete it with `agni designs rm --force` (PRs 2440, 2443).
- `agni designs put` is now `agni designs replace`, and a second `push` appends a revision. Scripted pushes need `--yes`, `--series` or `--new-series` (PR 2447).
- `Project.designs` is gone. Call `ListDesigns` with `project = "projects/p"`, and `agni projects add` moves a design's series (PR 2458).
- `PackService` and `agni packs` are gone. Use libraries and rule sets, `--rule-set` for `--pack`, and `?ruleset=` for `?pack=` (PR 2457).
- A `project.yaml` with `intent:` is refused. Move it to `design.yaml` (PR 2457).
- `intent/voltage-domain-mismatch` decides presence only. Point voltage checklist items at `volts-agreement` (PR 2459).
- Go Connect clients drop `connect.NewRequest` and `.Msg`, and set headers through `connect.NewClientContext` (PR 2449).
- `model.Model` gains `NameVoltage`, `NetClaims` and `IntentNet` (PRs 2450, 2454, 2459).

### Added

- A shared datasheet corpus with read pods, a listing, and a class layer that follows it. Drawings no longer read the corpus (PR 2508).
- `PartSpecService.ResolvePartSpecs` before each run, and rail rules that name an unjudged part's datasheet (PR 2488).
- `DatasheetService.ProposeCandidates`, and the workbench's resolve page with cited candidates (PRs 2517, 2530).
- The workbench under `/datasheets/` on agni's host, with one sign-in (PR 2529).
- A part's maker, and datasheet entries per maker and part number (PR 2532).
- `agnids index` checks the listing, and a run names each left-out datasheets folder (PR 2538).
- Series, revisions with `@n` and predecessors, and server-assigned ids (PR 2440).
- Archive, forced deletes that unlink, and refused deletes of a design others name (PR 2443).
- `agni series`, names and titles as arguments, and `agni designs rm --force`, `archive`, `unarchive` and `list --archived` (PR 2447).
- `FreezeDesign`, `GetShipDelta`, `agni designs freeze` and `agni designs since-shipped` (PR 2460).
- Libraries and rule sets, `agni libraries push`, `agni rulesets push` and project default rule sets (PRs 2457, 2445).
- Part reads, `RenderLibrary`, `RenderRuleSet`, `PackDraftService` and typed `keys:` (PR 2490).
- Properties with their source, and `net.property`, `component.property` and `pin.property` (PR 2439).
- Lexicon `assign:` rows, the default pack, and claim producers (PR 2450).
- `assignment-overlap`, `yields_to:`, `volts-agreement` and `net.reading` (PR 2454).
- Intent rows with `select: {pin: ...}`, and a part's pins as datasheet claims (PR 2459).
- `PropertyService` and `agni explain` (PR 2463).
- Acknowledged findings and `MarkService` under `--store` (PRs 2489, 2506).
- Marks on a part, pin or net, the Marks panel, and `agni open --marks-dir` (PR 2511).
- Library pages for projects, series and revisions (PR 2446).
- The viewer steps between revisions and compares with the predecessor (PR 2456).
- A Colour by lens that hatches nets whose claims disagree (PR 2519), and claims in Properties with the Pack tab (PR 2490).
- `make team-up` and the team install targets (PRs 2475, 2526, 2529), and the chart's `sharedFiles` (PR 2547).

### Changed

- `net.role` no longer calls regulator internals rails (PR 2450).
- A name's voltage is a range with a 5% default tolerance, and `supply-exceeds-abs-max` reads `volts.max` (PRs 2490, 2454).
- A buck's datasheet volts claim follows its switch pin through the inductor (PR 2479).
- IOVDD is a supply alias (PR 2520).
- `Ingest` prepares a design's parts before it answers (PR 2513), and writes a board's features one layer at a time (PR 2484).
- Lean geometry structs, and every client carries protokit's options module (PR 2477).
- Each board is prepared once after the upgrade (PR 2508).
- The `properties`, `series`, `markup` and `datasheets` exercises (PRs 2437, 2438, 2487, 2525), and agni-samples v0.1.26 (PRs 2520, 2522, 2527).
- CI selects jobs with ciaffected, reuses test results, and runs the browser suite on merge-queue batches (PRs 2548, 2545, 2541).

### Deprecated

- `agni serve --datasheets-url` for `--workbench-url`, and the chart's `params.url` for `datasheets.url` (PR 2538).
- `LexiconService` (PR 2463), and `RenderConvention` (PR 2490).

### Fixed

- A check of a prepared design, a revision made from its predecessor, a failed push and a board-less design on the team install (PR 2482).
- A server prefetches the corpus by a part's BOM line first (PR 2525).
- `assignment-overlap` no longer reorders a design's nets for concurrent requests (PR 2518).

## [v0.18.4] - 2026-12-12

`agni serve`'s own lines reach a collector as their formats. Full write-up in [`RELEASES/v0.18.4.md`](RELEASES/v0.18.4.md).

### Added

- With `--otel` or `--telemetry`, each of `agni serve`'s lines also goes out as a log record whose body is its format, with none of its values (PR 2407).

## [v0.18.3] - 2026-12-11

agni's roles run inside a platform's own Helm chart, and an upgrade keeps every reader served. Full write-up in [`RELEASES/v0.18.3.md`](RELEASES/v0.18.3.md).

### Added

- The chart's `render.only` and the values that fit its pods into a platform's namespace (PR 2381).
- `agni serve --ingest-url` and `--ready-wait` (PR 2393), `--check --strict` (PR 2394), and `agni.role` on every telemetry export (PR 2394).

### Changed

- One `serve.yaml` for every role, and one `agni-serve` ConfigMap in the chart (PR 2383). The images run as `USER 10001` (PR 2381).

### Fixed

- After an upgrade, a serve pod reads the catalog a manifest names (PR 2384). Any serve replica answers a board's layers (PR 2394). A pack's view is built on first read (PR 2391). A stopping server finishes its in-flight requests (PR 2394).

## [v0.18.2] - 2026-12-11

Replicas starting together on a fresh Postgres database no longer crash, and the telemetry hub runs from agni's own image. Full write-up in [`RELEASES/v0.18.2.md`](RELEASES/v0.18.2.md).

### Fixed

- Servers make their tables under one Postgres advisory lock, so replicas starting together no longer fail with SQLSTATE 23505 and restart (PR 2371).

### Changed

- The chart runs the telemetry hub as `agni telemetry hub` from agni's own image (PR 2367).
- CI runs through `make ci-<group>` on local-ci (PRs 2368, 2370).

## [v0.18.1] - 2026-12-11

Go 1.27.5 and `golang.org/x/net` v0.64.0, for three advisories v0.18.0's vulnerability scan found. Run it in place of v0.18.0. Full write-up in [`RELEASES/v0.18.1.md`](RELEASES/v0.18.1.md).

### Security

- GO-2026-7049, GO-2026-7051 and GO-2026-7052: every module on Go 1.27.5, `golang.org/x/net` v0.64.0, and the images on `golang:1.27.5-bookworm` (PR 2365).

## [v0.18.0] - 2026-12-11

agni serve splits into ingest and serve roles with preparation as operations, a customer's Azure setup goes in one section that `agni serve --check` verifies, MCP clients sign in through agni and Entra, and a server exports its numbers, traces and logs over OpenTelemetry. The viewer reads parts by default and checks read the board one layer at a time, so a server holds far less memory. Full write-up in [`RELEASES/v0.18.0.md`](RELEASES/v0.18.0.md).

### Breaking

- `model.Model` reads the board through `Board()`; `BoardNets`, `BoardZones`, `BoardFeatures` and `BoardPlacements` are gone (PR 2308).

### Added

- `agni serve --role ingest|serve|both`, and preparation as operations (PR 2333).
- Parts as a design's resource, with a versioned manifest (PR 2329).
- serve.yaml's `azure:` section and `agni serve --check` (PR 2295).
- `--ingest-mount`, a start-up backfill and `--parts-cache` (PR 2281).
- MCP sign-in through agni and Entra, and `--mcp-auth none` on trusted networks (PRs 2288, 2296).
- `agni serve --otel`, `--telemetry` and `agni telemetry tap`, log records, the telemetry hub in the chart, and `make lgtm` (PRs 2353, 2355, 2359).
- serve.yaml's `cache:` section (PR 2336), and `--uploads-cache-max-bytes` (PR 2311).

### Changed

- The viewer reads boards and sheets from parts by default, and keeps fetched parts in the browser by hash (PRs 2323, 2307).
- Checks read the board from its parts one layer at a time, and place findings from a sheet index part (PRs 2304, 2313, 2332, 2310, 2336).
- The KiCad, EDIF and IPC-2581 readers convert each item as they reach it (PRs 2337, 2340, 2341, 2345, 2348, 2351).
- goapplib v0.8.29 with OpenTelemetry v1.48 (PRs 2324, 2330, 2359).

### Fixed

- Rebuilt views restore, manifests follow pack content, view files keep their mtime, and two Windows storage bugs (PRs 2306, 2312, 2330, 2324).

## [v0.17.2] - 2026-12-09

Measure keeps up on boards with large planes, board text can be shown, hidden or thinned by kind, a server stays within its memory baseline with parts on, and a board view keeps its hidden layers in WebGL. Full write-up in [`RELEASES/v0.17.2.md`](RELEASES/v0.17.2.md).

### Fixed

- Measure's readout measures a plane's distance to the board edge, and the two-point gap, through a segment index, once per feature or pair (PR 2290).
- Measure's snap on empty board inside a plane no longer walks every plane triangle (PR 2282, in v0.17.1).
- A board view keeps its hidden layers when it opens in WebGL (PR 2280).
- Parts and cached answers compress on one stage of reused encoders, and `agni serve --compress-workers` bounds them (PRs 2264, 2285).

### Added

- Board text On, Off or Smart by kind, from the layer popup's Text section (PR 2291).
- Measure's console line times the snap and the readout, and counts the board-edge segments (PRs 2282, 2290).
- `tools/pourboard -keepout`, `-ring-points` and `-outline-points` (PRs 2282, 2290).

### Changed

- The exercises live in `exercises/` (PR 2286); goapplib v0.8.16 (PR 2285).

## [v0.17.1] - 2026-12-09

Tagged without notes. Its change, PR 2282, is described under v0.17.2.

## [v0.17.0] - 2026-12-09

A server keeps a design's board layers and sheets as parts on disk, panels pop out into their own windows, the viewer has a dark theme and layer colours, boards draw their mask and paste windows, and a fresh page opens on the sheet. Full write-up in [`RELEASES/v0.17.0.md`](RELEASES/v0.17.0.md).

### Added

- Board layers and sheets made into parts when a design is written, kept on disk with a manifest, served from `/parts/{hash}` with a token per part, and on by default (PRs 2239, 2245, 2248, 2256, 2261).
- Any panel but the canvas pops out into its own window, and a popped-out board takes L, M and N (PRs 2244, 2252).
- A dark theme (PR 2235) and a colour per board layer (PR 2232).
- Solder mask and paste windows from KiCad, ODB++ and IPC-2581, and each untented via's (PRs 2230, 2254).
- A part's footprint size, height and side in Properties, and `board.footprint_size` (PRs 2224, 2229).
- L opens a board's layers beside the pointer, and a flip carries each layer's state (PR 2225).
- `agni designs put --type` (PR 2233).

### Changed

- A fresh page opens on the sheet, with Agreement, Diff and Changes in a Compare drawer (PR 2260).
- M and N act on the board under the pointer, and their buttons left the bars (PR 2225).
- A query that reaches the board through a predicate reads the board (PR 2229).
- Cold opens go through gocurrent's `KeyGate` (PR 2241); goapplib v0.8.15, tsappkit v0.8.14, gocurrent v0.1.5 (PRs 2241, 2250, 2261).

### Fixed

- A clean build at a release tag reports the tag (PR 2249).
- IPC-2581 reads a pin's turn and `RectRound` pads (PR 2254).
- `make try JOURNEY=measure-a-board` plays every step (PR 2234).

## [v0.16.2] - 2026-12-08

This release only moves agni onto today's panyam library releases.

### Dependencies

- github.com/panyam/goapplib and its storage modules v0.8.5 -> v0.8.6
- github.com/panyam/jaala and its frontends v0.1.113 -> v0.1.115
- github.com/panyam/mcpkit and its experimental events and rooms modules v0.8.25 -> v0.8.27, @panyam/mcpkit-rooms 0.8.25 -> 0.8.27
- github.com/panyam/oneauth, oauth2, grpc, stores/gae and stores/gorm -> v0.3.30
- github.com/panyam/massrelay v0.3.10 -> v0.3.12
- github.com/panyam/s3gen v0.1.9 -> v0.1.10
- github.com/panyam/servicekit -> v0.2.9, goutils v0.1.16 -> v0.1.17, templar v0.1.4 -> v0.1.5, demokit and demokit/notebook v0.0.34 -> v0.0.35
- @panyam/tsappkit, tsappkit-solid and tsappkit-dock ^0.8.4 -> 0.8.6

## [Unreleased]

## [v0.16.1] - 2026-12-08

The viewer's Sheets drawer adds or replaces a stored design's netlist, schematic and board. Full write-up in [`RELEASES/v0.16.1.md`](RELEASES/v0.16.1.md).

### Added

- Netlist, schematic and board slots in the viewer's Sheets drawer for a stored design; a pick reopens the viewer on the new version (PR 2223).

## [v0.16.0] - 2026-12-08

A server holds a board once, a board opens with the side in view, Measure gives copper gaps, and a design holds one schematic and one board. Full write-up in [`RELEASES/v0.16.0.md`](RELEASES/v0.16.0.md).

### Breaking

- A design with a second schematic or board is refused, naming both files, where it was read in part (PR 2220).

### Added

- Measure's copper gap and angle, Tab between features, and part distances in Properties and `board.part_distance` (PR 2210).
- A board view follows an area of parts (PR 2215).
- A board view asks before switching a board of more than 150k primitives to SVG (PR 2201).
- `trial --profile` reports what a server holds (PRs 2208, 2214) and what Measure tests per move, with an `agni measure:` console line (PR 2221).

### Changed

- A board opens with the side in view and fetches each other layer when shown; `?layers=all`, the layer list or `agni serve --board-layers all` restore every layer (PR 2209).
- A server holds a board once, and `agni serve` sets the Go collector's limit from the container's (PR 2208).
- Read-only requests read the kept board and copy nothing (PR 2214).
- `/designs` says what it can't do, makes empty designs, sends only files a design reads (PR 2211), and adds artifacts by kind into slots (PRs 2216, 2220).
- One artifact's upload keeps to the import caps and names what it left out (PR 2222).

### Fixed

- Net names hide in a board view's Stack (PR 2200).
- A KiCad poly drawn unfilled closes (PR 2215).
- The CLI's link tests no longer ask a local `agni serve` (PR 2222).

## [v0.15.15] - 2026-12-07

Each drawer on the rail has its own chip, the Agreement chip compares on every press, and agni moves onto goapplib v0.8.4. Full write-up in [`RELEASES/v0.15.15.md`](RELEASES/v0.15.15.md).

### Added

- `make exercise-viewer-review`, and `tools/pourboard -meander N -parts` for a dense board (PR 2199).

### Changed

- Each drawer has its own rail chip, and a tab moves between drawers (PR 2193).
- The schematic ↔ board chip compares on every press and never closes its panel (PR 2193).
- `/designs` makes a design from a New dialog (PR 2193).
- goapplib v0.8.4 for every goapplib module (PR 2194).

### Fixed

- The serve diagnostics test no longer fails on Windows's coarse clock (PR 2199).

## [v0.15.14] - 2026-12-07

KiCad schematic text draws as tall as KiCad's, each tool's sheets get its own frame, and agni moves onto goapplib v0.8.3. Full write-up in [`RELEASES/v0.15.14.md`](RELEASES/v0.15.14.md).

### Changed

- Schematic text draws its capitals at the source's glyph height, and global label flags hold their text (PR 2172).
- KiCad sheets draw kicad-cli's frame, and OrCAD files and Capture-written EDIF keep OrCAD's (PR 2172).
- Static files and kept answers run on goapplib v0.8.3 (PR 2167).

## [v0.15.13] - 2026-12-07

A board names each phase of its open, draws before its inner copper arrives, and its layer answers go out as brotli. Full write-up in [`RELEASES/v0.15.13.md`](RELEASES/v0.15.13.md).

### Added

- The loader names each phase of a board open, and a finished open logs each phase's time (PR 2160).
- `make exercise-board-slowlink` and `tools/pourboard`, a synthetic ten-layer board opened over 10 Mbit/s (PR 2164).

### Changed

- A board draws before its inner copper arrives, which the viewer fetches after the first draw (PR 2164).
- The server sends board layer answers as brotli once it has compressed them in the background (PR 2164).

## [v0.15.12] - 2026-12-07

A design's requests reach one replica through a routing key every client sends, and the multi-replica exercise passes on kind. Full write-up in [`RELEASES/v0.15.12.md`](RELEASES/v0.15.12.md).

### Added

- Routing keys on `GetDesign`, `ListDesigns` and `Ingest`, sent as `X-Agni-Design` by the viewer and `agni --remote`, and hashed by the chart's ingress above one replica (PR 2150).
- The Python, Java, Rust and C++ clients send the routing key (PR 2154).
- `agni serve --cold-opens` (PR 2150), and a restored run in `agni trial --profile --viewers N` (PR 2156).
- `make exercise-multi-replica` runs the chart as three replicas on kind (PR 2156).

### Changed

- With a byte budget the design cache keeps by bytes alone, and with none `--design-cache` defaults to 75 reads (PR 2157).
- A background prepare drops what it built unless a request opened the design meanwhile (PR 2156, PR 2157).
- A seed no longer builds the check model (PR 2153), and `make test-stores` runs its backends at once (PR 2149).

### Fixed

- A replica opens a design pushed to another, a push keeps no copy of its files in memory, and a replica numbers another replica's snapshot by its design (PR 2156, PR 2157).

## [v0.15.11] - 2026-12-06

The Helm chart runs several agni pods over a shared store and bucket, and a running server writes its memory and each design's cost as JSON lines. Full write-up in [`RELEASES/v0.15.11.md`](RELEASES/v0.15.11.md).

### Added

- `agni serve --diagnostics`, `--diagnostics-interval` and `--diagnostics-key-file`, and the chart's `diagnostics` value (PR 2144).
- The chart's `replicas` value, over a postgres or Datastore store and a bucket (PR 2147).

### Changed

- `agni login` finishes on any server sharing the store, and servers sharing a store poll and renew Graph subscriptions once between them (PR 2147).
- A KiCad geometry read reuses the design read's net solve, so Jetson's geometry step allocates 114 MB rather than 176 MB (PR 2146).
- The public demo walk opens the Checks drawer (PR 2143), and `filelock` moves to 4.3.0 (PR 2141).

## [v0.15.10] - 2026-12-04

Five viewers of Jetson on one pod peak at about 500 MiB rather than 1.3 GiB, and a server can turn seed warming off. The browser engine opens and checks a large board in less memory. Full write-up in [`RELEASES/v0.15.10.md`](RELEASES/v0.15.10.md).

### Added

- `agni serve --warm-seeds`, and the Helm chart's `warmSeeds` value, off by default (PR 2128).

### Changed

- A repeat file listing hashes only changed files, and a seed borrows the server's kept board rather than parsing it again (PR 2128, PR 2134).
- A parse tokenizes lent bytes without copying, and a KiCad hierarchy read parses each sheet once (PR 2135, PR 2137, PR 2133).
- A check run allocates 211 MB on Jetson rather than 345 MB, on jaala v0.1.113 (PR 2139, PR 2140).

## [v0.15.9] - 2026-12-04

`agni trial --profile` measures what serving a design costs a server, and a guide page turns it into a pod's memory. One of two same-named nets lights alone on an EDIF drawing. Full write-up in [`RELEASES/v0.15.9.md`](RELEASES/v0.15.9.md).

### Added

- `agni trial --profile` and `--viewers` report each viewer step's time, answer bytes and memory, and several viewers at once, warm and cold (PR 2127).
- The guide's "Sizing a server" page, and `make exercise-multi-replica` (PR 2127).

### Fixed

- A finding on one of two same-named nets lights that net alone on an EDIF `.eds` drawing (PR 2121).

## [v0.15.8] - 2026-12-04

An EDIF design checked against its KiCad board's project rules, a stored design that keeps its BOM however it arrived, and round pads in WebGL. Full write-up in [`RELEASES/v0.15.8.md`](RELEASES/v0.15.8.md).

### Added

- A design reads its `.kicad_pcb` companion's `.kicad_pro`, so the copper rules and `net.netclass` follow the board's own rules (PR 2117).
- Linking a declared entry links its BOM and keeps its `bom_mapping:` (PR 2119).

### Changed

- `agni designs push` attaches the project pack it keeps, so a pushed design reads under it with no `--pack` (PR 2119).
- A `design.yaml` that drops `bom:` drops the kept BOM on push and `add --update` (PR 2119).
- The packed board rounds roundrect and oval pads, and `packedBoardVersion` moves to 19 (PR 2119).

## [v0.15.7] - 2026-12-03

A BOM read from `.xlsx` and kept in the store, every formats-exercise row with an oracle passing, and `render --highlight` refusing a net no sheet draws. Full write-up in [`RELEASES/v0.15.7.md`](RELEASES/v0.15.7.md).

### Added

- `readers/bom` reads `.xlsx`, and a stored design keeps its BOM (PR 2115).
- An xschem row in `make exercise-formats` (PR 2113).
- `BoardGraphic.holes`, and Altium's `Fills6` (PR 2115).

### Changed

- `render --highlight` refuses a subject no sheet draws and suggests the nearest names (PR 2116).
- The `agni-native` image runs on Debian trixie, for xschem 3.4.4 (PR 2113).
- The KiCad and OrCAD oracles read Pcbnew's unconnected-net split and Capture's `NC` net as those tools write them (PR 2113).
- Pads keep KiCad's `round_ratio`, and the raster and measuring tool follow a land's own corners (PR 2115).

### Fixed

- Mirrored ODB++ drill slots, and a WebGL refit after a documentation row's fetch (PR 2115).

## [v0.15.6] - 2026-12-03

Hierarchical gEDA and xschem designs, a design's bill of materials held to its netlist, importing a design from GitHub, chamfered pads and slotted drills, and a browser engine that starts sooner. Full write-up in [`RELEASES/v0.15.6.md`](RELEASES/v0.15.6.md).

### Added

- gEDA `source=` and xschem `type=subcircuit` blocks expand into their parts and nets (PR 2110).
- `bom:` in `design.yaml`, `bom_mapping:`, and the four `bom-*` rules (PR 2107).
- `ImportDesign` copies a GitHub commit into a stored design (PRs 2073 and 2077).
- Rule files of `kind: design` and `kind: part` (PRs 2094 and 2108).
- Documentation layers from ODB++, Altium, Allegro and IPC-2581 (PR 2094).
- Chamfered pads (PR 2108) and slotted drills (PRs 2083 and 2087).
- Via barrels in lengths, and `agni lengths --pair` (PR 2083).
- Each board layer's size in the catalog (PR 2070).
- The back-annotation strip in the viewer (PR 2102), and duplicated net names in `agni intake` (PR 2086).
- Compared rows for EDIF, OrCAD, IPC-2581 and gEDA in `make exercise-formats` (PRs 2100 and 2104).

### Changed

- The browser engine compiles `agni.wasm` once per page, and `agni serve` sends it compressed (PRs 2081, 2089 and 2092).
- Find matches letters with gaps when no name holds the query (PRs 2072 and 2075).
- Earcut pools its nodes (PR 2082).
- The enterprise bundle keeps prepared answers by default (PR 2087).

### Fixed

- KiCad 9.0 teardrops (PR 2096), round bus ends (PR 2097), pipefail greps (PR 2090), and Java dependency verification on an empty cache (PR 2110).

## [v0.15.5] - 2026-12-02

A find box, net names on the copper, a measuring tool that reads copper, routed net lengths, a stackup table beside the board, board layers served as cacheable GETs, and a Postgres store that signs in with an Entra ID token. Full write-up in [`RELEASES/v0.15.5.md`](RELEASES/v0.15.5.md).

### Added

- A find box for parts, nets and pins as you type (PR 2041).
- Net names drawn on the copper (PR 2064).
- The measuring tool reads the track, pad, via or pour under the cursor, on the canvas and in board views (PRs 2055 and 2062).
- `agni lengths`, the Lengths table source, and `board.length` and `board.via_count` (PR 2060).
- `<board file>.stackup.csv` fills a board's empty stack values (PR 2063).
- `?azure_auth=entra` on a `postgres://` store (PR 2069).
- cap-voltage and dangling-endpoint state a considered set (PR 2042).

### Changed

- A board opens in one `first_layers` answer, and `?layers=on` is gone (PR 2037).
- A board's geometry and keys are cacheable GETs keyed by content (PRs 2046 and 2050), and sheet views draw from the canvas's chunks (PR 2039).
- A profile's unknown param key or requirement name fails at load (PR 2042).
- Planes past 8,000 vertices triangulate in tiles, and KiCad ODB++ slit rings split into holes (PR 2067).
- Sheets, Checks and Review open from side rails (PR 2064), and `make test` shards `cmd/agni` by cores (PRs 2057 and 2059).

### Fixed

- A wire-end verdict names its sheet (PR 2047).
- A board's chunks are one design cache entry (PR 2037).

## [v0.15.4] - 2026-12-01

The release images rebuild on refreshed base digests, and CI moves to ci-actions v0.1.6. The Go code is the same as v0.15.3. Full write-up in [`RELEASES/v0.15.4.md`](RELEASES/v0.15.4.md).

### Changed

- The images build on the current digests of their Go, Node, Debian and Python base images (PR 2023).
- CI runs on panyam/ci-actions v0.1.6 and ossf/scorecard-action v2.6.0 (PR 2022).

## [v0.15.3] - 2026-12-01

The server answers a board one layer at a time and the viewer triangulates planes far faster, checks read poured supplies as rails and gain `fet-vgs-gate-rail`, a Datalog rule can step down with a reason, and the browser engine opens a design whose checklist is a folder again. Full write-up in [`RELEASES/v0.15.3.md`](RELEASES/v0.15.3.md).

### Added

- `fet-vgs-gate-rail` (PR 2011).
- `step_down:` in a Datalog rule, and `QueryRule`'s domain, tuple variables and step-downs (PR 2018).
- `GetSheet`'s `layers_only` and `layers` for a board one layer at a time (PR 2015).

### Changed

- `?layers=on` fetches a board's layers on demand, and the viewer asks for the whole board otherwise (PRs 2015 and 2024).
- A poured net named as a supply is a rail, the rail vocabulary reads more supply names, and fet-vdss compares the drain and source rails (PR 2011).
- `NothingToProtect` and `PullUpOffBoard` are Datalog members of `stdlib/lib` (PR 2018).
- Plane triangulation runs on earcut v3.2.4, about linear in the hole count (PR 2013).

### Fixed

- The browser engine opens a design whose checklist is an `items_dir` folder (PR 2020).
- arm64 triangulates as amd64 does (PR 2013), and KiCad zone fills pack as fast as before (PR 2019).
- A finding's pin on a net another finding lights draws as a pin too (PR 2025).

## [v0.15.2] - 2026-11-30

The same commit as v0.15.1, tagged again so the release has a version of its own.

## [v0.15.1] - 2026-11-30

Azure Blob Storage containers mount, keep uploads and follow Event Grid, people publish into a Blob, S3 or Cloud Storage mount through agni from the CLI or the Files page, and the viewer fixes rotated EDIF fields, the canvas toolbar and the agreement lists. Full write-up in [`RELEASES/v0.15.1.md`](RELEASES/v0.15.1.md).

### Added

- `azblob://` mounts, `--uploads azblob://`, `/hooks/azure` for Event Grid, and an AKS workload identity in the chart (PR 2004).
- `WriteMountFiles`, `ListMountWrites`, `--grant-write`, `agni designs publish` and `agni mounts writes` (PR 2004).
- Publishing into S3 and Cloud Storage mounts, from the Files page, guarded by each file's version, with `StatMountFiles` and `Mount.can_publish` (PR 2008).

### Changed

- The agreement lists open as an Agreement dock panel beside the canvas (PR 2007).

### Fixed

- A rotated EDIF part's fields draw at their display's angle, and the canvas toolbar stays put between sheets (PR 2007).
- `--azure-event-secret` serves `/hooks/azure` without `--msgraph-client-state` (PR 2008).

## [v0.15.0] - 2026-11-30

A project's own Datalog rules run in `agni check`, board formats read their plane nets as rails, and a design past the server's files cap opens on the server engine rather than failing with a 429. Full write-up in [`RELEASES/v0.15.0.md`](RELEASES/v0.15.0.md).

### Breaking

- `param.BaseUnit` returns a `Scale` in place of an exponent (PR 1995).

### Added

- A project's `rules/` folder of Datalog rules runs in `agni check`, with `component.value` and `make exercise-rules` (PR 1993).
- `agni serve --design-files-max-bytes`, and `--oidc-allow-unverified-email` with an Entra ID guide (PRs 2000 and 1994).
- `agni designs artifacts` shows `companion_of` (PR 1999).

### Changed

- `ListDesignFiles` flags a design over the cap rather than refusing it, and the Load page counts down to the viewer (PR 2000).
- `--oidc-allow domain:` admits an Entra work account with `xms_edov`, through oneauth v0.3.28 (PR 1994).
- Plane nets read as rails, ground symbols by name, RGB LEDs in `led-polarity`, and byte units in params (PR 1995).

### Fixed

- A sync that moves nothing stamps older companions (PR 1999).

## [v0.14.0] - 2026-11-30

The circuit shapes behind the ESD and floating-input step-downs are Datalog library members, and a Go rule reads them through `check.DerivedRows` (PR 1990). A named rail is a declared role in every format, so EDIF and OrCAD DSN netlists mark rails as KiCad does. The verdicts on both audit boards are unchanged. The full write-up is [RELEASES/v0.14.0.md](RELEASES/v0.14.0.md).

### Breaking

- `check.UnfittedConnectors` and `check.UnfittedStrapPair` take a context and return an error (PR 1990).

### Added

- `check.DerivedRows`, four `net.*` shape members in `stdlib/lib`, and the base relations `component.exposed_connector`, `net.supply_rail`, `net.named_rail` and `design.has_named_rails` (PR 1990).

### Changed

- A power symbol or power port declares a net's rail role at ingestion, whatever the format, and a fact base projects one tier when a query first reads it (PR 1990).

## [v0.13.0] - 2026-11-30

`agni serve`'s kept reads have a byte budget, by default half the container's memory limit, and a read that cannot fit is refused with `resource_exhausted` before it runs. A deployment can put its own name and logo on its pages and reports. Full write-up in [`RELEASES/v0.13.0.md`](RELEASES/v0.13.0.md).

### Added

- `agni serve --design-cache-bytes` bounds the kept reads by estimate, sizing parses, boards, models and fact bases, and refuses a read past it (PR 1987).
- `--brand-name`, `--brand-logo` and `--brand-note` name the server on its pages, sign-in page and check report, with `ServerInfo.brand` on the wire and settings in the Helm chart and enterprise bundle (PR 1987).

### Changed

- A server in a container with a memory limit, or with `GOMEMLIMIT` set, now has a design budget of half of it. `--design-cache-bytes 0` restores the old behaviour.
- The sign-in page leads with marked provider buttons and folds the token form away (PR 1987).
- A kept archive holds its member index, opening its file only while it is read. A `.7z` decodes on its first member read (PR 1987).

### Fixed

- A nested archive is read again when its outer archive changes (PR 1987).
- The agreement button is greyed out on a design with no board, and its panel opens above the drawers (PR 1987).

## [v0.12.2] - 2026-11-30

A lossy read's unresolved-symbol gate now names the nets it cannot decide, so no verdict vanishes from it without a word. Full write-up in [`RELEASES/v0.12.2.md`](RELEASES/v0.12.2.md).

### Added

- The gate's inconclusive finding lists the nets a lost pin may have brought into a rule's selection, as `undecided` context, and names the first five in its message (PR 1985).
- `check.LostSelection.MayHold` says which nets a selection's net test rejects that a lost pin can still change. The supply rules use a fitted capacitor to ground (PR 1985).

### Changed

- On a lossy read, a rule with undecided nets gains an inconclusive finding, and a checklist item bound to it reads inconclusive (PR 1985).

## [v0.12.1] - 2026-11-30

This release moves agni onto the libraries released in this cascade. agni's own code has not changed since v0.12.0. It picks up oneauth v0.3.26, whose `stores/gae` builds against dsmigrate v0.7.42 and later.

### Dependencies

- goapplib v0.7.39 -> v0.7.46, with its `storage` modules, in the root, `datasheet` and the extension, ask-over-mcp, follow-a-bucket, keep-a-design, lexicon and resolve-design examples.
- oneauth v0.3.22 -> v0.3.26, with `grpc`, `oauth2`, `stores/gae` and `stores/gorm`, in the root, `datasheet` and the examples that use it.
- jaala v0.1.110 -> v0.1.111 and its front ends, in the root, `datasheet` and the examples.
- mcpkit v0.8.23 -> v0.8.25, massrelay v0.3.7 -> v0.3.10, servicekit v0.2.6 -> v0.2.8, templar -> v0.1.4, goutils -> v0.1.16.
- demokit -> v0.0.34 in every example. s3gen v0.1.6 -> v0.1.9 in `docsite`.
- `web` and `datasheet/web`: `@panyam/tsappkit` -> 0.7.46, and `web`: `@panyam/mcpkit-rooms` -> 0.8.25.

## [0.12.0] - 2026-11-30

`agni check --verdicts` on Glasgow revC3 and Jetson's baseboard is held to a hand audit of every
fail and inconclusive verdict, and the gate fails on an unaudited finding (PRs 1921 and 1937). A
rule that cannot judge a subject now says so instead of passing it, and a rule steps down on a
circuit shape it cannot settle from the netlist (PR 1971). The KiCad reader names nets as KiCad 10
does (PRs 1947, 1955, 1980 and 1982). `agni query --why-not` says why an answer is empty, and every
query is linted (PRs 1969 and 1971). A lossy read restates what it lost as inconclusive (PRs 1945,
1980 and 1982). It is a minor release, since `core/model.Model` gains six methods. Every proto
change is additive. The full write-up is [RELEASES/v0.12.0.md](RELEASES/v0.12.0.md).

## [0.11.10] - 2026-11-25

Several people share one `agni serve --mcp --viewer-rooms`, and each person's agent drives only
that person's tabs (PR 1906). A reader can pair another person's agent with their tab, and a
refusal says whose tab it was (PR 1908). An agent answers in the tab with `viewer_show_answer`
and proposes a step with `viewer_propose` (PR 1909). `make exercise-viewer-rooms` checks all of it
(PR 1904). agni moves to mcpkit v0.8.23. It is a patch, and the proto change adds two methods to
`ViewerPageService`. The full write-up is [RELEASES/v0.11.10.md](RELEASES/v0.11.10.md).

## [0.11.9] - 2026-11-24

`agnids` reads operator grants, and both servers take `--grants-file`, which the enterprise bundle
fills from one `access.yaml` (PR 1898). A grant can name an OIDC group or a GitHub org, as
`oidc:group:<id>` or `github:org:<org>`, matched against claims the sign-in records on the token (PR
1899). agni moves to goapplib v0.7.39. It is a patch with no proto change, and `service.Caller`
gains a `Claims` field. The full write-up is [RELEASES/v0.11.9.md](RELEASES/v0.11.9.md).

## [0.11.8] - 2026-11-24

`agni serve --grant source=pattern,...` and serve.yaml `access` open a private source to people who
sign in, by subject pattern such as `local:*` or `oidc:*` (PR 1897). agni moves to goapplib
v0.7.38. It is a patch with no change to an exported Go API or a proto field. The full write-up is
[RELEASES/v0.11.8.md](RELEASES/v0.11.8.md).

## [0.11.7] - 2026-11-24

A stored hierarchical design reads every block its `design.yaml` asks for (PR 1891), bootstrap
keeps linked companions (PR 1892), and checklist item files take a team's own fields (PR 1894).
It is a patch with one output-only proto field added. The full write-up is
[RELEASES/v0.11.7.md](RELEASES/v0.11.7.md).

### Fixed

- A stored design keeps its `design.yaml`'s `flatten_hierarchy`, whether pushed, uploaded, added
  or linked, and a bootstrap design entry takes it too (issue 1887). `agni check --remote` and
  `agni review --remote` print the top-cell note, as a local run does.
- A checklist item file may carry the team's own frontmatter fields, such as `owner:` or
  `last_triaged:`, and the review ignores them (issue 1888). A field that looks like a typo of a
  known one, such as `rul:`, still fails and names the field it meant. Items within an area run in
  the natural order of their ids, so `16` comes before `100`.
- A bootstrap no longer reports the companions that a link of a declared entry followed, and
  `prune: true` no longer deletes them (issue 1890). The server records the entry on each companion
  in the new output-only `ArtifactSource.companion_of`. A companion linked by v0.11.5 or v0.11.6
  gets it on the next start, link or sync.

## [0.11.6] - 2026-11-24

`agni login --with local` signs a local account in from a terminal, through a JSON answer from
`/signin/local` (PR 1886). The enterprise compose bundle (`AGNI_LOCAL_ACCOUNTS`) and the Helm chart
(`localAccounts`) turn local accounts on. It is a patch with no change to an exported Go API or a
proto field. The full write-up is [RELEASES/v0.11.6.md](RELEASES/v0.11.6.md).

## [0.11.5] - 2026-11-24

`agni serve --local-accounts` signs people in with a username and password that `agni users` keeps
in `--store` (PR 1878). A GitHub repo past the mount cap mounts lazily, and `--mount-max-bytes` and
`--mount-max-files` set the cap (PR 1881). Linking a declared entry links its companions (PR 1876).
`make exercise-formats` runs every format's oracle in one table (PR 1874), and user-facing strings
lost their last em-dashes (PR 1882). goapplib moves to v0.7.37 (PR 1885). It is a patch with no
change to an exported Go API or a proto field. The full write-up is
[RELEASES/v0.11.5.md](RELEASES/v0.11.5.md).

## [0.11.4] - 2026-11-23

A pack linked to a folder that also holds boards reads what `packs push` sends, so the boards no
longer push it past the mount's size limit, and a board edit beside it leaves the pack unchanged on
sync (PR 1872, issue 1871). servicekit v0.2.6 takes `gorilla/websocket` to the commit that fixes
GO-2026-6278 (issue 1868). `service.PackImporter` now takes a lister, and `projects.PackFromFolder`
is the drop-in. The full write-up is [RELEASES/v0.11.4.md](RELEASES/v0.11.4.md).

## [0.11.3] - 2026-11-23

`agni serve` waits for its background work before it exits, so a stop never leaves a store write
half-done (PR 1870, issues 1867 and 1869). That covers a poll pass or webhook sync, the bootstrap
retries, the token prune, Graph renewals and the uploads and records sweeps. It is a patch with no
change to an exported Go API or a proto. The full write-up is
[RELEASES/v0.11.3.md](RELEASES/v0.11.3.md).

## [0.11.2] - 2026-11-23

`agni serve --bootstrap` declares the connections, mounts, packs, designs and projects a server
holds, and makes them at every start (PR 1852). `agni serve --config` reads serve's flags from YAML,
and the chart passes that file alone (PR 1856). A stored design keeps the companions, entry and intent its
folder's `design.yaml` declares, whether it was pushed, added or linked, as `agni check <folder>`
reads them (PRs 1855, 1859, 1863 and 1866). `agni designs add` keeps every board it can, and a second run can skip
or update (PR 1865). It is a patch with no change to an existing Go API, and the protos only gain
fields. The full write-up is [RELEASES/v0.11.2.md](RELEASES/v0.11.2.md).

## [0.11.1] - 2026-11-23

v0.11.0's release failed before it published agnids, the chart and the GitHub Release. agnids
exited at start, trying to create its `--store` folder as a user that can't, and kind couldn't load
the multi-platform agni image (PR 1848, issue 1847). agnids now opens the store without making the
folder, and the release's kind pulls the image from GHCR. CI's scan reads the whole history (PR
1849). It is a patch with no change to an existing Go API. Coming from v0.10.x, read v0.11.0's
Breaking section first. The full write-up is [RELEASES/v0.11.1.md](RELEASES/v0.11.1.md).

## [0.11.0] - 2026-11-23

A team can run agni inside its own network, against its own GitHub Enterprise Server. Each release
ships a compose bundle and a Helm chart (PRs 1832 and 1837), and both sign people in through a GitHub
App or an OpenID Connect provider (PR 1842). The guide `guide/deploying/` walks an admin through it
(PR 1843). The store takes sqlite, postgres or Datastore, and two servers can share one (PRs 1822 and
1825). Uploads can sit in an S3 or Cloud Storage bucket (PR 1834), and a design can link from an S3,
Cloud Storage or SharePoint folder (PR 1831). A pack follows a branch of a repo (PR 1819), and a
checklist can be a folder of item files (PRs 1835 and 1839). It is a minor release. Four exported
interfaces and methods in `service` and `mountset` change shape, and the Breaking section has a
migration line for each. The full write-up is [RELEASES/v0.11.0.md](RELEASES/v0.11.0.md).

## [0.10.0] - 2026-11-21

A design linked from a private GitHub repo opens only for the people who can read the repo. A person
signs in with GitHub, keeps their token as their own connection, and every read checks it, in agni
serve and in agnids (PRs 1771, 1779 and 1791). A linked design reads at any tag or commit, follows its
branch by push webhook or poll, and keeps a report per revision (PRs 1773, 1777 and 1783). The designs
page links a design from a mount (PR 1782), and agni builds on Go 1.27.4 (PR 1793). It is a minor
release with no change to an existing API. The full write-up is [RELEASES/v0.10.0.md](RELEASES/v0.10.0.md).

## [0.9.1] - 2026-11-19

The agnids image starts again, so both images publish (PR 1768, issue 1767). v0.9.0's agnids image
exited at start, and v0.9.0 got no GitHub Release. oneauth moves to v0.3.9 (PR 1769). Coming from
v0.8.x, read v0.9.0's Breaking section first. Full notes in `RELEASES/v0.9.1.md`.

## [0.9.0] - 2026-11-19

A server keeps designs. A person uploads a board, or adds one from a mounted folder, and each design
holds artifacts and keeps reports checked against packs of rules (PRs 1702 to 1757). The viewer has
pages for designs, projects, packs and reports (PRs 1721, 1751 and 1752). A runtime mount snapshots
a GitHub repo, private ones through a connection, and an artifact links to a mount at a ref and
follows a branch (PRs 1750, 1754, 1758 and 1764). `agni serve` and `agnids` ask every caller for a
token and serve TLS, and every client trusts a team's own CA (PR 1766). Each part draws as its own 3D
model (PRs 1690 and 1700). It is a minor release. **Breaking:** `DesignService` is now
`DesignViewService` and `GetDesign` is `GetSummary` (PR 1707). A revision is a design of its own in
a series (PR 1703). `--store` and `--uploads` replace `--state-dir` and `--review-store` (PR 1741).
A folder in a mount makes no design (PR 1755). The `mounts` package is `mountset` and `artifact.URI`
is goapplib's `mounts.URI` (PR 1762). The full write-up is [RELEASES/v0.9.0.md](RELEASES/v0.9.0.md).

## [0.8.0] - 2026-11-17

A board opens in 3D the way its maker's tool shows it. Each part stands at its real height and
outline, KiCad's from the part's STEP model (PR 1681) and Altium's, Allegro's and ODB++'s from the
file (PRs 1658, 1666, 1667 and 1671). Altium and Allegro boards read their layer stacks (PRs 1661,
1662 and 1675). The stack view gains a Board look, cut holes, barrels and text (PRs 1655, 1659 and
1673), and the board view measures in millimetres (PR 1682). Clients for TypeScript, Rust, Java and
C++ ship (PRs 1646 to 1649), and `agni serve` speaks gRPC beside Connect (PR 1640). It is a minor
release. **Breaking:** `ir.Design.stackup` and its messages are removed, and the stack lives in
`BoardGeometry.stackup` (PR 1678). A KiCad pad with only paste or mask layers is no longer a pad
(PR 1680). The full write-up is [RELEASES/v0.8.0.md](RELEASES/v0.8.0.md).

## [0.7.0] - 2026-11-16

The board view follows a selection to its side and copper, and steps back, forward and across the
sheets that draw it (PRs 1596 and 1599). It shows the layer stack, each layer's thickness and an
exploded stack view, and says how well the schematic and board agree (PRs 1602, 1605, 1606 and
1608). Archives of every common kind read as folders (PR 1610), each release carries Windows zips
(PR 1623), and `make try` plays, hands over and records a demo journey (PRs 1619 to 1622). It is a
minor release. **Breaking:** `fshost.ExpandZips` is now `ExpandArchives`, and `odb.FromArchive` and
`odb.IsArchiveJob` are removed, since archives read as folders everywhere (PR 1610). `make
demo-video` is now `make try HEADED=0`. The full write-up is
[RELEASES/v0.7.0.md](RELEASES/v0.7.0.md).

## [0.6.20] - 2026-11-13

A cold browser-engine open of Jetson's board takes about 1.3 s rather than 2.3 s. `agni serve` builds a
design's seed as soon as a request names it, and a seeded load that opens on the board skips reading
the board again (PR 1585, issue 1572). It is a patch with no API changes. The full write-up is
[RELEASES/v0.6.20.md](RELEASES/v0.6.20.md).

## [0.6.19] - 2026-11-13

A WebGL frame draws in runs of one group, so Jetson's board takes 1,239 draw calls at most rather
than 36,636, with the same pixels (PR 1584, part of issue 1484). A checkout's own viewer wins over a
configured `web_dir` (PR 1582). It is a patch with no API changes. The full write-up is
[RELEASES/v0.6.19.md](RELEASES/v0.6.19.md).

## [0.6.18] - 2026-11-13

A part clicked in a walk's net row opens a sheet that draws it, rather than the net's first sheet
(PR 1581, issue 1580). A third demo video follows a signal outwards from a part on Jetson (PR
1579). It is a patch with no API changes. The full write-up is
[RELEASES/v0.6.18.md](RELEASES/v0.6.18.md).

## [0.6.17] - 2026-11-13

A lit pin on a schematic draws as a dot in WebGL, the size SVG draws it, so a walk's start pins
show in the default renderer (PR 1577, issue 1576). It is a patch with no API changes. The full
write-up is [RELEASES/v0.6.17.md](RELEASES/v0.6.17.md).

## [0.6.16] - 2026-11-13

A walk from a part marks the pins its first hop leaves by, rather than boxing the part (PR 1575).
The docsite's Demo link opens the demo, and the About the demo page is gone (PR 1574). It is a
patch with no API changes. The full write-up is [RELEASES/v0.6.16.md](RELEASES/v0.6.16.md).

## [0.6.15] - 2026-11-12

`agni serve` on macOS raises each request's thread to user-initiated QoS, so a cold parse of the
Jetson board came back fast 60 times in 60 rather than 27 (PR 1570, issue 1534). The browser suite
runs as ten CI shards (PR 1571). It is a patch with no API changes. The full write-up is
[RELEASES/v0.6.15.md](RELEASES/v0.6.15.md).

## [0.6.14] - 2026-11-12

A walk lights no net it stopped on, so a ground or a rail no longer fills a board in grey, and the
Trace tab still says where the walk stopped (PR 1567, issue 1562). The docsite's front page plays the
compare-revisions walkthrough first (PR 1565). It is a patch with no API changes. The full write-up
is [RELEASES/v0.6.14.md](RELEASES/v0.6.14.md).

## [0.6.13] - 2026-11-12

agni compares two real revisions of Antmicro's Jetson baseboard, revs 1.1.2 and 1.1.3 against
rev 1.1.0, and reads KiCad 10 schematics, whose bus aliases and hidden fields moved (PRs 1561, 1563
and 1564). A comparison opens with the Changes list beside the drawings, and a net clicked there goes
to a sheet that draws it. `make demo-video JOURNEY=compare-revisions` records a walk through one
change of each kind. It is a patch with no API changes. The full write-up is
[RELEASES/v0.6.13.md](RELEASES/v0.6.13.md).

## [0.6.12] - 2026-11-12

The last tickets of the demo mission (issue 1442). The viewer's dock moves onto goapplib's
`tsappkit-dock`, so Sheets, Checks and Review open as drawers and the drawing gets most of the window
(PR 1555). ⌘/Ctrl+G shows Sheets and ⌘/Ctrl+Shift+F focuses the query box. The dock keeps its sizes
across visits, and a drawer left open comes back closed (PR 1556). The README and the docsite's front
page play the find-a-part walkthrough (PR 1554). It is a patch with no API changes. The full write-up
is [RELEASES/v0.6.12.md](RELEASES/v0.6.12.md).

## [0.6.11] - 2026-11-12

Most of the demo mission (issue 1442). On Jetson's board beside its schematic, a subject clicked in
Query, Tables or Checks opens its sheet and glides to it (PRs 1544 and 1552), a lit net repaints its
copper on the board (PR 1550), and a trace lights its route on the board too (PR 1553). The Trace
panel offers only the end pins a trace can reach, and `agni trace --reachable` lists them (PR 1548).
`make demo-video JOURNEY=find-a-part` records a demo journey as a 1080p mp4 (PR 1547). It is a
patch, and `DesignService` gains a method. The full write-up is
[RELEASES/v0.6.11.md](RELEASES/v0.6.11.md).

## [0.6.10] - 2026-11-11

Both board-open reload targets pass (issue 1499). On Jetson a server reload draws in 306 ms and a
browser-engine reload in 377 ms. A packed sheet sends its keys and labels as columns (PR 1538), and
the canvas paints copper before it lays out text (PR 1533). A selected part frames with an opaque
outline, and a board view opens in WebGL on a hardware GPU (PR 1537). `tools/coldparse` times a
fresh server's first parse (PR 1535). The generated `geom.PackedSheet` no longer has `Keys` or
`Labels`, and Go code reads them with `render.PackedKeys` and `render.PackedLabels`. The full
write-up is [RELEASES/v0.6.10.md](RELEASES/v0.6.10.md).

## [0.6.9] - 2026-11-11

A board opens faster in the browser (issue 1499). On Jetson a server reload draws in 302 ms, a
browser-engine reload in 491 ms and a first browser-engine visit in 1.9 s. A page opens in WebGL on
a hardware GPU (PR 1505), a board draws before the schematic (PR 1511), the viewer speaks binary
Connect (PR 1516), and the packed board is kept in the cache (PR 1523). A browser worker restores a
stored board by the listed hashes (PR 1520), and `agni serve` seeds a first visit's store (PR 1530).
A checklist item can take its answer from another tool's report (PR 1496). It is a patch, with no
change to an existing Go API. The full write-up is [RELEASES/v0.6.9.md](RELEASES/v0.6.9.md).

## [0.6.8] - 2026-11-10

A board view beside the schematic stays on the board when the board does not place a part, lights
a walk, and parks as an image while idle (PR 1488). A WebGL view draws only when what it shows
changes (PR 1483). A board opens with its fab layers hidden, and WebGL draws outlines at their width
(PR 1487). `?timing` logs a draw profile per burst of pan and zoom (PR 1485). It is a patch, with no
Go API change. The full write-up is [RELEASES/v0.6.8.md](RELEASES/v0.6.8.md).

## [0.6.7] - 2026-11-10

A sheet view shows its own loader while it draws, and WebGL frames each placement of a ref-des on
its own (PR 1478). `PrimitiveKey` gains `placement`. It is a patch, with no Go API change. The full
write-up is [RELEASES/v0.6.7.md](RELEASES/v0.6.7.md).

## [0.6.6] - 2026-11-10

Every board layer draws in KiCad's colour (PR 1476). Each side's silkscreen, fab and courtyard has a
colour of its own, and an inner copper layer takes KiCad's colour for its number. `render.Style`
renames its silk and fab fields. The full write-up is [RELEASES/v0.6.6.md](RELEASES/v0.6.6.md).

## [0.6.5] - 2026-11-10

KiCad text draws where KiCad draws it. A KiCad 6 or 7 sheet hides its hidden fields (PR 1473). Board
text keeps its line breaks, starts and ends where KiCad's does, and footprint user text and logos
draw (PR 1475). Command-F opens Find by name, and a board view's flips show as toggles (PR 1474). It
is a patch, with no Go API change. The full write-up is [RELEASES/v0.6.5.md](RELEASES/v0.6.5.md).

## [0.6.4] - 2026-11-09

jaala moves to v0.1.101 (PR 1471). A query naming a value that no rule writes now answers nothing
rather than failing. `make odb-oracle` passes again. It is a patch, with no Go API change. The full
write-up is [RELEASES/v0.6.4.md](RELEASES/v0.6.4.md).

## [0.6.3] - 2026-11-09

A board with no drawn schematic opens as the board alone, and every locate answer names the board
(PR 1468). One WebGL checkbox picks the renderer, and Native shows only where it is offered (PR
1470). jaala moves to v0.1.99 and mcpkit to v0.8.20 (PR 1467). It is a patch, with no Go API change.
The full write-up is [RELEASES/v0.6.3.md](RELEASES/v0.6.3.md).

## [0.6.2] - 2026-11-09

A board view beside the schematic draws in WebGL (PR 1461), and so does the visual diff, with
removed parts shown as ghosts (PR 1465). Zones fill in WebGL as a translucent wash, and SVG and
WebGL size the title block alike (PR 1463). A click on a KiCad bus selects it in either renderer
(PR 1462). It is a patch, with added proto fields and no Go API change. The full write-up is
[RELEASES/v0.6.2.md](RELEASES/v0.6.2.md).

## [0.6.1] - 2026-11-09

A walk outwards from a part asks where a line goes next, to a pin, its pull-up or the rail (PR
1422, 1427), and the viewer walks hop by hop (PR 1420). The WebGL canvas picks, box-selects and
lights findings as SVG does (PR 1444, 1448, 1451, 1457), and its button is back (PR 1455). A board
view beside the canvas keeps its own layer list (PR 1453) and answers a click in about a second on
Jetson (PR 1452). Allegro boards read pin names, constraint sets and declared pairs (PR 1431, 1433,
1438), and Capture net names match its netlist (PR 1429). Eight Dependabot alerts are cleared (PR
1460). A patch by choice, it adds rpcs and fields, and four Go API changes can break an implementer
of agni's interfaces. The full write-up is [RELEASES/v0.6.1.md](RELEASES/v0.6.1.md).

## [0.6.0] - 2026-11-05

agni reads OrCAD Capture designs, a `.DSN` and every block it keeps in a file of its own, flattened
under the designators its board carries (PR 1405), and draws their pages (PR 1412). So a Capture
schematic opens beside its Allegro board with no export step. Each board layer shows and hides
(PR 1402, 1403), each copper layer keeps its own pad shape (PR 1408), and filled copper reads as
copper under its net (PR 1411, 1414). `agni walk` walks outwards from a part hop by hop (PR 1409).
Nothing breaks. The full write-up is [RELEASES/v0.6.0.md](RELEASES/v0.6.0.md).

## [0.5.0] - 2026-11-05

agni opens Altium Designer `.PcbDoc` boards (PR 1391) and Cadence Allegro 16.6 and 17.2 `.brd` boards
(PR 1365, 1394) with no export step, and reads ODB++X (PR 1379). It also cross-probes between a
schematic and its board. A sheet opens beside the canvas, a pick on one is found on the others
(PR 1364, 1375), and a board view turns and flips to match the board on the bench (PR 1378). An
undeclared board attaches from the Sheets panel and saves to `design.yaml` (PR 1395, 1398). KiCad
schematics and board text draw much closer to kicad-cli (PR 1345, 1348, 1363, 1387, 1390). Nothing
breaks. The full write-up is [RELEASES/v0.5.0.md](RELEASES/v0.5.0.md).

## [0.4.0] - 2026-11-02

How agni reads a board's names is now one lexicon a person can see and change. `agni lexicon` and a
viewer panel list it, explain why a net has its roles, and dry-run a convention with `--try` (PR
1269, 1273, 1276, 1287, 1288, 1289). The release also adds an ODB++ reader (PR 1262, 1271), reads
KiCad 6 and 7 files (PR 1235), and drafts a pin map with `agni pinmap` (PR 1259). It fixes KiCad
board placement, arcs and text (PR 1271, 1274, 1280). Five exported `core/check` and
`core/classify` functions moved onto the model, which is why this is a minor release. The full
write-up, with each migration, is [RELEASES/v0.4.0.md](RELEASES/v0.4.0.md).

## [0.3.15] - 2026-10-30

EDIF designs locate on their schematic. A part an export renumbered through `instanceBackAnnotate`
is keyed by its new designator in both reads (PR 1229), EDIF net findings carry the sheets their net
is drawn on (PR 1232), and a schematic that fails to read answers the new
`LOCATE_REASON_SCHEMATIC_UNREADABLE` with a CLI warning rather than calling every part undrawn
(PR 1232).  The full write-up is [RELEASES/v0.3.15.md](RELEASES/v0.3.15.md).

## [0.3.14] - 2026-10-30

The first release with prebuilt binaries attached, since v0.3.13's release job failed on a
smoke-script bug after building them (PR 1231). The gate now builds and smoke-tests the host
platform's tarball on every pull request.  The full write-up is
[RELEASES/v0.3.14.md](RELEASES/v0.3.14.md).

## [0.3.13] - 2026-10-30

Each release attaches a prebuilt `agni` for macOS and Linux on arm64 and amd64 that carries the
browser viewer, and a `go install` build downloads the viewer from its release on first use, so
`agni open` works outside a checkout (PR 1226). `agni open` on a board with no project above it
reaches the viewer again, its minted mount now named `files` rather than `local` (PR 1226). The
README and docsite home lead with what agni catches, and shared links show a card (PR 1205).  The
full write-up is [RELEASES/v0.3.13.md](RELEASES/v0.3.13.md).

## [0.3.12] - 2026-10-27

A pin-mux table kept as its own file merges into the part's published spec with `agnids merge-mux`,
so the pin map's function checks can read it (PR 1201). The Python client is published to PyPI as
`agni-eda` with each release (PR 1204).  The full write-up is
[RELEASES/v0.3.12.md](RELEASES/v0.3.12.md).

## [0.3.11] - 2026-10-26

A design intent's IO map is laid out one row per declared pin, beside the netlist and the functions
the part's datasheet lists for it (PRs 1192, 1195). The check report can carry the project's query
sets (PR 1199), and `agni trial` counts the pin map for a clean-room run (PR 1198). `trace` takes a
pin's functional name, and EDIF ports numbered only on their cell now connect (PR 1197). A
TypeScript or Python client imports `OverlayConfig` from `config` rather than `checks`.  The full
write-up is [RELEASES/v0.3.11.md](RELEASES/v0.3.11.md).

## [0.3.10] - 2026-10-26

A reader's question from a viewer tab reaches a Claude Code session as a turn of its own, through
SEP-3415 room events and mcpkit's `rooms-channel` (PR 1187). A Review finding opens onto the facts
that make it hold, and the MCP `query` text carries them (PR 1185). The stateless MCP wire now
behaves as the session wire does (PRs 1181, 1187).  The full write-up is
[RELEASES/v0.3.10.md](RELEASES/v0.3.10.md).

## [0.3.9] - 2026-10-25

An agent drives the viewer tabs a reader has open, and a reader asks it questions from the tab, under
`agni serve --mcp --viewer-rooms` (PRs 1174, 1175). `?tour=review` starts a guided review tour of the
viewer that the reader takes themselves, and `make exercise-browser-review` runs as that tour (PRs
1177, 1179).  The full write-up is [RELEASES/v0.3.9.md](RELEASES/v0.3.9.md).

## [0.3.8] - 2026-10-22

Shift-drag selects an area of a sheet and asks about everything in it (PR 1171). Another page, a
saved report or an MCP answer moves an open viewer without reloading it (PRs 1158, 1168). Query rows
show how they were derived (PR 1164), and a design declares a pull-up reach per net (PR 1163).  The
full write-up is [RELEASES/v0.3.8.md](RELEASES/v0.3.8.md).

## [0.3.7] - 2026-10-22

Every page of a hierarchical EDIF export gets its own sheet id and name, and the viewer's Sheets dock
nests sheets under their parents, names a shared sheet name by its path and explains its count pills
(PR 1145).  The full write-up is [RELEASES/v0.3.7.md](RELEASES/v0.3.7.md).

## [0.3.6] - 2026-10-22

`project.yaml` and `design.yaml` share one schema in which every tier a run reads is named, and a
design names its project with `extends`, so a board can carry its own convention or checklist and a
moved tier folder fails the load rather than vanishing (PR 1139).  The relation picker drills module
by module (PR 1131), trace endpoints are picked from the design and each rule links to its page
(PR 1135), and the analysis panels say what they mean (PR 1134).  Every existing descriptor must be
migrated, listed under Breaking with the steps.  The full write-up is
[RELEASES/v0.3.6.md](RELEASES/v0.3.6.md).

## [0.3.5] - 2026-10-22

A value a library writes as its part name (`R_10k_0402`) is read, so every passive on the Jetson
baseboard has one and a strap band that passed unchecked is judged (PR 1128).  A failed check run or
rule catalog says so in the viewer (PR 1129), and a diff has a viewer link, `?against=`, which
`agni diff --server` prints and the MCP `diff` tool returns (PR 1130).  `report.DesignURL` is removed
and the MCP `diff` answer's `links` becomes `link`, both listed under Breaking with migrations.  The
full write-up is [RELEASES/v0.3.5.md](RELEASES/v0.3.5.md).

## [0.3.4] - 2026-10-22

agni serves its analysis over MCP, from `agni serve --mcp` and `agni mcp` (PR 1122), and
`make exercise-mcp-ask` checks five review questions through an MCP client against the CLI's answers
(PR 1127).  A query variable can be bound to a list, and a rule name the catalog lacks is refused
rather than run as nothing, both listed under Breaking with migrations.  The full write-up is
[RELEASES/v0.3.4.md](RELEASES/v0.3.4.md).

## [0.3.3] - 2026-10-20

agni moves to jaala v0.1.85, where a comparison against a constant binds its variable and a goal
column can be a constant, with answers unchanged, and the README names what has shipped since it was
written (PR 1111).  The full write-up is [RELEASES/v0.3.3.md](RELEASES/v0.3.3.md).

## [0.3.2] - 2026-10-20

A hierarchical EDIF netlist can be read whole, from `--flatten-hierarchy`, `Snapshot.flatten_hierarchy`,
a design's `design.yaml` or the viewer's Read every block (PRs 1101, 1106, 1109).  KiCad pin types
tri-state, open-collector and open-emitter are kept, a power net's supply pins need a power source, no
rule judges an unfitted part (PR 1108), a KiCad board read skips undrawn footprint graphics while
parsing (PR 1110), and the security scanners join the gate (PR 1100).  The full write-up is
[RELEASES/v0.3.2.md](RELEASES/v0.3.2.md).

## [0.3.1] - 2026-10-20

v0.3.0 with its release check fixed: the compose smoke asks about a snapshot of the design, and a web
API proto change now runs the images workflow (PR 1084).  It is the release to use.  The full
write-up, v0.3.0's included, is [RELEASES/v0.3.1.md](RELEASES/v0.3.1.md).

## [0.3.0] - 2026-10-20

Every analysis rpc names a snapshot of the design, ingested once, which is why this is a minor
release.  The browser demo reads a design on a Load page first, checks a selected net on its own and
can cancel a run.  No rule credits a do-not-populate part, the seed triage is checked against KiCad's
own ERC and DRC, and agni moves to jaala v0.1.84, whose `list` answers JSON.  The full write-up is
[RELEASES/v0.3.0.md](RELEASES/v0.3.0.md).

## [0.2.5] - 2026-10-18

The browser engine collects between requests rather than beside them, so Jetson's first Run checks
on the deployed demo went from 11.5 s to 4.6 s (agni issue 1010).  The public-demo exercise reports a
design's load apart from its questions (agni issue 1060), and agni moves to jaala v0.1.69.  The full
write-up is [RELEASES/v0.2.5.md](RELEASES/v0.2.5.md).

## [0.2.4] - 2026-10-16

A compose bundle and `agni trial` for trying a release on your own machine and reporting back
without the design, a `looks wrong?` link per finding, parse-error positions, query links, verdict ids
on findings, checklists scored with no review store, and the hierarchy note on every page.  A failed
request under `--format json` now writes the Connect error.  The full write-up is
[RELEASES/v0.2.4.md](RELEASES/v0.2.4.md).

## [0.2.3] - 2026-10-16

A server keeps each rule's check results with the design's cached model, so a rule already run on
an unchanged design answers without evaluating (agni issue 390).  Findings of one rule that tie on
subject now keep the rule's order.  The full write-up is [RELEASES/v0.2.3.md](RELEASES/v0.2.3.md).

## [0.2.2] - 2026-10-16

The engine in the browser and a static public demo, the datasheet tooling as its own module and
image (`agnids`), project query sets and derived relations, query sets, tables and `--remote`, and a
viewer with a Properties panel, query tabs and saved reports.  Tagged a patch with output changes a
gate may read, as v0.2.1 was.  The full write-up is [RELEASES/v0.2.2.md](RELEASES/v0.2.2.md).

### Changed

- A length is published in metres and shown in millimetres, so a threshold over one writes its unit
  (`?w < 0.2mm`); a bare number is metres (agni issues 1035, 1037).
- Conventions and checklists are sections of `project.yaml`, and intent a section of `design.yaml`;
  the old files are load errors naming where their content goes.
- The datasheet workbench is `agnids`, its own binary, module and image.
- `agni query --set` takes a project set's name as well as a file (agni issue 745).
- In the viewer, a click selects into Properties, and Run checks lights nothing until a finding is
  clicked (agni issues 902, 356).
- **Breaking.** `review --format json` emits protojson of the `Review` the `CreateReview` rpc returns,
  and several designs emit a `ListReviewsResponse`, where both used to be hand-rolled shapes (agni issue
  734).  Items keep `id`, `outcome` and `findings`, spelled as protojson spells them, and gain the whole
  results document.  The counts a gate reads are `summary` on the `Review`, which every review rpc now
  carries.  The multi-design rollup's `total`/`automated`/`per_design` and outcome matrix are gone,
  since each design's `Review` and summary carry the same facts.  `results --format json` on a review
  document emits the same `Review`.

### Added

- `review --checklist -` reads the manifest from stdin, and the Python client's `create_review` works
  over the CLI transport.

## [0.2.1] - 2026-09-08

Full notes: [`RELEASES/v0.2.1.md`](RELEASES/v0.2.1.md).

Tagged as a patch although two new rules change what `check` reports on unchanged input, which would
ordinarily be a minor.  Deliberate, since there are no external consumers yet.

### Added

- `i2c-redundant-pull-up`: an I2C net reaching one rail through more than one resistor.  Parallel
  pull-ups are one smaller resistor, so the bus sinks more current than it was sized for.
- `i2c-pull-up-split-rail`: an I2C net reaching two different rails through its pull-ups, which
  back-feeds whichever supply is down through the bus.
- `examples/dft-coverage`.

### Fixed

- The viewer's default layout opened on the Trace tab, hiding the query surface behind it.  Every
  other dock stack set its opening tab; the query stack did not, and it became a stack in v0.2.0.

## [0.2.0] - 2026-09-07

Full notes: [`RELEASES/v0.2.0.md`](RELEASES/v0.2.0.md).

The first release with notes, covering roughly 300 pull requests since `v0.1.1`.  The engine got much
better at saying what it did: a rule states the set it considered, a passing verdict carries the value
that decided it, and a report links back to its proof.

### Breaking

- `check` exits 2 when a gate trips, matching `review`.
- `Eval` returns a verdict for every subject instead of filtering to failures.  Count outcomes, not
  the slice.
- The part number is a typed IR field (`ir.Component.mpn`, `ir.PartType.mpn`); the canonical-attribute
  convention is deleted.
- `Package.pin_count` removed.  `naming.Config` collapsed into a proto.  `Candidate` and `WorkItem`
  are protos.
- The fact registry is a composed value; reads go through a `*facts.Registry` a caller holds.
- `core/review` no longer knows a query language.  Register a `review.QueryCompiler`.
- `net.nominal_voltage` is rails only; a signal net's level has its own relation.
- `examples/overlay` is `examples/extension`, and `build/overlay.md` is `build/extending.md`.

### Added

- Commands: `agni trace`, `agni open`, `agni params`, `agni emit --format edif`, `agni start`.
- Verdicts: rules state their considered set, passes state the deciding value, subjects can be tuples,
  coverage is on by default, and every verdict format links to its proof or prints why it cannot.
- HTML reports on two axes: `check --format html` is rule-major, `review --format html` is
  question-major.
- Query: five output formats, derived relations, `having` and aggregates, `entity(name, kind)`, search
  mode, walk-from-a-row, and declared argument kinds.
- A root `agni` package that composes the engine and fails at startup on a missing registration seam.
- `service/` moved out of `internal/` as the embedding surface, with `artifact` alongside it.
- Projects and designs are modelled, config resolves through `agni.yaml` and `extends`, and naming an
  entry reads its declared companions.
- Datasheet layer: parameters bind to pins, state pin-to-pin constraints, and carry a verification
  keyed to the revision it checked.
- A Telesis reader.
- Web viewer: landing page, default dock layout, canvas picking, a trace panel with deep links.

### Changed

- Provenance is recorded relative to the design's mount, never the host path.
- A tier the project already composes is not a request, and supersession says so.
- `readDesign` resolves the design's project config for the six commands no service mediates.
- A malformed descriptor is fatal for the design it governs.
- Constraints C21, C25, C26, C28 and C29 landed, C15 retired, and eleven `Verify` blocks became tests.

### Fixed

- KiCad: mirrored symbols at 90 and 270 no longer swap pins onto each other's nets; bus vectors and
  group buses cross sheet boundaries; buses at a sheet pin pair off by bit position; a truncated
  s-expression parse is a failure rather than a small board.
- EDIF emit produces a file a reader other than ours can load.
- Schematic text sizing, font, ref-des placement, pin numbers and multi-line anchoring.
- `i2c-pull-up`, `decoupling-present` and `fet-vdss` scope corrections.

### Dependencies

- `pdfjs-dist` 6.1.200 to 6.2.108; `github.com/gorilla/websocket` 1.5.0 to 1.5.3.

## [0.1.1] - 2026-08-10

Tag-only, no release notes.  Added the GHCR publish workflow so a release tag builds and pushes the
container image, with the tag as the single source of the version stamped into the binary.

## [0.1.0] - 2026-08-10

Tag-only, no release notes.  The first tagged version.

[0.2.1]: https://github.com/panyam/agni/releases/tag/v0.2.1
[0.2.0]: https://github.com/panyam/agni/releases/tag/v0.2.0
[0.1.1]: https://github.com/panyam/agni/releases/tag/v0.1.1
[0.1.0]: https://github.com/panyam/agni/releases/tag/v0.1.0
