---
title: Evidence
---

# Measuring, testing, and trusting a result

The expensive mistakes here have been correct-looking *results* that nobody could have falsified. A
sweep found nothing because the detector was broken. Nobody checked a rate for precision. A green
test could not have gone red. Every rule on this page asks one question.

```mermaid
flowchart LR
    R(["a result you believe"]) --> Q{"what would this have looked<br/>like if it were wrong?"}
    Q -->|"different"| E["evidence"]
    Q -->|"the same"| N["not evidence yet"]
    N --> P["plant a known instance,<br/>then measure again"]
    P --> R
    classDef bad stroke-dasharray: 4 3;
    class N bad;
```

## Measuring, and trusting a measurement

The rules below are grouped by what was doing the lying.

### The instrument

**1. A NEGATIVE RESULT NEEDS A POSITIVE CONTROL.** "Zero hits across 62 documents" is a claim about
the instrument until the instrument finds a known instance. Three absence claims here came from the
detector. A heuristic missed a table shape, a regex could not match `V CC`, and a corpus sweep ran a
different code path from the shipped one. Plant a known instance first, and the fixtures usually
hold one. Count what each filter REJECTED as well as what it matched. Run the shipped configuration,
because a sweep with different flags validates a different program.

{{ includeFile "figures/positive-control.svg" }}

**2. A CHECK RUN BEFORE THE EDIT IS NOT EVIDENCE ABOUT THE EDIT.** A `tsc --noEmit` passed, two more
files were written, and the gate failed on one of them. The earlier pass was cited as proof that the
gate and the local check "resolve differently". A re-run would have caught the error in two seconds.
Nothing about the output looks stale. Re-run the check as the LAST step before you believe it. When
a local pass and a gate failure disagree, suspect the ordering before the tools.

**3. A REPLICA OF THE ALGORITHM MEASURES THE REPLICA.** Agni issue 682 drew its conclusion from a
re-implementation of the freshness hash. The shipped hash refuses a fixture with no tracked files,
and the replica left that guard out, so every stated fact about the mechanism was wrong. When the
real function is unexported or wants a harness, write a throwaway test that calls it. The one here
took four lines.

**4. A detector that FIRES is a claim about the instrument too.** A sweep for printed document numbers
reported 86% coverage. Its regex accepted `TPS22918` and `TCAN1145`, which are PART numbers, and
missed `SLVSAG5`, a real document number. Run a new detector past known positives AND known
negatives by hand before quoting a rate.

**5. A SUBSTRING count is not an occurrence count, and it fails upward.** Sizing the glossary sweep
gave these counts.

| Term | Substring count | Real count | What inflated it |
|---|---|---|---|
| `TP` | 47 in one section | 0 | `tp` inside `http` and `output` |
| `pull-up` | 89 | 44 | rule names like `i2c-pull-up`, and fenced code |
| `ESD` | 43 | 13 | identifiers and fenced code |

The first numbers would have oversized the job about twofold and marked an absent term as covered.
Anchor the pattern, strip code and identifiers, and re-count.

**6. A MEMORY NUMBER IS A CLAIM ABOUT THE BUILD.** Each pair below comes from the same code.

{{ includeFile "figures/build-evidence-memory-readings.svg" }}

- Measure memory with `make agni`, and say which build a number came from. A plain `go build` from a
  changed tree cannot name a version, so it warms no browser-engine seed (agni issue 2123).
  `agni trial --profile` reports a skipped seed step.
- Commit, then build both the before and the after binary. An "after" binary built before the
  commit skipped the seed and read 72 MiB against 451 MiB, with the change moving nothing (agni PR
  2133).
- A test or tool that starts several servers in one process stops each with `viewerOpts.stop`.
  Closing the listener alone leaves keep-alive connections holding the caches (agni issue 2317).
- A memory baseline is the most a server reached over several runs, never one run's figure. Each
  `--diagnostics` line collects garbage first, and a collection mid-build reads the build's
  short-lived data (agni issue 2325).
- Sample a function's peak under `GOGC=10`, or after a forced collection. `HeapAlloc` counts
  uncollected garbage, and at the default `GOGC` the heap grows to twice the live size. Copper-clearance
  read 138 to 143 MiB before a per-layer sweep and 115 to 133 MiB after. Under `GOGC=10` the same
  runs read 70.1 and 30.3 MiB (agni issue 2302).
- Time the suspect function before acting on a macOS CPU profile. A parser slowdown was blamed on
  `syscall.read` and `madvise`, and two hot functions had stopped inlining (agni issue 2253,
  `go build -gcflags=-m=2` shows it).

