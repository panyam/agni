// DiffPresenter coordinates the visual diff (WS9-005). Two files are compared once
// (DiffDesigns), their sheet lists are paired by name, and each side of the current pair
// renders as an SVG sheet with a highlight overlay per change class, through the same
// HighlightSheet path the single-file viewer uses for findings. Like ViewerPresenter it is
// framework-neutral (C3), talking to the sides through DiffRenderView and pushing DiffState to
// the panel. It is independent of ViewerPresenter, so the single-file viewer keeps its own
// file, sheet and highlight state while a diff is open.

import { snapshots } from "./api.js";
import type { OverlayConfig } from "@panyam/agni-client/gen/agni/v1/webapi/config_pb";
import type { SnapshotSource } from "./snapshots.js";
import type { Client } from "@connectrpc/connect";
import { artifactUri } from "@agni/web-shared/uri.js";
import { DesignViewService, SheetFormat, SymbolSource } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { DiffService, type DiffDesignsResponse } from "@panyam/agni-client/gen/agni/v1/webapi/diff_pb";
import type { PackedSheet } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import type { HighlightSpec } from "./highlights.js";
import { toRenderable } from "./packed.js";
import { mergeBoardChunks } from "./boardchunks.js";
import { boundsOfVertices } from "./camera.js";
import {
  changedItems,
  checkAlignment,
  focusSpecs,
  ghostSpecs,
  itemId,
  legendEntries,
  pairSheets,
  sideSpecs,
  svgFrame,
  type ChangedItem,
  type DiffSide,
  type Frame,
  type LegendEntry,
  type SheetPair,
} from "./diff.js";

type DiffClient = Client<typeof DiffService>;
type DesignClient = Client<typeof DesignViewService>;

// DiffFileRef names one side's file by mount and path, and artifactUri turns it into the URI
// that each RPC takes. design names the stored design the file is the entry of, "designs/<id>", when
// the side is one, and the side is then read by that name (agni issue 2566).
export interface DiffFileRef {
  mount: string;
  path: string;
  design?: string;
}

// DiffSideView is the command-down interface for one side's canvas. In WebGL (agni issue 1335) a
// side draws a packed sheet with showPacked and lights it with setHighlights, which it resolves over
// the keys it holds, and the union canvas draws the old revision's removed parts with setGhost. setOverlay stacks a
// highlight overlay framed like the sheet ("" clears), and showPlaceholder replaces the sheet
// when the pair has none on this side or it failed to render. showSvg and showPlaceholder each
// hide the other. reveal pans and zooms to the current overlay's content (the focused item,
// WS9-006) and is a no-op with nothing highlighted. Camera math is kept in the view (C3).
export interface DiffSideView {
  showSvg(markup: string): void;
  setOverlay(markup: string): void;
  // setOverlays stacks several overlay documents ([] clears). The union canvas uses it for b's
  // highlight overlay plus a's removed-ghost overlay (WS9-007).
  setOverlays(markups: string[]): void;
  showPlaceholder(text: string): void;
  reveal(): void;
  showPacked(sheet: PackedSheet): void;
  setHighlights(specs: HighlightSpec[]): void;
  setGhost(sheet: PackedSheet | null, specs: HighlightSpec[]): void;
}

// DiffRenderView is the diff view, holding the two sides, one busy indicator, and the
// side-by-side or single-canvas arrangement (WS9-007). In overlay mode the view shows only the
// a-side canvas, full width and relabeled, and the presenter renders the union into it.
export interface DiffRenderView {
  a: DiffSideView;
  b: DiffSideView;
  setBusy(busy: boolean): void;
  setOverlayMode(on: boolean): void;
}

// DiffMode is the diff canvas arrangement, either two synced panes or the union on one canvas.
export type DiffMode = "side" | "overlay";

