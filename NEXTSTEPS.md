# Next steps

The ranked list of what to pick up next, checked in so every checkout sees the same one. Each item
is a pointer, and the reasoning, measurements and plan live on the issue. Anything here is a claim to check
against the tree and the issue before acting on it.

**Keep it short and keep it public.** When an item closes, delete it. When you learn something
durable, put it in `CLAUDE.md`, `DECISIONS.md`, `OUT_OF_SCOPE.md` or the issue rather than here. This repo
is public, so nothing naming a customer, their boards or tools, or a private path belongs in this
file. That material goes in gitignored `HANDOFF*.md` notes.

Last pruned 2026-12-16, at `639117a68`.

## At a glance

- Retriage 2026-12-16: open issues 102 to 83. Older P3 orphans parked under #1806 or a mission's
  Later list, #866 and #1369 closed as done, #1393 unparked at P3, and #374 unblocked (jaala#281 and
  #280 shipped). Bundle neighbouring issues into one PR, validated by a checked-in test. Next bundle
  candidate: #374 + #796 (reach), on #1709, which is not active.
- PR 2710 (639117a68) closed #1761, #864 and #1498: `agni serve` reads through `fshost.Host` over
  `mountset.Table.Served`, `osLoader` is gone, and a design's identity hashes every file in its
  entry's folder. `make -C exercises mounts` and `design-store` fail on main as before it, filed as
  #2712 (P2): a `series-move` lease file in the store, and a report stale after a restart.
- Mission #2276 (MCP sign-in) closed 2026-12-14: `make -C exercises mcp-oauth` passes steps 1 to 5,
  and real Claude Code signed in to a local `agni serve --mcp` for step 6. It signs in with a client
  ID metadata document, which the exercise doesn't cover (#2540). #2521 moved to #1806.
- **#2162, nodes**. Its one ticket, #2168, is P3 for now. Design doc PR 2169 merged at
  `c00270983`, and #2168 stays open.
- **#1611, markup** (8 of 14, active). PR 2685 (3213fb1e0) closed #1615 and #1614: resolving and
  hiding marks, and a link per mark that opens the design at it. `make -C exercises markup` passes
  at 3213fb1e0, and with `WALK_DESIGN=jetson` at the PR's d143bcdff. Only the #2398 steps still
  wait. Next ready is #2174, then #2398. #1615's export clause moved to #2174. #2703 is the
  golden-test trap the Jetson walk sets. #2512 carries marks into the browser engine, and the
  demokit example for marks waits on the viewer work.
- **#1711, datasheets** (19 of 24, active). PR 2686 (03f718d0b) closed #290 and #2614, and PR 2694
  (d7a9378c9) closed #762 and made the HTML verdict report print each verdict's citations.
  `make -C exercises datasheets` passes whole at d7a9378c9, and `KEEP=1` leaves its servers up for a
  demo. Next ready: #1212 (P3). #2640 keeps three deploy items, labelled waiting.
- PR 2594 (b649ec72f) closed #2591: `component.sheet`, `net.sheet` and `pin.sheet` in a lazy
  drawing tier, read from LocateSubjects' sheet index and attached per query, and
  `board.mount_layer`. PR 2602 (2c83c6f37) closed #2598: `board.part_layer` and
  `board.pin_layer`, expanded at query time from the board's parts with no repack.
- PR 2600 (52b9d8f6e) closed #2599: a mounted folder's project applies the rule sets linked from
  that folder, push files a new series in the project its project.yaml declares, refuses a new series
  into a project that doesn't apply the rule set and warns on such an append. `agni designs add` is
  #2603, closed by PR 2606 (f880cf85c). v0.19.5 released with all of it.
- Mission #2505 (shared datasheet corpus) closed 2026-12-15: `make -C exercises corpus` passes 26
  of 26 at e9ab4c91f, after PR 2675 closed #2542. PR 2689 (fcee5a286) closed #2684: `agni serve`
  relays a datasheet service URL its project names to the browser engine. PR 2698 (90bf528c1)
  closed #2696: `/specs-relay?design=` relays a URL a design names in its own config. Datasheets in `ReadConfig` and the browser side of
  #2637 are raised on #2637.
