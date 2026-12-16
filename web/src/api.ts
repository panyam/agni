// Connect clients for the WS9 web API. The service contracts are generated from proto
// (CONSTRAINTS C2), and this module only wires a browser transport onto them. The view layer
// calls these clients instead of hand-rolling fetch/JSON.
//
// The services come from @panyam/agni-client's generated code (agni issue 1651). The page makes each
// client with createClient rather than taking AgniClient, because AgniClient's constructor names all
// fourteen services, and that put 62 KB more into the landing page's bundle.
import { PropertyService } from "@panyam/agni-client/gen/agni/v1/webapi/properties_pb";
import { PackDraftService } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import { LexiconService } from "@panyam/agni-client/gen/agni/v1/webapi/lexicon_pb";
import { createClient, type Client, type Interceptor } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { WorkspaceService } from "@panyam/agni-client/gen/agni/v1/webapi/workspace_pb";
import { ConnectionService } from "@panyam/agni-client/gen/agni/v1/webapi/connections_pb";
import { DesignViewService } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { CheckService } from "@panyam/agni-client/gen/agni/v1/webapi/checks_pb";
import { DiffService } from "@panyam/agni-client/gen/agni/v1/webapi/diff_pb";
import { ProjectService } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { LibraryService } from "@panyam/agni-client/gen/agni/v1/webapi/libraries_pb";
import { ApprovedPartService, BomMappingService, LibraryAssignmentService, LibraryKeyService } from "@panyam/agni-client/gen/agni/v1/webapi/library_sections_pb";
import { RuleSetService } from "@panyam/agni-client/gen/agni/v1/webapi/rulesets_pb";
import { RuleSetAssertService, RuleSetEdgeClassService, RuleSetGroupKindService } from "@panyam/agni-client/gen/agni/v1/webapi/rule_set_sections_pb";
import { DesignService } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import { QueryService } from "@panyam/agni-client/gen/agni/v1/webapi/query_pb";
import { ReviewService } from "@panyam/agni-client/gen/agni/v1/webapi/review_pb";
import { MarkService } from "@panyam/agni-client/gen/agni/v1/webapi/marks_pb";
import { TableService } from "@panyam/agni-client/gen/agni/v1/webapi/tables_pb";
import { SnapshotService } from "@panyam/agni-client/gen/agni/v1/webapi/snapshot_pb";
import { ServerService } from "@panyam/agni-client/gen/agni/v1/webapi/server_pb";
import { OperationService } from "@panyam/agni-client/gen/agni/v1/webapi/operations_pb";
import { SnapshotRegistry, recoveringInterceptor } from "./snapshots.js";
import { preparingInterceptor, promptView } from "./prepareprompt.js";
import { pageBoard, pageDesign, pageFlattens } from "./router.js";
import { routingInterceptor } from "./routing.js";
import { countingFetch } from "./bytemeter.js";

// When engineFetch is set, it answers every client's requests in place of the network. The
// in-browser engine uses it to serve the same clients `agni serve` does (agni issue 178).
let engineFetch: typeof globalThis.fetch | undefined;
// engineGets says engineFetch sends a GET on to the network, so a method with no side effects may go
// as one (agni issue 2044). The server engine's wrapper does. The browser engine's worker takes POSTs.
let engineGets = false;

// useEngineFetch routes every client created after it through f. Call it before the page builds its
// clients. httpGet says f passes a GET on to the network unchanged.
export function useEngineFetch(f: typeof globalThis.fetch, opts: { httpGet?: boolean } = {}): void {
  engineFetch = f;
  engineGets = opts.httpGet ?? false;
}

// timingMode returns the page address's ?timing value. It is "" when absent. "explain" asks for
// query plans too, and anything else asks for the timings alone (agni issue 914).
export function timingMode(): string {
  try {
    const v = new URLSearchParams(globalThis.location?.search ?? "").get("timing");
    return v === null ? "" : v || "1";
  } catch {
    return "";
  }
}

