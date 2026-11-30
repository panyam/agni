# Settled decisions and why

Questions that were asked, answered, and should not be re-litigated without new evidence. One
section each.

These questions kept being filed as deferred work, and this file exists to stop that. They are not
deferred work. There is nothing to pick up, so they can never be closed, and a to-do list holding
them slowly fills with entries nobody can act on. They are also not constraints. `CONSTRAINTS.md`
holds *enforceable* rules with a Verify, and unenforceable prose there would dilute it and make it
less useful.

A question belongs here when someone will otherwise ask it again, its answer cost real
investigation, and the answer is "no" or "not that way". Anything actionable goes in a ticket,
anything enforceable in `CONSTRAINTS.md`, and anything waiting on a trigger in `OUT_OF_SCOPE.md`.

Reopening one is fine. Doing it without reading why it was closed is not.

---

## Netclass consistency is a house-style rule, not a catalog rule

**Question.** Should "one net, two netclasses" ship as a default-on catalog rule? It was the second
half of the netclass work and looks like an obvious defect check.

**Answer. No, and it would be wrong.** Multi-membership is *legitimate* in KiCad, which unions every
match and then cascades per-class values by priority. It is merely *discouraged* in Altium, whose
clearance matrix errors on it. So two netclasses on one net is a house-style question, not a
universal defect, and shipping it default-on would fire on correct KiCad projects.

**What this leaves open.** If a house or profile genuinely wants deterministic single-class
membership, it can author that as a PROFILE-scoped or overlay rule, never a default-on catalog one.
The engine half is already done. `net.netclass` is 1:many, so the rule is expressible as a
self-join today.

**Reopen if** a format appears where multi-membership is genuinely invalid rather than discouraged.
That would be a fact about that format, and belongs in its reader, not in a universal rule.

---

## `power-input-not-driven` staying off for EDIF is the permanent answer

**Question.** Should EDIF get a symmetric power-OUTPUT stamp, so `power-input-not-driven` can run
there the way it does elsewhere? The gate on `design.types_power_out` looks like a temporary
limitation.

**Answer. No. The gate is correct permanent behaviour.** The rule catches a rail that is drawn but
never sourced. A real EDIF export has already been through layout and native ERC, so there such a
rail is essentially never genuine. Every firing observed on real hardware was false, with the source present
but under-typed. Schematic-stage EDIF is the one place the rule could catch something, and it has
exactly the same under-typing, so the rule is unreliable there too.

More stamping cannot fix the underlying reason, because **EDIF genuinely cannot distinguish
"undriven" from "source-under-typed."** A rule that cannot tell those apart should not tell you a
rail is dead.

**The value of that work shipped anyway**, in the two power-in-only rules
(`decoupling-present`, `input-protection`) and the datasheet supply-pin rules. None of them need the
output side.

**Reopen if** undriven-rail detection on EDIF is genuinely needed. Even then, do not stamp
`POWER_OUT` by name, because `VOUT` is also a signal name. Use device-class SOURCE recognition
instead, where a regulator, PMIC, or switch output on the rail implies driven. It is cheaper, and it
cannot mistake a signal for a supply. Then the gate can drop.

---

## The engine does not carry an `owner` axis

**Question.** A checklist item can be blocked on a person rather than on data. Should the engine
carry that, so a review can report "waiting on you"?

**Answer. No.** `owner`, meaning who unblocks an item, is customer and overlay workflow metadata.
This project keeps an open-core boundary against market and strategy material, and carrying `owner`
in the shareable engine crosses it. A `review.Item.Owner` was considered specifically and rejected
on that basis.

**Instead, the engine can prove "blocked"** only from an engine-visible signal, and
each concrete blocker has one:

| blocker | engine-visible signal | outcome |
|---|---|---|
| design intent | `--intent-path` not loaded | `needs-design-intent` |
| a datasheet value | `param_symbol` present, unseeded in the model | `needs-data` |
| a naming vocabulary | was the `--conventions` source loaded | `needs-config` (not yet derived) |

The pattern generalises to every blocker visible to the engine, and to none invisible to it.

**One case genuinely belongs outside the engine.** Sometimes a human asserts an item is satisfied
with no design, binding, or config evidence at all. That assertion should remain overlay metadata,
and the item should read plain `not-automated` from the engine. The overlay's own checklist rollup
carries the `owner` nuance, and the nuance belongs there.

**Extend this with care.** `needs-data` and `needs-config` count as COVERED in the tally, so a
mis-derived blocker moves the coverage number, and a team reads that number. Deriving the next one
is real work and is tracked as its own issue.

---

## Datasheet units are converted at READ time, in one table, and not shared with `core/classify`

**Question.** Three questions arrive together whenever someone meets `core/param/unit.go`.
Why convert units at all, when the whole parameter layer's posture was that unlike units are
under-specified? C20's left-shift rule would suggest normalizing once, when a spec is SEEDED, so why
convert when an extractor READS a row? And why is there a second unit table when `core/classify`
already has one?

**Answer to the first. Refusing was not neutral.** The premise was right. A unit bug hides in a
silent scale factor inside a pass/fail rule. The conclusion was wrong. Refusing to convert did not
remove the risk, it relocated it from "wrong number" to "no check at all", and this codebase treats
no check at all as the most serious failure. When an extractor dropped a millivolt row, its rule
compared nothing, and a rule that reports nothing scores a **pass**. Five rule families were
silently passing designs with real defects (agni issue 148). Location makes conversion safe. There
is one table, beside `UnderSpecified` and `MachineComparable`. Every extractor reads through it, and
no rule contains a number.

**Answer to the second. `RangeValue` has no `input` field.** Normalizing at ingestion is safe for
`ir.Quantity` precisely BECAUSE it keeps the source text in `input`, so the normalization is
non-lossy and a wrong reading can be audited against what the source actually said. A `PartSpec`
parameter has no such field. Normalizing on load would destroy its as-printed value, and someone
checking a seeded row against its datasheet page by eye needs that value. It would also silently
change what the params panel and the `param` relations display. Converting at read time reproduces
Quantity's split without a schema change, with the spec playing `input` and the extractor's return
value playing `value`.

**Answer to the third. The two notations disagree on the character that matters most.**
`core/classify` parses a component's value text off a design, under IEC 60062's RKM code, where `M`
is MEGA and case is not significant. A printed unit symbol works the other way. `m` is milli, `M` is
mega, and `mΩ` and `MΩ` differ by nine orders of magnitude. Sharing the table would import a
decision that is correct on the design side and inverts three orders of magnitude on the datasheet
side. It would also be the first `datasheet/` to `core/` import, and C17's layering has no such
import. `core/check` is the one package importing both, and its `TestUnitVocabulariesAgree` holds
the two tables to the same canonical base spellings. So the part that could genuinely drift is
pinned without an import.

**This does NOT settle the parameter ONTOLOGY.** The ontology is still absent and still wanted.
`canonical_id` is still empty, and `symbol` is still matched through per-corpus alias maps in the
model layer. Units are separable from that work. They were done first because the SI prefixes are
specified and vendor-independent, and parameter names are neither.

**Reopen if** a unit turns up whose scale is genuinely context-dependent, or if the ontology work
subsumes the table. Do not reopen to merge the two tables without first re-reading why `M` means
different things on the two sides.

---

## The query engine does not implement three-valued logic

**Question.** `query.Value` now carries `Absent`, so a field the source never stated is
distinguishable from one stated as the empty string. SQL answers the same problem with `NULL` plus
three-valued logic. There a comparison involving NULL is neither true nor false but UNKNOWN, and
UNKNOWN propagates. Should this engine do that? It is the well-trodden answer, and here `absent =
absent` is TRUE, a visible deviation from it.

**Answer. No, and the deviation is deliberate.** UNKNOWN is not a third result you can add to
comparisons alone. It has to thread through negation (what does `not R(?x)` mean when `R` holds
UNKNOWN for `?x`?), through aggregation and grouping, through the fact index, and through the
projection that renders a row. Every one of those is a semantic decision with its own compatibility
question, and the total is a rewrite of the evaluator's core rather than a feature.

For this engine's actual users, it gains close to nothing. `absent = absent` under SQL rules is
UNKNOWN, so `param.range(?a, ?s, ?k, ?min1, ?_), param.range(?b, ?s, ?k, ?min2, ?_), ?min1 = ?min2`
would not match two parts that both state no minimum. An engineer running that search wants
precisely the answer "both unstated". The SQL reading is correct for a database that must not
conflate "unknown value" with "no value", and this layer only ever has the second.

Treating absence as a value would give a WRONG answer in two places, and **instead those two
places** are closed directly. An absent operand never participates in an ORDERING comparison, since
there is no order between "unstated" and 5. An absent value indexes under its own bucket, so it
cannot collide with a stated empty string. Absence is queryable through `absent(?x)`. Equality is
identity, and identity is total.

**Reopen if** a case turns up where `not R(...)` or an aggregate genuinely needs to distinguish "no
row" from "a row whose field is unstated" and cannot express it with `absent`. That would be
evidence that the two-valued reading is losing information. Only that argument should move this.
`jaala/datalog` now holds `TestAbsentEqualsAbsentDeviatesFromSQL`. The test is named for the
deviation, so it fails loudly rather than being quietly "corrected" toward SQL by someone who has
not read this.

---

## The served design loader reads the ref it is given; the viewer resolves and says so

**Question.** The CLI resolves a design's declared entry. Point it at a board companion and it reads
the netlist named in the descriptor, printing a line saying it did. `serve`'s loader does not, and
reads exactly the artifact named in the request. Should it resolve too, so the two surfaces behave
alike?

**Answer. No, and the asymmetry is deliberate.** The CLI's redirect is safe BECAUSE it can print a
line. A browser has no equivalent. A user picks a file in a tree. If a loader quietly swapped in a
different one, the user would be looking at a file they did not choose, with nothing on screen to
say so. A terminal announces the behaviour, and a viewer would hide it.

So the client resolves and SHOWS. `ProjectService.ResolveDesign` gives the viewer the design, its
project, and its declared entry. The project bar states which project is in effect. When the open
file is a companion, the bar says that analysis reads the entry instead. The user decides whether to
act on it.

**This is not a gap** waiting to be closed by making the loader smarter, and it is not a claim that
silent resolution is wrong in general, since the CLI does exactly that. It is a claim that "resolve
silently" and "resolve visibly" are different features, and the right one depends on whether the
surface can afford to say what it did.

**Reopen if** a served surface appears that has no way to display a notice and genuinely needs the
redirect, such as a headless API consumer. Even then the answer is more likely a field on the response
saying which artifact was read than a loader that swaps files without telling anyone.

**Superseded in part by agni issue 656 (C32).** The service now resolves tiers through
`service.ResolveSources`, which the CLI also calls. So when a served request names a declared
companion, the service analyses it against the entry exactly as the CLI does. An UNDECLARED sibling
is still read exactly as named on both surfaces.

---

## A design in no project gets a guessed picker list, not an empty one

**Question.** When a design resolves to a project, the config pickers offer what the project
DECLARES. The vocabulary picker offers its conventions file, and the review picker its checklist.
When a design belongs to no project, nothing has declared anything, so the browser cannot know which
kind a given YAML file is. It falls back to listing every YAML sitting beside the design. On a mount
of loose files that can be dozens of entries, and most will not resolve as either kind. Should the
fallback be narrowed, or dropped in favour of offering nothing?

**Answer. Keep the guess, and keep it wide.** The two failure modes are not symmetric. Suppose the
picker offers a file that turns out to be the wrong kind. That costs one clear error, once, naming
the file and the field that did not parse, and the user learns something and picks again. Now
suppose it hides a file that WAS the right kind. The user loses their own config with no error and
nothing to look at. The only signal is a picker that does not list a file they know is there. A
silent omission is not discoverable; a loud rejection is.

Narrowing by filename convention, to `*conventions*.yaml` and the like, would trade the loud failure
for the silent one to get a shorter list. That is the wrong side of the trade. Reading each file to
classify it would mean duplicating two parsers in the browser. The server owns validation
(`GetNamingConvention` / `GetReviewManifest`) in the first place to avoid that duplication.

**This is not an argument** that guessing is fine in general. Where a declaration
EXISTS the pickers use it and do not guess at all, and they keep the kinds apart, because a checklist
offered as a vocabulary fails exactly the way an intent file did (agni issue 175, PR 184). This is
only about the case where there is nothing to read.

**Reopen if** a deployment turns up where the loose-file case is the common one rather than the
exception, and the list is long enough that the right file is genuinely hard to find. The fix then is
probably to make the server classify a directory in one rpc, not to guess better in the browser.

---

## The project store revalidates on read rather than watching the filesystem

**Question.** `internal/projects.FSStore` re-walked its mounts on every call, ~19 ms on a mount with
a few hundred directories, and a browse UI waited that long on every listing (agni issue 176). That
issue offered two ways out. One was a filesystem watch, and the other a cache that still stats what
it depends on before answering. A watch is strictly faster, since a warm answer costs nothing at
all. Why take the slower one?

**Answer. Because the two fail differently, and only one of them fails loudly.** A watch is correct
exactly as long as every event is delivered. Events get dropped by an editor writing through a
temporary file, a network mount, a container bind mount, or a platform limit on watched descriptors,
and when one is dropped the cache goes stale with no way to notice. The answer is confident, wrong,
and identical in every observable way to a correct one. It is also unfalsifiable after the fact,
because nothing in a findings list records which version of a descriptor produced it.

Revalidate-on-read can only ever be as wrong as the filesystem is. It re-stats every dependency
before returning. If an operator edits a descriptor while the server runs, the very next request
sees the edit, and issue 176 required that property of any cache here. The cost of that choice is
measured rather than assumed. The largest case tested takes 1.2 ms, against ~0 ms for a watch and
19 ms for no cache at all. Taking a silent-staleness risk to save the last millisecond is the wrong
trade, because this tool's entire value is that its answers can be trusted.

The stats are cheap for a structural reason. A stat costs a fraction of a `ReadDir`, and comparing
a stat costs a fraction of parsing YAML. So the revalidation is cheap exactly where the work is
expensive.

**This is not a claim** that watches are wrong in general, and not a rule about
caching elsewhere. `cmd/agni/osprojectconfig.go` holds no cache at all, for the same freshness
reason. If a deployment ever felt its cost, it would copy this shape rather than reopen this trade.

**Reopen if** a deployment appears where 1.2 ms per listing is genuinely the bottleneck AND the
mounts are on a filesystem whose event delivery can be trusted. Even then the likelier answer is a
watch that INVALIDATES the existing revalidating cache, rather than a watch the cache believes. That
watch turns a stat into a no-op on the common path, and a dropped event then costs only a stat, not
a stale answer.

---

## A datasheet parameter binds to a pin by NAME first, never by pin number

**Question.** A `param.Pin` records both a name (`VCCB`) and a per-package number (`11`). When a rule
resolves a design's pin to a spec's pin, the number looks like the precise key and the name looks
like the loose one. Why is it the other way round?

