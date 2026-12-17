# keep-a-design

Keep designs on a server: store two revisions of a board as designs of one series, group them in a
project with a design from a mounted folder, and see what a mounted folder will not let you change
(agni issues 1694, 1696). The walkthrough form of `agni serve --store --uploads` and the `DesignService` and
`ProjectService` calls a client makes against it.

## What it shows

- A design is named `designs/{design}`, holds artifacts such as a netlist or a board, and is tied to no project.
- A client sends a manifest of hashes first, and only the contents the server asks for.
- Revisions of one board are designs of one series, numbered @1, @2 as the server keeps them, each after the one before.
- A project is a list of design names, from any store, and deleting it deletes no design.
- A design in a mounted folder is read-only.
- A lexicon, `lexicons/{lexicon}`, keeps the house's rail names, one of the kinds a read builds the model under. A change to it goes through a draft, and its hash moves when the draft is committed. A rule set, `rulesets/{rule_set}`, keeps what to check a design for.
- A design names its lexicon in its read config. A report checks the design under its read config and rule sets, and says later when the design's files changed since.
- A rule set linked to a project folder moves when the folder changes, as a design linked to one does.
- The same records can sit in one sqlite file, `--store sqlite://`, in place of a folder, and in postgres or Datastore the same way (agni issue 1733).

## Run it

```bash
make run        # plain text, interactive
make demo       # TUI styled boxes
make runquiet   # non-interactive defaults (CI-safe)
make doc        # render the walkthrough to markdown
```

## How it is built

The narration lives in [`walkthrough.md`](walkthrough.md). [`tour.go`](tour.go) builds the services
the way `agni serve --store --uploads` does (`cmd/agni/storeservices.go`), over a temporary folder and the
bundled [`../common/boards/demo-project`](../common/boards/demo-project) mounted read-only.
[`main.go`](main.go) binds the ten steps. [`tour_test.go`](tour_test.go) runs the same calls and
checks their answers.
