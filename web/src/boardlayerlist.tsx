import { For, Show, createSignal, onCleanup } from "solid-js";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";
import type { BoardLayerRow, BoardStackView, PayloadStats } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { filterRows, type EveryLayerSetting, type LayerPreset } from "./boardlayers.js";
import { recolourable, type LayerColours } from "./layercolours.js";

// LayerControl is what a board layer list asks of its owner (agni 1351). A click on a row toggles
// it, a double-click shows it alone, and a preset button replaces the whole hidden set.
export interface LayerControl {
  onToggle: (name: string) => void;
  onSolo: (name: string) => void;
  onPreset: (preset: LayerPreset) => void;
  // everyLayer, when given, adds the checkbox that opens boards with every layer (agni issue 2185).
  everyLayer?: EveryLayerSetting;
  // colours, when given, makes each row's swatch a colour picker over the reader's own colours (agni
  // issue 2179).
  colours?: LayerColours;
}

const PRESETS: { preset: LayerPreset; label: string; title: string }[] = [
  { preset: "all", label: "All", title: "show every layer" },
  { preset: "none", label: "None", title: "hide every layer" },
  { preset: "front", label: "Front", title: "show the front side: its layers, the edge, the through copper and the zones" },
  { preset: "back", label: "Back", title: "show the back side: its layers, the edge, the through copper and the zones" },
];

// BoardLayerList is a board's layer rows with the preset buttons above them. The Sheets panel shows
// it under the Board tile for the canvas, and a sheet view beside the canvas shows it in a popover
// over its own hidden set (agni issue 1401), so both lists behave alike. A row the board's stack
// names shows its thickness, and the board's whole stack follows the rows, dielectrics included,
// since a dielectric draws nothing and has no row to toggle (agni 1603). A row the board catalog
// counted shows its chunk's size, so a reader sees which layer makes the board slow to fetch (agni
// issue 2038).
export function BoardLayerList(props: {
  rows: () => BoardLayerRow[];
  hidden: () => ReadonlySet<string>;
  layers: LayerControl;
  stack?: () => BoardStackView | undefined;
  stats?: () => Record<string, PayloadStats> | undefined;
  indent?: number;
  nav?: () => LayerNav | undefined;
  onFilter?: (text: string) => void;
}) {
  const shown = () => filterRows(props.rows(), props.nav?.()?.filter ?? "");
  // changed moves when the reader's colours do, so each swatch shows the colour its layer draws in.
  const [changed, setChanged] = createSignal(0);
  const colours = props.layers.colours;
  if (colours) onCleanup(colours.subscribe(() => setChanged((n) => n + 1)));
  const own = (r: BoardLayerRow): string | undefined => (changed(), colours?.get(r.name));
  return (
    <div class="board-layers" style={props.indent ? { "padding-left": `${props.indent}px` } : undefined}>
      <Show when={props.nav?.()}>
        {(nav) => (
          <>
            <input
              type="text"
              class="board-layer-filter"
              placeholder="filter layers"
              aria-label="filter layers"
              value={nav().filter}
              onInput={(e) => props.onFilter?.(e.currentTarget.value)}
            />
            <div class="board-layer-single" data-single={nav().single ?? ""}>
              {nav().single ? `${nav().single} alone · Enter shows the layers again` : "↑ ↓ move · Space shows or hides · Enter shows one alone"}
            </div>
          </>
        )}
      </Show>
      <div class="board-layer-presets" role="group" aria-label="board layer presets">
        <For each={PRESETS}>
          {(p) => (
            <button type="button" class="mode-btn board-layer-preset" title={p.title} onClick={() => props.layers.onPreset(p.preset)}>
              {p.label}
            </button>
          )}
        </For>
      </div>
      <Show when={props.layers.everyLayer}>{(setting) => <EveryLayerBox setting={setting()} />}</Show>
      <ul class="board-layer-rows" aria-label="board layers">
        <For each={shown()}>
          {(r) => (
            <li classList={{ cursor: props.nav?.()?.cursor === r.name }} data-cursor={props.nav?.()?.cursor === r.name ? "" : undefined}>
              {/*
                One click handler for the whole row, the checkbox included, read by the browser's own
                click count. The list draws its rows again on every state push, so a dblclick
                handler or two handlers racing a redraw lost the second click (agni 1351). A key
                press on the checkbox arrives as a click with detail 0 and toggles.
              */}
              <div
                class="board-layer-row"
                title={`${r.name}: double-click to show it alone`}
                onClick={(e) => (e.detail >= 2 ? props.layers.onSolo(r.name) : props.layers.onToggle(r.name))}
              >
                <input type="checkbox" checked={!props.hidden().has(r.name)} aria-label={r.name} />
                <Show when={colours && recolourable(r) ? colours : undefined} fallback={<span class="board-layer-swatch" style={{ background: r.color }} />}>
                  {(c) => <LayerSwatch row={r} own={own(r)} colours={c()} />}
                </Show>
                <span class="board-layer-name">{r.name}</span>
                <Show when={colours && own(r) ? colours : undefined}>{(c) => <ColourReset row={r} colours={c()} />}</Show>
                <Show when={r.thickness}>
                  <span class="board-layer-thickness" data-thickness={r.thickness}>
                    {r.thickness}
                  </span>
                </Show>
                <Show when={props.stats?.()?.[r.name]}>
                  {(st) => (
                    <span
                      class="board-layer-size"
                      data-bytes={String(st().bytes)}
                      title={`${st().vertices} vertices, ${st().primitives} primitives, ${st().labels} labels`}
                    >
                      {sizeLabel(Number(st().bytes))}
                    </span>
                  )}
                </Show>
              </div>
            </li>
          )}
        </For>
      </ul>
      <Show when={props.stack?.()?.rows.length}>
        <BoardStackTable stack={props.stack!()!} />
      </Show>
    </div>
  );
}

