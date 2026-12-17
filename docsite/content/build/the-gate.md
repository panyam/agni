---
title: Running the gate
---

`make testall` is the full gate. It is `testall-core` plus `make browser-test`, and `testall-core`
is `make testall-test`, `make testall-scan` and `make testall-docs`. CI runs the leaves as parallel
jobs, so a PR waits for its slowest job and not for the sum.

{{ includeFile "figures/build-the-gate-targets.svg" }}

- `testall-stores` reruns the store tests on sqlite, postgres and the Datastore emulator in Docker
  (agni issue 1733). Each backend shards `cmd/agni` through `hack/go_test.sh`. On 12 cores or more
  the backends run at once, and `TEST_STORE_JOBS=1` runs them one at a time (agni issue 2054).
- CI's `testall-stores` job runs postgres alone, with `BACKENDS=postgres`. Multi-replica deployments
  use postgres, and sqlite shares its gorm code. `stores-release.yml` runs sqlite and Datastore on a
  release, by hand, and on a change to `internal/records`, `internal/sqlschema`,
  `internal/storeurl`, `hack/test_stores.sh`, `go.mod` or `go.sum`.
- `make test` runs `cmd/agni`'s tests as one process per 4 cores, at most 4, beside the other
  packages (`hack/go_test.sh`, agni issues 2049 and 2058). The CLI keeps per-run state in globals and
  the environment, so its tests cannot share a process in parallel. `TEST_SHARDS=1 make test` runs
  one `go test ./...`.
- A change to only the README, the changelog, NEXTSTEPS.md, the release notes or the conduct and
  security pages skips the gate (`paths-ignore` in `.github/workflows/ci.yml`).
- The `windows` workflow runs every Go test on Windows, lists each skip with its reason, and serves
  a built `agni.exe` to headless Chromium (`web/browser/smoke.mjs`, agni issue 1595). A test that
  cannot pass there skips and says why. Go reports any writable Windows file as 0666, so a test
  checks a mode such as 0600 only off Windows (agni 1779).

Green means ship-ready. It also lies to you in three specific ways, and most of this page is about
them.

## What a pull request runs

A PR's run picks its jobs from its diff (agni issue 2544). `make ci-changes` runs ciaffected from
panyam/devloop, and `ci/affected.yaml` maps paths and Go packages to groups. A job whose group the
diff doesn't reach skips. A file the map doesn't name selects every group.

{{ includeFile "figures/build-the-gate-ci-runs.svg" }}

- Each job restores its own Go cache from the newest main run of that job, keyed on the samples pin.
  `go test` reuses a result only while the files its tests opened keep their size and mtime, so on
  CI `hack/stable_mtimes.py` sets every tracked file's mtime from its content.
