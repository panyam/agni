// The workbench's opening page at /datasheets/, shown while no document is open (agni issue 2578).
// It asks which part a person wants, rather than which file. The mounted folders' tree is still
// there, behind Browse files.
import { createMemo, createResource, createSignal, For, Show, type Resource } from "solid-js";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import { resolveToUrl } from "@agni/web-shared/dsrouter.js";
import { pushedToUrl } from "@agni/web-shared/dsrouter.js";
import {
  badges,
  draftTarget,
  draftText,
  label,
  loadCatalog,
  openTarget,
  partsOf,
  searchParts,
  type Catalog,
  type CatalogClients,
} from "./landingdata.js";
import { needTarget, readNeeds, type NeedsCall } from "./needs.js";
import {
  createFrom,
  datasheetUrl,
  pushCommand,
  readPicked,
  refusal,
  type CountPages,
  type CreateCall,
  type PickedPdf,
} from "./adddatasheet.js";
import type { StoredDs } from "./landingdata.js";

// LandingDeps is what the landing page reads and calls. The page's boot passes the real clients, and
// a test passes fakes.
export interface LandingDeps {
  // browse shows the mounted folders' tree.
  browse: () => void;
  catalog: CatalogClients;
  // needs lists the parts the boards need data for, or is null while no rpc answers it.
  needs: NeedsCall | null;
  // countPages reads a picked PDF's page count, and create makes the datasheet.
  countPages: CountPages;
  create: CreateCall;
  // origin is this server's address, which the push command names.
  origin: string;
  // copy puts text on the clipboard.
  copy: (text: string) => Promise<void>;
  // addParts fills in Add a datasheet's part numbers, as /datasheets/?add=MPN asks when the resolve
  // page finds no datasheet for a part (agni issue 2595).
  addParts?: string;
}

function Search(props: { catalog: Resource<Catalog> }) {
  const catalog = props.catalog;
  const [query, setQuery] = createSignal("");
  const parts = createMemo(() => (catalog() ? partsOf(catalog()!) : []));
  const found = createMemo(() => searchParts(parts(), query()));
  return (
    <section class="ld-sec ld-search">
      <label class="ld-search-label">
        Find a part or datasheet
        <input
          class="ld-search-input"
          type="search"
          placeholder="Part number, maker or title, such as TXB0104"
          value={query()}
          onInput={(e) => setQuery(e.currentTarget.value)}
        />
      </label>
      <Show when={catalog.loading}>
        <div class="ld-note ld-loading">Reading the datasheets, specs and drafts…</div>
      </Show>
      <Show when={query().trim() && !catalog.loading}>
        <Show
          when={found().length > 0}
          fallback={
            <div class="ld-none">
              No part or datasheet matches {query().trim()}.{" "}
              <a class="ld-resolve" href={resolveToUrl({ mpn: query().trim(), symbol: "" })}>
                Look for {query().trim()} in the corpus listing
              </a>
            </div>
          }
        >
          <ul class="ld-results">
            <For each={found()}>
              {(r) => (
                <li class="ld-result">
                  <a class="ld-part" href={openTarget(r)}>
                    {label(r)}
                  </a>
                  <Show when={r.maker}>
                    <span class="ld-maker">{r.maker}</span>
                  </Show>
                  <For each={badges(r)}>{(b) => <span class={`ld-badge ld-badge-${b.kind}`}>{b.text}</span>}</For>
                </li>
              )}
            </For>
          </ul>
        </Show>
      </Show>
      <For each={catalog()?.notes ?? []}>{(n) => <div class="ld-note ld-source-note">{n}</div>}</For>
    </section>
  );
}

