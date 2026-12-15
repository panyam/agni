// Two design pages boot with these engine and shell settings. One is the viewer (main.ts). The other
// is the Load page (load.ts), which reads a design into the engine's store before the viewer opens it
// (agni issue 1072). Importing this module reads the shell's base and host into the router, so it is
// imported before anything builds or reads a URL.

import { requestJson } from "./wirecodec.js";
import { useEngineFetch, timingMode, workspaceClient } from "./api.js";
import { startEngine, mountingFetch, mountOf, type DesignFiles, type WasmEngine } from "./wasm/client.js";
import { fetchFile } from "./wasm/fetchfile.js";
import { routedFetch } from "./routing.js";
import { BROWSER_MOUNT } from "./wasm/drop.js";
import { WorkspaceService } from "@panyam/agni-client/gen/agni/v1/webapi/workspace_pb";
import { DESIGN_PARAM, appBase, currentLocation, setBase, setStaticHost } from "./router.js";
import { artifactUri } from "@agni/web-shared/uri.js";
import { dropOf, type DropStore } from "./drops.js";
import { filesStamp, type LoadedKey } from "./loaded.js";
import type { Listing } from "./loadflow.js";
import { staticWorkspace, type SiteRead } from "./staticworkspace.js";

// PageEngineOptions are what a page hears from the engine it starts.
export interface PageEngineOptions {
  // onFetched hears each design file the page fetched for the browser engine, with its size.
  onFetched?: (path: string, bytes: number) => void;
  // seeded names the designs a seed filled the store for (seedDesign), so their prepare worker gets
  // the board as a placeholder (agni issue 1525).
  seeded?: ReadonlySet<string>;
}

// engineParams are the query parameters that choose this page's engine. The page adds them to every
// URL it pushes, so a refresh or a back/forward keeps the engine the visitor asked for.
export const engineParams = (() => {
  const q = new URLSearchParams(window.location.search);
  const out = new URLSearchParams();
  for (const k of ["engine", "wasm-max-bytes"]) {
    const v = q.get(k);
    if (v !== null) out.set(k, v);
  }
  return out;
})();

export function withEngineParams(url: string): string {
  if (!engineParams.size) return url;
  const u = new URL(url, window.location.origin);
  engineParams.forEach((v, k) => u.searchParams.set(k, v));
  return u.pathname + u.search;
}

// pageEngine picks the engine that analyses this page's design. It takes the URL's `engine=`, else
// the one the server wrote into the shell (`agni serve --engine`), else the server.
export function pageEngine(): string {
  // A page served as plain files has no server to analyse anything, so it runs in the browser.
  if (onStaticHost) return "wasm";
  // A design read by name under packs resolves on the server, which holds the design and the packs.
  // A browser worker has neither (agni issue 1697).
  if (new URLSearchParams(window.location.search).has(DESIGN_PARAM)) return "server";
  return engineParams.get("engine") ?? document.querySelector<HTMLElement>(".app")?.dataset.engine ?? "server";
}

// The shell says where the app is served and whether an agni server is behind it (agni issue 856).
// Both are read before anything builds or reads a URL.
export const shell = document.querySelector<HTMLElement>(".app")?.dataset ?? {};
export const onStaticHost = shell.host === "static";
setBase(shell.base || "/");
setStaticHost(onStaticHost);

// fileURL returns the address to fetch one of a mount's files from. On a server that is the
// read-only /raw/ route. On a static site it is the same path under the site's raw/ folder, since
// `agni site` writes that layout.
export function fileURL(mount: string, path: string): URL {
  return new URL(`${appBase()}raw/${encodeURIComponent(mount)}/${path.split("/").map(encodeURIComponent).join("/")}`, location.href);
}

// wasmMaxBytes is the largest design the page analyses in the browser. It takes the URL's
// `wasm-max-bytes=`, else the server's `--wasm-max-bytes` from the shell (agni issue 852).
export function wasmMaxBytes(): number {
  const v = engineParams.get("wasm-max-bytes") ?? document.querySelector<HTMLElement>(".app")?.dataset.wasmMaxBytes;
  const n = Number(v);
  return v && Number.isFinite(n) && n > 0 ? n : Number.POSITIVE_INFINITY;
}