// DiffState is what the diff panels render, and one state feeds both the chrome bar and the
// changes panel. selected is the focused item (WS9-006). error is set when the comparison
// itself failed, and then pairs is empty.
export interface DiffState {
  active: boolean;
  aLabel: string;
  bLabel: string;
  pairs: SheetPair[];
  activePair: number; // index into pairs, -1 when none
  legend: LegendEntry[];
  items: ChangedItem[];
  selected: string; // itemId of the focused item, "" when none
  // overlayOk says whether the union mode is offered for the CURRENT pair, and overlayReason
  // (set only when not ok) explains the disabled toggle.
  mode: DiffMode;
  overlayOk: boolean;
  overlayReason: string;
  error: string;
}

// emptyDiffState is the inactive state (no comparison open).
export function emptyDiffState(): DiffState {
  return {
    active: false,
    aLabel: "",
    bLabel: "",
    pairs: [],
    activePair: -1,
    legend: [],
    items: [],
    selected: "",
    mode: "side",
    overlayOk: false,
    overlayReason: "",
    error: "",
  };
}

export class DiffPresenter {
  private aRef: DiffFileRef = { mount: "", path: "" };
  private bRef: DiffFileRef = { mount: "", path: "" };
  // Each side renders in the layout the server chose for that design (the effective layout
  // of a plain open), so a faithful-geometry file and a netlist-only one both draw.
  private aLayout = "";
  private bLayout = "";
  private componentStatus: Record<string, string> = {};
  private netStatus: Record<string, string> = {};
  private pairs: SheetPair[] = [];
  private activePair = -1;
  private legend: LegendEntry[] = [];
  private items: ChangedItem[] = [];
  // focusItem is the emphasized changed item (null means selected is ""). While set, the
  // overlays show only it instead of every change.
  private focusItem: ChangedItem | null = null;
  private active = false;
  private error = "";
  // The presenter retains the current pair's sheet documents in docA and docB. null means a
  // placeholder showing errA or errB. The mode toggle (WS9-007) then redraws from memory and
  // re-fetches only the overlays. The documents' frames and the response's shared placements are
  // the alignment evidence behind overlayOk and overlayReason.
  private mode: DiffMode = "side";
  private docA: string | null = null;
  private docB: string | null = null;
  private errA = "";
  private errB = "";
  private frameA: Frame | null = null;
  private frameB: Frame | null = null;
  // gl says this comparison draws in WebGL, chosen when it opens from the canvas's renderer (agni
  // issue 1335). It then retains each side's packed sheet beside its marker in docA or docB.
  private gl = false;
  private packedA: PackedSheet | null = null;
  private packedB: PackedSheet | null = null;
  private placementsA: DiffDesignsResponse["sharedPlacementsA"] = {};
  private placementsB: DiffDesignsResponse["sharedPlacementsB"] = {};
  private overlayOk = false;
  private overlayReason = "";

  constructor(
    private readonly diff: DiffClient,
    private readonly designs: DesignClient,
    private readonly view: DiffRenderView,
    private readonly onState: (s: DiffState) => void,
    // snaps names each side's snapshot (agni issue 1061). It is the page's registry unless a test
    // hands one in. A comparison draws, so each side's sheets come from its snapshot under no
    // overlay. The viewer draws from that snapshot too.
    private readonly snaps: SnapshotSource = snapshots(),
    // overlay is the convention the page's vocabulary bar shows. The diff itself is asked under it, so
    // Compare reads a design as the rest of the page does (agni issue 1275).
    private readonly overlay: () => OverlayConfig | undefined = () => undefined,
    // renderer is the renderer a comparison draws in, the canvas's own, read when it opens.
    private readonly renderer: () => "svg" | "webgl" = () => "svg",
  ) {}

  private snap(r: DiffFileRef): Promise<string> {
    return this.snaps.of(artifactUri(r.mount, r.path));
  }

  private label(r: DiffFileRef): string {
    return `${r.mount}:${r.path}`;
  }

