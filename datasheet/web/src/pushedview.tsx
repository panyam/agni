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
import { loadFacts, type Fact, type FactSources } from "./facts.js";
import { PLACEHOLDER_PDF, pushCommands, sha256Hex } from "./adddatasheet.js";
import { OperationState } from "./gen/agni/v1/webapi/operations_pb.js";

// PushedRecord is a pushed datasheet's record, as GetDatasheet answers it.
export interface PushedRecord extends StoredDs {
  contentHash: string;
  pdfUri: string;
  // fileName is the PDF's file name as its creator picked it, "" for a datasheet created before the
  // record kept it.
  fileName?: string;
}

// PushedDeps is what the page reads. The boot passes the real clients, and a test passes fakes.
export interface PushedDeps {
  store: Omit<StoreClient, "getDatasheet"> & {
    getDatasheet(req: { name: string }): Promise<PushedRecord>;
    // uploadDatasheetBlobs stores the PDF for a datasheet of its hash, as Attach PDF sends it, and
    // with prepare asks the server to read its pages (agni issue 2577).
    uploadDatasheetBlobs(req: { parts: Uint8Array[]; pdf: Uint8Array; contentHash: string; prepare: boolean }): Promise<{ operation?: string }>;
  };
  // operations lists the datasheet's prepare-datasheet operations, newest first.
  operations: { listOperations(req: { filter: string }): Promise<{ operations: PrepareOp[] }> };
  fetchPart: FetchPart;
  pdf: PdfSource;
  // facts finds the specs and drafts that cite the datasheet.
  facts: FactSources;
  // origin is this server, which the printed push commands name.
  origin: string;
  // copy puts a push command on the clipboard.
  copy(text: string): Promise<void>;
  // transcribe opens the workbench over this datasheet, where a person proposes, accepts and drafts
  // values, as on a mounted PDF (agni issue 2595).
  transcribe(rec: PushedRecord): void;
}

// PrepareOp is what the page reads of a datasheet's prepare-datasheet operation.
export interface PrepareOp {
  name: string;
  state: OperationState;
  pagesDone: number;
  pages: number;
  error: string;
}

// PREPARE_POLL_MS is how often the page reads a queued or running operation again.
export const PREPARE_POLL_MS = 2000;

// prepareText says how the server's reading of the datasheet's pages stands, or "" when there is
// nothing to say.
export function prepareText(op: PrepareOp | null): string {
  switch (op?.state) {
    case OperationState.QUEUED:
      return "Queued to be read on the server. A server running agnids serve --role prepare reads it.";
    case OperationState.RUNNING:
      return `Reading pages on the server: ${op.pagesDone} of ${op.pages}.`;
    case OperationState.FAILED:
      return `The server could not read the pages: ${op.error}`;
    default:
      return "";
  }
}

const open = (op: PrepareOp | null): boolean => op?.state === OperationState.QUEUED || op?.state === OperationState.RUNNING;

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

// missingRuns are the runs of pages not yet read, in page order.
export function missingRuns(spans: PageSpan[]): PageSpan[] {
  return spans.filter((sp) => !sp.read);
}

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

