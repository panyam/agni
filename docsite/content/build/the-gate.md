---
title: Running the gate
---

`make testall` is the full gate. It has four parts, `make testall-test`, `make testall-scan`, `make
testall-docs` and `make browser-test`, and `testall-core` is the first three. CI runs them as parallel
jobs, and together they are exactly `testall`. `testall-go`, `testall-dist` and `testall-stores` run
as jobs, and `testall-web` and `testall-docs` share one job, `testall-web-docs`. `testall-stores` reruns the store tests on sqlite,
postgres and the Datastore emulator, which it starts in Docker (agni issue 1733). Each backend runs its packages through `hack/go_test.sh`, so `cmd/agni` is sharded there too. On 12 cores or more the three backends run at once, and `TEST_STORE_JOBS=1` runs them one at a time (agni issue 2054). Locally that took the stage from 272 s to 125 s. CI's `testall-stores` job runs postgres alone, with `BACKENDS=postgres`, since its 4-core runner ran the three one after another in about 10 minutes. `stores-release.yml` runs sqlite and Datastore, one job each, when a release is published, when it is dispatched by hand, and on a push or PR that changes the store code (`internal/records`, `internal/sqlschema`, `internal/storeurl`, `hack/test_stores.sh`, `go.mod` or `go.sum`). Postgres is the store multi-replica deployments use, and sqlite shares its gorm code. `browser-test` runs as five shards on five runners, each with `make
browser-test SHARD=i/5`. Each job restores its own Go cache, saved from the newest main run of that job and keyed on the samples pin. On CI `hack/stable_mtimes.py` gives every tracked file an mtime from its content, since `go test` reuses a package's result only while the files its tests opened keep their size and mtime. So a PR reruns the packages its change reaches, and `go test` reports the rest as cached. A merge-queue batch sets `GOFLAGS=-count=1` and reruns every test, because `go test` doesn't check files outside the module, such as the remote samples (agni issue 2544). A pull request's own run skips it. devci's merge queue merges the PRs labelled `queue` onto main, pushes the result to `mq/batch-<sha>`, and moves main there only once every check on it passes, `browser-test` included (panyam/devloop#122). Main runs it too. Inside `testall-go`, `make test` runs `cmd/agni`'s tests as several processes
beside the other packages (`hack/go_test.sh`, agni issue 2049), one per 4 cores and at most 4. CI's
4-core runner gets one, since the other packages already fill its cores (agni issue 2058). That package runs the CLI in-process, and the
CLI keeps per-run state in globals and the environment, so its tests cannot share a process in
parallel. `TEST_SHARDS=1 make test` runs one `go test ./...`. The split is only about wall time. The scanners and the tutorial
captures took about two and a half minutes each, in one job with the tests, so a PR waited for all of
them in a row. A pull request or a push to main that changes only the README, the changelog,
NEXTSTEPS.md, the release notes or the conduct and security pages skips the gate, since no test reads
them (`paths-ignore` in `.github/workflows/ci.yml`). A `windows` job runs beside them and is no
part of `testall` (agni issue 1595). It runs every Go test on a Windows runner, lists each skip with
its reason, and serves a built `agni.exe` on a drive-letter mount to headless Chromium
(`web/browser/smoke.mjs`). A test that cannot pass on Windows skips there and says why. Windows has
no Unix file modes, and Go reports any writable file there as 0666, so a test checks a mode such as
0600 only off Windows (agni 1779). Green means
ship-ready. It also lies to you in three specific ways, and most of this page is about them.

A pull request's run picks its jobs from its diff (agni issue 2544). `make ci-changes` runs
ciaffected from panyam/devloop over the files the PR changed since its base. `ci/affected.yaml` maps
paths and Go packages to the groups that read them. A job whose group the diff doesn't reach skips.
`testall-go` and `testall-stores` test only the affected Go packages. A file the map doesn't name
selects every group. A merge-queue batch and main run every group, so a miss fails a batch and never
reaches main. `make ci-changes BASE=origin/main` prints what your branch would run, with reasons.
`ciaffected replay --fixture ci/affected_replay.json` checks the map against past PR failures.

```mermaid
flowchart LR
    T(["make testall"])
    T --> V["vet<br/>lint<br/>seccheck<br/>secrets<br/>ir-model-check<br/>fixture-copies-check"]
    T --> E["test<br/>examples-test<br/>docsite-test"]
    T --> W["ui<br/>web-test<br/>browser-test"]
    T --> P["python-test<br/>python-dist-check"]
    T --> G["proto-check<br/>catalog-docs-check<br/>tutorial-runs-check<br/>docsite-images-check<br/>tidyall-check"]
    V --- Vn["Go hygiene, staticcheck, gosec,<br/>gitleaks, C19 ratchet,<br/>duplicated fixtures"]
    E --- En["engine, example modules, docsite wiring"]
    W --- Wn["bundle, typecheck, vitest,<br/>layout in a real Chromium"]
    G --- Gn["generated trees and module manifests<br/>still match their source"]
    P --- Pn["the Python client, CLI and<br/>server asked the same question,<br/>and the wheel PyPI would get"]
    O(["make oracle"]) --- On["KiCad against real boards.<br/>NOT in the gate."]
    classDef note fill:none,stroke:none;
    classDef out stroke-dasharray: 4 3;
    class Vn,En,Wn,Gn,Pn,On note;
    class O,On out;
