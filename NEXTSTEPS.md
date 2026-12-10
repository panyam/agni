# Next steps

The ranked list of what to pick up next, checked in so every checkout sees the same one. Each item
is a pointer, and the reasoning, measurements and plan live on the issue. Anything here is a claim to check
against the tree and the issue before acting on it.

**Keep it short and keep it public.** When an item closes, delete it. When you learn something
durable, put it in `CLAUDE.md`, `DECISIONS.md`, `OUT_OF_SCOPE.md` or the issue rather than here. This repo
is public, so nothing naming a customer, their boards or tools, or a private path belongs in this
file. That material goes in gitignored `HANDOFF*.md` notes.

Last pruned 2026-12-10, at `eaab67e4`.

## At a glance

- **#2276, an MCP client signs in through Entra** (5 of 6). `make -C exercises mcp-oauth` passes
  steps 1 to 5 at `feac4828`. Nothing is ready. Step 6, Claude Code signing in by hand against the
  Azure sandbox, waits on #2275's live run.
- **#2275, a customer's Azure from one `azure:` section** (11 of 12). PR 2330 closed #2327 at
  `58081b8f`: goapplib v0.8.25 marks a cache read on the atime, so a view file's mtime stays put and
  a snapshot no longer reads as stale after a restart. #2309 closed with its cause unexplained. Only #2266
  (P1) is left: `AZURE=live` against a real sandbox (`DRY_RUN=1` first), which needs your
  subscription. PR 2333 closed #2318: a drop's preparation is an operation, which `agni operations
  list` and the library page show; #2335 (P3, waiting) would show a failed one after a reload. A view rebuilt after an hour unread still reads stale once, which we accepted.
- **#2191, inspect a board quickly with no more server memory** (45 of 52). `make -C exercises
  viewer-review` passed every row headed at `c574c86f`: the cut peaked at 59.1 MB against 60.6, the
  pour board at 329.0 MB against 339.4. PR 2332 closed #2302 (a check pins its board parts until it
  answers, then drops them) and PR 2337 closed #2253 (the s-expression parser reads 64 KiB at a
  time, so Jetson's pack step peaks at 128 to 151 MiB against 221). Both rows are in the mission's
  journey table. PR 2336 closed #2334 at `ad9f43b0`: locating reads a sheet index part, so Jetson
  holds no drawing after a check (live heap 73.9 to 63.2 MiB), and the cache flags moved into a
  `cache:` section with the old names as aliases. PR 2343 closed #2342: viewer-review runs a check on
  a server of its own and fails if it then holds a drawing, read from the interval line's new
  `cache_kinds`; all 18 rows passed headed at `5c5221ce`'s tree. #2338 (P2,
  boards built as their files stream) is half done. PR 2340 merged at `5374cf2a`: the IPC-2581 board
  read draws each layer as it decodes, so the pour board's read alone peaks at +107 MiB against +135.
  The server's peak on that board is unchanged, since packing its layers sets it. PR 2341 merged
  at `eaab67e4`: each EDIF page builds as it closes, so a 128-page file's drawing read peaks at
  +23 MiB against +45. A wrong guess rereads the file, counted as `schematic_rereads` on the
  diagnostics interval line. The netlist reads still build the whole tree (+51 MiB on that file,
  +57 on Jetson's board), so an open's peak does not fall yet. KiCad per item is left on #2338. Next by the queue after it is #2180 (P2, stackup import), which moves no memory. The rest of the board side is on
  #2196's comment. #2298 and #2299 are P3, #2314 waits.
- **#2124, several replicas and pod sizing** (14 of 15). PR 2333 closed #2331: `agni serve --role
  ingest|serve` and the chart's `ingest.enabled`. `make exercise-multi-replica` passed every step on
  its branch at `2aee117a` (2026-12-10) as two serve pods and one ingest pod, logged on #2124. Only
  #2145 (P3, OpenTelemetry) is left, so the mission can close once you've looked at the output, or
  move #2145 to Later.
- **#1710, open any format** (33 of 36). `make exercise-formats` passed every row with an oracle at
  `65246dca` on 2026-12-07. Next is #1355 (P3), then #2066 and #2255. #2103 (waiting) needs an EDIF
  pair from one save, and the user may have an `.edn`/`.eds` pair. #2118, #2120 and #2171 wait too.
- **#2162, nodes**. Its one ticket, #2168, is P3 for now. Design doc PR 2169 waits on six
  questions for the user, the transport first.
- **30 PRs have merged since #1710's exercise last ran** (2026-12-07). Run it before picking its
  next ticket.
- This run: PR 2340 and PR 2341 merged (parts of #2338).
  Kept the `docs/checkpoint-public-demo-mission` branch's thread out (no PR, untouched since
  2026-10-03; ask before dropping).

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
- **Some failures in a fresh worktree are not yours.** `TestCheckWebAssets`, the `datasheet`
  module's `TestCheckWorkbenchAssets` and `exercise-multi-replica`'s step 2 need a built web bundle
  (`cd web && pnpm build`), and `TestSampleBoard*` needs the gitignored samples corpus (`make samples`, or an ABSOLUTE symlink to the main checkout's `tools/samples`, since a relative one resolves from `tools/`). The Glasgow oracle tests also need `tools/samples/remote/kicad-models`, which `make samples-oracle` fetches. `proto-check` needs `protoc-gen-es`, so run `make web-install` first.
- **The two `DesignHash` implementations differ on purpose** (see `OUT_OF_SCOPE.md`). Every caller now
  passes a resolved tier, so unifying them would change nothing a caller can observe.
