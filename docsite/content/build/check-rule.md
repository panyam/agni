---
title: "Authoring a check rule"
description: "The path from a review-checklist item to a shipped, trustworthy check rule, worked through one real rule."
---

A check rule asserts something about the design as it was read, such as "every rail carries a test
point". It does not compute or fix anything, and the IR the readers produce today must be enough to
check it. [Rules and checks](../../architecture/rules-and-checks/) and
[Net solving and hierarchy](../../architecture/net-solving/) hold the architecture. This page walks
one real rule, `test-point-coverage`, from a checklist item to a shipped rule.

```mermaid
flowchart TB
    subgraph S1["Decide"]
        direction LR
        A["is it a rule<br/>at all?"] --> B["write the sentence,<br/>then the guards"]
    end
    subgraph S2["Author"]
        direction LR
        C["spec-first"] --> D["one file,<br/>one line, one doc"] --> E["Scope, Where,<br/>Remedy"] --> F["say what you<br/>LOOKED AT"]
    end
    subgraph S3["Prove"]
        direction LR
        G["fixtures: fires,<br/>passes, guard"] --> H["verify at<br/>four levels"] --> I(["ship"])
    end
    S1 --> S2 --> S3
```

## Is it a rule at all?

List what the rule reads. If it reads data no reader emits yet, such as net classes, the reader work
comes first. The worked example comes from a design-for-test checklist. Rails and
{{ explainable "ground" }} should be probe-able. The rule reads component classes, net membership and
rail-ness, and the IR carries all three.

## Write the sentence, then the guards

A rule is one sentence plus its exceptions, and the exceptions keep an engineer from muting it.

    A power rail or ground net must carry a test-point component.

Then ask it the questions a real corpus will ask.

| The question | What it settled here |
|---|---|
| What if the board has no test points at all? | The board is not wrong. Fire only where the design places test points somewhere. A channel gate like this once took a rule from 1836 findings to zero. |
| What is "a rail" when the format carries no direction data? | A bare EDIF netlist offers only the name, so fall back to rail facts or rail and ground name heuristics. |
| What about nets the read did not fully cover? | Skip nets marked external. |
| Who decides a policy edge, like a feedback node named like a rail and left unprobed? | The reviewer. Use `info` severity and say so in the rule's doc. |
| If you read a name, is the net a rail? | `net.nominal_voltage` token-scans the whole name, so the signal net `U3_12_U7_4_3V3` yields 3.3 (agni issue 194). Gate on `Model.IsRailNet` first. |

Three habits carry past this rule.

1. **Prefer a tier of evidence better than the name.** `Model.NominalVoltage` reads a voltage off a
   name, and a name can be absent or stale. Connectivity sometimes answers outright. Two pins on one
   net are one node, so their difference is exactly zero.
2. **A role gate inherits the role's configuration.** `IsRailNet` reads a stamp from the naming
   lexicon, and the built-in vocabulary is start-anchored (`VCC`, `VDD`, `+3V3`). A project that
   names rails function-first matches little of it. Gate anyway, and let the `rail-not-classified`
   tripwire point at configuration as the remedy.
3. **Check that the evidence asks your question.** Take the fact you select on, and check that
   nothing the sentence excludes can satisfy it. `decoupling-present` treated any net with a
   non-virtual `power_in` pin as a supply rail, and gate drives and switch nodes carry one too.

<details>
<summary>The measurements behind these habits</summary>

On a real 1700-net board, declaring the project's rail patterns moved the rail count from 13 to 91.

We measured the tripwire end to end later (August 2026, against the catalog of the day). On a real
board naming rails function-first with no lexicon declared, 18 supply nets classified as rails and 91
did not, and `rail-not-classified` fired 45 times. Declaring the project's conventions moved
recognition to 62 and the tripwire to **zero**.

On the same board every one of `decoupling-present`'s 14 findings was a false positive. Gate drives,
buck switching nodes and sense lines all carry a power-input pin, and two findings advised a
capacitor that would short a switch node to ground.

</details>

## Gate on class and role, and treat pin direction as a hint

{{ includeFile "figures/build-check-rule-gate-order.svg" }}

The symbol author chose each pin's electrical direction. A library can type a diode terminal, a
resistor pin or a virtual power symbol's pin as `input`, `output` or `power_in`. Rules that trusted
it produced the false positives agni issue 163 lists.

So a rule that counts drivers, inputs or loads reads `component.class` and `pin.role` first, and
direction only after them. Three helpers in `core/check` carry the gates.

- `DrawsNoSupply` holds for a two-terminal passive or a diode-family part, whatever its pin is typed.
- `LoadPin` is the load test for power-entry rules. It leaves out connectors, clamps, passives and
  diodes before it reads direction.
- `IsPassiveClass` lists the parts a direction rule treats as transparent.

A Spec twin reads the most specific `component.class`, so it lists each member of a family.
`passiveClasses` and `diodeClasses` in `stdlib/rules/builtin/verdicts.go` hold the lists. A rule that
reads direction declares `pin.electrical_type` or `pin.type` in its `Reads`, and
`TestDirectionRulesSilentOnMasquerades` holds it and its twin silent on these shapes.

