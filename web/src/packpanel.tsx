import { For, Show, createEffect, createMemo, createSignal } from "solid-js";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";
import type { EventBus } from "@panyam/tsappkit";
import type { Table } from "@panyam/agni-client/gen/agni/v1/webapi/tables_pb";
import { type PackState, type PackView, type PartKind, type PartRow, emptyPack } from "./pack.js";
import { subjectOf } from "./lexicon.js";

export interface PackHandlers {
  onOpen: (pack: string) => void;
  onRanks: (name: string, overrides: string[], yieldsTo: string[]) => void;
  onAddAssignment: (name: string, pattern: string, sets: Record<string, string>) => void;
  onAddKey: (name: string, type: string, values: string[]) => void;
  onRemove: (kind: PartKind, name: string) => void;
  onTryHere: () => void;
  onTryEverywhere: () => void;
  onCommit: () => void;
  onSave: () => void;
  onDiscard: () => void;
  onLocate: (kind: string, name: string) => void;
}

const KINDS: PartKind[] = ["assignment", "key", "edge class", "group kind", "assert"];

function list(text: string): string[] {
  return text
    .split(/[,\s]+/)
    .map((s) => s.trim())
    .filter(Boolean);
}

// parseSets reads "role=rail domain=io" into a map, ignoring a word with no "=".
export function parseSets(text: string): Record<string, string> {
  const out: Record<string, string> = {};
  for (const w of list(text)) {
    const i = w.indexOf("=");
    if (i > 0) out[w.slice(0, i)] = w.slice(i + 1);
  }
  return out;
}

// Ranks edits an assignment's overrides and yields_to, the edit that settles an overlap.
function Ranks(props: { row: PartRow; on: PackHandlers }) {
  const [over, setOver] = createSignal(props.row.overrides.join(", "));
  const [yields, setYields] = createSignal(props.row.yieldsTo.join(", "));
  return (
    <div class="pack-ranks">
      <label>
        overrides <input aria-label={`${props.row.name} overrides`} value={over()} onInput={(e) => setOver(e.currentTarget.value)} />
      </label>
      <label>
        yields to <input aria-label={`${props.row.name} yields to`} value={yields()} onInput={(e) => setYields(e.currentTarget.value)} />
      </label>
      <button type="button" class="pack-ranks-set" onClick={() => props.on.onRanks(props.row.name, list(over()), list(yields()))}>
        Set
      </button>
    </div>
  );
}

function AddAssignment(props: { on: PackHandlers }) {
  const [name, setName] = createSignal("");
  const [pattern, setPattern] = createSignal("");
  const [sets, setSets] = createSignal("");
  const add = () => {
    if (!name().trim() || !pattern().trim()) return;
    props.on.onAddAssignment(name().trim(), pattern().trim(), parseSets(sets()));
    setName("");
    setPattern("");
    setSets("");
  };
  return (
    <div class="pack-add">
      <input placeholder="name" aria-label="new assignment name" value={name()} onInput={(e) => setName(e.currentTarget.value)} />
      <input placeholder="RE2 pattern" aria-label="new assignment pattern" value={pattern()} onInput={(e) => setPattern(e.currentTarget.value)} />
      <input placeholder="role=rail domain=io" aria-label="new assignment sets" value={sets()} onInput={(e) => setSets(e.currentTarget.value)} />
      <button type="button" onClick={add}>
        Add assignment
      </button>
    </div>
  );
}

function AddKey(props: { on: PackHandlers }) {
  const [name, setName] = createSignal("");
  const [type, setType] = createSignal("string");
  const [values, setValues] = createSignal("");
  const add = () => {
    if (!name().trim()) return;
    props.on.onAddKey(name().trim(), type(), type() === "enum" ? list(values()) : []);
    setName("");
    setValues("");
  };
  return (
    <div class="pack-add">
      <input placeholder="key" aria-label="new key name" value={name()} onInput={(e) => setName(e.currentTarget.value)} />
      <select aria-label="new key type" value={type()} onChange={(e) => setType(e.currentTarget.value)}>
        <For each={["string", "enum", "voltage", "current"]}>{(t) => <option value={t}>{t}</option>}</For>
      </select>
      <Show when={type() === "enum"}>
        <input placeholder="IO, CORE" aria-label="new key values" value={values()} onInput={(e) => setValues(e.currentTarget.value)} />
      </Show>
      <button type="button" onClick={add}>
        Add key
      </button>
    </div>
  );
}

function ChangeTable(props: { table: Table; onLocate: PackHandlers["onLocate"] }) {
  const title = () => `${props.table.rows.length} ${props.table.name.replace(/_/g, " ")}`;
  return (
    <div class="pack-result" data-table={props.table.name}>
      <div class="lex-result-title">{title()}</div>
      <Show when={props.table.rows.length > 0}>
        <table class="query-table">
          <thead>
            <tr>
              <For each={props.table.columns}>{(c) => <th>{c.name}</th>}</For>
            </tr>
          </thead>
          <tbody>
            <For each={props.table.rows}>
              {(r) => {
                const s = subjectOf(props.table, r.cells);
                return (
                  <tr class="pack-change" onClick={() => s && props.onLocate(s.kind, s.name)}>
                    <For each={r.cells}>{(c) => <td>{c}</td>}</For>
                  </tr>
                );
              }}
            </For>
          </tbody>
        </table>
      </Show>
    </div>
  );
}

