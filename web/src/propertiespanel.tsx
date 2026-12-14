import { For, Show, createMemo, createSignal, type Accessor } from "solid-js";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";
import type { EventBus } from "@panyam/tsappkit";
import { type Crumb, type Datasheet, type Focus, type PropertiesState, type Ref, reportLines } from "./properties.js";
import type { EntityQueryItem } from "./query.js";
import type { ClaimsState } from "./claims.js";
import type { Selection } from "./selection.js";
import type { WalkKindItem } from "./walk.js";

// PropertiesView is the command-down port: the presenter pushes one state per focus.
export interface PropertiesView {
  setState: (s: PropertiesState) => void;
  // setWalkKinds lists the walk kinds a part offers (ListWalkKinds, agni issue 1341). Until it is
  // called, the panel offers no walk.
  setWalkKinds?: (kinds: WalkKindItem[]) => void;
  // startMark opens the mark form for the selection, as the B key does (agni issue 1594).
  startMark?: () => void;
}

export interface PropertiesHandlers {
  // onFocus moves the selection, from a crumb or a reference inside the panel.
  onFocus: (f: Focus) => void;
  // onAsk opens one served question about the selection in a query tab of its own.
  onAsk: (sel: Selection, question: EntityQueryItem) => void;
  // onVerdict shows one of the selection's verdicts with its proof on the drawing (agni issue 897).
  onVerdict?: (id: string) => void;
  // onTrace names the selected part or pin as one end of a trace (agni issue 1133).
  onTrace?: (end: "from" | "to", sel: Selection) => void;
  // onWalk walks outwards from the selected part or pin by one walk kind (agni issue 1341).
  onWalk?: (kind: string, sel: Selection) => void;
  // onLengths measures the selected net and its differential-pair partner, against the net (agni
  // issue 2061).
  onLengths?: (net: string) => void;
  // onMark keeps a mark with a note on the selected part, pin or net (agni issue 1594). Absent, the
  // panel offers no mark.
  onMark?: (sel: Selection, note: string) => void;
  // onAssignment opens the assignment behind a claim in the Pack panel (agni issue 2424).
  onAssignment?: (name: string) => void;
}

// MarkForm takes a mark's note. Enter keeps it, and Escape closes the form.
function MarkForm(props: { onSubmit: (note: string) => void; onDone: () => void }) {
  const [note, setNote] = createSignal("");
  let input: HTMLInputElement | undefined;
  queueMicrotask(() => input?.focus());
  return (
    <form
      class="pr-mark-form"
      onSubmit={(e) => {
        e.preventDefault();
        props.onSubmit(note().trim());
        props.onDone();
      }}
    >
      <input ref={input} data-mark-note placeholder="a note the team sees" value={note()} onInput={(e) => setNote(e.currentTarget.value)} onKeyDown={(e) => e.key === "Escape" && props.onDone()} />
      <button type="submit" class="pr-mark-save">keep</button>
    </form>
  );
}

function emptyState(): PropertiesState {
  return { crumbs: [], kind: "", title: "", rows: [], groups: [] };
}

// The same three-way outcome the parts panel's empty state hints at, said per part.
function datasheetLine(d: Datasheet): string {
  switch (d.kind) {
    case "no-corpus":
      return "No datasheet corpus is connected, so nothing was looked up.";
    case "no-mpn":
      return "This part has no part number, so there is nothing to look up.";
    case "no-spec":
      return `The corpus has no spec for ${d.mpn}.`;
    case "spec":
      return `${d.mpn}, ${d.spec.parameters.length} parameters${d.corpus ? `, from the ${d.corpus} corpus` : ""}`;
  }
}

