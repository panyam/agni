# datasheet-resolve

A rail check reads a datasheet value nobody published. The corpus finds it in the part's datasheet,
and a person confirms it before the check judges the part (agni issue 1207).

## What it shows

- derive over TI's LM1117 doc-IR, with a recipe whose symbol rules name the VIN rows a TI table
  prints without a symbol.
- `dsservice.DerivingStore` answering `ResolvePartSpecs`. A derived row a rule cannot compare
  unattended comes back NEEDS_PERSON, with the datasheet named.
- `Engine.AskingSpecs`, which makes a model build ask for every symbol the catalog's rules declare.
- A review item that is blocked and names LM1117 and its datasheet, then fails on the 16 V rail once
  a person publishes the confirmed row.

## Run it

```bash
make run        # plain text, interactive
make demo       # TUI styled boxes
make runquiet   # non-interactive defaults (CI-safe)
make doc        # render the walkthrough to markdown
```

## How it is built

The narration lives in [`walkthrough.md`](walkthrough.md). `main.go` binds the three steps, and
`resolve.go` holds the engine calls. The doc-IR and the recipe are the datasheet module's test
fixtures, read in place from `../../datasheet/dsservice/testdata`. The doc-IR transcribes two
tables from TI's SNOS412Q, page 4. See [`../CONVENTIONS.md`](../CONVENTIONS.md) for the layout.
