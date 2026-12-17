import { For, Show, createSignal } from "solid-js";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";
import type { EventBus } from "@panyam/tsappkit";
import { type PartsState, type PartsView, emptyParts } from "./parts.js";
import type { Parameter, PartSpec } from "@panyam/agni-client/gen/agni/v1/param/param_pb";
import { resolveToUrl } from "@agni/web-shared/dsrouter.js";
import type { PartRow } from "./parts.js";

// LIMIT_LABEL maps the PartSpec LimitKind enum (0 unspecified / 1 abs-max / 2 recommended /
// 3 characteristic) to the short badge a parameter row shows; the `lk-<n>` class colors it.
const LIMIT_LABEL: Record<number, string> = {
  1: "abs-max",
  2: "recommended",
  3: "characteristic",
};

// fmtVal renders a parameter's min/typ/max triple plus unit.
function fmtVal(p: Parameter): string {
  const v = p.value;
  if (!v) return "";
  const parts: string[] = [];
  if (v.min !== undefined) parts.push(`min ${v.min}`);
  if (v.typ !== undefined) parts.push(`typ ${v.typ}`);
  if (v.max !== undefined) parts.push(`max ${v.max}`);
  return parts.join(" / ") + (p.unit ? ` ${p.unit}` : "");
}

// fmtConditions joins the test conditions a value is valid under (the printed form, else the symbol).
function fmtConditions(p: Parameter): string {
  return p.conditions
    .map((c) => c.raw || c.symbol)
    .filter(Boolean)
    .join(", ");
}

// fmtPins names the terminals a parameter is bound to, resolving each spec-local pin id to the pin's
// PRINTED name, which is what a reviewer reads on the schematic and the datasheet. An id that does
// not resolve falls back to the id itself rather than vanishing, so a malformed spec is visible
// rather than silently rendering as part-wide.
//
// Empty for an unbound row. On a spec that declares pins, the caller labels such a row part-wide,
// since unlabelled it would look like a row the panel failed to render.
function fmtPins(p: Parameter, spec: PartSpec | undefined): string {
  if (!p.pinRefs.length) return "";
  const names = new Map((spec?.pins ?? []).map((pin) => [pin.id, pin.name]));
  return p.pinRefs.map((r) => names.get(r) || r).join(", ");
}

// fmtCitation renders the provenance back to the datasheet as doc ref + page + table/figure.
function fmtCitation(p: Parameter): string {
  const pr = p.prov;
  if (!pr) return "";
  const bits: string[] = [];
  if (pr.docRef) bits.push(pr.docRef);
  if (pr.page) bits.push(`p${pr.page}`);
  if (pr.tableOrFigure) bits.push(pr.tableOrFigure);
  return bits.join(" ");
}

// partUrl opens the part's document in the workbench at datasheetsUrl, found through the corpus
// listing as a review's unmet link finds it (agni issue 1212).
export function partUrl(datasheetsUrl: string, part: PartRow): string {
  return datasheetsUrl + resolveToUrl({ mpn: part.mpn, symbol: "", maker: part.spec?.manufacturer });
}

// citationUrl opens the part's document at the page a parameter cites, asking for the parameter's
// symbol, so the workbench proposes the rows derive reads for it. A parameter citing no page opens the
// document at its first.
export function citationUrl(datasheetsUrl: string, part: PartRow, p: Parameter): string {
  return datasheetsUrl + resolveToUrl({ mpn: part.mpn, symbol: p.symbol, maker: part.spec?.manufacturer, page: p.prov?.page });
}