// ClaimsSection lists a selection's claims, each with its source and layer, the claims it beat, and
// the agreement between kinds (agni issue 2424). A source an assignment made opens it in the Pack
// panel.
function ClaimsSection(props: { claims: ClaimsState; onAssignment?: (name: string) => void }) {
  return (
    <details class="pr-group pr-claims" data-group="claims" open>
      <summary>
        claims <span class="pr-count">({props.claims.rows.length})</span>
      </summary>
      <table class="pr-claim-table">
        <tbody>
          <For each={props.claims.rows}>
            {(r) => (
              <tr class={r.counts ? "pr-claim" : "pr-claim pr-claim-beaten"} data-claim={`${r.key}=${r.producer}`}>
                <td class="pr-claim-key">{r.key}</td>
                <td class="pr-claim-value">{r.value}</td>
                <td class="pr-claim-kind">{r.kind}</td>
                <td class="pr-claim-source">
                  <Show when={r.assignment && props.onAssignment} fallback={r.producer}>
                    <button type="button" class="pr-claim-link" title={`open ${r.assignment} in the Pack panel`} onClick={() => props.onAssignment?.(r.assignment)}>
                      {r.producer}
                    </button>
                  </Show>
                  <Show when={r.selector}>
                    <span class="pr-claim-selector" title="the intent row found this net by a selector, not by its name">
                      {" "}
                      (row {r.selector})
                    </span>
                  </Show>
                </td>
                <td class="pr-claim-layer">{r.layer}</td>
                <td class={r.overlap ? "pr-claim-standing pr-claim-overlap" : "pr-claim-standing"}>
                  {r.standing}
                  <Show when={r.shadowed.length > 0}>
                    <span class="pr-claim-shadowed" title={r.shadowed.join("\n")}>
                      {" "}
                      over {r.shadowed.length}
                    </span>
                  </Show>
                </td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <For each={props.claims.agreements}>
        {(a) => (
          <div class={a.agrees ? "pr-agreement" : "pr-agreement pr-disagreement"} data-agreement={a.key}>
            {a.text}
          </div>
        )}
      </For>
    </details>
  );
}

function RefList(props: {
  refs: Ref[];
  empty?: string;
  onFocus: (f: Focus) => void;
  onVerdict?: (id: string) => void;
  sheetId?: string;
  // within is the area the panel shows or sits inside, so a reference followed from it keeps the
  // area as its parent (agni issue 904).
  within?: Selection;
}) {
  return (
    <Show when={props.refs.length > 0} fallback={<div class="pr-empty">{props.empty ?? "none"}</div>}>
      <ul class="pr-refs">
        <For each={props.refs}>
          {(r) => (
            <li class="pr-ref">
              <Show
                when={r.target}
                fallback={
                  <Show
                    when={r.sheet}
                    fallback={
                      <Show when={r.verdict && props.onVerdict} fallback={<span class="pr-ref-label">{r.label}</span>}>
                        <button
                          type="button"
                          class="pr-ref-go pr-ref-verdict"
                          data-verdict={r.verdict}
                          title="show this verdict's proof on the drawing"
                          onClick={() => props.onVerdict?.(r.verdict ?? "")}
                        >
                          {r.label}
                        </button>
                      </Show>
                    }
                  >
                    {(id) => (
                      <button type="button" class="pr-ref-go pr-ref-sheet" title={`show sheet ${r.label}`} onClick={() => props.onFocus({ level: "sheet", sheetId: id() })}>
                        {r.label}
                      </button>
                    )}
                  </Show>
                }
              >
                {(t) => (
                  <button type="button" class="pr-ref-go" onClick={() => props.onFocus({ level: "entity", sel: t(), sheetId: props.sheetId, within: props.within })}>
                    {r.label}
                  </button>
                )}
              </Show>
              <Show when={r.detail}>
                <span class="pr-ref-detail">{r.detail}</span>
              </Show>
            </li>
          )}
        </For>
      </ul>
    </Show>
  );
}

function PropertiesPanel(props: { state: () => PropertiesState; handlers: PropertiesHandlers; walkKinds?: Accessor<WalkKindItem[]>; marking?: Accessor<boolean>; setMarking?: (on: boolean) => void }) {
  const s = props.state;
  // A part, a pin or a net can carry a mark. An area or a bus cannot.
  const markable = () => !!props.handlers.onMark && !!s().sel && ["component", "pin", "net"].includes(s().sel!.kind);
  // The sheet an entity was picked on carries into the entity it leads to, so a walk inside the
  // panel keeps its breadcrumb.
  const sheetId = createMemo(() => {
    const sheet = s().crumbs.find((c) => c.focus.level === "sheet")?.focus;
    return sheet?.level === "sheet" ? sheet.sheetId : undefined;
  });
  const report = createMemo(() => reportLines(s().report));
  // traceable is a selected part or pin, either of which can end a trace.
  const traceable = () => {
    const sel = s().sel;
    return sel && (sel.kind === "component" || sel.kind === "pin") ? sel : undefined;
  };
  // measurable is the selected net's name, which the Lengths table measures.
  const measurable = () => {
    const sel = s().sel;
    return sel?.kind === "net" && sel.net ? sel.net : undefined;
  };
  return (
    <div class="properties">
      <nav class="pr-crumbs" aria-label="Selection">
        <For each={s().crumbs}>
          {(c: Crumb, i) => (
            <>
              <Show when={i() > 0}>
                <span class="pr-crumb-sep">›</span>
              </Show>
              <button
                type="button"
                class="pr-crumb"
                classList={{ "pr-crumb-current": i() === s().crumbs.length - 1 }}
                onClick={() => props.handlers.onFocus(c.focus)}
              >
                {c.label}
              </button>
            </>
          )}
        </For>
      </nav>
      <Show when={s().kind}>
        <div class="pr-head">
          <span class="pr-kind">{s().kind}</span>
          <span class="pr-title">{s().title}</span>
          <Show when={markable() && !props.marking?.()}>
            <button type="button" class="pr-mark" data-action="mark" title="Mark this with a note the team sees, and find it again on later revisions (B)" onClick={() => props.setMarking?.(true)}>
              mark
            </button>
          </Show>
        </div>
      </Show>
      <Show when={markable() && props.marking?.()}>
        <MarkForm onDone={() => props.setMarking?.(false)} onSubmit={(note) => props.handlers.onMark?.(s().sel!, note)} />
      </Show>
      <Show when={s().note}>
        <div class="pr-note">{s().note}</div>
      </Show>
      <Show when={s().rows.length > 0}>
        <dl class="pr-rows">
          <For each={s().rows}>
            {(r) => (
              <>
                <dt>{r.label}</dt>
                <dd data-row={r.label}>{r.value}</dd>
              </>
            )}
          </For>
        </dl>
      </Show>
      <Show when={s().datasheet}>
        {(d) => (
          <div class={`pr-datasheet pr-ds-${d().kind}`}>
            <span class="pr-section">datasheet</span> {datasheetLine(d())}
          </div>
        )}
      </Show>
      <Show when={s().claims}>
        {(c) => <ClaimsSection claims={c()} onAssignment={props.handlers.onAssignment} />}
      </Show>
      <For each={s().groups}>
        {(g) => (
          <details class="pr-group" data-group={g.name} open={g.refs.length > 0 && g.refs.length <= 12}>
            <summary>
              {g.name} <span class="pr-count">({g.refs.length})</span>
            </summary>
            <RefList refs={g.refs} empty={g.empty} onFocus={props.handlers.onFocus} onVerdict={props.handlers.onVerdict} sheetId={sheetId()} within={s().within} />
          </details>
        )}
      </For>
      <Show when={report()}>
        {(r) => (
          <div class="pr-report">
            <span class="pr-section">conversion</span> {r().counts}
            <Show when={r().box.length}>
              <div class="report-box">{r().box.length} unmapped (no device glyph): {r().box.join(" ")}</div>
            </Show>
            <Show when={r().unresolved.length}>
              <div class="report-unresolved">
                {r().unresolved.length} unresolved, pass --symbol-path: {r().unresolved.join(" ")}
              </div>
            </Show>
          </div>
        )}
      </Show>
      {/* The served questions about the selection, each opening a query tab of its own. The hover
          shows the query, so a reader sees what will run before running it. */}
      <Show when={s().ask}>
        {(a) => (
          <div class="pr-ask">
            <span class="pr-section">ask</span>
            <For each={a().questions}>
              {(q) => (
                <button type="button" class="pr-ask-go" title={`${q.query}\n\n${q.teaches}`} onClick={() => props.handlers.onAsk(a().sel, q)}>
                  {q.label}
                </button>
              )}
            </For>
          </div>
        )}
      </Show>
      <Show when={props.handlers.onWalk && (props.walkKinds?.() ?? []).length > 0 && traceable()}>
        {(sel) => (
          <div class="pr-walk">
            <span class="pr-section">walk</span>
            <For each={props.walkKinds!()}>
              {(k) => (
                <button type="button" class="pr-ask-go pr-walk-go" data-action="walk" data-walk-kind={k.name} title={k.summary} onClick={() => props.handlers.onWalk!(k.name, sel())}>
                  {k.title}
                </button>
              )}
            </For>
          </div>
        )}
      </Show>
      <Show when={props.handlers.onLengths && measurable()}>
        {(net) => (
          <div class="pr-lengths">
            <span class="pr-section">lengths</span>
            <button
              type="button"
              class="pr-ask-go pr-lengths-go"
              data-action="lengths"
              title="Measure this net and its differential partner in the Tables panel, with this net as the reference"
              onClick={() => props.handlers.onLengths!(net())}
            >
              with its pair
            </button>
          </div>
        )}
      </Show>
      <Show when={props.handlers.onTrace && traceable()}>
        {(sel) => (
          <div class="pr-trace">
            <span class="pr-section">trace</span>
            <button type="button" class="pr-ask-go pr-trace-from" onClick={() => props.handlers.onTrace!("from", sel())}>
              from here
            </button>
            <button type="button" class="pr-ask-go pr-trace-to" onClick={() => props.handlers.onTrace!("to", sel())}>
              to here
            </button>
          </div>
        )}
      </Show>
    </div>
  );
}

// propertiesPanelIsland mounts the panel and returns its view. Same island shape as the parts panel.
export function propertiesPanelIsland(
  el: HTMLElement,
  eventBus: EventBus | null,
  handlers: PropertiesHandlers,
): { island: SolidIsland; view: PropertiesView } {
  const [state, setState] = signalView<PropertiesState>(emptyState());
  const [walkKinds, setWalkKinds] = createSignal<WalkKindItem[]>([]);
  const [marking, setMarking] = createSignal(false);
  // A new selection closes a mark form opened for the last one. The presenter pushes several states
  // for one selection as its rows arrive, and those leave the form, and the note being typed, alone.
  const selKey = (sel?: Selection) => (sel ? JSON.stringify([sel.kind, sel.ref, sel.pin, sel.net, sel.refs]) : "");
  const setStateClosing = (st: PropertiesState) => {
    if (selKey(st.sel) !== selKey(state().sel)) setMarking(false);
    setState(st);
  };
  const island = new SolidIsland("properties", el, () => <PropertiesPanel state={state} handlers={handlers} walkKinds={walkKinds} marking={marking} setMarking={setMarking} />, eventBus);
  return { island, view: { setState: setStateClosing, setWalkKinds, startMark: () => setMarking(true) } };
}