// LayerSwatch is a row's colour as a picker (agni issue 2179). A click on it stops there, so it never
// toggles the row.
function LayerSwatch(props: { row: BoardLayerRow; own: string | undefined; colours: LayerColours }) {
  return (
    <input
      type="color"
      class="board-layer-swatch board-layer-colour"
      data-layer-colour={props.row.name}
      data-own={props.own ? "" : undefined}
      value={props.own ?? props.row.color}
      title={`${props.row.name}'s colour`}
      aria-label={`${props.row.name} colour`}
      onClick={(e) => e.stopPropagation()}
      onInput={(e) => props.colours.set(props.row.name, e.currentTarget.value)}
    />
  );
}

// ColourReset puts a row the reader recoloured back in the server's colour. It follows the row's
// name, so the names stay in line.
function ColourReset(props: { row: BoardLayerRow; colours: LayerColours }) {
  return (
    <button
      type="button"
      class="board-layer-colour-reset"
      data-action="reset-colour"
      title={`back to ${props.row.name}'s own colour`}
      aria-label={`reset ${props.row.name} colour`}
      onClick={(e) => {
        e.stopPropagation();
        props.colours.reset(props.row.name);
      }}
    >
      ↺
    </button>
  );
}

// EveryLayerBox is the reader's choice to open boards with every layer rather than the side in view
// (agni issue 2185). It takes effect at the next open. Under the page's or the server's flag it shows
// on and cannot be changed.
function EveryLayerBox(props: { setting: EveryLayerSetting }) {
  const [on, setOn] = createSignal(props.setting.on);
  onCleanup(props.setting.subscribe(() => setOn(props.setting.on)));
  return (
    <label
      class="board-layer-every"
      title={props.setting.forced ? "this page opens boards with every layer, by its address or its server" : "open boards with every layer rather than the side in view, from the next open"}
    >
      <input type="checkbox" data-action="every-layer" checked={on()} disabled={props.setting.forced} onChange={(e) => props.setting.set(e.currentTarget.checked)} />
      Open boards with every layer
    </label>
  );
}