  private pushState(): void {
    this.onState({
      active: this.active,
      aLabel: this.label(this.aRef),
      bLabel: this.label(this.bRef),
      pairs: this.pairs,
      activePair: this.activePair,
      legend: this.legend,
      items: this.items,
      selected: this.focusItem ? itemId(this.focusItem) : "",
      mode: this.mode,
      overlayOk: this.overlayOk,
      overlayReason: this.overlayReason,
      error: this.error,
    });
  }

  // open runs the comparison. One DiffDesigns call fetches the report and highlight maps and
  // one GetSummary per side fetches the sheet lists, then the first pair with both sides present
  // renders (else the first pair). Either file failing to diff or load fails the whole open,
  // as the RPC has no partial diff, and the panel shows the error over two placeholders.
  async open(a: DiffFileRef, b: DiffFileRef): Promise<void> {
    this.gl = this.renderer() === "webgl";
    this.aRef = a;
    this.bRef = b;
    for (const r of [a, b]) if (r.design) this.snaps.nameDesign?.(artifactUri(r.mount, r.path), r.design);
    this.view.setBusy(true);
    try {
      const cfg = this.overlay();
      const [sa, sb] = await Promise.all([this.snaps.of(artifactUri(a.mount, a.path), cfg), this.snaps.of(artifactUri(b.mount, b.path), cfg)]);
      const [resp, da, db] = await Promise.all([
        this.diff.diffDesigns({ aSnapshot: sa, bSnapshot: sb }),
        this.designs.getSummary({ snapshot: sa, layout: "" }),
        this.designs.getSummary({ snapshot: sb, layout: "" }),
      ]);
      this.componentStatus = resp.componentStatus;
      this.netStatus = resp.netStatus;
      this.placementsA = resp.sharedPlacementsA;
      this.placementsB = resp.sharedPlacementsB;
      this.mode = "side";
      this.aLayout = da.layout;
      this.bLayout = db.layout;
      this.pairs = pairSheets(da.sheets, db.sheets);
      const both = this.pairs.findIndex((p) => p.aId && p.bId);
      this.activePair = both >= 0 ? both : this.pairs.length > 0 ? 0 : -1;
      this.legend = legendEntries(resp.report);
      this.items = changedItems(resp);
      this.focusItem = null;
      this.error = "";
      this.active = true;
      this.pushState();
      if (this.activePair >= 0) await this.showPair(this.activePair);
    } catch (e) {
      this.active = true;
      this.error = String(e);
      this.pairs = [];
      this.activePair = -1;
      this.legend = [];
      this.items = [];
      this.focusItem = null;
      this.view.a.showPlaceholder("comparison failed");
      this.view.b.showPlaceholder("comparison failed");
      this.pushState();
    } finally {
      this.view.setBusy(false);
    }
  }

  // selectItem focuses one changed item for the changes panel. The overlays emphasize only it
  // and the view reveals its location. When the current pair does not show the item, it first
  // switches to the first pair that does. A net that crosses sheets shows on the top sheet only
  // through its sheet pins, so such a net goes to the first pair below the top (index 0) that shows
  // it, from the top pair or from a pair that doesn't show it (agni issue 1560). An item with no
  // sheet entries (no geometry) keeps the current pair. Clicking the focused item again clears the
  // focus. An explicit pair (a sheet-badge click) never toggles off, matching the findings panel's
  // badges.
  async selectItem(id: string, pair?: number): Promise<void> {
    const item = this.items.find((i) => itemId(i) === id);
    const toggleOff = !item || (this.focusItem !== null && itemId(this.focusItem) === id && pair === undefined);
    this.focusItem = toggleOff ? null : item!;
    let target = pair ?? this.activePair;
    if (!toggleOff && pair === undefined) {
      const shown = (p: SheetPair) => this.pairShowsItem(p, item!);
      // A net goes to a sheet on the side the view reveals it on, since a rename's old and new names
      // can sit on different sheets.
      const old = item!.cls === "removed" || item!.cls === "deleted";
      const revealedOn = (p: SheetPair) => (old ? p.aId !== "" && item!.aSheets.includes(p.aId) : p.bId !== "" && item!.bSheets.includes(p.bId));
      const below = item!.kind === "net" ? this.pairs.findIndex((p, i) => i > 0 && revealedOn(p)) : -1;
      if (this.activePair === 0 && below > 0) target = below;
      else if (!shown(this.pairs[this.activePair])) {
        const i = below > 0 ? below : this.pairs.findIndex(shown);
        if (i >= 0) target = i;
      }
    }
    const pairChanged = target !== this.activePair && target >= 0 && target < this.pairs.length;
    if (pairChanged) this.activePair = target;
    this.pushState();
    if (pairChanged) await this.showPair(this.activePair);
    else await this.refreshOverlays();
    if (!toggleOff) this.revealFocus(this.focusItem!);
  }