**7. NATIVE MEMORY HIDES CHURN, AND SHARED WORK SHOWS UP UNDER WHOEVER ASKS FOR IT FIRST.**

| To measure | Do this | Because |
|---|---|---|
| an allocation change | run `make wasm-layers` or `make wasm-bench` | Go reuses freed memory natively, so removing 130 MB of churn per Jetson open step moved no native peak. A wasm worker's memory never shrinks, and there it held 40 MB less (agni issue 2130). |
| a 20 MB move in native `peak_mb` | repeat the run a few times | runs of one commit ranged from 415 to 432 |
| one rule's allocation | profile the step and split it by callee | `check_alloc_rules` put 86 MB under `floating-input`, and nearly all of it was the shared fact tier, built for whichever rule asked first (agni issue 2138) |

### The fixture

**8. A feature premised on a house CONVENTION needs its base rate measured on real designs, and the
fixtures cannot tell you.** Every fixture follows the built-in vocabulary, so a convention-shaped
feature always looks well-founded against them. One net-name convention covered 1.1% and 0.06% of
nets on two real boards. Measuring the base rate takes one query.

**9. A feature no fixture EXERCISES cannot fail a test, and that reads exactly like working.** The
datasheet role tier shipped against a corpus where no seeded spec declared pins, so nothing could go
red. Giving the fixture that data turned 0 rails into 3 on the tutorial netlist.

**10. A fixture written to test a behaviour may be unable to EXHIBIT it, and then the finding is
about the fixture.** `hier_bus_root.kicad_sch` labels its bus `DATA[1:0]`, and KiCad spells a vector
`[first..last]`. So the fixture holds no bus, and it could never show members crossing. It is kept
as a control beside a sibling fixture that holds the real case. Before trusting a negative result
from a fixture, check that a POSITIVE one was reachable from it.

**11. Ask the reference tool rather than reasoning about the format.** In one session three defects
each turned on a detail no derivation got right.

- Bus members pair off by ascending index, not in written order.
- A symbol is rotated before it is mirrored.
- A colon-spelled range is not a bus.

Build the smallest input that tells the cases apart, and read the answer off the tool that owns the
format. Wire stubs at the compass points show where a pin ended up, and a tap per bus member shows
which members crossed.

### What reading cannot see

**12. Reading the code is not running it.** Three review passes missed that no producer fills
`SourceDoc.title`. Opening the app showed it at once. Review catches a wrong layer. It misses layers
that each read fine and are wrong together.

**13. A claim about LAYOUT needs a paint-level check, not a rectangle comparison.**
`getBoundingClientRect` ignores an ancestor's clipping. Ask the document instead, with
`elementFromPoint` inside the NEIGHBOURING element. An A/B that flips the rules on a live page
re-measures in each layout, because the old rules reflow the row and move the probed element.

{{ includeFile "figures/clipped-rect-vs-paint.svg" }}

### When the world moved underneath

**14. When a run contradicts your PREDICTION, the contradiction is the finding.** A test meant to prove
that a malformed `project.yaml` fails the run came back SUCCEEDED. The descriptor was never
reachable, and agni issue 312 was really about that.

**15. A long-lived ticket's PREMISE erodes silently.** In one month three issues aged out before
anyone picked them up. One had mostly shipped, one assumed a convention real boards contradicted,
and one was done in pieces elsewhere. Read the comment thread as well as the body.

**16. A ratio needs its DENOMINATOR constrained, not just its numerator.** A query counted passives
with exactly one probe-covered net. Its count came within a few percent of an independent tool's,
and only that tool's answer falsified it.

{{ includeFile "figures/build-evidence-ratio-denominator.svg" }}

**Whenever a result is "the things where N of M hold", a filter on N alone silently admits every row
whose M is not what you assumed.** State M as a clause even when every subject seems to share one.

**17. A positive control catches a fixture that satisfies part of a check.** A directory fixture meant
to pass listed four of the six files the check wants. In a NEGATIVE test alone, its failure would
have looked like the guard working. A fixture meant to pass has to actually pass.

**18. A timing compared with an earlier run measures the machine as well as the change.** One
afternoon every board-open step ran 40% slower because another process held a core. Run the base and
the change back to back under the same load (agni issue 1499). A total also can't say where its time
went, so take a request-by-request timeline (agni issue 1572).

## Trusting a test

A new test is a measurement too, and its positive control is the red-check. A red-check neutralises
a behaviour and confirms that the test covering it fails. The cheap way is to stash ONE tracked file
(`git stash push -- path/to/file.go`, run, pop).

