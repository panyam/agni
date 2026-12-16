---
title: "Checks contract"
description: "The check-result document: what a run produced, in a form that outlives the run."
---

A check run produces evidence about a design. The checks contract gives that evidence a schema, so
a run can be archived, mailed, diffed against last week's run, and read without the design or this
build of the engine. It is the engine's fourth contract, with the same shape as the other three.

| Contract | The claim |
|---|---|
| `agni.v1.ir` | One design IR, N format readers |
| `agni.v1.geom` | One geometry sidecar, N producers and N renderers |
| `agni.v1.param` | One parameter shape, N datasheet extractors |
| `agni.v1.checks` | One check-result document, N checkers and N consumers |

## Where the messages live, and why they moved

`Finding`, `Subject`, `DatasheetCitation`, `CheckReport` and the per-item review outcomes live in
`agni.v1.checks`. That package declares no service and imports no transport. They moved out of the
web API package, because a document on disk cannot depend on request messages. The web API
references them. `service.FindingProto` is still the one place a `check.Finding` becomes its wire
form.

## The document

`CheckResults` is self-contained. Each top-level field answers a question a reader has once the run
is gone.

{{ includeFile "figures/checks-contract-round-trip.svg" }}

| Field | Answers |
|---|---|
| `meta` | which tool and build produced it, and when |
| `design` | which source; its content hash is the revision identity |
| `run` | which overlay tiers were attached, so "no datasheet violations" differs from "no corpus" |
| `catalog` | which rules ran, so a clean design differs from a run that checked nothing |
| `skipped` | which selected rules were gated, with each rule's reason |
| `findings` | the violations |
| `areas` | for a review run, the per-item outcomes |

The content hash makes a diff between two revisions meaningful. It also stops a stale document from
being read against a changed design.

Self-containment is an acceptance test. The test writes a run, deletes the design, and re-renders
from the document alone. The output matches byte for byte.

```
agni check design.kicad_sch --format markdown --results-out run.results.json
rm design.kicad_sch
agni results run.results.json --format markdown   # identical
```

Parity holds by construction. `agni results`, `agni check` and `agni review` render through the
same writers, and a live run and a reloaded document call one function for the severity pivot. Two
writers held equal by a test drift the first time someone edits one.

## A flat findings list says which rules could not run

Picture a board rule on a {{ explainable "netlist" }}, or a datasheet rule with no corpus.
`check.Available` gates either one before it evaluates, so it emits no findings. A findings list
cannot tell "checked and clean" from "never ran". `CheckDesignResponse.skipped` lists each gated
rule with the reason the rule gave. A flat sweep has no checklist item to score, so `skipped` is not
the outcome vocabulary below.

`ListRules` and a run must agree on which rules are available.

- The run asks `check.Available` with its model. `ListRules` asks the same gate of that model built
  without its board, because it answers on every open (agni issues 940, 943, 950).
- The board tier's format decides whether the run attaches a board, as it decides the Board sheet.
- `TestListRulesAvailableIsWhatARunRuns` holds the agreement on the server and the browser engine.

`skipped` still matters when the listing is right. An explicit rule list can name a rule the listing
called unavailable, and a scoped run sets design-wide rules aside.

The results document carries `skipped` beside `catalog`. An imported vendor report sets
`meta.coverage_axis` false. Its `skipped` holds only the checks the vendor's own settings ignored.

## The outcome vocabulary names every way a question went unanswered

An incumbent DRC or ERC report carries two verdicts, `pass` and `fail`. The review layer adds one
for each way a question went unanswered. Each exists because a check that did not evaluate had been
scoring as a pass.

| Outcome | The item |
|---|---|
| `not-applicable` | its rules need a fact tier this design lacks |
| `not-automated` | no mechanism exists for it |
| `needs-data` | the mechanism ran, and the data it joins against is absent |
| `needs-config` | binds a naming-convention rule, and the run loaded no convention |
| `needs-design-intent` | binds an `intent/` rule, and the run loaded no intent declaration |
| `computed-n/a` | the design settles it, as a board with no crystal settles the crystal rule |
| `provisional` | its rule fired, and every finding ran on unratified datasheet data |
| `inconclusive` | every bound rule looked, and none could judge a subject |
| `covered-externally` | another tool's imported report answers it clean |

