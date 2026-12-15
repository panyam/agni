import { createSignal, For, Show, type JSX } from "solid-js";
import { LimitKind, PinFunction, Modality, type PartSpec, type Parameter, type Pin, type PinRelation, type SourceDoc } from "./gen/agni/v1/param/param_pb.js";
import { REGION_TYPES, type Region, type RegionType } from "./regions.js";
import {
  paramsForRegion, pinsForRegion, relationsForRegion, derivePinId, fmtRelation, docRevisionNote,
  type NewParamFields, type NewPinFields, type NewRelationFields,
} from "./bank.js";
import { ValidationProblem_Kind, type ValidationProblem } from "./gen/agni/v1/dsapi/datasheet_pb.js";

// The pin functions the editor offers. UNSPECIFIED IS INCLUDED here, unlike LIMIT_LABELS below,
// because a pin table may have no type column, and refusing such a pin would lose its numbering.
const PIN_FUNCTIONS: [PinFunction, string][] = [
  [PinFunction.POWER_INPUT, "Power input"],
  [PinFunction.POWER_OUTPUT, "Power output"],
  [PinFunction.GROUND, "Ground"],
  [PinFunction.INPUT, "Input"],
  [PinFunction.OUTPUT, "Output"],
  [PinFunction.BIDIRECTIONAL, "Bidirectional (I/O)"],
  [PinFunction.PASSIVE, "Passive"],
  [PinFunction.NO_CONNECT, "No connect"],
  [PinFunction.UNSPECIFIED, "Not stated"],
];

// The limit kinds the editor offers, with human labels. UNSPECIFIED is excluded because a rule cannot
// dispatch on an unknown kind, so a manual row must classify.
const LIMIT_LABELS: [LimitKind, string][] = [
  [LimitKind.ABSOLUTE_MAX, "Absolute max"],
  [LimitKind.RECOMMENDED_OPERATING, "Recommended operating"],
  [LimitKind.CHARACTERISTIC, "Characteristic"],
];

// Modality is taken from the vendor's own modal verb, so the labels quote the words an author is
// looking at on the page rather than naming the enum. UNSPECIFIED is excluded as in LIMIT_LABELS,
// since a hand-transcribed relation has a sentence in front of it that says which of the two it is.
const MODALITY_LABELS: [Modality, string][] = [
  [Modality.REQUIRED, "must / shall / never"],
  [Modality.RECOMMENDED, "should / recommended"],
];

// TranscribeHandlers is everything the panel reads and writes, provided by the workbench which owns
// the bank state. The accessors are reactive (they re-read on any bank edit); the mutators persist.
export interface TranscribeHandlers {
  // children render at the top of the panel, above the drafts. The workbench puts its Candidates
  // panel there (agni issue 261).
  children?: JSX.Element;
  spec: () => PartSpec;
  // doc is the open datasheet's SourceDoc in the draft, whose title and revision the panel shows.
  doc: () => SourceDoc;
  // draftMpn is the MPN the draft is keyed by, or empty before one exists; suggestedMpn is what a new
  // draft offers; startDraft creates it. Nothing is saved before startDraft (agni issue 749).
  draftMpn: () => string;
  suggestedMpn: () => string;
  startDraft: (mpn: string) => void;
  // citingDrafts is the MPNs of the drafts citing this datasheet; selectDraft switches to one,
  // newDraft starts another (a family datasheet feeds one per part), and publish validates the open
  // draft into the published corpus.
  citingDrafts: () => string[];
  selectDraft: (mpn: string) => void;
  newDraft: () => void;
  publish: () => void;
  region: () => Region | null;
  regionType: () => RegionType;
  deletableRegion: () => boolean;
  onDeleteRegion: () => void;
  setType: (t: RegionType) => void;
  setMeta: (patch: Partial<{ mpn: string; manufacturer: string; deviceClass: string; docTitle: string }>) => void;
  addParam: (f: NewParamFields) => void;
  deleteParam: (p: Parameter) => void;
  addPin: (f: NewPinFields) => void;
  deletePin: (p: Pin) => void;
  setPinNumber: (pin: Pin, packageRef: string, number: string) => void;
  addPackage: (id: string, name: string, suffix: string) => void;
  deletePackage: (id: string) => void;
  toggleBinding: (p: Parameter, pinId: string) => void;
  addRelation: (f: NewRelationFields) => void;
  deleteRelation: (r: PinRelation) => void;
  // The server's verdict on the last save. The editor renders it and never recomputes it.
  problems: () => ValidationProblem[];
}