```

## Some boards are fetched, not committed

`make samples` downloads a pinned tarball from
[agni-samples](https://github.com/panyam/agni-samples) and extracts it into `tools/samples/`, which is
gitignored. `testall` depends on it, so the gate always has the corpus.

Those boards are real designs published by other people, each under its own licence (Apache-2.0,
CERN-OHL-P). We keep them out of this tree, so this repo is uniformly Apache-2.0. They are
worth having because every fixture we authored was built to the reader's own assumptions, so none of
them can catch an assumption that is wrong. The first one added found three reader bugs.

`hack/samples.pin` names the release and carries a checksum per artifact. To bump it, change the
version, replace the checksums with the ones from the release's `SHA256SUMS`, and run `make samples`.
The stamp is a hash of the pin file, so editing it re-fetches without anyone remembering to clean.

**The fetch has no offline mode, and that is deliberate.** Every failure path in
`hack/fetch_samples.sh` exits non-zero: a download that fails, a checksum that does not match, a
tarball that extracts to no schematics. Imagine the corpus quietly failed to arrive. A test that
reads it then passes over an empty set rather than failing, so a missing corpus would read as a
green gate.

A checksum mismatch means the published artifact changed or the download was corrupted. Do not update
the pin to match without establishing which, because a released artifact is meant to be immutable.

There are four tarballs, each with its own stamp so the targets compose. `tutorial-board` is one
board's schematics, about 3MB. `oracle-corpus` adds every board's copper for the reader
cross-checks, about 19MB. `odb-altium` holds foxBMS's Altium-written ODB++ jobs. The gate fetches
those three through `make samples-oracle`, and `make odb-oracle` adds `odb-kicad`.

Each artifact has its own stamp. An earlier version kept one stamp over the requested SET, and
`make samples` and `make samples-oracle` then alternated, each wiping what the other had fetched. So
`make testall` deleted a corpus. A cross-view test needed that corpus, so the test skipped, and it
ran on nobody's machine for as long as it existed. A skipped test reports the same green as a
passing one. So the tests that read the corpus now call `t.Fatalf` when it is absent rather than
`t.Skip`.

## A fixture that exists twice is checked against its twin

`fixture-copies-check` reads `hack/fixture_copies.txt`, which declares every group of files meant to
be byte-identical, and fails on two things: a declared group that has drifted, and a copy in the tree
that the manifest does not declare.

The second half keeps the manifest complete. Twenty-four groups are declared, so duplication here is
a habit rather than an accident, and the failure it guards against is a false green rather than a
missing check. `demo/showcase.passes.kicad_pro` was a snapshot. It lost three commits of net-class
work while the conformance copy kept them. Every check in the repo passed from either file, because
none of them compared the two (agni issue 509).

It cannot infer which files are MEANT to match, and that is settled rather than pending. The tree is
full of near-twins that must differ: `tjunc.fires` against `tjunc_labeled` and `tjunc_dotted`,
`rev-a` against `rev-b`, `twosheet.fires` against `hier_root`. The last two are identical except for
the sheet filename each one names. Nothing in the content separates those from a copy that drifted,
so the manifest declares intent and the check enforces it.

On a red, fix by hand. The check names both paths and does not know which is right.
`hack/fixture_copies_check.sh --dump` prints the tree's copy groups for SEEDING a new entry, writes
nothing, and would drop a drifted group rather than repair it, because two files that differ are no
longer a copy.

It reads new unstaged files as well as committed ones, so it has no commit-first trap.

## The architectural constraints are tests, not a checklist

`CONSTRAINTS.md` holds C1 to C38, and twenty-four of them fail the gate. They run under
`go test ./...` rather than a target of their own, so nothing in the diagram above names them. That
absence is easy to read as the document being advisory. It is not.

What a constraint's test READS decides where the test lives.

| Reads | Home | Examples |
|---|---|---|
| the package graph, or the module | `deps_test.go` at the repo root | C13's embedding surface, C17's reader tier, C18's `go.mod`, C30's rule primitive, C38's browser engine |
| one package's own rule | a test beside that package | C13's transport clause in `service/transport_guard_test.go`, C29 in `core/facts`, C19 as `hack/ir_model_check.sh` |
| a line of source somewhere nobody would think to guard | `internal/constraints` | C6, C12, C20, C22, C24, C25, C28, C33 |
| what two surfaces print for one answer | a parity test beside the surface | C35 in `cmd/agni/tabulate_test.go`, and its Python ratchet |

The other thirteen are REVIEW questions and say so, and C15 is a tombstone merged into C17. C5 asks
whether an ingestion path was approved, and that is a fact about a conversation. C21 forbids
sourcing component identity from a geometry model, and a rule that did would compile and pass. A
proxy test for those would pass and read as the rule holding, which is worse than prose. The
reasoning is in `DECISIONS.md`, under "A constraint's Verify is a test, or it says why it cannot
be".

**A new rule owes a test, never a command typed into the document.** The September 2026 audit read
every constraint against the tree and found that a Verify written as a `grep` rots in four distinct
ways. Two returned hits on clean code, because the tree beneath them had grown legitimate new call
sites. Two deferred themselves to work that had since merged. One could not fail at all, because it
grepped code in a separate Go module. And two rules had no Verify while the tree already
violated them, both found by reading rather than by anything failing. Both halves of a structural
violation compile and pass, so nothing surfaces one until somebody re-reads the rule.

Two shapes are worth copying when you write one. A graph or single-writer check needs a POSITIVE
CONTROL, so a pattern that matches nothing fails instead of reading as clean. A rename can leave
such a check matching nothing, and the control then fails it rather than letting it pass vacuously.
And when the invariant is narrower than anything a sweep can express, use a RATCHET with an
allowlist rather than weakening it. C24 wants "the raw unit is never COMPARED outside
`core/param`", but no sweep can tell a comparison from a display. So the test lists the two display
sites, and a new one has to be added there on purpose. A reviewer sees it in that addition.

Red-check every one of them, per [evidence](../evidence/): break the thing it guards, watch it fail,
put it back.

## Generated captures are checked by REGENERATING them

`tutorial-runs-check` deletes every `docsite/content/**/runs/*.output`, rebuilds them, and fails on
any difference. It costs about 15 seconds. A gate stopped during this step leaves the captures
deleted, so `git status` shows dozens of ` D` lines in `docsite/content/`. Restore each with `git
show HEAD:<path> > <path>` before committing anything from that tree.

Regenerating is the only thing that works, because a capture's freshness stamp hashes its SPEC and
its FIXTURE and never the engine. An engine change that alters output leaves every stamp valid, so
an ordinary docsite build rewrites nothing. When we changed the coverage line's wording, a plain
build rewrote 0 captures and a forced regeneration rewrote 12. A capture edited BY HAND keeps its
stamp too, and used to pass the entire gate.

One capture is exempt, listed with its reason in `hack/tutorial_runs_check.ignore`. The force layout is
not bit-identical across architectures (agni issue 472), so `agni render --compare` legitimately
answers differently on arm64 and amd64 and no amount of regenerating makes it agree. That file is the
gate's only exemption. A capture belongs in it only when its command is not a function of this repo,
and never because it went stale.

**It checks the capture and not the prose around it.** Imagine a page that quotes a run's last line
in a hand-written fence. The page keeps whatever numbers it was written with, because the check
regenerates `*.output` files and never reads the markdown citing them. `05-your-interfaces.md`
carried `14 finding(s) ... 32 rule(s)` through a change that moved the run to 27 and 36, and the
gate was green the whole time. When a change moves a capture, grep the docsite for the numbers that
moved before believing the tutorials still read correctly.

**The images the docs embed get the same check.** `docsite-images-check` runs `docsite/images.sh`,
which renders the board drawings shown in the tutorial and the `learn/` chapters. It fails on any
difference, in about two seconds. A reader change made it necessary, not a renderer one. The change
"Name KiCad nets as KiCad does" moved every `data-net` on the Jetson Power sheet a day after that
drawing was committed, and no stamp over the renderer would have seen it (agni issue 453). The two
drawings on the demos page are copies of render goldens, so `fixture-copies-check` holds them to
those goldens, and the render tests keep the goldens current. Nothing in `images.sh` may use
`--layout force`, for the reason above. Every other layout and every faithful sheet renders
byte-identical on arm64 and amd64, now that a rotated label's pivot prints at one decimal like the
coordinates around it.

It snapshots and restores, so it carries no commit-first trap and leaves the tree as it found it
whether it passes or fails. That matters more here than for the catalog, because captures move on any
fixture or output change and the natural loop is to regenerate and run the gate before committing.

**The GENERATOR has an ordering rule, and the checker does not.** A stamp hashes `git ls-files` for
the fixture directory, so it is a hash of COMMITTED content and of the tracked file LIST. Say you run
`make tutorial-runs` before you commit a new fixture file. It computes a stamp that does not know
about that file, and the gate then goes red after you commit. Commit the fixtures first, regenerate
second.

**That ordering is now enforced rather than remembered** (agni issue 588). `inputHash` refuses a
fixture holding files git neither tracks nor ignores, naming them and saying to commit first, so the
local run fails the way CI would instead of passing and failing one push later. Before the check
existed, the trap cost three branches in one session, twice right after the person had described
it. The stamp still leaves out files git IGNORES. Counting them caused agni issue 357. There the
tutorial's own `make report` output meant everyone who had followed the tutorial rewrote the
committed stamp on every gate run. `--exclude-standard` separates generated output, which nobody
commits, from a fixture file somebody forgot to commit.

**A fixture under `tools/samples/` is meant to be ignored**, because `make samples`
fetches it and the boards carry their own licences. A directory holding no tracked file at all is
refused, so for a fetched board the stamp hashes `hack/samples.pin` and the fixture's path in place
of the content (agni issue 682). A pin bump therefore regenerates every capture that reads a fetched
board, including the ones whose board did not change, since the pin names artifacts rather than
boards. The docs workflow never fetches a corpus, and the stamp needs none on disk, so the workflow
can still tell a current capture from a stale one. Only regenerating needs the board, and a run
without it says to `make samples`.

A spec that cannot render does NOT fail the docsite build, because `AgniRun` deliberately puts the
error in the page, on the theory that a tutorial showing an error is a tutorial someone fixes. It
also writes to stderr now, because an operator running the build otherwise sees nothing at all.
`tutorial_runs_check.sh` keeps that output, and prints it when a capture did not regenerate at all,
as opposed to merely changing. A MISSING capture and a stale one look identical in a `diff -rq` and
want opposite responses.

Because a stamp hashes every tracked file in its fixture directory, **a file added to a fixture
directory restamps every capture reading that directory, whatever the file is for.** The directories
are shared test-data trees, not per-capture folders, so an addition made for an unrelated reason
moves captures that have nothing to do with it. Adding bus fixtures to `readers/kicad/testdata/`
restamped five captures across `guide/` and `learn/`.

| fixture directory | captures that read it |
|---|---:|
| `examples/tutorial-project` | 61 |
| `cmd/agni/testdata/conformance` | 25 |
| `demo` | 8 |
| `readers/kicad/testdata` | 6 |
| `cmd/agni/testdata/intent` | 4 |
| `examples/common/boards` | 3 |

`readers/kicad/oracle_corpus.baseline` used to sit in `readers/kicad/testdata/`, so regenerating it
churned those five captures for no reason anyone could act on. We moved it out to break that. The
coupling is gone in both directions now, so a reader fix that shrinks the baseline no longer moves
the captures, while a change touching the fixtures still needs its own `make tutorial-runs` after
the commit.

## Building a module is not the same as the module being tidy

`tidyall-check` runs `go mod tidy` over the root module and every example module, and fails on any
difference. It costs about 5 seconds and runs near the front, so "updates to go.mod needed" is
diagnosed there rather than surfacing later as a confusing `examples-test` failure.

It exists because the gate built every module and never asked whether one was tidy, and those are
different questions. An untidy module keeps building until some later change happens to need a
requirement, and the module never recorded it. So the drift is invisible for exactly as long as
nobody adds a dependency. **Eleven of the example modules had drifted this way before anyone
looked.** They surfaced by accident, when promoting one root dependency to direct made
`examples-test` fail with "updates to go.mod needed", and the tidy that fixed it swept up years of
accumulated drift in the same commit.

The examples are separate modules on purpose (C10). That keeps demokit and its terminal-UI
dependencies out of the engine's `go.mod`. So each example carries its own resolved graph, and
nothing recomputed them together.

**It snapshots and restores rather than reading `git status`**, as `tutorial-runs-check` does and for
the same reason. Reaching for `git diff` here is wrong twice over. We found both ways by
deliberately drifting a manifest and watching an early version pass. `git diff` misses the drift
whenever tidy happens to restore a file to what HEAD already had. It also reports every unrelated
uncommitted edit as untidiness. That would bring back the regenerate → commit → gate ordering, and
this shape exists to avoid it.

## The three traps

**Never judge it by a wrapper's status.** `make testall | tail` reports *tail's* exit code, so a red
gate reads green and an `&&` chain sails on. Twice now. The pipe is the common instance and not the
only one. A task runner, a CI step or an agent harness can run the gate on your behalf and then
report its own completion, and that report is about ITSELF. One such wrapper announced
success for a run whose `browser-test` had failed, and the run's own status was sitting in the log.
Write the status into the log and read it from there, so the number you read came from make:

    make testall > /tmp/t.log 2>&1; echo "EXIT=$?" >> /tmp/t.log

**`catalog-docs-check` is git-status-based**, so a regenerated docsite file that is not yet COMMITTED
reads as stale. Anything touching the shipped rule or relation catalog regenerates
`docsite/content/reference/`, so you have to commit before the gate runs:

```mermaid
flowchart TB
    A["change a rule<br/>or a relation"] --> B["make catalog-docs"]
    B --> C(["git commit"])
    C --> D["make testall"]
    B -.->|"skip the commit"| X["guaranteed red<br/>that says nothing<br/>about your code"]
    classDef bad stroke-dasharray: 4 3;
    class X bad;
```

**`pnpm install` is per clone**, and this has bitten four times. After merging main, run `pnpm install`
at the repo root if web deps changed; the web code is one pnpm workspace (`web/`, `web-shared/`,
`datasheet/web/`) with one lockfile there. A plain re-install can be INSUFFICIENT, because a partially-populated
`node_modules` survives it and the bundle dies deep inside a transitive dep, which reads as a code bug
rather than a toolchain one. **When the second error differs from the first**, stop re-installing and
go to `rm -rf node_modules */node_modules datasheet/web/node_modules && pnpm install`. Match on the
SHAPE and not on the message. The shape is a failure inside a dep you did not touch, right after a
checkout switch or a fresh clone.

## A red gate that is none of your business

The three above are ways to misread the gate's colour. This one is a red on a tree that is fine, and
it wasted an afternoon being mistaken for a regression on `main`.

**A server already listening on :8080 fails three verdict-link tests.** `--server <url>` asks the server
at that address whether it serves the mount a link would name, and withholds the link when the answer
is no. That is the feature working. But say a development `agni serve` is still running from
earlier. It answers the probe, it does not serve the tests' `demo` mount, and every link is
withheld:

    note: http://localhost:8080 serves no mount named "demo", so every link would resolve to nothing

`TestVerdictRowsCarryAProofURL`, `TestEveryFormatComposesTheSameLink` and
`TestAPlainPathThroughADeclaredMountIsLinkable` then fail on a tree that is fine. Before believing a
failure in that trio, check the port.

**The server does not have to be one you started.** A gate run that dies partway can leave its own
`agni serve` behind, and the next run then fails this trio because of the previous run. Its command
line names a binary under `~/Library/Caches/go-build` and the tests' own `--mount demo=demo`. Those
two tell a leaked server from a development server worth keeping. `lsof -nP -iTCP:8080
-sTCP:LISTEN` is the whole diagnosis. More generally, this suite reaches out of the process, so
**reproduce a suspected regression against unmodified `main` before reporting it**. Reproducing
turned this one from a bug report into a `pkill`.

**A gate that greps the tree sees a nested checkout too.** An agent that finishes inside this repo
can leave a git worktree under `.claude/worktrees/`, a second full copy of the source.
`ir_model_check.sh` then found every reader's producer twice and failed. It skips that directory
now. Like the stamp trap, it came from a check reading the working directory rather than the commit.

## What the gate does NOT run

`make vulncheck` runs govulncheck over the root and `datasheet` modules, and is outside `testall`
because its answer changes without the code changing. The advisory database moves on its own, so a
scan on every pull request would mostly re-answer last week's question and still miss an advisory
published between pull requests. `.github/workflows/vulncheck.yml` runs it weekly and on each
release tag through `panyam/ci-actions/vulncheck`. A failure files an issue titled `vulncheck:`,
or comments on the open one, and `make audit` runs it with the three scanners the
gate does run. The three are `lint`, `seccheck` and `secrets`. Each runs its tool through `go run`
at the version the Makefile pins, so nothing has to be installed. gosec runs under the Go that
`go.mod` names, because under a newer one its SSA-based rules (G115 and the taint rules) skip
without a word. A gosec finding is fixed or annotated on its line as `// #nosec G<n> -- <why>`, and
a gitleaks false positive is allowlisted by exact value in `.gitleaks.toml`.

