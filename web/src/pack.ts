// The Pack panel's presenter (agni issue 2423). Imagine a reader whose 12V_FB reads as both a
// feedback net and a rail. They open the Pack panel, find the project's rail-prefix assignment, make
// it yield to feedback and switching, and press Try. The panel lists the claims and findings that
// change, each a row that selects its net, as `agni explain` and CompareAssignments say them.
//
// A pack is read part by part: assignments and keys for the open design's conventions or a stored
// library, and edge classes, group kinds and asserts for a stored rule set. An edit goes into a draft
// of operations, kept in local storage so a reload keeps it. Try runs the draft on the open design
// through CompareAssignments, or on every stored design that attaches a stored pack through
// TryPackDraft. Commit writes a stored pack's next version, and Save downloads the pack as YAML.

import { clone, create, fromJson, toJson, type JsonValue } from "@bufbuild/protobuf";
import { AssignmentSchema, NamingConventionSchema, NamingLexiconSchema, type Assignment, type KeySpec, type NamingConvention } from "@panyam/agni-client/gen/agni/v1/config/naming_pb";
import type { Table } from "@panyam/agni-client/gen/agni/v1/webapi/tables_pb";
import { ClaimLayer, type CompareAssignmentsResponse, type EffectiveAssignment, type ListAssignmentsResponse } from "@panyam/agni-client/gen/agni/v1/webapi/properties_pb";
import { PackOperationSchema, type CommitPackDraftResponse, type PackDraft, type PackOperation } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import type { Operation } from "@panyam/agni-client/gen/agni/v1/webapi/operations_pb";
import { OperationState } from "@panyam/agni-client/gen/agni/v1/webapi/operations_pb";
import type { RenderedPack } from "@panyam/agni-client/gen/agni/v1/webapi/config_pb";
import { layerWord } from "./claims.js";
import { messageOf } from "./document.js";

// PackRef names a pack the panel can open. The open design's conventions have no stored resource,
// so their name is CONVENTIONS.
export interface PackRef {
  name: string;
  label: string;
  kind: "conventions" | "lexicon" | "ruleset";
}

export const CONVENTIONS = "conventions";

export type PartKind = "assignment" | "key" | "edge class" | "group kind" | "assert";

// PartRow is one part as the panel lists it.
export interface PartRow {
  kind: PartKind;
  name: string;
  // summary says what the part does in a line, such as "match ^PMIC_ sets role=rail".
  summary: string;
  // layer is where an assignment is defined, "builtin" or "project (properties)".
  layer: string;
  // edited is "put" or "remove" for a part the draft changes, "" otherwise.
  edited: "" | "put" | "remove";
  // editable is false for the default pack's assignments, which a draft beats with overrides and
  // yields_to rather than changes.
  editable: boolean;
  overrides: string[];
  yieldsTo: string[];
}

export interface PackState {
  packs: PackRef[];
  pack: PackRef;
  rows: PartRow[];
  // draft counts the draft's operations.
  draft: number;
  busy: boolean;
  error: string;
  // tables is the last Try's answer: claim changes, role changes and finding changes.
  tables: Table[] | null;
  // tried says what the last Try read: "this design" or the designs it read.
  tried: string;
  // canTryAll is true for a stored pack on a server, which TryPackDraft reads every design of.
  canTryAll: boolean;
  // focus is an assignment a claim's source opened, so the panel scrolls to it.
  focus: string;
}

export interface PackView {
  setState: (s: PackState) => void;
}