| Masquerade | What it fools |
|---|---|
| A diode-only net with terminals typed `input` | an input count |
| A passive-only net typed `input`, as the Mentor EDIF corpus types it | an input count |
| A virtual power symbol's pin | a driver or load count |
| An open-drain bus with a pull resistor | a driver count |
| An autonamed net | a name test |
| A pull to ground through two resistors | a one-hop reach test |
| A passive or diode pin typed `output` or `power_in` | a driver or load count |

A connector pin is the exception. A module's symbol types its pins from the module's side, so a
connector pin typed `input` or `output` describes a real part across the connector.

<details>
<summary>The direction audit of 2026-11-29, rule by rule</summary>

The audit on 2026-11-29 gave each direction-reading rule a verdict. The public fixtures surfaced none
of the earlier bugs. All of them came from larger real boards. A clean row is weaker evidence than it
looks.

| Rule | Verdict |
|---|---|
| `floating-input` | Fixed. A thermistor counts as a passive, and the twin lists the zener. A connector pin typed `input` still counts, because a module's symbol types the pins it receives on that way. |
| `output-output-conflict` | Fixed. A passive or diode pin typed `output` is not a driver. A connector pin typed `output` still is, since the module across it drives the pin. |
| `decoupling-present` | Fixed, with its twin. A passive or diode pin typed `power_in` is not a load. |
| `input-protection`, `reverse-blocking-absent` | Fixed through `LoadPin` and the switch credit. A series diode typed `power_in` read as the load it protects. |
| `rail-not-classified` | Fixed. A passive or diode pin typed `power_in` is no evidence of a rail. |
| `dl/power-pin-mistyped` | Fixed. A connector or test-point pin named GND is passive by convention. |
| `power-input-not-driven` | Correct as is. It copies KiCad's ERC on purpose, and the KiCad oracle holds it there. |
| `unconnected-pin` | Correct as is. It reads direction only for no-connect and unspecified pins. |
| `led-polarity` | Correct as is for direction. It reads `pin.role`. |
| `bulk-cap` | Correct as is. Its load test already leaves out passives and the diode family. |
| `esd-protection`, `esd-clamp-not-tvs` | A passive or diode typed `power_in` can hide a finding, which is a missed finding and no false positive. |
| `supply-exceeds-abs-max`, `rail-nominal-out-of-recommended`, `pin-exceeds-abs-max`, `pin-out-of-recommended` | Correct as is. A verdict needs a seeded datasheet bound to the pin, and a masquerading part has none. |

</details>

## If the sentence names two entities, carry both

A `Finding` has one `Subject`, and the subject is what a reader has to CHANGE. `crystal-load-caps`
reports "crystal terminal net XOUT1 has no load capacitor" with the crystal as its subject. A click
highlighted the part, and both terminals sit inside it, so the drawing could not show the net.

**When a message names a design entity other than its subject, carry it in `Finding.Context`.** Give
each entry a `Role` naming the part it plays. The panel renders the entries as clickable chips.

    // Go
    Context: []check.ContextSubject{
        {Kind: check.KindNet, Subject: n.Name, NetID: n.Id, Role: "terminal"},
    }

    // datalog: the entity is already bound in the answer row
    ContextVars: []query.ContextVar{
        {Var: "net", Kind: check.KindNet, Role: "terminal"},
    }

| Rule | Why |
|---|---|
| Never repeat the subject as its own context | the chip would go where the reader already is. On a `KindPin` rule the ref/pin pair is the subject, so only the net is context |
| Declare entries in the order the message names them | chips render in declaration order |
| A role is a short lower-case noun | `terminal`, `rail`, `source`, `sense`. The vocabulary is open, and roles may repeat in one finding |
| Entities only, never values | thresholds, voltages and units belong in the message |
| Set `NetID` on a net entry where you have it | a net sharing its name with another then highlights only the right instance |

## Author spec-first

Proven vocabulary goes in the Spec AST. Anything multi-clause goes behind a registered SpecFunc,
which declares its own reads and primitives. The example uses two FFIs plus existing facts.
`has_test_points` is the channel gate, and `not_a_supply` recognises a floating pad or a
{{ explainable "voltage-divider" }} tap by structure.

    Over: nets
    Scope: has_test_points(design)
       and not external(N)
       and (global(N) or power_driven(N) or rail_name(N) or ground_name(N))
       and not feedback_name(N) and not switching_name(N)
       and not control_name(N) and not gate_drive_name(N)
       and not not_a_supply(N)
    Where: not exists T in N.connections where class(T) == test_point

Bind it with `spec.Rule(check.Rule{...})`. `Reads` and `Primitives` derive from the body and cannot
drift from it.

- **Register a rule's own FFI inside the rule variable's own initializer.** Package variables
  initialize before `init` funcs run, and binding validates the Call targets. Shared helpers like
  `rail_name` are safe, because `check`'s package init registers them first.
