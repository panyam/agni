// A page's snapshots (agni issue 1061). Every analysis rpc names a snapshot of a design rather than
// its files, so the page ingests each design it opens once and sends the snapshot's name with every
// question about it.
//
// The page mints each snapshot's id itself and keeps its definition, because a host may not hold
// the snapshot when a question arrives. A server evicts and restarts, and each browser worker holds
// only what was ingested into it. A question can come back NOT_FOUND or FAILED_PRECONDITION with a
// SnapshotUnavailable detail. This module then ingests the snapshot again under its id, or updates
// it, and asks the question once more.
import { Code, ConnectError, type Interceptor } from "@connectrpc/connect";
import { toJsonString, type MessageInitShape } from "@bufbuild/protobuf";
import { snapshotUnavailable } from "@panyam/agni-client";
import { OverlayConfigSchema, type OverlayConfig } from "@panyam/agni-client/gen/agni/v1/webapi/config_pb";
import {
  IngestRequestSchema,
  SnapshotUnavailable_Reason,
  UpdateSnapshotRequestSchema,
  type Snapshot,
} from "@panyam/agni-client/gen/agni/v1/webapi/snapshot_pb";

type IngestInit = MessageInitShape<typeof IngestRequestSchema>;
type UpdateInit = MessageInitShape<typeof UpdateSnapshotRequestSchema>;

// SnapshotCalls is the two SnapshotService methods that a registry calls on a host.
export interface SnapshotCalls {
  ingest(req: IngestInit): Promise<Snapshot>;
  updateSnapshot(req: UpdateInit): Promise<Snapshot>;
}

// A Definition is what a page ingests. It names a design, the config for its rule-running
// questions, and whether its hierarchical netlist is read whole.
export interface Definition {
  uri?: string;
  design?: string;
  ruleSets?: string[];
  overlay?: OverlayConfig;
  flattenHierarchy?: boolean;
  boardUri?: string;
}

// PageDesign is a stored design the page reads by name under rule sets, at the entry uri it opened
// (agni issue 1697). The page's other designs, such as one it compares against, are read by uri.
export interface PageDesign {
  uri: string;
  name: string;
  ruleSets: string[];
}

// RegistryOptions apply to every snapshot that a page ingests.
export interface RegistryOptions {
  // flatten reads every design's hierarchical netlist whole (Snapshot.flatten_hierarchy, agni issue
  // 1102). The page sets it from its address (pageFlattens), so a design read under one choice is
  // never asked about under the other.
  flatten?: boolean;
  // board attaches a board to every design the page ingests (Snapshot.board_uri, agni issue 1367),
  // a mount:// URI. The page sets it from its address (pageBoard).
  board?: string;
  // design names the page's own design and the rule sets it is checked under, from its address
  // (pageDesign). Its snapshots name the design rather than its files, so the server reads the
  // design's current files and layers its libraries and these rule sets.
  design?: PageDesign;
}

// SnapshotSource names a design's snapshot under a config. A presenter asks the registry for
// nothing else.
export interface SnapshotSource {
  of(uri: string, overlay?: OverlayConfig): Promise<string>;
  readBoard(uri: string, overlay?: OverlayConfig): Promise<Snapshot>;
  // nameDesign says uri is the entry of the stored design name, "designs/<id>", so its snapshots name
  // the design rather than its files (agni issue 2566). A design compared against the page's own is
  // one. A serving replica reads only a prepared design, and a design read by its files alone is not.
  nameDesign?(uri: string, name: string): void;
}

// SnapshotRegistry ingests each design the page names once per config and remembers how, so it can
// be ingested again wherever it is missing.
//
// The viewer asks for a design's drawing under no overlay and runs its rules under the convention
// the vocabulary bar shows, so one open design has up to two snapshots. A drawing read under one
// overlay is not reused under another. With the two kept apart, a change of convention does not
// draw every sheet again.
export class SnapshotRegistry implements SnapshotSource {
  private readonly byKey = new Map<string, Promise<string>>();
  private readonly defs = new Map<string, Definition>(); // name -> definition
  private readonly uris = new Map<string, string>(); // name -> the uri the page asked about
  private readonly named = new Map<string, string>(); // uri -> the stored design it is the entry of

  constructor(
    private readonly calls: SnapshotCalls,
    private readonly newId: () => string = randomId,
    private readonly options: RegistryOptions = {},
  ) {}

