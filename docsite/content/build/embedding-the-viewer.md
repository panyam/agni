---
title: "Driving an embedded viewer"
description: "Frame the agni viewer in your own page and move it from there, over postMessage, with the same contract a link carries."
---

A review portal frames the agni viewer beside its own page. It wants to open a sheet, focus a
verdict or highlight a net without a reload, since a reload throws away the reader's place.

The contract is `ViewerPageService` in `protos/agni/v1/viewer/page.proto`, and the viewer page
answers it itself. Its location message is the viewer's URL state field for field, so a link and a
call open the same sheet with the same highlight. `web/src/navparity.test.ts` holds the viewer to
that.

## Allowing your page

The viewer takes requests from its own origin and from origins its server names. It refuses every
other with `permission_denied`. Start the server with one `--embed-origin` per parent origin, such as
`agni serve --mount demo=./designs --embed-origin https://portal.example`.

- A value has to be exactly an origin, a scheme, a host and an optional port, with no path. The
  viewer compares it with the sender's origin as a string, so `serve` refuses
  `https://portal.example/`.
- An `ApplyLocation` carrying a `url` and nothing else needs no allowing. Any page holding the
  viewer's window can already load that link there, a report opened from disk included. The reply
  says only whether it worked, with no location, so a page that was not allowed learns nothing.

## The envelope

{{ includeFile "figures/build-embedding-the-viewer-envelope.svg" }}

A request names an rpc of `ViewerPageService` and carries its request in protojson.

```json
{ "agni": "agni-viewer/v1", "id": 1, "method": "LocateVerdict",
  "body": { "id": "demo-pull-up:(net:SDA)", "rule": "demo-pull-up", "subjects": ["net:SDA"] } }
```

```json
{ "agni": "agni-viewer/v1", "id": 1, "ok": true,
  "body": { "resolved": true, "location": { "mount": "demo", "path": "demo-board.kicad_sch", "sheet": "s-power" } } }
```

A failure carries a Connect code and a message instead of a body, such as
`{ "ok": false, "error": { "code": "invalid_argument", "message": "the open design has no sheet \"s-9\"" } }`.
A parent waits for `{ "agni": "agni-viewer/v1", "ready": true }` rather than guessing when the
viewer has booted.

## The calls

Every response carries the page's location after the call, so a caller learns where the viewer
ended up without asking again.

- `GetLocation` changes nothing. It also lists the open sheet views, each with its id and sheet.
- `ApplyLocation` moves the page as following a link would. A location naming another design opens
  it. Otherwise it applies to the page as it stands, and an empty field leaves its part alone. A
  `url` in place of a location works for any link the server minted, and applies the fields that
  link sets.
- `LocateVerdict` focuses one verdict and draws its proof on a sheet. Given a `rule` hint, it first
  asks that one rule about the given subjects.
- `SelectFinding` focuses a finding of the last run, as clicking its row does, and keeps a finding
  already focused.
- `LocateEntity` highlights and frames a net, part or pin. With no `sheet`, it opens the first sheet
  that draws it if the current one doesn't. A reader's closer zoom on something in view is kept. An
  entity no sheet draws is an error (agni issue 2587).
- `ShowSheet` opens a sheet by its id, on the canvas or in the sheet view its `view` names.
- `OpenSheetView` opens a sheet view beside the canvas and answers its id, such as `sheetview-2`.
  Ids count from 1 and are never reused. `renderer` is `svg` or `webgl`. With none, a board view
  draws in WebGL when the canvas does or the GPU is hardware, and any other view follows the canvas.
  The answer names the renderer, since a browser with no WebGL2 draws in SVG.
- `CloseSheetView` closes one view by its id.
- `ShowAnswer` and `Propose` show an agent's answer and a proposed next step (agni issue 1907).
  Only a relay room carries them. Over postMessage they answer `failed_precondition`.

Some calls name something the page lacks, such as an unknown verdict. Such a call answers
`resolved: false` or `selected: false` and leaves the page alone. A stale link should not clear what the reader was
looking at. `CloseSheetView` answers `closed: false` for a view that is not open. A sheet the design
lacks is `invalid_argument`, and so is a `ShowSheet` naming a view that is not open.

To show the board beside a report link's schematic, the parent applies the link, then sends
`OpenSheetView` with `sheet: "board"`. The view follows whatever the reader selects.

## A parent page

`examples/embed-viewer/parent.html` is a working parent with no build step. Serve its folder from
your origin and open `parent.html?viewer=<a viewer design URL>`. Its `agniCall(method, body)` is the
whole client, and `web/browser/embed.spec.ts` drives it across two origins. A TypeScript parent can
use the generated Connect client, and `web/src/embedclient.ts` builds a `fetch` over postMessage for it.

```ts
const transport = createConnectTransport({ baseUrl: "https://viewer.invalid", fetch: frameFetch(frame.contentWindow, viewerOrigin, window) });
const page = createClient(ViewerPageService, transport);
const { location } = await page.showSheet({ sheet: "s-power" });
```

## From a saved report

Every link in a check or checklist report (`--format html`) opens in the window named `agni-viewer`,
so a reader keeps one viewer tab rather than gaining one per click. Only a report written with
`--server` links into a viewer and carries the script below. Any other report is a plain page with
no script.

- A click finds the `agni-viewer` window. When it already shows a viewer, the script sends
  `ApplyLocation` with the link alone, and the viewer keeps the reader's place.
- With scripts off, or a window that shows no viewer, the link loads in that window.
- With no answer in two seconds, or an answer that it could not apply, the script loads the link.
  Once the viewer posts its accepted note, the script waits up to a minute for the answer.

The script makes no request of its own. `examples/embed-viewer/two-pane.html` puts a report beside
the viewer in a frame named `agni-viewer`, and `web/browser/embed.spec.ts` checks that a click there
moves the viewer without reloading it.

## Other transports

{{ includeFile "figures/build-embedding-the-viewer-transports.svg" }}

The page dispatches a method name and a protojson body in `web/src/pageservice.ts`, whatever carried
it. Other carriers therefore need no handler of their own. An agent on `/mcp` drives a tab through a
design's relay room (`web/src/viewerroom.ts`, agni issue 1154). The MCP tools return a page call
beside each link (agni issue 1155).