// PackPanel reads a pack part by part and edits a draft of it (agni issue 2423). Nothing it edits
// reaches a design until Commit: Try asks what the draft would change, and Save writes the file.
function PackPanel(props: { state: () => PackState; on: PackHandlers }) {
  const s = props.state;
  const stored = () => s().pack.kind !== "conventions";
  const byKind = createMemo(() => KINDS.map((k) => ({ kind: k, rows: s().rows.filter((r) => r.kind === k) })).filter((g) => g.rows.length > 0 || (g.kind === "assignment" && s().pack.kind !== "ruleset")));
  createEffect(() => {
    const f = s().focus;
    if (!f) return;
    queueMicrotask(() => document.querySelector(`[data-part="assignment:${CSS.escape(f)}"]`)?.scrollIntoView({ block: "nearest" }));
  });
  return (
    <div class="pack-panel">
      <div class="lex-bar pack-bar">
        <select aria-label="pack" value={s().pack.name} onChange={(e) => props.on.onOpen(e.currentTarget.value)}>
          <For each={s().packs}>{(p) => <option value={p.name}>{p.label}</option>}</For>
        </select>
        <span class="pack-draft-count">{s().draft ? `draft: ${s().draft} change(s)` : "no draft"}</span>
      </div>
      <div class="lex-bar pack-actions">
        <button type="button" class="pack-try" disabled={s().busy || s().draft === 0 || s().pack.kind === "ruleset"} onClick={props.on.onTryHere}>
          Try here
        </button>
        <Show when={s().canTryAll}>
          <button type="button" class="pack-try-all" disabled={s().busy || s().draft === 0} onClick={props.on.onTryEverywhere}>
            Try on every design
          </button>
          <button type="button" class="pack-commit" disabled={s().busy || s().draft === 0} onClick={props.on.onCommit}>
            Commit
          </button>
        </Show>
        <button type="button" class="pack-save" onClick={props.on.onSave}>
          Save YAML
        </button>
        <button type="button" class="pack-discard" disabled={s().draft === 0} onClick={props.on.onDiscard}>
          Discard
        </button>
      </div>
      <Show when={s().error}>
        <div class="checks-error" role="alert">
          {s().error}
        </div>
      </Show>
      <Show when={s().busy}>
        <div class="lex-note">reading the design under the pack and under the draft…</div>
      </Show>
      <Show when={s().tables}>
        {(ts) => (
          <div class="pack-results">
            <div class="lex-note pack-tried">tried on {s().tried}</div>
            <For each={ts()}>{(t) => <ChangeTable table={t} onLocate={props.on.onLocate} />}</For>
          </div>
        )}
      </Show>
      <For each={byKind()}>
        {(g) => (
          <details class="lex-group pack-group" data-kind={g.kind} open={g.kind === "assignment"}>
            <summary>
              {g.kind}s <span class="pr-count">({g.rows.length})</span>
            </summary>
            <For each={g.rows}>
              {(r) => (
                <div class={`lex-row pack-row${r.edited ? ` pack-row-${r.edited}` : ""}${s().focus === r.name && r.kind === "assignment" ? " pack-row-focus" : ""}`} data-part={`${r.kind}:${r.name}`}>
                  <span class="lex-kind">{r.name}</span>
                  <span class="lex-value">{r.summary}</span>
                  <span class="lex-source">{r.layer}</span>
                  <Show when={r.edited}>
                    <span class="pack-edited">{r.edited === "remove" ? "removed" : "changed"}</span>
                  </Show>
                  <Show when={r.editable}>
                    <button type="button" class="lex-remove" aria-label={`remove ${r.kind} ${r.name}`} onClick={() => props.on.onRemove(r.kind, r.name)}>
                      ×
                    </button>
                  </Show>
                  <Show when={r.kind === "assignment" && r.editable && r.edited !== "remove"}>
                    <Ranks row={r} on={props.on} />
                  </Show>
                </div>
              )}
            </For>
            <Show when={g.kind === "assignment" && s().pack.kind !== "ruleset"}>
              <AddAssignment on={props.on} />
            </Show>
          </details>
        )}
      </For>
      <Show when={s().pack.kind !== "ruleset"}>
        <details class="lex-group pack-group" data-kind="new-key">
          <summary>declare a key</summary>
          <AddKey on={props.on} />
        </details>
      </Show>
      <Show when={!stored()}>
        <div class="lex-note">The design's own conventions are a value. Try runs the draft on this design, and Save writes them as a conventions file to keep. The vocabularies below edit their patterns.</div>
      </Show>
    </div>
  );
}

// packPanelIsland mounts the panel and returns its view.
export function packPanelIsland(el: HTMLElement, eventBus: EventBus | null, handlers: PackHandlers): { island: SolidIsland; view: PackView } {
  const [state, setState] = signalView<PackState>(emptyPack());
  const island = new SolidIsland("pack", el, () => <PackPanel state={state} on={handlers} />, eventBus);
  return { island, view: { setState } };
}
