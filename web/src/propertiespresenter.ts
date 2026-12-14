// PropertiesPresenter keeps what the Properties panel describes and pushes it (agni issue 902).
//
// It is its own presenter rather than more state on ViewerPresenter, which already holds too much
// (agni issue 390). It listens on channels the viewer presenter already fans out, which are sheets,
// the summary line, the conversion report, findings and the datasheet join. It also makes two reads
// of its own. It reads the design's IR under INVENTORY_PATHS once per open design, and it reads
// where a selected part or net is drawn, once per selection.

import type { MessageInitShape } from "@bufbuild/protobuf";
import type { ConversionReport, GetSummaryRequestSchema, GetSummaryResponse } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import type { Design } from "@panyam/agni-client/gen/agni/v1/ir/ir_pb";
import type { FindingsState, VerdictItem } from "./findings.js";
import type { EntityQueryItem } from "./query.js";
import {
  type DatasheetJoin,
  type Focus,
  INVENTORY_PATHS,
  type Inventory,
  type SelectionChecks,
  SERVED_QUERIES,
  inventoryFromDesign,
  propertiesFor,
} from "./properties.js";
import type { PropertiesView } from "./propertiespanel.js";
import { type Selection, sameSelection } from "./selection.js";
import type { FeatureSet } from "./measurefeatures.js";
import { type PartGap, partGaps } from "./partdistance.js";
import type { BoardPart, FootprintState } from "./footprint.js";
import type { SubjectRef } from "./router.js";
import { artifactUri } from "@agni/web-shared/uri.js";
import type { ExplainEntityResponse } from "@panyam/agni-client/gen/agni/v1/webapi/properties_pb";
import { type ClaimsState, claimsState } from "./claims.js";

export interface PropertiesSources {
  // getSummary calls DesignViewService.GetSummary for the design that uri names, on whichever engine
  // serves the page, and asks for readMask's paths. The source names the snapshot (agni issue
  // 1061).
  getSummary: (uri: string, readMask: string[]) => Promise<GetSummaryResponse>;
  // drawn reads what the sheet on screen draws, or null when no drawing is on screen.
  drawn: () => { refs: string[]; nets: string[] } | null;
  // drawnOn asks the engine which sheets draw a component or a net. Absent, the panel lists none.
  drawnOn?: (uri: string, sel: Selection) => Promise<string[]>;
  // ask runs a query on the engine serving the page and returns its rows' cells. The inventory gets
  // its pin names and test points this way, as the engine decides them (SERVED_QUERIES). Absent, or
  // failing, the panel shows no pin names and no test points rather than guessing them.
  ask?: (uri: string, query: string) => Promise<string[][]>;
  // check asks the selected rules about one net, part or pin alone (agni issue 897), null when no rule
  // is selected. Absent, the panel lists the run's findings for the selection instead.
  check?: (subject: SubjectRef) => Promise<{ verdicts: VerdictItem[]; notAsked: { name: string; reason: string }[] } | null>;
  // checkKey names what a check is asked under (the selected rules and the vocabulary), so the panel
  // asks again when it changes.
  checkKey?: () => string;
  // onInventory hears each design's inventory once it is read, and null when a new design clears it,
  // so another panel (the trace pickers, agni issue 1133) reads the same index rather than asking again.
  onInventory?: (inv: Inventory | null) => void;
  // onSelect hears every focus the panel takes, so a viewer room can tell agents what the reader
  // selected (agni issue 1173).
  onSelect?: (focus: Focus) => void;
  // boardFeatures asks for the design's board features, as the measuring tool does, so an area of
  // parts can say how far apart they sit (agni issue 2177). It answers null for a design with no
  // board. Absent, the panel gives no distances.
  boardFeatures?: () => Promise<FeatureSet | null>;
  // boardParts asks for each placed part's footprint size, side and height, so a selected part can say
  // how big it is (agni issue 2173). It answers null until the page has opened the board. Absent, the
  // panel gives no sizes.
  boardParts?: () => Promise<BoardPart[] | null>;
  // explain asks PropertyService.ExplainEntity about a selected net, part or pin, so the panel lists
  // its claims (agni issue 2424). Absent, or failing, the panel shows no claims section.
  explain?: (uri: string, subject: SubjectRef) => Promise<ExplainEntityResponse>;
}