- devci's merge queue merges the PRs labelled `queue`, tests `mq/batch-<sha>`, and moves main there
  only once every check passes (panyam/devloop#122). A batch sets `GOFLAGS=-count=1`, because
  `go test` doesn't check files outside the module, such as the remote samples.
- `make ci-changes BASE=origin/main` prints what your branch would run, with reasons.
- `ciaffected replay --fixture ci/affected_replay.json` checks the map against past PR failures.

## Some boards are fetched, not committed

`make samples` downloads a pinned tarball from
[agni-samples](https://github.com/panyam/agni-samples) into `tools/samples/`, which is gitignored.
The boards are real designs under their own licences (Apache-2.0, CERN-OHL-P), so keeping them out keeps this repo
uniformly Apache-2.0. Every fixture we authored was built to the reader's own assumptions. The first
real board found three reader bugs.

| Target | Artifacts it fetches | In the gate |
|---|---|---|
| `make samples` | `tutorial-board`, one board's schematics, about 3MB | yes |
| `make samples-oracle` | adds `oracle-corpus` (every board's copper, about 19MB), `odb-altium`, `allegro`, `cadence-exports`, `altium`, `kicad-models` and `remote-boards` | yes |
| `make odb-oracle` | adds `odb-kicad` | no |
| `make samples-revisions` | `revisions`, later revisions of the corpus's boards | no |

`remote-boards` comes from the publishers' repos through a cache in `~/.cache/agni/samples` (agni
1446). Each artifact has its own stamp, so the targets compose and never wipe each other's corpus.

To bump `hack/samples.pin`:

1. Change the version.
2. Replace each checksum with the one from the release's `SHA256SUMS`.
3. Run `make samples`. The stamp hashes the pin file, so the edit re-fetches.

**The fetch has no offline mode, and that is deliberate.** `hack/fetch_samples.sh` exits non-zero on
a failed download, a checksum mismatch, or a tarball with no schematics. A test over a missing corpus
passes over an empty set and reads green. For the same reason a test that reads the corpus calls
`t.Fatalf` when it is absent, never `t.Skip` (agni 591).

A checksum mismatch means the artifact changed or the download was corrupted. Find out which before
you touch the pin, since a released artifact is meant to be immutable.

## A fixture that exists twice is checked against its twin

`fixture-copies-check` reads `hack/fixture_copies.txt`, which declares 30 groups of files meant to be
byte-identical. It fails on two things.

1. A declared group has drifted.
2. A copy exists in the tree that the manifest does not declare.

`demo/showcase.passes.kicad_pro` lost three commits of net-class work while the conformance copy
kept them, and every check passed from either file (agni issue 509). The check cannot infer which
files are MEANT to match. `twosheet.fires` and `hier_root` differ only in the sheet filename each
names, and must differ. So the manifest declares intent and the check enforces it.

- On a red, fix by hand. The check names both paths and does not know which is right.
- `hack/fixture_copies_check.sh --dump` prints the tree's copy groups for SEEDING an entry. It writes
  nothing, and it drops a drifted group, because two files that differ are no longer a copy.
- It reads unstaged files too, so it has no commit-first trap.

## The architectural constraints are tests, not a checklist

`CONSTRAINTS.md` holds C1 to C38, and twenty-four of them fail the gate under `go test ./...`. No
target names them, and they are not advisory. What a constraint's test READS decides where it lives.

| Reads | Home | Examples |
|---|---|---|
| the package graph, or the module | `deps_test.go` at the repo root | C13's embedding surface, C17's reader tier, C18's `go.mod`, C30's rule primitive, C38's browser engine |
| one package's own rule | a test beside that package | C13's transport clause in `service/transport_guard_test.go`, C29 in `core/facts`, C19 as `hack/ir_model_check.sh` |
| a line of source somewhere nobody would think to guard | `internal/constraints` | C6, C12, C20, C22, C24, C25, C28, C33 |
| what two surfaces print for one answer | a parity test beside the surface | C35 in `cmd/agni/tabulate_test.go`, and its Python ratchet |

The other thirteen are REVIEW questions and say so, and C15 is a tombstone merged into C17. C5 asks
whether an ingestion path was approved, a fact about a conversation. A proxy test for one would pass
and read as the rule holding. `DECISIONS.md` has the reasoning under "A constraint's Verify is a
test, or it says why it cannot be".

**A new rule owes a test, never a command typed into the document.** The September 2026 audit found
typed `grep` Verifies that matched clean code, could not fail, or pointed at merged work. Two shapes
are worth copying.

1. A graph or single-writer check needs a POSITIVE CONTROL, so a rename that leaves its pattern
   matching nothing fails instead of passing vacuously.
2. When no sweep can express the invariant, use a RATCHET with an allowlist. C24 wants "the raw unit
   is never COMPARED outside `core/param`". The test lists the two display sites, and a reviewer sees
   any new one added.

Red-check every one, per [evidence](../evidence/). Break the thing it guards, watch it fail, and put
it back.

## Generated captures are checked by REGENERATING them

`tutorial-runs-check` deletes every `docsite/content/**/runs/*.output`, rebuilds them, and fails on
any difference, in about 15 seconds. Regenerating is the only check that works. A capture's stamp
hashes its spec and its fixture and never the engine.

{{ includeFile "figures/build-the-gate-capture-stamp.svg" }}

- **A gate stopped here leaves the captures deleted**, as dozens of ` D` lines in
  `docsite/content/`. Restore each with `git show HEAD:<path> > <path>` before committing.
- **It snapshots and restores**, so it has no commit-first trap and leaves the tree as it found it.
- **One capture is exempt**, in `hack/tutorial_runs_check.ignore`. The force layout differs between
  arm64 and amd64 (agni issue 472). A capture belongs there only when its command is not a function
  of this repo, never because it went stale.
- **It checks the capture, not the prose around it.** `05-your-interfaces.md` quoted
  `14 finding(s) ... 32 rule(s)` in a hand-written fence after the run moved to 27 and 36. When a
  change moves a capture, grep the docsite for the numbers that moved.
- **A spec that cannot render does NOT fail the docsite build.** `AgniRun` puts the error in the page
  and on stderr. `tutorial_runs_check.sh` prints that output when a capture did not regenerate at
  all, since a missing capture and a stale one look identical in a `diff -rq`.

**The images the docs embed get the same check.** `docsite-images-check` runs `docsite/images.sh`,
fails on any difference in about two seconds, and snapshots and restores. A reader change moved
every `data-net` on the Jetson Power drawing a day after it was committed (agni issue 453). Nothing
in `images.sh` may use `--layout force`. The two drawings on the demos page are copies of render
goldens, and `fixture-copies-check` holds them to those goldens.

**The GENERATOR has an ordering rule, and the checker does not.** Commit fixtures first, then run
`make tutorial-runs`. A stamp hashes the files git tracks in the fixture directory.

- `inputHash` refuses a fixture holding files git neither tracks nor ignores, and says to commit
  first (agni issue 588).
- The stamp leaves out files git ignores, such as the tutorial's own `make report` output (agni
  issue 357).
- A fixture under `tools/samples/` is ignored by design. Its stamp hashes `hack/samples.pin` and the
  fixture's path (agni issue 682), so a pin bump regenerates every capture that reads a fetched
  board. Regenerating one needs the board, and a run without it says to `make samples`.

**A file added to a fixture directory restamps every capture reading that directory, whatever the
file is for.** Adding bus fixtures to `readers/kicad/testdata/` restamped five captures. Commit such
a change, then run `make tutorial-runs`. `readers/kicad/oracle_corpus.baseline` sits outside that
directory for this reason.

| fixture directory | captures that read it |
|---|---:|
| `examples/jetson-project` | 40 |
| `examples/tutorial-project` | 34 |
| `cmd/agni/testdata/conformance` | 25 |
| `tools/samples/boards/jetson-agx-thor-baseboard` (fetched) | 13 |
| `examples/common/boards` | 11 |
| `demo` | 8 |
| `readers/kicad/testdata` | 6 |
| `cmd/agni/testdata/intent` | 4 |

## Building a module is not the same as the module being tidy

`tidyall-check` runs `go mod tidy` over every `go.mod` in the repo and fails on any difference. It
costs about 5 seconds and runs first in `testall-go`, ahead of a confusing `examples-test` failure.
An untidy module keeps building until a later change needs a requirement it never recorded. The
examples are separate modules on purpose (C10), and eleven of them had drifted before anyone looked.

It snapshots and restores rather than reading `git diff`. `git diff` misses drift whenever tidy
restores a file to HEAD's content, and it reports unrelated uncommitted edits as untidiness.

{{ includeFile "figures/build-the-gate-check-shapes.svg" }}

## The three traps

**1. Never judge it by a wrapper's status.** `make testall | tail` reports *tail's* exit code, so a
red gate reads green and an `&&` chain sails on. A task runner, a CI step or an agent harness that
reports its own completion does the same. Write the status into the log and read it there.

{{ includeFile "figures/build-the-gate-wrapper-status.svg" }}

    make testall > /tmp/t.log 2>&1; echo "EXIT=$?" >> /tmp/t.log

**2. `catalog-docs-check` is git-status-based**, so a regenerated docsite file that is not yet
COMMITTED reads as stale. A change to the shipped rule or relation catalog regenerates
`docsite/content/reference/`, so commit before the gate runs.

```mermaid
flowchart TB
    A["change a rule<br/>or a relation"] --> B["make catalog-docs"]
    B --> C(["git commit"])
    C --> D["make testall"]
    B -.->|"skip the commit"| X["guaranteed red<br/>that says nothing<br/>about your code"]
    classDef bad stroke-dasharray: 4 3;
    class X bad;
```

**3. `pnpm install` is per clone.** The web code is one pnpm workspace (`web/`, `web-shared/`,
`datasheet/web/`) with one lockfile at the root. After merging main, run `pnpm install` there if web
deps changed. A partly populated `node_modules` can survive a re-install, and the bundle then dies
inside a transitive dep. **When the second error differs from the first**, run
`rm -rf node_modules */node_modules datasheet/web/node_modules && pnpm install`. Match on the SHAPE,
a failure inside a dep you did not touch right after a checkout switch or a fresh clone.

## A red gate that is none of your business

**A server already listening on :8080 fails three verdict-link tests** on a tree that is fine.
`--server <url>` asks that server whether it serves the mount a link would name, and withholds the
link when it does not.

    note: http://localhost:8080 serves no mount named "demo", so every link would resolve to nothing

{{ includeFile "figures/build-the-gate-port-8080.svg" }}

- The trio is `TestVerdictRowsCarryAProofURL`, `TestEveryFormatComposesTheSameLink` and
  `TestAPlainPathThroughADeclaredMountIsLinkable`. Check the port before believing a failure there.
- A leaked server's command line names a binary under `~/Library/Caches/go-build` and
  `--mount demo=demo`. A development server worth keeping has neither.
- **Reproduce a suspected regression against unmodified `main` before reporting it.**
- **A check that greps the tree sees a nested checkout too.** An agent can leave a worktree under
  `.claude/worktrees/`, and `ir_model_check.sh` once found every producer twice. It skips that
  directory now.

## What the gate does NOT run

| Target | Why it is outside `testall` | Where it runs |
|---|---|---|
| `make vulncheck` | its answer changes without the code changing | weekly and on each release tag, `.github/workflows/vulncheck.yml` |
| `make oracle` | it needs the 19MB both-views corpus and `odb-kicad` | by hand |
| `make exercise-formats` | the same corpus (agni issue 1714) | by hand; `exercise-formats-check` holds its table step in the gate |
| the `windows` workflow | a Windows runner | `windows.yml`, beside the gate |

**`make vulncheck`** runs govulncheck over the root and `datasheet` modules through
`panyam/ci-actions/vulncheck`. A failure files an issue titled `vulncheck:`, or comments on the open
one. `make audit` runs it with `lint`, `seccheck` and `secrets`.

- Each scanner runs its tool through `go run` at the version the Makefile pins.
- gosec runs under the Go that `go.mod` names. Under a newer one its SSA-based rules (G115 and the
  taint rules) skip without a word.
- Fix a gosec finding or annotate its line as `// #nosec G<n> -- <why>`.
- Allowlist a gitleaks false positive by exact value in `.gitleaks.toml`.

**`make oracle`** reads a design's schematic our way and the netlist KiCad resolved from its
`.kicad_pcb`, and requires the two to agree on which pins share a net. It compares the PARTITION,
never net names or counts ([net solving](../../architecture/net-solving/#verification-method)).

- It asserts a COMMITTED BASELINE, `readers/kicad/oracle_corpus.baseline`, because reader defects are
  still open. A fix shrinks the file and a regression grows it.
- `AGNI_ORACLE_UPDATE=1 make oracle` rewrites the baseline.
- No corpus board crosses a sheet boundary with a bus vector. An in-gate pair guards that fix,
  `hier_busvec_root.kicad_sch` against kicad-cli's own netlist.

**`make exercise-formats`** runs `make oracle`'s tests with the Go halves of the Allegro, Altium and
ODB++ exercises, and keeps going when one fails. It prints one row per format and corpus file, read
from the `read:`, `compared:` and `gaps:` lines each oracle test logs to `go test -json`. A board
whose read failure the baseline holds still shows `does not read`.

| Format | What the row compares |
|---|---|
| OrCAD | Clay R6 against `pstxnet.dat`, the netlist Capture handed Allegro |
| IPC-2581 | parasdr's export against the Allegro board it came from |
| EDIF | Clay R6's `CLAYR6.EDF` holds only an older top page, so "no oracle" (agni issue 2099) |
| gEDA | a repo fixture against Lepton's netlist of it |
| xschem | neither a corpus file nor an oracle (agni issue 2098) |

OrCAD and IPC-2581 keep their differences in `readers/formats/testdata/cadence_oracle.baseline` and
run in the default suite too.

## The browser suite

```mermaid
flowchart LR
    J["web-test · jsdom<br/>zero-sized boxes, elementFromPoint answers<br/>nothing, no CSS rule has any effect"] --> JP["proves what a<br/>panel RENDERS"]
    B["browser-test · Chromium"] --> BP["proves what a<br/>reader can SEE"]
    JP -.->|"the gap a badge strip painted<br/>over two columns through"| BP
```

The browser suite runs inside `testall` and as five CI shards (agni issue 1147). It joined the gate
after v0.2.0 shipped a query box hidden behind the Trace tab while every jsdom assertion passed.

- Install a Chromium per machine with `cd web && pnpm exec playwright-core install chromium`, or set
  `CHROME_PATH`.
- CI points `CHROME_PATH` at the runner's Chrome through `panyam/ci-actions/setup-browser` (agni
  issue 1780). That Chrome moves with the runner image, so a layout spec can shift with no change
  here.
- It starts its own server on a kernel-picked port.
- `make hooks` installs an opt-in pre-push hook that runs it.

**Every spec on the suite's server shares one store**, and the run order changes with the shard. So
a spec picks what it acts on by state, such as the first finding still open, never by a name another
spec may have used (`ackform.spec.ts`). A spec that needs its own store starts its own server, as
`marks.spec.ts` does.

**A spec runs the CLI through a built binary, never `go run`.** `serve.ts` builds it, and `agniBin()`
in `web/browser/agnibin.ts` names it. A spec points `HOME` at an empty directory to keep a personal
`agni.yaml` out. Under `go run` that emptied Go's build cache, about 30 s per comparison test.

| To | Run |
|---|---|
| watch the suite in a visible Chrome | `HEADED=1`, with `SLOWMO=<ms>` to pace each action |
| walk mission #845's review on Jetson and write the step table | `make exercise-browser-review`, `WALK_DESIGN=gateway` for the small board |
| look at a viewer change by hand | `make try JOURNEY=<name>` (agni issue 1600) |

`review-walk.spec.ts` walks mission #845's review from checklist to saved report through the
viewer's review tour (`web/src/reviewtour.ts`). It asserts structure, not today's counts, and the
gate walks the small gateway board. In the gate a step fails when its tour hole misses its control,
or when the viewer reports no event for its action.

- `make exercise-browser-review` runs headed. You take each tour step while the walk checks it.
- `STEP_BY_STEP=0` has the walk take the tour itself.
- `HEADED=0` runs it headless and straight through, for a script or an agent logging the mission.

**`make try JOURNEY=<name>`** plays one journey from `web/browser/journeys.ts` in a visible Chrome,
with a recording's pace and captions, through goapplib's `tsappkit-walk`. Then it hands you the
browser until you close the window.
`make try` alone lists the journeys. It rebuilds the bundle and the wasm only when their sources
changed, and opens in SVG as the gate's headless pages do.

| Option | Effect |
|---|---|
| `UNTIL=<number or caption words>` | stops before a step so you take it yourself |
| `STEP=1` | waits for a Next button before each step |
| `DEMO_DESIGN=cut` | plays on the committed cut rather than Jetson's whole board |
| `RECORD=1` | records the window, your clicks included, to `/tmp/agni-demo/<name>-try.mp4`; close the window, not Chrome |
| `HANDOVER=0` | closes the browser when the journey ends |
| `HEADED=0` | records headless at 1920 by 1080 as `/tmp/agni-demo/<name>.mp4` for the docsite and README videos, with a screenshot per step and `guide.md` in `/tmp/agni-demo/<name>-walk`, and fails on a page error |

**A Chromium that is present can still be the wrong one.** Playwright pins a browser BUILD per
release. A cache holding only chromium 1243 fails `playwright-core` 1.62.1, which wants 1234, with
`Looks like Playwright was just installed or updated`. The cache in `~/.cache/ms-playwright` is per
MACHINE and `node_modules` is per clone, so another checkout can prune your revision. Read the wanted
revision from `web/node_modules/playwright-core/browsers.json` and re-run the install. It leaves
other revisions in place, and the system libraries need no `install-deps`.

**Add to it sparingly.** Anything assertable in jsdom belongs in `src/*.test.ts`. A test belongs here
only when its claim is about pixels. Read the layout traps in `build/evidence.md` first.

## What a run leaves behind

| Artifact | Why | What to do |
|---|---|---|
| `examples/render-board/render-board`, `examples/validate/validate` | built binaries | per-example `.gitignore` covers them; never `git add` |
| `readers/kicad/testdata/*.kicad_prl` | `kicad-cli` writes one beside ANY board it reads | ignored there; never part of a change |
| golden SVGs | fail by design on any render-affecting change | `go test ./core/render/ -run Golden -update`, then read the diff |

A value written INTO a committed file, like a capture's `#agni-run` stamp, has to be a function of
committed content. Otherwise no single value is correct for two people at once.

The `.kicad_prl` ignore rule covers `readers/kicad/testdata/` only. The two under
`cmd/agni/testdata/conformance/` are tracked on purpose, so a project read sees the full sibling set.
Point kicad-cli at a new folder and you add an ignore rule there. Stage by explicit path.

## Generated code

**After ANY proto change run `make proto`, `make proto-web`, `make proto-py`, `make proto-java` and
`make proto-rust`.** `make proto-check` fails the gate on any stale tree and names the command that
fixes it. It generates into a throwaway tree, so it has no commit-first trap. It also runs
`buf breaking` against the newest release tag ([compatibility](../compatibility/)). `proto` and
`proto-check` generate Go under the Go `go.mod` names (`GOTOOLCHAIN`), because `protoc-gen-go`
formats comments with the Go running it.

**Never hand-edit a generated file, and that includes reformatting it.** A commit that regrouped the
imports in `gen/go/agni/v1/param/param.pb.go` turned main red, and every open PR inherited the
failure. Edit the SOURCE and regenerate, and exclude `gen/` and the generated docsite directories
from any tree-wide sweep.

**An editor reporting the generated types as MISSING is usually a stale language server.** Check the
FILE and run `cd web && npx tsc --noEmit`, never trust the editor. Genuine staleness fails the gate.