// numOrUndef parses an editor numeric field, leaving it unset (RangeValue has explicit presence) for
// blank or non-numeric input rather than coercing to 0; a missing max is not a max of zero.
function numOrUndef(s: string): number | undefined {
  const t = s.trim();
  if (t === "") return undefined;
  const n = Number(t);
  return Number.isFinite(n) ? n : undefined;
}

// fmtRange renders a parameter's min/typ/max for the transcribed-rows list, omitting absent fields.
function fmtRange(p: Parameter): string {
  const v = p.value;
  if (!v) return "";
  const parts: string[] = [];
  if (v.min !== undefined) parts.push(`min ${v.min}`);
  if (v.typ !== undefined) parts.push(`typ ${v.typ}`);
  if (v.max !== undefined) parts.push(`max ${v.max}`);
  return parts.join(" / ");
}

function ParamEditor(props: { onAdd: (f: NewParamFields) => void }) {
  const [name, setName] = createSignal("");
  const [symbol, setSymbol] = createSignal("");
  const [limit, setLimit] = createSignal<LimitKind>(LimitKind.ABSOLUTE_MAX);
  const [min, setMin] = createSignal("");
  const [typ, setTyp] = createSignal("");
  const [max, setMax] = createSignal("");
  const [unit, setUnit] = createSignal("");
  const [cond, setCond] = createSignal("");

  const add = (): void => {
    if (!name().trim() && !symbol().trim()) return; // a row needs at least a name or a symbol
    props.onAdd({
      name: name().trim(),
      symbol: symbol().trim(),
      limitKind: limit(),
      min: numOrUndef(min()),
      typ: numOrUndef(typ()),
      max: numOrUndef(max()),
      unit: unit().trim(),
      condition: cond(),
    });
    setName(""); setSymbol(""); setMin(""); setTyp(""); setMax(""); setUnit(""); setCond("");
  };

  return (
    <div class="tx-editor">
      <label class="tx-field">Name<input value={name()} onInput={(e) => setName(e.currentTarget.value)} /></label>
      <label class="tx-field">Symbol<input placeholder="VIN" value={symbol()} onInput={(e) => setSymbol(e.currentTarget.value)} /></label>
      <label class="tx-field">Limit kind
        <select value={limit()} onChange={(e) => setLimit(Number(e.currentTarget.value) as LimitKind)}>
          <For each={LIMIT_LABELS}>{([v, l]) => <option value={v}>{l}</option>}</For>
        </select>
      </label>
      <div class="tx-range">
        <label class="tx-field">min<input value={min()} onInput={(e) => setMin(e.currentTarget.value)} /></label>
        <label class="tx-field">typ<input value={typ()} onInput={(e) => setTyp(e.currentTarget.value)} /></label>
        <label class="tx-field">max<input value={max()} onInput={(e) => setMax(e.currentTarget.value)} /></label>
        <label class="tx-field">unit<input placeholder="V" value={unit()} onInput={(e) => setUnit(e.currentTarget.value)} /></label>
      </div>
      <label class="tx-field">Condition<input placeholder="TA = 25°C (text only)" value={cond()} onInput={(e) => setCond(e.currentTarget.value)} /></label>
      <button class="tx-add" onClick={add}>Add parameter</button>
    </div>
  );
}

