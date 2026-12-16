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
import type { Library } from "@panyam/agni-client/gen/agni/v1/webapi/libraries_pb";
import type { PackDraft } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import { OperationState } from "@panyam/agni-client/gen/agni/v1/webapi/operations_pb";
import type { Project } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { bomMappingClient, libraryAssignmentClient, libraryClient, libraryKeyClient, operationsClient, packDraftClient } from "./api.js";
import { ConfirmRemove, EntityModal, EntityPage } from "./entity.jsx";
import { explain, listProjects, when } from "./librarypanels.jsx";
import {
  BOM_FIELDS,
  bomSummary,
  changesBySection,
  commaList,
  keySummary,
  lines,
  linkedWhy,
  marked,
  opRow,
  overviewRows,
  parseSets,
  parseTolerance,
  sectionOf,
  SECTIONS,
  setBy,
  setsText,
  type RowMark,
  type Section,
} from "./libraryedit.js";
import { summaryOf } from "./pack.js";
import { KeptUpload } from "./storepanels.jsx";
import { LIBRARIES } from "./keptkinds.js";
import { keptSourceWords, lastSegment, librarySectionUrl, projectUrl } from "./storepages.js";

// Page is what every section reads: the library, its draft, and how to change either.
interface Page {
  id: string;
  name: string;
  lib: () => Library | undefined;
  draft: () => PackDraft | null;
  // draftName is the draft a write goes into: the library's draft, or a new name when it has none,
  // which the first write makes.
  draftName: () => string;
  // readOnly is why the sections take no edit, "" when they do.
  readOnly: () => string;
  // reload reads the library and its draft again, after a write.
  reload: () => Promise<void>;
  status: (s: string) => void;
}

function LibraryPage(props: { id: string; section: Section }) {
  const name = `libraries/${props.id}`;
  const [lib, setLib] = createSignal<Library>();
  const [draft, setDraft] = createSignal<PackDraft | null>(null);
  const [status, setStatus] = createSignal("Loading…");
  // A library with no draft yet gets a name for one, and the first write makes it under that name.
  const fresh = `${name}/drafts/d${Date.now().toString(36)}`;
  const reload = async () => {
    const [l, ds] = await Promise.all([libraryClient().getLibrary({ name }), packDraftClient().listPackDrafts({ parent: name, pageSize: 50 })]);
    setLib(l);
    setDraft(ds.drafts[0] ?? null);
  };
  void reload()
    .then(() => setStatus(""))
    .catch((err) => setStatus(explain(err)));
  const page: Page = {
    id: props.id,
    name,
    lib,
    draft,
    draftName: () => draft()?.name ?? fresh,
    readOnly: () => {
      const l = lib();
      return l && keptSourceWords(l) ? linkedWhy(keptSourceWords(l)) : "";
    },
    reload: async () => {
      try {
        await reload();
      } catch (err) {
        setStatus(explain(err));
      }
    },
    status: setStatus,
  };
  const changes = () => changesBySection(draft()?.operations ?? []);
  const exportYaml = async () => {
    try {
      const r = await libraryClient().renderLibrary({ name });
      const url = URL.createObjectURL(new Blob([new Uint8Array(r.content)], { type: r.contentType || "application/yaml" }));
      const a = document.createElement("a");
      a.href = url;
      a.download = r.filename || "project.yaml";
      a.click();
      URL.revokeObjectURL(url);
    } catch (err) {
      setStatus(explain(err));
    }
  };
  return (
    <Show when={lib()} fallback={<p class="lb-status" data-testid="library-status">{status()}</p>}>
      {(l) => (
        <EntityPage
          here="libraries"
          trail={{ label: "Libraries", href: LIBRARIES.page }}
          title={l().title || props.id}
          meta={
            <>
              {name} · {l().hash.slice(0, 19)}… · updated {when(l())}
            </>
          }
          actions={
            <button type="button" class="lb-btn" data-action="export" onClick={() => void exportYaml()}>
              Export yaml
            </button>
          }
          sections={SECTIONS.map((s) => {
            const n = s.id === "draft" ? (draft()?.operations.length ?? 0) : (changes().get(s.id) ?? 0);
            return { id: s.id, label: s.label, href: librarySectionUrl(props.id, s.id), badge: n ? String(n) : undefined };
          })}
          current={props.section}
          bar={<DraftBar page={page} />}
        >
          <Show when={page.readOnly()}>
            <p class="lb-refused" data-testid="library-linked">
              {page.readOnly()}
            </p>
          </Show>
          <p class="lb-status" data-testid="library-status">
            {status()}
          </p>
          {sectionView(props.section, page)}
        </EntityPage>
      )}
    </Show>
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
    case "draft":
      return <DraftSection page={page} />;
    default:
      return <Overview page={page} />;
  }
}