// attachRefusal says why an attached PDF was refused.
function attachRefusal(e: unknown): string {
  if (e instanceof ConnectError) return `The server refused the PDF: ${e.rawMessage}`;
  return `Attaching the PDF failed: ${e instanceof Error ? e.message : String(e)}`;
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
  // reload bumps after a PDF is attached, so the page reads the record again and renders the PDF.
  const [reload, setReload] = createSignal(0);
  const [attachMsg, setAttachMsg] = createSignal<{ ok: boolean; text: string } | null>(null);
  const [attaching, setAttaching] = createSignal(false);
  // uploading shows how to send the missing pages, since this version can't upload from the browser.
  const [uploading, setUploading] = createSignal(false);
  const [copiedAt, setCopiedAt] = createSignal(-1);
  // prep is the datasheet's newest prepare-datasheet operation, read again while it is open, and the
  // page reloads once it finishes so its new pages show.
  const [prep, setPrep] = createSignal<PrepareOp | null>(null);
  let prepTimer: ReturnType<typeof setTimeout> | undefined;
  onCleanup(() => clearTimeout(prepTimer));
  const followPrep = async (name: string): Promise<void> => {
    clearTimeout(prepTimer);
    try {
      const { operations } = await props.deps.operations.listOperations({ filter: `datasheet = "${name}"` });
      const op = operations[0] ?? null;
      const was = prep();
      setPrep(op);
      if (open(op)) prepTimer = setTimeout(() => void followPrep(name), PREPARE_POLL_MS);
      else if (open(was) && op?.state === OperationState.DONE) setReload((k) => k + 1);
    } catch (e) {
      console.error("reading the datasheet's preparing failed", e);
    }
  };

  const [data] = createResource(
    () => {
      const s = props.state();
      return s ? { id: s.id, k: reload() } : null;
    },
    async (s): Promise<Loaded | null> => {
      setFailed("");
      setNote("");
      if (s.k === 0) {
        setPageNum(1);
        setSelected("");
        setAttachMsg(null);
      }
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
    },
  );

  // The facts citing this datasheet, from the specs and drafts of its parts.
  const [facts] = createResource(
    () => data()?.rec,
    (rec) =>
      loadFacts(props.deps.facts, [...rec.variants, ...rec.covers], rec.contentHash).catch((e) => {
        console.error("reading the facts citing the datasheet failed", e);
        return [] as Fact[];
      }),
  );
  // locate shows a fact's page and selects its region.
  const locate = (f: Fact): void => {
    goto(f.page);
    setSelected(f.region);
  };
  // citedText is the cited region's words: a text block's text, or a table's or figure's title, once
  // its page is read.
  const citedText = (f: Fact): string => {
    rev();
    const p = data()?.doc.pages.find((x) => x.number === f.page);
    if (!p || !f.region) return "";
    return (
      p.textBlocks.find((x) => x.id === f.region)?.text ??
      p.tables.find((x) => x.id === f.region)?.title ??
      p.figures.find((x) => x.id === f.region)?.caption ??
      ""
    );
  };

  // attach checks a picked PDF is this datasheet's, by its SHA-256, and only then sends it.
  const attach = async (file: File | undefined): Promise<void> => {
    const d = data();
    if (!file || !d) return;
    setAttaching(true);
    setAttachMsg(null);
    try {
      const bytes = new Uint8Array(await file.arrayBuffer());
      const sha = await sha256Hex(bytes);
      const want = d.rec.contentHash.replace(/^sha256:/, "");
      if (sha !== want) {
        setAttachMsg({ ok: false, text: `${file.name} is not this datasheet's PDF. Its SHA-256 is ${sha}, and the datasheet's is ${want}.` });
        return;
      }
      const up = await props.deps.store.uploadDatasheetBlobs({ parts: [], pdf: bytes, contentHash: d.rec.contentHash, prepare: true });
      setAttachMsg({ ok: true, text: `Attached ${file.name}.` });
      setReload((k) => k + 1);
      if (up.operation) void followPrep(d.rec.name);
    } catch (e) {
      console.error("attaching the PDF failed", e);
      setAttachMsg({ ok: false, text: attachRefusal(e) });
    } finally {
      setAttaching(false);
    }
  };

  const total = (): number => data()?.rec.pageCount ?? 1;
  const goto = (n: number): void => {
    setPageNum(clampPage(n, total()));
    setSelected("");
  };

  // A datasheet missing pages may have a preparing operation to follow, from an earlier attach.
  createEffect(() => {
    const d = data();
    if (d && d.rec.pdfStored && d.pages.present < d.pages.pageCount && !open(prep())) void followPrep(d.rec.name);
  });

  // A page is read when the person reaches it, with its neighbours fetched ahead, and each page that
  // arrives redraws the page.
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
  // words are the page's text blocks, which stand in for the page when the PDF is not here.
  const words = () => {
    rev();
    return data()?.pdf ? [] : (docPage(pageNum())?.textBlocks ?? []);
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
                <div class="pv-actions">
                  <Show when={d().rec.pdfStored || d().pages.present > 0}>
                    <button class="pv-transcribe" type="button" onClick={() => props.deps.transcribe(d().rec)}>
                      Transcribe values
                    </button>
                  </Show>
                </div>
                <div class="pv-meta">
                  <Show when={partsText(d().rec)}>
                    <span class="pv-parts">{partsText(d().rec)}</span>
                  </Show>
                  <Show when={d().rec.maker}>
                    <span class="pv-maker">{d().rec.maker}</span>
                  </Show>
                </div>
                <Show when={!d().rec.pdfStored}>
                  <div class="pv-nopdf">
                    <span class="pv-nopdf-label">PDF not stored here.</span>
                    <Show when={d().rec.sourceUrl}>
                      <a class="pv-source" href={d().rec.sourceUrl} target="_blank" rel="noopener noreferrer">
                        Get it from its source
                      </a>
                    </Show>
                    <label class="pv-attach">
                      {attaching() ? "Attaching…" : "Attach PDF"}
                      <input
                        type="file"
                        accept="application/pdf,.pdf"
                        disabled={attaching()}
                        onChange={(e) => {
                          void attach(e.currentTarget.files?.[0]);
                          e.currentTarget.value = "";
                        }}
                      />
                    </label>
                    <span class="ld-hint">A PDF with the same SHA-256 lines up with every citation.</span>
                  </div>
                </Show>
                <Show when={attachMsg()}>
                  {(m) => <div class={m().ok ? "pv-attach-ok" : "ld-error pv-attach-error"}>{m().text}</div>}
                </Show>
                <Show when={prepareText(prep())}>
                  {(t) => <div class={`pv-prepare ${prep()?.state === OperationState.FAILED ? "ld-error" : ""}`}>{t()}</div>}
                </Show>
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
                <Show when={d().pages.present < d().pages.pageCount}>
                  <div>
                    <button class="pv-upload" type="button" onClick={() => setUploading(!uploading())}>
                      Upload pages…
                    </button>
                  </div>
                </Show>
                <Show when={uploading() && d().pages.present < d().pages.pageCount}>
                  <div class="pv-upload-help">
                    <div class="pv-upload-note">
                      This version can't upload pages from the browser. From the machine with{" "}
                      {d().rec.fileName ? <code>{d().rec.fileName}</code> : "the PDF"}, run:
                    </div>
                    <For each={pushCommands(props.deps.origin, d().rec, missingRuns(d().pages.spans()))}>
                      {(cmd, i) => (
                        <div class="ld-cmd-row">
                          <code class="ld-cmd pv-upload-cmd">{cmd}</code>
                          <button
                            class="ld-copy"
                            type="button"
                            onClick={() =>
                              void props.deps.copy(cmd).then(() => {
                                setCopiedAt(i());
                              })
                            }
                          >
                            {copiedAt() === i() ? "Copied" : "Copy"}
                          </button>
                        </div>
                      )}
                    </For>
                    <Show when={!d().rec.fileName}>
                      <div class="ld-hint">Replace {PLACEHOLDER_PDF} with the PDF's path.</div>
                    </Show>
                    <div class="ld-hint">Each command sends only its own pages, so several machines can run them at once.</div>
                  </div>
                </Show>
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
                      <div class="ds-empty pv-nopage">
                        {d().pdf
                          ? "Rendering page…"
                          : extracted(pageNum())
                            ? "Reading the page…"
                            : `Page ${pageNum()} is not extracted yet, and this server does not keep the PDF.`}
                      </div>
                    }
                  >
                    {(sz) => (
                      <div class="pv-sheet" data-page={pageNum()} style={{ "aspect-ratio": `${sz().w} / ${sz().h}` }}>
                        <Show when={shown()}>{(r) => r().canvas}</Show>
                        <For each={words()}>
                          {(t) => (
                            <div
                              class={`pv-text ${selected() === t.id ? "selected" : ""}`}
                              data-text={t.id}
                              style={{
                                left: pct(t.bbox?.x ?? 0, sz().w),
                                top: pct(t.bbox?.y ?? 0, sz().h),
                                width: pct(t.bbox?.width ?? 0, sz().w),
                                "min-height": pct(t.bbox?.height ?? 0, sz().h),
                              }}
                            >
                              {t.text}
                            </div>
                          )}
                        </For>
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
                <aside class="pv-facts">
                  <h3>Facts citing this datasheet</h3>
                  <Show when={facts()?.length} fallback={<div class="ld-note">{facts.loading ? "Reading the specs and drafts…" : "No spec or draft cites it yet."}</div>}>
                    <ul class="pv-fact-list">
                      <For each={facts() ?? []}>
                        {(f) => (
                          <li>
                            <button class="pv-fact" onClick={() => locate(f)}>
                              <span class="pv-fact-name">{f.name}</span>
                              <span class="pv-fact-val">{f.value}</span>
                              <span class="pv-fact-part">
                                {f.part}, {f.from}
                              </span>
                              <span class="pv-cite">
                                page {f.page}
                                {f.region ? `, ${f.region}` : ""}
                              </span>
                              <Show when={citedText(f)}>
                                <q class="pv-quote">{citedText(f)}</q>
                              </Show>
                            </button>
                          </li>
                        )}
                      </For>
                    </ul>
                  </Show>
                </aside>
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
