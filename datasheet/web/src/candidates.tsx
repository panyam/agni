import { createEffect, createSignal, For, on, Show } from "solid-js";
import type { ProposedCandidate, ProposeCandidatesResponse } from "./gen/agni/v1/dsapi/datasheet_pb.js";
import { LimitKind } from "./gen/agni/v1/param/param_pb.js";

// CandidatesProps wires the panel to the workbench (agni issue 261). The panel holds no draft
// state. It asks for proposals, shows them, and hands an accepted one back.
export interface CandidatesProps {
  // symbol is the parameter a resolve request named, such as IOVDD, or empty. When set the panel
  // asks for proposals as soon as the datasheet has a doc-IR.
  symbol: () => string;
  // extracted is false until the datasheet has a doc-IR, and nothing can be proposed before then.
  extracted: () => boolean;
  propose: (symbol: string) => Promise<ProposeCandidatesResponse>;
  locate: (page: number, regionId: string) => void;
  // accept puts the candidate's row in the draft, holding under condition. Blank is unconditional.
  accept: (pc: ProposedCandidate, condition: string) => Promise<void>;
}

const LIMIT_WORD: Partial<Record<LimitKind, string>> = {
  [LimitKind.ABSOLUTE_MAX]: "absolute maximum",
  [LimitKind.RECOMMENDED_OPERATING]: "recommended operating",
  [LimitKind.CHARACTERISTIC]: "characteristic",
};

// valueText renders a proposed value as "max 3.63 V", or empty for a candidate with none.
export function valueText(pc: ProposedCandidate): string {
  const v = pc.parameter?.value;
  if (!v) return "";
  const parts: string[] = [];
  if (v.min !== undefined) parts.push(`min ${v.min}`);
  if (v.typ !== undefined) parts.push(`typ ${v.typ}`);
  if (v.max !== undefined) parts.push(`max ${v.max}`);
  return parts.join(" / ") + (pc.parameter?.unit ? ` ${pc.parameter.unit}` : "");
}

// citeText names where a candidate's quote is, as "page 643, p643.t1 row 3 column 4".
export function citeText(pc: ProposedCandidate): string {
  const c = pc.candidate?.citation;
  if (!c) return "";
  const cell = c.row >= 0 ? ` row ${c.row} column ${c.col}` : "";
  return `page ${c.page}, ${c.regionId}${cell}`;
}

function CandidateRow(props: { pc: ProposedCandidate; locate: CandidatesProps["locate"]; accept: CandidatesProps["accept"] }) {
  const [condition, setCondition] = createSignal("");
  const [state, setState] = createSignal<"" | "saving" | "accepted">("");
  const cite = () => props.pc.candidate?.citation;
  const show = (): void => {
    const c = cite();
    if (c) props.locate(c.page, c.regionId);
  };
  const accept = async (): Promise<void> => {
    setState("saving");
    try {
      await props.accept(props.pc, condition());
      setState("accepted");
    } catch {
      setState("");
    }
  };
  return (
    <li class="cd-row">
      <div class="cd-head">
        <span class="cd-val">{valueText(props.pc) || "no value read"}</span>
        <span class="cd-kind">{LIMIT_WORD[props.pc.parameter?.limitKind ?? LimitKind.UNSPECIFIED] ?? ""}</span>
      </div>
      <button class="cd-cite" title="show it on the page" onClick={show}>
        {citeText(props.pc)}
      </button>
      <q class="cd-quote">{cite()?.quote}</q>
      <div class="cd-source">
        from {props.pc.candidate?.source || "a proposer"}
        {props.pc.candidate?.confidence ? `, confidence ${props.pc.candidate.confidence.toFixed(2)}` : ""}
      </div>
      <Show
        when={props.pc.parameter?.value}
        fallback={<div class="cd-hint">This points at a passage with no value read. Transcribe it by hand from the region.</div>}
      >
        <Show when={state() !== "accepted"} fallback={<div class="cd-done">Accepted into the draft, verified by you.</div>}>
          <div class="cd-accept">
            <input
              class="cd-cond"
              placeholder="condition, blank if none"
              value={condition()}
              onInput={(e) => setCondition(e.currentTarget.value)}
            />
            <button class="cd-accept-btn" disabled={state() === "saving"} onClick={() => void accept()}>
              Accept
            </button>
          </div>
        </Show>
      </Show>
    </li>
  );
}

// CandidatesPanel asks the datasheet service for cited values of one parameter and lets a person
// check each against the page and accept it. A proposal whose quote is not in its cited region was
// already refused by the service, and the panel only counts those.
export function CandidatesPanel(props: CandidatesProps) {
  let symbolEl: HTMLInputElement | undefined;
  const [asked, setAsked] = createSignal("");
  const [resp, setResp] = createSignal<ProposeCandidatesResponse | null>(null);
  const [busy, setBusy] = createSignal(false);
  const [failed, setFailed] = createSignal("");

  const ask = async (symbol: string): Promise<void> => {
    symbol = symbol.trim();
    if (!symbol) return;
    setAsked(symbol);
    setBusy(true);
    setFailed("");
    try {
      setResp(await props.propose(symbol));
    } catch (e) {
      console.error("propose failed", e);
      setResp(null);
      setFailed("Asking for proposals failed (see console).");
    } finally {
      setBusy(false);
    }
  };

  // A resolve request names its symbol, so the panel asks once the datasheet has a doc-IR, and again
  // after an extraction gives it one.
  createEffect(
    on([props.symbol, props.extracted], ([symbol, extracted]) => {
      if (symbol && extracted) void ask(symbol);
    }),
  );

  return (
    <div class="cd-panel">
      <h3>Candidates</h3>
      <div class="cd-ask">
        <input class="cd-symbol" placeholder="symbol, such as VIN" value={props.symbol()} ref={symbolEl} />
        <button class="cd-propose" disabled={busy()} onClick={() => void ask(symbolEl?.value ?? "")}>
          Propose
        </button>
      </div>
      <Show when={!props.extracted()}>
        <div class="cd-hint">This datasheet has no doc-IR yet, so nothing can be proposed. Extract it, or transcribe by hand.</div>
      </Show>
      <Show when={failed()}>
        <div class="cd-error">{failed()}</div>
      </Show>
      <Show when={resp()}>
        {(r) => (
          <>
            <Show when={r().candidates.length === 0 && !busy()}>
              <div class="cd-hint">No cited candidate for {asked()}. Find it on the page and transcribe it by hand.</div>
            </Show>
            <Show when={r().refused > 0}>
              <div class="cd-hint">
                {r().refused} {r().refused === 1 ? "proposal was" : "proposals were"} dropped, since the quote was not in the region cited.
              </div>
            </Show>
            <ul class="cd-list">
              <For each={r().candidates}>{(pc) => <CandidateRow pc={pc} locate={props.locate} accept={props.accept} />}</For>
            </ul>
          </>
        )}
      </Show>
    </div>
  );
}
