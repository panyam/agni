# datasheet

This file covers the datasheet tooling, the workbench's drafts, the corpus index, and how the engine reaches a corpus.

- **`datasheet/` is a Go module of its own**, `github.com/panyam/agni/datasheet` (agni 744). It holds `doc`, `derive`, `docindex`, `candidate`, the transport-neutral `dsservice`, `dsserver`, which codes its errors for Connect, and the `agnids` binary in `datasheet/cmd/agnids`. It depends on the root and never the reverse (C34, C18). Its tests run in `make datasheet-test`, since `go test ./...` from the root never reaches a nested module.

## Tooling

- `make setup` builds the docling venv for the datasheet tooling. Then `make pdf2doc`, `make pdf2doc-all`, `make datasheets-status` and `make dsserve` work over `DATASHEET_DIR`. `make pdf2doc PAGES=591-591` decomposes a page range. `make -C exercises datasheets` needs the venv too.
- The tools live in `datasheet/tools/`, so those targets `cd datasheet` first.
- The venv is found by lookup, first a repo-local `.venv` and then the parent directory's. Worktrees sharing a root share one env, so each does not carry gigabytes of torch.

## Reading a spec

- **`agni params <mpn>` prints the RECORD that a query answer cannot reach.** It needs no design, because a spec library is not one.
- The datalog relations carry what a query can BIND. `agni params` reads the rest off the `PartSpec`. That covers the conditions a value holds under, the pin bindings, the full provenance and the verification state.
- `--datasheets <dir>` names a corpus. `--design <path>` lets a design's PROJECT supply one, layered over `--datasheets` per MPN through `Overlay.SpecsOver`. `--format json` emits the bare `PartSpec`.
- **Staleness is decided on the content hash and NEVER on the printed revision.** Say someone verified a parameter, and the corpus then moved to a later revision. The parameter reports `stale` and names BOTH revisions, and the two strings are for the reader. `DECISIONS.md` records this under "A document revision is recorded for the reader, and never compared".

## Drafts and publishing

- **A workbench draft is a DRAFT that no check reads.** It is saved unvalidated on purpose, keyed by MPN and its maker and citing its datasheets, at `<corpus>/drafts/<MPN>.<maker key>.draft.json` under `agnids serve --corpus`, or `<MPN>.draft.json` for one naming no maker (agni 2503).
- `PublishDraft` or `agnids publish <mpn> --corpus <dir>` validates a draft into `<mpn>.textproto` (agni 749). It refuses a draft naming no manufacturer, and a draft with no maker yet takes the first one a save names, in place (agni 2633).
- **A refused publish answers 200 with a `reason`**, so a script reads the answer, never the status (`deploy/team/seed.sh`, agni 2502).
- **The listing's contract is rows.** `PutListing` takes `Datasheet` rows, and `folder.IndexListing` keeps them as `index.yaml`, the corpus tooling's file (agni 2516). `agnids params listing` turns that file into rows. Code a command calls bridges YAML through `structpb`, never `encoding/json` (C31's `TestNoCommandCallsAHandRolledEncoderInAnotherPackage`).
- **Never read drafts in `LoadSet`.** A half-finished transcription would fail the whole all-or-nothing load.
- **agnids never writes into a mount.** A PDF's doc-IR and annotations go in the corpus at `derived/<sha256 of the PDF>/` (`osderived.go`, agni 1734), a folder or a bucket (agni 2516). pdf2doc writes into a temp folder, and the doc-IR is copied in once it validates. One written beside the PDF by `make pdf2doc` is still read when the store has none. Nothing under the corpus may end in `.textproto` unless it is a PartSpec, since `folder.LoadSet` reads every one, so the stored doc-IR is `doc.txtpb`.
- **agnids reads `agni serve`'s runtime mounts** from `--store` and `--uploads` through a read-only `mountset.Table` over goapplib's mounts registry, and never makes one (agni 1735, 1759). Every adapter resolves through the table, never a `[]mounts.Mount` taken at startup.
- **A PR does not build the agnids image** (`images-agnids.yml` runs on a published release, agni 1741). A PR that changes `Dockerfile.agnids` or the pdf2doc locks starts it by hand with `gh workflow run images-agnids.yml --ref <branch>`, which builds both architectures and runs `hack/image_smoke.sh` with the real docling.
- The workbench saves nothing until an MPN is confirmed.
- **`/datasheets/resolve/<mpn>/<symbol>` opens a part's listed document with its Candidates panel** (agni 261). Accept verifies the row as the person's and keeps the proposer's `method`. `web/browser/datasheet-resolve.spec.ts` walks it over LM1117 and builds its own agnids.
- `?page=N` on a resolve URL opens the document at that page, and the viewer's parts panel writes one per citation (agni 1212). `GetDerivation` reruns derive per call for the workbench's gap list and stores nothing.
- **`DatasheetService` embeds no Unimplemented handler**, so a new rpc's generated Go and its implementation ship in one commit, or the module does not build.
- **Publishing and the corpus index belong to the datasheet service** (`datasheet/corpus`). Publishing writes `corpus.index.json` (MPN, file, hash, a generation) beside the specs.
- `agnids index [--check]` rebuilds or verifies the index, and `agnids serve --corpus` refreshes it at start.
- All of them build from `folder.LoadCorpus`. `LoadSet` makes the same walk, so the index and every eager load agree.
- The files are the source of truth, and no check reads the index.

## A shared corpus

- **The engine reaches a SHARED corpus only through the contract's `PartSpecService`** (`protos/agni/v1/param/service.proto`).
- **A corpus is a folder or a bucket prefix**, opened through `storeurl.OpenCorpus` (agni 2481). The workbench writes it with guarded puts. `agnids params serve <url>` is the read side the chart runs as pods, from the datasheet image, and `agnids serve --corpus` still answers reads for one machine. The datasheet service is agnids, read and write, and agni is only its client: it starts `agnids params serve` over a project's `file://` folder and reads that too (agni 2523). `agni --datasheets` reads either through `param.Remote`.
- `Lookup` returns no error, so a remote provider is a `param.Prefetcher`. `service.BuildModel` fetches the design's MPNs through `Prefetch`, and an unreachable corpus then returns `ErrUnavailable` rather than reading every part as unseeded.
- A new model-building path that skips `Prefetch` gets no datasheet tier.
- **`agnids serve --store` with no `--corpus` keeps the corpus as records** (`datasheet/corpusdb`, agni 2537). `agnids corpus import` and `export` move it to and from a folder, and `serve --import-corpus` loads one once at start. The chart keeps it there when `store` is Postgres or Datastore. A publish moves the generation twice, as `architecture/datasheet-layer.md` says.

## Pushed datasheets

- **A datasheet is a record in `--store`, a record per page naming its part, and its PDF in `--uploads`** (agni 2577). `agnids datasheets create` makes it from the PDF's hash and page count (`datasheet/pdfpages`, no pdf2doc). `agnids push <url> <pdf> --pages A-B` runs `upload.Uploader` and never creates. `architecture/datasheet-layer.md` has the design.
- Each page is its own record and its own `blobrefs` record, so pushes of disjoint ranges never write the same key. A page with another part keeps the first. agni serve's sweeps read `blobrefs` only, so the root never reads a datasheet record (C34).
- The datasheet record is `{id}/datasheet` and pages `{id}/pages/{n}` under the `datasheets` kind. A file store can't hold a record and a folder of one name.
- A corpus's `derived/<sha>/doc.txtpb` still comes before a pushed datasheet's pages, so the workbench's Extract reads as before.