// timingInterceptor asks each request where its time went, with the Agni-Timing header, and logs the
// breakdown the engine sends back as "agni timing <rpc>: <RequestTiming as JSON>". The browser engine
// answers it as a server does, so the same breakdown shows for a design read in the page.
//
// The logged JSON also holds `page`, the request's start and wall time on the page's clock. A
// request can wait outside the engine, queued behind a worker or in transit, and the wall time
// minus totalMicros measures that wait (agni issue 968). A request that throws is logged with its
// `error`, since its time counts as much as an answered one's.
export function timingInterceptor(mode: string): Interceptor {
  return (next) => async (req) => {
    req.header.set("Agni-Timing", mode);
    const start = performance.now();
    const page = () => ({ startMs: start, wallMs: performance.now() - start });
    let res;
    try {
      res = await next(req);
    } catch (e) {
      console.info(`agni timing ${req.method.name}: ${JSON.stringify({ page: page(), error: e instanceof Error ? e.message : String(e) })}`);
      throw e;
    }
    const t = res.header.get("Agni-Timing");
    if (t) console.info(`agni timing ${req.method.name}: ${withPage(t, page())}`);
    return res;
  };
}

// withPage adds the page's clock to the engine's breakdown, or leaves a breakdown that is not a JSON
// object as it came.
function withPage(t: string, page: { startMs: number; wallMs: number }): string {
  try {
    const v = JSON.parse(t);
    if (v && typeof v === "object" && !Array.isArray(v)) return JSON.stringify({ ...v, page });
  } catch {
    // Logged as sent.
  }
  return t;
}

// newTransport builds a Connect transport rooted at baseUrl. It defaults to "/" so the
// app talks to the same origin that served it (the `agni serve` dev server). Sometimes the host
// no longer holds a question's snapshot. The page's registry then recovers the snapshot and the
// question is asked again (agni issue 1061), except on the registry's own ingest transport.
export function newTransport(baseUrl = "/", recover = true) {
  const mode = timingMode();
  const interceptors = mode ? [timingInterceptor(mode)] : [];
  // Every request names the page's design to a router in front of several servers (agni issue 1827).
  interceptors.push(routingInterceptor());
  if (recover) interceptors.push(recoveringInterceptor(() => registry), preparing());
  // Binary Connect (agni issue 1502). A board's packed geometry is mostly an int32 blob, which JSON
  // sends as base64 and decodes twice. A page-side reader of request bodies goes through wirecodec.ts.
  // A method with no side effects goes as an HTTP GET, which a browser may cache. GetBoardLayers marks
  // its answer immutable, so a reload reads a board's layers from the cache (agni issue 2044). The
  // browser engine's worker keeps its own store, so its requests stay POSTs.
  // Each answer's bytes are counted as they arrive, so the loader can say how far a board's layers
  // got (agni issue 2158). The page's fetch is read at each call, since refuseBrowserMounts replaces it.
  if (engineFetch) return createConnectTransport({ baseUrl: new URL(baseUrl, location.href).href, fetch: countingFetch(engineFetch), interceptors, useBinaryFormat: true, useHttpGet: engineGets });
  return createConnectTransport({ baseUrl, fetch: countingFetch((input, init) => globalThis.fetch(input, init)), interceptors, useBinaryFormat: true, useHttpGet: true });
}

// partsFetch is the fetch the page reads a board's parts with, from /parts/{hash} (agni issue 2237),
// counted as the Connect clients' answers are. It is null when the page's engine reaches no /parts/:
// the browser engine's worker answers Connect requests alone, and serves no parts until agni issue
// 2238.
export function partsFetch(): typeof globalThis.fetch | null {
  if (engineFetch && !engineGets) return null;
  const inner = engineFetch ?? ((input: RequestInfo | URL, init?: RequestInit) => globalThis.fetch(input, init));
  return countingFetch(inner);
}

let registry: SnapshotRegistry | undefined;

let preparingOne: Interceptor | undefined;