```mermaid
flowchart TB
    S["neutralise the behaviour<br/>git stash push -- one/file.go"] --> R{"run the test"}
    R -->|"red, naming the defect"| OK["the test is real"]
    R -->|"[build failed]"| B["proves nothing, and looks like it did.<br/>The stash took a declaration too.<br/>Revert the BEHAVIOUR in place instead:<br/>flip the branch to if false."]
    R -->|"green"| G["the test asserts nothing.<br/>Replace the heuristic with the PROPERTY."]
    classDef bad stroke-dasharray: 4 3;
    class B,G bad;
```

Read the red output before believing it, since a compile error is not a failing assertion. A render
test once asserted a gap heuristic and passed with the fix removed. It now asserts the PROPERTY, that
a marker at the same anchor renders at the same y. Run the red-check on every new test.

**The neutralisation is code too, and it can silently do nothing.** One red-check replaced a string
that was not in the file, so it measured an untouched tree. Assert the substitution
(`assert old in s`, `grep -c` the new text) before believing the suite.

**Perturb one WIRING POINT at a time when a change spans several.** One big neutralisation turns the
suite red for reasons nobody separates. One perturbation per run maps each point to its tests.

{{ includeFile "figures/build-evidence-wiring-matrix.svg" }}

**A comparison of two files that do not exist reads as a difference.** `cmp -s a b` on two missing
paths exits non-zero, so a script printing "MOVED" on non-zero reports a change nobody made.
`agni render --report -o f.svg` prints the report and ignores `-o`. Stat the inputs before trusting a
comparison.

**Count WHICH tests flip, not merely that the suite went red.** Neutering `reviewGate.trip()` failed 6
of 8 gate tests. The two survivors, the opt-in guard and the flag-parse guard, do not depend on
`trip`. Name the tests that should survive before the run.

### Ways a test passes while asserting nothing

```mermaid
flowchart LR
    G(["a test that passes"]) --> W["...and could not<br/>have failed"]
    W --> A["the fixture never creates<br/>the condition"]
    W --> B["the probe is in the<br/>wrong place"]
    W --> C["the assertion was already true<br/>before the action"]
    W --> D["the oracle is the code<br/>under test"]
    W --> E["the sweep is empty"]
    W --> F["both sides run through<br/>the same helper"]
    W --> H["the meaning changed and<br/>the compiler said nothing"]
    W --> I["the baseline run did not<br/>build, and you grepped for<br/>matches"]
```

The last shape concerns MEASURING a change. A stashed file can break the build, and a grep for
differences then reports none. Build the baseline in a `git worktree` at the commit you mean, and
check that the run produced output before reading it.

| The shape | The case that taught it | What makes it real |
|---|---|---|
| **The fixture never creates the condition** | A browser test went green with the containment CSS deleted. With three sheets and short names, nothing overflowed. | Squeeze the column to its 48px minimum by dragging its own grip. |
| **The probe is in the wrong place** | The next version probed the neighbouring cell's CENTRE, 84px clear of the bleed. | Bleed arrives at the BOUNDARY and fades. Probe just inside the edge nearest the offender. |
| **`innerText` does not mean visible** | `expect(await locator.innerText()).toBe("...")` passed under `display: none`, because the spec falls back to `textContent`. | Assert a non-zero `boundingBox()`, or read the computed style. |
| **The assertion was already true before the action** | `expect(called).toContain("HighlightSheet")` passed with the click handler unwired, because deep-link restore highlights during boot. | Count across the action (`before` and `after` filtered lengths) or clear the log first. |
| **The oracle is the code under test** | `if skipRefDes(x) { t.Error(...) }` went green under a broken `skipRefDes`. | Assert against literals, or against a set the production path produced. |
| **The round trip goes through the forgiving half** | `TestWriteRoundTripsIR` was green through four defects, because our reader forgave what our writer leaned on. | Assert the emitted TEXT, or bring in an implementation that did not grow up with yours. |
| **The sweep is empty** | A test over "every rule that sets this field" passes when no rule sets it. | Count the rules it asserted over and fail at zero. |
| **The fixture encodes the rule's own assumption** | Two `i2c-pull-up` fixtures gave the resistor one net and no rail, so a correct rule turned them red. | Complete the fixture. Loosening the check looks identical from inside the failing run. |
| **The counter-example survives for the wrong reason** | A NO_CONNECT pin sat on no net, so it dropped out of a supply-scoped domain and an every-pin domain alike. | A case differing from the failing one in EXACTLY the property under test, here a signal pin alone on its own net. |

The shapes below each need more room than a row.

**1. A test can compare a function against itself.** A parity test held `VerdictsToFindings(Eval(m))`
against `Eval(m)`, which for a converted rule is the same call. It now rebuilds the expectation
from the failing verdicts. **If both sides of an equality flow through the same helper, the helper
is untested no matter how the assertion reads.**