// Needs lists the parts the boards need data for, the latest revision of each series unless the
// person asks for every revision. The rows keep the rpc's order.
function Needs(props: { deps: LandingDeps }) {
  const [all, setAll] = createSignal(false);
  // The source is an object, since createResource never fetches for a false source. A failure other
  // than a missing rpc says so, rather than reading as no needs.
  const [failed, setFailed] = createSignal(false);
  const [rows] = createResource(
    () => ({ all: all() }),
    (src) =>
      readNeeds(props.deps.needs, src.all).then(
        (r) => (setFailed(false), r),
        (e) => {
          console.error("listing the parts boards need failed", e);
          setFailed(true);
          return null;
        },
      ),
  );
  return (
    <section class="ld-sec ld-needs">
      <h3>
        Parts your boards need data for
        <label class="ld-toggle">
          <input type="checkbox" class="ld-all-revs" checked={all()} onChange={(e) => setAll(e.currentTarget.checked)} />
          All revisions
        </label>
      </h3>
      <Show when={!rows.loading} fallback={<div class="ld-note">Asking which parts the boards need…</div>}>
        <Show
          when={rows()?.length}
          fallback={
            <div class="ld-note ld-needs-none">
              {failed() ? "Asking which parts the boards need failed (see console)." : "No boards report needs yet."}
            </div>
          }
        >
          <ul class="ld-list">
            <For each={rows() ?? []}>
              {(r) => (
                <li class="ld-row ld-need">
                  <a class="ld-part" href={needTarget(r)}>
                    {r.mpn}
                  </a>
                  <Show when={r.maker}>
                    <span class="ld-maker">{r.maker}</span>
                  </Show>
                  <span class="ld-symbols">{r.symbols.join(", ")}</span>
                  <span class="ld-meta ld-blocked">
                    {r.checksBlocked} {r.checksBlocked === 1 ? "check" : "checks"} blocked
                  </span>
                  <span class="ld-meta ld-boards">{r.boards.join(", ")}</span>
                </li>
              )}
            </For>
          </ul>
        </Show>
      </Show>
    </section>
  );
}

// Drafts lists every draft, with who saved it last and when, each opening the datasheet it cites.
function Drafts(props: { catalog: Resource<Catalog> }) {
  return (
    <section class="ld-sec ld-drafts">
      <h3>Drafts</h3>
      <Show when={props.catalog()?.drafts.length} fallback={<div class="ld-note">{props.catalog.loading ? "Reading the drafts…" : "No drafts yet."}</div>}>
        <ul class="ld-list">
          <For each={props.catalog()?.drafts ?? []}>
            {(d) => (
              <li class="ld-row ld-draft">
                <a class="ld-part" href={draftTarget(d)}>
                  {d.mpn}
                </a>
                <Show when={d.spec?.manufacturer}>
                  <span class="ld-maker">{d.spec?.manufacturer}</span>
                </Show>
                <span class="ld-meta ld-draft-by">{draftText(d)}</span>
              </li>
            )}
          </For>
        </ul>
      </Show>
    </section>
  );
}

// Datasheets lists the pushed datasheets, each with its parts, how many of its pages are extracted,
// and whether this server keeps its PDF.
function Datasheets(props: { catalog: Resource<Catalog> }) {
  return (
    <section class="ld-sec ld-datasheets">
      <h3>Datasheets</h3>
      <Show
        when={props.catalog()?.datasheets.length}
        fallback={<div class="ld-note">{props.catalog.loading ? "Reading the datasheets…" : "No datasheets pushed yet."}</div>}
      >
        <ul class="ld-list">
          <For each={props.catalog()?.datasheets ?? []}>
            {(ds) => (
              <li class="ld-row ld-ds">
                <a class="ld-part" href={pushedToUrl(ds.name)}>
                  {ds.title || ds.name}
                </a>
                <span class="ld-maker ld-ds-parts">{[...ds.variants, ...ds.covers.filter((c) => !ds.variants.includes(c))].join(", ")}</span>
                <span class="ld-meta ld-ds-pages">
                  Pages {ds.pagesPresent} of {ds.pageCount} extracted
                </span>
                <span class={`ld-badge ${ds.pdfStored ? "ld-badge-datasheet" : ""} ld-ds-pdf`}>{ds.pdfStored ? "PDF stored" : "PDF not stored"}</span>
              </li>
            )}
          </For>
        </ul>
      </Show>
    </section>
  );
}