// preparing is the page's one interceptor that offers to prepare a view a --role serve host refused
// as unprepared (agni issue 2628). Every client shares it, so a snapshot is offered once however many
// questions wait on it. It asks the host on first need whether it lists prepare_on_demand.
function preparing(): Interceptor {
  if (!preparingOne) {
    let offered: Promise<boolean> | undefined;
    preparingOne = preparingInterceptor({
      offered: () => (offered ??= serverClient().getServerInfo({}).then((info) => info.features.includes("prepare_on_demand"))),
      definitionOf: (name) => registry?.definitionOf(name),
      prepare: (req) => createClient(SnapshotService, newTransport("/", false)).prepareSnapshot(req),
      // Its own clients go without the page's interceptors, since one of them is this.
      ops: createClient(OperationService, newTransport("/", false)),
      view: () => promptView(),
    });
  }
  return preparingOne;
}

// snapshots is the page's one SnapshotRegistry, made on first use over the engine the page chose,
// so every client asks about the same snapshots.
export function snapshots(): SnapshotRegistry {
  const search = globalThis.location?.search ?? "";
  registry ??= new SnapshotRegistry(createClient(SnapshotService, newTransport("/", false)), undefined, {
    flatten: pageFlattens(search),
    board: pageBoard(search) || undefined,
    design: pageDesign(globalThis.location?.pathname ?? "", search),
  });
  return registry;
}

// resetSnapshots forgets the page's registry, for a test that changes the engine between pages.
export function resetSnapshots(): void {
  registry = undefined;
  preparingOne = undefined;
}

// workspaceClient returns a typed client for WorkspaceService (mounts and their contents).
export function workspaceClient(baseUrl?: string): Client<typeof WorkspaceService> {
  return createClient(WorkspaceService, newTransport(baseUrl));
}

// connectionClient returns a typed client for ConnectionService, the sign-ins a server reads private
// repos through (agni issue 1724).
export function connectionClient(baseUrl?: string): Client<typeof ConnectionService> {
  return createClient(ConnectionService, newTransport(baseUrl));
}

// designViewClient returns a typed client for DesignViewService (design summary + packed sheets).
export function designViewClient(baseUrl?: string): Client<typeof DesignViewService> {
  return createClient(DesignViewService, newTransport(baseUrl));
}

// checksClient returns a typed client for CheckService (rule catalog, check runs, the
// severity report, and expectation sidecars; WS9-026).
export function checksClient(baseUrl?: string): Client<typeof CheckService> {
  return createClient(CheckService, newTransport(baseUrl));
}

// marksClient returns a typed client for MarkService, the marks and acknowledgements a server keeps
// under --store (agni issue 2397).
export function marksClient(baseUrl?: string): Client<typeof MarkService> {
  return createClient(MarkService, newTransport(baseUrl));
}

// lexiconClient returns a typed client for LexiconService (agni issues 1266, 1267).
export function lexiconClient(baseUrl?: string): Client<typeof LexiconService> {
  return createClient(LexiconService, newTransport(baseUrl));
}

// diffClient returns a typed client for DiffService (the semantic diff between two designs
// plus the highlight maps the visual diff joins to geometry, WS9-005).
export function diffClient(baseUrl?: string): Client<typeof DiffService> {
  return createClient(DiffService, newTransport(baseUrl));
}

// projectClient returns a typed client for ProjectService (which project a design belongs to, and
// the config that project supplies).
export function projectClient(baseUrl?: string): Client<typeof ProjectService> {
  return createClient(ProjectService, newTransport(baseUrl));
}

// designClient returns a typed client for DesignService, the designs a server holds by name,
// "designs/{design}" (agni issue 1694).
export function designClient(baseUrl?: string): Client<typeof DesignService> {
  return createClient(DesignService, newTransport(baseUrl));
}

// libraryClient returns a typed client for LibraryService, the libraries a server keeps, how to read
// a design, "libraries/{library}" (agni issue 2451).
export function libraryClient(baseUrl?: string): Client<typeof LibraryService> {
  return createClient(LibraryService, newTransport(baseUrl));
}

// libraryAssignmentClient returns a typed client for LibraryAssignmentService, a library's
// assignments, "libraries/{library}/assignments/{assignment}" (agni issue 2638).
export function libraryAssignmentClient(baseUrl?: string): Client<typeof LibraryAssignmentService> {
  return createClient(LibraryAssignmentService, newTransport(baseUrl));
}

