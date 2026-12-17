# Agni Examples

Runnable, narrated walkthroughs of the engine. Each reads a bundled design into the neutral
IR and shows one thing you can do with it. They are demokit walkthroughs: run one live at
the CLI, step through it in a TUI, or render it to markdown.

Every example shares [`common/`](common/) for design loading, the bundled synthetic
fixtures, and the narration helpers. [CONVENTIONS.md](CONVENTIONS.md) says how to add or change
an example.

## The ladder

Read them in this order. Each rung builds on the idea before it. Rung 14, `whole-enchilada`, runs
rungs 2 to 6 end to end in one tour.

| # | Example | Shows | Status |
|---|---------|-------|--------|
| 1 | [read-and-stats/](read-and-stats/) | Read a source file into the IR; components / sections / nets, and the physical tier for board formats. The walkthrough form of `agni stats`. | ready |
| 2 | [multi-format/](multi-format/) | Read the same board from EDIF, KiCad, and IPC-2581 and watch the IR converge. | ready |
| 3 | [checks/](checks/) | Run structural rule checks (`check.RunDesign`) over one design and narrate the findings. The walkthrough form of `agni check`. | ready |
| 4 | [diff/](diff/) | Semantic diff of two revisions (`diff.Designs`): renamed / hard / soft / new / deleted. The walkthrough form of `agni diff`. | ready |
| 5 | [convert/](convert/) | Read any of three formats into the IR and emit IPC-2581 (`N -> IR -> N`); proves the semantic round-trip. The walkthrough form of `agni emit`. | ready |
| 6 | [render-schematic/](render-schematic/) | Read schematic geometry (`.eds`) into the sidecar and render one sheet two ways: SVG (offline) and the tier-2 pack for the `web/` WebGL2 viewer. | ready |
| 6b | [render-board/](render-board/) | Read a KiCad board (`.kicad_pcb`) into the board geometry sidecar and render the physical board (outline, per-layer copper, pads, vias, zones) plus a net-highlight overlay, then serve the board as parts from a folder with a token per part. The walkthrough form of `agni render <file>.kicad_pcb`. | ready |
| 7 | [render-highlight/](render-highlight/) | Run the rule catalog, then bake each finding's subject into one rendered SVG so a report finding becomes a picture of the real design. The walkthrough form of `agni render --highlight`. | ready |
| 8 | [validate/](validate/) | Run the reader-health invariants (`validate.Design` / `validate.Geometry`) over a design and read the problem lists. The walkthrough form of `agni validate`. | ready |
| 9 | [resolve-design/](resolve-design/) | Which design does this file belong to? `project.yaml` / `design.yaml` descriptors, and resolving a file to the design that declares its entry. What is behind `agni check <design-folder>`. | ready |
| 10 | [trace/](trace/) | Follow one pin to another through the series parts in the way (`check.TracePins`) and read the route, the nets it passes through, and what else sits on them. The walkthrough form of `agni trace`. | ready |
| 11 | [dft-coverage/](dft-coverage/) | Design for test: which nets a probe can reach, and which parts a tester can measure. Queries over the fact relations rather than the rule catalog, so it is also the tour of derived relations, aggregates and negation. | ready |
| 12 | [netlist-audit/](netlist-audit/) | A netlist audit as one query set: the tables a review workbook holds, as named queries in `audit.yaml` sharing a preamble of derived relations, all answered over one read of the design (`query.ParseQuerySet`, `agni query --set`). | ready |
| 13 | [design-review/](design-review/) | A review checklist run against a board: every item resolves to pass, fail, not-applicable, needs-a-declaration, or nothing covers it. The rung that composes the others, and the only one whose point is what it CANNOT answer. | ready |
| 14 | [whole-enchilada/](whole-enchilada/) | The capstone: rungs 2 to 6 end to end in one tour (convergence, checks, diff, emit, and both renderers). | ready |
| 15 | [ask-over-mcp/](ask-over-mcp/) | Ask a design questions the way an LLM client does: start `agni mcp`, connect an MCP client, and make the calls a model makes, reading back the question, the rows with their provenance, and the link (or why there is none). | ready |
| 16 | [odb-verification/](odb-verification/) | Check a layout handed off as ODB++ against the schematic it was drawn from: read the job's netlist and board, run the checks (copper included), and diff the layout against the schematic netlist. The walkthrough form of `agni check <job>` and `agni diff <schematic> <job>`. | ready |
| 17 | [lexicon/](lexicon/) | How a design's names are read: every pattern of the naming vocabulary with where it came from, why one net has its roles, and what a different convention would change (`LexiconService`). The walkthrough form of `agni lexicon`. | ready |
| 18 | [allegro-board/](allegro-board/) | Read a Cadence Allegro `.brd` with no export from Allegro: the netlist, the board geometry, and the checks with the copper rules. The one example that reads a real board, the public BeagleBone AI from the samples corpus, since nobody can author a synthetic Allegro board (CONSTRAINTS C10). The walkthrough form of `agni check <board>.brd`. | ready |
| 19 | [altium-board/](altium-board/) | Read an Altium Designer `.PcbDoc` with no export from Altium: the netlist with the board's own designators and each part's schematic parameters, the board geometry, and the checks with the copper rules. It reads the public foxBMS master board from the samples corpus (CONSTRAINTS C10). The walkthrough form of `agni check <board>.PcbDoc`. | ready |
| 20 | [orcad-design/](orcad-design/) | Read an OrCAD Capture `.DSN` with no export from Capture: the top design and every block it keeps in a `.DSN` of its own, flattened, with each part named by the occurrence designator the board carries, then the checks. It reads the public Clay R6 from the samples corpus (CONSTRAINTS C10). The walkthrough form of `agni check <design>.DSN`. | ready |
| 21 | [keep-a-design/](keep-a-design/) | Keep designs on a server: two revisions of a board as designs of one series, a lexicon of house names and a linked rule set, grouped in a project with a design from a mounted folder, and the write a mounted folder refuses (`DesignService`, `LexiconService`, `PackDraftService`, `RuleSetService`, `ProjectService`). The walkthrough form of `agni serve --store --uploads`. | ready |
| 22 | [follow-a-bucket/](follow-a-bucket/) | Mount an S3 prefix on a server through an AWS connection, see that the snapshot keeps the files it read when an object is overwritten, and how a SharePoint folder mounts and subscribes to Graph's change notifications (`mountset.Table.CreateMount`, `CreateWebhook`). The walkthrough form of `agni mounts add <name> s3://...`. | ready |
| 23 | [datasheet-resolve/](datasheet-resolve/) | A rail check reads a datasheet value nobody published: the corpus derives it from the part's doc-IR, the derived row waits for a person, and the check judges the part once the confirmed row is published (`dsservice.DerivingStore`, `Engine.AskingSpecs`). What is behind `agnids serve --recipes` with `agni serve --datasheets`. | ready |