- **A SpecFunc with nothing to compare returns `check.NoData{Outcome, Reason}`**, not its pass value.
  Otherwise a capacitor with no seeded datasheet reads as a pass. A Where that reads a Let binding
  holding `NoData` gives the subject that outcome and reason. The outcome is `NoLimit` or
  `NotConsidered`, and any other value reads as `NotConsidered`. `cap-voltage` uses it (agni issue
  716).
- **New interpreter vocabulary ships with a Go `Eval` twin.** A new entity set, fact or traversal is
  new vocabulary. The Go `Eval` is canonical until it soaks, and a test asserts parity.

## One file, one line, one doc

| Path | Holds |
|---|---|
| `stdlib/rules/builtin/rule_<name>.go` | the rule |
| `stdlib/rules/builtin/register.go` | one line adding it to the `rules` slice |
| `stdlib/rules/builtin/docs/<name>.md` | the single source of the rule's `Detail`, embedded at build time |

The built-in catalog installs itself through `check.RegisterBuiltins`, the public point an overlay
uses, so `core/check` owns no rules.

The harness fails CI without the doc. Write `###` sections under the rule's `##` title, not bold
run-ins, in this order.

1. What it means.
2. Why engineers want it.
3. Impact.
4. An ASCII sketch of fires-versus-fine.
5. A Scope note recording every guard decision from the step above.
6. The query structure.
7. "For software readers", mapping the EE concepts to structural analogies with a diagram. A test
   point is a metrics endpoint, and the rule reads as "critical paths must emit telemetry".

Every card references a diagram under `docs/images/`, the flagged case beside the fine case.
`TestRuleCardsHaveDiagram` fails a card with no image reference, unless `cardDiagramExempt` in the
same package's `docs_test.go` names it with a reason. The intent, datalog and profile families keep
the same list in their own `docs_test.go`, and agni issue 75 tracks those cards.

All four families serve images from one `/rule-docs/` route and one docsite folder, so an image name
must be unique across them. `make catalog-docs` refuses a duplicate, and profile card images take a
`profile-` prefix.

## Say what to do about it

| Field | Holds |
|---|---|
| `Summary` | the one-liner |
| `Impact` | what goes wrong when the rule is violated |
| `Detail` | the long-form markdown, from `docs/<name>.md` |
| `Remedy` | what to DO, in the imperative, as one engineer would say it to another |

`Remedy` is the easiest to leave off, and without it the reader has to know the fix already.
`TestEveryRuleStatesARemedy` in `tools/catalogdocs` holds the catalog to it.

| What a remedy must get right | |
|---|---|
| **Generic over the RULE, not the subject** | name the class of change ("add a bulk capacitor where the rail enters"), never a designator |
| **Where the engine cannot derive a value, say what to size it from and stop** | `i2c-pull-up` names no resistance, because the netlist states neither bus capacitance nor clock rate. An invented number brings back the silent-authority problem |
| **Where the finding is about the ANALYSIS, say so** | `rail-not-classified` and `symbol-unresolved` are fixed by giving the tool more (`--conventions`, `--symbol-path`), and their remedies say nothing is known to be wrong with the board |

- **Write the remedy in the field, never in `docs/<name>.md`.** `tools/catalogdocs` prints `Remedy`
  as the reference page's leading `### Remedy` section, so a doc with its own prints it twice. Impact
  may appear in both the field and a `### Impact` section.
- **A generated rule keys its remedy by KIND.** The `intent` and `profile` families generate a rule
  per declaration, and a missing OV clamp has the same fix on every rail. See `docRemedies` in
  `stdlib/rules/intent/docs.go` and `requirementCaption` in `stdlib/profiles/docs.go`.
- **A profile type that compiles to Go declares `Reads` by hand**, as `missing-pullup` does. A type
  that compiles to a query derives them. `stdlib/profiles/reads_audit_test.go` runs every compiled
  profile rule against recording fixtures. A rule that never asks for a datalog fact base counts as
  Go-bodied, and its `Reads` must match the tiers it reads in both directions (agni issue 628). A new
  Go-bodied type joins the audit unlisted, provided the fixtures drive its body.

## Scope and Where, for a spec rule

Both predicates filter, and they send what they discard to different places.

```mermaid
flowchart LR
    O(["Over: nets"]) --> S{"Scope"}
    S -->|"out"| NO["no verdict at all.<br/>The rule has no opinion about you."]
    S -->|"in"| W{"Where"}
    W -->|"false"| P["PASS<br/>looked at you and cleared you"]
    W -->|"true"| F["FAIL"]
    classDef out fill:none,stroke-dasharray: 4 3;
    class NO out;
```

`test-point-coverage` has five conjuncts over `Over: "nets"`, and only the last one is the rule.

    has_test_points(design)                      <- scope: does this board use test points at all
    not net.attr.external                        <- scope: the read did not cover this net
    global or power_driven or rail or ground     <- scope: is this even a rail
    not feedback_name(net)                       <- scope: a sense node must not be probed
    not exists(connection with class test_point) <- THE VIOLATION

On the tutorial gateway design the scope narrows 15 nets to 4 rails. With all five in one `And`, the
rule would pass 11 signal nets. On a board with no test points it would pass every net, from a rule
that declined to run.

