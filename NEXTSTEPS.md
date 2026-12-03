# Next steps

The ranked list of what to pick up next, checked in so every checkout sees the same one. Each item
is a pointer, and the reasoning, measurements and plan live on the issue. Anything here is a claim to check
against the tree and the issue before acting on it.

**Keep it short and keep it public.** When an item closes, delete it. When you learn something
durable, put it in `CLAUDE.md`, `DECISIONS.md`, `OUT_OF_SCOPE.md` or the issue rather than here. This repo
is public, so nothing naming a customer, their boards or tools, or a private path belongs in this
file. That material goes in gitignored `HANDOFF*.md` notes.

Last pruned 2026-12-02, at `08feefef`.

## At a glance

**Mission #2032 is active** (2026-12-01), to find anything on a board by typing and measure it, as
fast as the board's own tool, at 23 of 24, with #2066 last. Its exercise, `make
exercise-board-analysis WAIT_IDLE=1`, ran headed on PR 2092's branch on 2026-12-02 with every
step passing. The wasm reload read 474 ms against 0.5 s, and find a part in wasm lit J14 at 497 ms
against 500 ms, so a busier machine can fail either. Time it headed: a headless run draws WebGL in
software and reads the open steps three to four times slower (#2053). This machine's speed drifts
by about 40% within a day, so judge a change against a base run made the same hour.
PR 2089 closed #2080: a cold visit reads its design in the viewer page on one engine. PR 2092
closed #2088: the viewer starts the engine's workers before it asks for the design's listing.
#2091 (waiting) holds a server-side listing cache, and ending workers on `pagehide` measured no
change. PR 2090 closed #2085: no script under pipefail pipes into `grep -q`, and
`make pipefail-grep-check` in `testall-scan` refuses a new one. #2066 stays open on the user's
call, since a team needs ODB++ boards. Its numbers comment says reading Jetson's ODB++ board takes
768 ms and packing it 230 ms, earcut is 74% of the pack, and cutting +3V3 saves about 11 ms.
Net lengths (PR 2060), net names (PR 2064), a supplied stackup (PR 2063) and the find box's gap
matching (PRs 2072, 2075) closed #2028, #2029, #2030, #2052 and #2074. Gap matches list only when
no name holds the query, so `J14` lists 106 rows on Jetson. PR 2070 shows each board layer's size.
#2038 closed without its second half, since only KiCad's small user layers reach a first draw.
Drawing the other formats' documentation layers moved to #2079 on #1710. #144 went to
waiting, off the mission, since a KiCad board cannot name two nets alike. PR 2086 makes an intake
summary count `duplicate_net_name`, the trigger to pick #144 up. PR 2081 closed #2040
and #2078: each page compiles `agni.wasm` once, the jobs worker starts after the first draw, and
`agni serve` sends remote browsers a 9.5 MB brotli copy. PR 2082
pools earcut's nodes, so a pack of Jetson's ODB++ export allocates 394,000 times, not 931,000.
PR 2083 closed #2045, #2051, #2061 and #2068. `--answers-store` persists
the design cache and prepares a design in the background when its files change, and a schematic
edit no longer rebuilds the board's rows or resends its stack. Lengths gain a via barrel column, a
Properties action on a pair, and chains through test points. A slotted drill reads and draws as a
slot. PR 2087 closed #2084: the stack view, board outline and measure tool draw a slot, Allegro,
Altium and IPC-2581 read one, and the enterprise bundle keeps answers on its `data` volume. A
headless cold open of Jetson took 1.78 s building and 1.41 s restoring from `ANSWERS_STORE=`.
Mission #2033 (onboarding) closed with PR 2073, and PR 2077 closed its follow-ups #2071 and #2076.
An import now brings its project as a pack, a push marks an imported design, and the chart and
bundle run connect-only. PR 2069 closed #2031, so a `postgres://` store signs in with an Entra ID
token (`?azure_auth=entra`). panyam/goapplib#267 (waiting) and #268 (P3) hold the goapplib side: a
migration test, a server-scope GitHub user connection, and a fakegithub browser sign-in.

