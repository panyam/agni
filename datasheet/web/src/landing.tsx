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

// LandingDeps is what the landing page reads and calls. The page's boot passes the real clients, and
// a test passes fakes.
export interface LandingDeps {
  // browse shows the mounted folders' tree.
  browse: () => void;
  catalog: CatalogClients;
  // needs lists the parts the boards need data for, or is null while no rpc answers it.
  needs: NeedsCall | null;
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
    </div>
  );
}

// landingIsland mounts the landing page in el.
export function landingIsland(el: HTMLElement, eventBus: EventBus | null, deps: LandingDeps): { island: SolidIsland } {
  const island = new SolidIsland("ds-landing", el, () => <Landing deps={deps} />, eventBus);
  return { island };
}