// bomMappingClient returns a typed client for BomMappingService, a library's BOM mapping,
// "libraries/{library}/bomMapping" (agni issue 2638).
export function bomMappingClient(baseUrl?: string): Client<typeof BomMappingService> {
  return createClient(BomMappingService, newTransport(baseUrl));
}

// libraryKeyClient returns a typed client for LibraryKeyService, the keys a library declares,
// "libraries/{library}/keys/{key}" (agni issue 2638).
export function libraryKeyClient(baseUrl?: string): Client<typeof LibraryKeyService> {
  return createClient(LibraryKeyService, newTransport(baseUrl));
}

// approvedPartClient returns a typed client for ApprovedPartService, the parts a library approves,
// "libraries/{library}/approvedParts/{approved_part}" (agni issue 2645).
export function approvedPartClient(baseUrl?: string): Client<typeof ApprovedPartService> {
  return createClient(ApprovedPartService, newTransport(baseUrl));
}

// propertyClient returns a typed client for PropertyService, every claim on an entity with its
// source, layer and assignment (agni issues 2420, 2424).
export function propertyClient(baseUrl?: string): Client<typeof PropertyService> {
  return createClient(PropertyService, newTransport(baseUrl));
}

// packDraftClient returns a typed client for PackDraftService, a library's or rule set's change
// before it is committed (agni issue 2422).
export function packDraftClient(baseUrl?: string): Client<typeof PackDraftService> {
  return createClient(PackDraftService, newTransport(baseUrl));
}

// ruleSetClient returns a typed client for RuleSetService, the rule sets a server keeps, what to
// check a design for, "rulesets/{rule_set}" (agni issue 2451).
export function ruleSetClient(baseUrl?: string): Client<typeof RuleSetService> {
  return createClient(RuleSetService, newTransport(baseUrl));
}

// ruleSetEdgeClassClient, ruleSetGroupKindClient and ruleSetAssertClient return typed clients for a
// rule set's part services, "rulesets/{rule_set}/edge-classes/{class}" and alike (agni issue 2647).
export function ruleSetEdgeClassClient(baseUrl?: string): Client<typeof RuleSetEdgeClassService> {
  return createClient(RuleSetEdgeClassService, newTransport(baseUrl));
}

export function ruleSetGroupKindClient(baseUrl?: string): Client<typeof RuleSetGroupKindService> {
  return createClient(RuleSetGroupKindService, newTransport(baseUrl));
}

export function ruleSetAssertClient(baseUrl?: string): Client<typeof RuleSetAssertService> {
  return createClient(RuleSetAssertService, newTransport(baseUrl));
}

// operationsClient returns a typed client for OperationService, the work a server does on its
// designs, such as preparing a write (agni issue 2318).
export function operationsClient(baseUrl?: string): Client<typeof OperationService> {
  return createClient(OperationService, newTransport(baseUrl));
}

// uploadsClient is the SnapshotService the library page sends file contents through (UploadBlobs,
// agni issue 1719). It skips snapshot recovery, since an upload names no snapshot.
export function uploadsClient(baseUrl = "/"): Client<typeof SnapshotService> {
  return createClient(SnapshotService, newTransport(baseUrl, false));
}

// serverClient returns a typed client for ServerService, which says what the host is and the
// optional features it has on (agni issues 1629, 2202).
export function serverClient(baseUrl?: string): Client<typeof ServerService> {
  return createClient(ServerService, newTransport(baseUrl, false));
}

// queryClient returns a typed client for QueryService (ad-hoc datalog queries over a design's
// fact base, the same engine `agni query` runs; WS9-036, WS3-029).
export function queryClient(baseUrl?: string): Client<typeof QueryService> {
  return createClient(QueryService, newTransport(baseUrl));
}

// tableClient returns a typed client for TableService (an answer projected into tables, and tables
// encoded as files; agni issues 898 and 956).
export function tableClient(baseUrl?: string): Client<typeof TableService> {
  return createClient(TableService, newTransport(baseUrl));
}

// reviewClient returns a typed client for ReviewService (review runs as resources, plus
// GetReviewManifest to resolve a stored checklist into the value a create takes; WS9-052).
export function reviewClient(baseUrl?: string): Client<typeof ReviewService> {
  return createClient(ReviewService, newTransport(baseUrl));
}