  private pairShowsItem(p: SheetPair | undefined, item: ChangedItem): boolean {
    if (!p) return false;
    return (p.aId !== "" && item.aSheets.includes(p.aId)) || (p.bId !== "" && item.bSheets.includes(p.bId));
  }

  // revealFocus asks the side that owns the focused item to center on it, the old side for
  // removed/deleted entities and the new side otherwise. The view mirrors the camera to its
  // sibling so both panes center there. In overlay mode everything draws on the a-canvas, so
  // that is always the target.
  private revealFocus(item: ChangedItem): void {
    if (this.mode === "overlay") {
      this.view.a.reveal();
      return;
    }
    const side = item.cls === "removed" || item.cls === "deleted" ? this.view.a : this.view.b;
    side.reveal();
  }

  // setMode switches between the two synced panes and the single union canvas (WS9-007),
  // redrawing the retained sheet documents and re-fetching only the overlays. Entering overlay
  // mode on an unaligned pair is ignored, since the UI disables that toggle with the reason.
  async setMode(mode: DiffMode): Promise<void> {
    if (mode === this.mode) return;
    if (mode === "overlay" && !this.overlayOk) return;
    this.mode = mode;
    this.pushState();
    const p = this.pairs[this.activePair];
    if (!p) return;
    this.view.setBusy(true);
    try {
      if (this.mode === "overlay") {
        await this.renderUnion(p);
      } else {
        this.view.setOverlayMode(false);
        this.showDoc("a");
        this.showDoc("b");
        await this.refreshOverlays();
      }
    } finally {
      this.view.setBusy(false);
    }
  }

  // selectPair shows another sheet pair for the selector. An out-of-range index is ignored
  // rather than clearing the view.
  async selectPair(i: number): Promise<void> {
    if (i < 0 || i >= this.pairs.length || i === this.activePair) return;
    this.activePair = i;
    this.pushState();
    await this.showPair(i);
  }

  // sides is the open comparison's two designs, old then new, or null when none is open or it failed.
  // The Tables panel asks for the comparison's table and each side's checks from them (agni issue 898).
  sides(): { a: DiffFileRef; b: DiffFileRef } | null {
    return this.active && this.error === "" ? { a: this.aRef, b: this.bRef } : null;
  }

  // close ends the comparison and resets to the inactive state. It only clears the
  // presenter's state, and the host closes the dock panel.
  close(): void {
    this.aRef = { mount: "", path: "" };
    this.bRef = { mount: "", path: "" };
    this.componentStatus = {};
    this.netStatus = {};
    this.pairs = [];
    this.activePair = -1;
    this.legend = [];
    this.items = [];
    this.focusItem = null;
    this.mode = "side";
    this.docA = this.docB = null;
    this.packedA = this.packedB = null;
    this.frameA = this.frameB = null;
    this.placementsA = {};
    this.placementsB = {};
    this.overlayOk = false;
    this.overlayReason = "";
    this.active = false;
    this.error = "";
    this.pushState();
  }