**Splitting cannot change what fails.** The old predicate is exactly `Scope AND Where`.
`TestScopeAndWhereProjectToTheSameFindings` pins it.

| Rule of thumb | |
|---|---|
| A clause belongs in `Scope` when a pass over it would be meaningless | "this capacitor is not an LED" is no useful pass for `led-polarity` |
| `Scope` contributes to `DerivedReads` | moving a clause must not change what a rule reads. `TestScopeContributesDerivedReads` holds that |
| A spec with no `Scope` claims every element of `Over` | leave it out only when that is true |

**A pass states the VALUE that refuted `Where`.** The interpreter prints `claims is 1, not >= 2`
rather than `claims >= 2 does not hold`, and a passing `labels != ""` reads `labels is empty`. A
`Let` binding's name is reader-facing, so name it for the fact it holds. `IsTrue{Call{...}}` has no
value to print, so `led-polarity` passes with `led_reversed does not hold`. A SpecFunc that hands back
what it saw would fix that.

## Say what you looked at, not only what failed

`Eval` returns one `check.Verdict` for each subject the rule applied to, passes included. `Run`
projects the findings out of the verdicts through `Rule.Findings`, so a rule's findings cannot
disagree with its verdicts.

```mermaid
flowchart TB
    En["enumerate<br/>the subjects the rule applies to"] --> J["judge one subject"]
    J --> V["<b>Verdict</b>, one per subject<br/>Pass · Fail · NOT_CONSIDERED<br/>Subjects is a TUPLE, in the rule's own order<br/>VerdictID = rule:(kind:ref,...)"]
    V -->|"Rule.Findings<br/>projects the failures"| F["<b>Finding</b>, only for failures<br/>Subject is SINGULAR: what a reader CHANGES<br/>everything else the sentence names goes in Context"]
```

`Eval` takes the run's `context.Context` first, because a served check stops when its caller goes
away. A rule walking a large set checks `ctx.Err()` between subjects and returns early. A query-backed
rule passes `query.EvalOptions(ctx)` to the evaluator. The options carry a server's work budget. A test
passes `context.Background()`, and `check.RunBackground` runs a rule list that way.

| The discipline | Why |
|---|---|
| **Enumerate, then judge** | `Eval` is `map(judge, enumerate)`, so a single verdict is answerable on its own |
| **Produce the outcome and its evidence in ONE call** | `check.CompareToBound` returns both, so no rule can skip building the witness |
| **An enumerator that drops a subject must say so** | an unresolved pin or a net with no voltage in its name is a `NOT_CONSIDERED` verdict naming the step that stopped it. An out-of-scope subject yields no verdict |
| **`StatesConsideredSet` is a declaration** | a failures-only rule's Fails look the same as a considered set that all failed. Forgetting it only under-reports |

Before a new rule fails a net, check whether a shipped circuit shape explains it. A connector never
fitted, a net with nothing a discharge can damage and a part's own bias supply each have a helper in
`core/check` or `stdlib/rules/builtin`, and the rule answers not-considered with its reason.
[Circuit shapes a rule steps down on](../circuit-shapes/) lists them.

### Five outcomes, and the three that are not a pass

{{ includeFile "figures/build-check-rule-outcomes.svg" }}

| Outcome | Wire form | Meaning |
|---|---|---|
| `Pass` | `pass` | the subject reached the comparison and cleared it |
| `Fail` | `fail` | the subject reached the comparison and did not clear it |
| `Inconclusive` | `inconclusive` | every input was present, but the design cannot discriminate between the cases. A transistor in a power path may be an {{ explainable "ideal-diode" "ideal-diode controller" }} or a plain switch, and a netlist cannot tell them apart |
| `NotConsidered` | `not-considered` | the rule applied to the subject and never reached a comparison. `Reason` names the step that stopped it |
| `NoLimit` | `no-limit` | the subject reached the comparison and the datasheet row stated no bound |

**A consumer must not count `Inconclusive` as a failure**, and must not map it to `NotConsidered`. It
carries the contract of `Finding.Inconclusive`, and a `NotConsidered` verdict produces no finding.
`Inconclusive` comes from `reverse-blocking-absent`, the `strap-group-*`, `pin-tracking-*`, io-map
and `property-*` rules.

`check.CompareToBound` returns `NoLimit` for a `Bound` with neither side stated, so a rule that
compares through it gets the distinction for free.

### Every rule in the catalog states a considered set

The last two to decline were `dangling-endpoint` and `cap-voltage` (agni issues 420 and 716).
`check.FailuresOnly` remains for a rule written outside the catalog, such as one compiled from a
query.

### The general fix is usually the READER

A rule that cannot state its passes usually needs the reader to record what it examined, not only
what failed. **A reader fix comes with a capability.** Without one, a format lacking the field gives
an empty considered set. An empty set reads as a clean sheet.

- `wire-no-junction` declares `RequiresCapability: CapJunctionTaps`, and reports not-applicable with
  a reason on xschem, gEDA and EDIF.