// PinEditor transcribes one pin of a pin table. The id defaults from the name (lowercased) because
// that is right almost always and the two are edited together; it stays editable because a part that
// prints one name on several terminals needs distinct ids for exactly those pins.
function PinEditor(props: { onAdd: (f: NewPinFields) => void; taken: () => string[] }) {
  const [id, setId] = createSignal("");
  const [name, setName] = createSignal("");
  const [fn, setFn] = createSignal<PinFunction>(PinFunction.POWER_INPUT);
  const [desc, setDesc] = createSignal("");
  const [idTouched, setIdTouched] = createSignal(false);
  const effectiveId = (): string => (idTouched() ? id() : derivePinId(name(), props.taken()));

  const add = (): void => {
    if (!name().trim() || !effectiveId()) return;
    props.onAdd({ id: effectiveId(), name: name().trim(), fn: fn(), description: desc().trim() });
    setId(""); setName(""); setDesc(""); setIdTouched(false);
  };

  return (
    <div class="tx-editor">
      <label class="tx-field">Pin name<input placeholder="VCCA" value={name()} onInput={(e) => setName(e.currentTarget.value)} /></label>
      <label class="tx-field">Id
        {/* Read the typed value BEFORE touching either signal. Setting idTouched first flips
            effectiveId from the derived name to id(), which is still empty, and Solid writes that
            empty string back into this input synchronously, so the first character typed is lost. */}
        <input
          placeholder="vcca"
          value={effectiveId()}
          onInput={(e) => {
            const typed = e.currentTarget.value;
            setIdTouched(true);
            setId(typed);
          }}
        />
      </label>
      <label class="tx-field">Function
        <select value={fn()} onChange={(e) => setFn(Number(e.currentTarget.value) as PinFunction)}>
          <For each={PIN_FUNCTIONS}>{([v, l]) => <option value={v}>{l}</option>}</For>
        </select>
      </label>
      <label class="tx-field">Description<input placeholder="A-port supply voltage…" value={desc()} onInput={(e) => setDesc(e.currentTarget.value)} /></label>
      <button class="tx-add" onClick={add}>Add pin</button>
    </div>
  );
}

// RelationEditor transcribes one pin-to-pin constraint. It sits under the pins rather than with the
// packages because its source text is the pin table's own description column, which is also where
// its provenance comes from.
//
// The bound is a min and a max ON THE DIFFERENCE, subject minus reference (see NewRelationFields in
// bank.ts for why). The list below reads each stored relation back as a comparison, so the author can
// check it against the printed sentence.
function RelationEditor(props: { pins: () => Pin[]; onAdd: (f: NewRelationFields) => void }) {
  const [subject, setSubject] = createSignal("");
  const [reference, setReference] = createSignal("");
  const [min, setMin] = createSignal("");
  const [max, setMax] = createSignal("");
  const [unit, setUnit] = createSignal("V");
  const [modality, setModality] = createSignal<Modality>(Modality.REQUIRED);
  const [raw, setRaw] = createSignal("");

  // A pin cannot track itself, which param.Validate rejects structurally. Refusing it here saves the
  // author a round trip to learn that.
  const usable = (): boolean => !!subject() && !!reference() && subject() !== reference();

  const add = (): void => {
    if (!usable()) return;
    props.onAdd({
      subjectPinRef: subject(),
      referencePinRef: reference(),
      min: numOrUndef(min()),
      max: numOrUndef(max()),
      unit: unit().trim(),
      modality: modality(),
      raw: raw().trim(),
    });
    setMin(""); setMax(""); setRaw("");
  };

  return (
    <div class="tx-editor">
      <div class="tx-range">
        <label class="tx-field">Pin
          <select value={subject()} onChange={(e) => setSubject(e.currentTarget.value)}>
            <option value="">select…</option>
            <For each={props.pins()}>{(p) => <option value={p.id}>{p.name || p.id}</option>}</For>
          </select>
        </label>
        <label class="tx-field">tracks
          <select value={reference()} onChange={(e) => setReference(e.currentTarget.value)}>
            <option value="">select…</option>
            <For each={props.pins()}>{(p) => <option value={p.id}>{p.name || p.id}</option>}</For>
          </select>
        </label>
      </div>
      <div class="tx-range">
        <label class="tx-field">min diff<input placeholder="unbounded" value={min()} onInput={(e) => setMin(e.currentTarget.value)} /></label>
        <label class="tx-field">max diff<input placeholder="0" value={max()} onInput={(e) => setMax(e.currentTarget.value)} /></label>
        <label class="tx-field">unit<input placeholder="V" value={unit()} onInput={(e) => setUnit(e.currentTarget.value)} /></label>
        <label class="tx-field">Wording
          <select value={modality()} onChange={(e) => setModality(Number(e.currentTarget.value) as Modality)}>
            <For each={MODALITY_LABELS}>{([v, l]) => <option value={v}>{l}</option>}</For>
          </select>
        </label>
      </div>
      <label class="tx-field">As printed<input placeholder="VCCA <= VCCB" value={raw()} onInput={(e) => setRaw(e.currentTarget.value)} /></label>
      <button class="tx-add" disabled={!usable()} onClick={add}>Add relation</button>
    </div>
  );
}