// BoardStackTable is the board's physical stack, top to bottom, then how the layers compare with
// the board thickness the file states. A row the file gives no thickness also says the typical
// thickness the stack view draws it at (agni issue 1593). A value a stackup table beside the board
// supplied is marked *, and a line under the table says where it came from (agni issue 2030).
function BoardStackTable(props: { stack: BoardStackView }) {
  const anySupplied = () => props.stack.rows.some((r) => (r.supplied ?? []).length > 0);
  return (
    <div class="board-stack" data-board-stack>
      <div class="board-stack-title">Stack</div>
      <table class="board-stack-rows" aria-label="board layer stack">
        <tbody>
          <For each={props.stack.rows}>
            {(r) => (
              <tr data-kind={r.kind} data-supplied={(r.supplied ?? []).join(" ")}>
                <td class="board-stack-name">{r.name}</td>
                <td class="board-stack-thickness" data-stack-thickness={r.thickness}>
                  {/* The column already says thickness, so a narrow drawer keeps every column in view. */}
                  {r.thicknessMm === undefined ? "unknown" : r.thickness}
                  <SuppliedMark row={r} field="thickness" />
                  <Show when={r.thicknessDefaulted}>
                    <span
                      class="board-stack-default"
                      data-stack-default={String(drawnMm(r))}
                      title="the stack view draws this layer at a typical thickness, since the file gives none"
                    >
                      {drawnMm(r) > 0 ? ` (drawn at ${drawnMm(r)} mm)` : " (drawn on the surface)"}
                    </span>
                  </Show>
                </td>
                <td class="board-stack-material">
                  {r.material}
                  <Show when={r.material}>
                    <SuppliedMark row={r} field="material" />
                  </Show>
                </td>
                <td class="board-stack-er" data-stack-er={r.epsilonR ?? ""}>
                  <Show when={r.epsilonR !== undefined}>
                    εr {r.epsilonR}
                    <SuppliedMark row={r} field="epsilon_r" />
                  </Show>
                </td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <Show when={anySupplied()}>
        <div class="board-stack-supplied-note">* from the stackup table beside the board, since its file left the value empty</div>
      </Show>
      <Show when={props.stack.summary}>
        <div class="board-stack-summary" data-disagrees={String(props.stack.disagrees)}>
          {props.stack.summary}
        </div>
      </Show>
    </div>
  );
}

// SuppliedMark is the * after a value a stackup table supplied, for a row the table supplied whole
// or for the one field.
function SuppliedMark(props: { row: BoardStackView["rows"][number]; field: string }) {
  return (
    <Show when={(props.row.supplied ?? []).some((f) => f === props.field || f === "row")}>
      <span class="board-stack-supplied" data-stack-supplied={props.field} title="from the stackup table beside the board">
        *
      </span>
    </Show>
  );
}

// drawnMm is how thick the engine draws a row, from its served depths (agni issue 1635), rounded to
// a tenth of a micrometre so a floating-point difference reads as the thickness it is.
function drawnMm(r: { topMm: number; bottomMm: number }): number {
  return Number((r.bottomMm - r.topMm).toFixed(4));
}

// sizeLabel is a byte count as a reader compares sizes, to one decimal place in KB or MB.
export function sizeLabel(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1 << 20) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1 << 20)).toFixed(1)} MB`;
}

// LayerNav is the layer popup's keyboard state (agni issue 2178): the filter typed, the row the
// arrow keys are on, and the row shown alone, if any.
export interface LayerNav {
  filter: string;
  cursor: string | null;
  single: string | null;
}

// LayerListState is what a mounted list draws. nav is set while the list is the layer popup.
export interface LayerListState {
  rows: BoardLayerRow[];
  hidden: ReadonlySet<string>;
  stack?: BoardStackView;
  stats?: Record<string, PayloadStats>;
  nav?: LayerNav;
}

// boardLayerListIsland mounts a list into an element that plain DOM code owns, such as a sheet
// view's popover, and returns the setter that redraws it.
export function boardLayerListIsland(
  el: HTMLElement,
  layers: LayerControl,
  onFilter?: (text: string) => void,
): { island: SolidIsland; setState: (s: LayerListState) => void } {
  const [state, setState] = signalView<LayerListState>({ rows: [], hidden: new Set() });
  const island = new SolidIsland(
    "board-layer-list",
    el,
    () => (
      <BoardLayerList
        rows={() => state().rows}
        hidden={() => state().hidden}
        stack={() => state().stack}
        stats={() => state().stats}
        nav={() => state().nav}
        onFilter={onFilter}
        layers={layers}
      />
    ),
    null,
  );
  return { island, setState };
}