- `dangling-endpoint` declares `CapWireEndpoints`. KiCad always supplies it. xschem and gEDA supply
  it only when every symbol resolved, since a lost pin makes a phantom dangle.
- `symbol-unresolved` needs no gate, since all three symbol-resolving readers supply the diagnostic.

**A rule with no fixed arity is usually asking the wrong question.** `strap-address-collision` took
the SET of devices sharing an address as its subject. The set describes the finding. The rule asks
whether two devices strap to the same number, so its subject is a PAIR (agni issue 391).

<details>
<summary>What each reader now records</summary>

| Rule | What the reader now records | Why it makes a pass evidence |
|---|---|---|
| `symbol-unresolved` (agni issue 418) | the references that DID resolve, with the pin count each supplied | a stale library entry resolves as successfully as the real symbol, answers with no pins, and costs the netlist as much as a missing file. The count moves when the library does |
| `wire-no-junction` (agni issue 420) | the taps something JOINS, beside the ones nothing does | `splitWiresAt` runs at every junction dot and mid-span label before the detection pass, so running the same detection once more before the split recovers the set |
| `dangling-endpoint` (agni issue 420) | every wire end it examined, with what the end landed on | `netgraph`'s `dangling` already decided each end against what shares its point, then kept only the failures. A pass names what the end landed on, such as `U3 pin 7`, so it moves when the drawing does |

`wire-no-junction` was the most expensive silence in the catalog. Its own `Impact` calls a dotless
T-tap the most dangerous silent connectivity slip in schematic capture. Yet a sheet with a dot on
every tap reported exactly what a sheet with no tap reported.

`strap-address-collision`'s set held two devices on one bus and four on the next, while
`SubjectShape` is fixed per rule. Three devices at one address is three yes answers. The old single
finding said "U12 and U13 and U14 BOTH strap to". The old body dropped two cases with a bare
`continue`, and those cases became `NOT_CONSIDERED` verdicts.

</details>

### A tuple in the verdict, one entity in the finding

{{ includeFile "figures/verdict-subject-grain.svg" }}

**A verdict's subject is a TUPLE naming every entity in the question.** For most rules it holds one.
`copper-clearance` measures between two nets. `regulator-output-exceeds-abs-max` names the regulator,
the rail and the part it feeds, since one source and one load over two rails give two answers. Naming
fewer gives two answers one id, and the report links rows by id.

| Rule | Why |
|---|---|
| Order is yours and it is significant | a tracking bound reads subject-pin minus reference-pin, so a swap inverts the claim |
| A SYMMETRIC relation canonicalises INSIDE the rule | `copper-clearance` orders its pair by name. A framework sort would break the directional ones |
| Declare the shape | `Rule.SubjectShape` lists the kinds, so a person can build an id without running the check. `TestSubjectShapeHolds` fails a rule whose arity moves. Leave it empty for one subject |
| Do not pick a nearly unique subject and hope | two regulators feeding one load, or a FET above breakdown on both rails, are ordinary topologies |

**A Finding's subject is still SINGULAR**, the one entity a reader has to change.
`TestFindingSubjectComesFromTheVerdictsTuple` holds it to the tuple. **The grains may differ.** A
verdict about a supply terminal carries a finding about the part, as `pin-exceeds-abs-max` does, so
three VDD pins on one rail give three verdicts and one finding.

**Converting a rule with a spec twin has one trap.** `check.VerdictsToFindings` returns a NON-NIL
empty slice, matching `check.Report`. `TestSpecParity` uses `reflect.DeepEqual`, where nil and empty
differ, so a converted rule returning nil diverges from its twin on every clean design. The trap
affects about a quarter of the catalog.

## Answer for one net or part

`CheckDesign` takes `subjects`, and the CLI takes `--subject`, so the viewer can ask every rule about
a selected net or part (agni issue 897). The answer is every finding and verdict of the full run whose
tuple holds that subject, and a component covers its own pins. `check.Run` narrows each rule's
results after the rule returns. A new rule is correct under a scope with no work, and no faster.
`Rule.Scoping` lets it be faster.

{{ includeFile "figures/build-check-rule-scoping.svg" }}

| Scoping | What the rule does | When to use it |
|---|---|---|
| `ScopeFiltered` (the zero value) | runs over the whole design, and the run narrows the answer | the rule compares every subject against the rest of the design, or its outer loop is not over its subjects |
| `ScopeSubjects` | narrows its own outer loop with `check.ScopedNets`, `ScopedComponents` or `ScopedPins` | the loop enumerates the verdict's subject and nothing outside the loop depends on which subjects it visited |
| `ScopeDesignWide` | is not run under a scope, and the service names it in `skipped` | the verdict's subject is a symbol file, a drawn bus or a wire end, which no net or part names |

- A `check.Spec` rule declares `ScopeSubjects` by itself (agni issue 1070).
- A `query.RuleFromQuery` rule declares `ScopeSubjects` by itself and binds the scope to `SubjectVar`,
  and a pin rule's designators to `PinVar`. A rule whose `TupleVars` name a second net or part is the
  exception. It runs over the whole design, because the scope can name that second element.