// subjectOf returns the subject to ask a selection's checks about. It returns null for a bus, since
// no scope covers one.
export function subjectOf(sel: Selection): SubjectRef | null {
  switch (sel.kind) {
    case "net":
      return sel.net ? { kind: "net", ref: sel.net, pin: "" } : null;
    case "component":
      return sel.ref ? { kind: "component", ref: sel.ref, pin: "" } : null;
    case "pin":
      return sel.ref && sel.pin ? { kind: "pin", ref: sel.ref, pin: sel.pin } : null;
    default:
      return null;
  }
}

// areaSubjects names each part, loose pin and net in an area, so the engine can say which sheets
// draw any of them (agni issue 1589). A loose pin is "REF.PIN" in the area.
export function areaSubjects(sel: Selection): SubjectRef[] {
  const out: SubjectRef[] = [];
  for (const ref of sel.refs ?? []) out.push({ kind: "component", ref, pin: "" });
  for (const p of sel.pins ?? []) {
    const dot = p.lastIndexOf(".");
    if (dot > 0) out.push({ kind: "pin", ref: p.slice(0, dot), pin: p.slice(dot + 1) });
  }
  for (const net of sel.nets ?? []) out.push({ kind: "net", ref: net, pin: "" });
  return out;
}

// followSubjects names what a view locates a selection by. An area goes by its parts and loose pins,
// so a board view turns to their side and shows their pads' layers rather than every layer its nets
// run on (agni issue 2213). An area holding only wires goes by its nets.
export function followSubjects(sel: Selection): SubjectRef[] {
  if (sel.kind !== "area") {
    const s = subjectOf(sel);
    return s ? [s] : [];
  }
  const all = areaSubjects(sel);
  const placed = all.filter((s) => s.kind !== "net");
  return placed.length > 0 ? placed : all;
}

export class PropertiesPresenter {
  private mount = "";
  private path = "";
  private sheets: { id: string; name: string }[] = [];
  private activeSheet = "";
  private summary = "";
  private designName = "";
  private report: ConversionReport | null = null;
  private findings: FindingsState | null = null;
  private datasheet: DatasheetJoin | null = null;
  private inventory: Inventory | null = null;
  // inventoryKey names the design that owns the inventory or the fetch in flight. A slow answer can
  // arrive after the reader has left its design, and the key keeps it off the new one.
  private inventoryKey = "";
  // design is the open design as GetSummary read it, kept so the engine's answers can be folded into
  // the inventory when they arrive. served names the design whose engine answers were asked for.
  private design: Design | null = null;
  private servedKey = "";
  // servedWanted says a search asked for the engine's answers before the design's lists arrived, and
  // servedDone settles once this design's answers are in, or once there are none to wait for.
  private servedWanted = false;
  private servedDone = deferred();
  private focus: Focus = { level: "design" };
  private questions: EntityQueryItem[] = [];
  // located is where the selected entity is drawn, for the selection it was asked for, so an answer
  // that arrives after the reader moved on is dropped rather than shown against the new selection.
  private located: { sel: Selection; sheets: string[] } | null = null;
  // explained holds the claims the engine gave for a selection, kept until another is selected.
  private explained: { sel: Selection; claims: ClaimsState } | null = null;
  // checked is the selection's own check answer, kept with the selection and the rules it was asked
  // about. An answer is never shown once the reader has left its selection or the rules have
  // changed.
  private checked: { sel: Selection; key: string; value: SelectionChecks } | null = null;
  // apart is how far apart an area's parts sit, for the area it was measured for, with gaps null
  // while the board's features are on their way (agni issue 2177).
  private apart: { sel: Selection; gaps: PartGap[] | null } | null = null;
  // features is the open design's board features, asked once per design.
  private features: Promise<FeatureSet | null> | null = null;
  // parts is the open design's placed parts by ref, asked once per design after the board opens.
  private parts: Promise<Map<string, BoardPart> | null> | null = null;
  // footprint is how big the selected part is, for the part it was measured for.
  private footprint: { sel: Selection; state: FootprintState } | null = null;

  constructor(
    private readonly view: PropertiesView,
    private readonly src: PropertiesSources,
  ) {}

