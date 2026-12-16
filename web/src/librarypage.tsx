// A library's page (agni issues 2638, 2646, the views #2651 approved). A team keeps a library on the
// server and edits it here. The library is one versioned unit, so every section's edit goes into one
// draft of it: the bar under the section menu says what the draft holds, tries it on every design
// that reads under the library, and commits it as the library's next version. Each section is a
// read-only table, and New and Edit open a modal that saves into the draft. A linked library's
// sections are read-only, since a sync would overwrite an edit made here.

import { createResource, createSignal, For, Show, type JSX } from "solid-js";
import type { MessageInitShape } from "@bufbuild/protobuf";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import type { Assignment, AssignmentSchema, KeySpec, KeySpecSchema } from "@panyam/agni-client/gen/agni/v1/config/naming_pb";
import type { BomMapping, BomMappingSchema } from "@panyam/agni-client/gen/agni/v1/config/bom_pb";
import type { ApprovedPart, ApprovedPartSchema } from "@panyam/agni-client/gen/agni/v1/ir/ir_pb";
import type { Library } from "@panyam/agni-client/gen/agni/v1/webapi/libraries_pb";
import type { Project } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { approvedPartClient, bomMappingClient, libraryAssignmentClient, libraryClient, libraryKeyClient } from "./api.js";
import { ConfirmRemove, EntityModal } from "./entity.jsx";
import { listProjects } from "./librarypanels.jsx";
import {
  BOM_FIELDS,
  bomSummary,
  changesBySection,
  commaList,
  keySummary,
  lines,
  marked,
  opRow,
  overviewRows,
  parseSets,
  parseTolerance,
  partOfID,
  sectionOf,
  SECTIONS,
  setBy,
  setsText,
  sourcesSummary,
  type Section,
} from "./libraryedit.js";
import { summaryOf } from "./pack.js";
import { DraftSection, Mark, PackFrame, packPage, PackSource, SectionHead, type PackPage } from "./packpage.jsx";
import { LIBRARIES } from "./keptkinds.js";
import { lastSegment, librarySectionUrl, projectUrl } from "./storepages.js";

// Page is what every library section reads.
type Page = PackPage<Library>;

function LibraryPage(props: { id: string; section: Section }) {
  const page = packPage(LIBRARIES, props.id, (name) => libraryClient().getLibrary({ name }));
  return (
    <PackFrame page={page} sections={SECTIONS} changes={changesBySection} current={props.section} render={() => libraryClient().renderLibrary({ name: page.name })}>
      {sectionView(props.section, page)}
    </PackFrame>
  );
}

function sectionView(s: Section, page: Page): JSX.Element {
  switch (s) {
    case "bom-mapping":
      return <BomSection page={page} />;
    case "assignments":
      return <AssignmentsSection page={page} />;
    case "keys":
      return <KeysSection page={page} />;
    case "approved-parts":
      return <ApprovedPartsSection page={page} />;
    case "draft":
      return <LibraryDraft page={page} />;
    default:
      return <Overview page={page} />;
  }
}