// PackageList declares the bodies the part ships in. It sits with the datasheet metadata rather than
// under a region because a package is a property of the part, not of any one table.
function PackageList(props: { spec: () => PartSpec; onAdd: (id: string, name: string, suffix: string) => void; onDelete: (id: string) => void }) {
  const [id, setId] = createSignal("");
  const [name, setName] = createSignal("");
  const [suffix, setSuffix] = createSignal("");
  // Deleting a package takes every designator recorded against it, so it asks first. The confirm is
  // INLINE rather than window.confirm, because a native dialog blocks the page and breaks browser
  // automation. It names the count, since "delete" and "delete and lose 14 pin numbers" are different
  // decisions.
  const [confirming, setConfirming] = createSignal("");
  const numbersIn = (pkgId: string): number =>
    props.spec().pins.reduce((n, pin) => n + pin.numbers.filter((x) => x.packageRef === pkgId).length, 0);
  const add = (): void => {
    if (!id().trim()) return;
    props.onAdd(id(), name(), suffix());
    setId(""); setName(""); setSuffix("");
  };
  return (
    <div class="tx-packages">
      <h4>Packages</h4>
      <ul class="tx-pkg-list">
        <For each={props.spec().packages}>
          {(p) => (
            <li class="tx-row">
              <span class="tx-pkg-id">{p.id}</span>
              <span class="tx-pkg-name">{p.name}</span>
              <Show
                when={confirming() === p.id}
                fallback={<button class="tx-del" title="delete package" onClick={() => setConfirming(p.id)}>×</button>}
              >
                <button
                  class="tx-confirm"
                  title={`permanently drops ${numbersIn(p.id)} designator(s)`}
                  onClick={() => { props.onDelete(p.id); setConfirming(""); }}
                >
                  drop {numbersIn(p.id)} number{numbersIn(p.id) === 1 ? "" : "s"}?
                </button>
                <button class="tx-cancel" onClick={() => setConfirming("")}>cancel</button>
              </Show>
            </li>
          )}
        </For>
      </ul>
      <div class="tx-range">
        <label class="tx-field">id<input placeholder="pw" value={id()} onInput={(e) => setId(e.currentTarget.value)} /></label>
        <label class="tx-field">name<input placeholder="PW (TSSOP-14)" value={name()} onInput={(e) => setName(e.currentTarget.value)} /></label>
        <label class="tx-field">MPN suffix<input placeholder="PW" value={suffix()} onInput={(e) => setSuffix(e.currentTarget.value)} /></label>
      </div>
      <button class="tx-add" onClick={add}>Add package</button>
    </div>
  );
}