// PackClients is the part of the services the panel calls, one field per service.
export interface PackClients {
  property: {
    listAssignments(req: { snapshot: string }): Promise<ListAssignmentsResponse>;
    compareAssignments(req: { snapshots: string[]; operations: { op: { case: "put"; value: Assignment } | { case: "remove"; value: string } }[] }): Promise<CompareAssignmentsResponse>;
  };
  library?: {
    listLibraries(req: { pageSize?: number }): Promise<{ libraries: { name: string; title: string }[] }>;
    renderLibrary(req: { name?: string; config?: { lexicon?: NamingConvention["lexicon"] }; title?: string }): Promise<RenderedPack>;
  };
  lexicon?: {
    listLexicons(req: { pageSize?: number }): Promise<{ lexicons: { name: string; title: string; lexicon?: NamingConvention["lexicon"] }[] }>;
    listLexiconAssignments(req: { parent: string; pageSize?: number }): Promise<{ assignments: { name: string; assignment?: Assignment }[] }>;
    listLexiconKeys(req: { parent: string; pageSize?: number }): Promise<{ keys: { name: string; spec?: KeySpec }[] }>;
    getLexicon(req: { name: string }): Promise<{ title: string; lexicon?: NamingConvention["lexicon"] }>;
  };
  ruleSet?: {
    listRuleSets(req: { pageSize?: number }): Promise<{ ruleSets: { name: string; title: string }[] }>;
    renderRuleSet(req: { name: string }): Promise<RenderedPack>;
  };
  ruleSetEdgeClass?: {
    listRuleSetEdgeClasses(req: { parent: string }): Promise<{ edgeClasses: { name: string }[] }>;
  };
  ruleSetGroupKind?: {
    listRuleSetGroupKinds(req: { parent: string }): Promise<{ groupKinds: { name: string; groupKind?: { key: string; roles: string[] } }[] }>;
  };
  ruleSetAssert?: {
    listRuleSetAsserts(req: { parent: string }): Promise<{ asserts: { name: string; assertion?: { template: string; params?: { kind: string } } }[] }>;
  };
  drafts?: {
    createPackDraft(req: { parent: string; draftId: string; draft: { operations: PackOperation[] } }): Promise<PackDraft>;
    updatePackDraft(req: { draft: { name: string; operations: PackOperation[] }; updateMask: { paths: string[] } }): Promise<PackDraft>;
    getPackDraft(req: { name: string }): Promise<PackDraft>;
    tryPackDraft(req: { name: string }): Promise<Operation>;
    commitPackDraft(req: { name: string }): Promise<CommitPackDraftResponse>;
  };
  operations?: {
    waitOperation(req: { name: string }): Promise<Operation>;
  };
}

export interface PackPorts {
  // snapshot is the open design under the convention in effect, "" with none open.
  snapshot: () => Promise<string>;
  // convention is the convention in effect, as written, for Save on the open design's conventions.
  convention: () => Promise<NamingConvention | null>;
  download: (file: { filename: string; contentType: string; content: Uint8Array }) => void;
  // storage keeps drafts across a reload. Null keeps them for the page alone.
  storage: () => Storage | null;
  // committed hears a commit that wrote a stored pack, so the page reads the design again.
  committed?: () => void;
}

const STORAGE_PREFIX = "agni.packdraft.";

interface Stored {
  ops: JsonValue[];
  // server is the server draft's name once Try on every design made one.
  server?: string;
}

export function emptyPack(): PackState {
  const conv = { name: CONVENTIONS, label: "this design's conventions", kind: "conventions" as const };
  return { packs: [conv], pack: conv, rows: [], draft: 0, busy: false, error: "", tables: null, tried: "", canTryAll: false, focus: "" };
}

// PackPresenter holds the open pack, its parts and the draft, and asks the engine about them.
export class PackPresenter {
  private state = emptyPack();
  private ops: PackOperation[] = [];
  private server = "";
  // base is each part as the pack holds it, by kind and name, so an edit starts from it.
  private assignments = new Map<string, Assignment>();
  private ticket = 0;

  constructor(
    private clients: PackClients,
    private view: PackView,
    private ports: PackPorts,
  ) {}

  private push(patch: Partial<PackState>): void {
    this.state = { ...this.state, ...patch };
    this.view.setState(this.state);
  }

  current(): PackState {
    return this.state;
  }

  // reload lists the packs and reads the open one again.
  async reload(): Promise<void> {
    const packs: PackRef[] = [emptyPack().pack];
    try {
      for (const l of (await this.clients.lexicon?.listLexicons({ pageSize: 200 }))?.lexicons ?? []) {
        packs.push({ name: l.name, label: `lexicon ${l.title || l.name}`, kind: "lexicon" });
      }
      for (const r of (await this.clients.ruleSet?.listRuleSets({ pageSize: 200 }))?.ruleSets ?? []) {
        packs.push({ name: r.name, label: `rule set ${r.title || r.name}`, kind: "ruleset" });
      }
    } catch {
      // A host with no stored packs answers nothing, and the design's conventions remain.
    }
    const pack = packs.find((p) => p.name === this.state.pack.name) ?? packs[0];
    this.push({ packs });
    await this.open(pack.name);
  }