// Overview lists each section with what it holds and what the draft changes, the projects that read
// under the library, and the library's source and files.
function Overview(props: { page: Page }) {
  const p = props.page;
  const [projects] = createResource(async () => (await listProjects()).filter((pr: Project) => pr.defaultLibraries.some((l) => l === p.name || l.startsWith(`${p.name}@`))));
  const lib = () => p.pack()!;
  return (
    <>
      <p class="lb-note">The library is one versioned unit. Every section's edits go into one draft, Try shows what it changes, and Commit makes it the library's next version.</p>
      <table class="lb-artifacts" data-testid="library-overview">
        <thead>
          <tr>
            <th>Section</th>
            <th>Holds</th>
            <th>Draft</th>
          </tr>
        </thead>
        <tbody>
          <For each={overviewRows(lib().config, p.draft()?.operations ?? [])}>
            {(r) => (
              <tr data-row={r.section}>
                <td>
                  <Show when={r.page} fallback={r.section}>
                    {(s) => <a href={librarySectionUrl(p.id, s())}>{r.section}</a>}
                  </Show>
                </td>
                <td>{r.holds}</td>
                <td>{r.changes ? <span class="lb-mark">{r.changes === 1 ? "1 change" : `${r.changes} changes`}</span> : ""}</td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <h2>Used by</h2>
      <p class="lb-meta" data-testid="library-used-by">
        <Show when={!projects.loading} fallback="…">
          <Show when={projects()?.length} fallback="No project names it among its default libraries. A design may still name it itself.">
            Projects:{" "}
            <For each={projects()}>
              {(pr, i) => (
                <>
                  {i() ? ", " : ""}
                  <a href={projectUrl(lastSegment(pr.name))}>{pr.title || lastSegment(pr.name)}</a>
                </>
              )}
            </For>
          </Show>
        </Show>
      </p>
      <PackSource page={p} deleteNote="A design that names it then fails to read, naming the library." />
    </>
  );
}

function sameBom(a: BomMapping | undefined, b: BomMapping | undefined): boolean {
  return JSON.stringify(a ?? {}) === JSON.stringify(b ?? {});
}

// BomSection shows the BOM mapping as a table, and Edit mapping opens the form.
function BomSection(props: { page: Page }) {
  const p = props.page;
  const [editing, setEditing] = createSignal(false);
  const [m, { refetch }] = createResource(
    () => [p.draft()?.name ?? "", p.pack()?.hash ?? ""] as const,
    async ([draft]) => (await bomMappingClient().getBomMapping({ name: `${p.name}/bomMapping`, draft })).mapping,
  );
  const base = () => p.pack()?.config?.bom;
  const changed = (f: (typeof BOM_FIELDS)[number]["field"]) => (base()?.[f] ?? "") !== (m()?.[f] ?? "");
  return (
    <>
      <SectionHead
        title="BOM mapping"
        about="How a BOM file's columns read for every design under this library. Edit mapping saves the whole form into the draft as one change."
        action="Edit mapping"
        testid="edit-bom"
        off={p.readOnly()}
        onAction={() => setEditing(true)}
      />
      <Show when={m()}>
        {(mm) => (
          <table class="lb-artifacts" data-testid="bom-table">
            <thead>
              <tr>
                <th>Reads</th>
                <th>From the column</th>
              </tr>
            </thead>
            <tbody>
              <For each={BOM_FIELDS}>
                {(f) => (
                  <tr data-field={f.field}>
                    <td>{f.reads}</td>
                    <td>
                      {mm()[f.field] || <span class="lb-meta">not read</span>} <Mark mark={changed(f.field) ? "changed in draft" : ""} />
                    </td>
                  </tr>
                )}
              </For>
              <tr>
                <td>Separators</td>
                <td>{mm().refDesSeparators || <span class="lb-meta">, ; | and whitespace</span>}</td>
              </tr>
              <tr>
                <td>Ranges</td>
                <td>{mm().expandRanges ? "R1-R4 reads as R1, R2, R3, R4" : "not expanded"}</td>
              </tr>
            </tbody>
          </table>
        )}
      </Show>
      <Show when={!sameBom(base(), m()) && m()}>
        <p class="lb-note" data-testid="bom-draft-note">
          The library reads {base() ? bomSummary(base()!) || "no column" : "no BOM"} until the draft commits.
        </p>
      </Show>
      <Show when={editing()}>
        <BomModal
          mapping={m()}
          onClose={() => setEditing(false)}
          onSave={async (next) => {
            await bomMappingClient().updateBomMapping({ bomMapping: { name: `${p.name}/bomMapping`, mapping: next }, draft: p.draftName() });
            await p.reload();
            void refetch();
          }}
        />
      </Show>
    </>
  );
}

function BomModal(props: { mapping?: BomMapping; onClose: () => void; onSave: (m: MessageInitShape<typeof BomMappingSchema>) => Promise<void> }) {
  const init = props.mapping;
  const [cols, setCols] = createSignal<Record<string, string>>(Object.fromEntries(BOM_FIELDS.map((f) => [f.field, init?.[f.field] ?? ""])));
  const [seps, setSeps] = createSignal(init?.refDesSeparators ?? "");
  const [ranges, setRanges] = createSignal(init?.expandRanges ?? false);
  return (
    <EntityModal
      title="Edit BOM mapping"
      testid="bom-modal"
      saveOff={cols().refDesColumn.trim() || !Object.values(cols()).some((v) => v.trim()) ? undefined : "A BOM mapping reads a designator column."}
      onClose={props.onClose}
      onSave={() => props.onSave({ ...Object.fromEntries(Object.entries(cols()).map(([k, v]) => [k, v.trim()])), refDesSeparators: seps(), expandRanges: ranges() })}
    >
      <div class="lb-new">
        <For each={BOM_FIELDS}>
          {(f) => (
            <label>
              {f.reads} column <input name={f.field} value={cols()[f.field]} onInput={(e) => setCols({ ...cols(), [f.field]: e.currentTarget.value })} />
            </label>
          )}
        </For>
        <label>
          Designator separators <input name="refDesSeparators" placeholder=",;|" value={seps()} onInput={(e) => setSeps(e.currentTarget.value)} />
        </label>
        <label>
          <input type="checkbox" name="expandRanges" checked={ranges()} onChange={(e) => setRanges(e.currentTarget.checked)} /> Read R1-R4 as R1, R2, R3, R4
        </label>
        <p class="lb-note">Leave every column empty to map no BOM.</p>
      </div>
    </EntityModal>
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
      const r = await libraryAssignmentClient().listLibraryAssignments({ parent: p.name, draft, pageSize: 1000 });
      const base = new Map((p.pack()?.config?.lexicon?.assign ?? []).map((a) => [a.name, a]));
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
              const c = libraryAssignmentClient();
              if (e() === "new") {
                await c.createLibraryAssignment({ parent: p.name, assignmentId: a.name ?? "", assignment: { assignment: a }, draft: p.draftName() });
              } else {
                await c.updateLibraryAssignment({ assignment: { name: `${p.name}/assignments/${a.name}`, assignment: a }, updateMask: { paths: mask }, draft: p.draftName() });
              }
              await p.reload();
            }}
          />
        )}
      </Show>
      <Show when={removing()}>
        <ConfirmRemove
          what={`assignment ${removing()}`}
          note="The removal goes into the draft. The library keeps it until the draft commits."
          onClose={() => setRemoving("")}
          onRemove={async () => {
            await libraryAssignmentClient().deleteLibraryAssignment({ name: `${p.name}/assignments/${removing()}`, draft: p.draftName() });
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
        libraryKeyClient().listLibraryKeys({ parent: p.name, draft, pageSize: 1000 }),
        libraryAssignmentClient().listLibraryAssignments({ parent: p.name, draft, pageSize: 1000 }),
      ]);
      const base = new Map(Object.entries(p.pack()?.config?.lexicon?.keys ?? {}));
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
              const c = libraryKeyClient();
              if (e() === "new") await c.createLibraryKey({ parent: p.name, keyId: id, key: { spec }, draft: p.draftName() });
              else await c.updateLibraryKey({ key: { name: `${p.name}/keys/${id}`, spec }, draft: p.draftName() });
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
            await libraryKeyClient().deleteLibraryKey({ name: `${p.name}/keys/${removing()}`, draft: p.draftName() });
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