- A relation rule narrows by its pairs. `copper-clearance` measures each scoped net's segments
  against whatever lies within reach, and measures a pair with both nets scoped once.
  `TestAScopedSweepGivesTheFullSweepsVerdictsAboutItsNets` holds it to the full sweep.
- A rule with a design-wide gate tests the subject first. A profile's `missing-pullup` matches the
  scoped nets against its signals before it asks whether the interface is in use.
- Only the inner loop may see the whole design. `i2c-redundant-pull-up` narrows the I2C nets and
  still walks every resistor from each, because the walk is the evidence.

`TestScopedRunMatchesFilteredFullRun` in `internal/composetest` holds every rule in the composed
catalog to the definition, on three boards. It fails a `ScopeSubjects` rule whose `Eval` returns
verdicts outside the scope. It fails a rule whose verdicts name no net, part or pin, unless the rule
is `ScopeDesignWide`.

<details>
<summary>How the scoped run is tested and measured</summary>

`TestScopedRunMatchesFilteredFullRun` runs on three boards, and reads two of them with their copper
so the board rules are asked too. It asks each rule about a spread of the subjects its full run
named. It also asks about one net and one part the full run named nothing about. It calls a
`ScopeSubjects` rule's `Eval` directly, outside the run's narrowing. That catches a rule that
declares the scope and still walks the whole board. The run keeps a verdict that names no net, part
or pin for every subject, as it must for the unresolved-symbol gate's inconclusive.

`copper-clearance` reads the same per-layer index that the full sweep builds. A pair with both nets
in the scope is measured from its earlier segment in board order, so every count and tie-break
matches the full sweep's. On Jetson, the whole catalog asked about one I2C net went from 66 ms of
rule time to 9 ms, and `copper-clearance` from 23 ms to 4.

A profile's other net rules answer nothing when no scoped net matches one of its signals. They check
that before their query derives `in_use`. The derivation costs about a millisecond a rule on a large
board.
A `duplicate-ref-des` that narrowed its partner set as well would answer a different question.

</details>

## A rule has one severity, so a severity axis means two rules

`check.Run` stamps `Finding.Severity` from the rule's metadata over whatever `Eval` set. The docsite
catalog and `--fail-on` both read the declared severity. So a fact with its own severity axis becomes
TWO rules sharing one walker, and a team can gate CI on one and only report the other.

| Rule pair | Split by |
|---|---|
| `pin-exceeds-abs-max`, `pin-out-of-recommended` | `LimitKind` |
| `pin-tracking-violated`, `pin-tracking-advisory` | the datasheet's `Modality`. "Shall never exceed" and "should be at least 1 V higher" are different claims |

Where a value is legal but leaves the severity unknown, send it to the louder rule and mark the
finding `Inconclusive`. `param.Validate` does not require a pin relation's modality. Reporting an
unstated one as an error would invent a requirement, and dropping it would pass a breach in silence.

## Comparing is safe, subtracting is not

`3.3 - 1.8` is `1.4999999999999998` in binary floating point. It prints as noise and misjudges a
bound of exactly 1.5. A rule that SUBTRACTS name-derived voltages, as pin tracking does, rounds to
microvolts. Then a test asserts the PRINTED number, as the test that caught this bug did.

## Two independent channels, when one channel is ambiguous by construction

A net named `..._3V3` can be a 3.3 V rail or a signal that swings at 3.3 V. No naming grammar
separates them, so a rule firing on the name alone is noise.

```mermaid
flowchart LR
    N["the NET's name<br/>carries a voltage"] --> AND{"both agree"}
    P["the PART declares<br/>the pin a power input"] --> AND
    AND -->|"yes"| C["candidate: 101 nets down to 45"]
    AND -->|"no"| Q["silent"]
```

`rail-not-classified` reads one channel off the net and one off the part's pin declaration. The
sources are unrelated, so their agreement is evidence. It separated a board with a configuration gap
(45) from one without (5).

- **Name the channels in the rule's doc**, so a reviewer knows two weak signals had to agree.
- **Check what happens when a channel is structurally absent.** A format that cannot type power pins
  lacks the second channel. The rule is a no-op there, and the doc says so.

## Fixtures are the rule's contract

Conformance fixtures are executable expectations. The sidecar drives both the harness and the
viewer's expectations panel. Author three shapes.

{{ includeFile "figures/build-check-rule-fixtures.svg" }}

- A **fires** fixture carries the defect, with every incidental firing listed, because the harness
  is exhaustive.
- A **passes** fixture carries the same topology done right. `fires: {}` is the strongest assertion
  the harness holds.
- A **guard** fixture proves the rule is silent where the convention is absent (rails, zero test
  points, nothing fires).

Three KiCad authoring details bite everyone once.

- Pins bind at wire endpoints, while labels and junction dots bind mid-span.
- The pin connect point is origin + (local_x, −local_y).
- Power-symbol fixtures need the `{}` `.kicad_pro` stub, or their nets read as external.

A new rule firing on a showcase board is a deliberate decision. The passes board must remain silent,
and the fires board's sidecar lists its incidental firings.