  // open reads a pack's parts and its draft from storage.
  async open(name: string): Promise<void> {
    const pack = this.state.packs.find((p) => p.name === name) ?? emptyPack().pack;
    const t = ++this.ticket;
    this.loadDraft(pack.name);
    this.push({ pack, busy: true, error: "", tables: null, tried: "", canTryAll: pack.kind !== "conventions" && !!this.clients.drafts });
    try {
      const rows = await this.readParts(pack);
      if (t !== this.ticket) return;
      this.push({ rows: this.marked(rows), draft: this.ops.length, busy: false });
    } catch (e) {
      if (t === this.ticket) this.push({ busy: false, error: messageOf(e) });
    }
  }

  private async readParts(pack: PackRef): Promise<PartRow[]> {
    this.assignments.clear();
    const row = (kind: PartKind, name: string, summary: string, extra: Partial<PartRow> = {}): PartRow => ({
      kind, name, summary, layer: "", edited: "", editable: true, overrides: [], yieldsTo: [], ...extra,
    });
    switch (pack.kind) {
      case "conventions": {
        const snapshot = await this.ports.snapshot();
        if (!snapshot) return [];
        const resp = await this.clients.property.listAssignments({ snapshot });
        return resp.assignments.map((e) => {
          const a = e.assignment;
          if (a) this.assignments.set(a.name, a);
          return row("assignment", a?.name ?? "", assignmentSummary(e), {
            layer: layerWord(e.layer) + (e.layerName ? ` (${e.layerName})` : ""),
            editable: e.layer !== ClaimLayer.BUILTIN,
            overrides: [...(a?.overrides ?? [])],
            yieldsTo: [...(a?.yieldsTo ?? [])],
          });
        });
      }
      case "lexicon": {
        const lex = this.clients.lexicon;
        if (!lex) return [];
        const [as, ks] = await Promise.all([lex.listLexiconAssignments({ parent: pack.name, pageSize: 1000 }), lex.listLexiconKeys({ parent: pack.name, pageSize: 1000 })]);
        const rows = as.assignments.map((x) => {
          const a = x.assignment;
          if (a) this.assignments.set(a.name, a);
          return row("assignment", a?.name ?? "", a ? summaryOf(a) : "", { overrides: [...(a?.overrides ?? [])], yieldsTo: [...(a?.yieldsTo ?? [])] });
        });
        for (const k of ks.keys) {
          const spec = k.spec;
          rows.push(row("key", k.name.split("/").pop() ?? k.name, spec ? `${spec.type}${spec.values.length ? ` (${spec.values.join(", ")})` : ""}` : ""));
        }
        return rows;
      }
      case "ruleset": {
        const { ruleSetEdgeClass: ecs, ruleSetGroupKind: gks, ruleSetAssert: ass } = this.clients;
        if (!ecs || !gks || !ass) return [];
        const [ec, gk, as] = await Promise.all([ecs.listRuleSetEdgeClasses({ parent: pack.name }), gks.listRuleSetGroupKinds({ parent: pack.name }), ass.listRuleSetAsserts({ parent: pack.name })]);
        const last = (n: string) => n.split("/").pop() ?? n;
        return [
          ...ec.edgeClasses.map((e) => row("edge class", last(e.name), "")),
          ...gk.groupKinds.map((g) => row("group kind", last(g.name), g.groupKind ? `key ${g.groupKind.key}, roles ${g.groupKind.roles.join(", ")}` : "")),
          ...as.asserts.map((a) => row("assert", last(a.name), a.assertion ? `${a.assertion.template} over ${a.assertion.params?.kind ?? ""}` : "")),
        ];
      }
    }
  }

