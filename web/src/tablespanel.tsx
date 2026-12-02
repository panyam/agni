import { For, Show } from "solid-js";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";
import type { EventBus } from "@panyam/tsappkit";
import type { Table, TableRow } from "@panyam/agni-client/gen/agni/v1/webapi/tables_pb";
import { type CompareOptions, type LengthsOptions, type TablesSourceKey, type TablesState, type TablesView, emptyTables } from "./tables.js";

// LOCATABLE are the column kinds a cell click can find on the drawing by the cell alone. A pin needs
// its part as well as its name, so a pin column stays text, and locateTarget finds a pin finding.
const LOCATABLE = new Set(["net", "component"]);

// LocateTarget is what a click on a table cell finds on the drawing. A pin names its part in subject
// and its designator in pin, and a verdict is found by its id, since its subjects cell spells a whole
// tuple.
export interface LocateTarget {
  kind: string;
  subject: string;
  pin?: string;
}

// locateTarget says what a click on cell i of a row finds, or null when the cell names nothing.
// - A cell whose row or column names a net or a part finds it by the cell.
// - A findings row marks its ref cell "pin" (service/tabulate.go). The row's pin column holds the pin.
// - A verdicts row finds its verdict by its verdict_id cell, from a click on its subjects cell.
// Columns are found by the names `check --format csv` publishes (agni issue 1539).
export function locateTarget(t: Table, r: TableRow, i: number): LocateTarget | null {
  const cell = r.cells[i] ?? "";
  if (cell === "") return null;
  const col = (name: string) => t.columns.findIndex((c) => c.name === name);
  const kind = r.cellKinds[i] || t.columns[i]?.kind || "";
  if (LOCATABLE.has(kind)) return { kind, subject: cell };
  if (r.cellKinds[i] === "pin") {
    const pin = r.cells[col("pin")] ?? "";
    return pin ? { kind: "pin", subject: cell, pin } : null;
  }
  if (t.name === "verdicts" && t.columns[i]?.name === "subjects") {
    const id = r.cells[col("verdict_id")] ?? "";
    return id ? { kind: "verdict", subject: id } : null;
  }
  return null;
}

// SOURCES are the buttons that choose what the panel shows. The comparison's appear while one is open.
const SOURCES: { key: TablesSourceKey; label: string; title: string; compare: boolean }[] = [
  { key: "checks", label: "Checks", title: "The check run on screen, as its findings, verdicts and skipped rules", compare: false },
  { key: "compare", label: "Comparison", title: "What changed between the two revisions, a row per change", compare: true },
  { key: "compare-a", label: "Checks, old", title: "The checks run over the comparison's old side", compare: true },
  { key: "compare-b", label: "Checks, new", title: "The checks run over the comparison's new side", compare: true },
  { key: "lengths", label: "Lengths", title: "Each net's routed length, vias, skew and delay on the board, as agni lengths measures them", compare: false },
];