  // def returns the definition that the page ingests uri under.
  private def(uri: string, overlay?: OverlayConfig): Definition {
    const d = this.options.design;
    if (d && d.uri === uri) {
      const def: Definition = { design: d.name, ruleSets: d.ruleSets, overlay };
      if (this.options.flatten) def.flattenHierarchy = true;
      return def;
    }
    const name = this.named.get(uri);
    if (name) {
      const def: Definition = { design: name, ruleSets: [], overlay };
      if (this.options.flatten) def.flattenHierarchy = true;
      return def;
    }
    const def: Definition = this.options.flatten ? { uri, overlay, flattenHierarchy: true } : { uri, overlay };
    if (this.options.board) def.boardUri = this.options.board;
    return def;
  }

  nameDesign(uri: string, name: string): void {
    this.named.set(uri, name);
  }

  // of returns the name of the snapshot of uri under overlay, ingesting it on first use. A failed
  // ingest is forgotten, so the next ask tries again rather than failing forever.
  of(uri: string, overlay?: OverlayConfig): Promise<string> {
    const key = keyOf(uri, overlay);
    let p = this.byKey.get(key);
    if (!p) {
      const def = this.def(uri, overlay);
      p = this.calls.ingest({ snapshot: def, snapshotId: this.newId() }).then((s) => {
        this.defs.set(s.name, def);
        this.uris.set(s.name, uri);
        return s.name;
      });
      p.catch(() => this.byKey.delete(key));
      this.byKey.set(key, p);
    }
    return p;
  }

  // readBoard asks the host to read the board of uri's snapshot under overlay now, so a later Run
  // checks finds it parsed (agni issue 1061). It answers the snapshot as the host reports it.
  async readBoard(uri: string, overlay?: OverlayConfig): Promise<Snapshot> {
    const name = await this.of(uri, overlay);
    return this.calls.ingest({ snapshot: this.def(uri, overlay), snapshotId: idOf(name), readBoard: true });
  }

  // definitionOf returns what the page ingested snapshot name as, if it did, so the definition can be
  // sent again, as PrepareSnapshot takes it (agni issue 2628).
  definitionOf(name: string): Definition | undefined {
    return this.defs.get(name);
  }

  // uriOf returns the design that snapshot name names, if this page ingested it, and undefined
  // otherwise.
  uriOf(name: string): string | undefined {
    return this.uris.get(name);
  }

  // recover makes name answerable again: ingested under its id when the host lost it, updated when its
  // files changed. It reports whether it did anything. For a snapshot this page did not ingest, it
  // does nothing and reports false.
  async recover(name: string, reason: SnapshotUnavailable_Reason): Promise<boolean> {
    const def = this.defs.get(name);
    if (!def) return false;
    if (reason === SnapshotUnavailable_Reason.STALE) {
      await this.calls.updateSnapshot({ snapshot: { name, ...def } });
    } else {
      await this.calls.ingest({ snapshot: def, snapshotId: idOf(name) });
    }
    return true;
  }
}

// keyOf is one key per design and config, the overlay compared by its JSON.
function keyOf(uri: string, overlay?: OverlayConfig): string {
  return overlay ? `${uri}\u0000${toJsonString(OverlayConfigSchema, overlay)}` : uri;
}

// recoveringInterceptor asks a question again, once, after the registry has made its snapshot
// answerable, when the host said the snapshot was missing or stale.
export function recoveringInterceptor(registry: () => SnapshotRegistry | undefined): Interceptor {
  return (next) => async (req) => {
    try {
      return await next(req);
    } catch (e) {
      const ce = ConnectError.from(e);
      if (ce.code !== Code.NotFound && ce.code !== Code.FailedPrecondition) throw e;
      const d = snapshotUnavailable(ce);
      const reg = registry();
      if (!d || !reg || !(await reg.recover(d.name, d.reason))) throw e;
      return next(req);
    }
  };
}

// idOf is a snapshot name's id, "snapshots/{id}".
export function idOf(name: string): string {
  return name.replace(/^snapshots\//, "");
}

// randomId is 16 hex digits.
function randomId(): string {
  const b = new Uint8Array(8);
  crypto.getRandomValues(b);
  return Array.from(b, (x) => x.toString(16).padStart(2, "0")).join("");
}
