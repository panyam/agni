# rule-authoring

A project that writes its own check rules in Datalog (agni issue 1713). Each file in `rules/` is one
rule, and `project.yaml` lists the folder under `rules:`. `agni check` then runs them beside the
built-in rules, named `rule-authoring/<rule>`.

```
agni check examples/rule-authoring/boards/gateway --verdicts
```

| Rule | Question | On the gateway |
|---|---|---|
| `caps-per-power-pin` | Does each supply rail carry a capacitor for each IC power pin it feeds? | PMIC_CORE_3V3 and PMIC_MAIN_12V0 fail, PMIC_IO_1V8 passes |
| `regulator-output-cap` | Does each regulator's output carry its datasheet's minimum capacitance? | U1 fails, U2 passes |
| `rail-test-point` | Does each supply rail carry a test point? It steps down on a rail a connector brings onto the board. | PMIC_CORE_3V3 and PMIC_IO_1V8 pass, PMIC_MAIN_12V0 is not considered, through J1 |
| `ground-probe-ratio` | Does the design carry one ground test point for each 30 nets? A `kind: design` rule, so it states one verdict about the whole design. | GATEWAY fails, with 0 ground test points for 15 nets |
| `part-probe` | Does some instance of each two-terminal part number have a test point on a terminal? A `kind: part` rule, so it states one verdict per part number. | ACME-CAP-100N, ACME-CAP-10U and ACME-CAP-22U pass. ACME-CAP-18P, ACME-RES-10K, ACME-RES-120R, ACME-TVS-24 and ACME-XTAL-16M fail |
| `clamp-between-connector-and-device` (in `rules-pending/`) | Does a clamp sit between each connector signal and the IC behind it? | waits on agni issue 374 |

A rule file names a `match` goal, whose rows are the subjects that fail, and the variable that binds
the subject. A `domain` goal, whose rows are every subject the rule looked at, makes the rule state
its considered set, so a subject in the domain and not in the match passes with the `witness`.
Clauses written ahead of the match's goal are visible to the domain too. A `step_down` entry names
a circuit shape the rule declines to judge, and a subject it names answers not-considered with its
reason (agni issue 1956).

`kind` says what the subject is. A `net`, `component` or `pin` rule states a verdict per row. A
`design` rule names no subject variable and states one verdict about the whole design, however many
rows its match yields. A `part` rule's subject variable binds a part number, and it states one
verdict per part number. Its finding names every component carrying that part number, so a viewer
can find each one (agni issue 370).

`params/` holds each regulator's output capacitance, transcribed from its synthetic datasheet.
`rules-pending/` is not listed in `project.yaml`, since a rule that does not compile fails the whole
run. `make exercise-rules` at the repo root compiles both folders and holds the verdicts to
`expected.tsv`.

[Authoring a check rule](../../docsite/content/build/check-rule.md#a-projects-own-rules) is the guide.