  // setSheets is the sheet channel. A new design resets the selection to the design and starts its
  // inventory read. A sheet focus follows the sheet on screen, since it names the sheet being
  // looked at. An entity focus does not move, since it names a thing rather than a place.
  setSheets(s: { mount: string; path: string; sheets: { id: string; name: string }[]; activeId: string }): void {
    const changed = s.mount !== this.mount || s.path !== this.path;
    this.mount = s.mount;
    this.path = s.path;
    this.sheets = s.sheets;
    this.activeSheet = s.activeId;
    if (changed) {
      this.focus = { level: "design" };
      this.located = null;
      this.checked = null;
      this.apart = null;
      this.features = null;
      this.parts = null;
      this.footprint = null;
      this.inventory = null;
      this.design = null;
      this.servedKey = "";
      this.servedWanted = false;
      this.servedDone.resolve();
      this.servedDone = deferred();
      this.src.onInventory?.(null);
      this.designName = "";
      this.datasheet = null;
      void this.loadInventory();
    } else if (this.focus.level === "sheet" && s.activeId) {
      this.focus = { level: "sheet", sheetId: s.activeId };
    }
    this.push();
    // A part selected before the board opened is measured once the canvas shows the board.
    if (!changed && s.activeId === "board" && this.focus.level === "entity" && this.footprint?.state === "unopened") void this.measureFootprint(this.focus.sel);
  }

  // reloadInventory reads the inventory again after the vocabulary changed. The read stamps a net's
  // roles and a part's classes under the convention it names.
  reloadInventory(): void {
    this.checked = null;
    this.servedKey = "";
    void this.loadInventory();
  }

  setSummary(text: string): void {
    this.summary = text;
    this.push();
  }

  setReport(report: ConversionReport | null): void {
    this.report = report;
    this.push();
  }

  setFindings(state: FindingsState): void {
    const runEnded = (this.findings?.running ?? false) && !state.running;
    this.findings = state;
    this.push();
    // The answer was asked under a rule selection and a vocabulary, and either may have changed
    // with this push. A failed answer is asked again when a run ends. A selection's check is queued
    // on a worker, and a cancelled run ends that worker (agni issue 918). A design that cannot be
    // checked at all fails once per run rather than on every push.
    const failedByRun = runEnded && this.checked?.value.state === "failed";
    if (this.focus.level === "entity" && this.checked && (this.checked.key !== this.checkKey() || failedByRun)) void this.check(this.focus.sel);
  }

  setDatasheet(join: DatasheetJoin): void {
    this.datasheet = join;
    this.push();
  }

  // setQuestions takes the served questions about a selection, for the Ask rows to list.
  setQuestions(questions: EntityQueryItem[]): void {
    this.questions = questions;
    this.push();
  }

  select(focus: Focus): void {
    this.focus = focus;
    this.push();
    this.src.onSelect?.(focus);
    if (focus.level === "entity") {
      void this.loadServed();
      void this.locate(focus.sel);
      void this.explain(focus.sel);
      void this.check(focus.sel);
      void this.measureApart(focus.sel);
      void this.measureFootprint(focus.sel);
    }
  }

  // selectEntity is a pick from the drawing or a result cell, made on the sheet on screen.
  selectEntity(sel: Selection): void {
    this.select({ level: "entity", sel, sheetId: this.activeSheet || undefined });
  }

  // selectSheet is a click on empty space, which names the sheet the reader is looking at.
  selectSheet(): void {
    this.select(this.activeSheet ? { level: "sheet", sheetId: this.activeSheet } : { level: "design" });
  }

  selectDesign(): void {
    this.select({ level: "design" });
  }

  currentFocus(): Focus {
    return this.focus;
  }

  // pinNets lists a part's pins and the nets they connect to, from this panel's inventory, so an
  // area can name every net it touches (agni issue 904). Empty until the inventory arrives.
  pinNets(ref: string): { pin: string; net: string }[] {
    return this.inventory?.pinsOf.get(ref) ?? [];
  }

  // activeSheetId is the sheet on screen, as the sheet channel last said.
  activeSheetId(): string {
    return this.activeSheet;
  }

  // explain asks for a selected net's, part's or pin's claims. A bus and an area have none of their
  // own.
  private async explain(sel: Selection): Promise<void> {
    if (this.explained && sameSelection(this.explained.sel, sel)) return;
    this.explained = null;
    const subject = subjectOf(sel);
    if (!this.src.explain || !this.mount || !this.path || !subject) return;
    try {
      const resp = await this.src.explain(artifactUri(this.mount, this.path), subject);
      if (!this.isSelected(sel)) return;
      this.explained = { sel, claims: claimsState(resp, subject.ref) };
    } catch {
      return;
    }
    this.push();
  }