// showEngineNote says a line in the top bar's notice, such as that a design left the engine the page
// asked for, or what an add to a stored design did (agni issue 2569). The line may be cut short in a
// narrow bar, so its title holds the whole of it.
export function showEngineNote(text: string): void {
  const el = document.getElementById("engine-note");
  if (!el) return;
  el.textContent = text;
  el.title = text;
  el.hidden = false;
}

// hideEngineNote clears the top bar's note when it is still about `about`, such as a file whose
// stalled fetch went through on a later attempt.
export function hideEngineNote(about: string): void {
  const el = document.getElementById("engine-note");
  if (el?.textContent?.includes(about)) el.hidden = true;
}

// refuseBrowserMounts runs on the server engine. It answers every request naming a dropped design
// with a refusal and a note rather than sending it, since the server has never seen those files
// (agni issue 854). Requests about the server's own mounts pass.
export function refuseBrowserMounts(): void {
  const reason = "A dropped design is analysed in the browser and never sent to the server, so it needs the browser engine";
  const network = globalThis.fetch.bind(globalThis);
  if (currentLocation().mount === BROWSER_MOUNT) showEngineNote(`${reason}.`);
  const refuse = async (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    const req = new Request(input, init);
    // A GET names a board by its content and no design URI (GetBoardLayers, agni issue 2044), so it
    // goes on, and the browser may answer it from its cache.
    if (req.method === "GET") return network(req);
    // The body in its JSON form, whichever codec it came in (wirecodec.ts, agni issue 1502).
    const body = JSON.stringify((await requestJson(req)) ?? {});
    if (body.includes(`"mount://${BROWSER_MOUNT}/`) || body.includes(`"mount://${BROWSER_MOUNT}"`)) {
      showEngineNote(`${reason}.`);
      return new Response(JSON.stringify({ code: "failed_precondition", message: reason }), {
        status: 400,
        headers: { "Content-Type": "application/json" },
      });
    }
    return network(req);
  };
  useEngineFetch(refuse, { httpGet: true });
}

// SERVE_LANE_MAX_BYTES is the serve worker's memory limit (agni issues 911, 974, 990). A worker can
// creep past it. If its live heap then says a replacement would come back smaller (wouldShrink in
// wasm/client.ts), the worker is replaced. The replacement restores the open design from the
// browser's cache. A worker that is past the limit only because the open design is that large is
// kept.
export const SERVE_LANE_MAX_BYTES = 512 << 20;

// started is the page's one start of the browser engine's workers, and when the page asked for it.
let started: { atMs: number; workers: Record<string, number>; engine: Promise<WasmEngine> } | undefined;

// warmPageEngine starts the browser engine's workers now, when the page runs on wasm, so they load
// while the page does other things first (agni issue 2088). On a reload the viewer asks the server
// for the design's file listing before it opens the design, and the workers used to wait for that
// answer. startPageEngine later takes the workers this started. Calling it again does nothing.
export function warmPageEngine(): void {
  if (pageEngine() === "wasm") void engineWorkers().catch(() => {});
}

// engineWorkers starts the workers once per page and resolves them with each lane's ready time. A
// start that fails is forgotten, so the next ask tries again.
function engineWorkers(): Promise<{ engine: WasmEngine; workers: Record<string, number> }> {
  if (!started) {
    const workers: Record<string, number> = {};
    const asset = (name: string) => new URL(name, import.meta.url).href;
    const engine = startEngine(
      { worker: asset("agni-worker.js"), wasm: asset("agni.wasm"), exec: asset("wasm_exec.js") },
      {
        serveMaxBytes: SERVE_LANE_MAX_BYTES,
        onReady: (lane, at) => (workers[`${lane}WorkerMs`] = at),
        onRestart: (lane, s) =>
          console.info(
            `agni: the ${lane} worker held ${Math.round(s.memoryBytes / (1 << 20))} MB, ${Math.round((s.heap?.heapAlloc ?? 0) / (1 << 20))} MB of it live, and was replaced`,
          ),
      },
    );
    const mine = { atMs: performance.now(), workers, engine };
    started = mine;
    engine.catch(() => {
      if (started === mine) started = undefined;
    });
  }
  const { engine, workers } = started;
  return engine.then((e) => ({ engine: e, workers }));
}