// AddDatasheet creates a datasheet from a PDF on the person's machine, sending no bytes. It then
// shows the datasheet's URL and the command that reads and sends its pages.
function AddDatasheet(props: { deps: LandingDeps }) {
  const [picked, setPicked] = createSignal<PickedPdf | null>(null);
  const [reading, setReading] = createSignal(false);
  const [error, setError] = createSignal("");
  const [created, setCreated] = createSignal<StoredDs | null>(null);
  const [copied, setCopied] = createSignal(false);
  const [busy, setBusy] = createSignal(false);
  let parts!: HTMLInputElement;
  let maker!: HTMLInputElement;
  let title!: HTMLInputElement;
  let source!: HTMLInputElement;

  const pick = async (file: File | undefined): Promise<void> => {
    setPicked(null);
    setCreated(null);
    setError("");
    if (!file) return;
    setReading(true);
    try {
      setPicked(await readPicked(file, props.deps.countPages));
    } catch (e) {
      console.error("reading the PDF failed", e);
      setError(`Reading ${file.name} failed: ${e instanceof Error ? e.message : String(e)}`);
    } finally {
      setReading(false);
    }
  };
  const submit = async (e: Event): Promise<void> => {
    e.preventDefault();
    const pdf = picked();
    if (!pdf) return;
    setBusy(true);
    setError("");
    try {
      setCreated(await createFrom(props.deps.create, pdf, { parts: parts.value, maker: maker.value, title: title.value, sourceUrl: source.value }));
    } catch (err) {
      console.error("creating the datasheet failed", err);
      setError(refusal(err));
    } finally {
      setBusy(false);
    }
  };
  const command = (): string => {
    const ds = created();
    const pdf = picked();
    return ds && pdf ? pushCommand(props.deps.origin, ds, pdf.fileName, 1, ds.pageCount) : "";
  };
  const copy = async (): Promise<void> => {
    await props.deps.copy(command());
    setCopied(true);
  };

  return (
    <section class="ld-sec ld-add" id="add">
      <h3>Add a datasheet</h3>
      <form class="ld-add-form" onSubmit={(e) => void submit(e)}>
        <label class="ld-field ld-field-wide">
          PDF on this machine
          <input class="ld-file" type="file" accept="application/pdf,.pdf" onChange={(e) => void pick(e.currentTarget.files?.[0])} />
        </label>
        <Show when={reading()}>
          <div class="ld-note">Reading the PDF…</div>
        </Show>
        <Show when={picked()}>
          {(p) => (
            <div class="ld-picked">
              {p().fileName}: {p().pageCount} {p().pageCount === 1 ? "page" : "pages"}, sha256 <code class="ld-sha">{p().sha256}</code>
            </div>
          )}
        </Show>
        <label class="ld-field">
          Part numbers
          <input class="ld-parts" ref={parts} placeholder="TXB0104PWR, TXB0104RUTR" value={props.deps.addParts ?? ""} />
        </label>
        <label class="ld-field">
          Maker
          <input class="ld-maker-in" ref={maker} placeholder="Texas Instruments" />
        </label>
        <label class="ld-field">
          Title
          <input class="ld-title-in" ref={title} placeholder="TXB0104 4-bit voltage translator" />
        </label>
        <label class="ld-field">
          Source URL
          <input class="ld-source-in" ref={source} type="url" placeholder="https://www.ti.com/lit/ds/symlink/txb0104.pdf" />
        </label>
        <div class="ld-field-wide">
          <button class="ld-create" type="submit" disabled={!picked() || busy()}>
            {busy() ? "Creating…" : "Create datasheet"}
          </button>
          <span class="ld-hint"> Creating sends only the PDF's hash and page count.</span>
        </div>
      </form>
      <Show when={error()}>
        <div class="ld-error">{error()}</div>
      </Show>
      <Show when={created()}>
        {(ds) => (
          <div class="ld-created">
            <div>
              Created{" "}
              <a class="ld-created-url" href={datasheetUrl(props.deps.origin, ds())}>
                {datasheetUrl(props.deps.origin, ds())}
              </a>
              , pages {ds().pagesPresent} of {ds().pageCount} extracted.
            </div>
            <div class="ld-note">Read and send its pages from the machine with the PDF:</div>
            <div class="ld-cmd-row">
              <code class="ld-cmd">{command()}</code>
              <button class="ld-copy" type="button" onClick={() => void copy()}>
                {copied() ? "Copied" : "Copy"}
              </button>
            </div>
            <div class="ld-hint">
              Ranges can be split across machines. One machine runs --pages 1-20 while another runs --pages 21-{ds().pageCount}, and each sends
              only its own pages.
            </div>
          </div>
        )}
      </Show>
    </section>
  );
}

export function Landing(props: { deps: LandingDeps }) {
  const [catalog] = createResource(() => loadCatalog(props.deps.catalog));
  return (
    <div class="ld-page">
      <h2 class="ld-title">Which part?</h2>
      <p class="ld-lead">
        Find a part or a datasheet, or pick a part your boards need data for.{" "}
        <button class="ld-link ld-browse" onClick={() => props.deps.browse()}>
          Browse files
        </button>
      </p>
      <Search catalog={catalog} />
      <Needs deps={props.deps} />
      <div class="ld-cols">
        <Drafts catalog={catalog} />
        <Datasheets catalog={catalog} />
      </div>
      <AddDatasheet deps={props.deps} />
    </div>
  );
}

// landingIsland mounts the landing page in el.
export function landingIsland(el: HTMLElement, eventBus: EventBus | null, deps: LandingDeps): { island: SolidIsland } {
  const island = new SolidIsland("ds-landing", el, () => <Landing deps={deps} />, eventBus);
  return { island };
}