  // locate asks where a selected part or net is drawn. A pin is described under its part and a bus by
  // its members, so neither asks.
  private async locate(sel: Selection): Promise<void> {
    if (this.located && sameSelection(this.located.sel, sel)) return;
    this.located = null;
    if (!this.src.drawnOn || !this.mount || !this.path) return;
    if (sel.kind !== "component" && sel.kind !== "net") return;
    try {
      const sheets = await this.src.drawnOn(artifactUri(this.mount, this.path), sel);
      if (!this.isSelected(sel)) return;
      this.located = { sel, sheets };
    } catch {
      if (!this.isSelected(sel)) return;
      this.located = { sel, sheets: [] };
    }
    this.push();
  }

  // measureApart works out how far apart an area's parts sit on the board, in the page, from the
  // features the measuring tool reads. A part the board does not place is left out.
  private async measureApart(sel: Selection): Promise<void> {
    if (!this.src.boardFeatures || sel.kind !== "area" || (sel.refs?.length ?? 0) < 2) return;
    if (this.apart && sameSelection(this.apart.sel, sel)) return;
    this.apart = { sel, gaps: null };
    this.push();
    let gaps: PartGap[] = [];
    try {
      this.features ??= this.src.boardFeatures();
      const set = await this.features;
      if (set) gaps = partGaps(set, sel.refs ?? []);
    } catch {
      this.features = null;
    }
    if (!this.isSelected(sel)) return;
    this.apart = { sel, gaps };
    this.push();
  }

  // measureFootprint looks up how big a selected part is on the board. The parts are asked once per
  // design, and not before the page has opened the board.
  private async measureFootprint(sel: Selection): Promise<void> {
    // A design with no board sheet has no footprint to measure.
    if (!this.src.boardParts || sel.kind !== "component" || !sel.ref || !this.sheets.some((s) => s.id === "board")) return;
    if (this.footprint && sameSelection(this.footprint.sel, sel) && this.footprint.state !== "unopened") return;
    this.footprint = { sel, state: null };
    this.push();
    let state: FootprintState;
    try {
      this.parts ??= this.src.boardParts().then((ps) => (ps ? new Map(ps.map((p) => [p.ref, p])) : null));
      const parts = await this.parts;
      if (!parts) this.parts = null;
      state = parts ? (parts.get(sel.ref) ?? "unplaced") : "unopened";
    } catch {
      this.parts = null;
      state = undefined;
    }
    if (!this.isSelected(sel)) return;
    this.footprint = { sel, state };
    this.push();
  }

  // footprintState is the selected part's size for the panel, undefined where nothing measures it.
  private footprintState(): FootprintState {
    if (this.focus.level !== "entity" || !this.footprint || !sameSelection(this.footprint.sel, this.focus.sel)) return undefined;
    return this.footprint.state;
  }

  // partGaps is the area's distances for the panel: undefined where nothing measures them, and null
  // while they are on their way.
  private partGaps(): PartGap[] | null | undefined {
    if (this.focus.level !== "entity" || !this.apart || !sameSelection(this.apart.sel, this.focus.sel)) return undefined;
    return this.apart.gaps;
  }

  private checkKey(): string {
    return this.src.checkKey?.() ?? "";
  }

  // check asks the selected rules about the selection alone (agni issue 897). An answer arriving after
  // the reader moved on, or after the rules changed, is dropped, since the next ask is already out.
  private async check(sel: Selection): Promise<void> {
    const subject = subjectOf(sel);
    if (!this.src.check || !subject) {
      this.checked = null;
      return;
    }
    const key = this.checkKey();
    if (this.checked && sameSelection(this.checked.sel, sel) && this.checked.key === key && this.checked.value.state !== "failed") return;
    this.checked = { sel, key, value: { state: "asking" } };
    this.push();
    let value: SelectionChecks;
    try {
      const r = await this.src.check(subject);
      value = r ? { state: "answered", verdicts: r.verdicts, notAsked: r.notAsked } : { state: "no-rules" };
    } catch (e) {
      value = { state: "failed", error: e instanceof Error ? e.message : String(e) };
    }
    if (!this.isSelected(sel) || this.checked?.key !== key || !sameSelection(this.checked.sel, sel)) return;
    this.checked = { sel, key, value };
    this.push();
  }

