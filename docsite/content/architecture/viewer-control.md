---
title: "Questions, links and the live page"
description: "How agni answers a question, how an answer points at the viewer, and how something outside the viewer moves a page that is already open."
---

Three things in agni look alike from outside and work differently. The engine answers a question. A
link in the answer is only an address. Something beside an open page can move it without a reload.
This page says which layer a feature belongs in. A feature built in the wrong layer works on the
machine it was built on and nowhere else.

## The three layers

{{ includeFile "figures/viewer-control-layers.svg" }}

| Layer | What it is | Who answers | Where its state lives |
|---|---|---|---|
| Questions | `CheckService`, `QueryService`, `DesignViewService` and the rest, and the MCP tools over them | `agni serve`, `agni mcp`, or the browser engine | snapshots on the host that ingested them, nothing per caller |
| Addresses | a viewer URL, which `router.ts` reads as a `ViewerLocation` | nobody, it is text | in the link itself |
| The live page | `ViewerPageService` (`protos/agni/v1/viewer/page.proto`) | the open viewer page | in that page, for as long as it is open |

A question never moves a page, and a page call never computes an answer the engine owns. The MCP
server holds no viewer state. It answers about snapshots and hands back links, and the reader owns
the page each link opens (agni issue 1153).

## From an answer to an address

Every surface mints links through the same builders in `core/report`, so a link from
`agni check --server`, an MCP answer or a saved report opens the same view.