// PartsPanel lists every datasheet-backed component (ref-des + MPN + parameter count). Clicking the
// ref-des locates the component on the canvas (onLocate); the ▸ toggle expands the row into its
// parameter tree (name/symbol, value, limit-kind, conditions, citation). A design with no joined
// specs shows an empty-state hint. With datasheetsUrl set, each MPN and citation links to the
// workbench there, and with it "" both are plain text.
function PartsPanel(props: { state: () => PartsState; onLocate: (refDes: string) => void; staticHost: boolean; datasheetsUrl: string }) {
  const [open, setOpen] = createSignal<Set<string>>(new Set());
  const toggle = (ref: string) =>
    setOpen((s) => {
      const n = new Set(s);
      if (n.has(ref)) n.delete(ref);
      else n.add(ref);
      return n;
    });
  return (
    <div class="parts">
      <Show
        when={props.state().parts.length > 0}
        fallback={
          <div class="parts-empty">
            {props.staticHost
              ? "No datasheet-backed parts in this design."
              : "No datasheet-backed parts in this design. Serve with --datasheets to enable."}
          </div>
        }
      >
        <For each={props.state().parts}>
          {(part) => (
            <div class="parts-row">
              <div class="parts-head">
                <button type="button" class="parts-toggle" onClick={() => toggle(part.refDes)} title="expand parameters">
                  {open().has(part.refDes) ? "▾" : "▸"}
                </button>
                <button type="button" class="parts-ref" onClick={() => props.onLocate(part.refDes)} title={`locate ${part.refDes}`}>
                  {part.refDes}
                </button>
                <Show when={props.datasheetsUrl} fallback={<span class="parts-mpn">{part.mpn}</span>}>
                  <a class="parts-mpn" href={partUrl(props.datasheetsUrl, part)} target="_blank" rel="noopener noreferrer" title="open the part's datasheet in the workbench">
                    {part.mpn}
                  </a>
                </Show>
                <span class="parts-count">{part.spec?.parameters.length ?? 0} params</span>
                <Show when={part.spec?.pins.length}>
                  <span class="parts-count">{part.spec?.pins.length} pins</span>
                </Show>
              </div>
              <Show when={open().has(part.refDes)}>
                <ul class="parts-params">
                  <For each={part.spec?.parameters ?? []}>
                    {(p) => (
                      <li class="parts-param">
                        <span class="parts-pname">{p.name || p.symbol || "(unnamed)"}</span>
                        <span class="parts-pval">{fmtVal(p)}</span>
                        <Show when={p.limitKind}>
                          <span class={`parts-limit lk-${p.limitKind}`}>{LIMIT_LABEL[p.limitKind] ?? ""}</span>
                        </Show>
                        <Show when={fmtPins(p, part.spec)}>
                          <span class="parts-pin">{fmtPins(p, part.spec)}</span>
                        </Show>
                        <Show when={!p.pinRefs.length && (part.spec?.pins.length ?? 0) > 0}>
                          <span class="parts-pin parts-pin-wide">part-wide</span>
                        </Show>
                        <Show when={fmtConditions(p)}>
                          <span class="parts-cond">@ {fmtConditions(p)}</span>
                        </Show>
                        <Show when={fmtCitation(p)}>
                          <Show when={props.datasheetsUrl} fallback={<span class="parts-cite">{fmtCitation(p)}</span>}>
                            <a class="parts-cite" href={citationUrl(props.datasheetsUrl, part, p)} target="_blank" rel="noopener noreferrer" title="open the cited page in the workbench">
                              {fmtCitation(p)}
                            </a>
                          </Show>
                        </Show>
                      </li>
                    )}
                  </For>
                </ul>
              </Show>
            </div>
          )}
        </For>
      </Show>
    </div>
  );
}

// partsPanelIsland mounts the panel and returns its command-down view (setState). onLocate is the
// intent up: the user clicked a component, so the presenter highlights it on the canvas. Same island
// shape as coveragePanelIsland / findingsPanelIsland. opts.datasheetsUrl is the workbench's base URL,
// from the page's data-datasheets-url, and "" when the server names none.
export function partsPanelIsland(
  el: HTMLElement,
  eventBus: EventBus | null,
  handlers: { onLocate: (refDes: string) => void },
  opts: { staticHost?: boolean; datasheetsUrl?: string } = {},
): { island: SolidIsland; view: PartsView } {
  const [state, setState] = signalView<PartsState>(emptyParts());
  const island = new SolidIsland(
    "parts",
    el,
    () => <PartsPanel state={state} onLocate={handlers.onLocate} staticHost={opts.staticHost ?? false} datasheetsUrl={opts.datasheetsUrl ?? ""} />,
    eventBus,
  );
  return { island, view: { setState } };
}