// DraftBar sits on every section. It says how many changes the draft holds, and tries, commits or
// discards it.
function DraftBar(props: { page: Page }) {
  const p = props.page;
  const [busy, setBusy] = createSignal("");
  const [discarding, setDiscarding] = createSignal(false);
  const n = () => p.draft()?.operations.length ?? 0;
  const run = async (what: string, f: () => Promise<string>) => {
    setBusy(what);
    p.status(`${what}…`);
    try {
      p.status(await f());
      await p.reload();
    } catch (err) {
      p.status(explain(err));
    } finally {
      setBusy("");
    }
  };
  const tryIt = () =>
    run("Trying the draft on every design", async () => {
      const name = p.draftName();
      let op = await packDraftClient().tryPackDraft({ name });
      while (op.state === OperationState.QUEUED || op.state === OperationState.RUNNING) {
        op = await operationsClient().waitOperation({ name: op.name });
      }
      if (op.state !== OperationState.DONE) throw new Error(op.error || "the try did not finish");
      window.location.assign(librarySectionUrl(p.id, "draft"));
      return "";
    });
  const commit = () =>
    run("Committing", async () => {
      const r = await packDraftClient().commitPackDraft({ name: p.draftName() });
      return `Committed as ${r.hash.slice(0, 19)}…`;
    });
  return (
    <div class="lb-draft-bar" data-testid="draft-bar">
      <Show when={n()} fallback={<span class="lb-note">No draft. The first edit starts one, and nothing reaches the library until it commits.</span>}>
        <span>
          <b>Draft {lastSegment(p.draftName())}</b>: {n() === 1 ? "1 change" : `${n()} changes`}, not yet in the library
        </span>
        <a class="lb-btn" href={librarySectionUrl(p.id, "draft")} data-action="review">
          Review
        </a>
        <button type="button" class="lb-btn" data-action="try" disabled={!!busy()} onClick={() => void tryIt()}>
          Try on every design
        </button>
        <button type="button" class="lb-btn lb-view" data-action="commit" disabled={!!busy() || !!p.readOnly()} title={p.readOnly()} onClick={() => void commit()}>
          Commit
        </button>
        <button type="button" class="lb-btn" data-action="discard" disabled={!!busy()} onClick={() => setDiscarding(true)}>
          Discard
        </button>
      </Show>
      <Show when={discarding()}>
        <ConfirmRemove
          what={`draft ${lastSegment(p.draftName())}`}
          note="Its changes go with it. The library is left as it is."
          onClose={() => setDiscarding(false)}
          onRemove={async () => {
            await packDraftClient().deletePackDraft({ name: p.draftName() });
            await p.reload();
          }}
        />
      </Show>
    </div>
  );
}

// Overview lists each section with what it holds and what the draft changes, the projects that read
// under the library, and the library's source and files.
function Overview(props: { page: Page }) {
  const p = props.page;
  const [projects] = createResource(async () => (await listProjects()).filter((pr: Project) => pr.defaultLibraries.some((l) => l === p.name || l.startsWith(`${p.name}@`))));
  const [syncNote, setSyncNote] = createSignal("");
  const lib = () => p.lib()!;
  const sync = async () => {
    try {
      const r = await libraryClient().syncLibrary({ name: p.name });
      setSyncNote(r.changed ? `Moved to ${r.toVersion.slice(0, 12)}.` : "Already at the source's version.");
      await p.reload();
    } catch (err) {
      setSyncNote(explain(err));
    }
  };
  const unlink = async () => {
    try {
      await libraryClient().unlinkLibrary({ name: p.name });
      setSyncNote("Unlinked. The library keeps what it holds, and its sections are editable here.");
      await p.reload();
    } catch (err) {
      setSyncNote(explain(err));
    }
  };
  const [deleting, setDeleting] = createSignal(false);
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
      <h2>Source</h2>
      <Show when={keptSourceWords(lib())} fallback={<p class="lb-meta">Kept on this server. {lib().files.length ? `${lib().files.length} files of its own.` : ""}</p>}>
        <p class="lb-meta" data-testid="kept-source">
          From {keptSourceWords(lib())}{" "}
          <Show when={lib().source?.follow}>
            <button type="button" class="lb-btn" onClick={() => void sync()}>
              Sync
            </button>{" "}
          </Show>
          <button type="button" class="lb-btn" onClick={() => void unlink()}>
            Unlink
          </button>
        </p>
      </Show>
      <p class="lb-status">{syncNote()}</p>
      <Show when={!keptSourceWords(lib())}>
        <KeptUpload
          kind={LIBRARIES}
          label="Replace from a project folder"
          id={p.id}
          onDone={() => {
            void p.reload();
            p.status("Replaced.");
          }}
        />
      </Show>
      <button type="button" class="lb-btn lb-delete" data-action="delete-library" onClick={() => setDeleting(true)}>
        Delete library
      </button>
      <Show when={deleting()}>
        <ConfirmRemove
          what={`library ${p.id}`}
          note="A design that names it then fails to read, naming the library."
          onClose={() => setDeleting(false)}
          onRemove={async () => {
            await libraryClient().deleteLibrary({ name: p.name });
            window.location.assign(LIBRARIES.page);
          }}
        />
      </Show>
    </>
  );
}

// Mark shows how the draft changes a row.
function Mark(props: { mark: RowMark }) {
  return (
    <Show when={props.mark}>
      <span class="lb-mark" data-mark={props.mark}>
        {props.mark}
      </span>
    </Show>
  );
}

