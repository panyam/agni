# Next steps

The ranked list of what to pick up next, checked in so every checkout sees the same one. Each item
is a pointer, and the reasoning, measurements and plan live on the issue. Anything here is a claim to check
against the tree and the issue before acting on it.

**Keep it short and keep it public.** When an item closes, delete it. When you learn something
durable, put it in `CLAUDE.md`, `DECISIONS.md`, `OUT_OF_SCOPE.md` or the issue rather than here. This repo
is public, so nothing naming a customer, their boards or tools, or a private path belongs in this
file. That material goes in gitignored `HANDOFF*.md` notes.

Last pruned 2026-12-15, at `45318ba58`.

## At a glance

- Mission #2276 (MCP sign-in) closed 2026-12-14: `make -C exercises mcp-oauth` passes steps 1 to 5,
  and real Claude Code signed in to a local `agni serve --mcp` for step 6. It signs in with a client
  ID metadata document, which the exercise doesn't cover (#2540). #2521 moved to #1806.
- **#2162, nodes**. Its one ticket, #2168, is P3 for now. Design doc PR 2169 merged at
  `c00270983`, and #2168 stays open.
- **#1611, markup** (5 of 12, active). PR 2511 (ab208f6) closed #1594 and #1616: marks, the
  Marks panel, and `agni open` keeping them in a per-user folder. `make -C exercises markup` works
  at ab208f6, and its steps left wait on #2398, #1615 and #1614. Next is #1615, then #1614. #2512
  carries marks into the browser engine, and the demokit example for marks waits on the viewer work.
- **#1711, datasheets** (9 of 17, active). PR 2556 (114064fa1) closed #2551 and #2553: a part
  whose maker matches no entry for its part number says so in its needs-data cell, and `agni
  lexicon --makers` prints the `manufacturer` entry that joins the two names. agni's image carries
  `agnids`. The same PR closed #2554 (datasheet pods under a platform chart) and #2555 (EDIF
  back-annotation in the top cell's `viewMap`). PR 2530 (7952c879f) closed #261 and #2531: the
  workbench opens at `/datasheets/resolve/<mpn>/<symbol>`, finds the part's document through the
  listing, proposes cited values, and Accept drafts the row verified, keeping the proposer's method.
  `make -C exercises datasheets` passes whole at `00ca79c5e`: blocked, proposed, accepted and
  published, then judged. It needs `make setup` and `make samples-oracle`.
- **Datasheet upload (#2577, P1, under #2505 and #1711).** PR 2579 (6e2829576) did part 1:
  `agnids datasheets create <pdf>` makes a datasheet (`CreateDatasheet`, id is the PDF's sha256) and
  prints its URL. `agnids push <url> <pdf> --pages A-B` extracts the range with pdf2doc in 20-page
  runs on the laptop and stores one part per page in the shared parts store, one record per page, so
  ranges push in parallel and gaps are normal. `blobrefs` keeps pushed pages and PDFs from both
  sweeps. #2578 closed: PRs 2589, 2592 and 2596 give the workbench a landing page (search, the
  parts boards need data for from agni's `ListDatasheetWork`, create with no upload, a datasheet's
  page with gaps and Upload pages printing the push commands). Next: #2595 (transcribe on a pushed
  datasheet) and #2577 PR 2 (the same Uploader as `agnids serve --role prepare`, not in the chart).
  #2537 closed by PRs 2610 (211c0c6f8) and 2615 (c7449b0fc): the corpus is records in `--store`
  (`datasheet/corpusdb`), `agnids corpus import|export|delete`, and a chart on Postgres keeps it
  there, loading `datasheets.corpus` once with `--import-corpus`. A doc-IR is a part in
  `--answers-store`, never a record. The in-memory doc-IR shard for shared editing is #2617.
- PR 2594 (b649ec72f) closed #2591: `component.sheet`, `net.sheet` and `pin.sheet` in a lazy
  drawing tier, read from LocateSubjects' sheet index and attached per query, and
  `board.mount_layer`. PR 2602 (2c83c6f37) closed #2598: `board.part_layer` and
  `board.pin_layer`, expanded at query time from the board's parts with no repack.