`make oracle` cross-checks the KiCad reader against real boards, and is outside `testall` because of
what it costs. It reads a design's schematic our way. It reads the netlist KiCad itself resolved
from the same design's `.kicad_pcb`. It then requires the two to agree on which pins share a net.
That needs the 19MB both-views corpus, so the target pulls it first.

It compares the PARTITION, never net names and never counts, for the reasons [net
solving](../../architecture/net-solving/#verification-method) gives.

It asserts a COMMITTED BASELINE of the disagreements rather than demanding zero, because several
reader defects are still open and a test that has never passed teaches nothing.
`readers/kicad/oracle_corpus.baseline` names the nets we still get wrong, so a fix shrinks the file
and a regression grows it; `AGNI_ORACLE_UPDATE=1 make oracle` rewrites it. Two boards are not a
survey. The file records that neither board crosses a sheet boundary with a bus vector, so the
baseline does not move when that fix is reverted. An in-gate fixture pair guards that fix instead,
`hier_busvec_root.kicad_sch` against kicad-cli's own netlist.

`make exercise-formats` runs `make oracle`'s tests with the Go halves of the Allegro, Altium and
ODB++ exercises, and is outside `testall` for the same corpus (agni issue 1714). It keeps going when
one fails. It prints one row per format and corpus file, with what read, what was compared and a
verdict. OrCAD reads Clay R6 and compares with `pstxnet.dat`, the netlist Capture handed Allegro.
IPC-2581 compares parasdr's export with the Allegro board it came from. Those two hold their
differences in `readers/formats/testdata/cadence_oracle.baseline` and run in the default suite too.
The corpus's one EDIF file, Clay R6's `CLAYR6.EDF`, holds only the top page of an older revision,
so its row reads it and says "no oracle" (agni issue 2099). gEDA has no corpus file, so its row is a
repo fixture against Lepton's netlist of it, and xschem's row says it has neither (agni issue 2098). Each oracle test logs `read:`, `compared:`
and `gaps:` lines per corpus file, and the script reads them out of `go test -json`. A board whose
read failure the baseline holds still shows `does not read`. The gate holds the table step to canned
input in `exercise-formats-check`.

```mermaid
flowchart LR
    J["web-test · jsdom<br/>zero-sized boxes, elementFromPoint answers<br/>nothing, no CSS rule has any effect"] --> JP["proves what a<br/>panel RENDERS"]
    B["browser-test · Chromium"] --> BP["proves what a<br/>reader can SEE"]
    JP -.->|"the gap a badge strip painted<br/>over two columns through"| BP
```

The browser suite runs inside `testall`, and in CI as a job of its own beside the rest of the gate
(agni issue 1147). It needs a Chromium installed per machine (`cd web && pnpm
exec playwright-core install chromium`). Set `CHROME_PATH` to use another Chrome. CI points it at
the runner's own Chrome through `panyam/ci-actions/setup-browser`, so no job downloads a browser
(agni issue 1780). The runner's Chrome moves with the runner image, not with `playwright-core`, so a
layout spec can shift on an image update with no change here. It starts its own server
on a kernel-picked port, so it will not fight a dev server you already have. `make hooks` installs an
opt-in pre-push hook that runs it before a push leaves your machine.

**Every spec on the suite's server shares one store.** A walk that acknowledges a finding or keeps a
mark leaves it there for every spec after it, and the run order changes with the shard. So a spec
picks what it acts on by state, such as the first finding still open to acknowledge, never by a
name another spec may have used (`ackform.spec.ts`). A spec that needs a store of its own starts a
server of its own, as `marks.spec.ts` does.

**A spec runs the CLI through a built binary, never `go run`.** `serve.ts` builds it, and `agniBin()`
in `web/browser/agnibin.ts` names the binary to use. A spec points `HOME` at an empty directory to
keep a personal `agni.yaml` out of the run. Under `go run` that also points Go's build cache at the
empty directory, so every call rebuilt agni from nothing. That was about 30 s per comparison test on
a CI runner and most of the suite's six minutes.

`HEADED=1` runs the suite in a visible Chrome, and `SLOWMO=<ms>` paces each action. Watching a paced
run is the quickest way to see why a layout assertion failed. One spec is a walk rather than a
layout check. `review-walk.spec.ts` goes through mission #845's review from checklist to saved
report, asserting structure rather than today's counts. The gate walks the tutorial project's small
gateway board. `make exercise-browser-review` runs the same spec on Jetson (`WALK_DESIGN=gateway`
for the small one) and writes the step table for the mission log. The walk takes the viewer's review
tour (`web/src/reviewtour.ts`). The default is headed. You then do each tour step yourself while the
walk checks the result, and the walk's own steps stop to say what they check. `STEP_BY_STEP=0` has
the walk take the tour itself. `HEADED=0` runs it headless and straight through, and a script or an
agent logging the mission runs it that way. Headless, the walk still acts through the tour's holes.
So in the gate a step fails the walk when its hole misses its control, or when the viewer reports no
event for its action.

**To look at a viewer change by hand, `make try JOURNEY=<name>` is usually the quickest way**
(agni issue 1600). It plays one demo journey from `web/browser/journeys.ts` in a visible Chrome, at
the pace and with the captions a recording has. Then it hands the browser to you, open on the state
the journey left, until you close the window. `make try` alone lists the journeys. `UNTIL=<number or
caption words>` stops before a step so you take it yourself, `STEP=1` waits for a Next button before
each step, and `DEMO_DESIGN=cut` plays on the committed cut rather than Jetson's whole board.
`RECORD=1` records the window, your own clicks after the hand-over included, and writes
`/tmp/agni-demo/<name>-try.mp4` once you close it. That suits showing a bug or a change as you found
it. Close the window rather than quitting Chrome, which can stop the recording before it is written.
`HANDOVER=0` closes the browser when the journey ends, for a recording at your screen's size with
no one at the window. `HEADED=0` records the journey headless at 1920 by 1080 after a title card,
as `/tmp/agni-demo/<name>.mp4`, which is how the docsite's and the README's videos are made. It
fails if the page logs an error. It rebuilds the viewer bundle and the wasm only when their sources
changed. A tried page opens in SVG, as the gate's headless pages do, and the WebGL box still works
afterwards. Reach for the other tools when the question differs. A spec with `HEADED=1` shows why
one assertion failed, and an exercise walks a whole mission and writes its step table.

**A Chromium that is present can still be the wrong one, and the message blames the wrong thing.**
Playwright pins a browser BUILD per release, so `playwright-core` 1.62.1 wants chromium 1234 and a
cache holding only 1243 fails with `Looks like Playwright was just installed or updated`. That reads
as a change in your checkout, which may not have changed at all. The browser cache is per MACHINE
(`~/.cache/ms-playwright`), while `node_modules` is per clone. So a second checkout on a newer
`playwright-core` installs its own revision and prunes the one this checkout wants. Read the
wanted revision out of `web/node_modules/playwright-core/browsers.json` rather than guessing, and
re-run the install, which fetches the missing revision and leaves any other in place, so the other
checkout keeps its browser. The system libraries are version-independent and do not need
`install-deps` again.

It was outside the gate until PR 629, on the argument that a machine without a browser should not go
red for a reason unrelated to the change under test. Then v0.2.0 shipped a viewer whose query
surface booted hidden behind the Trace tab, and that overturned the argument. Every jsdom assertion
passed, because the textarea was present the whole time and only its visibility was wrong. The
browser suite did catch it, but it ran after the tag was pushed. If a suite runs only when somebody
remembers, it runs after the release. The browser download is a cached CI step and a one-time cost
for a developer. On 2026-11-11 the suite took about five minutes run serially on a laptop and eight
on one CI runner. Its spec files run one at a time, so CI splits them into five shards on five
runners (agni 1147).

**Add to it sparingly.** Anything assertable in jsdom belongs in `src/*.test.ts`, which runs in a
fraction of the time and on any machine. A test belongs here only when its claim is about pixels.
Read the layout traps in `build/evidence.md` first. Two versions of the first test there went green
with the CSS under test deleted.

## What a run leaves behind

| Artifact | Why | What to do |
|---|---|---|
| `examples/render-board/render-board`, `examples/validate/validate` | built binaries | per-example `.gitignore` covers them; never `git add` |
| `readers/kicad/testdata/*.kicad_prl` | `kicad-cli` writes one beside ANY board it reads | ignored there; never part of a change |
| golden SVGs | fail by design on any render-affecting change | `go test ./core/render/ -run Golden -update`, then read the diff |

If you add another generated artifact like a tutorial run's `#agni-run` stamp, a value written INTO a
committed file has to be a function of committed content, or no single value can be correct for two
people at once. Regenerating and committing looks like the fix, but it only moves the staleness to
whoever has not run the thing yet.

The `.kicad_prl` ignore rule is SCOPED to `readers/kicad/testdata/` rather than a blanket
`*.kicad_prl`, because the two under `cmd/agni/testdata/conformance/` are tracked on purpose so a
project read sees the full sibling set. Do not "clean them up". Point kicad-cli at a new folder and
you add an ignore rule there, and stage by explicit path, since a directory-wide `git add` sweeps
them all up.

## Generated code

**After ANY proto change run `make proto` (Go), `make proto-web` (TS) AND `make proto-py`
(Python).** Additive fields build green, so a skipped TS regen used to go unnoticed until the next
regen churned. `make proto-check` now fails the gate on any of the three being stale, and names
which one drifted and the command that fixes it. Unlike `catalog-docs-check` it carries no
commit-first trap, because it generates into a throwaway tree and diffs. Both `proto` and
`proto-check` run their Go generation under the Go `go.mod` names (`GOTOOLCHAIN`), as `seccheck`
does, because `protoc-gen-go` formats comments with the Go running it. Under a local Go 1.27 the
check used to report `param.pb.go` and `query.pb.go` stale on a branch that touched no proto while
CI passed.

**Never hand-edit a generated file, and that includes reformatting it.** A commit that regrouped the
imports in `gen/go/agni/v1/param/param.pb.go` turned main red, because `proto-check` compares the
generated tree byte for byte, and **every open PR inherited the failure** since CI checks out the
merge with main. The same commit sanitized a generated rule page differently from its `stdlib/`
source, and the next `catalog-docs` run would have silently undone that. Edit the SOURCE and
regenerate, and exclude `gen/` and the generated docsite directories from any tree-wide sweep.

**An editor reporting the generated types as MISSING is usually a stale language server.** After a
branch switch the LSP can insist `Module ... has no exported member 'Foo'` for symbols that are
present in the file. It reads exactly like real staleness, so tell the two apart with the FILE and a
fresh `cd web && npx tsc --noEmit`, never the editor. Genuine staleness fails the gate.