  // showPair renders one sheet pair. It fetches and retains both documents with their frames,
  // which the alignment check and the mode toggle both need, re-judges overlay availability,
  // and draws in the active mode. An unaligned pair in overlay mode falls back to side-by-side,
  // and the state carries the reason.
  private async showPair(i: number): Promise<void> {
    const p = this.pairs[i];
    if (!p) return;
    this.view.setBusy(true);
    try {
      await Promise.all([this.fetchDoc("a", p), this.fetchDoc("b", p)]);
      const verdict = checkAlignment(p, this.placementsA, this.placementsB, this.frameA, this.frameB);
      this.overlayOk = verdict.ok;
      this.overlayReason = verdict.reason;
      if (this.mode === "overlay" && !this.overlayOk) this.mode = "side";
      this.pushState();
      if (this.mode === "overlay") {
        await this.renderUnion(p);
      } else {
        this.view.setOverlayMode(false);
        this.showDoc("a");
        this.showDoc("b");
        await this.refreshOverlays();
      }
    } finally {
      this.view.setBusy(false);
    }
  }

  // fetchDoc loads one side's sheet document into its retained slot. A missing sheet or a
  // failed render retains null plus the placeholder text instead.
  private async fetchDoc(side: DiffSide, p: SheetPair): Promise<void> {
    const sheetId = side === "a" ? p.aId : p.bId;
    const ref = side === "a" ? this.aRef : this.bRef;
    const layout = side === "a" ? this.aLayout : this.bLayout;
    let doc: string | null = null;
    let packed: PackedSheet | null = null;
    let err = `no sheet "${p.name}" in ${side.toUpperCase()}`;
    if (sheetId) {
      try {
        // A packed board comes as chunks, every layer in one answer (agni issue 2016), and draws
        // merged, as the canvas draws it.
        const board = this.gl && sheetId === "board";
        const resp = await this.designs.getSheet({
          snapshot: await this.snap(ref),
          sheet: sheetId,
          layout,
          format: this.gl ? SheetFormat.PACKED : SheetFormat.SVG,
          symbols: SymbolSource.GLYPH,
          ...(board ? { firstLayers: { chosen: true, hidden: [] } } : {}),
        });
        if (board) {
          packed = mergeBoardChunks(resp.layerSheets ?? []);
          doc = "";
        } else if (resp.content.case === "packed") {
          packed = resp.content.value;
          doc = "";
        } else {
          doc = resp.content.case === "svg" ? resp.content.value : "";
        }
      } catch (e) {
        err = `error: ${String(e)}`;
      }
    }
    const frame = packed ? packedFrame(packed) : doc ? svgFrame(doc) : null;
    if (side === "a") {
      this.docA = doc;
      this.packedA = packed;
      this.errA = err;
      this.frameA = frame;
    } else {
      this.docB = doc;
      this.packedB = packed;
      this.errB = err;
      this.frameB = frame;
    }
  }

  // showDoc shows one side's retained document, or its placeholder.
  private showDoc(side: DiffSide): void {
    const v = side === "a" ? this.view.a : this.view.b;
    const doc = side === "a" ? this.docA : this.docB;
    const packed = side === "a" ? this.packedA : this.packedB;
    if (packed) {
      v.showPacked(packed);
      v.setGhost(null, []);
    } else if (doc !== null) v.showSvg(doc);
    else v.showPlaceholder(side === "a" ? this.errA : this.errB);
  }

  // renderUnion draws the union (WS9-007) into the a-canvas. b's document is the neutral base,
  // since it holds the unchanged, added and changed geometry, and b's highlight overlay and a's
  // removed-ghost overlay stack above it. A pair with no b side is never aligned, so the null
  // guard should be unreachable.
  private async renderUnion(p: SheetPair): Promise<void> {
    this.view.setOverlayMode(true);
    if (this.docB === null) {
      this.view.a.showPlaceholder(this.errB);
      return;
    }
    if (this.packedB) this.view.a.showPacked(this.packedB);
    else this.view.a.showSvg(this.docB);
    await this.sendUnionOverlays(p);
  }