## Verify at four levels

| Level | What it provides |
|---|---|
| Unit guard matrix | one test exercising every guard both ways |
| Conformance | the fixtures above, in CI |
| Corpus plus the real exports | sweep old-versus-new binaries and attribute every delta per-file, per-rule. The real exports carry the scale and tool dialects that expose whole classes of false positive (the 1836-finding lesson) |
| A reference implementation, when one exists | agreement with `kicad-cli sch erc` or `kicad-cli pcb drc` is the strongest evidence a rule's semantics are right |

Hand-trace what fires at level 3. The example's five real-board findings were three genuine gaps and
two policy-edge feedback nodes, and that split set the severity. Design-for-test has no open
reference implementation, so say that in the PR.

## The audited verdicts on two real boards

Suppose a classifier change makes esd-protection pass a USB data line on Glasgow. No fixture covers
that net. `TestVerdictAudit` in `cmd/agni/check_audit_test.go` catches it, because a person read that
net against the schematic and wrote down the outcome (agni issue 1712).

{{ includeFile "figures/build-check-rule-audit.svg" }}

`cmd/agni/testdata/verdict-audit` holds one file per board, for Glasgow revC3 and the Jetson AGX Thor
baseboard from the samples corpus. Each row has four tab-separated columns.

1. A verdict id, as `check --verdicts --format json` prints it.
2. The outcome a reader reached. It is `pass`, `fail`, `not-considered`, or `none` when the rule
   should not judge that subject at all.
3. The issue that explains why agni disagrees, empty when agni agrees.
4. What the reader checked.

A verdict with no row counts as not yet audited. To audit a board, follow these steps.

1. Read the board with its own tool. `kicad-cli sch export netlist`, `kicad-cli sch erc` and
   `kicad-cli pcb drc` share no code with ours. The netlist export writes a `.kicad_prl` beside the
   board, and the Jetson tutorial capture counts it as one more skipped, so delete it after.
2. Audit a rule's fails first, because false positives live there.
3. Then audit any pass the rule may have reached without classifying its subject.
4. Before blaming a missing clamp or an exposed connector, check whether the part is do-not-populate.
   `agni query <board> 'component.dnp(?R)'` lists them (agni issues 1912, 1917).

The test is a ratchet. A row that disagrees must name its issue, and a row that names an issue must
still disagree, so a fix and its evidence merge in one PR. `make exercise-checks` is mission 1708's
exercise. It prints one row per rule with its matches, false positives, false negatives, passes on an
unclassified subject and missed judgments, and fails while any disagreement remains.

A rule that mirrors one of KiCad's checks can state thousands of verdicts, as unconnected-pin does on
Jetson. `TestVerdictAuditAgainstKiCad` holds every one to KiCad (agni issue 1932).

- `hack/kicad_oracle.sh` writes `<board>.kicad.oracle` beside the audit file. It holds kicad-cli's
  ERC and DRC violations, every netlist pin with its type and net, every symbol KiCad resolved, and
  every net a power symbol names.
- Per rule, the test counts verdicts on subjects KiCad knows, agreements, and disagreements on either
  side. It also counts verdicts on subjects KiCad lacks, where a misnamed net shows up (agni issue
  1936).
- Each disagreement needs an audit row or a line in `<board>.kicad-differences.tsv`. The line names
  the issue when agni is wrong, and none when the tools scope the rule differently.
- A line that matches nothing fails, the same ratchet as the audit rows.

## A project's own rules

A project can write its own rule in Datalog, with no Go, and `agni check` runs it beside the built-in
rules (agni issue 1713). Each file in the project's `rules/` folder is one rule, and `project.yaml`
lists the folder under `rules:`. `examples/rule-authoring` holds five rules in `rules/` and one in
`rules-pending/`, and `make exercise-rules` runs them.

```yaml
name: caps-per-power-pin
severity: warning
summary: A supply rail carries fewer capacitors than the IC power pins it feeds.
kind: net
match: |
  power_pin(?n, ?pin) :- net.supply_rail(?n), pin.net(?u, ?p, ?n), pin.role(?u, ?p, "power"), component.class(?u, "ic"), str.concat(?u, ".", ?up), str.concat(?up, ?p, ?pin);
  pins(?n, ?k) :- power_pin(?n, _), ?k = count(distinct ?pin) : { power_pin(?n, ?pin) };
  caps(?n, ?c) :- pins(?n, _), ?c = count(distinct ?r) : { component.net(?r, ?n), component.class(?r, "capacitor") };
  short(?n, ?c, ?k) :- pins(?n, ?k), caps(?n, ?c), ?c < ?k;
  short(?n, ?c, ?k) => ?n, ?c, ?k
subject: n
message: "{n} carries {c} capacitors for {k} IC power pins"
domain: |
  pins(?n, ?k), caps(?n, ?c) => ?n, ?c, ?k
witness: "{n} carries {c} capacitors for {k} IC power pins"
```

{{ includeFile "figures/build-check-rule-datalog-goals.svg" }}