// SectionHead is a section's heading, what it does, and its one New or Edit action.
function SectionHead(props: { title: string; about: string; action: string; testid: string; off: string; onAction: () => void }) {
  return (
    <div class="lb-section-head">
      <div>
        <h2 class="lb-title">{props.title}</h2>
        <p class="lb-note">{props.about}</p>
      </div>
      <button type="button" class="lb-btn lb-view" data-action={props.testid} disabled={!!props.off} title={props.off} onClick={() => props.onAction()}>
        {props.action}
      </button>
    </div>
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
    () => [p.draft()?.name ?? "", p.lib()?.hash ?? ""] as const,
    async ([draft]) => (await bomMappingClient().getBomMapping({ name: `${p.name}/bomMapping`, draft })).mapping,
  );
  const base = () => p.lib()?.config?.bom;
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
    () => [p.draft()?.name ?? "", p.draft()?.operations.length ?? 0, p.lib()?.hash ?? ""] as const,
    async ([draft]) => {
      const r = await libraryAssignmentClient().listLibraryAssignments({ parent: p.name, draft, pageSize: 1000 });
      const base = new Map((p.lib()?.config?.lexicon?.assign ?? []).map((a) => [a.name, a]));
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
    () => [p.draft()?.name ?? "", p.draft()?.operations.length ?? 0, p.lib()?.hash ?? ""] as const,
    async ([draft]) => {
      const [ks, as] = await Promise.all([
        libraryKeyClient().listLibraryKeys({ parent: p.name, draft, pageSize: 1000 }),
        libraryAssignmentClient().listLibraryAssignments({ parent: p.name, draft, pageSize: 1000 }),
      ]);
      const base = new Map(Object.entries(p.lib()?.config?.lexicon?.keys ?? {}));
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

// DraftSection lists the draft's operations, each with Undo, and what the last Try found.
function DraftSection(props: { page: Page }) {
  const p = props.page;
  const undo = async (i: number) => {
    const d = p.draft();
    if (!d) return;
    try {
      await packDraftClient().updatePackDraft({ draft: { name: d.name, operations: d.operations.filter((_, j) => j !== i) }, updateMask: { paths: ["operations"] } });
      await p.reload();
    } catch (err) {
      p.status(explain(err));
    }
  };
  return (
    <Show when={p.draft()?.operations.length} fallback={<p class="lb-meta" data-testid="draft-empty">No draft. An edit on any section starts one.</p>}>
      <p class="lb-note">Every section's edits wait here as operations. Try runs them on the designs that read under the library, and Commit makes them the library's next version.</p>
      <table class="lb-artifacts" data-testid="draft-ops">
        <thead>
          <tr>
            <th />
            <th>Section</th>
            <th>Change</th>
            <th />
          </tr>
        </thead>
        <tbody>
          <For each={p.draft()!.operations}>
            {(op, i) => {
              const r = opRow(op, p.lib()?.config);
              return (
                <tr data-section={r.section}>
                  <td>{r.verb}</td>
                  <td>
                    <a href={librarySectionUrl(p.id, r.section)}>{SECTIONS.find((s) => s.id === r.section)?.label}</a>
                  </td>
                  <td class="lb-subject">{r.what}</td>
                  <td>
                    <button type="button" class="lb-btn" data-action="undo" onClick={() => void undo(i())}>
                      Undo
                    </button>
                  </td>
                </tr>
              );
            }}
          </For>
        </tbody>
      </table>
      <h2>Last try</h2>
      <Show when={p.draft()!.lastTry} fallback={<p class="lb-meta" data-testid="draft-untried">Not tried yet. Try on every design reads each design that reads under the library, with and without the draft.</p>}>
        {(t) => (
          <div data-testid="draft-try">
            <p class="lb-meta">
              Read {t().designs.length ? t().designs.map(lastSegment).join(", ") : "no design: none reads under this library"}. It compares the naming lexicon; a BOM mapping change shows in a check after commit (agni issue 2648).
            </p>
            <For each={t().tables}>
              {(tab) => (
                <Show when={tab.rows.length} fallback={<p class="lb-meta">{tab.name.replace(/_/g, " ")}: none</p>}>
                  <h3 class="lb-meta">{tab.name.replace(/_/g, " ")}</h3>
                  <table class="lb-artifacts" data-table={tab.name}>
                    <thead>
                      <tr>
                        <For each={tab.columns}>{(c) => <th>{c.name}</th>}</For>
                      </tr>
                    </thead>
                    <tbody>
                      <For each={tab.rows.slice(0, 200)}>
                        {(row) => (
                          <tr>
                            <For each={row.cells}>{(c) => <td>{c}</td>}</For>
                          </tr>
                        )}
                      </For>
                    </tbody>
                  </table>
                </Show>
              )}
            </For>
          </div>
        )}
      </Show>
    </Show>
  );
}

// libraryPageIsland mounts a library's page at one of its sections.
export function libraryPageIsland(el: HTMLElement, eventBus: EventBus | null, id: string, section: string): SolidIsland {
  return new SolidIsland("library", el, () => <LibraryPage id={id} section={sectionOf(section)} />, eventBus);
}