- PR 2600 (52b9d8f6e) closed #2599: a mounted folder's project applies the rule sets linked from
  that folder, push files a new series in the project its project.yaml declares, refuses a new series
  into a project that doesn't apply the rule set and warns on such an append. `agni designs add` is
  #2603, closed by PR 2606 (f880cf85c). v0.19.5 released with all of it.
- **#2505, shared datasheet corpus** (11 of 13, active). PR 2613 (2b32624e7) closed #2612: a rail
  voltage declared in intent reaches `pin-exceeds-abs-max`, and agni-samples 48 declares Jetson's
  `VCC_IN` at 24 V and adds the NTS0102/NTS0104 specs. The corpus exercise passes 25, waits 1
  (#2503's alternates), fails 0 on PR 2615's branch. Left: #2503, #2577 PR 2, #2542. PR 2527 (401dfe96a) closed #2523: agni
  reads datasheet facts only through a datasheet service (`datasheets:`, `agnids` beside `agni`).
  PR 2532 (cb21a7cf6) closed #2534 and #2503's first half: a part's maker is a field, the corpus
  holds an entry per maker, and a part is judged against its maker's entry or each maker's. The
  corpus exercise passed 24, waited 1, failed 0 on it. Next: #2503's second half, approved
  alternates and one source for a part's MPN. PR 2538 (4a6cfedd3) closed #2536: the folder
  readers live in `datasheet/folder`, `agnids index` checks `index.yaml`, a run names the datasheet
  folders it left out, and `datasheets.url` and `--workbench-url` replace the old names. Main's
  browser shards 1 and 5 fail on #2542. The records-store corpus is #2537. PR 2547 (593fa2aca) closed
  #2546: `team-up` keeps its files in `TEAM_DATA/node/blobs` by default through the chart's
  `sharedFiles`, with no SeaweedFS; `TEAM_BLOBS=s3` and the exercises keep the bucket. PR 2550
  (b0e57fbb8) closed #2549: `team-up` records the mode in `state/blobs.mode` and refuses a switch
  that would leave the designs' files behind. Follow-ups are on #2515.
- **#2544, PR CI time** (P1, open). PR 2548 (df1fbf504) did step 1: a PR run picks its jobs and Go
  packages with ciaffected (panyam/devloop, pinned by `CIAFFECTED_VERSION` in the Makefile) from
  `ci/affected.yaml`, and batches and main run everything. PR 2545 (cf601e418) did step 2, the Go
  cache split. Next: time a narrow PR from push to result against the 3-minute target, then decide
  on step 3 (local PR CI through devci). PR 2623 (45318ba58) took `docsite/**` and `deploy/**` off
  the stores group, so a docs PR skips it.
- **Docs readability pass** (no mission). Merged: PR 2618 (code blocks scroll past ~25 lines), 2619
  (querying), 2620 (naming conventions), 2623 (ten guide pages), 2632 (running-the-server split into four
  pages, 19k to 13k words), each shorter with figures. Next: generate `guide/cli-reference.md`
  from the CLI's help, then the architecture, build, learn and tutorial sections in waves.
- **The docsite deploys on a release or `make docs-deploy`.** Runs from 2026-12-11 to 12-15 were
  cancelled on gitlab.com 429s (#2625). PR 2626 (97250d01e) fixed it with agni-samples v0.1.27's
  `kicad-models` tarball, and the 2026-12-15 `make docs-deploy` run passed. PR 2632 is not live
  until the next release or `make docs-deploy`. Cloudflare Pages and R2 are #2624, and CDN
  blobs are panyam/goapplib#361.
- Mission #2409 (properties) closed 2026-12-14: its exercise passes whole at `c9c0c20e3`. #2419,
  #193 and #2500 moved to #1709, #2426 and #2473 to #2399, and #2473's MCP item became #2521 on #2276.
- This run (demo prep): PR 2560 (ac3c36932) closed #2559: `regulator-output-exceeds-abs-max`
  judges only the output row's bound pins and the load pin on the rail, and skips ground. PR 2564
  (1921592ed): `team-up` sets `workbench_url` once the datasheet side is up, and restarts dev pods
  after a rebuild. PR 2565 (5600339d6): a click under Acknowledged selects the finding, and the
  ack form requires a reason, with ack and cancel. PR 2561 (cc396ca48): the chart serves `/mcp` by
  default with no sign-in, MCP links use the public URL, and MCP names a stored design
  `designs/{design}`. OAuth on the chart is deferred, no ticket. PR 2572 (b3d49225f) closed #2566
  and #2567: a comparison reads each stored design by name, so Diff with works on a replicated
  server, and an acknowledgement's reason is optional. PR 2571 (#2568): New forms ask for no id, a
  design list row has View and Details, and a design's page leads with Open in viewer, a revision
  picker and one Add files control. PR 2570 (#2569): the viewer's Open menu lists stored designs, and
  its Files menu sets a schematic, board or netlist and adds a symbol library. PR 2574 (#2573): the
  top bar drops the project bar and the vocabulary's second label. The GitHub import derives a
  design id from the repo and folder, so two same-named repos land in one design.
- Release run: PR 2558 (67f64574b) closed #2557: `designs push` from a folder whose `design.yaml`
  can't be written stores the design and prints a note. PR 2563 (f265d8db9) closed #2562: the
  Datasheets link no longer doubles `/datasheets`, and the chart and enterprise bundle set the
  workbench URL. v0.19.2 tagged at `eff89f212`; its release run passed the compose check and
  published the Helm chart and agnids manifest, which v0.19.0 and v0.19.1 skipped.
  PR 2576 (cec876299): tsappkit 0.8.36 (goapplib PR 360, v0.8.36), whose dock ⋯ menu is three
  rows: Dock, Float, Pop out and Close; an edge picker; and that edge's drawers. Released in v0.19.4.
  PR 2583 (fd23e6fca) closed #2581 and #2582: an EDIF Cell caption that isn't its part's MPN draws
  with an amber ≠ and names the MPN on hover, and Highlight › Caption parts by MPN swaps the text.
  Not yet released.
- This run (libraries, viewer, Windows CI): PR 2611 (a9d3e7439) closed #2607: a project names
  default libraries (`agni projects libraries`, the project page), its designs read under them
  before their own, and a project naming none reads under `agni serve --default-library`. A frozen
  design reads its pins alone. An upload whose `extends:` it left out says so. PR 2609 (ca81c9cd2)
  closed #2608: the canvas bar is one row with the sheet steps at its right, the readout and
  agreement chip sit in a status bar, and the back-annotation and hierarchy notes are toasts that
  close. PR 2605 (490b9d5f7) closed #2585 and #2604: the Windows workflow passes whole. All three, with
  PR 2616's CI fix for the canvas bar, are in v0.19.6. Next, waiting on the user's go: a PR giving the Library page its four parts as
  sections, New and Link behind one New button on the Libraries and Rule sets lists, the projects
  using each, and a new output-only field recording the `project.yaml` a push or upload read it from.
  Whether `Parts` on a cell's view states a part number is still asked on #2584.
- Serve-only replicas (kind demo): PR 2622 (#2621) hides Files on `--role serve`. PR 2629
  (9dea5117d) closed #2627: `Ingest` reads a stored design's entry path as the design by name. PR
  2630 (df913ad9e) closed #2628: a serve pod's unprepared refusal carries `PartsUnprepared`,
  `PrepareSnapshot` goes on to ingest through `--ingest-url` and prepares from the definition, and
  the viewer asks "Prepare it?" and asks again when it is done. Follow-ups (other clients' reader,
  a wire fixture, a kind step) are #2631. The datasheet resolve page's message is on #2595. None of
  these is released; v0.19.6 predates them.
- Earlier (makers, image, chart, EDIF): PR 2556 merged (#2551, #2553, #2554, #2555), and v0.19.1 tagged. Earlier (team): PR 2550 merged (#2549). Earlier (CI): PR 2548 merged (#2544 step 1); devloop v0.8.16 released for ciaffected. Earlier (corpus): PR 2527 merged (#2523); agni-samples 46 and 47 merged, v0.1.25 and v0.1.26 released. Earlier (datasheets): PR 2530 merged (#261, #2531). Earlier: PRs 2517, 2520 and 2522 merged; agni-samples 43, 44 and 45 merged and
  v0.1.23 and v0.1.24 released. The samples fetch now has a stall timeout: #2520's two cold-cache
  CI jobs hung in `curl` until cancelled.
- Earlier run: mission #2191 (viewer, server memory) closed at `16215745`. #2325 and the mission's
  Later lines went to #1806's Later list. The stackup mission #2493 exists and is not active.

## Across threads

- **PR 2449 changed every Go Connect call** (agni 2448). A branch cut before ed219d1 drops `connect.NewRequest(...)` and `.Msg` at its new call sites when it merges main, and a Delete RPC now returns `*emptypb.Empty`. Two PRs can each pass CI and still break main together: #2445 merged after it with one old-style call, and #2447's merge fixed it.
- **The exercises live in `exercises/`**, run as `make -C exercises <name>`. #2287 (P2): `make
  serve`'s `STORE` is `file`, since the design-store exercise's `STORE ?= file` comes first.
- **agni is on goapplib v0.8.36, oneauth v0.4.1, mcpkit v0.8.28, servicekit v0.2.10 and
  ci-actions v0.1.6.** v0.19.6 is the latest release.
- **Parked work lives in each mission's `## Later` list.** Anything that fits no mission is on
  #1806, and `is:closed label:waiting reason:"not planned"` finds the closed waiting issues.
- **Missions not active.** #1709 (rule
  authoring) took #2419, #193 and #2500 from #2409. #2161
  (light server) needs a C7 decision before its ticket 3, since it makes the browser a team
  server's default engine.

## Open, ranked

bulk-cap judges BeagleBone-AI, pc069, OSP and foxbms. On both foxbms boards it fails
`SUPPLY_EXT_2`, an external supply with no capacitor on the board, and nobody has audited that yet.

Later work is #380, #456, #374. The query language roadmap lives on panyam/jaala, and agni tracks
the latest jaala, so a derived question goes in `stdlib/lib` before it becomes a Go relation.

#2142 (P3): the public demo walk fails twice, on a dropped tutorial board whose `extends` names a
project outside the drop. `guide/deploying/` has not been followed by hand on a fresh VM.

`OUT_OF_SCOPE.md` has five rows waiting on a decision about the ledger itself, not on code: the
`core/svg` move, the `.edn` sniffing row (its WS6-008 ticket was wrong), the WS9-035 row (agni
issue 541 half-settled it), the `Witness.Statement` row that asks for a ticket, and the
`agni version` row whose trigger is "never".

## Worth knowing before the next change

- **`reverse-blocking.undecided.kicad_sch` is the only fixture that reaches an inconclusive
  finding.** It is a barrel jack feeding an MCU through a P-FET, and `reverse-blocking-absent` cannot
  decide that circuit from a netlist. input-protection fails it too, since its walk crosses the FET
  (agni 1941). The browser suite mounts it as `conformance=`.
- **`severitySections` in `web/src/findings.ts` has no renderer, on purpose.** It is a parity oracle.
  It pins the client against `GetCheckReport`. It exists to catch drift, and "improving" it would
  hide that drift.
- **Some failures in a fresh worktree are not yours.** `TestCheckWebAssets`, the `datasheet`
  module's `TestCheckWorkbenchAssets` and `exercise-multi-replica`'s step 2 need a built web bundle
  (`cd web && pnpm build`), and `TestSampleBoard*` needs the gitignored samples corpus (`make samples`, or an ABSOLUTE symlink to the main checkout's `tools/samples`, since a relative one resolves from `tools/`). `exercise-multi-replica` also needs `make image kind-up`, and checks for neither. The Glasgow oracle tests also need `tools/samples/remote/kicad-models`, which `make samples-oracle` fetches. `proto-check` needs `protoc-gen-es`, so run `make web-install` first. A symlinked `tools/samples/boards` is not walked by `TestPropertiesReadAsTheModelDoes`, and `make samples-oracle` cannot copy into symlinked sample folders, so clone them with `cp -cR` instead. `-update-verdict-golden` also records the gitignored `examples/jetson-project/boards` copies when they exist, so keep only the lines for your own designs.
- **The two `DesignHash` implementations differ on purpose** (see `OUT_OF_SCOPE.md`). Every caller now
  passes a resolved tier, so unifying them would change nothing a caller can observe.