| Key | Holds |
|---|---|
| `match` | a goal whose rows are the subjects that fail |
| `subject` | the variable that binds one subject |
| `domain` | a goal whose rows are every subject the rule looked at. Without it the rule reports failures only |
| `witness` | the statement for a subject in the domain and not in the match, which passes |
| `kind` | `net`, `component`, `pin`, `design` or `part`. A pin rule names its pin variable in `pin` |
| `context` | further variables the message names, each with its kind and role |

The domain sees the clauses written ahead of the match's goal, so a helper relation is written once.
The rule runs under the project's name, here `rule-authoring/caps-per-power-pin`. It can call the
project's `lib/` members and the shipped library. `component.value` gives a part's value as a number
in its SI base unit.

A file that does not parse fails the run and names the file, and so does a rule reading a relation
nothing defines. Keep a rule the language cannot say yet out of `rules/`, as `rules-pending/` keeps
one waiting on a path question (agni issue 374). `agni query --why-not` shows which clause stopped a
match.

### Stepping down on a shape

Say one supply rail enters the board through a connector. A probe lands on the connector pin there,
so a test-point rule has nothing to judge. A `step_down` entry names that circuit shape. The subjects
it names answer not-considered with its reason, even when the match fails them (agni issue 1956).

```yaml
match: |
  entry_connector(?n, ?j) :- net.supply_rail(?n), component.net(?j, ?n), component.exposed_connector(?j);
  net.supply_rail(?n), not net.has_test_point(?n) => ?n
subject: n
message: "{n} has no test point"
domain: |
  net.supply_rail(?n) => ?n
witness: "{n} carries a test point"
step_down:
  - when: "entry_connector(?n, ?j) => ?n, ?j"
    reason: "{n} enters the board through {j}, so a probe lands on the connector pin"
```

- Each `when` is a goal that sees the match's clauses, and it must project the subject.
- The first step-down that names a subject gives its reason, so list the most specific shape first.
- A step-down needs a domain.
- `agni check --verdicts` prints the reason beside the subject.
- A rule can step down on the shapes [Circuit shapes](../circuit-shapes/) lists.
- A `QueryRule`, a rule sent as data, carries the same `domain`, `tuple_vars` and `step_downs` (agni
  issue 445).

### A rule about the design, or about a part number

"Does this board carry enough ground test points for its size" compares two counts across the
design, and asked over nets it fails every net at once. "Is any instance of this part number probed"
is asked once per part number. Two kinds answer these (agni issue 370).

A `kind: design` rule names no `subject` and states one verdict about the design. Any match row fails
it. The verdict's subject is the design's name as its source spells it, and the finding points at the
entry file. With a domain, a design whose domain yields a row and whose match yields none passes, and
the witness reads the domain's first row. A design-wide count is an aggregate with no group variable.

```yaml
kind: design
match: |
  nets(?k) :- ?k = count(distinct ?n) : { component.net(_, ?n) };
  ground_tps(?g) :- ?g = count(distinct ?tp) : { component.class(?tp, "test_point"), component.net(?tp, ?n), net.ground(?n) };
  nets(?k), ground_tps(?g), ?g * 30 < ?k => ?k, ?g
message: "the design has {g} ground test points for {k} nets, fewer than one for each 30 nets"
domain: |
  nets(?k), ground_tps(?g) => ?k, ?g
witness: "the design has {g} ground test points for {k} nets, at least one for each 30 nets"
```

A `kind: part` rule's `subject` binds the MPN `component.mpn` gives. It states one verdict per part
number, from the first row that names it. The finding lists every instance as context with the role
`instance`, so a viewer badges each one. A run scoped to some parts keeps a part number's verdict
when the scope holds one of its instances. Any scoped run keeps a design verdict.

```yaml
kind: part
match: |
  probed(?m) :- component.two_terminal(?r, ?a, _), component.mpn(?r, ?m), net.has_test_point(?a);
  probed(?m) :- component.two_terminal(?r, _, ?b), component.mpn(?r, ?m), net.has_test_point(?b);
  instances(?m, ?k) :- component.two_terminal(?p, _, _), component.mpn(?p, ?m), ?k = count(distinct ?r) : { component.two_terminal(?r, _, _), component.mpn(?r, ?m) };
  instances(?m, ?k), not probed(?m) => ?m, ?k
subject: m
message: "none of the {k} two-terminal instances of {m} has a test point on a terminal"
```

Neither kind takes a `pin`. Both live in `examples/rule-authoring/rules/` as `ground-probe-ratio` and
`part-probe`. A path question is still out of reach, since a rule cannot say a part lies on the path
a walk took (agni issue 374).

## Ship it

The PR carries the reviewer's guide, the hardware-context primer, the before/after transcript, and a
record of every deferred edge. The rule's doc is already written, so the catalog and the viewer
explain the rule the day it merges.

A change to what a rule considers moves the Jetson tutorial captures, even when no verdict changes.
`make tutorial-runs` regenerates them. Tutorial 02 quotes the considered count in its prose, and
`tutorial-runs-check` does not read prose, so update that number by hand (agni PR 1952).