  // checks returns the selection's check answer for the panel. It is undefined where nothing asks,
  // and the panel then falls back to the run's findings.
  private checks(): SelectionChecks | undefined {
    if (this.focus.level !== "entity" || !this.checked) return undefined;
    return sameSelection(this.checked.sel, this.focus.sel) ? this.checked.value : undefined;
  }

  // drawnOn says where the selection is drawn, for the panel. It is undefined without an engine to
  // ask, and null while the answer is on its way.
  private drawnOn(): string[] | null | undefined {
    if (!this.src.drawnOn) return undefined;
    if (this.focus.level !== "entity") return null;
    return this.located && sameSelection(this.located.sel, this.focus.sel) ? this.located.sheets : null;
  }

  private isSelected(sel: Selection): boolean {
    return this.focus.level === "entity" && sameSelection(this.focus.sel, sel);
  }

  // loadInventory reads the design's own lists, which the find box, the trace pickers and the panel
  // read. The engine's answers about it come later, when a selection first needs them (loadServed).
  private async loadInventory(): Promise<void> {
    if (!this.mount || !this.path) return;
    const key = artifactUri(this.mount, this.path);
    this.inventoryKey = key;
    try {
      const resp = await this.src.getSummary(key, ["name", ...INVENTORY_PATHS]);
      if (this.inventoryKey !== key) return;
      this.designName = resp.name;
      this.design = resp.design ?? null;
      this.inventory = this.design ? inventoryFromDesign(this.design) : null;
      if (!this.design) this.servedDone.resolve();
    } catch {
      // A design whose IR cannot be read still has a drawing and findings to describe, so the panel
      // goes on without the inventory and says so per entity.
      if (this.inventoryKey !== key) return;
      this.design = null;
      this.inventory = null;
      this.servedDone.resolve();
    }
    this.src.onInventory?.(this.inventory);
    this.push();
    // A selection or a search made before the design's lists arrived asks for the engine's answers now.
    if (this.focus.level === "entity" || this.servedWanted) void this.loadServed();
  }

  // askServed asks the engine for its answers about the open design, for a reader about to read them
  // outside this panel, as the find box's pin names are.
  // It settles once the answers are in the inventory, or at once when the page asks no engine.
  askServed(): Promise<void> {
    this.servedWanted = true;
    if (!this.src.ask) this.servedDone.resolve();
    void this.loadServed();
    return this.servedDone.promise;
  }

  // loadServed asks the engine for its answers about the open design, pin names and test points (agni
  // issue 1045), once per open and only once a selection or a search reads them. Each question builds
  // the engine's model on the server, about 16 MB on a large board, so an open that only looks at the
  // drawing asks neither (agni issue 2319).
  private async loadServed(): Promise<void> {
    const key = this.inventoryKey;
    if (!this.src.ask || !this.design || !key || this.servedKey === key) return;
    this.servedKey = key;
    const asked = (q: string) => this.src.ask!(key, q).catch(() => [] as string[][]);
    const [names, tps] = await Promise.all([asked(SERVED_QUERIES.pinNames), asked(SERVED_QUERIES.testPoints)]);
    if (this.inventoryKey !== key || !this.design) return;
    this.inventory = inventoryFromDesign(this.design, {
      pinNames: names.map((c) => [c[0] ?? "", c[1] ?? "", c[2] ?? ""] as [string, string, string]),
      testPoints: tps.map((c) => c[0] ?? ""),
    });
    this.src.onInventory?.(this.inventory);
    this.push();
    this.servedDone.resolve();
  }

  private push(): void {
    const state = propertiesFor({
        focus: this.focus,
        designName: this.designName || this.path.split("/").pop() || "",
        summary: this.summary,
        sheets: this.sheets,
        report: this.report,
        inventory: this.inventory,
        findings: this.findings,
        datasheet: this.datasheet,
        drawn: this.focus.level === "sheet" && this.focus.sheetId === this.activeSheet ? this.src.drawn() : null,
        questions: this.questions,
        drawnOn: this.drawnOn(),
        checks: this.checks(),
        partGaps: this.partGaps(),
        footprint: this.footprintState(),
      });
    if (this.explained && this.focus.level === "entity" && sameSelection(this.explained.sel, this.focus.sel)) {
      state.claims = this.explained.claims;
    }
    this.view.setState(state);
  }
}

// deferred is a promise with its resolve, settled once.
function deferred(): { promise: Promise<void>; resolve: () => void } {
  let resolve = () => {};
  const promise = new Promise<void>((r) => (resolve = r));
  return { promise, resolve };
}