  // marked sets each row's edited mark from the draft, and lists a part the draft adds.
  private marked(rows: PartRow[]): PartRow[] {
    const out = rows.map((r) => ({ ...r, edited: "" as PartRow["edited"] }));
    for (const op of this.ops) {
      const { kind, name, put } = partOf(op);
      const r = out.find((x) => x.kind === kind && x.name === name);
      if (r) {
        r.edited = put ? "put" : "remove";
        if (put && op.op.case === "putAssignment") {
          r.overrides = [...op.op.value.overrides];
          r.yieldsTo = [...op.op.value.yieldsTo];
          r.summary = summaryOf(op.op.value);
        }
      } else if (put) {
        out.push({ kind, name, summary: op.op.case === "putAssignment" ? summaryOf(op.op.value) : "", layer: "draft", edited: "put", editable: true, overrides: [], yieldsTo: [] });
      }
    }
    return out;
  }

  // focusAssignment opens the design's conventions and scrolls to an assignment, as a claim's source
  // asks (agni issue 2424).
  async focusAssignment(name: string): Promise<void> {
    if (this.state.pack.kind !== "conventions") await this.open(CONVENTIONS);
    this.push({ focus: name });
  }

  // setRanks changes an assignment's overrides and yields_to, the edit that settles an overlap.
  setRanks(name: string, overrides: string[], yieldsTo: string[]): void {
    const base = this.currentAssignment(name);
    if (!base) {
      this.push({ error: `no assignment ${name} to change` });
      return;
    }
    const next = clone(AssignmentSchema, base);
    next.overrides = overrides.filter(Boolean);
    next.yieldsTo = yieldsTo.filter(Boolean);
    this.edit(create(PackOperationSchema, { op: { case: "putAssignment", value: next } }));
  }

  // addAssignment adds an assignment that matches pattern and sets the given key=value pairs.
  addAssignment(name: string, pattern: string, sets: Record<string, string>): void {
    this.edit(create(PackOperationSchema, { op: { case: "putAssignment", value: create(AssignmentSchema, { name, match: [pattern], sets }) } }));
  }

  // addKey declares a key in a library's or the conventions' draft.
  addKey(name: string, type: string, values: string[]): void {
    this.edit(create(PackOperationSchema, { op: { case: "putKey", value: { name, spec: { type, values } } } }));
  }

  // remove drops a part.
  remove(kind: PartKind, name: string): void {
    const op = removeOp(kind, name);
    if (op) this.edit(op);
  }

  // discard drops the draft.
  discard(): void {
    this.ops = [];
    this.server = "";
    this.saveDraft();
    this.push({ rows: this.marked(this.state.rows), draft: 0, tables: null, tried: "" });
  }

  private currentAssignment(name: string): Assignment | undefined {
    for (let i = this.ops.length - 1; i >= 0; i--) {
      const op = this.ops[i].op;
      if (op.case === "putAssignment" && op.value.name === name) return op.value;
      if (op.case === "removeAssignment" && op.value === name) return undefined;
    }
    return this.assignments.get(name);
  }

  // edit adds op to the draft, replacing an earlier operation on the same part.
  private edit(op: PackOperation): void {
    const { kind, name } = partOf(op);
    this.ops = [...this.ops.filter((o) => !(partOf(o).kind === kind && partOf(o).name === name)), op];
    this.saveDraft();
    this.push({ rows: this.marked(this.state.rows), draft: this.ops.length, tables: null, tried: "", error: "" });
  }

  // tryHere runs the draft's assignment operations on the open design through CompareAssignments.
  async tryHere(): Promise<void> {
    const t = ++this.ticket;
    this.push({ busy: true, error: "" });
    try {
      const snapshot = await this.ports.snapshot();
      if (!snapshot) throw new Error("open a design to try the draft on it");
      if (this.ops.some((o) => o.op.case !== "putAssignment" && o.op.case !== "removeAssignment")) {
        throw new Error("this draft changes more than assignments, so try it on every design");
      }
      const operations = this.ops.map((o) =>
        o.op.case === "putAssignment" ? { op: { case: "put" as const, value: o.op.value } } : { op: { case: "remove" as const, value: o.op.value as string } },
      );
      const resp = await this.clients.property.compareAssignments({ snapshots: [snapshot], operations });
      if (t === this.ticket) this.push({ busy: false, tables: resp.tables, tried: "this design" });
    } catch (e) {
      if (t === this.ticket) this.push({ busy: false, error: messageOf(e) });
    }
  }

