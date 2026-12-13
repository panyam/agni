# Next steps

The ranked list of what to pick up next, checked in so every checkout sees the same one. Each item
is a pointer, and the reasoning, measurements and plan live on the issue. Anything here is a claim to check
against the tree and the issue before acting on it.

**Keep it short and keep it public.** When an item closes, delete it. When you learn something
durable, put it in `CLAUDE.md`, `DECISIONS.md`, `OUT_OF_SCOPE.md` or the issue rather than here. This repo
is public, so nothing naming a customer, their boards or tools, or a private path belongs in this
file. That material goes in gitignored `HANDOFF*.md` notes.

Last pruned 2026-12-13, at `d339aa1b3`.

## At a glance

- **#2276, an MCP client signs in through Entra** (5 of 6). `make -C exercises mcp-oauth` passes
  steps 1 to 5 at `feac4828`. Nothing is ready. Step 6, Claude Code signing in by hand against the
  Azure sandbox, waits on #2275's live run.
- **#2191, inspect a board quickly with no more server memory** (48 of 57). Its exercise last ran
  10 merged PRs ago, so run it before picking a ticket. `make -C exercises
  viewer-review` passed all 18 rows headed three times at `02878686`'s tree; the pour board's row is
  now a median of three servers (PR 2351, #2346), at 326 to 339 MB against 339.4. PR 2348 (#2344)
  and PR 2351 (#2349) made the KiCad board, KiCad sheet and EDIF netlist reads skip what they never
  read, so Jetson's open step peaks at 88 to 90 MiB against 110 to 112. Jetson's server peak is now
  the rule step, about 130 MiB, which no ticket tracks yet. #2350 (P3) builds each EDIF cell as it
  closes. Next by the queue: #2180 (P2, stackup import), which moves no memory. The rest of the board
  side is on #2196's comment. #2298 and #2299 are P3, #2314 waits.
- **#2162, nodes**. Its one ticket, #2168, is P3 for now. Design doc PR 2169 waits on six
  questions for the user, the transport first.
- **#2409, properties** (9 of 21, active). PR 2463 closed #2420: `PropertyService` and `agni
  explain` list every claim with its layer and say where volts claims disagree. Exercise step 1 runs
  and waits only on #2462 (P2), the buck's rail claim past its inductor, which is next. #2474 (P2)
  is a light datasheet stub. #2473 holds the PropertyService follow-ups. #2453 moves intent's
  modules, sequences, strap groups and IO map to templates, and waits on #1709's template tickets.
- **#2472, team** (0 of 6, active). `deploy/team` brings up a team's install on kind, seeded
  from agni-samples, so a release can be walked before it goes to a team. #2466 (the exercise)
  comes first, then #2468 and #2469. #2469's changes land in agni-samples.
- This run: PR 2463 merged and closed #2420. Filed #2462, #2473 and #2474 on #2409.

## Across threads

- **PR 2449 changed every Go Connect call** (agni 2448). A branch cut before ed219d1 drops `connect.NewRequest(...)` and `.Msg` at its new call sites when it merges main, and a Delete RPC now returns `*emptypb.Empty`. Two PRs can each pass CI and still break main together: #2445 merged after it with one old-style call, and #2447's merge fixed it.
- **The exercises live in `exercises/`**, run as `make -C exercises <name>`. #2287 (P2): `make
  serve`'s `STORE` is `file`, since the design-store exercise's `STORE ?= file` comes first.
- **agni is on goapplib v0.8.34, oneauth v0.4.1, mcpkit v0.8.28, servicekit v0.2.10 and
  ci-actions v0.1.6.** v0.18.3 is the latest release.
- **Parked work lives in each mission's `## Later` list.** Anything that fits no mission is on
  #1806, and `is:closed label:waiting reason:"not planned"` finds the closed waiting issues.
- **Missions not active.** #1611 (markup) starts at #1612 and #1613, both P1. #1709 (rule
  authoring) waits on #2409's tickets. #1711 (datasheets) needs #1715, a PDF agni-samples may carry. #2161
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
  (`cd web && pnpm build`), and `TestSampleBoard*` needs the gitignored samples corpus (`make samples`, or an ABSOLUTE symlink to the main checkout's `tools/samples`, since a relative one resolves from `tools/`). `exercise-multi-replica` also needs `make image kind-up`, and checks for neither. The Glasgow oracle tests also need `tools/samples/remote/kicad-models`, which `make samples-oracle` fetches. `proto-check` needs `protoc-gen-es`, so run `make web-install` first.
- **The two `DesignHash` implementations differ on purpose** (see `OUT_OF_SCOPE.md`). Every caller now
  passes a resolved tier, so unifying them would change nothing a caller can observe.
