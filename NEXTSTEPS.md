# Next steps

The ranked list of what to pick up next, checked in so every checkout sees the same one. Each item
is a pointer, and the reasoning, measurements and plan live on the issue. Anything here is a claim to check
against the tree and the issue before acting on it.

**Keep it short and keep it public.** When an item closes, delete it. When you learn something
durable, put it in `CLAUDE.md`, `DECISIONS.md`, `OUT_OF_SCOPE.md` or the issue rather than here. This repo
is public, so nothing naming a customer, their boards or tools, or a private path belongs in this
file. That material goes in gitignored `HANDOFF*.md` notes.

Last pruned 2026-12-01, at `461560eb`.

## At a glance

**Mission #2032 is active** (2026-12-01), to find anything on a board by typing and measure it, as
fast as the board's own tool, at 5 of 16. Its exercise, `make exercise-board-analysis`, last ran
clean on 2026-12-02 at `397cf6a2`: every open and find step passed on Jetson but the wasm reload,
which runs 0.49 to 0.53 s against 500 ms (#2040). Two runs after PR 2050 could not run cleanly under
load from other work; #2053 makes the exercise skip judging on a loaded machine. PRs 2046 and 2050
serve a board's geometry and its schematic-joined keys by content key over cacheable GETs, so a
reload reads both from the browser's cache and a schematic edit refetches only the keys. Next is
#2027, whose engine-call-or-layer-data question is on the issue. #2052 holds the find box's open
decisions (fuzzy rules, patterns across sheets, Command-F). Mission #2033 (onboarding, import from
GitHub at import time only) is next in a second worktree, at #2036.

**Mission #1708 is paused** at 47 of 51, four P3 tickets left, to run agni check on a real board
and trust every verdict. Its exercise is `make exercise-checks` (#1712), which holds Glasgow revC3's and Jetson's
verdicts to the hand-audited files in `cmd/agni/testdata/verdict-audit`. It last ran on 2026-12-01
at `a571109e`, after PR 2011, with every audited verdict matching and no false positive. Its six
`fet-vgs-gate-rail` verdicts on Jetson are not audited yet. It audits
`check --verdicts` only, so a checklist item's outcome is outside it. It also
holds the KiCad-mirrored rules to kicad-cli ERC and DRC (#1932). The oracles are
`cmd/agni/testdata/verdict-audit/*.kicad.oracle`, and `hack/kicad_oracle.sh` regenerates them.
Each disagreement needs an audit row or a line in `*.kicad-differences.tsv`. Every verdict the demo videos show (`verdict-audit/demo-shots.yaml`, #1933) needs an audit row too. `TestVerdictAuditServerParity` holds a
server's verdicts on both boards to the CLI's, over `check --remote` and a stored design (#1922). The audit runs Jetson with
`examples/jetson-project/params`. Before blaming a clamp or a connector in an audit row, check
`component.dnp`, since two of the first rows were parts never fitted (`build/check-rule.md`).

#1799 (enterprise) closed on 2026-11-23, and CI keeps running `make exercise-enterprise`,
`exercise-enterprise-bundle` and `kind-up exercise-enterprise-helm`. `guide/deploying/` walks an
admin through it, and nobody has followed it by hand on a fresh VM yet. v0.15.1 is the latest
release.

- **agni is on goapplib v0.7.48, oneauth v0.3.28, servicekit v0.2.8 and ci-actions v0.1.5.**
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
  may carry). #1710 has its exercise now, at 9 of 22, next #134. PR 2013 made a plane's
  hole bridging linear (#2009), PR 2019 restored the both-ways ear scan, and #2014 holds the
  ear-clipping cost left over. PR 2015 packs a board's layers on demand (#2010), and PRs 2037 and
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

Mission #1708's queue, by `~/.claude/skills/retriage/queue.sh`. Next are the P3 tickets #143,
#420, #628 and #716. #143 and #628 may move to #1709, and nobody has decided yet. A board read's
plane nets are declared rails (PR 1995), and so are its poured nets whose names read as supplies
(PR 2011), so bulk-cap judges BeagleBone-AI, pc069, OSP and foxbms. On both foxbms boards it fails
`SUPPLY_EXT_2`, an external supply with no capacitor on the board, and nobody has audited that yet.
fet-vdss judges a FET's drain and source rails, and `fet-vgs-gate-rail` judges its gate rail. A lossy read's gate now names the nets it cannot decide as `undecided` context
(PR 1985). `agni results --compare --renames` now joins two runs' verdicts across
a net rename, and a review document keeps each item's verdict outcomes (PRs 1979, 1983).

Later work is #370 then
#373, #380, #456, #374, #716. The query language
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
