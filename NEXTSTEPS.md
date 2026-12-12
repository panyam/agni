# Next steps

The ranked list of what to pick up next, checked in so every checkout sees the same one. Each item
is a pointer, and the reasoning, measurements and plan live on the issue. Anything here is a claim to check
against the tree and the issue before acting on it.

**Keep it short and keep it public.** When an item closes, delete it. When you learn something
durable, put it in `CLAUDE.md`, `DECISIONS.md`, `OUT_OF_SCOPE.md` or the issue rather than here. This repo
is public, so nothing naming a customer, their boards or tools, or a private path belongs in this
file. That material goes in gitignored `HANDOFF*.md` notes.

Last pruned 2026-12-11, at `860f7bd42`.

## At a glance

- **#2276, an MCP client signs in through Entra** (5 of 6). `make -C exercises mcp-oauth` passes
  steps 1 to 5 at `feac4828`. Nothing is ready. Step 6, Claude Code signing in by hand against the
  Azure sandbox, waits on #2275's live run.
- **#2275, a customer's Azure from one `azure:` section** (13 of 13; #2266 closed, its kind run passing). PR 2330 closed #2327 at
  `58081b8f`: goapplib v0.8.25 marks a cache read on the atime, so a view file's mtime stays put and
  a snapshot no longer reads as stale after a restart. #2309 closed with its cause unexplained. Left: the
  done-when's `AZURE=live` run on a real sandbox (`DRY_RUN=1` first), logged on the mission. PR 2333 closed #2318: a drop's preparation is an operation, which `agni operations
  list` and the library page show; #2335 (waiting) would show a failed one after a reload. A view rebuilt after an hour unread still reads stale once, which we accepted.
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
- **Design: projects, series, revisions and properties** (proposals, nothing built).
  `architecture/series-and-revisions.md` has a project holding series, each design one revision with
  a server-assigned id and `@n`, labels for display only, and a per-design `predecessor` whose plain
  delete is refused. `architecture/names-intent-and-properties.md` reads names, intent and datasheets
  as `property(entity, key, value, source)` claims, with C30's amendment as proposed text only.
  Next: a page on paths and profiles (Go walks as Datalog generators, the six requirement types as
  templates), then the viewer and the APIs. Fold all of it into #1709 as its new outcome once
  profiles settle. Both pages end with open questions for the user.
- This run: mission #2378 closed at 12 of 12. `make -C exercises platform-chart` passes every step
  at `129e46e50` (PRs 2381, 2383, 2384, 2387, 2391, 2393, 2394). PR 2396 closed #2395, a sweep of the
  `snapshots/k-*` board-key records. goapplib moved to v0.8.34 (instance and pod names in
  `telemetry.Start`, `golang.org/x/net` v0.64.0). #2276 shows 6 of 6, and its step 6, Claude Code
  signing in through Entra by hand, still needs a real setup.

## Across threads

- **The exercises live in `exercises/`**, run as `make -C exercises <name>`. #2287 (P2): `make
  serve`'s `STORE` is `file`, since the design-store exercise's `STORE ?= file` comes first.
- **agni is on goapplib v0.8.34, oneauth v0.4.1, mcpkit v0.8.28, servicekit v0.2.10 and
  ci-actions v0.1.6.** v0.18.3 is the latest release.
- **Parked work lives in each mission's `## Later` list.** Anything that fits no mission is on
  #1806, and `is:closed label:waiting reason:"not planned"` finds the closed waiting issues.
- **Missions not active.** #1611 (markup) starts at #1612 and #1613, both P1. #1709 (rule
  authoring) is next at #374. #1711 (datasheets) needs #1715, a PDF agni-samples may carry. #2161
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
