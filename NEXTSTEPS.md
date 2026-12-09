# Next steps

The ranked list of what to pick up next, checked in so every checkout sees the same one. Each item
is a pointer, and the reasoning, measurements and plan live on the issue. Anything here is a claim to check
against the tree and the issue before acting on it.

**Keep it short and keep it public.** When an item closes, delete it. When you learn something
durable, put it in `CLAUDE.md`, `DECISIONS.md`, `OUT_OF_SCOPE.md` or the issue rather than here. This repo
is public, so nothing naming a customer, their boards or tools, or a private path belongs in this
file. That material goes in gitignored `HANDOFF*.md` notes.

Last pruned 2026-12-09, at `4ffc8ea9`.

## At a glance

- **#2276, an MCP client signs in through Entra** (5 of 6). `make -C exercises mcp-oauth` passes
  steps 1 to 5 at `feac4828`. Nothing is ready. Step 6, Claude Code signing in by hand against the
  Azure sandbox, waits on #2275's live run.
- **#2275, a customer's Azure from one `azure:` section** (7 of 10). PR 2306 closed #2293: a rebuilt
  view folder restores its answers, a drop brings its own project and symbols, an empty drop
  container mounts (goapplib v0.8.19), and `--check` checks S3 and GCS mounts too. `make -C
  exercises azure` passed all six steps on kind at `43d47f9a` on its second run. The first run's step 5
  failed: the restarted pod built 2 reads for one design. Next ready is #2309 (P1), that
  intermittent restore, then #2305 (P2), evicting `--uploads-cache`, which grows on the chart's claim. #2266 (P1) stays open for `AZURE=live`, a run against a real sandbox
  subscription.
- **#2191, inspect a board quickly with no more server memory** (35 of 44). `make
  exercise-viewer-review` passed all 16 rows headed at `1fde106e`, after PR 2304 closed #2297. The
  pour board peaked at 393.6 MiB against a 550.3 MiB baseline, so the baseline wants lowering or the
  row stops catching a regression. PR 2307 closed #2278 at `9e28f9e2`: the viewer keeps fetched parts
  in Cache Storage by hash, so a reopen after the tokens change fetches none again. #2302 lands in
  three stacked PRs, following the kind-service design on #2196. PR 2308 merged step 1 at `4ffc8ea9`:
  rules, relations and builtins read through a `model.Board` whose reads return errors, and the results
  stay the same byte for byte. Step 2 is next: `Layer` handles, and lazy kind services reading
  per-layer, drill and net-index parts (`architecture/reading-parts.md`). Epic #2196 blocks the mission. #2259 (P2) lands as five PRs it tracks: PR 2310 (A, locating answers reads the kept drawing) and PR 2312 (B, pack hashes in a manifest's inputs) merged at `23f9a9f5`. C, measuring GetSummary's first open on a large schematic, is next. A's row in #2191's table waits on a quiet five-viewer run. #2298 and #2299 are
  P3. The memory rows judge only headed runs.
- **#2124, several replicas and pod sizing** (12 of 14). `make exercise-multi-replica` worked on the
  chart's defaults at `89d3ccd2` on 2026-12-07. Next is #2145 (P3, OpenTelemetry), then #2170 (P3).
- **#1710, open any format** (33 of 36). `make exercise-formats` passed every row with an oracle at
  `65246dca` on 2026-12-07. Next is #1355 (P3), then #2066 and #2255. #2103 (waiting) needs an EDIF
  pair from one save, and the user may have an `.edn`/`.eds` pair. #2118, #2120 and #2171 wait too.
- **#2162, nodes**. Its one ticket, #2168, is P3 for now. Design doc PR 2169 waits on six
  questions for the user, the transport first.
- **Several PRs merged since some exercises last ran.** #2124's and #1710's date from 2026-12-07.
- This run: PR 2304 merged and closed #2297. #2168 (nodes) moved to P3, since parts brought server memory down.

## Across threads

- **The exercises live in `exercises/`**, run as `make -C exercises <name>`. #2287 (P2): `make
  serve`'s `STORE` is `file`, since the design-store exercise's `STORE ?= file` comes first.
- **agni is on goapplib v0.8.19 (tsappkit 0.8.14), oneauth v0.4.0, mcpkit v0.8.28, servicekit
  v0.2.10 and ci-actions v0.1.6.** v0.17.2 is the latest release.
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
- **Some failures in a fresh worktree are not yours.** `TestCheckWebAssets` and, in the `datasheet`
  module, `TestCheckWorkbenchAssets` need a built web bundle, and `TestSampleBoard*` needs the gitignored samples corpus (`make samples`, or an ABSOLUTE symlink to the main checkout's `tools/samples`, since a relative one resolves from `tools/`). The Glasgow oracle tests also need `tools/samples/remote/kicad-models`, which `make samples-oracle` fetches. `proto-check` needs `protoc-gen-es`, so run `make web-install` first.
- **The two `DesignHash` implementations differ on purpose** (see `OUT_OF_SCOPE.md`). Every caller now
  passes a resolved tier, so unifying them would change nothing a caller can observe.
