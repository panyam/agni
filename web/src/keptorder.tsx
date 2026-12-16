// KeptOrder edits an ordered list of libraries or rule sets in place: each row with Up and Remove,
// and a picker that adds one the list does not hold. A project's and a design's Edit modals use it
// (agni issue 2660).

import { createSignal, For, Show } from "solid-js";
import type { Kept } from "./keptkinds.js";
import { keptPageOf, lastSegment } from "./storepages.js";

// KeptOrder is an ordered list of library or rule set names, each with Up and Remove, and a picker
// that adds one the list does not hold yet. attr names the data attribute each row carries its name
// in. onChange gets the whole new list.
export function KeptOrder(props: { names: string[]; kept: Kept[]; testid: string; attr: string; add: string; addTestid: string; empty?: string; onChange: (names: string[]) => void }) {
  const unused = () => props.kept.filter((k) => !props.names.includes(k.name));
  return (
    <>
      <Show when={props.names.length === 0 && props.empty}>
        <p class="lb-note" data-testid={`${props.testid}-empty`}>
          {props.empty}
        </p>
      </Show>
      <ol class="lb-packs" data-testid={props.testid}>
        <For each={props.names}>
          {(k, i) => (
            <li {...{ [props.attr]: k }}>
              <a href={keptPageOf(k)}>{k}</a>{" "}
              <Show when={i() > 0}>
                <button type="button" onClick={() => props.onChange(moveUp(props.names, i()))}>
                  Up
                </button>
              </Show>{" "}
              <button type="button" class="lb-delete" onClick={() => props.onChange(props.names.filter((x) => x !== k))}>
                Remove
              </button>
            </li>
          )}
        </For>
      </ol>
      <Show when={unused().length > 0}>
        <AddOne label={props.add} testid={props.addTestid} options={unused().map((k) => ({ value: k.name, label: k.title || lastSegment(k.name) }))} onAdd={(k) => props.onChange([...props.names, k])} />
      </Show>
    </>
  );
}

// moveUp swaps the item at i with the one before it.
export function moveUp(list: string[], i: number): string[] {
  const out = [...list];
  [out[i - 1], out[i]] = [out[i], out[i - 1]];
  return out;
}

// AddOne is a select and a button that adds the chosen option.
function AddOne(props: { label: string; testid: string; options: { value: string; label: string }[]; onAdd: (value: string) => void }) {
  const [chosen, setChosen] = createSignal("");
  return (
    <p class="lb-add" data-testid={props.testid}>
      <select value={chosen()} onChange={(e) => setChosen(e.currentTarget.value)}>
        <option value="">{props.label.toLowerCase()}…</option>
        <For each={props.options}>{(o) => <option value={o.value}>{o.label}</option>}</For>
      </select>{" "}
      <button type="button" disabled={!chosen()} onClick={() => props.onAdd(chosen())}>
        {props.label}
      </button>
    </p>
  );
}
