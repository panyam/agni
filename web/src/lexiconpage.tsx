// A lexicon's page (agni issue 2677). A team keeps a lexicon on the server, lexicons/{id}, and edits
// it here. Every edit goes into one draft of it: the bar under the section menu says what the draft
// holds, tries it on every design that reads under the lexicon, and commits it as its next version.
// Each section is a read-only table, and New and Edit open a modal that saves into the draft. The
// sections came from a library's page, which held a lexicon until agni issue 2677.

import { createResource, createSignal, For, Show, type JSX } from "solid-js";
import { create, type MessageInitShape } from "@bufbuild/protobuf";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import type { Assignment, AssignmentSchema, KeySpec, KeySpecSchema } from "@panyam/agni-client/gen/agni/v1/config/naming_pb";
import type { Lexicon } from "@panyam/agni-client/gen/agni/v1/webapi/lexicon_pb";
import { LibraryConfigSchema } from "@panyam/agni-client/gen/agni/v1/webapi/libraries_pb";
import { lexiconClient, libraryClient } from "./api.js";
import { ConfirmRemove, EntityModal } from "./entity.jsx";
import { changesBySection, commaList, keySummary, lines, marked, opRow, parseSets, parseTolerance, setBy, setsText } from "./libraryedit.js";
import { summaryOf } from "./pack.js";
import { DraftSection, Mark, PackFrame, packPage, PackSource, SectionHead, type PackPage } from "./packpage.jsx";
import { LEXICONS } from "./keptkinds.js";
import { lastSegment } from "./storepages.js";

type Page = PackPage<Lexicon>;

const SECTIONS = [
  { id: "overview", label: "Overview" },
  { id: "assignments", label: "Assignments" },
  { id: "keys", label: "Keys" },
  { id: "draft", label: "Draft" },
];

function sectionOf(rest: string): string {
  return SECTIONS.find((s) => s.id === rest)?.id ?? "overview";
}

function LexiconPage(props: { id: string; section: string }) {
  const page = packPage(LEXICONS, props.id, (name) => lexiconClient().getLexicon({ name }));
  return (
    <PackFrame
      page={page}
      sections={SECTIONS}
      changes={changesBySection}
      current={props.section}
      render={() => libraryClient().renderLibrary({ config: { lexicon: page.pack()?.lexicon }, title: page.pack()?.title || page.id })}
    >
      {sectionView(props.section, page)}
    </PackFrame>
  );
}

function sectionView(s: string, page: Page): JSX.Element {
  switch (s) {
    case "assignments":
      return <AssignmentsSection page={page} />;
    case "keys":
      return <KeysSection page={page} />;
    case "draft":
      return <LexiconDraft page={page} />;
    default:
      return <Overview page={page} />;
  }
}

// Overview counts what the lexicon holds, and shows where it is kept.
function Overview(props: { page: Page }) {
  const p = props.page;
  const l = () => p.pack()?.lexicon;
  return (
    <>
      <p class="lb-note">A project or a design names this lexicon in its read config, agni projects config --lexicon {p.id}, and reads its names under it.</p>
      <table class="lb-artifacts" data-testid="lexicon-overview">
        <tbody>
          <tr>
            <td>
              <a href={p.url("assignments")}>Assignments</a>
            </td>
            <td>{l()?.assign.length ?? 0}</td>
          </tr>
          <tr>
            <td>
              <a href={p.url("keys")}>Keys</a>
            </td>
            <td>{Object.keys(l()?.keys ?? {}).length}</td>
          </tr>
        </tbody>
      </table>
      <PackSource page={p} deleteNote="A design whose read config names it then fails to read, naming the lexicon." />
    </>
  );
}