// TranscribePanel is the manual backend's editor: datasheet metadata (once), a region's routing
// type, and, for a table region, the parameter rows transcribed against it. A non-table type shows
// where its extraction lands (WS13-002/003) rather than a table editor, so the tag is captured but
// no wrong-shaped transcription is offered.
export function TranscribePanel(props: TranscribeHandlers) {
  let startEl: HTMLInputElement | undefined;
  return (
    <div class="tx-panel">
      {props.children}
      <Show when={props.citingDrafts().length > 0}>
        <div class="tx-drafts">
          <h3>Drafts</h3>
          <For each={props.citingDrafts()}>
            {(mpn) => (
              <button class={mpn === props.draftMpn() ? "tx-draft active" : "tx-draft"} onClick={() => props.selectDraft(mpn)}>
                {mpn}
              </button>
            )}
          </For>
          <Show when={props.draftMpn()}>
            <button class="tx-draft" title="start a draft for another part this datasheet covers" onClick={() => props.newDraft()}>
              New draft
            </button>
          </Show>
        </div>
      </Show>
      <div class="tx-meta">
        <h3>Datasheet</h3>
        {/* The document's own identity, as the vendor prints it. It is seeded from the doc-IR title,
            which producers fill with a PART number ("LM1117") rather than a document number and
            revision, so it usually needs correcting from the cover page. A verification snapshots
            this string, and "verified against LM1117" reads the same before and after a reissue.
            Read through the accessor so the field tracks bank edits. */}
        <label class="tx-field" title="the vendor's document number and revision, as printed on the cover page">
          Document
          <input
            placeholder="SNOS412Q - REVISED JANUARY 2023"
            value={props.doc().title}
            onInput={(e) => props.setMeta({ docTitle: e.currentTarget.value })}
          />
        </label>
        <div class="tx-docrev">{docRevisionNote(props.doc().contentHash)}</div>
        {/* A draft is keyed by its MPN, so the field is fixed once the draft exists. Before that it
            is the start of one: the suggestion is only a guess from the file name, and nothing is
            saved until the author confirms or edits it. */}
        <Show
          when={props.draftMpn()}
          fallback={
            <div class="tx-start">
              <label class="tx-field">
                MPN
                <input placeholder="LM1117" value={props.suggestedMpn()} ref={startEl} />
              </label>
              {/* A part takes facts only from a spec naming its maker, so the start asks for it
                  (agni issue 2633). A needs row fills it in. */}
              <label class="tx-field" title="a part reads only a spec naming its maker">
                Manufacturer
                <input placeholder="Texas Instruments" data-testid="start-maker" value={props.spec().manufacturer} onInput={(e) => props.setMeta({ manufacturer: e.currentTarget.value })} />
              </label>
              <button onClick={() => props.startDraft(startEl?.value ?? "")}>Start draft</button>
              <div class="tx-docrev">Nothing is saved until you start a draft for a part number and its maker.</div>
            </div>
          }
        >
          <label class="tx-field" title="a draft is keyed by its MPN">
            MPN
            <input value={props.draftMpn()} readOnly />
          </label>
          <button class="tx-publish" title="validate this draft and make it the published spec checks read" onClick={() => props.publish()}>
            Publish {props.draftMpn()}
          </button>
        </Show>
        <Show when={props.draftMpn()}>
          <label class="tx-field">Manufacturer<input value={props.spec().manufacturer} onInput={(e) => props.setMeta({ manufacturer: e.currentTarget.value })} /></label>
        </Show>
        <label class="tx-field">Device class<input placeholder="ldo" value={props.spec().deviceClass} onInput={(e) => props.setMeta({ deviceClass: e.currentTarget.value })} /></label>
        <PackageList spec={props.spec} onAdd={props.addPackage} onDelete={props.deletePackage} />
      </div>
      {/* problems() split by kind. Structural ones need fixing. Completeness ones list what this
          draft still lacks before it can join a corpus, so they render as a checklist rather than
          as errors. Neither blocks anything. */}
      <Show when={props.problems().some((p) => p.kind === ValidationProblem_Kind.STRUCTURAL)}>
        <ul class="tx-problems">
          <For each={props.problems().filter((p) => p.kind === ValidationProblem_Kind.STRUCTURAL)}>
            {(p) => <li>{p.message}</li>}
          </For>
        </ul>
      </Show>
      <Show when={props.problems().some((p) => p.kind === ValidationProblem_Kind.COMPLETENESS)}>
        <details class="tx-todo">
          <summary>
            {props.problems().filter((p) => p.kind === ValidationProblem_Kind.COMPLETENESS).length} to fix before this can be seeded
          </summary>
          <ul>
            <For each={props.problems().filter((p) => p.kind === ValidationProblem_Kind.COMPLETENESS)}>
              {(p) => <li>{p.message}</li>}
            </For>
          </ul>
        </details>
      </Show>
      <Show when={props.region()} fallback={<div class="tx-hint">Select a region, or drag on the page to draw one, to transcribe it.</div>}>
        {(r) => (
          <div class="tx-region">
            <h3 class="tx-region-head">
              Region {r().id}
              <Show when={props.deletableRegion()}>
                <button class="tx-del-region" title="delete this region" onClick={props.onDeleteRegion}>Delete region</button>
              </Show>
            </h3>
            <label class="tx-field">Type
              <select value={props.regionType()} onChange={(e) => props.setType(e.currentTarget.value as RegionType)}>
                <For each={REGION_TYPES}>{(t) => <option value={t}>{t}</option>}</For>
              </select>
            </label>
            <Show
              when={props.regionType() === "table" || props.regionType() === "pinout"}
              fallback={<div class="tx-hint">Transcription for “{props.regionType()}” lands with its backend (schematic → WS13-002, chart → WS13-003). Tagged here so coverage tracks it.</div>}
            >
              {/* A pin function table IS a table, so a table region offers both; a pinout drawing
                  yields pins only. */}
              <Show when={props.regionType() === "table"}>
                <ParamEditor onAdd={props.addParam} />
                <ul class="tx-params">
                  <For each={paramsForRegion(props.spec(), r().id)}>
                    {(p) => (
                      <li class="tx-row">
                        <span class="tx-p-name">{p.name || p.symbol}</span>
                        <span class="tx-p-val">{fmtRange(p)} {p.unit}</span>
                        <Show when={props.spec().pins.length}>
                          <span class="tx-binds">
                            <For each={props.spec().pins}>
                              {(pin) => {
                                // Reads through props.spec() rather than the captured p, so the
                                // chip TRACKS. A plain p.pinRefs read is not a signal, so Solid
                                // would wrap this in an effect with no dependencies, and the
                                // binding would change in the data and never on screen.
                                const bound = (): boolean =>
                                  props.spec().parameters.some((x) => x === p && x.pinRefs.includes(pin.id));
                                return (
                                  <button
                                    class={`tx-bind ${bound() ? "on" : ""}`}
                                    title={bound() ? `unbind ${pin.name}` : `bind to ${pin.name}`}
                                    onClick={() => props.toggleBinding(p, pin.id)}
                                  >
                                    {pin.name}
                                  </button>
                                );
                              }}
                            </For>
                          </span>
                        </Show>
                        <button class="tx-del" title="delete" onClick={() => props.deleteParam(p)}>×</button>
                      </li>
                    )}
                  </For>
                </ul>
              </Show>
              <h4 class="tx-pins-head">Pins</h4>
              <PinEditor onAdd={props.addPin} taken={() => props.spec().pins.map((x) => x.id)} />
              <ul class="tx-pins">
                <For each={pinsForRegion(props.spec(), r().id)}>
                  {(pin) => (
                    <li class="tx-row">
                      <span class="tx-p-name">{pin.name}</span>
                      <span class="tx-pin-id">{pin.id}</span>
                      <span class="tx-nums">
                        <For each={props.spec().packages}>
                          {(pkg) => (
                            <label class="tx-num" title={`${pin.name} designator in ${pkg.name || pkg.id}`}>
                              {pkg.id}
                              <input
                                value={
                                  props.spec().pins.find((x) => x.id === pin.id)?.numbers
                                    .find((n) => n.packageRef === pkg.id)?.number ?? ""
                                }
                                onChange={(e) => props.setPinNumber(pin, pkg.id, e.currentTarget.value)}
                              />
                            </label>
                          )}
                        </For>
                      </span>
                      <button class="tx-del" title="delete pin" onClick={() => props.deletePin(pin)}>×</button>
                    </li>
                  )}
                </For>
              </ul>
              {/* Relating pins needs at least two, so show a hint rather than an editor whose
                  selects are empty. */}
              <h4 class="tx-rel-head">Pin relations</h4>
              <Show
                when={props.spec().pins.length >= 2}
                fallback={<div class="tx-hint">Declare at least two pins to relate one to another.</div>}
              >
                <RelationEditor pins={() => props.spec().pins} onAdd={props.addRelation} />
                <ul class="tx-relations">
                  <For each={relationsForRegion(props.spec(), r().id)}>
                    {(rel) => {
                      // Resolved through props.spec() on every read, so renaming a pin updates the
                      // sentence. Capturing the names once would freeze them, the same trap as
                      // the binding chips above.
                      const nameOf = (id: string): string =>
                        props.spec().pins.find((p) => p.id === id)?.name || id;
                      return (
                        <li class="tx-row">
                          <span class="tx-rel-text">{fmtRelation(rel, nameOf)}</span>
                          <span class="tx-rel-mode">
                            {rel.modality === Modality.RECOMMENDED ? "should" : "must"}
                          </span>
                          <button class="tx-del" title="delete relation" onClick={() => props.deleteRelation(rel)}>×</button>
                        </li>
                      );
                    }}
                  </For>
                </ul>
              </Show>
            </Show>
          </div>
        )}
      </Show>
    </div>
  );
}