// startPageEngine puts the page on the in-browser engine when it runs on wasm (agni issue 853). The
// engine loads in a worker, and every client the page builds afterwards talks to it. The first time
// a request names a design, the client brings in that design's files from the server. The design
// keeps the URL it has under the server engine. Listings and file reads go to the server, which owns
// the mount namespace. It must finish before the app root builds its clients. The assets sit beside
// this bundle, so the page works under any path prefix.
export async function startPageEngine(opts: PageEngineOptions = {}): Promise<WasmEngine | undefined> {
  // Under ?timing the page logs one "agni boot" line, on its own clock (agni issue 1524). scriptMs
  // is when the page's script first asked for the engine, each worker's time is when it had loaded
  // agni.wasm, and engineMs is when clients can be built. make exercise-board-open reads it as the
  // page's timeline.
  const scriptMs = started?.atMs ?? performance.now();
  const boot = (more: Record<string, number> = {}) => {
    if (!timingMode()) return;
    const page = location.pathname.endsWith("/load") ? "load" : "viewer";
    const ms = Object.fromEntries(Object.entries({ scriptMs, ...more }).map(([k, v]) => [k, Math.round(v)]));
    console.info(`agni boot: ${JSON.stringify({ page, engine: pageEngine(), ...ms })}`);
  };
  if (pageEngine() !== "wasm") {
    refuseBrowserMounts();
    boot();
    return undefined;
  }
  const { engine, workers } = await engineWorkers();
  // A design's raw files and listing go to the server reading the design (agni issue 1827).
  const network = routedFetch(globalThis.fetch.bind(globalThis));
  const timed = timingMode() !== "";
  const files = workspaceClient();
  const workspacePath = `/${WorkspaceService.typeName}/`;
  // The worker holds only the files the page gave it, so on a static host the file trees' listings
  // come from the ones `agni site` wrote (agni issue 978).
  const listings = (f: typeof globalThis.fetch) => (onStaticHost ? staticWorkspace(siteJSON(network), f) : f);
  useEngineFetch(
    listings(mountingFetch({
      engine,
      source: {
        // A static site lists each mount whole, in files/<mount>.json beside its raw/ folder, since a
        // seeded mount is one design and there is no server to ask.
        list: onStaticHost
          ? async (uri) => {
              const res = await network(new URL(`${appBase()}files/${encodeURIComponent(mountOf(uri))}.json`, location.href));
              if (!res.ok) throw new Error(`${mountOf(uri)}: ${res.status}`);
              return (await res.json()) as DesignFiles;
            }
          : (uri) => sharedListing(uri, () => files.listDesignFiles({ uri })),
        // A transfer that stops sending is abandoned and asked for again, and the top bar says which
        // file is slow, rather than the page waiting on it forever (agni issue 1002).
        fetchFile: (mount, path) =>
          fetchFile(network, fileURL(mount, path), {
            onStall: (s) =>
              showEngineNote(
                `Fetching ${path} stalled after ${Math.round(s.bytes / (1 << 20))} MB; ${s.attempt < s.attempts ? `asking again (${s.attempt + 1} of ${s.attempts})` : "giving up"}.`,
              ),
            onDone: (d) => {
              opts.onFetched?.(path, d.bytes);
              if (d.attempts > 1) hideEngineNote(path);
              if (timed) console.info(`agni fetch ${mount}/${path}: ${JSON.stringify({ bytes: d.bytes, ms: Math.round(d.ms), attempts: d.attempts })}`);
            },
          }),
      },
      network,
      // With no server, workspace calls are the worker's too.
      passthrough: (url) => !onStaticHost && url.pathname.startsWith(workspacePath),
      browserMounts: new Set([BROWSER_MOUNT]),
      maxBytes: wasmMaxBytes(),
      seeded: opts.seeded,
      onServer: (f) => showEngineNote(`Analysed on the server: ${f.reason}.`),
    })),
  );
  boot({ ...workers, engineMs: performance.now() });
  return engine;
}

// siteJSON reads one of a static site's own files under the app's base.
function siteJSON(network: typeof globalThis.fetch): SiteRead {
  return async (path) => {
    const res = await network(new URL(`${appBase()}${path}`, location.href));
    if (!res.ok) throw new Error(`${path}: ${res.status}`);
    return res.json();
  };
}

// shellBuild is the build that wrote the page. A record of a load is keyed on it, since another
// build may read a file differently and keeps a store of its own.
export function shellBuild(): string {
  return shell.build ?? "";
}

