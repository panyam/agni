---
title: "Asking through an LLM"
description: "Point Claude Code, or any MCP client, at agni, so a model asks a design questions and every answer comes back as rows you can check."
---

agni serves its analysis over the [Model Context Protocol](https://modelcontextprotocol.io), so a
coding agent such as Claude Code can ask a design questions for you. The model writes a question in
agni's [query language](../querying/), or calls a check, a trace or a diff. agni answers with rows,
the file each row came from, and a viewer link. A wrong question shows up as a wrong table, not as a
confident wrong sentence.

```mermaid
flowchart LR
    U["you ask"] --> M["the model"]
    M -->|"a query, check,<br/>trace or diff"| A["agni"]
    A -->|"the question asked,<br/>rows with their files,<br/>a viewer link"| M
    M --> R["the answer you check"]
```

## Connecting a client

Both ways in serve the same tools.

`agni serve --mcp` serves MCP over streamable HTTP at `/mcp`, beside the viewer, on the same mounts.
Claude Code connects by URL:

```sh
agni serve --mcp --mount tut=examples/tutorial-project
```

```sh
claude mcp add --transport http agni http://localhost:8080/mcp
```

`agni mcp` serves the same tools on stdin and stdout, for a client that starts the server itself. It
reads mounts as `serve` does, from `--mount` or the nearest `agni.yaml`:

```sh
claude mcp add agni -- agni mcp --mount tut=/path/to/examples/tutorial-project
```

- The HTTP endpoint accepts requests from a localhost origin only, so a page on another site can't
  drive a server on your machine.
- `--query-budget` caps the work of each question, as it does for the viewer.
- Both transports speak both MCP wires, the stateless 2026-07-28 wire and the older session wire
  that starts with `initialize`. The client picks. Every tool answers the same on both, and the
  server keeps nothing per session.
- `MCPKIT_STATELESS_MODE=legacy` or `=stateless` forces one wire, for debugging a client.

## What the model can call

The query tools come from [jaala](https://panyam.github.io/jaala/guide/mcp-server/), the Datalog
engine under agni. Each takes a `design` beside its own arguments.

| Tool | What it does |
|---|---|
| `schema` | lists every relation a question can call, with its signature, plus the design's project library |
| `look` | describes one relation |
| `values` | shows what one argument holds, so a model finds that a net is spelled `I2C_SDA`, not `SDA` |
| `query` | runs a question and answers its rows |
| `explain` | says where a question's work went, and which part matched nothing |

`query` takes user values in `bind`, by variable name, so a net name with a quote in it can't change
the question. A list in `bind` asks about each value, so "which of these three nets has no pull-up"
is one call. The text shows each row's
[witness tree](../querying/#see-how-a-row-was-derived-witnesses), cut at eight lines. The structured
content carries every tree whole.

agni adds the rest:

| Tool | What it does |
|---|---|
| `designs` | lists the designs a server answers about, by the name the other tools take (`tut/boards/gateway`), with each one's series |
| `check` | runs the [rule catalog](../checks-and-reports/) or the named rules, and answers the findings, a count per rule and outcome, and a link per failing verdict |
| `trace` | follows a signal from pin to pin through the series parts between them, and says where each net on the way can be probed |
| `diff` | compares two revisions, as [comparing revisions](../comparing-revisions/) describes, and links to the viewer's Compare |
| `design` | reads the IR, narrowed to the nets or parts asked about |
| `checklists`, `review` | list a design's review checklists and score one, saving nothing |
| `query_set` | runs one of the project's saved query sets |

`check` refuses an unknown rule name and suggests the closest ones, rather than answering a clean
run. The catalogs and designs are also resources, `agni://relations`, `agni://library`,
`agni://rules` and `agni://designs`.

## What an answer carries

1. The design and the question that produced the answer, so you see what was asked.
2. The rows, as a table with a provenance column naming each row's file. `--format csv` writes the
   same table.
3. A link that opens the answer in the viewer.

The structured content carries the same tables and the full wire message, for a client that renders
them itself.

`agni mcp` has no viewer, so it links only when `--server` names a running `agni serve` with the same
mount names. Otherwise each answer says why it has no link.

The reply's label says what its link promises:

- A `check` link names a verdict, so it runs that rule on arrival and opens on the finding.
- A `query` link carries the question, so it runs again in the Query panel. A one-row answer is
  drawn. A longer one draws nothing until you click a cell, and its label reads
  `re-run in the Query panel`.

[Taking a view out of the tool](../querying/#taking-a-view-out-of-the-tool) has the detail.

Beside each link, the structured content carries `page` (agni issue 1155). `page` is a call that does
the same thing to a viewer the host already has open. A host that frames the viewer, as an MCP app
host does, sends `page` over postMessage instead of opening a tab. A failing verdict in a `check`
answer looks like this:

```json
{
  "verdict": "demo-rule:(net:NET_A)",
  "rule": "demo-rule",
  "subjects": ["net:NET_A"],
  "link": "http://127.0.0.1:8080/designs/demo/demo-board.kicad_sch/view?verdict=demo-rule%3A%28net%3ANET_A%29&rule=demo-rule&subject=net%3ANET_A",
  "page": { "method": "LocateVerdict", "body": { "id": "demo-rule:(net:NET_A)", "rule": "demo-rule", "subjects": ["net:NET_A"] } }
}
```

A trace, query or diff link comes with `ApplyLocation`, which carries the link itself.
[Driving an embedded viewer](../../build/embedding-the-viewer/) says how a host sends either.

A question agni can't answer, such as an unknown relation, a missing pin or one past the budget,
comes back as a tool error, often with the fix. A missing pin is a different answer from two real
pins with no route between them, as in `agni trace`.

## Moving a viewer tab you have open

Following a link opens a new tab. With `agni serve --mcp --viewer-rooms`, the model can also move a
tab you already have open.

1. Turn on "Let agents drive this tab" beside the sheet tabs, in each tab you want driven. It is off
   in every new tab, and a tab with it off is never moved.
2. The model calls `viewer_show_sheet`, `viewer_locate_verdict`, `viewer_select_finding`,
   `viewer_locate_entity`, `viewer_apply_location` and `viewer_get_location` on it.

Each call names the design, so the model moves a tab on the design you are asking about. With two
tabs on one design it moves the one you looked at last, or one it names from `list_pages`.
[Questions, links and the live page](../../architecture/viewer-control/#an-agent-moving-an-open-tab)
says how it works.

The other direction works too:

```mermaid
sequenceDiagram
    participant T as a viewer tab, switch on
    participant A as agni
    participant M as the model
    M->>A: next_request(design)
    T->>A: you type in the Ask box
    A-->>M: the question, the sheet, the selection
    M->>A: viewer_show_answer or viewer_propose
    A->>T: the answer, with a button per net or part
    T->>A: Accept or Dismiss
    A-->>M: page.proposal_answered, through next_request
```

- `next_request` waits up to two minutes for the next question or selection. "Wait for my question in
  the viewer" is a fair thing to tell the model.
- A tab with its switch off sends nothing, whatever you type.
- `viewer_show_answer` puts the model's words under the Ask box. Click a net's or part's button to
  highlight it.
- `viewer_propose` offers a next step with Accept and Dismiss. The model does the step, or doesn't.
- `examples/viewer-agent` shows the whole round with a scripted agent.

In Claude Code a question can arrive as a turn of its own. mcpkit's `rooms-channel` is a channel
server that pushes each question from a tab into the session. Install it and register it next to
agni in `.mcp.json`:

```bash
go install github.com/panyam/mcpkit/experimental/integrations/roomsevents/cmd/rooms-channel@latest
```

```json
{
  "mcpServers": {
    "rooms": { "command": "rooms-channel", "args": ["-bridge", "http://localhost:8080/mcp"] }
  }
}
```

Channels are a Claude Code research preview, so start the session interactively with
`claude --dangerously-load-development-channels server:rooms`. Ask the model to attach to the design
you have open. A question you type in a tab then shows up in the session, fenced as text from the
page, and the model answers through the tab's tools.

## Skills for your coding agent

A skill holds written instructions, and a coding agent follows them to walk you through a task with
the `agni` CLI. `verify-lexicon` checks that agni reads your board's names the way you meant them
(see [naming conventions](../naming-conventions/)). A skill needs only `agni` on your PATH.

In Claude Code, add this repository as a plugin marketplace and install the `agni` plugin. Later
skills arrive when the plugin updates.

```
claude plugin marketplace add panyam/agni
claude plugin install agni@agni
```

For Cursor, GitHub Copilot or another agent, the GitHub CLI (2.90 or later) installs one skill from
the latest release into the agent's folder. Name `github-copilot` or `claude-code` in place of
`cursor`. Leave out the user scope to install into the current project.

```
gh skill install panyam/agni verify-lexicon --agent cursor --scope user
```

A Cursor team can also import this repository as a team marketplace, from **Customize**, **From
GitHub Repository**. That installs the same `agni` plugin.

## Connecting to a shared server

A server that signs people in, `agni serve --mcp --auth tokens`, signs MCP clients in too (agni
issues 2271 and 2272). Give the client the URL alone:

```sh
claude mcp add --transport http agni https://agni.example.com/mcp
```

```mermaid
sequenceDiagram
    participant C as the MCP client
    participant S as agni serve
    participant B as your browser
    C->>S: a call to /mcp
    S-->>C: refused, see /.well-known/oauth-protected-resource/mcp
    C->>S: registers itself
    C->>B: opens the server's sign-in page
    B->>S: Entra, GitHub or a local account, then approve the client by name
    S-->>C: a token for /mcp alone
```

A client that registers itself, such as Claude Code or Cursor, needs no app registration. The
sign-in page is the viewer's.

- The tools answer as you. A design your grants don't open is left out of `designs` and refused by
  name, as in the viewer. A grant on a group, such as `--grant github://acme/board=oidc:group:hw`,
  counts the groups you were in at your last sign-in.
- `designs` names a stored design as `designs/<id>`, and the other tools take that name. They read
  it with its project and prepared parts, as the viewer does. A link opens the viewer at the
  server's public URL.
- An access token lasts 15 minutes, and the client refreshes it. A sign-in lasts 30 days, and a
  refresh doesn't move that deadline. A refresh token used twice ends the sign-in, since only a
  stolen copy is used twice.
- A client signs itself out at `/oauth/revoke`, which the server's metadata names. It sends its
  `client_id` alone, since a self-registered client has no secret.
- The tokens are signed under a key from `--diagnostics-key-file`, so every replica given one file
  takes them. Without the file a restart sends each client back to sign in.
- A token from `agni token create` still works, sent as `Authorization: Bearer <token>`.

An operator ends a person's access with `agni token revoke --person oidc:ada@example.com --store
<the server's store>`. Their tokens and every MCP client's access stop at once, on every replica.
`agni token ls --person` lists what they hold, MCP clients included.

On a private network, `--mcp-auth none` serves `/mcp` with no sign-in (agni issue 2273).

- It needs `--trusted-network` naming who may call, such as `--trusted-network 10.0.0.0/8`, unless
  the server listens on localhost alone.
- A call from elsewhere gets 403. A server that would answer every address refuses to start.
- With `--auth` on, the viewer still signs people in. Every MCP call acts as `mcp:open`, and a grant
  names it to open a source, as in `--grant github://acme/board=mcp:open`.

## What it doesn't do

agni hosts no model, so the client brings its own. Nothing about a design leaves the machine except
through the client you pointed at it. A model that never calls the tools can still make things up,
so look for the question above each answer and the link below it.

## Checking that it works

`make exercise-mcp-ask` asks five questions through an MCP client, as a model would:

1. missing pull-ups,
2. what a bus line connects to, and whether it is protected,
3. rails with no test point,
4. what changed between two revisions,
5. a trace from a pin to a connector.

Each reply has to state its question, carry viewer links, match the CLI's rows, and hold the rows
known to be in the design. The questions live in `examples/ask-over-mcp/exercise/`, one file per
board. `WALK_DESIGN=gateway` runs the tutorial board instead of the Jetson baseboard. It asks on both
wires, with a report for each.