// ApprovedPartsSection lists the parts the library approves, each with the maker parts it may be built
// with, marking what the draft adds, changes and removes (agni issue 2665). A row is keyed by the
// part's id as the server names it, so a renumbered part reads as changed rather than replaced.
function ApprovedPartsSection(props: { page: Page }) {
  const p = props.page;
  const [editing, setEditing] = createSignal<{ id: string; part: ApprovedPart } | "new" | null>(null);
  const [removing, setRemoving] = createSignal("");
  const [rows] = createResource(
    () => [p.draft()?.name ?? "", p.draft()?.operations.length ?? 0, p.pack()?.hash ?? ""] as const,
    async ([draft]) => {
      const c = approvedPartClient();
      const [now, next] = await Promise.all([
        c.listApprovedParts({ parent: p.name, pageSize: 1000 }),
        draft ? c.listApprovedParts({ parent: p.name, draft, pageSize: 1000 }) : undefined,
      ]);
      const byID = (list: { name: string; part?: ApprovedPart }[]) => list.filter((x) => x.part).map((x) => ({ name: lastSegment(x.name), value: x.part! }));
      const base = new Map(byID(now.approvedParts).map((r) => [r.name, r.value]));
      const same = (a: ApprovedPart, b: ApprovedPart) => JSON.stringify({ ...a, id: "" }) === JSON.stringify({ ...b, id: "" });
      return marked(base, byID((next ?? now).approvedParts), same);
    },
  );
  return (
    <>
      <SectionHead
        title="Approved parts"
        about="An approved part is a team part number with every maker part it may be built with. A check judges each placement against every source, and passes it only when all of them pass."
        action="New approved part"
        testid="new-approved-part"
        off={p.readOnly()}
        onAction={() => setEditing("new")}
      />
      <table class="lb-artifacts" data-testid="approved-parts-table">
        <thead>
          <tr>
            <th>Part number</th>
            <th>Sources</th>
            <th />
          </tr>
        </thead>
        <tbody>
          <For each={rows()} fallback={<tr><td colspan="3" class="lb-meta">No approved parts yet. A placement is judged against its own part number alone.</td></tr>}>
            {(r) => (
              <tr data-name={r.name} classList={{ "lb-removed": r.mark === "removed in draft" }}>
                <td>
                  {r.value.partNumber} <Mark mark={r.mark} />
                </td>
                <td class="lb-subject">{sourcesSummary(r.value)}</td>
                <td class="lb-row-actions">
                  <Show when={r.mark !== "removed in draft"}>
                    <button type="button" class="lb-btn" data-action="edit" disabled={!!p.readOnly()} title={p.readOnly()} onClick={() => setEditing({ id: r.name, part: r.value })}>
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
          <ApprovedPartModal
            current={e() === "new" ? undefined : (e() as { id: string; part: ApprovedPart })}
            onClose={() => setEditing(null)}
            onSave={async (id, part) => {
              const c = approvedPartClient();
              if (e() === "new") await c.createApprovedPart({ parent: p.name, approvedPartId: id, approvedPart: { part }, draft: p.draftName() });
              else await c.updateApprovedPart({ approvedPart: { name: `${p.name}/approvedParts/${id}`, part }, draft: p.draftName() });
              await p.reload();
            }}
          />
        )}
      </Show>
      <Show when={removing()}>
        <ConfirmRemove
          what={`approved part ${partOfID(removing())}`}
          note="The removal goes into the draft. Once it commits, each placement is judged against its own part number alone."
          onClose={() => setRemoving("")}
          onRemove={async () => {
            await approvedPartClient().deleteApprovedPart({ name: `${p.name}/approvedParts/${removing()}`, draft: p.draftName() });
            await p.reload();
          }}
        />
      </Show>
    </>
  );
}