A binding is a convention rule when its namespace owns no catalog rule and is not `intent/` or
`profile/` (agni issue 159). `outcome` is a string, as `severity` is, so a new outcome is a
review-layer change and not a schema migration.

### Covered and answered are two numbers

`Tally` derives two counts over the outcomes. Treating them as one draws a wrong conclusion from a
real report.

{{ includeFile "figures/covered-vs-answered.svg" }}

- `Covered()` is `Total - NotAutomated`. It moves when a rule leaves the catalog.
- `Answered()` is `Pass + Fail + Provisional + ComputedNA`. It also moves when `check.Available`
  gates a selected rule on a tier the model lacks. That item reads `not-applicable`, and `Covered()`
  still counts it.

On `examples/tutorial-project/`, removing `params/` moves `Covered()` by zero, and one item stops
being answered.

```
with params/     13 of 15 covered, 13 answered (3 pass,  9 fail, 0 n/a; 2 not-automated)
without          13 of 15 covered, 12 answered (2 pass, 10 fail, 1 n/a; 2 not-automated)
```

In `computed-n/a` the design settles the question, so it counts as answered. In `not-applicable`
nobody asked the question. `agni review` gates on the second number (`--min-answered`), because a
gate on `Covered()` cannot see this case.

An item's `pass` needs a judged subject as well as a missing finding (agni issue 1967). `runItem`
reads the verdicts beside the findings.

- Every verdict from the bound rules is `NOT_CONSIDERED` or `NO_LIMIT`. The item reads
  `Inconclusive`.
- The bound rules state a considered set and emit no verdict. The design has nothing for them to
  look at, and the item reads `ComputedNA` (agni issue 1974).
- A bound rule is wrapped in `FailuresOnly` and says nothing about what it judged. The item keeps
  reading `pass`.

### Provenance is read off the resolved overlay

`run` records what the run had, so it comes from the value the run used.

{{ includeFile "figures/checks-contract-provenance.svg" }}

That value is `service.Overlay`, with the project's and the request's config composed onto the
deployment's. `agni check boards/gateway` scores a design against its project's `conventions:`,
`profiles/` and `params/` with no flags. A `run` built from the flags would
record `false` for tiers the run had, and a clean report would read better founded than it is.

- `Overlay.Provenance` alone computes the value, and `RunConfigProto` alone writes the message. The
  CLI's check path and the service's review path cannot describe one run differently.
- `Overlay.Provenance` unions the deployment's tiers with the overlay's. The naming convention does
  not union, since a request's convention has already replaced the deployment's.
- `run.datasheets_left_out` names each datasheet service the config named and the host could not
  open (agni issue 2536). A server serves no `file://` folder a project names. The browser engine
  leaves out any folder its page's host has no snapshot of (agni issue 2542). It leaves out a service
  URL its host does not relay, as on a static site, and a URL a design names outside a project (agni
  issue 2684).

<details>
<summary>Why the flags travel on the config rather than being derived from the sources</summary>

Which tier a rule source came from is not recoverable after composition, since a compiled interface
profile and a compiled intent declaration are both just rules in a catalog. So the flags travel as
`Overlay.Profiles` and `Overlay.Intent` rather than being derived from `Overlay.Sources`.

</details>

## The considered set records what a rule looked at, not only what failed

A `Finding` is a violation, so a pass emits nothing. Findings answer "what is wrong with this
board". A reviewer signing off asks "prove this pin is fine", and `CheckDesignResponse.verdicts`
answers it. A `Verdict` records what one rule concluded about one subject, including a subject it
could not judge. The verdict list is the considered set.

{{ includeFile "figures/findings-versus-verdicts.svg" }}

**Two things share the word "verdict".** A review outcome asks whether a question got an answer, and
preconditions around a rule mostly decide it. A `check.Verdict` says what a rule concluded about one
thing. The two vocabularies never share spellings, and a consumer must not map one onto the other.

