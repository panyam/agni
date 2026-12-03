# core/review

This file covers how a checklist item resolves to an outcome. `docsite/content/architecture/checks-contract.md` has the outcome table and the covered and answered axes.

- **An item's `pass` needs a judged subject as well as a missing finding** (agni 1967). `runItem` reads verdicts beside findings through `check.RunAll`. When every bound rule states its considered set and every verdict is `not-considered` or `no-limit`, the item reads `inconclusive`, and its note counts the subjects and gives the first reason.
- **A considered-set rule with no verdict at all reads `computed-n/a`** (agni 1974). The design has nothing for it to look at. An item bound to a rule wrapped in `FailuresOnly` still reads pass, since that rule never says what it judged clean.
- **A scoped item narrows verdicts as it narrows findings, through `scopeTest`.** A pin is in scope when its part is, or when its net is (agni 1974). A design verdict is in every scope, and a part verdict is in scope when one of its instances is, as in a scoped check run (agni 2093).
- **A fixture's intent must spell a net as the design does.** A hierarchical KiCad net is `/VOUT`, not `VOUT`. A misspelled net leaves the rule nothing to judge, and the item now reads computed-n/a or inconclusive where it used to read a hollow pass.
- **The viewer reads the outcome off the wire.** `testdata/tally_twin.json` holds the client's tally to the engine's, so a new outcome needs a row there.
- **Each item keeps the verdicts its rules gave inside its scope** (`ItemResult.Verdicts`, agni 1977). A review document writes them as `ReviewItem.verdict_outcomes`, and `agni results --compare` joins two reviews on them item by item.
- **An item whose question two rules answer binds a shared tag, not one of the rules** (agni 1977). P4 binds `limit=abs-max`, which covers `supply-exceeds-abs-max` (a part rated as a whole) and `pin-exceeds-abs-max` (a part rated per pin). Bound to one, it judged nothing on a board rated per pin.