  // tryEverywhere keeps the draft on the server and tries it on every stored design that attaches the
  // pack, waiting for the operation.
  async tryEverywhere(): Promise<void> {
    const drafts = this.clients.drafts;
    const ops = this.clients.operations;
    if (!drafts || !ops || this.state.pack.kind === "conventions") return;
    const t = ++this.ticket;
    this.push({ busy: true, error: "" });
    try {
      const name = await this.serverDraft();
      let op = await drafts.tryPackDraft({ name });
      while (op.state === OperationState.QUEUED || op.state === OperationState.RUNNING) {
        op = await ops.waitOperation({ name: op.name });
      }
      if (op.state !== OperationState.DONE) throw new Error(op.error || "the try did not finish");
      const d = await drafts.getPackDraft({ name });
      const designs = d.lastTry?.designs ?? [];
      if (t === this.ticket) this.push({ busy: false, tables: d.lastTry?.tables ?? [], tried: designs.length ? designs.join(", ") : "no design attaches this pack" });
    } catch (e) {
      if (t === this.ticket) this.push({ busy: false, error: messageOf(e) });
    }
  }

  // serverDraft writes the draft to the server, making it the first time, and returns its name.
  private async serverDraft(): Promise<string> {
    const drafts = this.clients.drafts!;
    if (this.server) {
      try {
        await drafts.updatePackDraft({ draft: { name: this.server, operations: this.ops }, updateMask: { paths: ["operations"] } });
        return this.server;
      } catch {
        // The server lost it, such as after a commit elsewhere: make a new one.
      }
    }
    const d = await drafts.createPackDraft({ parent: this.state.pack.name, draftId: `viewer-${Date.now().toString(36)}`, draft: { operations: this.ops } });
    this.server = d.name;
    this.saveDraft();
    return d.name;
  }

  // commit writes a stored pack's next version, or downloads it as YAML for a linked pack.
  async commit(): Promise<void> {
    const drafts = this.clients.drafts;
    if (!drafts || this.state.pack.kind === "conventions") return;
    this.push({ busy: true, error: "" });
    try {
      const resp = await drafts.commitPackDraft({ name: await this.serverDraft() });
      if (resp.rendered) {
        this.ports.download({ filename: resp.rendered.filename, contentType: resp.rendered.contentType, content: resp.rendered.content });
      } else {
        this.ops = [];
        this.server = "";
        this.saveDraft();
        this.ports.committed?.();
      }
      await this.open(this.state.pack.name);
    } catch (e) {
      this.push({ busy: false, error: messageOf(e) });
    }
  }

  // save downloads the pack with the draft applied, as the project.yaml that holds it.
  async save(): Promise<void> {
    try {
      const pack = this.state.pack;
      let file: RenderedPack | undefined;
      if (pack.kind === "conventions") {
        const conv = clone(NamingConventionSchema, (await this.ports.convention()) ?? create(NamingConventionSchema, {}));
        conv.lexicon ??= create(NamingLexiconSchema);
        for (const op of this.ops) applyToLexicon(conv, op);
        file = await this.clients.library?.renderLibrary({ config: { lexicon: conv.lexicon }, title: conv.name });
      } else if (pack.kind === "lexicon") {
        const l = await this.clients.lexicon?.getLexicon({ name: pack.name });
        file = await this.clients.library?.renderLibrary({ config: { lexicon: l?.lexicon }, title: l?.title });
      } else {
        file = await this.clients.ruleSet?.renderRuleSet({ name: pack.name });
      }
      if (file) this.ports.download({ filename: file.filename, contentType: file.contentType, content: file.content });
    } catch (e) {
      this.push({ error: messageOf(e) });
    }
  }

  private storageKey(pack: string): string {
    return STORAGE_PREFIX + pack;
  }