| Check-layer outcome | Means |
|---|---|
| `PASS` / `FAIL` | the comparison was made, and which side the design is on |
| `NO_LIMIT` | the comparison was reached and nothing stated a bound, so nothing was checked |
| `NOT_CONSIDERED` | the rule never reached a comparison; `reason` names the step that stopped it |
| `INCONCLUSIVE` | the rule reached its decision and could not decide |

`NO_LIMIT` is not datasheet-only. A net whose classes declare no width gives `netclass-track-width`
nothing to compare against. `INCONCLUSIVE` carries the contract of `Finding.inconclusive`. **A
consumer must not count it as a failure.**

### A datalog rule declares its domain rather than deriving it

A rule authored as a datalog query (`query.RuleFromQuery`) yields only the rows that matched.
`unterminated(?h)` produces {{ explainable "termination" "unterminated" }}
{{ explainable "bus" "buses" }}, and nothing produces the terminated ones.

{{ includeFile "figures/checks-contract-domain.svg" }}

A `FindingQuery` carries an optional `Domain`, a second goal over the same program. The bridge
reports the domain minus the matches as passes and sets `StatesConsideredSet`.

**The author declares the domain, and the bridge never infers it from the goal.** A wrong
derivation overstates coverage, which is worse than stating none. A declaration fails safe.

<details>
<summary>The three rules that defeat the obvious inference</summary>

The inference looks easy. For the ESD requirement the domain is exactly the goal's body minus its
negated literal. Three other rules break that inference.

- `signal-dangling` ends in a COMPARISON with no negation, so "the body minus its negation" is the
  body, and the rule would report the subjects it faulted as the subjects it considered.
- `signal-missing` carries TWO negated literals. `not has_signal(S)` is the test; the host guard
  `not any_host` is scope, because a design that declares a host is covered by the precise path and
  was never in this rule's domain. Nothing in the syntax separates them.
- `crystal-load-caps` negates its exemption (`not net.external`) beside its test. Sweeping the
  exemption into the domain would report a terminal leaving the board as a PASS, claiming the rule
  confirmed a capacitor it never looked for.

</details>

A capability gate belongs in the domain. `power-pin-mistyped` keeps `design.has_nc_channel` there,
because a pin read from EDIF was never judged.

### A witness makes a pass evidence

`Witness.statement` is the line a person reads. Its support splits in two.

- **`Witness.terms`** are labelled values ("absolute maximum" = "3.6 V"). A bare string cannot be
  drawn.
- **`Verdict.context`** holds typed entities, each with the `Subject` a highlight joins on. It
  excludes the subject itself.

A proof can be entirely a path, such as a {{ explainable "pull-up" }} reaching a
{{ explainable "rail" }} through a resistor, and carry no terms.

**A failing verdict needs a witness too.** The wire form of a `Verdict` carries no `Finding`. Suppose
a failing verdict keeps its only sentence on the `Finding`. Every consumer that reads verdicts from
the service renders it blank, the CLI's verdict report included. `check.FailuresOnly` omits the witness
for an unconverted rule. Once a rule converts, the omission is a bug no test catches, so check the
rendered output.

### A verdict's subject is a TUPLE

`verdict.subjects` lists the entities the rule quantified over, in the rule's order. A rule about a
relation names every entity in it, such as two nets for a clearance or a device and its
{{ explainable "strap" }} nets. The order is significant, since a tracking bound reads subject-pin
minus reference-pin. The rule canonicalises a symmetric relation, and a consumer never does.

{{ includeFile "figures/checks-contract-verdict-link.svg" }}

`Finding.subject` stays singular. It names the one entity a reader has to change, and `context`
holds the rest. **A finding names its verdict in `Finding.verdict_ids`** (agni 485), because the id
is not recoverable from the finding. A supply verdict can be keyed on a pin the finding lists only
as context. A profile's verdict is keyed on a `signal:` element no finding field can hold. The run
stamps the id where it holds both values. A rule that states no considered set publishes no
verdicts, so its findings carry no id.

