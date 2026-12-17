import { createEffect, createResource, createSignal, onCleanup, For, Show } from "solid-js";
import { artifactUri } from "@agni/web-shared/uri.js";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";
import { Code, ConnectError } from "@connectrpc/connect";
import type { Document, Page } from "./gen/agni/v1/doc/doc_pb.js";
import { blankPage } from "./blankpage.js";
import { SourceDocSchema, type PartSpec, type Parameter, type Pin, type PinRelation, type SourceDoc } from "./gen/agni/v1/param/param_pb.js";
import { create } from "@bufbuild/protobuf";
import type { Draft, ProposedCandidate, ValidationProblem } from "./gen/agni/v1/dsapi/datasheet_pb.js";
import { datasheetClient, datasheetStoreClient, listingClient, partFetcher } from "./api.js";
import { openPushedPages, type PartPages } from "./partpages.js";
import type { DsResolve } from "@agni/web-shared/dsrouter.js";
import { sameMpn } from "./resolve.js";
import { groupGaps, type GapsState } from "./gaps.js";
import type { PdfSource, PDFDocumentProxy, RenderedPage } from "./pdfsource.js";
import {
  wheelZoomFactor,
  zoomAboutClamped,
  panBy,
  fitInto,
  clampScale,
  centerOn,
  type PanZoom,
} from "@agni/web-shared/panzoom.js";
import {
  classifyPointerDown,
  selectionAfterPointerDown,
  classifyKey,
  isFormField,
  ZOOM_KEY_FACTOR,
  type HitTarget,
} from "./pagegestures.js";
import {
  regionsForPage,
  defaultType,
  pxRectToBBox,
  coverageOf,
  clampPage,
  moveBBox,
  resizeBBox,
  type Handle,
  type Region,
  type RegionType,
} from "./regions.js";
import {
  documentTitle,
  emptySpec,
  suggestMpn,
  docId,
  loadUiState,
  saveUiState,
  getAuthor,
  uiToSet,
  setToUi,
  otherUserRegions,
  loadLayers,
  saveLayers,
  type LayerVis,
  exportSpecJson,
  importSpecJson,
  newParameter,
  adoptDocRevision,
  acceptedParameter,
  openDoc,
  sourceDocFor,
  handVerification,
  today,
  paramsForRegion,
  REGION_ATTR,
  newPin,
  newPackage,
  newRelation,
  setPinNumber,
  bindParam,
  unbindParam,
  type NewParamFields,
  type NewPinFields,
  type NewRelationFields,
} from "./bank.js";
import { TranscribePanel } from "./transcribe.js";
import { CandidatesPanel } from "./candidates.jsx";

// listDrafts finds the drafts citing a datasheet. A server with no corpus keeps no drafts, which is
// reported as noCorpus so the workbench can say why nothing will save, rather than failing the load.
async function listDrafts(by: { documentUri?: string; contentHash?: string }): Promise<{ drafts: Draft[]; noCorpus: boolean }> {
  try {
    const resp = await datasheetClient().listDrafts(by);
    return { drafts: resp.drafts, noCorpus: false };
  } catch (e) {
    if (e instanceof ConnectError && e.code === Code.FailedPrecondition) return { drafts: [], noCorpus: true };
    throw e;
  }
}

// RegionViewState is what the tree pushes to the workbench: which datasheet to open.
export interface RegionViewState {
  mount: string;
  path: string;
  // want is set when the datasheet was opened to resolve a part's value (agni issue 261). Its MPN
  // picks that part's draft among the drafts citing this datasheet, and names a new one.
  want?: DsResolve;
  // pushed is set for a pushed datasheet no folder mounts (agni issue 2595). mount is then "", and
  // path is the name the page shows and cites the PDF by. pdfUri is where the server keeps its PDF,
  // or "" when it keeps none, and the page then shows each page's text on a blank sheet.
  pushed?: { id: string; pdfUri: string };
}

// docTarget is how the datasheet service names the open document: its mounted URI, or its pushed
// datasheet's name.
function docTarget(s: RegionViewState): { uri: string } | { datasheet: string } {
  return s.pushed ? { datasheet: `datasheets/${s.pushed.id}` } : { uri: artifactUri(s.mount, s.path) };
}

// draftsCiting asks for the drafts citing the open document: by its mounted URI, or by its PDF's
// hash, which finds a draft transcribed through any folder too.
function draftsCiting(s: RegionViewState): { documentUri?: string; contentHash?: string } {
  return s.pushed ? { contentHash: `sha256:${s.pushed.id}` } : { documentUri: artifactUri(s.mount, s.path) };
}

// uiKey keys the person's local overlay buffer for the open document.
function uiKey(s: RegionViewState): [string, string] {
  return s.pushed ? ["pushed", s.pushed.id] : [s.mount, s.path];
}

// RegionView is the presenter-facing handle the boot code wires the tree and the params panel to.
// It opens a datasheet, or jumps to a parameter's page and selects its region (click-to-locate).
export interface RegionView {
  load(mount: string, path: string, want?: DsResolve): void;
  // loadPushed opens a pushed datasheet by its id, named label on the page (agni issue 2595).
  loadPushed(id: string, label: string, pdfUri: string, want?: DsResolve): void;
  locate(page: number, regionId: string): void;
}

// BASE_SCALE is device pixels per PDF point at 100% zoom, so a zoom readout is view.scale /
// BASE_SCALE. MIN/MAX bound the zoom at 25% and 600%.
const BASE_SCALE = 1.3;
const MIN_SCALE = BASE_SCALE * 0.25;
const MAX_SCALE = BASE_SCALE * 6;
// RENDER_SETTLE_MS is how long the zoom has to hold still before pdf.js re-rasterizes. Until then a
// CSS transform stretches the current bitmap. Rendering per wheel event would blank the page on every
// notch, because each render is async and there is nothing to show while it runs.
const RENDER_SETTLE_MS = 140;
const PLACEHOLDER_SPEC = emptySpec("", "", "");
const r1 = (n: number): number => Math.round(n * 10) / 10;

// Drag is the in-flight pointer interaction over the page (pan, draw a new region, move the selected
// user region, or resize it by a corner handle). px0/py0 are overlay pixels at grab time. pan tracks
// client pixels instead, because it moves the overlay rather than moving within it.
type Drag =
  | { mode: "pan"; lastX: number; lastY: number }
  | { mode: "draw"; x0: number; y0: number }
  | { mode: "move"; region: Region; startBBox: Region["bbox"]; px0: number; py0: number }
  | { mode: "resize"; region: Region; handle: Handle; startBBox: Region["bbox"]; px0: number; py0: number };

const HANDLES: Handle[] = ["nw", "ne", "sw", "se"];