**Mission #1708 is paused** with all 52 tickets closed, the last in PRs 2042 and 2047. It aims at
running agni check on a real board and trusting every verdict. Its exercise, `make exercise-checks` (#1712), holds Glasgow revC3's and
Jetson's verdicts to the hand-audited files in `cmd/agni/testdata/verdict-audit`, and last ran clean
on 2026-12-01 at `6cb3a205`. Closing it waits on the user's own look at the verdicts and on moving
its 11 `## Later` lines to other missions or #1806. Its six `fet-vgs-gate-rail` verdicts on Jetson are not
audited yet. `cmd/agni/CLAUDE.md` and `build/check-rule.md` cover the oracles and audit rows.

**`make test` runs `cmd/agni` as one process per 4 cores, up to 4** (PRs 2057 and 2059), so CI's
4-core runner keeps one. #2054 (waiting) holds the CLI-globals refactor and CI-runner shards.

#1799 (enterprise) closed on 2026-11-23, and CI keeps running `make exercise-enterprise`,
`exercise-enterprise-bundle` and `kind-up exercise-enterprise-helm`. `guide/deploying/` walks an
admin through it, and nobody has followed it by hand on a fresh VM yet. v0.15.5 is the latest
release.

- **agni is on goapplib v0.7.51, oneauth v0.3.28, servicekit v0.2.8 and ci-actions v0.1.5.**
  `--trusted-proxy` reads through servicekit's `TrustedProxies` (PR 1829). `--oidc-*` signs people
  in through an OpenID Connect provider beside or instead of GitHub, and `agni login --with oidc`
  uses its device flow (PR 1842). On Entra ID, `domain:` needs the `xms_edov` optional claim or
  `--oidc-allow-unverified-email` (PR 1994). The exercise signs in through the App only. Its App lacks the
  Members permission, so alice and mallory come in by name and bob's `org:acme` sign-in is refused.
- **A checklist can be a folder of item files** (`items_dir`), in a descriptor (PR 1835) or a
  standalone manifest, and `--checklist checklist/` takes the folder itself (PR 1839). `agni
  checklists packs/<id> --remote` lists a pack's checklists, and a server design takes its
  checklists from the pack it is reviewed under. The example projects keep their boards under
  `boards/` (PR 1840), so a checkout that copied the Jetson boards before reruns
  `make -C examples/jetson-project board revision rev-b`.
- **`--store` takes `file://`, `sqlite://`, `postgres://` and `datastore://`** (PRs 1822 and 1825),
  and two servers can share one store. `--uploads` takes `s3://` and `gs://` with a local
  `--uploads-cache` (PR 1834). The Helm chart takes either in place of its claim.
  `azblob://` works as a mount and as `--uploads`. Event Grid reaches `/hooks/azure`, and
  `agni designs publish` writes into a mount under `--grant-write` (PR 2004, off-mission for
  an enterprise account). Azure, S3 and GCS mounts take a publish, and the Files page has
  "Publish here", each file guarded by its version (PR 2008). Nothing evicts the uploads cache, so
  it grows on the chart's claim, and nobody has filed that yet.
  `internal/authgate/keys.go` reads API keys through oneauth's `APIKeyAdmin`, and `agni users ls`
  and `rm` read accounts through its `ChannelAdmin` (oneauth v0.3.22).
- **Parked work lives in each mission's `## Later` list.** The 62 `waiting` issues were closed into
  those lists on 2026-11-21. Anything that fits no mission is on #1806, and
  `is:closed label:waiting reason:"not planned"` finds them all. A mission moves its Later lines
  before it closes.
- **Other missions.** #1611 (markup, starts at #1612 and #1613), and one whose first ticket
  writes the exercise: #1711 (#1715, which needs a datasheet PDF agni-samples
  may carry). #1710 has its exercise now, at 14 of 25, next #134. PR 2013 made a plane's
  hole bridging linear (#2009). PR 2067 splits a KiCad ODB++ plane's slits back into holes and
  tiles a large polygon before ear clipping (#2014), so Jetson's ODB++ export packs in about 0.3 s
  rather than 1.77 s. #2066 holds the earcut time left. PR 2015 packs a board's layers on demand (#2010), and PRs 2037 and
  2039 made that the viewer's default (#2016). PR 2025 lights a finding's pin on a lit net (#2021), so
  `exercise-webgl`'s findings step passes on Jetson. PR 2020 lists a
  checklist's `items_dir` folder for the browser engine (#2017), so Jetson opens there again.
  `make exercise-board-open` at `9812c0c3`'s branch opened it cold and reloaded on wasm, but missed
  three timing targets on one run at load average 4.6, so rerun it unloaded before blaming #2010. PR 2007
  fixed three of its tickets: rotated EDIF fields (#2002), the canvas toolbar (#2001) and the
  Agreement dock panel (#2003). The exercise has no EDIF oracle row, so it does not cover #2002.
- **#1709 has its exercise** (PR 1993). `make exercise-rules` runs `examples/rule-authoring`'s four
  Datalog rules, which a project lists under `rules:` and `agni check` runs as `<project>/<rule>`.
  It last ran on 2026-12-01 at `61bea087`, after PR 2018: three rules match, `rail-test-point`
  steps down with its reason, and the path rule waits on #374. 9 of 15, next #370.
- **A Datalog rule steps down on a circuit shape** (PR 2018). A rule file's `step_down:` entries
  answer not-considered with a reason, the wire `QueryRule` carries them with the domain (#445), and
  all four `core/check` shape helpers read `stdlib/lib` members. `notASupply` and `moduleFedOnly`
  are still Go.
  `make exercise-formats` exits 1 at `9a22ddb8`, because royalblue54L-feather does not read (#681).

## Open, ranked

bulk-cap judges BeagleBone-AI, pc069, OSP and foxbms. On both foxbms boards it fails
`SUPPLY_EXT_2`, an external supply with no capacitor on the board, and nobody has audited that yet.

Later work is #370 then
#373, #380, #456, #374. The query language
roadmap lives on panyam/jaala. Modules (jaala#3) and aggregation inside rules (jaala#4) have both shipped, and agni tracks the latest jaala, so a
derived question goes in `stdlib/lib` before it becomes a Go relation.

`OUT_OF_SCOPE.md` has five rows waiting on a decision about the ledger itself, not on code: the
`core/svg` move, the `.edn` sniffing row (its WS6-008 ticket was wrong), the WS9-035 row (agni
issue 541 half-settled it), the `Witness.Statement` row that asks for a ticket, and the
`agni version` row whose trigger is "never".

One item is gated, #681. PR 1987 gave `agni serve`'s kept reads a byte budget
(`--design-cache-bytes`, half the container's memory limit by default) that refuses a read past it,
and `--brand-*` flags for a deployment's own name on its pages and reports. PR 2000 made a design over
`--design-files-max-bytes` (256 MB, archive members unpacked) open on the server engine rather than
fail the Load page with a 429.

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