// ApprovedPartModal makes or edits one approved part: its part number and a row per source. The id
// sits under More. A new part's id defaults to its part number, and an existing part keeps its own.
function ApprovedPartModal(props: { current?: { id: string; part: ApprovedPart }; onClose: () => void; onSave: (id: string, part: MessageInitShape<typeof ApprovedPartSchema>) => Promise<void> }) {
  const c = props.current;
  const [number, setNumber] = createSignal(c?.part.partNumber ?? "");
  const [sources, setSources] = createSignal(c?.part.sources.map((s) => ({ mpn: s.mpn, manufacturer: s.manufacturer })) ?? [{ mpn: "", manufacturer: "" }]);
  const [id, setID] = createSignal(c?.id ?? "");
  const setSource = (i: number, field: "mpn" | "manufacturer", v: string) => setSources(sources().map((s, j) => (j === i ? { ...s, [field]: v } : s)));
  return (
    <EntityModal
      title={c ? `Edit approved part ${c.part.partNumber}` : "New approved part"}
      testid="approved-part-modal"
      saveOff={!number().trim() ? "An approved part needs its part number." : sources().some((s) => s.mpn.trim()) ? undefined : "An approved part needs at least one source."}
      onClose={props.onClose}
      onSave={async () => {
        if (id().includes("/")) return "An id has no /. Leave it empty to use the part number.";
        const kept = sources()
          .map((s) => ({ mpn: s.mpn.trim(), manufacturer: s.manufacturer.trim() }))
          .filter((s) => s.mpn);
        await props.onSave(id().trim(), { partNumber: number().trim(), sources: kept });
        return undefined;
      }}
    >
      <div class="lb-new">
        <label>
          Part number <input name="partNumber" placeholder="the team's number, or the maker part the design names" value={number()} onInput={(e) => setNumber(e.currentTarget.value)} />
        </label>
        <p class="lb-note">A placement takes this part when its BOM line's team part number, or its own part number, equals it.</p>
        <table class="lb-artifacts" data-testid="approved-part-sources">
          <thead>
            <tr>
              <th>Maker part number</th>
              <th>Maker</th>
              <th />
            </tr>
          </thead>
          <tbody>
            <For each={sources()}>
              {(s, i) => (
                <tr data-source={i()}>
                  <td>
                    <input name={`mpn-${i()}`} size={24} value={s.mpn} placeholder="GRM155R61H104KE14D" onInput={(e) => setSource(i(), "mpn", e.currentTarget.value)} />
                  </td>
                  <td>
                    <input name={`manufacturer-${i()}`} size={16} value={s.manufacturer} placeholder="Murata" onInput={(e) => setSource(i(), "manufacturer", e.currentTarget.value)} />
                  </td>
                  <td>
                    <button type="button" class="lb-btn" data-action="remove-source" disabled={sources().length === 1} onClick={() => setSources(sources().filter((_, j) => j !== i()))}>
                      Remove
                    </button>
                  </td>
                </tr>
              )}
            </For>
          </tbody>
        </table>
        <p>
          <button type="button" class="lb-btn" data-action="add-source" onClick={() => setSources([...sources(), { mpn: "", manufacturer: "" }])}>
            Add source
          </button>
        </p>
        <p class="lb-note">List the part the design names among the sources too, so it is judged as well.</p>
        <details data-testid="approved-part-more">
          <summary>More</summary>
          <label>
            Id <input name="id" value={id()} disabled={!!c} placeholder="the part number" onInput={(e) => setID(e.currentTarget.value)} />
          </label>
          <p class="lb-note">The part's name in the library, libraries/…/approvedParts/{"{id}"}. Empty takes its part number. It stays when the part number changes.</p>
        </details>
      </div>
    </EntityModal>
  );
}

// LibraryDraft lists the library draft's operations and what the last Try found.
function LibraryDraft(props: { page: Page }) {
  return (
    <DraftSection
      page={props.page}
      rowOf={(op) => opRow(op, props.page.pack()?.config)}
      labelOf={(id) => SECTIONS.find((s) => s.id === id)?.label ?? id}
      tryNote="It compares the naming lexicon; a BOM mapping change shows in a check after commit (agni issue 2648)."
    />
  );
}

// libraryPageIsland mounts a library's page at one of its sections.
export function libraryPageIsland(el: HTMLElement, eventBus: EventBus | null, id: string, section: string): SolidIsland {
  return new SolidIsland("library", el, () => <LibraryPage id={id} section={sectionOf(section)} />, eventBus);
}