// loadedKey names a load of a design on this page's engine and build.
export function loadedKey(mount: string, path: string): LoadedKey {
  return { engine: pageEngine(), build: shellBuild(), uri: artifactUri(mount, path) };
}

// designListing describes a design's files as they are now. It returns the stamp that a record of
// the design's load must match, and how many files and bytes there are. A dropped design is named by
// its drop's last change, since its files are the page's own. The result is undefined for a drop
// this browser no longer keeps. A design on a static host is named by its mount's listing, which
// `agni site` writes whole.
export async function designListing(mount: string, path: string, drops: DropStore): Promise<Listing | undefined> {
  if (mount === BROWSER_MOUNT) {
    const d = await drops.get(dropOf(path));
    return d ? { stamp: `drop ${d.id} ${d.updatedAt}`, files: d.files, bytes: d.bytes } : undefined;
  }
  if (onStaticHost) {
    const res = await globalThis.fetch(new URL(`${appBase()}files/${encodeURIComponent(mount)}.json`, location.href));
    if (!res.ok) throw new Error(`the listing of ${mount} answered ${res.status}`);
    const l = (await res.json()) as DesignFiles;
    return { stamp: filesStamp(l.files ?? []), files: l.files?.length ?? 0, bytes: Number(l.totalSize ?? 0) };
  }
  const uri = artifactUri(mount, path);
  const resp = await sharedListing(uri, () => workspaceClient().listDesignFiles({ uri }));
  if (resp.overCap) {
    // A design over the cap lists no files, so its record is named by its size (agni issue 1998). The
    // engine still checks every stored read by content.
    return { stamp: `over the cap at ${resp.totalSize} bytes`, files: 0, bytes: Number(resp.totalSize), overCap: true, maxBytes: Number(resp.maxBytes) };
  }
  return { stamp: filesStamp(resp.files), files: resp.files.length, bytes: Number(resp.totalSize) };
}

// sharedListings holds one listing per design for the page, by its `mount://` URI (agni issue 1527).
const sharedListings = new Map<string, Promise<DesignFiles>>();

// sharedListing answers a design's file listing once per page. The viewer lists a design to check
// the Load page's record (designListing), and the browser engine lists it again before it brings the
// files into a worker. On a Jetson reload the second ask held the first question up by 53 ms. Both
// ask by the design's artifactUri, the URI an Ingest names. A listing that fails is forgotten, so
// the next ask tries again.
export function sharedListing(uri: string, ask: () => Promise<DesignFiles>): Promise<DesignFiles> {
  let p = sharedListings.get(uri);
  if (!p) {
    p = ask();
    sharedListings.set(uri, p);
    p.catch(() => sharedListings.delete(uri));
  }
  return p;
}

// fetchSeed asks the server for a design's store as a browser worker would write it (agni issue
// 1525). It resolves undefined where there is no seed: on a static host, for a dropped design, from a
// server that cannot name its version, or on any failure. Start it early, since the server builds a
// seed the first time it is asked.
export function fetchSeed(mount: string, path: string): Promise<Response | undefined> {
  if (onStaticHost || mount === BROWSER_MOUNT) return Promise.resolve(undefined);
  const url = new URL(`${appBase()}seed/${encodeURIComponent(mount)}/${path.split("/").map(encodeURIComponent).join("/")}`, location.href);
  return routedFetch(globalThis.fetch.bind(globalThis))(url).then(
    (r) => (r.status === 200 ? r : undefined),
    () => undefined,
  );
}

// seedDesign puts a fetched seed into the engine's store before the design's first read, and
// reports whether the engine took any of it. An engine built under another version than the
// server's takes nothing, and the page then reads the design as before.
export async function seedDesign(engine: WasmEngine, seed: Response | undefined): Promise<boolean> {
  if (!seed) return false;
  const started = performance.now();
  try {
    const body = await seed.arrayBuffer();
    const r = await engine.fetch(
      new Request(new URL("/agni-seed", location.origin), {
        method: "POST",
        headers: { "Agni-Store-Version": seed.headers.get("Agni-Store-Version") ?? "" },
        body,
      }),
    );
    const put = r.ok ? (((await r.json()) as { put?: number }).put ?? 0) : 0;
    if (timingMode()) console.info(`agni seed: ${JSON.stringify({ bytes: body.byteLength, put, ms: Math.round(performance.now() - started) })}`);
    return put > 0;
  } catch {
    return false;
  }
}