// LAYER_TOGGLES drives the toolbar visibility checkboxes, in display order. The doc-IR (auto) kinds
// come first, then the two annotation layers.
const LAYER_TOGGLES: { key: keyof LayerVis; label: string; title: string }[] = [
  { key: "table", label: "Tables", title: "doc-IR tables" },
  { key: "figure", label: "Figures", title: "doc-IR figures" },
  { key: "text", label: "Text", title: "doc-IR text blocks (off by default — the extractor emits one per block)" },
  { key: "mine", label: "Mine", title: "my drawn regions" },
  { key: "others", label: "Others", title: "other authors' regions (read-only)" },
];

function downloadText(name: string, text: string): void {
  const url = URL.createObjectURL(new Blob([text], { type: "application/json" }));
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  a.click();
  URL.revokeObjectURL(url);
}

function Workbench(props: {
  state: () => RegionViewState | null;
  onParamsChange: (p: Parameter[]) => void;
  onGaps?: (g: GapsState) => void;
  bridge: { locate: (p: number, r: string) => void };
  pdf: PdfSource;
}) {
  const [selected, setSelected] = createSignal("");
  const [rev, setRev] = createSignal(0);
  const [note, setNote] = createSignal("");
  const [status, setStatus] = createSignal("");
  const [pageNum, setPageNum] = createSignal(1);
  // view is the live pan/zoom of the page within the viewport (see panzoom.ts). scale is device
  // pixels per PDF point and tx/ty place the page's top-left corner. renderScale is the scale pdf.js
  // last rasterized at, which trails the live scale by RENDER_SETTLE_MS.
  const [view, setView] = createSignal<PanZoom>({ tx: 0, ty: 0, scale: BASE_SCALE });
  const [renderScale, setRenderScale] = createSignal(BASE_SCALE);
  // drawMode is the sticky alternative to holding Shift. When on, a drag draws regions instead of
  // panning, since transcribing a datasheet is mostly drawing.
  const [drawMode, setDrawMode] = createSignal(false);
  const [panning, setPanning] = createSignal(false);
  const [pdfDoc, setPdfDoc] = createSignal<PDFDocumentProxy | null>(null);
  const [numPages, setNumPages] = createSignal(1);
  const [draftPx, setDraftPx] = createSignal<{ x: number; y: number; w: number; h: number } | null>(null);
  // layers gates which overlay layers render (visibility only; coverage stays over all regions).
  const [layers, setLayers] = createSignal<LayerVis>(loadLayers());
  const toggleLayer = (k: keyof LayerVis): void => {
    const next = { ...layers(), [k]: !layers()[k] };
    setLayers(next);
    saveLayers(next);
  };

  let spec: PartSpec | null = null;
  let version = "";
  // A draft is keyed by its MPN (agni issue 749). draftMpn is empty until one exists for this
  // datasheet, and nothing is saved until then. docUris are the datasheets the draft cites, so
  // opening any of them finds it again. suggestion is the MPN a new draft offers, guessed from the
  // file name and never saved unconfirmed.
  let draftMpn = "";
  let docUris: string[] = [];
  let suggestion = "";
  // citing is the MPNs of every draft citing this datasheet, for the panel's draft list. A family
  // datasheet is cited by one draft per part. blank makes the empty spec a new draft starts from.
  let citing: string[] = [];
  let blank: () => PartSpec = () => emptySpec("", "", "");
  let userRegions: Region[] = [];
  let types: Record<string, RegionType> = {};
  // otherRegions are OTHER authors' user-drawn boxes, shown read-only (compose); the author id
  // namespaces this browser's own overlay so co-editors do not clobber each other (WS13-011).
  let otherRegions: Region[] = [];
  const author = getAuthor();
  let saveTimer: ReturnType<typeof setTimeout> | undefined;
  let drag: Drag | null = null;
  let overlayEl: HTMLDivElement | undefined;
  let viewportEl: HTMLDivElement | undefined;
  let renderTimer: ReturnType<typeof setTimeout> | undefined;
  // needsFit makes the first rendered page of a NEWLY opened datasheet fit the viewport. A page
  // change does not refit, so the same pan/zoom follows one table's columns across a page break.
  let needsFit = true;

  // reload bumps to re-run the outer load after an extraction (so the new doc-IR + regions appear);
  // extracting drives the "Extract (first pass)" button's spinner.
  const [reload, setReload] = createSignal(0);
  const [extracting, setExtracting] = createSignal(false);
  // partPages reads a pushed datasheet's pages from their parts as the person reaches them (agni
  // issue 2577). It is null for a doc-IR the server sends whole, such as one in a corpus's derived
  // folder.
  let partPages: PartPages | null = null;

  // askGaps asks the server to run the corpus's recipes over the document just loaded, for mpn, and
  // pushes what the run did not extract to the gaps panel (agni issue 1212). A slower answer for a
  // document already replaced is dropped.
  let gapsAsked = 0;
  const askGaps = (s: RegionViewState, extracted: boolean, docIR: Document | undefined, mpn: string): void => {
    const push = props.onGaps;
    if (!push) return;
    const asked = ++gapsAsked;
    if (!extracted) {
      push({ status: "unextracted" });
      return;
    }
    push({ status: "loading" });
    datasheetClient()
      .getDerivation({ ...docTarget(s), mpn })
      .then((r) => {
        if (asked !== gapsAsked) return;
        if (!r.extracted) push({ status: "unextracted" });
        else if (!r.derives) push({ status: "noderive" });
        else {
          const gaps = r.manifest?.gaps ?? [];
          push({ status: "ok", groups: groupGaps(gaps, docIR), total: gaps.length });
        }
      })
      .catch((e) => {
        console.error("asking for the derive run failed", e);
        if (asked === gapsAsked) push({ status: "error", message: "Asking for the derive run failed (see console)." });
      });
  };

  // The outer load fetches the PDF document, its doc-IR, the saved PartSpec (shared, server) and the
  // per-user UI state (localStorage). Pages render on demand in pageImg below. `reload` is part of
  // the source so bumping it after an extract re-fetches.
  const [data] = createResource(
    () => {
      const s = props.state();
      return s ? { ...s, k: reload() } : null;
    },
    async (s: RegionViewState & { k: number }) => {
      const client = datasheetClient();
      const target = docTarget(s);
      // A pushed datasheet may keep no PDF, and then its pages show as text on blank sheets.
      const pdf = s.pushed
        ? s.pushed.pdfUri
          ? props.pdf.loadPdf(s.pushed.pdfUri).catch((e) => {
              console.error("loading the datasheet's PDF failed", e);
              return null;
            })
          : Promise.resolve(null)
        : props.pdf.loadPdf(props.pdf.rawDatasheetUrl(s.mount, s.path));
      // A listed datasheet's row names its literature number and revision, which a new draft cites
      // (agni issue 290). A pushed datasheet has no row.
      const listed = listingClient()
        .getDatasheet({ pdf: s.path })
        .catch(() => undefined);
      const [doc, docResp, drafts, ann, row] = await Promise.all([pdf, client.getDocument({ ...target, pagesFromParts: true }), listDrafts(draftsCiting(s)), client.getAnnotations(target), listed]);
      const docIR = docResp.document as Document | undefined;
      const docHash = docIR?.contentHash ?? "";
      // A pushed datasheet comes as its header, and its pages come from parts below.
      partPages = docResp.datasheet ? await openPushedPages(docResp.datasheet, datasheetStoreClient(), partFetcher()) : null;
      // A resolve request names its part, so its draft opens rather than whichever comes first.
      const wanted = s.want?.mpn ?? "";
      const d = (wanted ? drafts.drafts.find((x) => sameMpn(x.mpn, wanted)) : undefined) ?? (wanted ? undefined : drafts.drafts[0]);
      blank = () => emptySpec(s.path, documentTitle(row), docHash);
      citing = drafts.drafts.map((x) => x.mpn);
      spec = d?.spec ?? blank();
      // A needs row knows the part's maker, so a new draft starts naming it (agni issue 2633).
      if (!d && s.want?.maker) spec.manufacturer = s.want.maker;
      // Backfill the revision on an older spec that has none, so a new verification can be
      // invalidated. See adoptDocRevision in bank.ts.
      adoptDocRevision(spec, docHash, s.path);
      version = d?.version ?? "";
      draftMpn = d?.mpn ?? "";
      docUris = d ? [...d.documentUris] : [];
      suggestion = wanted || suggestMpn(s.path);
      let loadNote = "";
      if (drafts.noCorpus) {
        loadNote = "Drafts are kept in the corpus, and this server has none, so nothing here will be saved. Start agnids serve with --corpus.";
      }
      // The server overlay is the source of truth for MY set; the localStorage buffer is the
      // fallback (offline / never-saved). Others' drawn boxes render read-only. Reseed the buffer
      // from the loaded state so an immediate local write starts consistent with the server.
      const mine = ann.sets.find((x) => x.author === author);
      const ui = mine ? setToUi(mine) : loadUiState(...uiKey(s));
      userRegions = ui.userRegions;
      types = ui.types;
      otherRegions = otherUserRegions(ann.sets, author);
      saveUiState(...uiKey(s), ui);
      const total = doc?.numPages ?? partPages?.pageCount ?? docIR?.pageCount ?? 1;
      setNumPages(total);
      // A link that cites a page opens the document there (agni issue 1212). The page is set before
      // the document, so the first raster is of that page rather than of page 1.
      setPageNum(clampPage(s.want?.page ?? 1, total));
      setPdfDoc(doc);
      setShown(null);
      setRenderScale(BASE_SCALE);
      setView({ tx: 0, ty: 0, scale: BASE_SCALE });
      needsFit = true;
      setSelected("");
      setNote(loadNote);
      // A pushed datasheet may have some pages read, and says how many of how many.
      const pushed = partPages ? { present: docResp.pagesPresent, total: partPages.pageCount, spans: partPages.spans() } : null;
      askGaps(s, docResp.extracted, docIR, d?.mpn || wanted);
      return { extracted: docResp.extracted, doc: docIR, extractAvailable: docResp.extractAvailable, pushed };
    },
  );

  // doExtract runs the server-side doc-IR producer, then re-loads so the auto-detected regions show.
  const doExtract = async (): Promise<void> => {
    const s = props.state();
    if (!s) return;
    setExtracting(true);
    setNote("");
    try {
      await datasheetClient().extractDocIR({ uri: artifactUri(s.mount, s.path) });
      setReload((r) => r + 1);
    } catch (e) {
      console.error("extract failed", e);
      setNote("Extraction failed (see console).");
    } finally {
      setExtracting(false);
    }
  };

  // On-demand single-page render, re-run on page change or once a zoom settles. Each render makes
  // its own canvas, so overlapping renders never contend for one canvas.
  // With no PDF, a pushed datasheet's page is drawn blank from its part once the part arrives.
  const [pageImg] = createResource(
    () => {
      const d = pdfDoc();
      if (d) return { d, pn: pageNum(), s: renderScale() };
      if (!props.state()?.pushed) return null;
      rev();
      const page = data()?.doc?.pages.find((p) => p.number === pageNum());
      return page ? { page, s: renderScale() } : null;
    },
    async (src: { d: PDFDocumentProxy; pn: number; s: number } | { page: Page; s: number }) =>
      "d" in src ? props.pdf.renderPage(src.d, src.pn, src.s) : (blankPage(src.page, src.s) as RenderedPage),
  );
  // The resource goes undefined while it refetches, which would blank the page mid-zoom. `shown`
  // holds the last completed render so the previous bitmap stays up, stretched to the live scale,
  // until the new one lands. A render for a DIFFERENT page is not a stand-in for this one, so
  // `visible` withholds it and the page-change fallback shows instead.
  const [shown, setShown] = createSignal<RenderedPage | null>(null);
  createEffect(() => {
    const p = pageImg();
    if (p) setShown(p);
  });
  const visible = (): RenderedPage | null => {
    const s = shown();
    return s && s.pageNumber === pageNum() ? s : null;
  };
  // cssScale is the transform that carries the on-screen size from whatever scale the visible
  // bitmap was rasterized at to the live scale. It keys off the SHOWN render, not the renderScale
  // signal, because the signal moves when a re-render is requested and would resize the page before
  // that render finished.
  const shownScale = (): number => visible()?.scale ?? renderScale();
  const cssScale = (): number => view().scale / shownScale();

  // applyView commits a pan/zoom and, when the zoom moved, schedules the crisp re-rasterize.
  const applyView = (v: PanZoom): void => {
    const zoomed = v.scale !== view().scale;
    setView(v);
    if (!zoomed) return;
    if (renderTimer) clearTimeout(renderTimer);
    renderTimer = setTimeout(() => setRenderScale(view().scale), RENDER_SETTLE_MS);
  };
  onCleanup(() => {
    if (renderTimer) clearTimeout(renderTimer);
  });

  const fitPage = (): void => {
    const p = visible();
    const host = viewportEl;
    if (!p || !host) return;
    applyView(
      fitInto(p.widthPts, p.heightPts, host.clientWidth, host.clientHeight, {
        minScale: MIN_SCALE,
        maxScale: MAX_SCALE,
      }),
    );
  };
  createEffect(() => {
    if (visible() && needsFit) {
      needsFit = false;
      fitPage();
    }
  });

  // A pushed datasheet's page is read when the person reaches it, with its neighbours fetched ahead.
  // Each page that lands redraws the overlay.
  createEffect(() => {
    const pn = pageNum();
    const doc = data()?.doc;
    const pages = partPages;
    if (!pages || !doc) return;
    const redraw = (): void => {
      setRev((r) => r + 1);
    };
    pages
      .around(pn, doc, redraw)
      .then((changed) => changed && redraw())
      .catch((e) => {
        console.error("reading a page's part failed", e);
        setNote(`Page ${pn}'s regions could not be read (see console).`);
      });
  });

  createEffect(() => {
    data();
    setRev((r) => r + 1);
    if (spec) props.onParamsChange([...spec.parameters]);
  });

  // Expose click-to-locate, which jumps to a parameter's page and selects its region.
  // The region is panned into view at the current zoom, since a table low on a page is otherwise out of
  // sight at the zoom the page opened with (agni issue 2531).
  props.bridge.locate = (page: number, regionId: string): void => {
    const pn = clampPage(page, numPages());
    setPageNum(pn);
    setSelected(regionId);
    const r = [...regionsForPage(data()?.doc, pn), ...userRegions.filter((u) => u.page === pn)].find((x) => x.id === regionId);
    if (r?.bbox && viewportEl) applyView(centerOn(view(), r.bbox, viewportEl.clientWidth, viewportEl.clientHeight));
  };

  // problems is the server's verdict on the last save. Empty means "nothing known yet" until the
  // first save, not "nothing wrong".
  const [problems, setProblems] = createSignal<ValidationProblem[]>([]);

  const serverSave = async (): Promise<void> => {
    const s = props.state();
    // No draft yet means nothing to save to: a draft is keyed by its MPN, and the author has not
    // confirmed one. Edits stay in memory until startDraft.
    if (!s || !spec || !draftMpn) return;
    const client = datasheetClient();
    // A pushed datasheet has no URI to record, and its SourceDoc's hash names it.
    if (!s.pushed) {
      const uri = artifactUri(s.mount, s.path);
      if (!docUris.includes(uri)) docUris.push(uri);
    }
    try {
      const resp = await client.saveDraft({ draft: { mpn: draftMpn, spec, documentUris: docUris }, baseVersion: version });
      version = resp.version;
      // The client does NOT recompute these. param.Problems in Go is the one implementation, and
      // this renders its answer.
      setProblems(resp.problems);
      setRev((v) => v + 1);
    } catch (e) {
      if (e instanceof ConnectError && e.code === Code.Aborted) {
        const resp = await client.getDraft({ mpn: draftMpn, manufacturer: spec.manufacturer });
        if (resp.found && resp.draft) {
          spec = resp.draft.spec ?? spec;
          version = resp.draft.version;
          docUris = [...resp.draft.documentUris];
        }
        setSelected("");
        setNote(`Reloaded: another save landed for ${draftMpn}.`);
        setRev((v) => v + 1);
        if (spec) props.onParamsChange([...spec.parameters]);
      } else {
        console.error("save failed", e);
        setNote("Save failed (see console).");
      }
    }
  };
  // startDraft creates the draft for the MPN the author confirmed, carrying whatever they edited
  // before confirming. An MPN may already have a draft, transcribed from another datasheet, and then
  // this datasheet joins it rather than starting a second copy.
  const startDraft = async (mpn: string): Promise<void> => {
    const s = props.state();
    mpn = mpn.trim();
    if (!s || !spec || !mpn) return;
    try {
      // The maker typed before starting finds that maker's draft, and one with no maker yet takes it
      // (agni issue 2633).
      const maker = spec.manufacturer.trim();
      const existing = await datasheetClient().getDraft({ mpn, manufacturer: maker });
      if (existing.found && existing.draft?.spec) {
        spec = existing.draft.spec;
        if (maker && !spec.manufacturer.trim()) spec.manufacturer = maker;
        version = existing.draft.version;
        draftMpn = existing.draft.mpn;
        docUris = [...existing.draft.documentUris];
        setNote(`A draft for ${draftMpn} already existed; this datasheet now cites it too.`);
      } else {
        spec.mpn = mpn;
        draftMpn = mpn;
        version = "";
        docUris = [];
      }
    } catch (e) {
      console.error("start draft failed", e);
      setNote(e instanceof ConnectError && e.code === Code.FailedPrecondition ? "Drafts are kept in the corpus; start agnids serve with --corpus." : "Starting the draft failed (see console).");
      return;
    }
    await serverSave();
    citing = (await listDrafts(draftsCiting(s))).drafts.map((x) => x.mpn);
    setRev((v) => v + 1);
    props.onParamsChange([...spec.parameters]);
  };

  // flushSave runs a pending debounced save now, so switching drafts or publishing never drops the
  // last edit or publishes something other than what is on screen.
  const flushSave = async (): Promise<void> => {
    if (!saveTimer) return;
    clearTimeout(saveTimer);
    saveTimer = undefined;
    void annSave();
    await serverSave();
  };

  // showDraft makes a loaded draft (or none, for a new one) the one the panel edits.
  const showDraft = (d: Draft | null): void => {
    spec = d?.spec ?? blank();
    version = d?.version ?? "";
    draftMpn = d?.mpn ?? "";
    docUris = d ? [...d.documentUris] : [];
    setSelected("");
    setProblems([]);
    setRev((v) => v + 1);
    props.onParamsChange([...spec.parameters]);
  };

  // selectDraft switches the panel to another draft citing this datasheet, read fresh so a save
  // that landed since the list was loaded is not lost.
  const selectDraft = async (mpn: string): Promise<void> => {
    if (mpn === draftMpn) return;
    await flushSave();
    try {
      const r = await datasheetClient().getDraft({ mpn });
      showDraft(r.found && r.draft ? r.draft : null);
      setNote(r.found ? "" : `The draft for ${mpn} is gone.`);
    } catch (e) {
      console.error("select draft failed", e);
      setNote("Opening the draft failed (see console).");
    }
  };

  // newDraft clears the panel to start another draft from this datasheet, as a family datasheet
  // needs one per part. Nothing is saved until the start bar's MPN is confirmed.
  const newDraft = async (): Promise<void> => {
    await flushSave();
    showDraft(null);
    setNote("");
  };

  // publish validates the draft on the server and, when it passes, makes it the published spec for
  // its MPN. A refusal lists its problems in the panel; nothing is published then.
  const publish = async (): Promise<void> => {
    if (!draftMpn) return;
    await flushSave();
    try {
      const r = await datasheetClient().publishDraft({ mpn: draftMpn });
      if (r.published) {
        setNote(`Published ${draftMpn}${r.replaced ? ", replacing its earlier spec" : ""}; corpus generation ${r.generation}.`);
      } else {
        setProblems(r.problems);
        setNote(`Not published: ${r.reason}`);
      }
      setRev((v) => v + 1);
    } catch (e) {
      console.error("publish failed", e);
      setNote("Publishing failed (see console).");
    }
  };

  // docNow is the SourceDoc the draft cites the open datasheet as, or undefined when it does not cite
  // it yet. docForWrite adds one first, so a row written while reading this datasheet cites it rather
  // than the draft's first document (agni issue 2531).
  const docNow = (): SourceDoc | undefined => {
    const s = props.state();
    return s && spec ? openDoc(spec, s.path, data()?.doc?.contentHash ?? "") : undefined;
  };
  const docForWrite = (): SourceDoc | undefined => {
    const s = props.state();
    if (!s || !spec) return undefined;
    const d = data()?.doc;
    return sourceDocFor(spec, s.path, d?.title || s.path, d?.contentHash ?? "");
  };

  // proposeFor asks the datasheet service for cited values of symbol in this datasheet (agni issue
  // 261). The part is the draft's, else the resolve request's, else the file name's guess.
  const proposeFor = async (symbol: string) => {
    const s = props.state();
    if (!s) throw new Error("no datasheet open");
    return datasheetClient().proposeCandidates({
      ...docTarget(s),
      mpn: draftMpn || s.want?.mpn || suggestion,
      symbol,
      docRef: docNow()?.id ?? "",
    });
  };

  // locateCited shows a candidate's cited region. A retrieval hit cites a text block, and the text
  // layer is off by default, so it is turned on for the region to show.
  const locateCited = (page: number, regionId: string): void => {
    const cited = regionsForPage(data()?.doc, page).find((r) => r.id === regionId);
    if (cited?.kind === "text" && !layers().text) toggleLayer("text");
    props.bridge.locate(page, regionId);
  };

  // acceptCandidate puts an accepted candidate's row in the draft, verified by this author. With no
  // draft yet it starts one for the resolve request's part, since accepting a value for it is the
  // confirmation a draft waits for.
  const acceptCandidate = async (pc: ProposedCandidate, condition: string): Promise<void> => {
    const s = props.state();
    if (!s) return;
    if (!draftMpn) await startDraft(s.want?.mpn || suggestion);
    if (!spec || !draftMpn) throw new Error("no draft to accept into");
    const doc = docForWrite();
    const p = acceptedParameter(pc, condition, doc?.id ?? "", handVerification(doc, author, today()));
    if (!p) return;
    spec.parameters.push(p);
    commit();
    await flushSave();
  };

  // annSave persists THIS author's overlay (drawn boxes + type tags) to the server, best-effort and
  // debounced alongside the PartSpec save. It skips optimistic concurrency because each author owns
  // their own file (WS13-011). localStorage stays the immediate live buffer.
  const annSave = async (): Promise<void> => {
    const s = props.state();
    if (!s) return;
    try {
      await datasheetClient().saveAnnotations({
        ...docTarget(s),
        set: uiToSet(docId(s.path), author, { userRegions, types }),
      });
    } catch (e) {
      console.error("annotation save failed", e);
    }
  };
  const scheduleSave = (): void => {
    if (saveTimer) clearTimeout(saveTimer);
    saveTimer = setTimeout(() => {
      void serverSave();
      void annSave();
    }, 700);
  };
  const commit = (): void => {
    const s = props.state();
    if (s) saveUiState(...uiKey(s), { userRegions, types });
    scheduleSave();
    if (spec) props.onParamsChange([...spec.parameters]);
    setRev((r) => r + 1);
  };

  // pageRegions is the current page's doc-IR regions, stamped with the page, plus the user regions
  // drawn on it. The page stamp flows into a transcribed parameter's provenance.
  const pageRegions = (): Region[] => {
    rev();
    const pn = pageNum();
    const L = layers();
    const kindOn = (k: Region["kind"]): boolean =>
      k === "table" ? L.table : k === "figure" ? L.figure : k === "text" ? L.text : true;
    const docRegions = regionsForPage(data()?.doc, pn).filter((r) => kindOn(r.kind)).map((r) => ({ ...r, page: pn }));
    const mine = L.mine ? userRegions.filter((u) => u.page === pn) : [];
    return [...docRegions, ...mine];
  };
  // pageOtherRegions are other authors' user-drawn boxes on this page, rendered read-only (compose).
  // Kept separate from pageRegions so they are never selectable, movable, or hit-tested.
  const pageOtherRegions = (): Region[] => {
    rev();
    if (!layers().others) return [];
    const pn = pageNum();
    return otherRegions.filter((u) => u.page === pn);
  };
  const isDone = (id: string): boolean => {
    rev();
    return !!spec && paramsForRegion(spec, id).length > 0;
  };
  const selectedRegion = (): Region | null => pageRegions().find((r) => r.id === selected()) ?? null;
  const typeOf = (r: Region): RegionType => {
    rev();
    return (types[r.id] as RegionType) ?? defaultType(r.kind);
  };
  // coverage counts ALL regions on every page, not just this one.
  const allRegions = (): Region[] => {
    rev();
    const d = data();
    if (!d) return [];
    const docRegions = (d.doc?.pages ?? []).flatMap((p) => regionsForPage(d.doc, p.number).map((r) => ({ ...r, page: p.number })));
    return [...docRegions, ...userRegions];
  };
  const coverage = () => coverageOf(allRegions(), isDone);
  const paramCount = (): number => {
    rev();
    return spec?.parameters.length ?? 0;
  };

  const addUserRegion = (bbox: Region["bbox"], pn: number): void => {
    const id = `u${userRegions.length + 1}`;
    userRegions.push({ id, kind: "user", label: "user region", bbox, page: pn });
    commit();
    setSelected(id);
  };
  const deleteRegion = (): void => {
    const r = selectedRegion();
    if (!r || r.kind !== "user" || !spec) return;
    userRegions = userRegions.filter((u) => u.id !== r.id);
    spec.parameters = spec.parameters.filter((p) => p.attributes[REGION_ATTR] !== r.id); // its rows go with it
    delete types[r.id];
    setSelected("");
    commit();
  };

  const goto = (n: number): void => {
    setPageNum(clampPage(n, numPages()));
  };

  // zoomStep is the keyboard's zoom, anchored at the middle of the viewport since there is no
  // cursor to aim at.
  const zoomStep = (factor: number): void => {
    const host = viewportEl;
    if (!host) return;
    applyView(zoomAboutClamped(view(), host.clientWidth / 2, host.clientHeight / 2, factor, MIN_SCALE, MAX_SCALE));
  };

  // onKey carries out page navigation, zoom, region delete and the Draw-mode toggle. The bindings
  // live in pagegestures.classifyKey.
  const onKey = (e: KeyboardEvent): void => {
    const a = classifyKey(e, isFormField(document.activeElement));
    if (!a) return;
    switch (a.kind) {
      case "page":
        e.preventDefault();
        goto(a.to === "first" ? 1 : a.to === "last" ? numPages() : a.to === "prev" ? pageNum() - 1 : pageNum() + 1);
        return;
      case "zoom":
        e.preventDefault();
        if (a.to === "fit") fitPage();
        else zoomStep(a.to === "in" ? ZOOM_KEY_FACTOR : 1 / ZOOM_KEY_FACTOR);
        return;
      case "deleteRegion":
        // Only a user region is deletable, and Backspace has to stay a plain Backspace otherwise.
        if (selectedRegion()?.kind === "user") {
          e.preventDefault();
          deleteRegion();
        }
        return;
      case "toggleDraw":
        e.preventDefault();
        setDrawMode((d) => !d);
        return;
      case "exitDraw":
        if (drawMode()) {
          e.preventDefault();
          setDrawMode(false);
        }
        return;
    }
  };
  document.addEventListener("keydown", onKey);
  onCleanup(() => document.removeEventListener("keydown", onKey));

  // scale is the RENDER scale of the visible bitmap, in overlay-local pixels per PDF point. Region
  // boxes are laid out in that space and the CSS transform carries them to the live zoom, so
  // nothing below needs the current zoom.
  const scale = (): number => visible()?.scale ?? renderScale();
  // relPx is the pointer in overlay-local pixels. getBoundingClientRect reports the TRANSFORMED
  // box, so the client offset is in screen pixels and has to be divided back out by the transform
  // to land in the space the region boxes and the draft rectangle live in.
  const relPx = (e: PointerEvent): { x: number; y: number } => {
    const rect = overlayEl!.getBoundingClientRect();
    const k = cssScale() || 1;
    return { x: (e.clientX - rect.left) / k, y: (e.clientY - rect.top) / k };
  };
  const bboxStatus = (b: Region["bbox"]): string => `x ${r1(b.x)}, y ${r1(b.y)} · ${r1(b.width)}×${r1(b.height)} pt`;

  // hitUnder reads what the pointer landed on out of the DOM, so classifyPointerDown can stay pure.
  const hitUnder = (el: HTMLElement): HitTarget => {
    const regionEl = el.closest("[data-region]") as HTMLElement | null;
    const id = regionEl?.dataset.region ?? null;
    return {
      deleteButton: !!el.closest("[data-del]"),
      handle: ((el.closest("[data-handle]") as HTMLElement | null)?.dataset.handle ?? null) as Handle | null,
      regionId: id,
      regionKind: id ? (pageRegions().find((r) => r.id === id)?.kind ?? null) : null,
    };
  };

  const onDown = (e: PointerEvent): void => {
    if (!visible()) return;
    const hit = hitUnder(e.target as HTMLElement);
    // Shift and sticky Draw mode mean the same thing, so the router sees one drawIntent flag.
    const intent = classifyPointerDown(hit, { selectedId: selected(), drawIntent: e.shiftKey || drawMode() });
    const sel = selectionAfterPointerDown(hit, intent);
    if (sel !== null) setSelected(sel);
    if (intent.kind === "delete") {
      deleteRegion();
      return;
    }
    if (intent.kind === "pan") {
      drag = { mode: "pan", lastX: e.clientX, lastY: e.clientY };
      setPanning(true);
    } else {
      const { x, y } = relPx(e);
      if (intent.kind === "draw") {
        drag = { mode: "draw", x0: x, y0: y };
        setDraftPx({ x, y, w: 0, h: 0 });
      } else {
        // move and resize both act on the selected region, which is what classifyPointerDown
        // matched the hit against.
        const r = selectedRegion();
        if (!r) return;
        drag =
          intent.kind === "resize"
            ? { mode: "resize", region: r, handle: intent.handle, startBBox: { ...r.bbox }, px0: x, py0: y }
            : { mode: "move", region: r, startBBox: { ...r.bbox }, px0: x, py0: y };
      }
    }
    viewportEl!.setPointerCapture(e.pointerId);
  };
  const onMove = (e: PointerEvent): void => {
    if (!visible()) return;
    if (drag?.mode === "pan") {
      // Pan uses client pixels because it moves the page under a still pointer, and an
      // overlay-local delta would be measured against a box that is itself moving.
      applyView(panBy(view(), e.clientX - drag.lastX, e.clientY - drag.lastY));
      drag.lastX = e.clientX;
      drag.lastY = e.clientY;
      return;
    }
    const s = scale();
    const { x, y } = relPx(e);
    if (!drag) {
      setStatus(`x ${r1(x / s)}, y ${r1(y / s)} pt`);
      return;
    }
    if (drag.mode === "draw") {
      const dx = Math.min(drag.x0, x);
      const dy = Math.min(drag.y0, y);
      const w = Math.abs(x - drag.x0);
      const h = Math.abs(y - drag.y0);
      setDraftPx({ x: dx, y: dy, w, h });
      setStatus(`draw (${r1(dx / s)}, ${r1(dy / s)}) · ${r1(w / s)}×${r1(h / s)} pt`);
    } else if (drag.mode === "move") {
      drag.region.bbox = moveBBox(drag.startBBox, (x - drag.px0) / s, (y - drag.py0) / s);
      setRev((v) => v + 1);
      setStatus(bboxStatus(drag.region.bbox));
    } else {
      drag.region.bbox = resizeBBox(drag.startBBox, drag.handle, (x - drag.px0) / s, (y - drag.py0) / s);
      setRev((v) => v + 1);
      setStatus(bboxStatus(drag.region.bbox));
    }
  };
  const onUp = (): void => {
    const s = scale();
    if (drag?.mode === "draw") {
      const d = draftPx();
      if (d && d.w > 6 && d.h > 6) addUserRegion(pxRectToBBox(d.x, d.y, d.x + d.w, d.y + d.h, s), pageNum());
    } else if (drag && (drag.mode === "move" || drag.mode === "resize")) {
      commit();
    }
    drag = null;
    setPanning(false);
    setDraftPx(null);
  };

  // The wheel listener is attached by hand rather than through onWheel, because preventDefault needs
  // a non-passive listener. It also swallows the macOS pinch gesture (which arrives as ctrl+wheel),
  // which would otherwise zoom the whole browser page.
  const attachViewport = (el: HTMLDivElement): void => {
    viewportEl = el;
    el.addEventListener(
      "wheel",
      (e: WheelEvent) => {
        e.preventDefault();
        const rect = el.getBoundingClientRect();
        applyView(
          zoomAboutClamped(
            view(),
            e.clientX - rect.left,
            e.clientY - rect.top,
            wheelZoomFactor(e.deltaY),
            MIN_SCALE,
            MAX_SCALE,
          ),
        );
      },
      { passive: false },
    );
  };

  const handlers = {
    spec: () => {
      rev();
      return spec ?? PLACEHOLDER_SPEC;
    },
    problems: (): ValidationProblem[] => {
      rev();
      return problems();
    },
    region: selectedRegion,
    regionType: (): RegionType => {
      const r = selectedRegion();
      return r ? typeOf(r) : "other";
    },
    deletableRegion: (): boolean => selectedRegion()?.kind === "user",
    onDeleteRegion: deleteRegion,
    setType: (t: RegionType): void => {
      const r = selectedRegion();
      if (r) {
        types[r.id] = t;
        commit();
      }
    },
    draftMpn: (): string => {
      rev();
      return draftMpn;
    },
    // doc is what the panel shows as the open datasheet's document. Before the draft cites it, that
    // is the doc-IR's title and revision, unsaved.
    doc: (): SourceDoc => {
      rev();
      const d = data()?.doc;
      return docNow() ?? create(SourceDocSchema, { title: d?.title ?? "", contentHash: d?.contentHash ?? "" });
    },
    suggestedMpn: (): string => {
      rev();
      return suggestion;
    },
    startDraft: (mpn: string): void => {
      void startDraft(mpn);
    },
    citingDrafts: (): string[] => {
      rev();
      return citing;
    },
    selectDraft: (mpn: string): void => {
      void selectDraft(mpn);
    },
    newDraft: (): void => {
      void newDraft();
    },
    publish: (): void => {
      void publish();
    },
    setMeta: (patch: Partial<{ mpn: string; manufacturer: string; deviceClass: string; docTitle: string }>): void => {
      if (!spec) return;
      // A draft's MPN is its key, so it is fixed once the draft exists.
      if (patch.mpn !== undefined && !draftMpn) spec.mpn = patch.mpn;
      if (patch.manufacturer !== undefined) spec.manufacturer = patch.manufacturer;
      if (patch.deviceClass !== undefined) spec.deviceClass = patch.deviceClass;
      // docTitle is the document's identity as the vendor prints it (number + revision), not a
      // part name. Editing it does NOT re-date existing verifications, because each one snapshotted
      // the title as it stood when it was performed.
      if (patch.docTitle !== undefined) {
        const d = docForWrite();
        if (d) d.title = patch.docTitle;
      }
      commit();
    },
    addParam: (f: NewParamFields): void => {
      const r = selectedRegion();
      if (r && spec) {
        // The verification is built from the document AS IT STANDS NOW, so the revision it pins to
        // is the one the author is looking at rather than whatever the spec is re-read against later.
        const d = docForWrite();
        const v = handVerification(d, author, today());
        spec.parameters.push(newParameter(f, r, r.page ?? pageNum(), d?.id ?? "", v));
        commit();
      }
    },
    deleteParam: (p: Parameter): void => {
      if (!spec) return;
      spec.parameters = spec.parameters.filter((x) => x !== p);
      commit();
    },
    addPin: (f: NewPinFields): void => {
      const r = selectedRegion();
      if (r && spec) {
        spec.pins.push(newPin(f, r, r.page ?? pageNum(), docForWrite()?.id ?? ""));
        commit();
      }
    },
    deletePin: (p: Pin): void => {
      if (!spec) return;
      // Unbind before removing. ValidatePins rejects a parameter naming a missing pin on the next
      // save, which would leave the document unsavable.
      for (const param of spec.parameters) unbindParam(param, p.id);
      // A relation naming this pin dangles the same way. A relation with one end gone says nothing,
      // so the whole relation goes rather than one ref.
      spec.relations = spec.relations.filter(
        (r) => r.subjectPinRef !== p.id && r.referencePinRef !== p.id,
      );
      spec.pins = spec.pins.filter((x) => x !== p);
      commit();
    },
    setPinNumber: (pin: Pin, packageRef: string, number: string): void => {
      setPinNumber(pin, packageRef, number);
      commit();
    },
    addPackage: (id: string, name: string, suffix: string): void => {
      if (!spec) return;
      spec.packages.push(newPackage(id, name, suffix));
      commit();
    },
    deletePackage: (id: string): void => {
      if (!spec) return;
      // Drop the package's numbers too, since a PinNumber pointing at a missing package fails the
      // save.
      for (const pin of spec.pins) pin.numbers = pin.numbers.filter((n) => n.packageRef !== id);
      spec.packages = spec.packages.filter((p) => p.id !== id);
      commit();
    },
    toggleBinding: (p: Parameter, pinId: string): void => {
      if (p.pinRefs.includes(pinId)) unbindParam(p, pinId);
      else bindParam(p, pinId);
      commit();
    },
    addRelation: (f: NewRelationFields): void => {
      const r = selectedRegion();
      if (r && spec) {
        spec.relations.push(newRelation(f, r, r.page ?? pageNum(), docForWrite()?.id ?? ""));
        commit();
      }
    },
    deleteRelation: (rel: PinRelation): void => {
      if (!spec) return;
      spec.relations = spec.relations.filter((x) => x !== rel);
      commit();
    },
  };

  const doExport = (): void => {
    if (!spec) return;
    const stem = (spec.mpn || props.state()?.path.split("/").pop() || "partspec").replace(/\.pdf$/i, "");
    downloadText(`${stem}.partspec.json`, exportSpecJson(spec));
  };
  const doImport = async (file: File): Promise<void> => {
    try {
      spec = importSpecJson(await file.text());
      commit();
    } catch (e) {
      console.error("import failed", e);
      setNote("Import failed (not valid PartSpec JSON).");
    }
  };

  return (
    <div class="ds-workbench">
      <Show when={props.state()} fallback={<div class="ds-empty" />}>
        <Show when={!data.loading} fallback={<div class="ds-empty">Loading datasheet…</div>}>
          <Show when={data()} fallback={<div class="ds-error">Failed to load datasheet.</div>}>
            {(d) => (
              <>
                <div class="ds-toolbar">
                  <span class="ds-doc-name" title={props.state()?.path}>{props.state()?.path.split("/").pop()}</span>
                  <span class="ds-pager">
                    <button onClick={() => goto(pageNum() - 1)} disabled={pageNum() <= 1}>‹</button>
                    <input class="ds-pageinput" type="number" min={1} max={numPages()} value={pageNum()} onChange={(e) => goto(Number(e.currentTarget.value))} />
                    <span class="ds-pagetotal">/ {numPages()}</span>
                    <button onClick={() => goto(pageNum() + 1)} disabled={pageNum() >= numPages()}>›</button>
                  </span>
                  <button
                    class="ds-drawtoggle"
                    classList={{ on: drawMode() }}
                    onClick={() => setDrawMode((v) => !v)}
                    title="Draw mode (R). On: drag draws a region. Off: drag pans, shift+drag draws."
                  >
                    ▭ Draw
                  </button>
                  <Show
                    when={!d().pushed}
                    fallback={
                      <span class="ds-extracted ds-pushed">
                        Pages {d().pushed?.present} of {d().pushed?.total} extracted:{" "}
                        <For each={d().pushed?.spans ?? []}>
                          {(sp) => (
                            <span
                              class={sp.read ? "ds-span-read" : "ds-span-gap"}
                              title={sp.read ? "extracted" : "not extracted yet"}
                            >
                              {sp.from === sp.to ? `${sp.from}` : `${sp.from}–${sp.to}`}
                              {sp.read ? "" : " (not yet)"}{" "}
                            </span>
                          )}
                        </For>
                      </span>
                    }
                  >
                  <Show
                    when={d().extracted}
                    fallback={
                      <span class="ds-notextracted">
                        Not yet extracted
                        <Show when={d().extractAvailable}>
                          <button class="ds-extract-btn" disabled={extracting()} onClick={doExtract}>
                            {extracting() ? "Extracting…" : "Extract (first pass)"}
                          </button>
                        </Show>
                      </span>
                    }
                  >
                    <span class="ds-extracted">Extracted</span>
                  </Show>
                  </Show>
                  <span class="ds-cov">{paramCount()} params · {coverage().done}/{coverage().total} regions</span>
                  <Show when={note()}><span class="ds-note">{note()}</span></Show>
                  <span class="ds-tools">
                    <button onClick={doExport}>Export</button>
                    <label class="ds-import">Import<input type="file" accept="application/json" onChange={(e) => { const f = e.currentTarget.files?.[0]; if (f) void doImport(f); e.currentTarget.value = ""; }} /></label>
                  </span>
                </div>
                <div class="ds-subtoolbar">
                  <span class="ds-layers-label">Layers</span>
                  <span class="ds-layers" title="show/hide overlay layers (visibility only; coverage counts every region)">
                    <For each={LAYER_TOGGLES}>
                      {(t) => (
                        <label title={t.title}>
                          <input type="checkbox" checked={layers()[t.key]} onChange={() => toggleLayer(t.key)} />{t.label}
                        </label>
                      )}
                    </For>
                  </span>
                </div>
                <div class="ds-body">
                  <div class="ds-viewport-wrap">
                    <div
                      ref={attachViewport}
                      class="ds-viewport"
                      classList={{ drawing: drawMode(), panning: panning() }}
                      onPointerDown={onDown}
                      onPointerMove={onMove}
                      onPointerUp={onUp}
                      onPointerLeave={() => { if (!drag) setStatus(""); }}
                    >
                      <Show when={visible()} fallback={<div class="ds-empty">Rendering page…</div>}>
                        {(img) => (
                          <div
                            class="ds-page-canvas"
                            style={{
                              width: `${img().canvas.width}px`,
                              height: `${img().canvas.height}px`,
                              transform: `translate(${view().tx}px, ${view().ty}px) scale(${cssScale()})`,
                            }}
                          >
                            {img().canvas}
                            <div ref={overlayEl} class="ds-overlay">
                              <For each={pageRegions()}>
                                {(r) => (
                                  <div
                                    class={`ds-region kind-${r.kind}${selected() === r.id ? " selected" : ""}${isDone(r.id) ? " done" : ""}`}
                                    data-region={r.id}
                                    style={{ left: `${r.bbox.x * img().scale}px`, top: `${r.bbox.y * img().scale}px`, width: `${r.bbox.width * img().scale}px`, height: `${r.bbox.height * img().scale}px` }}
                                    title={`${r.kind}: ${r.label}`}
                                  >
                                    <span class="ds-region-tag">{r.id}{isDone(r.id) ? " ✓" : ""}</span>
                                    <Show when={selected() === r.id && r.kind === "user"}>
                                      <span class="ds-del-btn" data-del="1" title="delete region (or press Delete)">×</span>
                                      <For each={HANDLES}>{(h) => <span class={`ds-handle ds-handle-${h}`} data-handle={h} />}</For>
                                    </Show>
                                  </div>
                                )}
                              </For>
                              <For each={pageOtherRegions()}>
                                {(r) => (
                                  <div
                                    class="ds-region ds-other"
                                    style={{ left: `${r.bbox.x * img().scale}px`, top: `${r.bbox.y * img().scale}px`, width: `${r.bbox.width * img().scale}px`, height: `${r.bbox.height * img().scale}px` }}
                                    title={r.label}
                                  >
                                    <span class="ds-region-tag">{r.label}</span>
                                  </div>
                                )}
                              </For>
                              <Show when={draftPx()}>
                                {(d2) => <div class="ds-draft" style={{ left: `${d2().x}px`, top: `${d2().y}px`, width: `${d2().w}px`, height: `${d2().h}px` }} />}
                              </Show>
                            </div>
                          </div>
                        )}
                      </Show>
                    </div>
                    <div class="ds-statusbar">
                      <span>page {pageNum()} / {numPages()}</span>
                      <button class="ds-zoomval" onClick={fitPage} title="fit page (0)">
                        {Math.round((view().scale / BASE_SCALE) * 100)}%
                      </button>
                      <span class="ds-status-coords">{status()}</span>
                      <span class="ds-status-hint">
                        {drawMode() ? "drag draws · wheel zooms" : "drag pans · wheel zooms · shift+drag draws"}
                        {" · PgUp/PgDn, Home/End (or shift+arrows) page"}
                      </span>
                    </div>
                  </div>
                  <TranscribePanel {...handlers}>
                    <CandidatesPanel
                      symbol={() => props.state()?.want?.symbol ?? ""}
                      extracted={() => data()?.extracted ?? false}
                      propose={proposeFor}
                      locate={locateCited}
                      accept={acceptCandidate}
                    />
                  </TranscribePanel>
                </div>
              </>
            )}
          </Show>
        </Show>
      </Show>
    </div>
  );
}