// AssignmentsSection lists the draft's assignments in the lexicon's order, marking what the draft
// adds, changes and removes.
function AssignmentsSection(props: { page: Page }) {
  const p = props.page;
  const [editing, setEditing] = createSignal<Assignment | "new" | null>(null);
  const [removing, setRemoving] = createSignal("");
  const [rows] = createResource(
    () => [p.draft()?.name ?? "", p.draft()?.operations.length ?? 0, p.pack()?.hash ?? ""] as const,
    async ([draft]) => {
      const r = await lexiconClient().listLexiconAssignments({ parent: p.name, draft, pageSize: 1000 });
      const base = new Map((p.pack()?.lexicon?.assign ?? []).map((a) => [a.name, a]));
      const sameA = (a: Assignment, b: Assignment) => JSON.stringify(a) === JSON.stringify(b);
      return marked(base, r.assignments.filter((x) => x.assignment).map((x) => ({ name: x.assignment!.name, value: x.assignment! })), sameA);
    },
  );
  return (
    <>
      <SectionHead
        title="Assignments"
        about="An assignment stamps properties on the nets or pins whose names it matches, such as role=rail and a voltage read from the name."
        action="New assignment"
        testid="new-assignment"
        off={p.readOnly()}
        onAction={() => setEditing("new")}
      />
      <table class="lb-artifacts" data-testid="assignments-table">
        <thead>
          <tr>
            <th>Name</th>
            <th>Applies to</th>
            <th>Selects and sets</th>
            <th>Overrides</th>
            <th />
          </tr>
        </thead>
        <tbody>
          <For each={rows()} fallback={<tr><td colspan="5" class="lb-meta">No assignments yet.</td></tr>}>
            {(r) => (
              <tr data-name={r.name} classList={{ "lb-removed": r.mark === "removed in draft" }}>
                <td>
                  {r.name} <Mark mark={r.mark} />
                </td>
                <td>{r.value.appliesTo || "net"}</td>
                <td class="lb-subject">{summaryOf(r.value)}</td>
                <td>{r.value.overrides.join(", ")}</td>
                <td class="lb-row-actions">
                  <Show when={r.mark !== "removed in draft"}>
                    <button type="button" class="lb-btn" data-action="edit" disabled={!!p.readOnly()} title={p.readOnly()} onClick={() => setEditing(r.value)}>
                      Edit
                    </button>{" "}
                    <button type="button" class="lb-btn" data-action="remove" disabled={!!p.readOnly()} title={p.readOnly()} onClick={() => setRemoving(r.name)}>
                      Remove
                    </button>
                  </Show>
                </td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <Show when={editing()}>
        {(e) => (
          <AssignmentModal
            assignment={e() === "new" ? undefined : (e() as Assignment)}
            onClose={() => setEditing(null)}
            onSave={async (a, mask) => {
              const c = lexiconClient();
              if (e() === "new") {
                await c.createLexiconAssignment({ parent: p.name, assignmentId: a.name ?? "", assignment: { assignment: a }, draft: p.draftName() });
              } else {
                await c.updateLexiconAssignment({ assignment: { name: `${p.name}/assignments/${a.name}`, assignment: a }, updateMask: { paths: mask }, draft: p.draftName() });
              }
              await p.reload();
            }}
          />
        )}
      </Show>
      <Show when={removing()}>
        <ConfirmRemove
          what={`assignment ${removing()}`}
          note="The removal goes into the draft. The lexicon keeps it until the draft commits."
          onClose={() => setRemoving("")}
          onRemove={async () => {
            await lexiconClient().deleteLexiconAssignment({ name: `${p.name}/assignments/${removing()}`, draft: p.draftName() });
            await p.reload();
          }}
        />
      </Show>
    </>
  );
}

// ASSIGNMENT_MASK names the fields the assignment form edits. An Edit writes only these, so a field
// the form does not show, such as name_is or a pin selector, keeps its value.
const ASSIGNMENT_MASK = ["assignment.applies_to", "assignment.match", "assignment.exclude", "assignment.sets", "assignment.overrides", "assignment.tokens"];

function AssignmentModal(props: { assignment?: Assignment; onClose: () => void; onSave: (a: MessageInitShape<typeof AssignmentSchema>, mask: string[]) => Promise<void> }) {
  const a = props.assignment;
  const [name, setName] = createSignal(a?.name ?? "");
  const [appliesTo, setAppliesTo] = createSignal(a?.appliesTo || "net");
  const [match, setMatch] = createSignal(a?.match.join("\n") ?? "");
  const [exclude, setExclude] = createSignal(a?.exclude.join("\n") ?? "");
  const [sets, setSets] = createSignal(setsText(a?.sets ?? {}));
  const [overrides, setOverrides] = createSignal(a?.overrides.join(", ") ?? "");
  const [tokens, setTokens] = createSignal(a?.tokens ?? false);
  return (
    <EntityModal
      title={a ? `Edit assignment ${a.name}` : "New assignment"}
      testid="assignment-modal"
      saveOff={name().trim() ? undefined : "An assignment needs a name."}
      onClose={props.onClose}
      onSave={async () => {
        const s = parseSets(sets());
        if (s.error) return s.error;
        await props.onSave(
          { name: name().trim(), appliesTo: appliesTo() === "net" ? "" : appliesTo(), match: lines(match()), exclude: lines(exclude()), sets: s.sets, overrides: commaList(overrides()), tokens: tokens() },
          ASSIGNMENT_MASK,
        );
        return undefined;
      }}
    >
      <div class="lb-new">
        <label>
          Name <input name="name" value={name()} disabled={!!a} onInput={(e) => setName(e.currentTarget.value)} />
        </label>
        <label>
          Applies to{" "}
          <select name="appliesTo" value={appliesTo()} onChange={(e) => setAppliesTo(e.currentTarget.value)}>
            <option value="net">net</option>
            <option value="pin">pin</option>
          </select>
        </label>
        <label>
          Match <textarea name="match" rows="2" placeholder="one pattern per line, such as ^\+?([0-9]+)V$" value={match()} onInput={(e) => setMatch(e.currentTarget.value)} />
        </label>
        <label>
          Exclude <textarea name="exclude" rows="1" placeholder="one pattern per line" value={exclude()} onInput={(e) => setExclude(e.currentTarget.value)} />
        </label>
        <label>
          Sets <textarea name="sets" rows="2" placeholder="one key=value per line, such as role=rail" value={sets()} onInput={(e) => setSets(e.currentTarget.value)} />
        </label>
        <label>
          Overrides <input name="overrides" placeholder="assignments this one beats, comma separated" value={overrides()} onInput={(e) => setOverrides(e.currentTarget.value)} />
        </label>
        <label>
          <input type="checkbox" name="tokens" checked={tokens()} onChange={(e) => setTokens(e.currentTarget.checked)} /> Match each token of a name, not the whole leaf
        </label>
        <Show when={a?.nameIs || a?.pin}>
          <p class="lb-note">This assignment also selects by {a?.nameIs ? `name ${a.nameIs}` : "pin"}, which this form keeps as it is.</p>
        </Show>
      </div>
    </EntityModal>
  );
}

// KeysSection lists the keys the draft's lexicon declares, with the assignments that set each.
function KeysSection(props: { page: Page }) {
  const p = props.page;
  const [editing, setEditing] = createSignal<{ name: string; spec?: KeySpec } | "new" | null>(null);
  const [removing, setRemoving] = createSignal("");
  const [data] = createResource(
    () => [p.draft()?.name ?? "", p.draft()?.operations.length ?? 0, p.pack()?.hash ?? ""] as const,
    async ([draft]) => {
      const [ks, as] = await Promise.all([
        lexiconClient().listLexiconKeys({ parent: p.name, draft, pageSize: 1000 }),
        lexiconClient().listLexiconAssignments({ parent: p.name, draft, pageSize: 1000 }),
      ]);
      const base = new Map(Object.entries(p.pack()?.lexicon?.keys ?? {}));
      const sameK = (a: KeySpec, b: KeySpec) => JSON.stringify(a) === JSON.stringify(b);
      const rows = marked(
        base,
        ks.keys.filter((k) => k.spec).map((k) => ({ name: lastSegment(k.name), value: k.spec! })),
        sameK,
      );
      return { rows, assignments: as.assignments.flatMap((x) => (x.assignment ? [x.assignment] : [])) };
    },
  );
  return (
    <>
      <SectionHead
        title="Keys"
        about="A key declares a property that assignments set, and how its value reads: an enum's values, or a voltage or current read from a name with a tolerance."
        action="New key"
        testid="new-key"
        off={p.readOnly()}
        onAction={() => setEditing("new")}
      />
      <table class="lb-artifacts" data-testid="keys-table">
        <thead>
          <tr>
            <th>Key</th>
            <th>Type</th>
            <th>Set by</th>
            <th />
          </tr>
        </thead>
        <tbody>
          <For each={data()?.rows} fallback={<tr><td colspan="4" class="lb-meta">No keys yet. The engine's own keys, such as role and volts, need no declaring.</td></tr>}>
            {(r) => (
              <tr data-name={r.name} classList={{ "lb-removed": r.mark === "removed in draft" }}>
                <td>
                  {r.name} <Mark mark={r.mark} />
                </td>
                <td>{keySummary(r.value)}</td>
                <td>{setBy(r.name, data()?.assignments ?? []).join(", ") || <span class="lb-meta">none</span>}</td>
                <td class="lb-row-actions">
                  <Show when={r.mark !== "removed in draft"}>
                    <button type="button" class="lb-btn" data-action="edit" disabled={!!p.readOnly()} title={p.readOnly()} onClick={() => setEditing({ name: r.name, spec: r.value })}>
                      Edit
                    </button>{" "}
                    <button type="button" class="lb-btn" data-action="remove" disabled={!!p.readOnly()} title={p.readOnly()} onClick={() => setRemoving(r.name)}>
                      Remove
                    </button>
                  </Show>
                </td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <Show when={editing()}>
        {(e) => (
          <KeyModal
            current={e() === "new" ? undefined : (e() as { name: string; spec?: KeySpec })}
            onClose={() => setEditing(null)}
            onSave={async (id, spec) => {
              const c = lexiconClient();
              if (e() === "new") await c.createLexiconKey({ parent: p.name, keyId: id, key: { spec }, draft: p.draftName() });
              else await c.updateLexiconKey({ key: { name: `${p.name}/keys/${id}`, spec }, draft: p.draftName() });
              await p.reload();
            }}
          />
        )}
      </Show>
      <Show when={removing()}>
        <ConfirmRemove
          what={`key ${removing()}`}
          note={(() => {
            const users = setBy(removing(), data()?.assignments ?? []);
            return users.length ? `${users.join(", ")} still set it. The draft refuses the removal unless the engine declares the key too, as it does role, volts and bus.` : "The removal goes into the draft.";
          })()}
          onClose={() => setRemoving("")}
          onRemove={async () => {
            await lexiconClient().deleteLexiconKey({ name: `${p.name}/keys/${removing()}`, draft: p.draftName() });
            await p.reload();
          }}
        />
      </Show>
    </>
  );
}

function KeyModal(props: { current?: { name: string; spec?: KeySpec }; onClose: () => void; onSave: (id: string, spec: MessageInitShape<typeof KeySpecSchema>) => Promise<void> }) {
  const c = props.current;
  const [name, setName] = createSignal(c?.name ?? "");
  const [type, setType] = createSignal(c?.spec?.type || "string");
  const [values, setValues] = createSignal(c?.spec?.values.join(", ") ?? "");
  const [tolerance, setTolerance] = createSignal(c?.spec?.tolerance === undefined ? "" : String(c.spec.tolerance));
  return (
    <EntityModal
      title={c ? `Edit key ${c.name}` : "New key"}
      testid="key-modal"
      saveOff={name().trim() ? undefined : "A key needs a name."}
      onClose={props.onClose}
      onSave={async () => {
        const t = parseTolerance(tolerance());
        if (t.error) return t.error;
        const enumValues = type() === "enum" ? commaList(values()) : [];
        if (type() === "enum" && !enumValues.length) return "An enum needs at least one value.";
        const measured = type() === "voltage" || type() === "current";
        await props.onSave(name().trim(), { type: type(), values: enumValues, tolerance: measured ? t.tolerance : undefined });
        return undefined;
      }}
    >
      <div class="lb-new">
        <label>
          Name <input name="name" value={name()} disabled={!!c} onInput={(e) => setName(e.currentTarget.value)} />
        </label>
        <label>
          Type{" "}
          <select name="type" value={type()} onChange={(e) => setType(e.currentTarget.value)}>
            <For each={["string", "enum", "voltage", "current"]}>{(t) => <option value={t}>{t}</option>}</For>
          </select>
        </label>
        <Show when={type() === "enum"}>
          <label>
            Values <input name="values" placeholder="rail, ground, signal" value={values()} onInput={(e) => setValues(e.currentTarget.value)} />
          </label>
        </Show>
        <Show when={type() === "voltage" || type() === "current"}>
          <label>
            Tolerance <input name="tolerance" placeholder="the engine's default" value={tolerance()} onInput={(e) => setTolerance(e.currentTarget.value)} />
          </label>
          <p class="lb-note">A fraction of the value, at least 0 and below 1. 0.05 reads 3V3 as 3.135 to 3.465 V.</p>
        </Show>
      </div>
    </EntityModal>
  );
}

// LexiconDraft lists the draft's operations and what the last Try found.
function LexiconDraft(props: { page: Page }) {
  return (
    <DraftSection
      page={props.page}
      rowOf={(op) => opRow(op, create(LibraryConfigSchema, { lexicon: props.page.pack()?.lexicon }))}
      labelOf={(id) => SECTIONS.find((s) => s.id === id)?.label ?? id}
      tryNote="It compares what the lexicon stamps on each design's nets."
    />
  );
}

// lexiconPageIsland mounts a lexicon's page at one of its sections.
export function lexiconPageIsland(el: HTMLElement, eventBus: EventBus | null, id: string, section: string): SolidIsland {
  return new SolidIsland("lexicon", el, () => <LexiconPage id={id} section={sectionOf(section)} />, eventBus);
}