// TablesPanel renders the tables TableService.Tabulate projects from one answer (agni issue 898). It
// orders nothing itself: a header click asks for the engine's order, and Save CSV writes the engine's
// bytes, so what is on screen is what the CLI's csv holds.
function TablesPanel(props: {
  state: () => TablesState;
  onSource: (key: TablesSourceKey, compare: CompareOptions) => void;
  onLengths: (lengths: LengthsOptions) => void;
  onSelect: (i: number) => void;
  onSort: (column: string) => void;
  onSave: () => void;
  onLocate: (kind: string, subject: string, pin?: string) => void;
}) {
  let netsEl: HTMLInputElement | undefined;
  let refEl: HTMLInputElement | undefined;
  const measure = () => props.onLengths({ nets: netsEl?.value ?? "", reference: refEl?.value ?? "" });
  const active = () => props.state().tables[props.state().active];
  const arrow = (col: string) => (props.state().orderBy === col ? " ▲" : props.state().orderBy === `-${col}` ? " ▼" : "");
  // The options show only beside the comparison, so a change asks for the comparison again.
  const setCompare = (patch: Partial<CompareOptions>) => props.onSource("compare", { ...props.state().compare, ...patch });
  return (
    <div class="tables-panel">
      <div class="tables-sources" role="toolbar">
        <For each={SOURCES.filter((s) => !s.compare || props.state().compareOpen)}>
          {(s) => (
            <button
              type="button"
              class="tables-source"
              classList={{ active: props.state().source === s.key }}
              data-source={s.key}
              title={s.title}
              disabled={props.state().loading}
              onClick={() => props.onSource(s.key, props.state().compare)}
            >
              {s.label}
            </button>
          )}
        </For>
        <Show when={props.state().source === "compare"}>
          <label class="tables-option" title="Also pair a net renamed and changed slightly with its old self, as agni diff does when asked for near-renames">
            <input type="checkbox" class="tables-near-renames" checked={props.state().compare.nearRenames} onChange={(e) => setCompare({ nearRenames: e.currentTarget.checked })} />
            near-renames
          </label>
          <label class="tables-option" title="Also list every net that did not change">
            <input type="checkbox" class="tables-equal" checked={props.state().compare.equal} onChange={(e) => setCompare({ equal: e.currentTarget.checked })} />
            unchanged nets
          </label>
        </Show>
      </div>
      <Show when={props.state().source === "lengths"}>
        <form
          class="tables-lengths"
          onSubmit={(e) => {
            e.preventDefault();
            measure();
          }}
        >
          <label class="tables-option" title="Net names or patterns, separated by commas. * matches any run and ? one character, without case. Empty measures the selected net.">
            nets
            <input type="text" class="tables-lengths-nets" placeholder="*USBC*_D*, or the selected net" value={props.state().lengths.nets} ref={netsEl} />
          </label>
          <label class="tables-option" title="The net each row's skew is measured against">
            against
            <input type="text" class="tables-lengths-ref" placeholder="reference net" value={props.state().lengths.reference} ref={refEl} />
          </label>
          <button type="submit" class="tables-lengths-measure" disabled={props.state().loading}>
            Measure
          </button>
        </form>
      </Show>
      <Show when={props.state().note !== ""}>
        <p class="tables-note">{props.state().note}</p>
      </Show>
      <Show when={props.state().source === ""}>
        <p class="tables-empty">Choose an answer to see it as the tables a csv carries.</p>
      </Show>
      <Show when={props.state().error !== ""}>
        <p class="tables-error">{props.state().error}</p>
      </Show>
      <Show when={props.state().tables.length > 0}>
        <div class="tables-head">
          <span class="tables-label">{props.state().label}</span>
          <For each={props.state().tables}>
            {(t, i) => (
              <button type="button" class="tables-tab" classList={{ active: i() === props.state().active }} data-table={t.name} onClick={() => props.onSelect(i())}>
                {t.name} <span class="tables-tab-count">{t.rows.length}</span>
              </button>
            )}
          </For>
          <button type="button" class="tables-save" title="Save this table as a csv file, the same file agni writes as csv" disabled={!active()} onClick={() => props.onSave()}>
            Save CSV
          </button>
        </div>
        <Show when={active()}>
          {(t) => (
            <>
              <table class="query-table tables-table">
                <thead>
                  <tr>
                    <For each={t().columns}>
                      {(c) => (
                        <th class="query-sortable" data-column={c.name} title={`Order by ${c.name}`} onClick={() => props.onSort(c.name)}>
                          {c.name}
                          {arrow(c.name)}
                        </th>
                      )}
                    </For>
                  </tr>
                </thead>
                <tbody>
                  <For each={t().rows}>
                    {(r) => (
                      <tr class="tables-row">
                        <For each={r.cells}>
                          {(cell, i) => {
                            // A row names its own cell's kind where the column names different kinds
                            // on different rows, such as a diff's subject (TableRow.cell_kinds).
                            const target = locateTarget(t(), r, i());
                            return (
                              <td>
                                <Show when={target} fallback={<>{cell}</>}>
                                  {(at) => (
                                    <button
                                      type="button"
                                      class="query-locate tables-locate"
                                      data-kind={at().kind}
                                      onClick={() => (at().pin ? props.onLocate(at().kind, at().subject, at().pin) : props.onLocate(at().kind, at().subject))}
                                    >
                                      {cell}
                                    </button>
                                  )}
                                </Show>
                              </td>
                            );
                          }}
                        </For>
                      </tr>
                    )}
                  </For>
                </tbody>
              </table>
              <div class="query-count tables-count">{t().rows.length} row(s)</div>
            </>
          )}
        </Show>
      </Show>
    </div>
  );
}

// tablesPanelIsland mounts the panel and returns its view, per
// docsite/content/architecture/web-client.md#wiring-a-new-panel. The TablesPresenter pushes state
// through view.setState and the handlers carry the reader's choices back to it.
export function tablesPanelIsland(
  el: HTMLElement,
  eventBus: EventBus | null,
  handlers: {
    onSource: (key: TablesSourceKey, compare: CompareOptions) => void;
    onLengths: (lengths: LengthsOptions) => void;
    onSelect: (i: number) => void;
    onSort: (column: string) => void;
    onSave: () => void;
    onLocate: (kind: string, subject: string, pin?: string) => void;
  },
): { island: SolidIsland; view: TablesView } {
  const [state, setState] = signalView<TablesState>(emptyTables());
  const island = new SolidIsland(
    "tables",
    el,
    () => <TablesPanel state={state} onSource={handlers.onSource} onLengths={handlers.onLengths} onSelect={handlers.onSelect} onSort={handlers.onSort} onSave={handlers.onSave} onLocate={handlers.onLocate} />,
    eventBus,
  );
  return { island, view: { setState } };
}