A first read should start with `whole-enchilada` for the tour, then use the other rungs to go
deep on each step.

## `tutorial-project/`, off the ladder

[`tutorial-project/`](tutorial-project/) is a different kind of artifact and does not belong in the
table above. The examples are Go programs that narrate one engine capability. That folder is a
worked *review project*. It holds a synthetic board, and around it the checklist, conventions,
interface profiles, datasheet parameters, and design intent a team would write for one. The docs
site tutorials run against it, and you can copy it as a starting point for your own project.

It is not a Go module and has no `main.go`. Drive it with `make review` from inside the folder.

## `rule-authoring/`, also off the ladder

[`rule-authoring/`](rule-authoring/) is a project that writes its own check rules in Datalog, one per
file under `rules/`, and `agni check` runs them beside the built-in rules. It holds three rules the
catalog lacks: a capacitor-per-power-pin ratio, a regulator's output capacitance against its
datasheet, and a clamp between a connector and the part behind it. The last one waits on a path
question the language cannot ask yet. `make exercise-rules` at the repo root runs all three.

## `bom-reconcile/`, also off the ladder

[`bom-reconcile/`](bom-reconcile/) is a project whose gateway names its bill of materials with `bom:`
in `design.yaml`, and whose `project.yaml` maps the BOM template's columns under `bom_mapping:`.
`agni check` holds the BOM to the netlist with the four `bom-*` rules, and the BOM was written with
one disagreement of each kind.

## `properties-project/`, also off the ladder

[`properties-project/`](properties-project/) holds one synthetic board in three revisions, as
Telesis netlists. Rev 2 renames `PMIC_IO_1V8` to `BLAH_3V0` and moves it to 3.0 V. Rev 2b keeps the
name and swaps in a 3.0 V regulator. Mission #2409's exercise, `make -C exercises properties`, runs
over it.

## `can-transceiver-project/`, also off the ladder

[`can-transceiver-project/`](can-transceiver-project/) is one synthetic board with a dual CAN
transceiver whose pin table becomes datasheet pin claims, paired by channel. Its project overrides the
transceiver's STB pin with a pin assignment, and `pin-claims-agree` reports the override.

## Client examples, also off the ladder

These are scripts over the Python client (`clients/python`) rather than Go walkthroughs, because their
point is that agni answers and a short script lays the answers out.

- [`revision_audit.py`](../clients/python/examples/revision_audit.py) writes one workbook comparing
  the tutorial gateway's two revisions and auditing the newer one. It holds the diff, the audit
  tables, the project's review checklist, and the check run's findings, skipped rules and verdicts.
  [`revision_audit.yaml`](../clients/python/examples/revision_audit.yaml) asks for the audit tables,
  and one of them comes from the project's own library. Every judgement lives in that YAML, the
  project, or the engine, so the script is still near a hundred lines. Its summary of every tab is
  committed as [`revision_audit.summary.md`](../clients/python/examples/revision_audit.summary.md)
  and compared on every run. `make exercise-revision-audit` runs it.
- [`audit_workbook.py`](../clients/python/examples/audit_workbook.py) is the smaller one-design form.

## The extension modules, also off the ladder

[`extension/`](extension/) and [`extension-template/`](extension-template/) are Go modules that
extend the engine from outside, with their own format reader and rules, rather than narrated
walkthroughs. `extension` is the worked example and `extension-template` is the bare scaffold to
copy. The docsite page `docsite/content/build/extending.md` walks through both.

## `viewer-agent/`, also off the ladder

[`viewer-agent/`](viewer-agent/) is an agent rather than a walkthrough. It answers a question asked
in a viewer tab's Ask box, shows the answer in that tab, proposes a next step, and does the step the
reader accepts (`viewer_show_answer`, `viewer_propose`, agni issue 1907). Its thinking is scripted,
and its README shows the same loop with Claude Code.

## `embed-viewer/`, also off the ladder

[`embed-viewer/`](embed-viewer/) is a parent page that frames the viewer and drives it over
postMessage (`ViewerPageService`, agni issue 1152). It is plain HTML with no build step and no Go,
since the capability is the browser protocol rather than an engine call, and its test is
`web/browser/embed.spec.ts`, which serves it from a second origin. The docsite page
`docsite/content/build/embedding-the-viewer.md` walks through the protocol.

## Run one

```bash
cd read-and-stats
make run        # plain text, interactive
make demo       # TUI styled boxes
make runquiet   # non-interactive defaults (CI-safe)
make doc        # render the walkthrough to markdown
```

## Prerequisites

- Go 1.27.5+
- No network at run time, because the fixtures are embedded and demokit is a normal module
  dependency.