// workbenchIsland mounts the datasheet workbench (page viewer + marquee edit + transcribe panel).
// onParamsChange pushes the current parameter list to the params panel; the returned view lets the
// tree open a datasheet and the params panel locate one. Framework reactivity stays in this leaf (C11).
//
// pdf is injected and required. A default would import pdfrender.js here and make this component
// unrenderable under jsdom even when a test supplies its own source
// (docsite/content/architecture/web-client.md#a-library-that-cannot-load-is-a-component-that-cannot-be-tested).
// The datasheet client comes through api.js, which a test mocks at the module boundary.
export function workbenchIsland(
  el: HTMLElement,
  eventBus: EventBus | null,
  onParamsChange: (p: Parameter[]) => void,
  pdf: PdfSource,
  onGaps?: (g: GapsState) => void,
): { island: SolidIsland; view: RegionView } {
  const [state, setState] = signalView<RegionViewState | null>(null);
  const bridge = { locate: (_p: number, _r: string) => {} };
  const island = new SolidIsland("ds-view", el, () => <Workbench state={state} onParamsChange={onParamsChange} bridge={bridge} pdf={pdf} onGaps={onGaps} />, eventBus);
  return {
    island,
    view: {
      load: (mount, path, want) => setState({ mount, path, want }),
      loadPushed: (id, label, pdfUri, want) => setState({ mount: "", path: label, want, pushed: { id, pdfUri } }),
      locate: (p, r) => bridge.locate(p, r),
    },
  };
}
