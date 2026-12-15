// A pushed datasheet's page at /datasheets/<sha256> (agni issues 2577, 2578). The page names the
// datasheet, its parts and which of its pages are extracted, gaps included, and walks every page
// number. An extracted page shows its regions, read from the page's part. A page not extracted yet
// shows the PDF when this server keeps it, with no regions.
import { createEffect, createResource, createSignal, For, onCleanup, Show } from "solid-js";
import { create } from "@bufbuild/protobuf";
import { Code, ConnectError } from "@connectrpc/connect";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";
import { DocumentSchema, type Document } from "./gen/agni/v1/doc/doc_pb.js";
import { openPushedPages, type FetchPart, type PageSpan, type PartPages, type StoreClient } from "./partpages.js";
import { clampPage, regionsForPage, type Region } from "./regions.js";
import type { PdfSource, PDFDocumentProxy, RenderedPage } from "./pdfsource.js";
import type { StoredDs } from "./landingdata.js";

// PushedRecord is a pushed datasheet's record, as GetDatasheet answers it.
export interface PushedRecord extends StoredDs {
  contentHash: string;
  pdfUri: string;
}

// PushedDeps is what the page reads. The boot passes the real clients, and a test passes fakes.
export interface PushedDeps {
  store: Omit<StoreClient, "getDatasheet"> & { getDatasheet(req: { name: string }): Promise<PushedRecord> };
  fetchPart: FetchPart;
  pdf: PdfSource;
}

// PushedState names the datasheet the page shows, by its id, the PDF's SHA-256 in hex.
export interface PushedState {
  id: string;
}

// PushedViewHandle is how the boot opens a datasheet on the page.
export interface PushedViewHandle {
  open(id: string): void;
}

// RENDER_SCALE is device pixels per PDF point for a page's raster. The page shows at the width of
// the viewport, and the regions are placed in percent of the page, so the raster never needs to match
// the zoom.
const RENDER_SCALE = 2;

// spanText renders a run of pages, "21–29 (not yet)" for one not extracted.
export function spanText(sp: PageSpan): string {
  return `${sp.from === sp.to ? `${sp.from}` : `${sp.from}–${sp.to}`}${sp.read ? "" : " (not yet)"}`;
}

// partsText lists a datasheet's ordering codes, then the designations it prints that are not among
// them.
export function partsText(rec: { variants: string[]; covers: string[] }): string {
  return [...rec.variants, ...rec.covers.filter((c) => !rec.variants.includes(c))].join(", ");
}

// pct places a length in points as a percent of the page's length in points.
const pct = (v: number, of: number): string => `${(v / of) * 100}%`;

interface Loaded {
  rec: PushedRecord;
  pages: PartPages;
  doc: Document;
  pdf: PDFDocumentProxy | null;
  pdfNote: string;
}

// loadError says why a datasheet would not open.
function loadError(id: string, e: unknown): string {
  if (e instanceof ConnectError && e.code === Code.NotFound) return `This server has no datasheet ${id}.`;
  if (e instanceof ConnectError && e.code === Code.FailedPrecondition) return `This server keeps no pushed datasheets: ${e.rawMessage}`;
  return `Opening the datasheet failed: ${e instanceof Error ? e.message : String(e)}`;
}