| Builder | Location fields it sets | The page call that does the same |
|---|---|---|
| `VerdictURL` | `verdict`, `hash`, `rule`, `subjects` | `LocateVerdict {id, rule, subjects}` |
| `TraceURL` | `trace`, `traceHops` | `ApplyLocation {url}` |
| `QueryURL` | `query`, `title`, `binds` | `ApplyLocation {url}` |
| `QuerySetURL` | `set`, `q` | `ApplyLocation {url}` |
| `DiffURL` | `against`, `renameApprox` (on the older revision's address) | `ApplyLocation {url}` |

- `ApplyLocation {url}` parses the link as the page parses its own address, so no link is spelled
  twice.
- The MCP tools put the page call beside each link as `page` (agni issue 1155).
- `LocateVerdict` carries hints, so a page that has not run the rule can ask about one subject.

## Moving a page that is open

`pageservice.ts` answers `ViewerPageService` in the page. It dispatches a method name and a
protojson body. A carrier only brings that pair, so a call behaves the same on every carrier.

| Carrier | Who is calling | Taken from |
|---|---|---|
| postMessage, `embed.ts` | a parent page framing the viewer | the viewer's own origin, and each `agni serve --embed-origin` |
| postMessage, `core/report/viewerlink.js` | a saved check or checklist report | any origin, for `ApplyLocation {url}` alone |
| a design's relay room, `viewerroom.ts` | an agent on `/mcp`, through the room bridge | a tab whose reader turned on "Let agents drive this tab", under `agni serve --mcp --viewer-rooms` (agni issue 1154) |

A report opened from disk has an opaque origin that no server can name. Its links target the window
named `agni-viewer`, so a click with scripts off loads the link there anyway.

{{ includeFile "figures/viewer-control-report-link.svg" }}

- From any origin the page takes `ApplyLocation` with a link and nothing else. That grants what
  loading the link grants, and the reply says only whether it worked.
- Every other call, and every reply carrying the page's location, is limited to the origins the
  server named.
- A report never depends on its script, and a report with no links carries none. It reads the same
  emailed, committed or opened with scripts off (`core/report/html.go`).

A page call opens the same place as a click and a link. `sheetToOpen` in `viewer.ts` picks the sheet
for a finding, a review finding and a verdict, and a verdict carries its sheets (`Verdict.sheets`).
`web/src/navparity.test.ts` runs all three on one verdict and names any that opens elsewhere.
[Working in the web client](../web-client/) has the presenter side.

## An agent moving an open tab

MCP lets a client call a server, so an agent cannot call a page. Under
`agni serve --mcp --viewer-rooms` both connect to a relay (agni issue 1154). The server embeds a
massrelay relay at `/relay/` and mcpkit's room bridge beside `/mcp` (`internal/viewerrooms`).

{{ includeFile "figures/viewer-control-rooms.svg" }}

A tab offers every `ViewerPageService` method in its design's room as a tool. The bridge serves them
as `viewer_get_location`, `viewer_show_sheet`, `viewer_locate_verdict` and the rest.
`pageservice.ts` answers each call as it answers postMessage.

- **Joining.** `ViewerRoomService.JoinViewerRoom` gives a tab its room and a relay token. The token
  admits it to one room. The server signs tokens with a key made at start, so a restart turns away a
  page that has not joined yet. `syncUrl` moves the tab when the page opens another design in place.
- **Room names.** The room resolves as a report's links do (`linkMountPath`, C32), so a tab on a
  design's folder and one on its entry share a room. A stored design's tab joins its uploaded entry's
  room, `uploads/<id>/<hash>/...`. An agent names `designs/<id>` or `designs/<id>@<rev>`, and the room
  resolves it to that entry, so the agent never learns the hash (agni issue 2586).
- **Routing.** Every call names its design, and `rooms.WithRoomOf` maps it to the room. A call goes
  to the tab `page` names (`list_pages` lists them), or else to the reader's most recent tab.
- **The switch.** A call reaches only a tab whose reader turned on "Let agents drive this tab". It is
  per tab, off by default, and kept in session storage, so a reload keeps it and a new tab starts off.
- **Only the bridge.** `JoinViewerRoom` names the bridge's relay subject. The tab passes it to
  `trustBridges` and ignores every other peer (agni issue 1173). No signed token carries that
  subject, so a page with a genuine room token cannot skip the bridge's check of the switch.

The bridge declares the ten tools up front (`rooms.WithPageTools`). `tools/list` answers the same for
every caller, so the bridge serves the stateless 2026-07-28 MCP wire as well as the session one.

- Go builds the declaration from the service descriptor (`internal/viewerrooms/tools.go`), and the
  tab builds its own from protobuf-es (`web/src/toolschema.ts`). Both walks are held to
  `internal/viewerrooms/testdata/viewer_tools.json`, which follows mcpkit#1609.
- Both walks read `GetLocation`'s read-only hint from its `NO_SIDE_EFFECTS` mark in the proto.
- The bridge refuses a tab's tool whose schema differs by a byte, as between builds. The tab hears
  `notifications/rooms/tool_refused` and names the tool beside its switch (`onToolRefused`, mcpkit
  v0.8.13).

## Sheet views beside the canvas

A reader opens a sheet view from the Sheets panel, such as the board beside the schematic (agni
issue 1326). A parent page or an agent can do the same (agni issue 1370). The canvas keeps its own
sheet throughout.

| Call | Does |
|---|---|
| `OpenSheetView` | opens a view on a sheet and answers its id |
| `ShowSheet` with `view` | moves that view to another sheet |
| `CloseSheetView` | closes it |
| `GetLocation` | lists the open views, each with the renderer that drew it |

- `OpenSheetView` takes a `renderer`, `svg` or `webgl`. With none, a board view opens in WebGL when
  the canvas draws in WebGL or the GPU is hardware (agni issue 1536). Any other view takes the
  canvas's renderer (agni issue 1368). With no WebGL2 a WebGL view draws in SVG and says `svg`.
- A view is not part of `ViewerLocation`. A link names one sheet, and a view dies with its page.
- The id is `sheetview-<n>`, numbered from 1 per page and never reused, so a closed view's id is
  refused and never reaches another view.
- `SheetViews` in `sheetviews.ts` holds the views. `pageApi` reaches them through the
  `SheetViewsHost` port, so a page with no dock lists none and refuses to open one.

## A tab asking an agent

The same room carries events the other way (agni issue 1173). The bridge buffers them per room
(`rooms.WithEventFallbacks`) and hands them only to agents the tab agreed to.

| Event | Sent when | Carries |
|---|---|---|
| `room.ask` | the reader sends a question from the Ask box | the text, the tab's `GetLocation` answer, the selection |
| `page.selection_changed` | the Properties panel's focus changes | the selection and its `view`, a sheet view's id or `canvas` (agni issue 1370) |
| `page.proposal_answered` | the reader accepts or dismisses a proposal | the proposal id, `accepted` or `dismissed`, the action |

An agent waits with `next_request` on either wire, or subscribes to `rooms://events/{room}` on the
session wire. `WithRoomOf` declares `design` as its room argument, so `next_request`, `list_pages`,
`attach` and `pair` take a design as the page tools do, through `ViewerRoomService.Room`
(mcpkit#1633).

<details>
<summary>The events over SEP-3415, and the rooms-channel front end</summary>

`viewerrooms.Rooms.Register` also serves the events as SEP-3415 events through mcpkit's
`roomsevents`, as `room.ask`, `page.selection_changed` and `page.event`, each taking the room as its
`resource` argument. A session may subscribe only while it is attached to that room, and it hears
only the tabs that agreed to it, the same rule as `next_request`. Attachment lasts as long as an MCP
session, so the events need the session wire. A signed-in caller's events act for the caller, and on
a server that signs nobody in they act for the local subject
(`events.Config.UnsafeAnonymousPrincipal`).

`rooms-channel` builds on these events to put a reader's question in front of a Claude Code session
as a turn. `TestARoomsChannelHearsATabsQuestion` runs that front end over a pipe against agni's
`/mcp`, attaching by `design` as an agent does and by `resource`. Attaching by design names no room,
so the front end watches the room named in `attach`'s answer. mcpkit's front end does that from
v0.8.13 (mcpkit#1640).

</details>

## An agent answering in the tab

ada asks "what parts are on this board?" in her tab's Ask box. Her agent queries the design and
calls `viewer_show_answer` with its words and the parts. The answer shows under the Ask box, with a
button per part that highlights it. The agent then calls `viewer_propose` with "Highlight R1 on the
canvas", and ada sees a card with Accept and Dismiss (agni issue 1907).

- `ShowAnswer` and `Propose` are `ViewerPageService` methods, so their tools come from the proto. The
  page shows the words as text, never markup. It refuses more than 2,000 characters of answer, 500
  of action, or 20 entities.
- `Propose` returns a proposal id at once, since a call that waited on a person would hit the
  bridge's timeout. ada's click comes back as `page.proposal_answered`. Accepting does nothing on
  the page, and the agent does the step.
- The bridge and the tab both declare `page.proposal_answered` (`rooms.WithPageEventCatalog`), and
  the tools' fixture holds both to one schema. A tab whose build declares other fields is refused.
- Every agent the tab agreed to hears the choice. The proposal id says whose proposal it answers.
- Over postMessage both methods fail with `failed_precondition`. That transport cannot report a
  choice back, and an embedding page draws its own answers.
- Moving the tab to another design clears its answers and proposals.

`examples/viewer-agent` is a scripted agent that does this round. The "answer" row of
`make exercise-viewer-rooms` runs it as ada's agent and checks that bob's tab shows nothing.

## Several people on one server

ada and bob sign in to one `agni serve --mcp --viewer-rooms --auth tokens`, each with their own
browser and agent. ada turns on the switch in her tab. Her agent may drive it, and bob's may not
(agni issues 1901 and 1902).

- `JoinViewerRoom` mints a tab's relay token for its signed-in reader, such as `local:ada`. The switch
  agrees to agents acting for that subject alone.
- An agent sends its agni token on `/mcp`. `mcpserver`'s `callerAuth` hands the gate's caller to
  mcpkit as the call's claims, and the bridge acts for that subject.
- Every signed-in caller gets the bridge's scopes (`rooms:attach`, `pages:read`, `pages:act`). agni
  grants no scopes of its own, and each tab's agreement decides which tabs a caller reaches.
- The gate passes `/relay/` unchecked (`Gate.WithOwnAuth`). Only the gated `JoinViewerRoom` mints a
  relay token. A checked `/relay/` would get the session cookie copied into `Authorization`, and the
  relay reads that header before its own token.
- A server that signs nobody in uses one subject, `local`, and the switch is the only agreement.

## Letting another person's agent in

bob wants ada's agent to walk his tab through a review. He clicks "Pair an agent" and the tab shows a
code. ada's agent enters it with the bridge's `pair` tool, and its calls then reach bob's tab (agni
issue 1903). The tab lists each paired agent by subject and client, with a Revoke button. A revoke
refuses the agent's next call and leaves its MCP session open.

- A code works once, for ten minutes, the most a bridge honours. Pairing again replaces it.
- Pairings live in the tab's memory, so a reload or a design change ends them. The switch survives a
  reload, and a pairing never outlives the page.
- A refusal says whose tab it is. Another person's tab opens only by pairing, and the caller's own
  tab opens when its switch is on (agni issue 1905, mcpkit#1756).

## Running it

| Target | Runs |
|---|---|
| `make exercise-mcp-ask` | every question tool over MCP, holding each reply's link to a working page |
| `make exercise-viewer-page` | a framed viewer driven from another origin, a viewer moved from a saved report, and an agent on each MCP wire driving tabs on two designs. A tab that kept agents out is still where its reader left it |
| `make exercise-viewer-rooms` | ada and bob signed in to one server, one row per check of mission #1176 |

[Driving an embedded viewer](../../build/embedding-the-viewer/) is the guide for a page that wants to
do either.
