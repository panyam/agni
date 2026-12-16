---
title: "Calling agni from another language"
description: "Use the typed Python client, over the CLI or a running server, and what the same contract offers any other language."
---

A program outside Go runs the `agni` binary and reads what it prints, or posts to a running
`agni serve`. Both speak one contract, typed by the protos under `protos/agni/v1`. Every command's
`--format json` is the protojson of the message its rpc returns (C31). The Python client under
`clients/python` keeps those types, and the last section covers any other language.

{{ includeFile "figures/build-other-languages-transports.svg" }}

## The Python client

The package is `agni`, and its only runtime dependency is `protobuf`. `make proto-py` regenerates
its message classes under `agni.v1`, and `make proto-check` fails the gate when they are stale.

PyPI carries it as `agni-eda` for every release after v0.3.11, because PyPI's `agni` is an unrelated
project. The import is still `agni`. Install the version that matches your `agni` binary or server.

```sh
pip install 'agni-eda[xlsx]==X.Y.Z'
```

Between releases, install a commit or a branch from GitHub, or an editable install in a checkout.

```sh
pip install 'agni-eda[xlsx] @ git+https://github.com/panyam/agni@main#subdirectory=clients/python'
pip install -e 'clients/python[xlsx]'
```

The client does not carry the engine. `ConnectTransport` needs a running `agni serve`, such as the
`ghcr.io/panyam/agni` image. `CliTransport` needs an `agni` binary, from `go install
github.com/panyam/agni/cmd/agni@vX.Y.Z` or `make install`.

A `Client` wraps a transport, and each method takes and returns the rpc's own messages:

```python
from agni import Client, CliTransport, ConnectTransport, rows_as_dicts

cli = Client(CliTransport("agni", mounts={"tut": "examples/tutorial-project"}))
srv = Client(ConnectTransport("http://127.0.0.1:8080"))

snap = cli.ingest("mount://tut/boards/gateway")
answer = cli.run_query(snapshot=snap, query='component.class(?c, "resistor") => ?c')
for row in rows_as_dicts(answer):
    print(row["c"])
cli.delete_snapshot(snap)
```

`ingest` takes the design's `mount://` URI and optionally `board_uri`, `as_named`,
`flatten_hierarchy` or a library `overlay`. It returns a snapshot, and every later question names it
(agni issue 1061).

- A server resolves tiers and config at ingest and holds the snapshot until a delete, an eviction or
  a restart.
- The client keeps each snapshot's definition. If the server lost the snapshot, or its files changed,
  the client ingests or updates it and retries once, as the viewer does (agni issue 1067).
- `CliTransport` only records the definition, since each command reads the design itself. It turns
  its `mounts` into `--mount` flags, and a server needs the same mounts:

```sh
agni serve --mount tut=examples/tutorial-project
```

`Client.call(service, method, ...)` reaches every rpc by name. The named methods, such as
`check_design` and `run_query`, are the same calls with type hints. `agni.bindings` binds a query's
variables and types each value, so a `str` binds text and an `int` or `float` a number:

```python
client.run_query(snapshot=snap, query="component.net(?ref, ?net) => ?net",
                 bindings=agni.bindings({"ref": "U1"}))
```

The value needs no escaping. Over the CLI the bindings travel as `--bind`, and a set's as the set
file's `bind:` maps.

### Reading the design itself

A script can read the IR directly, to prototype an analysis before it becomes a library relation or
a rule. `get_summary` returns the parts of the IR a `read_mask` asks for:

```python
d = client.get_summary(snapshot=snap,
                       read_mask={"paths": ["design.nets", "design.components.mpn"]},
                       nets=["PMIC_EN"]).design
for net in d.nets:
    print(net.name, [f"{c.component_ref}.{c.pin_ref}" for c in net.connections])
```

Unmasked, it returns the summary alone, because a large board's IR runs to megabytes. `nets` and
`ref_des` narrow the entities. Over the CLI the request runs `agni stats --format json --mask ...`:

{{ agniRun "content/guide/runs/stats-ir.yaml" }}

## Choosing a transport

| | CLI transport | Connect transport |
|---|---|---|
| Needs | one `agni` binary | a running `agni serve`, which needs no web dir for the API |
| Reads the design | on every call, the slow part on a large board | once, at ingest |
| Encoding | protojson on stdout | binary protobuf by default, JSON with `ConnectTransport(url, binary=False)` |
| Covers | the rpcs in the table below | every rpc |

Binary is the default. A 9,323-row query answer is 8.3 MB and decodes in 4 ms, against 15.5 MB and
0.43 s as JSON. `run_queries` asks many queries in one call, so an audit costs one read either way.

A query answer lists each entity once, in `entities`, and each citation once, in `sources`. Rows
point into both through `cell_entity` and `cite_index` (agni issue 916). A script that draws nothing
passes `omit_locations=True`, or `--omit-locations` on the CLI. The answer then drops each entity's
sheets, and the engine skips loading the drawing.

`CLI_COMMANDS` in `clients/python/src/agni/transport.py` maps each rpc to its command:

| rpc | command |
|---|---|
| `CheckService/CheckDesign` | `check --verdicts --format json`, which prints the whole response, verdicts included |
| `CheckService/GetCheckReport` | `check --format report` |
| `QueryService/RunQuery` | `query --format json` |
| `QueryService/RunQueries` | `query --set - --format json`, the set sent on stdin |
| `ReviewService/CreateReview` | `review`, the manifest sent on stdin |
| `ReviewService/ListChecklists` | `checklists --format json` |
| `DiffService/DiffDesigns` | `diff --format json` |
| `TableService/Tabulate` | `tabulate -`, the request sent on stdin |
| `DesignViewService/GetSummary` | `stats --format json` |
| `DesignViewService/TraceDesign` | `trace --format json` |
| `DesignViewService/GetLayoutReport` | `render --report --report-format json` |

The CLI transport has these limits.

- Any other rpc raises `CliUnsupported`. So does a request field with no flag on the command.
- Of an `overlay`, the CLI sends only the library, `library_modules` and `library_docs`. It writes
  them to a temporary directory and passes it as `--lib` (agni issue 788).
- `validate` and `params` print a wire message with no rpc behind it, and `CliTransport.run` reads
  them. `intake` is C31's declared exception and has no wire message.
- `create_review` answers an unnamed `Review`, because the CLI stores nothing (agni issue 734).
  Getting, listing and deleting stored reviews need a server.

To run a project's own checklist, call `list_checklists(snapshot=…)`. It returns the project's
declared checklists, inherited ones included, and the first is the project's default. Send one
checklist's `manifest` to `create_review` (agni issue 859).

### When a request fails

A failed rpc answers with a Connect error, a `code`, a `message` and a list of `details`.

- A `RunQuery` whose query does not parse fails with `invalid_argument`. Its one detail is an
  `agni.v1.webapi.TextPosition`. `offset` counts bytes, and `line` and `column` count from 1, the
  column in characters.
- A `RunQueries` answer does not fail for one bad query. That query's `NamedQueryResult` carries
  `error`, and `error_at` when it did not parse. The rest of the set answers.
- The CLI under `--format json` writes the same Connect error to stdout or to `-o`'s file. It still
  exits non-zero with the text on stderr. A bad flag makes no request, so it prints text alone.

The [CLI reference](../../guide/cli-reference/) shows an example, and CONSTRAINTS C31 is the rule.

## Where the two transports differ today

`clients/python/tests/test_cross_transport.py` checks C31 from outside Go. It declares each known
difference field by field, and a declaration fails once its difference goes away. One is declared.
`CreateReview` over the CLI has an empty `name`, because the CLI stores nothing. The test also clears
`results.meta.created_at` on both sides, since two runs differ in it.

## Tables and workbooks

{{ includeFile "figures/build-other-languages-tables.svg" }}

Call `client.tabulate(check=…)`, or pass `query=…`, `query_set=…`, `diff=…` or `review=…`.

| Answer | Tables |
|---|---|
| A check | `findings`, plus `verdicts` and a per-rule `verdicts_by_rule` when the response carries verdicts |
| A diff | one `diff` table, a row per change, with `change_class` naming its kind |
| A review | `review`, one row per item in checklist order, and a one-row `review_summary` |

`order_by` sorts the tables by each column's type, as in `["rule", "-subject"]`, so a net or part
column puts `R2` before `R10`. `column_types` sets a column's type when the projection could not type
it, such as a query's count.

`table_sheets(response, {"findings": "Findings"})` names each table as a sheet, and
`tables_to_xlsx(path, sheets)` writes them with the `xlsx` extra. A leading `=` is kept as text, because a
cell holds a name off a design file. For tab colours or highlights, reopen the file with openpyxl.

- `clients/python/examples/audit_workbook.py` writes a five-sheet audit of the tutorial board.
- `clients/python/examples/revision_audit.py` is the full form. It puts two revisions in one workbook
  and reads the audit questions from `revision_audit.yaml`. A committed summary records every tab,
  and the client's tests compare against it on each run (agni issue 823).

A workbook's layout belongs to whoever reads it, so the engine has no xlsx writer.

## Another language

Any language with a protobuf runtime can do what the Python client does:

1. Generate message classes from `protos/agni/v1` with that language's protoc plugin. Pin the plugin
   by version, as `clients/python/buf.gen.py.yaml` does.
2. Read a response with the runtime's protojson parser. The CLI's stdout and the server's response
   body are both protojson of the same message.
3. Post to a server with `Content-Type: application/json`. The Connect protocol's unary form needs no
   Connect library.

`agni serve` also answers gRPC on the same port, over cleartext HTTP/2 (agni issue 1626). So a
language with a gRPC library can generate service stubs and call the server with them. A failed rpc's
details arrive in the gRPC status's details. `clients/` holds TypeScript, Rust, Java and C++ clients
beside the Python one.

A generated client committed to this repo belongs in `proto-check`, as the Go, TypeScript, Python,
Java and Rust halves are. The gate then fails on a proto change that forgets it.
