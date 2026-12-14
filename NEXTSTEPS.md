# Next steps

The ranked list of what to pick up next, checked in so every checkout sees the same one. Each item
is a pointer, and the reasoning, measurements and plan live on the issue. Anything here is a claim to check
against the tree and the issue before acting on it.

**Keep it short and keep it public.** When an item closes, delete it. When you learn something
durable, put it in `CLAUDE.md`, `DECISIONS.md`, `OUT_OF_SCOPE.md` or the issue rather than here. This repo
is public, so nothing naming a customer, their boards or tools, or a private path belongs in this
file. That material goes in gitignored `HANDOFF*.md` notes.

Last pruned 2026-12-13, at `be0a404bd`.

## At a glance

- **#2276, an MCP client signs in through Entra** (5 of 6). `make -C exercises mcp-oauth` passes
  steps 1 to 5 at `feac4828`. Nothing is ready. Step 6, Claude Code signing in by hand against the
  Azure sandbox, waits on #2275's live run.
- **#2191, inspect a board quickly with no more server memory** (51 of 60). Its exercise last ran
  11 merged PRs ago, so run it before picking a ticket. PR 2484 (#2480) writes a board's features
  and analysis copper one layer at a time: the pour board's ingest peak fell from 256 to 259 MiB to
  185 to 189, and every part keeps its bytes. A cold viewer's peak now comes from the rule step, at
  222 to 232 MiB, which no ticket tracks yet. Next on memory: #2478 holds the parsed board as lean
  (about 56 of the 128.7 MiB the ingest step still keeps), and its worktree has the measuring
  program. #2486 (P3): parts with float fields hash differently on arm64 and amd64. #2464 (wasm
  without protobuf) can start, with its size measurement first.
- **#2162, nodes**. Its one ticket, #2168, is P3 for now. Design doc PR 2169 waits on six
  questions for the user, the transport first.
- **#2409, properties** (11 of 21, active). PR 2483 closed #2474: every `params:` folder loads,
  and `agni params serve <dir>` serves PartSpecs for `--params-url` with no datasheet module.
  Exercise steps 0 to 6 pass, and 7 waits on #2423 to #2425. Next is #2421 (P3), which unblocks 3.
  #2473 holds the PropertyService follow-ups. #2453 waits on #1709's template tickets. #2481 (P2,
  on #1711) runs the stub as the chart's read pod.
- **#1611, markup** (2 of 10, active). PR 2487 closed #1612 and #1613. `make -C exercises markup`
  walks the cut and `boards/jetson-cut-r2`, and `architecture/design-marks.md` is the design. Its
  9 controls pass, and every other step waits on its ticket. Next is #2397 (P1), team
  acknowledgements, then #1594. Each of those tickets has a comment on what the page decided.
- **#1711, datasheets** (0 of 11, active since 2026-12-13). Its exercise cannot run until #1715
  finds a datasheet PDF that agni-samples may carry. PR 2488 (#1207) makes a run ask the corpus for
  what its rules read. agnids derives a value from the part's doc-IR, and a value derive cannot
  prove the conditions of waits for a person, so the check reads blocked and names the datasheet.
  #261 (P1) is the next step: the cited path from that blocked check to a confirmed value. #195
  (upload) comes next, then #2481, whose read pods serve no derivation.
- This run: PR 2487 merged and closed #1612 and #1613. The markup exercise ran on the cut and on
  Jetson before the merge. A wasmengine flake went on #2325.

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