**Answer. Because a pin NUMBER is a fact about a PACKAGE, and a parameter is a fact about the DIE.**
The same silicon ships in several bodies and each body numbers its terminals differently, so a
number-keyed join is silently wrong for any part seeded from one package and placed in another. It
is silent because the wrong terminal is still a real terminal with real limits, so the comparison
runs, produces a confident answer about the wrong thing, and nothing downstream looks broken. The
seeded TXB0104 carries the case as data, where number 11 is the `B3` data I/O in the TSSOP-14 and
the `VCCB` supply in the UQFN-12.

The vendor and the symbol library both copy a name off the same pin function table, so the name
survives repackaging. Its one weakness is that it is not unique. The number exists to repair exactly
that, as a TIE-BREAKER rather than a fallback.

**What this leaves open, and what it does not.** The number is still used, in two bounded ways. It
separates several pins sharing a name inside a package known to be placed in the design. With no
package identified, it is used when every declared package agrees on it anyway. Leading with the
number is closed. Where the two channels disagree, `param.ResolvePin` refuses rather than picking,
because either channel alone would have produced a confident wrong answer.

[The datasheet
layer](https://panyam.github.io/agni/architecture/datasheet-layer/#pin-binding) states the full
precedence, the four refusal sentinels, and the degrade-safe path for a spec with no pin data. It
states them once, and `param.ResolvePin` implements them once. The physical background is [pins and
packages](https://panyam.github.io/agni/reference/pins-and-packages/).

**Reopen if** a design source appears that identifies a placed package with certainty, for every
component, without going through an orderable-MPN suffix. Even then the answer is that the
tie-breaking channel becomes reliable more often, rather than "key by number". The name still leads,
because it means the same thing in every body.

---

## `PartSpec` keeps its name, and the type-versus-instance invariant lives in the proto instead

**Question.** Why is the parameter-IR root called `PartSpec`? It collides with `core/check.Spec` (a
rule spec), and unlike `ir.PartType` it does not say whether it describes a part TYPE or a
placement. It was asked during the #200 review, and the repo could not answer it. The message
arrived in the squashed initial commit with no rationale recorded anywhere.

**Answer. The name is kept, and the ambiguity is closed in the schema rather than in the
identifier.** The datasheet sense of "specification" fits, meaning the vendor's published spec for
one part, parallel to `ir.Design` for one design and `doc.Document` for one document. That reading
is reconstructed rather than cited, and it is good enough.

Both objections are real. `Spec` genuinely is overloaded. And "part" genuinely does not distinguish
the definition from the placement. `ir.PartType` was deliberately named to carry that distinction.
But a bad name would cause one failure, someone modelling per-instance data on a type-level
contract. That failure is now prevented at the point where it would happen. `Pin`'s doc comment
states that a pin is a property of the part type, that no reference designator appears anywhere in
this contract, and that `Pin.id` must not encode one, with fan-out across instances belonging to the
rule. `param.ResolvePin` takes no `ref_des` for the same reason. A mistaken author would be editing
that field, and a comment there beats a suffix on a type name they would read once.

**What this leaves open.** Nothing about the schema. If `Spec` overloading ever costs something
concrete, the cheaper fix is to rename `check.Spec` rather than a contract shared across Go,
TypeScript, textproto fixtures, and the docsite. `check.Spec` has one meaning inside one package.

**Reopen if** someone actually models instance data on `PartSpec` despite the proto comments. That
would be evidence that the comment does less than this decision expects of it, and the name should
then do some of the work.

---

## The review gate counts answered items, not covered ones

**Question.** `Covered()` is the documented coverage axis, `Total - NotAutomated`, and the review
report has printed it since the outcome vocabulary merged. When `agni review` grew a CI gate
(agni issue 199), should the floor read that number?

**Answer. No, and the ticket's own motivating example is the reason.** Issue 199 opens with "a
checklist can go from 40 covered items to 12 because a `--params` directory moved". Measured on
`examples/tutorial-project/` before writing the flag, removing `params/` moves the covered count by
**zero**. The affected item's rule is still in the catalog and still selected; it merely has no
facts to read, so `check.Available` gates it and the item reads `not-applicable`, which `Covered()`
counts as covered. `NotAutomated` moves only when a rule leaves the CATALOG. A moved `profiles/` or
a renamed `conventions.yaml` does that, and a moved corpus does not.

So with a floor over `Covered()`, the flag would have shipped and missed the case it was written
for, and the miss would have read as success. `Tally.Answered()` is the second count, `Pass + Fail +
Provisional + ComputedNA`. It counts the items the run actually decided.

**What this leaves open.** `Covered()` is unchanged and still rendered. The two answer different
questions, "do we have a mechanism for this" and "did we get an answer", and a checklist where they
diverge is reporting something true. One assignment is worth arguing about. `ComputedNA` counts as
answered and `NotApplicable` does not. In the first, the DESIGN settled the question, and that is a
real determination. In the second, the question went unasked.

**Reopen if** a third count is proposed. It has to clear the same bar this one did. Name a
regression the existing counts cannot see, and measure it on a real fixture before adding a number
for a team to gate on. The full rationale is in [the checks
contract](https://panyam.github.io/agni/architecture/checks-contract/).

---

## Both review gates are opt-in, and a provisional does not trip the default one

**Question.** `agni review` has always exited 0. Once it can gate, should it gate by default, and
should `provisional` count as a failure?

**Answer. No to both, and the first was measured rather than argued.** Default-on breaks 32 existing
CLI test invocations, three targets in `examples/tutorial-project/Makefile`, and both `agni review`
invocations in tutorial rung 8. The review fixtures fail on purpose, and that makes them fixtures.
Nobody could have opted any of these out in advance, because the flag did not exist to be set. It
would also have destroyed the red-before-green signal for the gate's own tests, since a suite where
everything is red cannot show that a new test is red for the right reason. The benefit was one less
flag to type.

`provisional` is a genuine failure based on mock or below-floor datasheet data. Gating on it by
default fails a pipeline on data QUALITY rather than on design quality. When a gate goes red for
reasons a team cannot act on, somebody reliably switches the gate off. It gates when named:
`--fail-on-outcome fail,provisional`.

**What this leaves open.** `--fail-on-outcome` deliberately accepts the WHOLE outcome set, not the
two or three a team is likely to want. Each outcome exists because a check that did not evaluate had
been scoring as a pass. If a team decides `needs-data` should block their release, it is making
exactly the judgment the vocabulary was built to allow.

**Reopen the default-on half if** the compatibility cost goes away, which means the fixtures and the
tutorial rungs no longer depend on a zero exit. That is a real possibility and not close. Do not
reopen the provisional half on the argument that a real defect can hide behind one. One can, and
the answer is a ratified corpus or an explicit `--fail-on-outcome fail,provisional`, not a default
that trains people to disable the gate.

---

## Saving a workbench draft does not validate it

**Question.** The extraction workbench writes a `PartSpec` that `param.Validate` would reject, over
and over, all day. Should `SavePartSpec` refuse the ones that are structurally incoherent, such as
two pins sharing an id or a parameter bound to a pin that does not exist, to keep bad data off disk?

**Answer. No. Saving records what the author has; judging it is separate.** A refused save costs
work. It obliges every editing action to preserve the invariant or leave the document stuck, and its
author could then neither fix it nor escape it through the UI. That obligation is not hypothetical,
since `deletePin` and `deletePackage` already had to unbind and drop numbers respectively, purely so
an ordinary delete did not strand the document.

**The argument for refusing started from a false premise.** It was justified by "an incoherent spec
on disk breaks `param.LoadSet` for the whole corpus". It cannot, because `LoadSet` reads
`*.textproto` (`core/param/set.go`) and the workbench wrote `<stem>.partspec.json`. Since agni 749 it
writes `drafts/<MPN>.draft.json`, which `LoadSet` does not read either. A draft cannot reach a corpus
by sitting on disk, so there was nothing on the other side of the trade. Check the
premise before designing around it.

**In its place, the save response (`SavePartSpecResponse`, now `SaveDraftResponse`) carries** the
problems back, classified as STRUCTURAL (wrong now) or COMPLETENESS (merely unfinished, which every
draft is). The write always succeeds. The client renders them and computes nothing. That also
deleted a TypeScript reimplementation of the same rules, which the refusing version had needed.

**Reopen if** a draft ever becomes something another consumer loads automatically. Today the only
route from draft to corpus is manual, and that step belongs in issue #209, along with full
`param.Validate`.

---

## A pin-to-pin bound is a value with a modality, not a comparison operator

**Question.** The first pin-to-pin constraint anyone reads is "VCC(A) must be less than or equal to
VCC(B)", and the obvious shape for it is a comparison operator between two pin references. #191 asks
for a tracking relation. Why is it not `{subject, op, reference}`?

**Answer. Because the operator is the least stable part of the sentence.** Five instances read across
four vendors, and three of the five carry a non-zero offset that an operator cannot express at all:

| Document | The bound |
|---|---|
| TXB0104 §9; Nexperia NXB0104 Rev. 4, Table 4 fn [1] (p4) | zero: "must be less than or equal to" |
| Microchip LAN8671, p246 | 0.5 V: "shall never exceed the VDDAU pin by more than 0.5 V" |
| NXP NVT2008/NVT2010 Rev. 1, fn [1] (p6) | 1 V: "should be at least 1 V higher than Vref(A)" |
| TI MSP430FR2355 (SLASEC4D), p113 | stated BY REFERENCE to the Absolute Maximum Ratings section |
| NXP S32K3xx Rev. 14, p92 | 100 mV, and only for transient, not for DC |

So the shape is a bound on the DIFFERENCE, subject minus reference, which reuses `RangeValue` and its
absent-bound semantics unchanged. "Less than or equal to" is a max of 0; a symmetric "within ±0.3 V
of" is min -0.3 and max +0.3. Nothing new is invented, and the three non-zero cases fit.

**Modality is part of the claim, not decoration.** "Shall never exceed" and "should be at least 1 V
higher for best translator operation" are different statements about the same kind of relation, and a
contract that records only the numbers cannot tell #192 whether a violation is an error or a note.
The vendor's own modal verb is the only evidence of which it is.

**What this leaves open.** This does not answer two questions, and both have real instances above.

- The **by-reference** bound. The MSP430FR2355 points at another table instead of printing a number,
  so the relation may need to name a parameter rather than carry a literal.
- The **regime qualifier**. The LAN8671 scopes its bound to power-up, power-down and normal
  operation; the S32K3xx scopes its 100 mV to transient and explicitly not to DC. Recorded without
  its regime, a bound is wrong on both, and in opposite directions.

**Reopen if** someone runs a wider survey than the 62-document one behind this, and it finds
non-zero offsets rare enough that the value slot is dead weight. The measured split is three of
five, so that is not the current evidence.

---

## A datasheet's power-sequencing requirement is kept out of the parameter contract

**Question.** Datasheets state sequencing between pins as plainly as they state ordering. The
TXB0104 requires OE held low until both supplies are ramped and stable, the LAN8671 (p252) requires
that "VDDA must not be powered for an extended period of time without VDDP also at operational
levels", and the NVT2010 (p1) requires EN LOW through power-up and power-down. It is common, it is
safety-relevant, and #191 asks which pin-to-pin forms the contract should carry. Why is this not one
of them?

**Answer. No. Nothing can ever evaluate it, and nothing is lost by leaving it out.** There are two
independent reasons, and either is sufficient.

A netlist carries no ordering-in-time evidence whatsoever. #192 could write no rule over the design
IR to check a sequencing requirement. Admitting the shape would put a constraint in the contract,
and every run would silently skip it. The skip-not-false-pass discipline exists to prevent exactly
that failure, one layer earlier.

And the text is already retained. Sequencing prose lives in the pin table's description column,
which `Pin.description` preserves verbatim, so the workbench and the parts panel can already show a
human the sentence. A dedicated field would therefore have a producer and no consumer. PR 202
removed `Package.pin_count` for that reason.

**What this leaves open.** Displaying it better. The sentence is on `Pin.description` today, but
nothing marks it as a sequencing requirement rather than ordinary prose, so a reader has to notice it.
Surfacing it is a workbench question, not a contract one.

**Reopen if** a design source starts declaring intended power-up order, most likely as an `intent`
declaration alongside `StrapGroup`. A datasheet's sequencing requirement is unevaluable against a
netlist, but it is perfectly evaluable against a second artifact stating what the designer intended.
That would make this a comparison between two declarations rather than a check against a design, and
the answer changes.

---

## Machine-wide config carries where-bytes-are, never what-is-checked

**Question.** `agni.yaml` exists for mounts and symbol search paths. Naming conventions, interface
profiles and seeded parameters are configured far more often than mounts are. Why can they not go in
the same file, defaulting for every design and overridden per project where it matters?

**Answer. No. Per-design config was built to fix exactly that bug.** Before projects existed, those
tiers could only be `agni serve` startup flags. A deployment mounting a mixed set applied one team's
config to every design it read. An overlay's profiles superseded the built-ins for every board on
the server, and an overlay's rail lexicon changed net roles on designs that never asked. Both were
correct in isolation and aimed at the wrong design. A machine-wide `conventions:` is that failure
with a different file name.

A knob's place is decided by **how it fails**, not by what it does. A wrong mount produces a loud
immediate error, because the file is not there. A wrong naming vocabulary produces a confident wrong
answer that looks exactly like a right one. Some config is SILENT when it is absent or wrong. That
config belongs where it is scoped to a project, so it reaches only the designs that declared it.

By the same test, symbol search paths are analysis config rather than environment config, even
though they only locate bytes. Suppose a schematic names a library and nothing resolves it. The
schematic reads short, the missing parts are simply absent, and the run reports fewer findings with
no error to explain them. `agni.yaml` carries a machine-wide symbol-path DEFAULT for a
system-installed vendor library, and that is correct at that scope. A project's own libraries belong
in its descriptor, where they travel with the design and reach a served surface too.

**What this leaves open.** The real need behind the question is sharing across projects, and
`extends` meets it. A descriptor declares `extends`, it is scoped to the project that wrote it, and
it reaches no design that did not ask. Declared beats inherited. `agni.yaml` rejects unknown keys so
the boundary is enforced rather than documented.

**Reopen if** a tier appears whose wrongness is loud rather than silent.

**Reopened once, for `native_tools`** (serve's `--enable-native`). It passes the test on both
halves, because it says which golden renderers EXIST rather than what a design is checked against.
And if it names a tool that is not installed, the run fails at the point of use with the tool's own
name in the error. Nothing reads it but `serve`, which applies it where it consumes the value. The
pre-run hook still names the file, as it does for `web_dir`. That note reports what the file
SUPPLIED, not what this command went on to use. So `agni check` mentions both keys and uses neither.

That admission has a cost worth writing down, because it applies to every future key. Unknown keys
are a hard ERROR here, so reaching for `conventions:` gets a refusal rather than a silent global.
The same strictness has a second effect. Several checkouts, a released binary and the container
image may all read ONE machine-wide file, and that file can only carry a key the OLDEST of them
knows. Adding `native_tools` to a shared file makes every older binary fail on every command, not
just on serve. A new key is therefore
a coordinated upgrade, not an additive change, and that is the price of the boundary rather than a
defect in it.

---

## `check` is still the primitive; it does not become a rendering of a review run

**Question.** `review.Run` already calls `check.Run`, both surfaces compose config through one
resolver, and both produce a `CheckResults` document. So why are they two execution paths? Issue 198
proposed collapsing them, so that `check` becomes an auto-manifest review with the store as the only
difference between a dry run and a kept one.

**Answer. No, and the reason it looked attractive has been removed.** It looked attractive because
one surface could not say something the other could. Tick a rule this design cannot support, and the
Checks panel showed an empty list, indistinguishable from a clean board. The review layer had a
whole vocabulary for that case. #220 fixed it by reporting `check.Available`'s verdict for the rules
already selected. `review.Run` consults the same gate, and #220 asks it at the finding tier. No
manifest, no per-item execution, and the panel now distinguishes "checked and clean" from "never
ran".

After that fix, two genuinely different questions remain over one engine. `check` sweeps N rules
once and reports findings on a SEVERITY axis. `review` scores N checklist items, each bound to rules
and each scoped to that item, on a COVERAGE axis. Merging them means either handing a flat sweep a
checklist it does not have, or handing a checklist a design-wide union it never ran. The review
layer explicitly refuses to make the second claim, and `CheckResults.findings` is empty for a review
run for exactly this reason.

**The cost argument that blocked it also did not survive, and it was cited in #220's favour as
well.** Issue 198's step 5 held that an auto-manifest turns one sweep over N rules into N sweeps of
one, on the viewer's default-open panel. Measured on `examples/tutorial-project` with a generated
44-item manifest, one item per catalog rule, warmed, five runs each: `check` 46 ms/run, the
auto-manifest review 27 ms/run. The per-item shape is faster. The arithmetic predicts that,
because each item binds about one rule, so `items × entities` is the same order as `rules ×
entities`, and both paths gate on `check.Available` before any entity work. So the right reason to
keep them apart is the vocabulary, not the clock.

**What this leaves open.** Two of issue 198's steps survive on their own merits and are tracked
separately. One is an ad-hoc manifest that a caller can run without authoring a file (issue 256).
The other is grouping items that share a binding before sweeping (`OUT_OF_SCOPE.md`, no driver since
the measurement).

**Reopen if** a surface appears that needs the coverage vocabulary over a flat rule sweep, since an
auto-manifest is then the natural shape and this decision blocks it. Do not
reopen on performance without measuring on a design large enough for the per-sweep fixed cost to
matter; the tutorial fixture is 19 components and cannot show that.

---

## A type crossing a runtime boundary is a proto; only engine-internal projections are Go types

**Question.** `check.Finding` and `review.Report` are Go types with proto twins and hand-written
converters, while `param`, `doc`, `ir` and `geom` use the generated types directly. Both patterns are
live, so which one does a new type follow?

**Answer. Whether it crosses a runtime boundary, and nothing else.** `param.proto`'s own header
states the rule. The file is a cross-runtime contract shared by the Go engine, the TypeScript
surfaces and future extractors in whatever language suits them. A shared schema prevents drift, and
hand-written parallel types are exactly that drift. If a type will be rendered in a browser or
produced by an external service, it is in that class, whatever package it happens to live in.

Two types shipped as Go and were converted for this reason. A **candidate** fact crosses twice by
design, to a browser where a person accepts it and to an extractor that may be a separate service,
so leaving it in Go guaranteed a hand-written TypeScript twin later. A **work item** was the subtler
case. Its neighbour `review.Report` is a Go type with a twin, so a Go type looked consistent. But
its own member `UnmetDependency` was already proto, and that made a Go wrapper a THIRD
representation of one thing rather than a second.

**What this leaves open.** `check.Finding` and `review.Report` are the same inconsistency one level
up and are deliberately untouched. Converting them means changing the CLI and service converters,
and that is a refactor with its own risk rather than a fix. When one is next reworked, this is the
rule.

**A new type can need a separate proto PACKAGE rather than the nearest one.** A candidate went to
`agni.v1.candidate` rather than into `param`. A proposal is not a fact and has no standing until a
person accepts it. It is a lifecycle stage that must never reach a corpus by itself, so it does not
belong inside the contract a corpus is made of. The test is whether the thing is the same KIND of
claim, not how close its subject matter is.

**Reopen if** a type is genuinely never leaving the process. The cost of proto is real (regeneration
on both runtimes, presence semantics), and paying it for something that will only ever be a Go
intermediate is waste.

---

## A stale verification is untrustworthy data, not trustworthy data

**Question.** The review layer's ratification axis decides whether a fail ran on data worth acting
on. It judged by extraction method and confidence. Once a value can carry a human verification
pinned to a document revision, what does that axis do when the document has moved past the revision
that was checked? Treating it as untrustworthy demotes to Provisional every finding based on a
revised document. That is safe and potentially very noisy.

**Answer. Stale and unknown are both untrustworthy.** A verification is a claim about a specific
revision. Once the corpus holds a different one, the claim is not evidence about the document in
hand. The accurate report is "someone checked this, but not this version of it". Provisional means
exactly that here, a re-confirm task rather than a defect or a clean pass. `unknown` goes the same
way. It means a verification exists but no revision is recorded to compare against, and a caller
that cannot check must not be told the answer is fine.

The noise concern is real, and the noise is intended rather than a side effect. A vendor revision
genuinely does invalidate the evidence under every value read from that document, and re-confirming
a known row against a known page is a much smaller job than finding it in the first place.
Provisional is already the bucket for work a human owes the corpus.

**One fact made it non-optional.** `param.MarkVerified` raises `confidence` to 1.0 to keep the older
signal in step, and nothing ever lowers it. So a confidence-only test INVERTS staleness, which is
worse than missing it. A verification of a superseded revision scores as the most trustworthy data
in the system, precisely because a person once checked it. Leaving the axis alone was not a neutral
choice.

**A value with no verification record is deliberately unaffected.** It reads `unverified` and is
judged on method and confidence exactly as before. Anything else would demote every hand-seeded
fixture in the corpus the moment this merged, and "nobody has verified this" was never a claim that
a document revision could falsify.

**Reopen if** a deployment finds re-confirmation cost dominates. The upgrade is diff-aware
invalidation. If the cited table's own content hash did not change across the revision, carry the
verification forward. `derive.Patch` already keys on a table content hash, so the input exists. That
is strictly harder and should be driven by a real corpus, not designed against a guess.

---

## A document revision is recorded for the reader, and never compared

**Question.** Staleness is decided by content hash. A hash is unreadable, so a stale fact could report
only "these two hashes differ", which nobody can act on. Should the schema also carry the revision as
printed ("SCES650K"), and if so where?

**Answer. Yes, on `Verification`, as display only.** There are two parts, and the second is easy to
get backwards.

It is needed because Provisional exists to generate a re-confirm task for a human to pick up.
"Verified against SCES650K, corpus now holds SCES650L, page 4" is that task. Two hashes is not. The
revision is the only part of the record a person can act on.

`SourceDoc` was the obvious home, and it does not work. A re-seed rewrites
`SourceDoc`, both hash and title, and that rewrite is precisely the event that makes a verification
stale. A revision recorded there would be destroyed by the one thing that makes it worth having. It has
to be snapshotted onto the `Verification` at the moment of verification, frozen beside the hash it was
taken with. `SourceDoc.title` continues to name the revision the corpus holds now, so a citation
carries both sides and a report can name each.

**`MarkVerified` takes the document, not a hash.** The key and the snapshot are read from one place
so they cannot disagree. Passing them separately would permit a record that goes stale correctly and
then names the wrong revision to the person asked to re-confirm it. Of all the ways the record could
be wrong, nothing downstream can detect that one.

**It is never a comparison input, because a printed revision does not track content.** Vendors
reissue silently without moving the printed revision, and move the printed revision without changing
content. Two files stamped "Rev K" may differ; two differing strings may describe identical bytes.
Deciding staleness on the printed name reintroduces exactly the silent decay the hash prevents, with
a better cover story. The field is also not orderable (K/L/M, 1.0/1.1, A/B, bare dates, "Rev K.1"),
so there is no general "how many revisions behind". The proto comment says all of this at the field,
because the pressure to short-circuit on it will arrive from someone who has not read this file.

**Reopen if** a vendor-neutral structured revision ever becomes extractable and someone wants ordering.
The answer would still not be to compare it; it would be to render it better.

---

## A text-width estimate is kept at 0.6 em per glyph

The caption-condense decision and the free-text column fit share one width estimate,
`glyphAdvanceEm`. It held exactly while the backend drew one monospace face. It is now an average
over a proportional one, and the question is whether to re-fit it.

**No, and the measurement is the reason.** Across 31 realistic schematic runs (net names, ref-des,
values, packages, pin names and numbers) the weighted average is **0.6147**, spanning 0.514 for
`6.3V` to 0.736 for `DGND`. So 0.6 under-predicts by 2.4%, and both callers only decide *whether* to
condense. A 2.4% shift in that threshold is not worth moving the column fit and every golden.

**This also records a trap.** An earlier estimate of 0.64 came from eyeballing two uppercase net names
and overstated the error threefold, which was almost enough to justify the change. A per-run figure
from a couple of samples is not an average; if this is reopened, it needs a measured corpus and a
reason that needs the precision.

---

## A format's own text-size convention is converted in the reader, not the renderer

EDIF's `textHeight` is a line pitch rather than an em size, so it is divided down to a glyph height
where the file is read. The alternative was a per-format interpretation in the render layer.

**The reader owns it, because it is a fact about the format.** `geom`'s height field means glyph
height and the renderer maps it straight to `font-size`. A reader exists to translate a format's
spelling into the contract's meaning. Putting it in the renderer would also have been actively
wrong, because KiCad states a glyph height directly, and a renderer-side conversion would have
shrunk every KiCad render by 24% for no reason.

---

## The residual gap on inherited pin-label sizes is not fitted away

Some pin labels inherit their figureGroup's height. They still render about 1.37x the size printed
by the authoring tool. Pin labels stating their own height render at 0.96x.

**It is left alone deliberately.** That tool prints pin names in a STROKE font at a different ratio
from the Arial it uses elsewhere (1/1.8 against 1/1.3148), and 1.8 / 1.3148 = 1.37 accounts for the
gap exactly. Closing it would mean a per-figureGroup ratio calibrated on one exporter's font choice.
That is fitting rather than reading, and it would be wrong for the next exporter. We render one
face; matching a substituted stroke font's point size is not obviously the goal even when it is
achievable.

**Reopen if** a second export from a different toolchain shows the same per-group ratio, which would
make it a property of the format rather than of one printer.

---

## A design whose descriptor does not parse is refused, not served with a warning

`ProjectResolver.Overlay` returns an error when the descriptor governing a design fails to parse,
and the surfaces refuse the run. The alternative considered was to serve the run and MARK the
results as computed without the project's configuration.

**Refusing won, and the reason is where the marking would have to live.** A banner on the page is
not attached to the thing that gets quoted, because findings are screenshotted, pasted into tickets,
and exported to reports, and every one of those carries the numbers away from the chrome. On one
folder, composing with and without the project's config gave different findings. The project's own
lexicon would not have raised 40 of them, and it would have raised 95. So a marked-but-served run is
a wrong answer, and its caption does not travel with it.

It also settles a CLI/server disagreement rather than adding one. `agni check` was already fatal on
this input by a different route, so serving it in the viewer meant the same file was an error in one
surface and a badge in the other.

**Reopen if** a deployment needs to render a half-configured folder, provided the marking is
attached to the RESULTS, per-finding, rather than to the page. If it cannot, this answer stands.

---

## An empty mount root is hidden from the design tree, not exempted from pruning

When the tree learned to prune folders with no readable design under them, mount roots were
exempted. An operator configures a mount by hand, and a mount silently missing from the sidebar
reads as broken rather than empty. That exemption is now gone. Mounts are pruned by the same rule,
and the tree reports how many it hid.

One argument decided it. The exemption was optimizing the design page for a tenant that is leaving.
A mount of datasheets motivated keeping empty roots visible. Datasheets are becoming their own
service, and then that mount stops being served to this page at all. Shaping the design tree around
a temporary neighbour gives a worse tree now and nothing later.

The discoverability objection was real and is answered in the UI rather than in the listing.
`ListMounts` returns `pruned_mounts`, and the sidebar says how many folders it hid. Both trees do
this now, each naming what it opens. So the operator sees "1 folder hidden (no designs)" instead of
a shorter list with no explanation. If a mount's root cannot be read at all, the mount is kept and
shown, since an unreadable root is a mistake to surface, not evidence of emptiness.

**Reopen if** a mount is ever expensive to walk enough that pruning at page load costs more than the
empty root did. The answer then is a cache, not an exemption. A week later the second half of this
was settled. The rule is "no file this client can open" rather than "no design". The request
carries the kinds, and the datasheets tree prunes by the same walk.

---

## Docs search is a static index over the built site, not a hosted service

**Question.** The docsite had no search. Should it use Algolia DocSearch (free for open-source
docs, and this repo qualifies), a hand-rolled client-side index, or a static index generator?

**Answer. A static index (Pagefind), built over `dist/` as the last step of `make build`.** The
docsite is 170 pages and about 136k words. At that size the answer is not obvious, so it was
measured rather than argued.

Rule out a hand-rolled Lunr-style index first. A genuine full-text index over this corpus runs to
megabytes of JSON, and all of it must download before the first query resolves. Trimming it to
titles and headings gets it small again, but the value of these pages is in the gotchas buried
mid-page, so a title-only index answers the wrong question. Pagefind's index is 1.6MB on disk,
sharded into 11 chunks plus one fragment per page, and a query fetches the WASM, one or two shards,
and one fragment per result shown.

Algolia would give better relevance and real typo tolerance. It was declined because it puts a third
party and a network round-trip in the path of a core navigation feature, and it needs a crawler
config kept in sync with the nav. Neither cost brings anything the static index does not already do
well enough on a corpus this size.

**The identifier question was measured.** The obvious objection is that
this docsite is full of `readDesign`, `--symbol-path` and `nav_test.go`, and that a word-based index
will not find them. It does. camelCase is indexed as ONE token, so `readDesign`,
`readdesign`, `READDESIGN` and `readDesigns` all return the same single correct page. Hyphens,
underscores and dots DO split, so `--symbol-path` degrades to `symbol` AND `path` unless quoted;
quoting restores it because the parts stay adjacent. An alias layer was prototyped and works, since
five mechanisms all index, including `display:none` text. It was NOT shipped, for three reasons. It
is per-page maintenance for a problem that only affects hyphenated flags. Quoting already fixes
those. And Pagefind indexes hidden text, so an alias block is indistinguishable from keyword
stuffing on a public site.

**What this leaves open.** A term with no exact match anywhere degrades to a loose match instead of
returning nothing. `agniRun` is a build-time directive and never reaches the rendered HTML, so a
search for it matches all 170 pages. `termSimilarity` only reorders and cannot filter this; result
score does not separate a valid rare term from a garbage one either. A "no exact match" guard would
have to be built on the client.

**Reopen if** the corpus grows enough that a 1.6MB index stops sharding usefully, or if typo
tolerance turns out to matter more than the hosted-dependency cost.

---

## A verdict goes in the URL as a query param, not as a path resource

`?verdict=<id>` on the viewer's design page, rather than `/designs/<mount>/<path>/checks/<id>`.

The path form was argued for first, on the grounds that a verdict has its own identity and content
and is therefore a resource rather than a fifth view knob beside `sheet`, `mode` and `layout`. That
conflated two different things. **The choice of verdict in the open viewer is SELECTION STATE**, in
the same category as the choice of sheet, and a query param is the right home for it.

A server-resolved `GET /checks/<id>` is a genuinely different feature. It returns one verdict,
recomputed by the server, and needs no viewer, and the resource argument applies to it. This
decision does not block it, and the two do not compete.

Arity blocks the path form, not taste. `/designs/<mount>/<path...>` has a
variable-length path, so a two-segment verb suffix cannot be distinguished from a folder without
leaning on the trailing slash, which proxies and browsers normalise. Fixed-arity design identity
removes the ambiguity by construction, and the ingredients exist (`Design.name` is already an
identity separate from `Design.uri`), but adopting it is a URL-space migration rather than a flag.

**Reopen if** design addressing moves to a fixed-arity identity for other reasons. The path form
then becomes cheap, and `?verdict=` can alias to it.

---

## A rule STATES its considered set; the engine does not infer it

`check.Rule` carries a `StatesConsideredSet bool` beside an `Eval` that returns `[]Verdict`, and both
the flag and the redundancy look removable. Three ways to remove them were considered and none works.

**Infer it from the verdicts.** An unconverted rule returns a list of `Fail` verdicts, which is
structurally identical to a considered set whose every subject happened to fail. Nothing in the data
separates them, so inferring would present ~50 rules' failure lists as coverage. The whole verdict
layer exists to remove that false-assurance shape. It would be most convincing in a report, and a
report is exactly where it would do most damage.

**Carry it in the return value, with nil meaning "declined" and empty meaning "considered
nothing".** Go does distinguish them, so this is representable. It is still wrong, for two reasons
found by looking. The distinction is produced BY ACCIDENT, since `var out []Verdict` with no appends
returns nil, so `single-pin-net` announces "I decline to state a considered set" on any design
containing no nets. And this codebase deliberately erases that channel elsewhere. `Spec.Eval` and
`VerdictsToFindings` both force `[]Finding{}` rather than nil, and a comment records the parity
break that taught them to. A field set once at declaration cannot be produced
by control flow inside a body; a returned slice can.

**Have the engine work it out.** It cannot. An overlay or a future non-Go plugin can provide a
rule, and such a rule is opaque. It receives the `check.Model` and returns verdicts, and nothing
about it can be decomposed. So the contract has to be a DECLARATION by the author. A declaration
also fails in the safe direction. Forgetting the flag under-reports a rule, and no one can set it
and be believed while reporting only failures.

`Spec.Scope` is not a counter-example. It lives on the spec, not the rule, precisely because the
spec is declarative and the ENGINE enumerates `Over` on the rule's behalf. So the engine has to be
told which elements are the rule's business. A Go rule needs no such field,
because it enumerates its own subjects and does not emit verdicts for things it is not about.

All of this is migration-only. When the last rule converts, every rule sets the flag, the filter in
`RunVerdicts` becomes a tautology, and the field and `FailuresOnly` delete themselves, leaving a
single `Eval(Model) []Verdict`.

---

## A datalog rule's considered set is declared, not derived from its goal

`query.RuleFromQuery` compiles a `FindingQuery` into a rule. Since agni issue 424 a `FindingQuery`
may carry a `Domain`. The `Domain` is a second goal, and its rows are the subjects the rule
examined. The obvious question is why the bridge does not work that out for itself.

It looks derivable, and for two of the six profile requirements it genuinely is. `unprotected(?n)`
is `needs_esd(?n), in_use(?iu), not esd_ok(?n)`, so the domain is the body minus its negated literal.
Generalising that breaks on three of the six, each differently.

**`signal-dangling` has no negation at all.** Its body ends in a comparison, `net.pin_count(?n, ?c),
?c < 2`, so "the body minus its negation" is the body. The rule would then report its faulted
subjects as its considered subjects. The rule-level decision above rejected exactly that
false-assurance shape, and this is the same shape one level down.

**`signal-missing` has two negated literals and only one is the test.** The rule checks `not
has_signal(S)`. The host guard `not any_host("y")` is SCOPE, because a design that declares a host
is covered by the precise host path and was never in the convention rule's domain. Nothing in the
syntax distinguishes them, and dropping the guard would report every host-annotated design as
considered here and pass it twice.

**`crystal-load-caps` negates its exemption beside its test.** `not net.external(?net)` excuses a
terminal that leaves the board, because its load capacitor is on somebody else's sheet. Sweeping the
exemption into the domain reports that terminal as a PASS, claiming the rule confirmed a capacitor it
never looked for. A refusal to judge is not a verdict.

The same distinction applies to a capability gate. `power-pin-mistyped` keeps `has_nc_channel` in its
domain, because that predicate asks whether the FORMAT can answer rather than whether the pin passes.

So the split between test and scope is semantic, invisible to the syntax, and known only to the
author. Suppose a derivation is right four times in six. It OVERSTATES coverage on the other two,
and that is worse than stating none. An author who supplies nothing gets the failures-only shape,
which claims nothing at all.

**Reopen if** a goal-body annotation appears that marks a literal as scope rather than test. That
would move the knowledge into the data instead of inferring it, which is a different proposal and a
reasonable one.

---

## The check report is HTML, and its templates are not a feature

`agni check --verdicts --format html` renders a report; the verdict report has no markdown form
(`--format markdown` is the findings report), and there is no way to supply your own template. Both
were asked for and both were declined for reasons that still hold.

**Markdown was the first proposal and HTML won on adoption, not features.** Engineers already read
HTML from the in-house checker, it collapses natively, and it survives being emailed
or opened from a `file://` path. Markdown's one real advantage is being diffable across board
revisions, and the CSV keeps that by remaining the machine substrate, with the report a view over it
rather than a replacement.

**`html/template` is used for correctness, not tidiness.** Every subject and message in the page came
out of a design file the engine did not author, so a net named with an angle bracket would inject into
the report if this were string building.

**Caller-supplied templates are a different question and the answer is "not yet".** The hard part of
a template is the CONTEXT rather than the layout, and publishing one freezes a data model before
anyone knows what the report should look like. Getting the context wrong is worse than getting the
layout wrong, because the context is the contract. The aggregation therefore lives in a tested Go
model (`core/report`) with the layout as a template over it. Exposing templates later is then a
small step rather than a redesign. Reopen this when there is a second consumer wanting a different
shape, not before.

---

## A verdict's subject is a tuple; a finding's subject is one entity

`Verdict.Subjects` is a list and `Finding.Subject` is not, and the asymmetry is deliberate rather than
a stage of a migration.

**A verdict needs a tuple because some rules ask about a RELATION**, and a relation belongs to none
of its entities alone. A clearance violation is a distance between two nets. Take a regulator
over-driving a part it feeds. Only the regulator, the rail and the load together pin that down,
because one source feeding one load over two supplied rails is two different answers. A strap group
is a device and the N nets encoding its value. Naming fewer than all of them gives several answers
one id. That was invisible while verdicts only projected down to findings. It is wrong now that
`core/report` links every row by `VerdictID`.

The arity is not two, so the fix is a tuple rather than a pair. It was measured before it was
built. One FET with its drain on `+60V` and its source on `+55V` produces two findings under one
ref-des, and `stdlib/rules/intent/strapgroups.go` already carried a comment admitting it named
`Nets[0]` as a stand-in with the rest "named in prose and reachable nowhere".

**A finding must not have one, because the two fields answer different questions** and only one of
them is allowed to be incomplete. A verdict's tuple is IDENTITY, so incompleteness is the bug. A
finding's subject is an ACTION TARGET, the one entity a reader has to change. A reader cannot act on
an answer with three entities in it, because they would have to pick, and the rule's author knows
which better than they do. Everything else the sentence names is already in `Context`,
typed and ordered.

Going N-ary on findings was considered and costs four things to gain one. It reshapes 44
hand-authored `.expect.yaml` sidecars, the one place a person writes findings by hand. It makes
every by-kind axis ill-defined (`groupFindings(axis: "kind")`, `sortFindings`, the report's row
sort) for a tuple mixing a component and a net. It forces `findingKey`'s collapse identity to
canonicalise an order that is DIRECTIONAL for `pin-tracking`, where subject-minus-reference is the
claim. And it removes the contract's one opinion, that an author must choose what to point at. It
would gain equal standing for every entity, in a consumer that wants it. `Context` already provides
that. The cross-tool comparison in `core/results` joins on subject plus context for exactly that
reason, and that join is a three-line change rather than a schema one.

`TestFindingSubjectComesFromTheVerdictsTuple` holds the two together. A reader is told to change one
entity, and the test requires that entity to be one of the entities the rule looked at. Kind may
differ, since a pin-scoped verdict legitimately carries a part-scoped finding.

**The id is generated and never parsed.** `<rule>:(<kind>:<ref>,...)`, with the four characters the
tuple syntax uses percent-escaped inside a ref. Nothing split it apart before either; the old
"split on the first two colons" rule existed because there was no structured alternative, and now
`subjects` carries the structure typed. So a ref can keep its own colons
(`symbol:Library:Symbol`) and its own commas (an endpoint's ref is literally `0,0`). The escape is
needed because a separator is always followed by `<kind>:`, so an ordinary comma is safe. A ref
containing the whole sequence is not safe. Unescaped, `("A,net:B")` and `("A", "B")` are one string.

**Order belongs to the rule, never to the framework.** A framework that sorted every tuple would
invert `pin-tracking`'s claim. A symmetric relation canonicalises inside the rule instead, as
`copper-clearance` orders its pair by name before building the verdict.

---

## A finding's context entities are not findings about themselves

`Finding.context` names the entities a message mentions but is not about, so a crystal-load-caps
finding filed under the crystal can still reach the terminal net it names. `#259` left an open
question behind. Should the projection of findings onto a selection then count that finding under
the context entity too?

It should not. Grouping by subject PARTITIONS the findings. Because of that partition, "the union of
what I clicked equals the full pass" is a fact rather than a hope. Counting one finding under two
entities breaks that property, and the per-entity view depends on it. It would break silently,
because the per-entity counts would simply stop summing to the run.

Context makes a finding REACHABLE from another entity without making it ABOUT that entity. Those are
different relations and the panel renders them differently, as a clickable chip beside the message
rather than as a row in the entity's own list.

Reopening this needs a concrete case where a reader looked for a finding under a context entity and
was right to expect it there. "It would be convenient" is not that case, because the chip already
serves the convenience.

---

## A tripwire for supply nets invisible to the naming vocabulary was measured and dropped

Proposed as a sibling to `rail-not-classified`, which only fires when a net's NAME declares a
voltage. The gap looked real. Picture a net that feeds a power-input pin and carries no rail role,
and whose name declares nothing. Every name-gated rail rule misses it, and so does that tripwire.

It was measured on a real multi-thousand-component board before anyone built it (August 2026,
against the catalog of the day), and the numbers argued against it. 91 supply nets were unrecognised
against 18 recognised. That looks like a strong case until you declare the project's conventions
lexicon. Then rail recognition moves to 62, and `rail-not-classified` drops from 45 findings to
**zero**. The existing tripwire was already saying the right thing, 45 times, and the remedy was
configuration rather than a new rule.

Afterwards ~36 auto-named nets remained (`$…` from the exporter), and no lexicon can help with them.
It is not clear what a reader would DO about them, since you cannot name an exporter-generated net
without changing the source schematic.

The measurement also found something better. All 14 of that board's `decoupling-present` findings
were false positives on switching nodes, gate drives and sense lines. That is a defect in a shipped
rule rather than a gap in coverage, and it became its own ticket.

Reopen if a design shows a large unrecognised-supply population AFTER its conventions are declared,
which would mean the lexicon is not the answer there.

---

## A docsite diagram is included at build time, not linked as an image

**Question.** Hand-authored SVG pasted into a markdown page buries the prose either side of it under
several hundred characters of path data. Should the diagrams move out into files and be referenced
as `<img src="...svg">`, the obvious way to reference an image?

**Answer. They move out, but they are INCLUDED rather than linked.** The page carries `{{
includeFile "figures/<name>.svg" }}`, which reads the file at build time and returns raw HTML, so
the SVG is still inlined in the rendered page. Linking would break the theming rule, because an
`<img>` renders in its own document and inherits nothing from the host page, so `currentColor`
resolves to the SVG's own default and `var(--accent-color)` resolves to nothing. For the same
reason, both image-referenced diagram sets under `static/images/` already carry hex literals on
purpose.

**What this leaves open.** The two modes are not freely interchangeable, and the tag does not make
it a config flip. Going linked also means rewriting every figure to a theme-neutral palette. The
indirection genuinely gains one thing. The strategy lives in ONE function, so minification, caching,
or a wrapper element could be added without touching a page. A figure shared by SEVERAL pages would
be the trigger for wanting the other mode. An include copies its bytes into each page, while a link
would let the browser cache it once.

**That trigger has since fired, and the answer did not change.** As of the readability pass, five of
the 44 included figures had two callers each, because that pass reused a diagram wherever one
already said the right thing rather than drawing a near-duplicate. `decoupling-capacitor` and
`absolute-maximum-rating` and `via` are each on a term page and a `learn/` chapter, `net-rename` is
on a guide page and a tutorial rung, and `covered-vs-answered` is on an architecture page and a
tutorial rung. The median figure is about 2.8 KB, so the duplicated bytes come to roughly 12 KB
across the whole site, against losing `currentColor` and `var(--accent-color)` on every figure.
Reuse turned out to be the argument FOR the include rather than against it, since one file serves
two pages with no second copy to drift.

**Pagefind does NOT index SVG text.** This was measured while deciding. Prose phrases from a term
page appear in its search fragment and the same page's SVG labels do not. So inlining costs nothing
in search noise, and diagram labels are unsearchable in either mode. The first attempt at that check
returned zero for the control as well and would have supported the same conclusion for the wrong
reason.

---

## Deep rationale on a docsite page is collapsed, not deleted

**Question.** The readability pass over `docsite/content/` was meant to make dense pages readable.
The pilot on the datasheet-layer page ended at 38% fewer words on the page and only 14% fewer
overall, because the difference went into `<details>` blocks rather than out of the file. Is that a
real reduction or an accounting trick, and should the collapsed material simply be deleted?

**Answer. It is kept collapsed.** These blocks hold measurement and post-mortem. They hold the
numbers a threshold was calibrated against, the bug that made a field necessary, and the three rules
that defeat an obvious inference. None of it is reconstructible from the code, and all of it makes a
decision arguable rather than merely readable. On-page length governs whether a page can be
skimmed. A `<details>` costs a passing reader nothing, and its content is still one click and one
`grep` away.

Applied across the nine `architecture/` pages, on-page word count fell between 1% and 31% per page
while totals moved a few percent either way. `stack.md` shows the trade most plainly, with an identical
total and a third less on the page.

**It does NOT apply to every page.** A reader arrives at a reference page with a question, so
hiding the reasoning costs nothing until the reader wants it. A teaching page is read start to
finish, so hiding the reasoning is hiding the chapter. The `learn/` pass therefore collapsed nothing
at all, and the `tutorials/` pass collapsed nothing either. The same reasoning splits the glossary
convention. A `learn/` chapter teaches a term in full the first time, and only later mentions are
tagged. So that section gained figures and almost no tags.

**What this leaves open.** A closed `<details>` is not reliably reachable by a browser's
find-in-page, which varies by engine and by whether the content opts into `hidden="until-found"`.
Nothing here depends on it today, since the collapsed material is rationale rather than lookup.
Contributors grep for the checklists, so those were deliberately left on the page. If someone needs
to FIND a block and it ends up collapsed, reach for `hidden="until-found"` rather than reopening
this decision.

---

## A recorded locator is renamed once at read time, not repaired by each writer

Provenance recorded the absolute path handed to the CLI, so every format that prints a locator
printed the producer's directory layout and `--results-out` stored it. The question was where to fix
it, and the answer is settled. Rename once, immediately after the read, and leave every writer
ignorant of the problem.

Two repairs already existed, and the third surface reached neither. `portableCites` shortened a cite
on the way out of `query`, `forDisplay` shortened one on the way out of `results`, and a stored
document went through neither. That is the shape of a write-time fix. Each covers the surface in
front of its author, the next output format starts uncovered, and the gap is invisible because the
covered surfaces look right. Renaming at read time makes a surface correct without knowing it
exists.

**The recorded name is the mount-relative tail, not the `mount://` URI.** A URI is portable for
addressing inside one process and meaningless outside it. A CLI run MINTS a mount for an argument
outside every declared mount, and that name dies with the process. The tail means the same thing to
a reader holding the design. `CheckReport.source` had documented itself as carrying exactly that
since it was written.

**The rewrite walks by reflection rather than visiting the types that carry a locator.** Nineteen IR
messages carry one and the geometry sidecar carries its own. A hand-written visitor is shorter to
read and fails in the expensive direction. A twentieth message gains a locator, the visitor keeps
compiling, coverage silently drops, and the output still looks like an answer. The map branch of the
walk is unexercised today because no schema has a message-valued map reaching a locator. It exists
because a walk can skip a map field without noticing, and no other field kind has that risk.

**It has two costs.** A file outside every mount is recorded by base name alone, losing its
directory. That case is a symbol library resolved through `--symbol-path` from outside the design
tree, and the alternative is publishing the host path, so the trade is not close. Separately, a
query's citation list is sorted and the source string is one of the sort keys, so this changed the
ORDER of two committed captures, since `/private/var/…` sorted ahead of `datasheet …` and
`designs/…` sorts behind it. The order in the repo had been an artifact of a path nobody was
supposed to see.

**What this leaves open.** `portableCites` and `forDisplay` are now redundant for both hosts this
repo ships. They are still in the tree. A host that builds a `formats.Loader` without `SourceName`
and reads by absolute path would still want them, and no such host exists to test against. Removing
them is observable through that sort order, so it wants its own change. It is ledgered in
`OUT_OF_SCOPE.md`.

---

## A query view is a rendering type, not a wire type

**Question.** `core/report.Table` is a plain Go struct. Should it be a proto message, since a query
answer is obviously something that crosses boundaries?

**Answer.** No, and the package already contains the precedent. `report.Report` is a Go struct
carrying `URLBase`, `MountPath` and `Generated`, which are presentation framing rather than facts
about a run. The check report's WIRE form is `checkspb.CheckReport`, assembled separately in
`service/report.go`. Rendering type and wire type are deliberately different things here,
and `Table` follows `Report`.

There is a stronger reason. A wire type for a query answer already exists. `webapi.RunQueryResponse`
carries the columns, the rows and the cites, plus per-cell sheet badges and locate reasons for the
viewer's navigation. Making `Table` a proto would be a SECOND wire message for one answer.

`Table` is also deliberately narrower than that response. The sheet badges and locate reasons stop
at the CLI, because they mean nothing in a file. A rendering type exists to narrow. Someone may cite
three fields as evidence that it should cross, `Title`, `Query` and `Source`. They belong to
whoever is rendering. `Title`, for one, comes from a `--title` flag, so it is the caller's intent
rather than a property of the result.

**Today `Table` never crosses anything.** It is built at the CLI from `RunQueryResponse` and rendered
to stdout. The web client does not use it at all; it renders the response into TSX directly.

**A second renderer would reopen this**, and browser export (#127) would be the first thing to
create one. Three routes then exist, and only one leaves `Table` alone. The server renders and
returns bytes, the client reimplements `table.go` in TypeScript, or `Table` becomes a wire type. The
first is the recommendation. It is recorded on #127 so the second is not written by reflex. The
second looks natural from inside the frontend, and it would duplicate the escaping rules, which are
easy to get subtly wrong.

**Amended by agni 862.** The second renderer arrived as the Python client's workbook, and the rows
now travel as a projected `Table` message rather than as bytes, so a client encodes the engine's
rows in any format it writes. `core/report.Table` is still this entry's rendering type for a query's
markdown and html documents. See "An answer has one projection to rows, and a table is an encoding
of it".

---

## An agniRun step boundary is declared, never inferred

**Question.** A run spec used to produce one capture for a whole script, so a lesson running two
commands printed both commands and then both outputs concatenated. To pair each command with its own
output, can the runner work out where one command's output ends and the next begins, rather than
making every spec author say so?

**Answer. No, and both routes to inferring it are closed by facts about the existing 96 specs.**

Splitting the script on newlines to interleave markers writes a marker into the middle of a file.
Four specs build their fixture with a heredoc (`cat > example.yaml <<'YAML'`). A marker echo
inserted between those lines ends up in the yaml being created.

Mapping captured output back onto the DISPLAYED commands cannot align either. Nine specs set both
`show` and `script`, and in all nine the two have a different line count, because `show` exists to
hide the `| grep` and the `echo "no dot:"` labels. `profile-i2c` shows one line and runs
twelve. There is no positional correspondence to exploit.

So a spec declares `steps:`, each step one command with its own capture. Steps run as separate
processes in one shared scratch directory. So rung 11 can store a results document in one step and
re-render it in the next, and the runner does not have to keep a shell alive and delimit its output.
Shell variables do not carry across, and nothing in the corpus uses them.

**What this leaves open.** The multi-line `script:` form is kept. It is right whenever the extra
lines are setup that the reader must also type. Rungs 4, 5 and 6, for example, open with a
`sed -i.orig` that deletes a tier's line from `project.yaml` (agni 1136), and want it in the same
block as the command it changes. `steps:` is for when
both commands print something the reader compares.

**Reopen if** a spec appears that genuinely needs one shell across steps, which means shell state
that is not a file. Interleaving markers is still not the answer. The answer is to pass the state
through the filesystem or through a step's own script.

---

## Naming a design's entry attaches every declared companion, board tier included

**Question.** When a caller names the entry file rather than the design folder, should resolution
attach only the geometry companion (fixing the visible rendering problem) or every declared companion
including the board?

**Answer. Every one, because the alternative is arbitrary.** The fix depends on one claim. Naming
the entry IS naming the design, since the descriptor says which file the entry is. Suppose a design
got its sheets from a companion but not its copper. That would be a third resolution mode, and
nobody asked for one. The docsite already states the principle for the companion-named case. A
design's declared board is its board whichever view you point at.

The cost is real and was accepted deliberately. Naming the entry now runs the board-tier rules, so
on the tutorial project one invocation went from 15 findings over 32 rules to 28 over 36. None of it
is new analysis, since the folder form reported all of it already, but **a CI gate pinned to an
entry filename sees more findings than it did before**, and with `--fail-on` it can go red on copper
that invocation was never checking. `--as-named` restores the previous single-file reading exactly.

**What this leaves open.** Nothing about the entry. An UNDECLARED sibling still gets no companions,
and that guard is kept. A later revision of the netlist sits in the same folder and is a legitimate
analysis source, so inferring a relationship would turn a diff of two revisions into a diff of one
against itself. Companions are still declared file by file.

**Reopen if** a design appears that wants its sheets from a companion and its copper from nowhere.
That is a descriptor that should not declare the board, not a fourth resolution mode.

---

## A writer is named for its format, not hoisted behind a generic Write

**Question.** The read side dispatches through one registry, where `formats.Format` carries a
`Design` hook, a `Geometry` hook and a `Board` hook, each nil when the format has no such tier, and
every derived surface reads that one table. When the EDIF netlist writer merged and a second writer
became foreseeable, should the write side mirror it with a `Write` hook per format?

**Answer. No. Two facts break the symmetry, and neither is about EDIF.**

There are TWO geometry messages, not one. `geom.SchematicGeometry` is the drawing (sheets,
placements, wires, labels) and `geom.BoardGeometry` is the copper (outline, layers, pads), and they
live in separate proto files because they are separate things. Formats split on which they carry.
`.eds` and `.kicad_sch` carry the schematic, and `.kicad_pcb` and IPC-2581 carry the board. A single
geometry hook would therefore be the wrong shape for half the table. The read side gets away with
one hook per tier because a reader PULLS tiers independently, and `Loader` already has three doors
for that reason (`FaithfulGeometry`, `ResolveGeometry`, `BoardGeometry`).

And a writer's output SHAPE varies where a reader's input shape does not. Every reader is handed one
path. A writer is not, because a KiCad schematic hierarchy is a root sheet, its child sheets, a
symbol library and a project file, so its writer needs a directory and a naming policy rather than
the single `io.Writer` a shared hook would impose. A generic hook would have to grow a filesystem
abstraction, and decide single-file versus n-file, before it wrote a byte. That cost gains nothing,
because the caller already knows what it is writing to.

**What this leaves open.** Concrete per-format writers, named for what they emit. That shape is
already in the tree. `edif.WriteNetlist` and `ipc2581.Write` exist today. `edif.WriteSchematic`
would take an EDIF-local Document (the netlist plus its schematic geometry) when something needs a
drawn EDIF, and a `WriteBoard` would take `geom.BoardGeometry` if the deferred IPC-2581 copper tier
is ever picked up. Each declares its own C6 fidelity contract, as `ipc2581.Write` already does for
the copper it omits. The caller resolves the output target and picks the writer in `emitFormat` in
`cmd/agni`, and its `.eds` refusal names the distinction where someone will hit it.

**Reopen if** three or more writers exist AND their output shapes have converged on one file each, so
a shared hook would no longer have to model the filesystem. Two writers is not evidence; the second
one arriving with a different output shape is evidence AGAINST.

---

## Datalog is one query shape, and shipping without it was never the goal

The question was asked directly. Can the engine ship without datalog and add it back as an
extension, given that agni treats datalog as a first-class citizen while the primitive should be the
IR and the Model?

The framing is right and the remedy is not. Removability was measured and rejected; peer status was
adopted instead, and C29 encodes it.

**The core was already clean.** `go list -deps ./core/check` returns no `core/query`, and the same
holds for `core/model`, the readers, diff and render. C19 already named `check.Model` the primitive.
The rule catalog was already language-plural. As of this decision, 47 built-in rules were Go or
Spec, 15 intent rules were Go, and exactly ONE hand-authored datalog rule shipped
(`dl/power-pin-mistyped`). All of them register
through `check.RegisterSource`, whose currency is a struct with an `Eval func(Model) []Verdict`, so
nothing downstream can tell where a rule came from.

**Deleting the engine would have cost 34 of 96 rules and three surfaces**, as of this decision. All
33 interface-profile rules
compile through `query.RuleFromQuery`, plus `profiles.Coverage` behind the web coverage panel,
`agni query`, and review-manifest house rules. Those are multi-way joins over `component-on-net`,
`pin.net` and `reaches`, with negation and derived relations. Datalog is good at that work. A second
imperative compiler for the profile mechanism would contradict the one-mechanism claim that profiles
exist to make.

**The sharper finding is a structural limit on datalog.** It answers set-of-tuples questions. It
cannot return a path, a subgraph, a tour, or a shortest route, and this evaluator makes both reasons
concrete. `aggregate` runs only at final projection (`eval.go`, now in `jaala/datalog`), never
inside `materialize`'s fixpoint, so no recursive rule can carry `min` or `count`. And `Term` is
Var/Str/Num with no function symbols, so a path cannot be a value at all.

The engine already computes what the tuple then discards. `(*irModel).Reach` (`core/check/reach.go`)
is a bounded BFS recording `Parent` (the spanning tree) and `Depth` (a shortest distance, since BFS),
and `Reach.PathTo` / `ThroughOnPath` return ordered routes today. `reaches` projects only
`(from, to, hops)`, so the route died at the boundary until `route` and `agni trace` shipped (agni
issue 518, see "A path is not a query column" below). `PullUpPathToRail` is a SECOND independent BFS,
written because the shared walk refuses bus-like nets and a rail is bus-like.

So the target is three peer shapes over one fact layer, none primary. They are `check.Spec` for
per-entity questions (no fact base at all), datalog for joins and closure, and a topology shape for
routes and subgraphs that does not exist yet as a relation shape (issue 374). `ruledef.proto`
already stated this with `oneof body { SpecRule; QueryRule; ProfileDef }`; the code had drifted from
its own contract.

This section used to name a gap on the datalog path, where a rule swallowed an eval error into a
clean pass. Issue 540 closed it. `RuleFromQuery` validates and returns an error, `MustRuleFromQuery`
is the form for a query that ships as code, and an eval failure now reports Inconclusive rather than
nothing.

**Reopen if** a second query engine actually arrives. `jaala/datalog` now holds the `Evaluator`
interface, and it is not a place to plug one in. It takes `query.Query` and a concrete `*Base`, so
it swaps a datalog STRATEGY, not a language. A neutral "query IR" is not the answer either. A query
IR supporting join, negation and recursion essentially IS datalog, so building it in core would
mean core owning a query language while pretending not to. The engines meet at
`*check.Rule` and `facts.Row`.

---

## The Datalog engine lives in jaala, and a derived relation belongs to its engine

The evaluator moved out of `core/query` into its own module, `github.com/panyam/jaala/datalog`
(agni issue 731), so a second graph tool (Declaire) can use it and the language can grow in one
place. The engine knows nothing about circuits. A host hands it base relations through a `Source`
and computed predicates through a `Predicates` value. `core/query` remained at its path as agni's
adapter, which projects a `check.Model` through a `facts.Registry` into the engine's positional
tuples, registers `reaches` and `route` as generators over `check.Model.Reach`, and keeps
`RuleFromQuery`, the wire form, the catalog and the teaching examples. The IR types are aliases,
so nothing converts at the boundary and no importer changed.

**The split this settles is between base and derived relations.** C29 says authoring a relation
must not require picking an engine. That still holds for a BASE relation, one projected from the
Model in Go and registered with `facts.RegisterRelation`, which every query shape (Go, `check.Spec`,
Datalog, the future path shape) can read. A DERIVED relation is defined in Datalog over other
relations, and it is different in kind. It belongs to the engine that defines it the way a predicate
does, and only that engine can read it. Two consequences follow.

- Suppose many Go rules need a plain projection of the Model on every run. That relation is a Go
  base relation. `component.net_count` is the example, derivable in Datalog once rules can
  aggregate (jaala#4), and a base relation anyway because Go rules want it.
- A Go rule or a Spec reads any other derived relation through `check.DerivedRows`, which the
  Datalog adapter implements (agni issue 739), so `core` still names no engine. The hook sits in
  `core/check` rather than `core/facts`, because a Spec fact reads it and `core/facts` imports
  `core/check`. The circuit shapes are its first readers (agni issue 1956).

In this sense, too, Datalog is a helper rather than a primitive here. Go extends it
(relations and predicates), and Go can consume what it derives. The primitive is still the Model
and the fact tuple over it.

**The extraction was measured.** agni's whole suite and every tutorial capture ran unchanged
against the extracted engine before it was tagged, and the `core/query` benchmarks matched `main`
within noise. The first cut showed one regression, 25% more allocation on `reaches`. It came from
the generator interface building fresh slices per solution. The interface now lets a generator
reuse its buffers.

**Reopen if** Declaire or another host needs the engine to know something only a circuit tool
knows. That would mean the boundary is in the wrong place, and the fix is to widen the `Source` or
`Predicates` contract rather than to import agni.

---

## Every queryable name has a path in one vocabulary, and the fact layer composes it

A follow-up to the entry above, from agni issue 751. Every callable name in a query now has a PATH:
`net.pin_count`, `component.pin`, `str.contains`, `net.reaches`. A dot separates a module from its
member, a segment is one or the other and never both, and a path has one definer. agni's relations
were renamed to fit (agni PR 752), and the string tests moved under `str` here.

**The vocabulary is jaala's `ns` package, and `core/facts` registers straight into it.** The first
cut of this work copied the tree into agni, to keep C29's fact layer free of any jaala import. The
copy had its own value type, predicate type, module record and an implementation of the two rules,
and agni converted between the copy and the engine's types per fact base. Two implementations of one
rule set drift, and they would disagree outright once names resolve through imports, which only the
engine can do. So jaala split its vocabulary from its engine (panyam/jaala#16, v0.1.3). `jaala/ns`
holds names, signatures and values with no parser or evaluator; `jaala/datalog` imports it. C29 now
admits `jaala/ns` and still forbids the evaluator, and a test holds `ns` free of one.

Four things moved with that.

- `core/facts` composes one `ns.Vocabulary` per registry, with the relations typed from their
  catalog entries, the standard string tests, every registered predicate and every module. A clash
  is refused at load whichever side registered first. `facts.Reserve` is gone, since a name the
  engine provides is now simply registered.
- `net.reaches` and `net.route` left `core/query` for `stdlib/relations`. They are walks over a
  `check.Model` and read nothing an engine owns. A generator reaches the design through the `Source`
  it is handed (`facts.EnvOf`), with a memo so the net index is built once per fact base rather than
  once per binding.
- `query.RegisterPredicate` is gone, and with it the rule that an overlay could register only a
  filter. An overlay registers an `ns.Builtin` with `facts.RegisterPredicate`. A generator takes on
  an obligation that the engine states for it. It must emit only values drawn from the design,
  because evaluation terminates only while nothing invents values.
- `core/query` builds a fact base per design with `datalog.NewBase(vocabulary, source)`, so the
  vocabulary is composed and checked once and shared by every query.

**Column typing moved into the engine.** agni settled rules for inferring a column's kind through
derived relations (agni issue 654). Those rules are jaala's `ColumnKinds` now, and
`service/query.go` maps its answer. The golden snapshot of every column's kind changed only in the
five string tests' paths. `entity`'s `kind` argument is closed over `component`, `net` and `bus`. So
the engine can type `entity(?n, "net")` as a net and refuse `entity(?n, "pin")` rather than answer
nothing.

**Reopen if** a second engine arrives and needs a value or signature `ns` cannot express. `ns` is
then the contract to widen, in jaala, rather than something to wrap here.

---

## The fact tuple's slot pressure is a datasheet problem, not a tuple problem

`facts.Row` (was `query.FactRow`) is a fixed flat struct that gained two fields in the nine days after
it was created, and its own doc concedes that a relation wider than its slots is a change to the
struct. The obvious reading is that the tuple is too narrow. The arity histogram says otherwise.

| arity | relations | datasheet-tier |
|---|---|---|
| 1-2 | 37 | 1 |
| 3 | 7 | 2 |
| 4-6 | 5 | 5 of 5 |

**The graph tier fits the tuple and always will.** 37 of 49 relations are unary or binary, and a
graph IS node properties and edges. `rail(net)`, `component-on-net(ref,net)` and
`pin.net(ref,pin,net)` are not straining anything.

**The datasheet tier is a RECORD rather than a relation**, holding symbol, min/typ/max, limit kind,
unit, conditions (a repeated message), provenance (doc/page/table/method/confidence), pin binding,
regime. Every slot addition and every workaround traces to crushing that record flat.
`RangeValue.typ` is silently dropped because `Min` and `Num` are spent on the two bounds. It
survives only inside a rendered string, so a typical value is unbindable and uncomparable.
`PinRelationKind` is deliberately not published to conserve a slot. `param.unit` exists as a whole
relation because there is no unit column. `param.prov` puts a page number in `Num`, and `BaseUnit`
and the dimension guard exist to protect that slot. `Cite` is one string per row where
`Finding.DatasheetProv` is already a slice for the trust gate. The params panel declined the query
surface outright, because it needed the nested spec.

**The two tiers meet at exactly one hinge.** All eight `param.*` and `part.*` relations key on
`mpn`, a PART TYPE identity that appears nowhere in the circuit graph; the graph tier keys on `net`
or `ref_des`. `component.mpn(ref, mpn)` is the only bridge, and `NewSpecLibBase` already exists to
query the datasheet corpus with no design loaded. The code half-acknowledges that tier boundary.

So half of this is settled. Widening the tuple for everyone is the wrong fix. The right fix stops
making the datasheet tier pretend to be a flat relation.

**The next section decides how much of the record remains queryable.** This section's closing
argument was wrong on a fact. It cited `supply-exceeds-abs-max` as a rule that joins a datasheet
limit against a netlist rail *in the fact base*, and the rule does not. It is a Go rule
over `check.Model`. The correction is in that section, and it strengthens rather than weakens the
conclusion above.

---

## The datasheet tier is normalized into narrow relations, never flattened into a wider tuple

The previous section settled that widening `facts.Row` for everyone is the wrong fix. It left one
question open. How much of the datasheet record remains queryable in the fact base? Issue 541
offered three shapes. The middle one needed declared typed columns and a `patternMask` past arity 8.

**The answer is the part of the record a query can BIND, and nothing else.** An argument gets a
positional slot only if it is a join key (`mpn`, `pin`, `symbol`), a comparable scalar (`min`,
`max`, `typ`), or a closed vocabulary a query filters on (`kind`, `modality`, `function`).
You READ everything else once a query has found the row. That covers the condition list, condition
coverage, `applies_to`, the `pin_refs` set, the five parts of provenance, verification, attributes,
and the raw sentence. Those reach a consumer through the record, not through an argument, and
`facts.Row` grows no bindable field.

**The write-up depended on two premises, and neither survived checking. Both point the same way.**

First, **`supply-exceeds-abs-max` does not read the fact base.** It is a Go rule whose `Eval` takes
a `check.Model` and calls `check.SupplyAbsMaxLimits` over the nested `PartSpec`
(`stdlib/rules/builtin/rule_supply_abs_max.go`). Its `Reads` entries (`param.supply_abs_max`) are
`check.FactTier` gate vocabulary matched on the `param` prefix, not relation names. The same is true
of `rail-nominal-out-of-recommended`, `pin-exceeds-abs-max` and `regulator-output-exceeds-abs-max`.
A sweep for consumers of the five wide relations found them in four non-test places: a CLI help
string, one picker example (`core/query/examples.go`), and two comments. No datalog rule, no
profile, no review manifest. Shipped rules join only two datasheet-tier relations,
`component.esd_rated` (arity 1) and `component.device_class` (arity 2). Both are graph-shaped, and
both fit comfortably in the tuple.

So nothing in the engine breaks if the wide relations narrow. Their audience is the ad-hoc query
surface: `agni query`, `--speclib`, and the web picker. That turns the open question from an
engine-correctness one into a product one about exploration. Only as a product question is it
answerable at all.

Second, **`param.unit` is not a workaround for a missing unit column.** C24 states the opposite
outright. A unit column would be ADVISORY, since a rule could ignore it and compare raw numbers, and
C24 exists to prevent that failure. Decomposing into narrow relations sharing a
key is the codebase's own remedy, adopted on safety grounds rather than to conserve a slot.

**The workarounds split into two different bugs, and the second caused the first.**

Passing the bind test and missing for want of a slot:

- `RangeValue.typ`, a comparable scalar, silently dropped by `specParamRangeRows`.
- `PinRelationKind`, a closed vocabulary, deliberately unpublished.

Failing the bind test and made into an argument anyway. These consumed the slots:

- `param.prov`'s PAGE sits in `Num`. `fieldValue` hands it `BaseUnit: ""`, so
  `TestRelationBaseUnitsAreCanonical` skips it as dimensionless and a page number becomes
  dimension-polymorphic. It will unify with a voltage, because unification is identity rather than
  physics (C24's own known limitation). A page is a locator, not a quantity.
- `param.prov`'s SECTION sits in `Conditions`, the field every other `param.*` relation uses for
  test conditions. One field, two meanings, keyed on nothing a call site can see. Issue 541 names
  this the `Row.Object` trap, and it is already live.

Fixing the second pair makes the first affordable inside today's tuple. Only
`FieldNum` and `FieldMin` yield a numeric, dimension-carrying `Value` (`fieldValue`,
`core/query/source.go`), and both are spent on `param.range`'s two bounds:

- `param.typ(mpn, symbol, typ)` at arity 3, rather than a sixth column on `param.range`. Separating
  it is the better shape independently, because a typ is NOT a bound, and a rule comparing a rail
  against one as though it were guaranteed is a wrong answer. Putting it in the same tuple as min
  and max invites that; its own name makes the misuse visible at the call site.
- `param.prov`'s page moves from `Num` to `Qualifier`, free on that relation today. Arity is still
  5, the tuple is untouched, and the dimension hole closes.
- `PinRelationKind` waits for a second enum member. The enum has one today, so a column would say
  nothing.
- `Cite` becoming a slice is the one real `facts.Row` change, and it is METADATA rather than a
  bindable slot, so it never reaches `patternMask`, the EDB index, or the scaling benchmarks.

**Declared typed columns lose on cost.** They move the ceiling from seven bindable slots to eight.
`param.Parameter` has thirteen fields and four parts of the record are REPEATED (`conditions`,
`pin_refs`, `docs`, citations), and no positional arity holds a repeated field at any width. So that
option pays the whole cost, reworking `patternMask`, re-proving the index's superset-filter argument,
and re-running `BenchmarkEvalFlat` / `EvalReach` / `EvalClosure`, and still drops the conditions and
the pin bindings. It does not solve the problem it was proposed for.

**What this leaves open.** A query answer cannot
reach the record. `GetComponentParams` is web-only and no CLI command prints one part's spec. "The
record stays a record" is a way of saying "you cannot have it" until that path exists, so that path
is the most important follow-on. It closed in agni issue 547, and `agni params <mpn>` now prints the
record.

**Named relation arguments decouple from this.** Normalization lowers arity, and that was most of
what they were going to gain. So they become their own additive change, and that change carries
issue 115's sorts problem. The `catalogArgLabels` defect inferred an argument's entity KIND from a
catalog label string. It is real and independent of both. It was fixed separately when
`facts.RelationInfo` gained `ArgKinds`, so a relation now declares what each argument denotes.

**Reopen if** a rule genuinely needs to join a REPEATED part of the record inside the fact base: a
condition list, a `pin_refs` set, several citations. No arity fixes that shape, and it would
argue for the record entering the engine as a value rather than as tuples.

---

## A constraint's Verify is a test, or it says why it cannot be

**Question.** The September 2026 audit moved ten checks out of prose and into tests, taking the
number of constraints the gate enforces from nine to sixteen. Should the remaining thirteen follow,
and is a fully-automated `CONSTRAINTS.md` the target?

**Answer. No, and the count is the wrong thing to optimise.** A Verify falls into one of three
shapes, and only the first belongs in a test.

Some rules are STRUCTURAL, where the violation is a file, an import, a field, or a call site, and a
machine can see it. Those are now tests, and there is no reason to leave one as a command in prose,
because a command in prose rots. The audit found all four ways it rots. Two of the greps returned
hits on a clean tree, because the code beneath them had grown legitimate new call sites nobody went
back to re-approve. Two deferred themselves to work that had since merged. One could not fail at
all.

Some rules are REVIEW questions, which no test can check directly. C5 turns on whether an ingestion path
was approved, which is a fact about a conversation. C9 asks whether a semantic field has earned its
place across two formats, which is a judgement about a cross-format map. C21 forbids sourcing
component identity from a geometry model, and a rule that did would compile and pass. C23 asks
whether a message that owns state is shaped as a resource. Writing a test for these means writing
one that checks a proxy, and a proxy that passes reads as the rule holding.

And some are checkable in principle but the check needs a hand-maintained list, where the list IS
the judgement and the test only restates it. C10 is the one. Somebody decides per directory which
`examples/` directories are capabilities owing a narrated walkthrough, and which are the shared
harness or an extension template.

**What this leaves open.** C10 remains a review question until the capability set is stable enough
that a list is worth maintaining. `OUT_OF_SCOPE.md` records that. Nothing else here is deferred
work, since prose is the correct form for the other thirteen as of the audit, and converting one to
a proxy test would make `CONSTRAINTS.md` less trustworthy rather than more. The split has since
moved to nineteen gate tests and thirteen review questions.

**Reopen if** a review-shaped rule is violated in the tree and review does not catch it. That is
evidence the proxy is worth its cost, and it is the same evidence C6 and C20 supplied for their side
of the line.

---

## A path is not a query column, and stringifying one would settle that badly

**Question.** `agni trace` returns a route. Should the same route be a column in `agni query`, so a
connectivity question can be asked over a hundred rows rather than one pair at a time? It was raised
while building the trace command (agni issue 518), and that issue names the query form as one of its
pieces.

**Answer. Not as a column on `query.Value`, which is a scalar by declaration.** The cheap version is
to render the path into `Value.S` and move on. It looks free and is not, because nothing can join on
that string, sort it, or count its hops, so every consumer that wants any of those parses the
rendering back out, and the rendering then becomes a format nobody can change. Avoiding that means
giving `Value` a non-scalar shape. That is a contract change through `report.Table`, all five output
formats, the web wire and the fact-schema arg kinds, for one column.

**Instead, project the path as TUPLES rather than as a value**, with a `hop(?from, ?through,
?to, ?i)` relation emitting one row per crossing to keep every column scalar. The existing
aggregates (`count`, `min`, `max`) then answer the questions a path column was wanted for. "Which
nets reach a rail through more than one resistor" is a `count` over that relation, and datalog is
otherwise unable to do that counting (agni issue 374 names it as a motivating gap).

**Reopen if** a question turns up that genuinely needs the ORDERED path as one value in one cell,
which the tuple form cannot express without the caller re-sorting by `?i`. Rendering a saved view is
the likely candidate, and the answer there may be a report-side join rather than a column type.

**REOPENED AND REVERSED (agni issue 518, PR 647).** The candidate above turned up. `query --format
markdown|html|csv` renders a saved view, a rule's finding carries its evidence as one sentence, and
neither can express a route as tuples without re-sorting and re-joining what the walk already had in
order. `route(from, net, path)` ships, and `path` is a rendered string.

The objections above were right, and none of them went away. The reversal accepted these costs:

- **Nothing joins, sorts or counts on `path`.** Those questions still want the tuple form, which is
  still unbuilt. `route` answers "show me", never "how many".
- **The rendering IS a format now.** That was the sharpest objection and it came true within the
  week, when the IO-map rules grew a second implementation of the same string (PR 653), agreeing
  with the first only because one person wrote both. `model.RenderRoute` is now the single owner and
  `TestRenderRouteIsTheOnlyFormat` holds the two callers to one answer. Treat the format as a
  contract, because it is one.
- **One route per pair**, the BFS tree path, so `route` cannot answer about parallel paths at all.
- **It crosses the API boundary as an opaque string, in fields that already existed.** No proto
  changed. That made the reversal cheap, and it also hides the cost. The rendering travels in
  `QueryRow.cells` and in a `Witness`, so it is a wire contract with no schema, nothing validating
  it and nothing versioning it. So `model.RenderRoute` has to be the only producer.
- **A client cannot make the crossed parts clickable.** The column-kind declaration types `from` and
  `net` as net entities and `path` as a plain string, so a viewer can link both endpoints of a route
  and not the resistor between them. The same route arrives fully structured over `TraceDesign`
  (`repeated TraceCross`), so the engine answers the identical question two ways with different
  fidelity depending on which surface asked.

The tuple form would close that last one as a side effect, since `?through` would carry a component
kind per row. That is worth knowing when 374 is picked up, because 374 is not only about counting.

The tuple form is not superseded. A `hop(?from, ?through, ?to, ?i)` relation remains the right answer
for counting and joining, and issue 374 still names it; this decided the rendering question only.

---

## A KiCad part's library prefix is stripped by the WRITER, not by the reader

A KiCad part is named `gateway:CONN4` and sits in a library already called `gateway`, so the
qualification is spelled twice. EDIF's own library scoping carries it. A reader that treats the
qualified form as one name refuses the colon. GNU Electric takes a cell rename's DISPLAY string as
the cell's name, where ours takes the identifier. So a clean identifier beside a qualified display
was not enough, and every KiCad design failed to import. The obvious fix is to stop
duplicating the prefix in `PartType.name`, at the reader, where it would be cleaner and the writer
would need no special case.

The answer is no, and it is a measurement rather than a preference. The reader needs the prefix,
because `symLibCache.symbol()` looks up an external `.kicad_sym` by the full `lib_id`, so the
library half is the key that finds the file. Stripping it upstream breaks symbol resolution. With
the change made, `unresolved_symbol_test` starts reporting parts that resolved fine before, and the
change reaches 7 packages, 13 named tests, one committed capture, four docsite pages and the
`classify.PartIndex` join.

So `localName` lives in `readers/edif/writer.go` and stops there. There is a cost. Take a KiCad
design out through EDIF and read it back, and it names the part `CONN4` in library `gateway` rather
than `gateway:CONN4` in library `gateway`. That is the same fact with the redundancy gone, and
nothing asserts otherwise.

Reopen if the reader gains a separate field for the library-qualified `lib_id`, which would let
`PartType.name` be local without the symbol cache losing its key. That shape makes the upstream fix
cheap; until then it is a rename that costs a resolver.

---

## The coverage rollup renders as markdown alone, and refusing beats giving it more formats

**Question.** `review --coverage` emits the per-area rollup and `--format` picks markdown, json or
html. Should `--coverage --format html` produce a coverage PAGE? It was raised because it silently
produced markdown into a file named `.html`, which a browser then showed as text (fixed in agni 652
by refusing the combination).

**Answer. No, and the refusal is the fix rather than a placeholder for the feature.** There are two
reasons, and the second settles it.

A coverage JSON would owe a wire message under C31 rather than a shape invented for one consumer, so
"just add the format" is a proto change and a service question, not a renderer.

And a coverage HTML would duplicate an artifact that already exists. The per-item `--format html`
page carries the same rollup in its header band, above the items it summarises: covered, answered,
and the outcome split. Someone who wants a coverage page already has one, with the per-item detail
underneath it. That is strictly more than the rollup alone would give them.

**Instead, point the caller at `--format html` without `--coverage`.** The refusal message
does exactly that. An error naming the thing you actually wanted costs nothing, and a bare
"unsupported combination" would send someone to file this ticket.

**Reopen if** a consumer needs the rollup as data rather than as a page, which is the json half and
the only one with a real gap behind it. That wants a wire message first, and at that point the
markdown renderer becomes one projection of it rather than the source of truth.

---

## A component class is a built-in, and letting a project declare one is a different question

**Question.** A thermistor had no device class, so it was invisible to every class-scoped rule and
query (agni 627). Should the fix be a new built-in class, or should a project be able to declare the
class it needs without waiting for a release?

**Answer. Built-in for this one, and the configurable form is a separate ticket rather than a better
version of the same fix.** `RT` sitting beside `RN` in the prefix table is a gap in the STOCK
vocabulary, because a stock read of a stock board should classify a thermistor, whatever any project
does or does not configure. Fixing it by asking every project to write a lexicon block would be
shipping a hole and a workaround together.

**The investigation turned up a second question.** A project cannot declare
a class of its own. `resolveHint` walks a fixed `hintPriority`, `classFamily` is a fixed map, and
ref-des prefixes were not configurable at all. That is agni 677, and it is a different question from
627, because one is a missing entry and the other is whether the vocabulary is open.

**Correction, found working 677.** This entry first said a `lexicon.class` block naming an unknown
class "parses, loads, and does nothing". It never did. `naming.BuildLexicon` refused the name at
load before 677 was filed, on the `--conventions` path and the project path alike. The real defect
ran the other way. A config could use only the names on a list, and that list was a hand-kept copy
of the class constants. It lacked `thermistor`, `zener` and `ideal_diode_controller`. So a project
could not add a pattern to the very class 627 had just shipped, and was told the class did not
exist. That list is now derived from `model.ComponentClasses`, which a test holds to the const
block. The same change made ref-des prefixes configurable for the classes the engine ships, which
extends a vocabulary without opening it, and left declaring a NEW class to the registry decision
below.

**Reopen if** the built-in list starts growing to accommodate one project's parts. A house `esd_array`
or a vendor's part-number family belongs in that project's config, and the moment two of them are
argued about in this repo, 677 is the answer rather than a third entry in the table.

---

## A regulator internal projects no voltage at all, and the two voltage relations stop being exhaustive

**Question.** `net.nominal_voltage` reported a buck's feedback tap at the regulated voltage, so
`/DCDC/12V_FB` answered 12 (agni 679). The relation is gated on the rail role, and the obvious fix is
to make that gate reject a feedback node. Where does the row go then?

**Answer. Nowhere.** `net.nominal_voltage` and `net.signal_level` were deliberately exhaustive and
disjoint over the nets whose names parse a voltage token, with rail-role nets on one side and
everything else on the other. That was agni 194's fix and it was right for what it addressed, a
house convention encoding a signalling level into a signal net's name.

A regulator internal fits neither side. `12V_FB` is not a 12V rail, and it is not a 12V signalling
level either, because the number in its name is a DIFFERENT net's voltage, and the tap sits at the
regulator's internal reference, typically 0.6V to 0.8V. So flipping the rail gate alone moves eight
wrong rows from one relation to the other and restates the identical wrong number under a relation
that claims less. A relation that cannot say what a net carries should say nothing.

The cost is real. Consumers could rely on exhaustiveness, and it is gone. In exchange,
neither relation states a number we know to be false.

**A precedence change came with it.** `classify.rolesFor` used to say outright that when a net
carries two roles, precedence between them is the consumer's call. That is now false for one pair,
`feedback` and `switching`, which both mean "a rail-named net that is not a rail", and
`Model.IsRailNet` settles it once. The old arrangement produced exactly this bug. Seven
rail-quantified consumers read this model, and exactly one, the test-point rule, had remembered to
exclude feedback for itself. A consumer that genuinely wants every rail-NAMED net still has
`IsPowerRailName`.

**Reopen if** a consumer turns up that needs the name-derived number for a regulator internal. It
would need its own relation carrying what that number actually means (the voltage of the net this one
regulates), which is a different fact from either of these two and should be named as one.

---

## The engine's derived vocabularies are CLOSED, and a registry is how they would open

**Question.** Net roles were a string in the IR, chosen so a project could name a role the engine
does not ship. Should they remain open, become a closed enum, or become something else? Component
classes face the same question (agni 677), and the two had drifted into answering it differently.

**Answer. Closed, as a proto enum, with a registry named as the end state if that ever changes.**

The openness was theoretical. A project could never name a role, because the `conventions.yaml`
lexicon has one field per role and protojson refuses an unknown key, so the only thing that ever
extended the vocabulary was the engine itself. Meanwhile the tokens lived only as Go constants, so
no other language could see them, and two roles that the engine acts on went a release unprojected
because adding one was expensive.

**Closing gained some things and not others.** It gained one definition generated for Go and
TypeScript, a derived token (`RoleToken` strips the enum prefix, so the strings cannot drift from
the vocabulary), a derived value list, and `ParseRole` refusing a token the vocabulary does not
have. It did NOT gain exhaustive switches, because Go does not check enum switch exhaustiveness and
this repo runs no linter. So `nameMatcherFor`'s default still silently returns a never-matches
function, and `TestEveryRoleHasANameMatcher` actually holds it.

**If it is ever opened, it opens as a REGISTRY** of declared role types keyed by name, with the
enum's members as pre-registered entries. The enum then becomes a generated convenience rather than
a competing model, so no consumer learns two representations. `facts.Registry` and `check.Catalog`
already use that shape. `Registry.Installed` makes it better than the string, because it separates
"no such role" from "no roles at all". A class block naming a class that does not exist is already
refused at load; a registry would let it be declared instead.

**Avoid opening it later WITHOUT that framing.** That would end up with an enum for known roles and
a string for custom ones, with every consumer handling both.

**Reopen if** a project asks for a role the engine does not ship. That is the trigger, and nothing
before it.

---

## A device class is still a STRING where a net role became an enum

**Question.** `ir.Component.device_classes` gained a per-tag source (agni 710), which meant writing a
new message for the tag. The entry above had just closed the role vocabulary into a proto enum for
what look like the same reasons: one definition for two languages, no drift between tokens and
constants, a parse that refuses an unknown value. Should the class go the same way?

**Answer. No. The class remains a string inside `ComponentClassTag`, and the two decisions differ
because the vocabularies are heading in opposite directions.**

The role vocabulary closed because nothing could ever extend it. The lexicon has one field per role,
so only the engine could add one. And the openness cost two languages' worth of duplication for a
capability nobody had. The class vocabulary is the mirror image. `lexicon.class` already lets
a project EXTEND a shipped class with its own patterns and prefixes, agni 677 is a project asking to
declare a class the engine does not ship, and the answer recorded for that is a registry. An enum
would be in the way of the thing already on the roadmap, and would have to be unwound to get there.

**This gives up a generated list.** The class tokens are still Go constants plus
`model.ComponentClasses`, so the viewer cannot enumerate them from a generated list, and
`TestComponentClassesListsEveryConstant` holds the hand-kept list to the const block. That
is the cost the role entry above measured and refused. It is the right trade here only because the
registry is the destination. When the registry ships, the class names become registry keys, and the
string is already the right representation.

**A datasheet may also state a class the engine does not know** ("regulator" is in the tutorial
project's own corpus today). It is kept as written rather than dropped, since an unrecognised class is
still a fact about the part, and it sorts behind the keyword-derived class so it can never take the
headline. An enum would have had to drop it or carry an `UNKNOWN` plus a side string, which is the
two-representations shape the entry above warns about.

**Reopen if** the registry ships and the class names become keys in it. The string is then already
what it should be, and because of this entry nothing had to be unwound.

---

## Two relations, when one side is derived and the other is declared

**Question.** A net's roles and a net's attributes are both "things true of a net". Should they be one
key/value relation (`net.attr(net, key, value)` carrying roles as `key="role"`) or two?

**Answer. Two, and components had already answered it.** `component.class` projects what the engine
DERIVED from a part's text; `component.attr` projects what the source file DECLARED. Folding a net's
roles into its attributes would have made nets the only entity where the two are indistinguishable.

Two structural reasons beyond the symmetry. `ir.Net.attributes` is `map<string, string>`, one value
per key, while roles are a set, so a role as an attribute key needs a packed list. And
`ir.NetRole.source` records whether a role was DECLARED by the format, read from a naming CONVENTION,
or established by a DATASHEET pin function; an attribute is a bare string with nowhere to put that.
Nothing in production reads provenance today, but a third column on `net.role` is a natural home for it
and a fourth column on a general key/value relation is not.

**The two are a pipeline rather than rivals.** `AttrDeclaredRole` is
`attributes["declared_role"]`. A reader writes it, and `rolesFor` reads it out and unions it into
`roles` with source DECLARED. Attributes are the input channel; roles are the normalized output.

**Reopen if** an entity turns up whose facts are genuinely all one kind. The test is whether "the
design said so" and "we inferred it" are distinguishable and worth distinguishing.

## A project's datasheet corpus is layered over a shared one per MPN, and every citation says which

**Question.** A design's project has its own `params/`, and the server has a shared corpus (`--params`
or `--params-url`). Which one answers for a part?

**It was wholesale. The project's corpus replaced the shared one outright.** The recorded reason was
that a merged corpus would let one team's transcribed limits decide another team's pass/fail, and a
parameter from the wrong corpus still produces a confident number.

**Answer, since agni 749: per MPN. The project answers for every part it seeds and the shared corpus
for the rest, and every datasheet citation names its corpus (`project` or `shared`).** Three things
changed under the old reason.

- The shared corpus stopped being someone else's loose directory. It is a published store. A spec
  enters it only through publish, which validates it, and every value carries its provenance,
  confidence and verification state.
- Wholesale replacement had a silent failure of its own. A project that seeds two parts lost the
  datasheet tier for every other part, with nothing in the output to say so. LoadSet's
  all-or-nothing rule exists to prevent that shrink-without-a-signal shape.
- The old reason named a real risk, so it is answered by visibility rather than by exclusion. A
  citation's `corpus` field says whose transcription a verdict is based on, the terminal marks a
  value from outside the project as "(shared corpus)", and the params panel shows each spec's
  corpus.

If a project wants a part judged only by its own numbers, it seeds that part, since the project wins
for every MPN it seeds. A request-level corpus (`AnalysisConfig.param_uris`) still replaces the
project's, because a caller naming a corpus for one run is choosing it outright.

**Reopen if** a deployment needs a project to opt out of the shared corpus entirely. That is a project
setting to add, rather than a reason to restore wholesale replacement for everyone.

## A design's intent is a section of its descriptor, keyed by what it describes

**It was a separate `intent.yaml` beside the design, in nine top-level forms.** Five of them were
facts about one net or one block, held in lists keyed by different field names (`rails` on a voltage
domain, `rail` on a protection and a budget, `net` on a property). An author declaring one rail's
voltage, peak draw and clamp had to write its name in three lists.

**Answer, since agni 824: `design.yaml` carries the declaration under `intent:`, in six forms.**
`modules` absorbs `subsystems`, because a subsystem was a module that also named nets. `nets` is a
map keyed by net name, carrying every per-net fact. `sequences`, `strap_groups` and `io_map` are
still lists, since each entry relates several nets and belongs to none of them, and `margin_factor`
is one number for the whole declaration.

- The rules did not change, and neither did their names, so a review manifest's bindings survive.
  Only one declaration changes rule. A subsystem written with a source and no nets is a module, and
  it now compiles to `module-missing`.
- It is a clean break. An `intent.yaml` beside a design fails the load, and so does any earlier key,
  each naming its replacement, because a reader that skipped them would drop every intent rule and
  report the board as declaring nothing.
- A per-component fact (connector exposure, #815) arrives as a third keyed map rather than a tenth
  form.
- The schema is a proto message, `config.DesignIntent`, and the YAML only spells it (C26). A
  hand-written YAML struct would have been a second schema, and intent is about to travel on the
  wire with a request and feed the model. At that point two schemas start drifting.

**Reopen if** one design's intent needs to be shared across several designs. That is `extends` on a
descriptor, rather than a reason to split the file again.

## A project's conventions and checklists are sections of project.yaml, and travel as values

**They were files beside the descriptor.** `conventions.yaml` held the naming vocabulary,
`review.yaml` the checklist, and `checklist:` could name another file. On the wire, `AnalysisConfig`
carried the convention as a value with its file's URI beside it, the checklist as a URI for a second
rpc to resolve, and a design's intent as a URI for the config resolver to read.

**Answer, since agni 828: `project.yaml` carries `conventions:` and a named `checklists:` map, and
`AnalysisConfig` carries both, and a design's intent, as values.** The first checklist written is the
project's default. `--checklist` takes a name, or a file for a manifest that is not the project's.

- A team's config is one file to read, review and diff. The directory tiers are still directories,
  because a profile set, a parameter corpus and a library are many files each.
- Every tier small enough to be a value now is one. That applies C22's rule to the two that were
  still refs. A viewer holding a project's config runs any of its checklists with no read,
  and a design's intent compiles in the service with no I/O, so a host with no filesystem runs the
  intent tier too.
- Checklists are a map in the file and an ordered list on the wire, because a proto map loses the
  order that makes the first one the default.
- Sharing is `extends`, not a path. A checklist of the same name in the nearer project replaces the
  inherited one in place, and a new name follows the inherited ones.
- It is a clean break. The old files and keys are load errors that say where the content goes.

**Reopen if** a checklist has to be edited by people who may not edit the rest of a project's config.
One file then carries two audiences' permissions, which a separate file would not.

## An answer has one projection to rows, and a table is an encoding of it

**Question.** "A query view is a rendering type, not a wire type" kept `core/report.Table` off the
wire because `RunQueryResponse` already was the answer, and said a second renderer would reopen it.
The Python client's workbook helpers (agni issue 822) were that second renderer, and they reopened
it the way the entry predicted. `verdict_sheets` and `check --verdicts --format csv` laid one run
out in two sets of columns, and a diff came out as one table in the csv and a tab per kind in the
workbook.

**Answer, since agni 862: a table has two halves and agni owns the first.** Projecting an answer
into rows decides which fields a reader needs, how a subject is spelled, how a tuple fits a cell and
how rows order, and that is domain judgement made once, in `service/tabulate.go`. Encoding rows as
csv, xlsx, markdown or html is format work, done wherever the bytes are written. So the rows travel,
as a `Table` message (columns with a type and an entity kind, rows of raw cells). A
`TableService.Tabulate` projects one of five answers the caller already holds: a check run, a query, a
query set, a diff or a review. The CLI's csv writers encode it, and so does a client's workbook. C35
holds the two together, and `diff --format csv` now asks the DiffDesigns rpc as `--format json`
does, so both read one composition of the diff.

- **Where the projections disagreed, the csv won**, because its headers are published and scripts
  bind to them. The workbook took the csv's verdict columns and `kind:ref` spelling, and its eight
  per-kind diff tabs became the csv's one diff table, since that shape was itself a recorded choice.
  A review had no csv, so its table is new, and `review --format csv` encodes it for one design.
- **Order is a request, not a projection.** `order_by` names columns with a `-` for descending, and
  a column's TYPE decides how it compares (`name` puts R2 before R10, `number` reads numbers). A
  request can override the type for a column the projection could not type. Empty `order_by` keeps
  run order, so `TestCheckCSVMatchesJSON` still holds.
- **Cells are raw on the wire.** Escaping is format-specific, so the csv encoder guards against
  spreadsheet formulas and the xlsx encoder keeps a formula-shaped cell as text.
- `core/report.Table` is still the rendering type for a query's markdown and html DOCUMENTS, which
  carry a title and the question around the rows. Its csv no longer goes through it.

**Reopen if** an encoder needs something the projection cannot carry as a cell, such as a link
target or a style that depends on the cell's meaning. That belongs on `TableColumn` or as a second
table, not in a client's re-derivation.

## A root schematic beside its own project is a complete read

**Question.** WS1-017 made the `.kicad_pro` read the only witness that a KiCad read covered the
whole design, because a bare `.kicad_sch` may be one sheet of someone else's design. So when a
design's entry was its ROOT schematic, the read still marked every power rail and global label
`external`, even when the walk opened every sheet. On the Jetson baseboard that left
`decoupling-present`, `bulk-cap`, `power-input-not-driven` and `input-protection` declining 39 real
rails as "continues onto a sheet this read did not open" (agni issue 1013).

**Answer. Suppose a schematic has its same-stem `.kicad_pro` beside it. A complete walk from that
schematic resolves external to global, as the project read does.** KiCad names a project after its
root sheet, and a sub-sheet has a stem of its own, so the project file beside a schematic says it is
the root. agni 933 already reads that file for net classes and board rules on the same grounds. A
schematic with no project beside it keeps its markings, and so does any walk that failed to open a
sub-sheet.

**Reopen if** a tool writes a same-stem project beside a schematic that is not its root, or a
hierarchy can reach a design's nets through something other than its `Sheetfile` references.

## A KiCad schematic's nets are named exactly as KiCad names them

**Question.** The reader named a root-sheet local label bare (`SIG`), an unlabelled net `N$<n>`, and
kept the first of two equal labels, on the grounds that the board stored root names bare and that
our own names were good enough. On the Jetson baseboard, 689 of 1355 nets then carried names absent
from both KiCad's netlist and its board, so a KiCad DRC report attached 605 of 957 findings and a
diff of the schematic against its own board reported 1399 changed nets (agni issue 1019).

**Answer. Match KiCad, measured against `kicad-cli` and the board.** Both spell a root local `/SIG`,
so the bare-root premise was wrong for current KiCad. The reader follows KiCad 10.0's driver priority,
alphabetical ties, pin-derived `Net-(...)` and `unconnected-(...)` names and `{slash}` escaping, and a
fixture oracle generated by `kicad-cli` holds it there. Two consequences came with it. A stub name no
longer says whether a pin was left open on purpose, because KiCad gives an unflagged lone pin the same
`unconnected-` name, so intent comes from the no-connect flag (`netgraph.AttrNoConnect`). And a
KiCad auto-name carries a pin's own name, so rules that read meaning from a net name skip tool-made
names (`check.ToolNetNamePattern`).

**Reopen if** a KiCad version changes its naming, which the fixture oracle will show as soon as it is
regenerated with that version.

## A strap band that could not be compared is inconclusive

**Question.** WS3-119 left a declared band silent when the resistor's value did not read, reasoning
that firing would report a defect on no evidence. That silence reached a reader as a pass with "the
design does not contradict it", the same result as a resistor read and found in band.

**Answer. Inconclusive, naming the resistor** (agni issue 1281). The evidence argument rules out a
fail and rules out a pass equally, since a pass is also a claim. It covers a missing value, a value
that does not read as a resistance, and several resistors biasing the net. A wrong-way strap still
fails first. A net with no strap resistor remains silent, because leaving the resistor off is the
datasheet's default-state case and an inconclusive there would flag most correct boards, whether or
not a band was declared.

**Reopen if** a board shows a declared band over an absent strap is usually a mistake rather than
the default state.

## A profile's bus is keyed on its anchor's stem, and a review item binds the whole interface

**Question.** Agni issue 1210 asked for an instance key "derived from the match", with a regex
capture group (`^(ETH_P\d+)_`) as the natural form, and for a decision on whether a review item can
bind to one instance.

**Answer. The anchor's stem, and the whole interface** (agni issues 1246, 1294). `instance:
anchor_stem` takes the anchor net's name less its suffix, so `ETH_P1_TX_P` anchors bus `ETH_P1` and
the capture group is never written. It covers every multi-bus design seen so far, including the
issue's own example, and a capture group would have meant a second pattern syntax in every profile
for no case the stem misses. A review item bound to a profile keeps reading every bus in use, since
`Nets`, `Components` and the presence gate answer for the interface on the board. A checklist asks
"is the SD slot wired" of a board rather than of one slot. If a design has two slots and a checklist
wants them judged apart, it can bind each by host, which already scopes per component.

**Reopen if** a board names one bus with two stems (`EMMC_CMD` beside `SD1_CLK`), which reads as two
incomplete buses, or a checklist needs one bus of several and has no host to bind it by.

## Copper the source stores as copper is kept, and a fill the tool recomputes is not

**Question.** C6 bounds the board geometry to an authored subset and leaves zone fills out. Should a
board's filled copper (planes, pours, their voids and thermal spokes) stay out too?

**Answer. It depends on who wrote the fill, so the line is drawn by source, not by shape (agni
1357).** KiCad recomputes a zone's fill from the outline and the zone's rules every time it fills,
and stores the result as `filled_polygon`. That is derived data, it is most of a large board's file
(Jetson's 273 MB board is mostly fill), and KiCad would write a different fill after the next edit.
So a KiCad zone keeps its authored outline alone. Allegro, Altium, IPC-2581 and ODB++ store the fill
as the copper itself: an Allegro ETCH shape with its voids, an Altium region (`Regions6`) with its
holes (agni 1410), an IPC-2581 contour with its cutouts, an ODB++ surface with its holes. A film plots that copper as stored, and a DRC measures it, so it is the
board rather than a cache of it. Those are kept as `NetCopper.shapes`.

**Why a shape is not a zone.** A zone states intent: a region the designer drew to be filled with a
net, whose outline overlaps other nets' tracks on purpose. A copper shape is the metal. Keeping both
in one list would make every consumer ask which one it holds, and a clearance rule that forgot to
ask would read every KiCad zone outline as copper across the tracks it clears. So `Zone` holds
intent and `CopperShape` sits beside tracks and vias under the net it belongs to.

**What the evidence was.** The BeagleBone AI's 369 ETCH shapes and 8,233 voids match the extract
Allegro wrote from the board. Drawn into the copper raster, they take every film's coverage to
1.000, where the inner layers agreed only 0.10 to 0.53 without them. parasdr's 1,275 shapes and 855
holes read the same from its `.brd` and its IPC-2581 export.

**What this leaves open.** A negative plane, where the file holds the voids and the copper is the
rest, has no sample yet, so `CopperShape` has no polarity field. KiCad fills stay out unless a
consumer needs the fill without KiCad to compute it.

## A page opens in WebGL on a hardware GPU, and in SVG otherwise

**Question.** The WebGL canvas pans Jetson's board about three times as smoothly as SVG, and its
clicks, areas and highlights now agree with SVG's. Should a page open in WebGL?

**Answer. Not yet (agni 1336).** A page still opens in SVG, and the WebGL button sits beside SVG in
every mode, where it used to appear only on a page opened with `?mode=webgl` (agni 1132). The
button is now one WebGL checkbox, off for SVG, in the canvas bar and each sheet view (agni 1469). WebGL
becomes the default once it draws everything SVG draws. Four tickets mark that: #1334 (board layer
rows, filled zones and a title-block size), #1368 (sheet views), #1443 (an EDIF companion
schematic's highlights) and #1435 (a KiCad bus has no id to click, in either renderer).

**What the evidence was.** The WebGL walk on all of Jetson, headed on an M5 Pro, measured the board's
pan at p95 14 ms in WebGL against 35 to 48 ms in SVG, lit or not, and its first draw at 420 ms
against 392 ms. The Expansion connector sheet drew in 114 ms against 276 ms and panned at the same
8 ms. Without a GPU the order flips. Headless Chrome draws WebGL in SwiftShader, where the same
board's first draw took 4.9 s and the sheet's 30 s, while SVG took 0.4 s and 0.3 s. A reader whose
browser falls back to software rendering would see that as a broken viewer, so the default stays
with the renderer that is fast everywhere.

**What this leaves open.** A per-sheet default (WebGL for a board, SVG for a schematic) would give
most readers the faster board now. It waits on the same tickets, since the board is where #1334's
gaps show.

**Update (agni 1329).** All four tickets closed, and a page now opens in WebGL on a hardware GPU.
`defaultRenderMode` (`web/src/rendercaps.ts`) reads the WebGL2 renderer name. A software renderer
such as SwiftShader, llvmpipe or Microsoft Basic Render opens the page in SVG, as does a browser with
no WebGL2. So the reader the answer above protected still gets SVG. An address's `?mode=` overrides
the default either way. The WebGL walk at `9783fb9d` measured Jetson's board pan at p95 7.5 ms in
WebGL against 20.9 ms in SVG. Headless Chrome reports SwiftShader, so the gate's specs still open in
SVG, and each spec that reads the SVG view names `mode=svg` so a headed run tests the same thing.