  private loadDraft(pack: string): void {
    this.ops = [];
    this.server = "";
    const raw = this.ports.storage()?.getItem(this.storageKey(pack));
    if (!raw) return;
    try {
      const stored = JSON.parse(raw) as Stored;
      this.ops = stored.ops.map((o) => fromJson(PackOperationSchema, o));
      this.server = stored.server ?? "";
    } catch {
      this.ports.storage()?.removeItem(this.storageKey(pack));
    }
  }

  private saveDraft(): void {
    const key = this.storageKey(this.state.pack.name);
    const store = this.ports.storage();
    if (!store) return;
    if (this.ops.length === 0 && !this.server) {
      store.removeItem(key);
      return;
    }
    const stored: Stored = { ops: this.ops.map((o) => toJson(PackOperationSchema, o)), server: this.server || undefined };
    store.setItem(key, JSON.stringify(stored));
  }
}

// assignmentSummary says what an effective assignment selects and sets.
function assignmentSummary(e: EffectiveAssignment): string {
  return e.assignment ? summaryOf(e.assignment) : "";
}

// summaryOf says what an assignment selects and sets, in a line.
export function summaryOf(a: Assignment): string {
  const sel = a.nameIs ? `name ${a.nameIs}` : a.match.length ? `match ${a.match.join(" | ")}` : a.pin ? `pin ${a.pin.part}.${a.pin.pin}` : "";
  const sets = Object.entries(a.sets)
    .sort(([x], [y]) => x.localeCompare(y))
    .map(([k, v]) => `${k}=${v}`)
    .join(" ");
  return [sel, sets && `sets ${sets}`].filter(Boolean).join(" ");
}

// partOf names the part an operation changes, and whether it puts it.
export function partOf(op: PackOperation): { kind: PartKind; name: string; put: boolean } {
  switch (op.op.case) {
    case "putAssignment":
      return { kind: "assignment", name: op.op.value.name, put: true };
    case "removeAssignment":
      return { kind: "assignment", name: op.op.value, put: false };
    case "putKey":
      return { kind: "key", name: op.op.value.name, put: true };
    case "removeKey":
      return { kind: "key", name: op.op.value, put: false };
    case "putEdgeClass":
      return { kind: "edge class", name: op.op.value.name, put: true };
    case "removeEdgeClass":
      return { kind: "edge class", name: op.op.value, put: false };
    case "putGroupKind":
      return { kind: "group kind", name: op.op.value.name, put: true };
    case "removeGroupKind":
      return { kind: "group kind", name: op.op.value, put: false };
    case "putAssert":
      return { kind: "assert", name: op.op.value.name, put: true };
    case "removeAssert":
      return { kind: "assert", name: op.op.value, put: false };
  }
  return { kind: "assignment", name: "", put: false };
}

function removeOp(kind: PartKind, name: string): PackOperation | null {
  switch (kind) {
    case "assignment":
      return create(PackOperationSchema, { op: { case: "removeAssignment", value: name } });
    case "key":
      return create(PackOperationSchema, { op: { case: "removeKey", value: name } });
    case "edge class":
      return create(PackOperationSchema, { op: { case: "removeEdgeClass", value: name } });
    case "group kind":
      return create(PackOperationSchema, { op: { case: "removeGroupKind", value: name } });
    case "assert":
      return create(PackOperationSchema, { op: { case: "removeAssert", value: name } });
  }
}

// applyToLexicon applies an assignment or key operation to a convention, for Save.
function applyToLexicon(conv: NamingConvention, op: PackOperation): void {
  const lex = conv.lexicon!;
  switch (op.op.case) {
    case "putAssignment": {
      const v = op.op.value;
      const i = lex.assign.findIndex((a) => a.name === v.name);
      if (i >= 0) lex.assign[i] = v;
      else lex.assign.push(v);
      return;
    }
    case "removeAssignment": {
      const name = op.op.value;
      lex.assign = lex.assign.filter((a) => a.name !== name);
      return;
    }
    case "putKey":
      if (op.op.value.spec) lex.keys[op.op.value.name] = op.op.value.spec;
      return;
    case "removeKey":
      delete lex.keys[op.op.value];
      return;
  }
}
