# core/review

This file covers how a checklist item resolves to an outcome. `docsite/content/architecture/checks-contract.md` has the outcome table and the covered and answered axes.

- **An item's `pass` needs a judged subject as well as a missing finding** (agni 1967). `runItem` reads verdicts beside findings through `check.RunAll`. When every bound rule states its considered set and every verdict is `not-considered` or `no-limit`, the item reads `inconclusive`, and its note counts the subjects and gives the first reason.
- **Two kinds of silence still read pass** (agni 1974). One is a rule that emits no verdicts at all. The other is an item bound to a rule wrapped in `FailuresOnly`, since that rule never says what it judged clean.
- **A scoped item narrows verdicts as it narrows findings.** `verdictsInScope` and `filterToScope` keep a net or a part on the item's interface, so a pin-subject verdict drops out (agni 1974).
- **A fixture's intent must spell a net as the design does.** A hierarchical KiCad net is `/VOUT`, not `VOUT`. A misspelled net leaves the rule nothing to judge, and the item now reads inconclusive where it used to read a hollow pass.
- **The viewer reads the outcome off the wire.** `testdata/tally_twin.json` holds the client's tally to the engine's, so a new outcome needs a row there.
