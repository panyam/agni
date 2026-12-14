# Next steps

The ranked list of what to pick up next, checked in so every checkout sees the same one. Each item
is a pointer, and the reasoning, measurements and plan live on the issue. Anything here is a claim to check
against the tree and the issue before acting on it.

**Keep it short and keep it public.** When an item closes, delete it. When you learn something
durable, put it in `CLAUDE.md`, `DECISIONS.md`, `OUT_OF_SCOPE.md` or the issue rather than here. This repo
is public, so nothing naming a customer, their boards or tools, or a private path belongs in this
file. That material goes in gitignored `HANDOFF*.md` notes.

Last pruned 2026-12-14, at `cca52df38`.

## At a glance

- **#2276, an MCP client signs in through Entra** (5 of 6). `make -C exercises mcp-oauth` passes
  steps 1 to 5 at `feac4828`. Nothing is ready. Step 6, Claude Code signing in by hand against the
  Azure sandbox, waits on #2275's live run.
- **#2162, nodes**. Its one ticket, #2168, is P3 for now. Design doc PR 2169 waits on six
  questions for the user, the transport first.
- **#1611, markup** (5 of 12, active). PR 2511 (ab208f6) closed #1594 and #1616: marks, the
  Marks panel, and `agni open` keeping them in a per-user folder. `make -C exercises markup` works
  at ab208f6, and its steps left wait on #2398, #1615 and #1614. Next is #1615, then #1614. #2512
  carries marks into the browser engine, and the demokit example for marks waits on the viewer work.
- **#1711, datasheets** (2 of 12, active). A run asks the corpus for what its rules read (PR
  2488), and `ProposeCandidates` offers a cited value from the datasheet's doc-IR (PR 2517, #261's
  first half). #1715 closed: agni-samples v0.1.24 carries RP Micro, an RP2040 board, and pins the
  RP2040 datasheet by URL and sha256, never committed; `make samples-oracle` fetches it. IOVDD is a
  supply alias (PR 2520). #2516's listing merged in PR 2508. The exercise has never run: #2524 (P1)
  builds `make -C exercises datasheets` on RP Micro's RP2040, so it comes first. Then #261's
  workbench half, whose first decision is how a part links to its sheet, since the listing is read-only.
- **#2505, shared datasheet corpus** (5 of 7, active). PR 2508 (cca52df38) closed #2501, #2481,
  #2502, #2504 and #2516: the datasheet service is agnids, read pods `agnids params serve` and the
  workbench over one corpus at a URL; drawings build without it; a listing names a part's sheet.
  `make -C exercises corpus` passed 17, waited 1 (#2503), failed 0 on the merged code with
  agni-samples PR 42's branch. agni-samples v0.1.25 carries `team/corpus/index.yaml` (#46). The
  team install reads a samples checkout, so agni's pin stays at v0.1.24. Next: #2503, then #2523
  (agni reads facts only as a service client). Follow-ups are on #2515.
- Mission #2409 (properties) closed 2026-12-14: its exercise passes whole at `c9c0c20e3`. #2419,
  #193 and #2500 moved to #1709, #2426 and #2473 to #2399, and #2473's MCP item became #2521 on #2276.
- This run (datasheets): PRs 2517, 2520 and 2522 merged; agni-samples 43, 44 and 45 merged and
  v0.1.23 and v0.1.24 released. The samples fetch now has a stall timeout: #2520's two cold-cache
  CI jobs hung in `curl` until cancelled.
- Earlier run: mission #2191 (viewer, server memory) closed at `16215745`. #2325 and the mission's
  Later lines went to #1806's Later list. The stackup mission #2493 exists and is not active.

## Across threads

- **PR 2449 changed every Go Connect call** (agni 2448). A branch cut before ed219d1 drops `connect.NewRequest(...)` and `.Msg` at its new call sites when it merges main, and a Delete RPC now returns `*emptypb.Empty`. Two PRs can each pass CI and still break main together: #2445 merged after it with one old-style call, and #2447's merge fixed it.
- **The exercises live in `exercises/`**, run as `make -C exercises <name>`. #2287 (P2): `make
  serve`'s `STORE` is `file`, since the design-store exercise's `STORE ?= file` comes first.
- **agni is on goapplib v0.8.35, oneauth v0.4.1, mcpkit v0.8.28, servicekit v0.2.10 and
  ci-actions v0.1.6.** v0.18.3 is the latest release.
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