  // sendUnionOverlays fetches the union canvas's two layers, b's specs on b's sheet and the
  // removed/deleted ghosts on a's sheet. The ghosts sit in place because the frames are aligned.
  // A focused item narrows both layers as it does the side-by-side overlays.
  private async sendUnionOverlays(p: SheetPair): Promise<void> {
    const bSpecs = this.specsFor("b");
    const gSpecs = this.focusItem
      ? this.focusItem.cls === "removed" || this.focusItem.cls === "deleted"
        ? focusSpecs(this.focusItem, "a")
        : []
      : ghostSpecs(this.componentStatus, this.netStatus);
    // WebGL lights b's specs over the keys it holds and draws a's ghosts from a's packed sheet.
    if (this.packedB) {
      this.view.a.setHighlights(bSpecs);
      this.view.a.setGhost(this.packedA, gSpecs);
      return;
    }
    const [bo, go] = await Promise.all([
      bSpecs.length > 0 && p.bId ? this.fetchOverlay(this.bRef, this.bLayout, p.bId, bSpecs) : Promise.resolve(""),
      gSpecs.length > 0 && p.aId ? this.fetchOverlay(this.aRef, this.aLayout, p.aId, gSpecs) : Promise.resolve(""),
    ]);
    this.view.a.setOverlays([bo, go].filter((m) => m !== ""));
  }

  // specsFor returns what a side highlights. While an item is selected, that is the focused item
  // alone (its class colors, filtered to the side). Otherwise it is every change on that side.
  private specsFor(side: DiffSide) {
    return this.focusItem ? focusSpecs(this.focusItem, side) : sideSpecs(this.componentStatus, this.netStatus, side);
  }

  // refreshOverlays re-fetches only the highlight layers for the current pair, for a focus
  // change on the same sheet. In overlay mode it recomposes the union layers instead of the
  // per-side overlays.
  private async refreshOverlays(): Promise<void> {
    const p = this.pairs[this.activePair];
    if (!p) return;
    if (this.mode === "overlay") {
      await this.sendUnionOverlays(p);
      return;
    }
    // A side showing a placeholder (no sheet, failed render) has nothing to overlay.
    await Promise.all([
      p.aId && this.docA !== null ? this.sendOverlay("a", this.aRef, this.aLayout, p.aId) : Promise.resolve(),
      p.bId && this.docB !== null ? this.sendOverlay("b", this.bRef, this.bLayout, p.bId) : Promise.resolve(),
    ]);
  }

  // sendOverlay fetches and stacks one side's highlight overlay, clearing it when there are
  // no specs.
  private async sendOverlay(side: DiffSide, ref: DiffFileRef, layout: string, sheetId: string): Promise<void> {
    const v = side === "a" ? this.view.a : this.view.b;
    const specs = this.specsFor(side);
    if (side === "a" ? this.packedA : this.packedB) {
      v.setHighlights(specs);
      return;
    }
    if (specs.length === 0) {
      v.setOverlay("");
      return;
    }
    v.setOverlay(await this.fetchOverlay(ref, layout, sheetId, specs));
  }

  // fetchOverlay makes the one HighlightSheet call. It returns the overlay document, or ""
  // when the fetch fails, so the sheet still shows unhighlighted.
  private async fetchOverlay(ref: DiffFileRef, layout: string, sheetId: string, specs: ReturnType<typeof sideSpecs>): Promise<string> {
    try {
      const o = await this.designs.highlightSheet({
        snapshot: await this.snap(ref),
        sheet: sheetId,
        layout,
        symbols: SymbolSource.GLYPH,
        format: SheetFormat.SVG,
        specs,
      });
      return o.content.case === "svg" ? o.content.value : "";
    } catch {
      return "";
    }
  }
}

// packedFrame is a packed sheet's size, the alignment evidence a WebGL side holds in place of an SVG
// document's frame. checkAlignment compares the two sides' frames by ratio, so world units serve as
// SVG's pixels do.
function packedFrame(sheet: PackedSheet): Frame | null {
  const b = boundsOfVertices(toRenderable(sheet).vertices);
  const w = b.maxX - b.minX, h = b.maxY - b.minY;
  return w > 0 && h > 0 ? { w, h } : null;
}