function PushedView(props: { state: () => PushedState | null; deps: PushedDeps }) {
  const [pageNum, setPageNum] = createSignal(1);
  const [rev, setRev] = createSignal(0);
  const [selected, setSelected] = createSignal("");
  const [note, setNote] = createSignal("");
  const [failed, setFailed] = createSignal("");

  const [data] = createResource(props.state, async (s): Promise<Loaded | null> => {
    setFailed("");
    setNote("");
    setPageNum(1);
    setSelected("");
    const name = `datasheets/${s.id}`;
    try {
      const rec = await props.deps.store.getDatasheet({ name });
      const pages = await openPushedPages(name, props.deps.store, props.deps.fetchPart);
      const doc = create(DocumentSchema, { contentHash: rec.contentHash, title: rec.title, pageCount: rec.pageCount });
      let pdf: PDFDocumentProxy | null = null;
      let pdfNote = "";
      if (rec.pdfStored && rec.pdfUri) {
        try {
          pdf = await props.deps.pdf.loadPdf(rec.pdfUri);
        } catch (e) {
          console.error("loading the datasheet's PDF failed", e);
          pdfNote = "The PDF could not be read here.";
        }
      }
      return { rec, pages, doc, pdf, pdfNote };
    } catch (e) {
      console.error("opening the pushed datasheet failed", e);
      setFailed(loadError(s.id, e));
      return null;
    }
  });

  const total = (): number => data()?.rec.pageCount ?? 1;
  const goto = (n: number): void => {
    setPageNum(clampPage(n, total()));
    setSelected("");
  };

  // A page is read when the person reaches it, with its neighbours fetched ahead, and each page that
  // lands redraws the page.
  createEffect(() => {
    const d = data();
    const n = pageNum();
    if (!d) return;
    d.pages
      .around(n, d.doc, () => setRev((r) => r + 1))
      .then((changed) => changed && setRev((r) => r + 1))
      .catch((e) => {
        console.error("reading a page's part failed", e);
        setNote(`Page ${n}'s regions could not be read (see console).`);
      });
  });

  const extracted = (n: number): boolean => data()?.pages.catalog.pages.some((p) => p.number === n) ?? false;
  const docPage = (n: number) => {
    rev();
    return data()?.doc.pages.find((p) => p.number === n);
  };
  const regions = (): Region[] => {
    rev();
    return regionsForPage(data()?.doc, pageNum()).filter((r) => r.kind !== "text");
  };

  // The PDF's raster of the current page, when the PDF is here.
  const [raster] = createResource(
    () => {
      const d = data();
      return d?.pdf ? { pdf: d.pdf, n: pageNum() } : null;
    },
    (src): Promise<RenderedPage> => props.deps.pdf.renderPage(src.pdf, src.n, RENDER_SCALE),
  );
  const shown = (): RenderedPage | null => {
    const r = raster();
    return r && r.pageNumber === pageNum() ? r : null;
  };
  // size is the current page's size in points, from the raster or else the page's own record.
  const size = (): { w: number; h: number } | null => {
    const r = shown();
    if (r) return { w: r.widthPts, h: r.heightPts };
    const p = docPage(pageNum());
    return p && p.width > 0 && p.height > 0 ? { w: p.width, h: p.height } : null;
  };

  const onKey = (e: KeyboardEvent): void => {
    if (!props.state() || (e.target instanceof HTMLElement && e.target.closest("input, textarea, select"))) return;
    if (e.key === "PageDown" || e.key === "ArrowRight") goto(pageNum() + 1);
    else if (e.key === "PageUp" || e.key === "ArrowLeft") goto(pageNum() - 1);
    else return;
    e.preventDefault();
  };
  document.addEventListener("keydown", onKey);
  onCleanup(() => document.removeEventListener("keydown", onKey));

  return (
    <div class="pv-page">
      <Show when={!failed()} fallback={<div class="ds-error pv-error">{failed()}</div>}>
        <Show when={data()} fallback={<div class="ds-empty">{data.loading ? "Opening the datasheet…" : ""}</div>}>
          {(d) => (
            <>
              <header class="pv-head">
                <h2 class="pv-title">{d().rec.title || d().rec.name}</h2>
                <div class="pv-meta">
                  <Show when={partsText(d().rec)}>
                    <span class="pv-parts">{partsText(d().rec)}</span>
                  </Show>
                  <Show when={d().rec.maker}>
                    <span class="pv-maker">{d().rec.maker}</span>
                  </Show>
                </div>
                <div class="pv-extracted">
                  Pages {d().pages.present} of {d().pages.pageCount} extracted:{" "}
                  <For each={d().pages.spans()}>
                    {(sp, i) => (
                      <>
                        <button class={`pv-span ${sp.read ? "pv-span-read" : "pv-span-gap"}`} onClick={() => goto(sp.from)}>
                          {spanText(sp)}
                        </button>
                        {i() < d().pages.spans().length - 1 ? ", " : ""}
                      </>
                    )}
                  </For>
                </div>
              </header>
              <div class="pv-bar">
                <span class="ds-pager">
                  <button class="pv-prev" onClick={() => goto(pageNum() - 1)} disabled={pageNum() <= 1}>
                    ‹
                  </button>
                  <input class="ds-pageinput pv-pageinput" type="number" min={1} max={total()} value={pageNum()} onChange={(e) => goto(Number(e.currentTarget.value))} />
                  <span class="ds-pagetotal">/ {total()}</span>
                  <button class="pv-next" onClick={() => goto(pageNum() + 1)} disabled={pageNum() >= total()}>
                    ›
                  </button>
                </span>
                <span class={`pv-state ${extracted(pageNum()) ? "pv-state-read" : "pv-state-gap"}`}>
                  {extracted(pageNum()) ? `Page ${pageNum()} is extracted` : `Page ${pageNum()} is not extracted yet`}
                </span>
                <Show when={note() || d().pdfNote}>
                  <span class="ds-note">{note() || d().pdfNote}</span>
                </Show>
              </div>
              <div class="pv-body">
                <div class="pv-viewport">
                  <Show
                    when={size()}
                    fallback={
                      <div class="ds-empty pv-nopage">{d().pdf ? "Rendering page…" : `Page ${pageNum()} has nothing to show here yet.`}</div>
                    }
                  >
                    {(sz) => (
                      <div class="pv-sheet" data-page={pageNum()} style={{ "aspect-ratio": `${sz().w} / ${sz().h}` }}>
                        <Show when={shown()}>{(r) => r().canvas}</Show>
                        <For each={regions()}>
                          {(r) => (
                            <div
                              class={`pv-region kind-${r.kind}${selected() === r.id ? " selected" : ""}`}
                              data-region={r.id}
                              title={`${r.kind}: ${r.label}`}
                              style={{ left: pct(r.bbox.x, sz().w), top: pct(r.bbox.y, sz().h), width: pct(r.bbox.width, sz().w), height: pct(r.bbox.height, sz().h) }}
                              onClick={() => setSelected(r.id)}
                            >
                              <span class="pv-region-tag">{r.label}</span>
                            </div>
                          )}
                        </For>
                      </div>
                    )}
                  </Show>
                </div>
              </div>
            </>
          )}
        </Show>
      </Show>
    </div>
  );
}

// pushedViewIsland mounts the pushed datasheet's page in el.
export function pushedViewIsland(el: HTMLElement, eventBus: EventBus | null, deps: PushedDeps): { island: SolidIsland; view: PushedViewHandle } {
  const [state, setState] = signalView<PushedState | null>(null);
  const island = new SolidIsland("ds-pushed", el, () => <PushedView state={state} deps={deps} />, eventBus);
  return { island, view: { open: (id) => setState({ id }) } };
}