**2. When two types carry the same field names, the compiler cannot help you.** `check.Verdict` and
`check.Finding` share `Subject`, `Kind`, `Pin` and `NetID`. When `Rule.Eval` moved to verdicts, every

    for _, f := range rule.Eval(m) { got[f.Subject] = true }

kept building and started counting passes as failures. Check each call site the compiler did NOT
flag. Use `Rule.Findings(ctx, m)` where a test means violations.

**3. `scrollTop` is always 0 under jsdom, so a scroll assertion passes with the bug present.** jsdom
has no layout, so nothing scrolls. Assert the CAUSE instead. Node identity across the action
(`expect(after[i]).toBe(before[i])`) shows that rows were recreated, and jsdom can see it.

**4. A test that SKIPS asserts nothing, and reads like a pass.** A browser case with
`if (findings.length !== 1) t.Skip(...)` reported PASS and never ran its assertions. Skip only for an
absent capability, such as no browser on the machine. A fixture that misses the state is a setup
bug.

**5. A `-run` filter that misses the test you care about still prints `ok`.** `go test -run
"Supersed"` passed three tests in `cmd/agni` and never ran
`TestCheckReportsAProjectsOwnSupersessions`, which carries `Superses`. A pattern matching nothing
prints `[no tests to run]`, and a PARTIAL match prints real passes for other tests. Run a new test
by its exact name once, and read the `--- PASS` line carrying that name.

### An out-of-tree oracle, for a format someone else reads

A round trip proves only that the two halves of ONE implementation agree. Agni issue 580 had four
defects the round trip could not see, each fatal to an outside reader. Two free oracles help.

{{ includeFile "figures/build-evidence-oracle.svg" }}

**kicad-cli** answers what a KiCad file MEANS. Export the netlist, read the `(net ...)` blocks, and
compare which pins share a net. Build a fixture that isolates the question, and let the answer decide
the code. `readers/kicad/testdata/*.oracle` commits those answers beside their fixtures, with the
regenerate command in each header.

{{ includeFile "figures/build-evidence-bus-pairing.svg" }}

**GNU Electric** answers whether a file we WROTE is one another tool can read. Its batch mode
asserts before reaching the EDIF importer, so drive it through BeanShell:

    curl -O https://ftp.gnu.org/gnu/electric/electric-9.08.1.jar
    curl -o bsh.jar https://repo1.maven.org/maven2/org/apache-extras/beanshell/bsh/2.0b6/bsh-2.0b6.jar
    java -Dagni.edif=<file>.edn -classpath electric-9.08.1.jar:bsh.jar \
         com.sun.electric.Electric -batch -s check.bsh

`check.bsh` reaches the importer by reflection on `EDIF$EDIFPreferences.doInput` and prints the cell,
node and arc counts. Passing `-s` avoids the batch-mode assertion. Electric prints a bogus
`0 errors` after every `Error,` line, so count the lines.

Neither oracle belongs in the gate, since one needs a 19MB corpus and the other a 23MB Java download.
`readers/formats/e2e_edif_conformance_test.go` asserts each property in the gate instead.

Read a foreign tool's diagnostics as evidence about the FILE, not about the standard. Electric takes
a cell rename's display string as its name, and we concede that, since a rejected name makes an
unloadable file. Electric also reads one token as a design's name where the grammar allows a rename.
Both readings gave identical counts, so we keep the rename.

## Text you cannot match literally

| Source | What moves | Match with |
|---|---|---|
| `prototext` | an unstable extra space after a colon, inserted ON PURPOSE to discourage byte-comparison | `: +`, or parse the proto |
| `protojson` | one or two spaces after a colon, so two runs over one message differ | parsed values, or `strings.Fields` joined by a single space |
| symbol text out of a doc-IR | flattened subscripts, so `VCCA` arrives as `V CCA` (~850 occurrences in one corpus) | a pattern tolerating the injected space |
| `html/template` output | quotes, angle brackets and ampersands become entities, so `"gateway"` renders as `&#34;gateway&#34;` | a fragment carrying none of them, or unescape before comparing |

- A one-space `prototext` pattern read ZERO for every "before" in a table that nearly shipped. One
  file showed 0 typed pins and 2 supply pins at once. Distrust any count whose parts do not add up.
- Under `EmitUnpopulated`, a new field appears as its zero value in every consumer's output. "No data
  changed" survives an added field, and "byte-identical output" does not.
- An escaping failure reports the sentence absent, and the debugging goes to the correct renderer.
  Assert on a fragment with no quotes, or unescape first.