- **#2637, libraries** (11 of 14, active). PR 2687 (046ca7d2) closed #2677 and #2678: a lexicon, a
  BOM mapping and a part list are each a resource with drafts. A project, a design and a request
  name what a read uses in a `ReadConfig` and a `CheckConfig`, and reports record each at its
  version. `agni config push`, `agni projects config` and `agni designs config` write and set them,
  and each kind has a page. `make -C exercises libraries` passes 38 of 38 at 046ca7d2. #2683 and
  #2648 are closed. PR 2711 (branch `libraries/remove-2692`, open) carries #2692, #2679 and #456:
  libraries are gone, a server converts stored ones at start and logs what it could not carry over,
  `lexicons/default` holds the built-in vocabulary, `agni config reset-lexicon` writes a draft of it,
  and serve takes no conventions, profiles or default libraries. `RELEASES/v0.20.0.md` says what
  changes for an existing install. `buf.yaml` ignores the library section protos' move until a tag
  no longer ships `library_sections.proto`; v0.19.9 still does.
- PR 2688 (90830fd4e) closed #2657 and #2641. OrCAD and Telesis list a placeholder such as `R?` as
  unannotated, and docsite's `TestRPCTableMatchesTheProtos` holds the rpc table on
  `web-services.md` to the webapi protos.
- **#2544, PR CI time** (P1, open). PR 2548 (df1fbf504) did step 1: a PR run picks its jobs and Go
  packages with ciaffected (panyam/devloop, pinned by `CIAFFECTED_VERSION` in the Makefile) from
  `ci/affected.yaml`, and batches and main run everything. PR 2545 (cf601e418) did step 2, the Go
  cache split. Next: time a narrow PR from push to result against the 3-minute target, then decide
  on step 3 (local PR CI through devci). PR 2623 (45318ba58) took `docsite/**` and `deploy/**` off
  the stores group, so a docs PR skips it.
- **Docs readability pass** (no mission). Merged: PR 2618 (code blocks scroll past ~25 lines), 2619
  (querying), 2620 (naming conventions), 2623 (ten guide pages), 2632 (running-the-server split into four
  pages, 19k to 13k words), 2635 (`reference/cli/` generated from the help; `cli-reference.md`
  17k to 2k words), 2642, 2658 and 2661 (the whole architecture section, 133k to 78k words, 109 figures),
  2667 (the build section, 41k to 31k words, 40 figures), 2669 (the learn chapters, 22k to 17k
  words, 33 figures), each shorter with figures. Next: the tutorials section, then `make
  docs-deploy`. The live site was built at df8dc3c12, before PR 2661, and a push to main deploys
  nothing; the user is holding the deploy until the tutorials wave merges. Run `figures.spec.ts` on each wave's figures (PR 2668). A wave keeps `<details>` text whole
  (DECISIONS.md).
- **The docsite deploys on a release or `make docs-deploy`.** Runs from 2026-12-11 to 12-15 were
  cancelled on gitlab.com 429s (#2625). PR 2626 (97250d01e) fixed it with agni-samples v0.1.27's
  `kicad-models` tarball, and the 2026-12-15 `make docs-deploy` run passed. The 2026-12-15 deploy
  after PR 2635 put the CLI reference and server pages live. Cloudflare Pages and R2 are #2624, and CDN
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
  PR 2616's CI fix for the canvas bar, are in v0.19.6.
- Serve-only replicas (kind demo): PRs 2622, 2629 and 2630 (#2621, #2627, #2628) are in v0.19.7.
  PR 2690 (cdc84fa92) closed #2631: every client reads `PartsUnprepared`, and the wire fixtures
  replay a `--role serve` refusal. PR 2698 (90bf528c1) closed #2691 and #2704: the multi-replica
  exercise's last step prepares a refused revision through ingest on kind, and a served file in a
  `--mount-root` or GitHub mount is named by its path in the mount (`mountset.Table.Rel`).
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
  ci-actions v0.1.6.** v0.19.7 is the latest release.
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
