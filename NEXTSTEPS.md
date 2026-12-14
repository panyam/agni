# Next steps

The ranked list of what to pick up next, checked in so every checkout sees the same one. Each item
is a pointer, and the reasoning, measurements and plan live on the issue. Anything here is a claim to check
against the tree and the issue before acting on it.

**Keep it short and keep it public.** When an item closes, delete it. When you learn something
durable, put it in `CLAUDE.md`, `DECISIONS.md`, `OUT_OF_SCOPE.md` or the issue rather than here. This repo
is public, so nothing naming a customer, their boards or tools, or a private path belongs in this
file. That material goes in gitignored `HANDOFF*.md` notes.

Last pruned 2026-12-14, at `8f05d7574`.

## At a glance

- **#2276, an MCP client signs in through Entra** (5 of 6). `make -C exercises mcp-oauth` passes
  steps 1 to 5 at `feac4828`. Nothing is ready. Step 6, Claude Code signing in by hand against the
  Azure sandbox, waits on #2275's live run.
- **#2191, inspect a board quickly with no more server memory** (52 of 53). The exercise passed
  all 18 rows at `dc7d0faa`, after PR 2513 (#2509) made ingesting a design prepare its parts. Its
  "done when" now holds a board open to v0.15.14 once the design is ingested, and
  `make exercise-board-open` times the ingest on its own row. The one open ticket is #2325, the
  flaky checks. Its memory rows have passed with room since the memory PRs. see-net-names waits on
  its next CI failure, whose message PR 2510 made say why. The wasmengine concurrent-read race
  fails 2 runs in 20 and has no fix yet. Six P3s went to #1806's Later list.
- **#2162, nodes**. Its one ticket, #2168, is P3 for now. Design doc PR 2169 waits on six
  questions for the user, the transport first.
- **#2409, properties** (16 of 22, active). PR 2490 closed #2413, #2421 to #2424 and #2491: typed
  keys, part reads, claim links, pack drafts, the claims section and the Pack panel. Exercise step 6
  fails on main since PR 2488 (#1207) added not-considered rows its baseline lacks, and PR 2514 adds
  them. Step 7 waits on #2425 alone. Next is #2425 (P3), then #2426 and #2473. #2500 holds the Pack
  panel follow-ups.
- **#1611, markup** (2 of 10, active). PR 2487 closed #1612 and #1613. `make -C exercises markup`
  walks the cut and `boards/jetson-cut-r2`, and `architecture/design-marks.md` is the design. Its
  9 controls pass, and every other step waits on its ticket. #2397 has closed, and next is #1594. Each of those tickets has a comment on what the page decided.
- **#1711, datasheets** (0 of 11, active since 2026-12-13). Its exercise cannot run until #1715
  finds a datasheet PDF that agni-samples may carry. PR 2488 (#1207) makes a run ask the corpus for
  what its rules read. agnids derives a value from the part's doc-IR, and a value derive cannot
  prove the conditions of waits for a person, so the check reads blocked and names the datasheet.
  #261 (P1) is the next step: the cited path from that blocked check to a confirmed value. #195
  (upload) comes next, then #2481, whose read pods serve no derivation.
- This run: PR 2513 merged and closed #2509, and PR 2510 added see-net-names' failure state. The
  stackup mission #2493 exists and is not active, holding #2180 and #2492. #2174 moved to #1611.

## Across threads

- **PR 2449 changed every Go Connect call** (agni 2448). A branch cut before ed219d1 drops `connect.NewRequest(...)` and `.Msg` at its new call sites when it merges main, and a Delete RPC now returns `*emptypb.Empty`. Two PRs can each pass CI and still break main together: #2445 merged after it with one old-style call, and #2447's merge fixed it.
- **The exercises live in `exercises/`**, run as `make -C exercises <name>`. #2287 (P2): `make
  serve`'s `STORE` is `file`, since the design-store exercise's `STORE ?= file` comes first.
- **agni is on goapplib v0.8.34, oneauth v0.4.1, mcpkit v0.8.28, servicekit v0.2.10 and
  ci-actions v0.1.6.** v0.18.3 is the latest release.
- **Parked work lives in each mission's `## Later` list.** Anything that fits no mission is on
  #1806, and `is:closed label:waiting reason:"not planned"` finds the closed waiting issues.
- **Missions not active.** #1709 (rule
  authoring) waits on #2409's tickets. #2161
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
