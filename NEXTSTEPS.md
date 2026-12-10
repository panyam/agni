# Next steps

The ranked list of what to pick up next, checked in so every checkout sees the same one. Each item
is a pointer, and the reasoning, measurements and plan live on the issue. Anything here is a claim to check
against the tree and the issue before acting on it.

**Keep it short and keep it public.** When an item closes, delete it. When you learn something
durable, put it in `CLAUDE.md`, `DECISIONS.md`, `OUT_OF_SCOPE.md` or the issue rather than here. This repo
is public, so nothing naming a customer, their boards or tools, or a private path belongs in this
file. That material goes in gitignored `HANDOFF*.md` notes.

Last pruned 2026-12-09, at `58081b8f`.

## At a glance

- **#2276, an MCP client signs in through Entra** (5 of 6). `make -C exercises mcp-oauth` passes
  steps 1 to 5 at `feac4828`. Nothing is ready. Step 6, Claude Code signing in by hand against the
  Azure sandbox, waits on #2275's live run.
- **#2275, a customer's Azure from one `azure:` section** (10 of 12). PR 2330 closed #2327 at
  `58081b8f`: goapplib v0.8.25 marks a cache read on the atime, so a view file's mtime stays put and
  a snapshot no longer reads as stale after a restart. This likely explains #2309 too. Only #2266
  (P1) is left: `AZURE=live` against a real sandbox (`DRY_RUN=1` first). #2318 (P2) is the
  operations design, its own PR. A view rebuilt after an hour unread still reads stale once, which we accepted.
- **#2191, inspect a board quickly with no more server memory** (35 of 44). `make
  exercise-viewer-review` passed all 16 rows headed at `1fde106e`, after PR 2304 closed #2297. PR
  2313 moved the pour board's baseline to 398.9 MiB peak, from three headed runs, and the cut design's
  row now fails about one run in three, at 65.7 MiB against the 65.6 MiB it allows; nobody has looked
  for why. PR 2307 closed #2278 at `9e28f9e2`: the viewer keeps fetched parts in Cache Storage by
  hash. #2302 follows the kind-service design on #2196 (`architecture/reading-parts.md`). PR 2308
  merged step 1 at `4ffc8ea9`, and PR 2313 step 2 at `22dc8f4f`: the producer writes analysis parts,
  and a check, query, review or pick on a server with parts reads them and restores no board. A
  restored pour board server's peak fell from 611 to about 462 to 523 MiB, each run in a fresh
  process. #2317 (P2) holds the rest of #2302's first done-when: a restored server makes the board's
  parts again, and `agni trial` counts earlier runs in its restored peak. Step 3 of #2302 is `Layer`
  handles, budgets and a per-layer copper-clearance. Epic #2196 blocks the mission. #2259 is closed: A (PR 2310), B (PR 2312), F (PR 2316), C measured with no change, D moved to #2318, and E in PR 2329. PR 2329 closed #2265 at `ece78b53`: a design's parts are a resource (`ListParts`, `GetPart`, `/designs/{d}/parts/{p}/raw`), a manifest is written only on the version its writer read, and `agni trial --profile --roles` prepares in one process and serves from another. On the pour board the serve process peaked at 144 MiB viewing, built nothing, and rose to 402 MiB with a check, against 340 MiB for ingest. `GetPartsManifest` stays until #2318's operations carry the build state. PR 2322 closed #2319 at `c8021219`: Properties asks the engine for pin names and test points on a selection or a search, not on every open, and the find box holds its count and Enter until they arrive. The heap after the pour board's open fell from 85 to 62 MB with parts read through the rpcs. PR 2323 closed #2320 at `d5a69273`: the viewer reads boards and sheets from parts by default, and `?parts=0` asks for the rpcs. A default open sends 1.2 MB before the first draw against 2.6 MB, uses 6.3 s of server CPU against 7.9 s, and leaves about 35 MB of heap in use on the pour board. `board-slowlink.spec.ts` (mission #1499) now measures the rpcs under `?parts=0`, not the default open. #2253 now also holds IPC-2581's double parse, and #2314 (waiting) holds lean structs generated from the protos. #2298 and #2299 are
  P3. The memory rows judge only headed runs.
- **#2124, several replicas and pod sizing** (13 of 15). `make exercise-multi-replica` worked on the
  chart's defaults at `89d3ccd2` on 2026-12-07. The design note on #2124 sizes ingest and serving apart
  from `agni trial --profile --roles`. #2331 (P2) is next: `agni serve --role ingest|serve` and the
  chart's two Deployments. Then #2145 (P3, OpenTelemetry) and #2170 (P3).
- **#1710, open any format** (33 of 36). `make exercise-formats` passed every row with an oracle at
  `65246dca` on 2026-12-07. Next is #1355 (P3), then #2066 and #2255. #2103 (waiting) needs an EDIF
  pair from one save, and the user may have an `.edn`/`.eds` pair. #2118, #2120 and #2171 wait too.
- **#2162, nodes**. Its one ticket, #2168, is P3 for now. Design doc PR 2169 waits on six
  questions for the user, the transport first.
- **Several PRs merged since some exercises last ran.** #2124's and #1710's date from 2026-12-07.
- This run: PR 2330 merged and closed #2327, with goapplib v0.8.25.

## Across threads

- **The exercises live in `exercises/`**, run as `make -C exercises <name>`. #2287 (P2): `make
  serve`'s `STORE` is `file`, since the design-store exercise's `STORE ?= file` comes first.
- **agni is on goapplib v0.8.25 (tsappkit 0.8.14), oneauth v0.4.1, mcpkit v0.8.28, servicekit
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