### `Verdict.id` is derived, never assigned

The id has the form `"<rule>:(<kind>:<ref>,...)"`. A CLI run and a server run compute the same id
without talking to each other, as `mount://` paths do. The id leaves out **the outcome**, so a link
filed against a passing check survives the answer flipping. Each kind owns its ref's grammar. One
function builds the id, and nothing parses it.

<details>
<summary>What never parsing allows, and the one limit it accepts</summary>

Because nothing parses the id, a ref can keep its own colons (`symbol:Library:Symbol`) and its own
commas (an endpoint's `0,0`). Inside a ref, the four characters of the tuple syntax are
percent-escaped. An endpoint's ref has a comma in the delimiter position, and without the escape
`("A,net:B")` and `("A", "B")` are one string.

Two nets sharing a name share an id, and that is the known limit. Using the net id instead would
make the id unconstructible. That matches how `Subject` already behaves on the wire.

</details>

### Findings are unchanged

`findings` holds violations only, and the CLI prints `check --verdicts` as a separate table. A
consumer counting rows would otherwise count passes as defects. A rule absent from `verdicts`
declines to say, and has not reported an empty set. Four rules decline, each for a reason beside its
`Eval` (agni issue 391).

## Versioning

An unrecognized `meta.schema` is an error on read. Half-reading a future document would yield a
shorter findings list with nothing to say so. Unknown fields within a known schema are tolerated.

## Importing another tool's results

`agni import-results` reads a `kicad-cli pcb drc --format json` or `sch erc --format json` report
into the same document shape. `agni results` renders it with no special case.

```
agni import-results erc.json --design board.kicad_pro -o theirs.json
agni results ours.json --compare theirs.json
```

- **It is not a `formats` reader.** That registry answers questions about a design file. A results
  file describes a design it does not contain.
- **The imported document is visibly weaker.** A vendor report has no not-applicable, no coverage
  axis and no per-item traceability. `meta.coverage_axis` is false, and every report showing an
  import labels it.
- **The residue is reported, not dropped.** A foreign checker names entities in free text ("Pad 1
  [VCC] of R1 on B.Cu"), so attaching a violation is a parse with a residue. `import_summary`
  counts unattached findings by class.
- **A wrong join is worse than none.** A {{ explainable "reference-designator" "ref-des" }} that
  names no loaded component leaves the finding unattached.

### A checklist item can hand its question to another tool

A team runs KiCad's DRC, and agni has no clearance rule for its checklist item. An `external:`
binding names the tool and one of its checks (agni issue 152).

```yaml
- id: D3
  title: copper keeps its clearance
  external: {producer: kicad-cli pcb drc, rule: kicad-drc/clearance}
```

`agni review --external doc.json` and `CreateReviewRequest.external` take documents
`agni import-results` wrote. `producer` matches `meta.producer`, and an empty `rule` takes every
violation.

| The report | The item |
|---|---|
| has a matching violation | `fail`, with the vendor's findings |
| has none | `covered-externally`, naming the tool and its version |
| lists the rule as skipped | `not-automated`, naming the setting that turned it off |
| was not supplied | `needs-data`, naming the tool |

A clean vendor report never reads `pass`, because it lists violations and nothing else.
`ReviewSummary` counts `covered_externally` apart, and `--fail-on-outcome covered-externally` gates
on it.

- The import writes KiCad's `ignored_checks` to `skipped`. An ignored check would otherwise read
  `covered-externally`.
- The service cannot check that a report is about the design under review, since a DRC report and
  a schematic hash differently. The CLI refuses `--external` with more than one design.

### The oracle becomes a harness

Comparing agni's output with kicad-cli's has caught mid-span labels, endpoint-only pin connections
and the brace escapes. `--compare` turns that reading into a gate.

{{ includeFile "figures/checks-contract-compare.svg" }}

The split is keyed on the entity, not on rule names. A table asserting "our `track-width` means
their `track_width`" would be an unverified mapping that rots.

## The other half: rule definitions

The rule-definition half says what a rule is, as data. `check.Rule` must not become that form,
because its `Eval` closure has no wire form. The serializable artifact is the rule's source.
`ruledef.proto` is the union of three sources.

| Declarative source | Compiler | Runtime, never serialized |
|---|---|---|
| `check.Spec` | `Spec.Rule()` | `*check.Rule` with derived `Reads`/`Primitives` |
| `query.Query` | `query.RuleFromQuery` | `*check.Rule` registered as `dl/…` |
| `profiles.Profile` | `profiles.Compile` | one `*check.Rule` per requirement, `profile/…` |

A rule with a hand-written Go `Eval` and no declarative twin is **outside this contract by design**.
`RuleInfo` is the catalog projection of a compiled rule.

Each compiled profile rule carries a `requirement` tag beside the `profile` tag. Binding
`profile: CAN` selects every rule compiled from CAN, and adding `requirement: esd` selects one.

- **A profile has to be able to grow.** Under union semantics alone, adding a requirement re-scores
  every item bound to the profile.
- A bare rule binding drops the profile's presence gate, so an absent interface reads as a hollow
  pass.
- Suppose an item names a registered requirement type the profile does not declare. It reads
  not-automated. An unknown name is a typo, and the run refuses the manifest (agni issue 143).
- The tag holds the requirement's `id`, or its type when it has none. The id also suffixes the
  rule's name, so the name and the tag form one key.

### The FFI boundary keeps a rule definition serializable

A spec that needs behavior beyond the vocabulary calls a registered function **by name**. A rule
definition serializes to a closed vocabulary plus named references into a registry. Covering
general scripted code is a non-goal, because a scripted check is only as reviewable as its code.

### Everything that cannot run is rejected when it is read

Loading rejects each of these, because each would compile to a rule that never fires.

- an unknown entity set, fact, relation or requirement type
- an unbound variable or an unregistered function
- a requirement whose params cannot produce the check its type promises
- an over-broad signal matcher, or a completeness requirement with no anchor

A deck stops at the first bad definition. An unknown relation names the closest one in the catalog.

## Reading a `.kicad_dru` rule deck on paper

`.kicad_dru` is open, documented and licensed for study, so it tests whether a vendor rule file can
become a front-end. The table maps the licensed 31-rule JLCPCB deck in the private rule corpus.

| `.kicad_dru` construct | Our form | Verdict |
|---|---|---|
| `(rule "<name>")`, `(severity …)` | `RuleMeta.name`, `.severity` | direct |
| `(condition "<expr>")` | `SpecBody.where` | direct in shape |
| `(constraint <kind> (min X))` | `SpecCmp` over the kind's fact | direct where the fact exists |
| `A.Type`, `A.Pad_Type`, `A.isPlated()`, `A.NetClass` | none | no fact |
| `(layer "F.Cu")` | none | no layer scope |
| Anything naming `B` | none | no second entity in scope |

Of the 31 rules, **17 are single-item** and **14 are pairwise** (6 `clearance`, 4 `hole_to_hole`,
3 `hole_clearance`, 1 `silk_clearance`). A `Spec` binds one entity, so the pairwise rules do not map.
`copper-clearance` has a hand-written `Eval` for the same reason.

<details>
<summary>Which of the 17 single-item rules have a shipped fact today</summary>

The constraint kinds with one are `track_width` (2, via `segment.width`), `annular_width` (4, via
`via.annular`), and the via subset of `hole_size` (via `via.drill`). The rest name item properties we
do not model: pad geometry and plating for the pad `hole_size` rules, silkscreen text metrics for
`text_thickness` and `text_height`, board-edge distance for `edge_clearance`, and
blind/buried/micro-via predicates for the one `assertion`.

</details>

**The definition schema does not need to change.** The spec language lacks a **fact vocabulary**
for pads, layers, text and the board edge, and **a two-entity scope**. A fact is promoted only when
more than one source needs it. A deck whose constraint kinds have no shipped counterpart must not
evaluate clean, so load-time rejection is total.
