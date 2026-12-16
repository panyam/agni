// What a library's page and a rule set's page share (agni issues 2646, 2647). Each kind of pack is one
// versioned unit, so every part's edit goes into one draft of it. PackFrame lays out the page: the
// entity's heading, a menu of its sections with each one's count of changes, and the draft bar that
// tries, commits or discards the draft. DraftSection lists the draft's operations with Undo, and
// PackSource shows where the pack comes from, with Sync, Unlink, Replace and Delete. A linked pack's
// parts are read-only, since a sync would overwrite an edit made here.

import { createSignal, For, Show, type JSX } from "solid-js";
import type { PackDraft, PackOperation } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import { OperationState } from "@panyam/agni-client/gen/agni/v1/webapi/operations_pb";
import type { RenderedPack } from "@panyam/agni-client/gen/agni/v1/webapi/config_pb";
import { operationsClient, packDraftClient } from "./api.js";
import { ConfirmRemove, EntityPage } from "./entity.jsx";
import { explain, when } from "./librarypanels.jsx";
import type { Kept, KeptKind } from "./keptkinds.js";
import { linkedWhy, type OpRow, type RowMark } from "./packedit.js";
import { KeptUpload } from "./storepanels.jsx";
import { keptSectionUrl, keptSourceWords, lastSegment } from "./storepages.js";

// PackPage is what every section reads: the pack, its draft, and how to change either.
export interface PackPage<P extends Kept> {
  kind: KeptKind;
  id: string;
  name: string;
  pack: () => P | undefined;
  draft: () => PackDraft | null;
  // draftName is the draft a write goes into: the pack's draft, or a new name when it has none, which
  // the first write makes.
  draftName: () => string;
  // readOnly is why the parts take no edit, "" when they do.
  readOnly: () => string;
  // reload reads the pack and its draft again, after a write.
  reload: () => Promise<void>;
  status: (s: string) => void;
  statusText: () => string;
  url: (section: string) => string;
}

// packPage reads the pack kind keeps as id through get, and its first draft. A pack with no draft yet
// gets a name for one, and the first write makes it under that name, so a pack has one draft.
export function packPage<P extends Kept>(kind: KeptKind, id: string, get: (name: string) => Promise<P>): PackPage<P> {
  const name = kind.prefix + id;
  const [pack, setPack] = createSignal<P>();
  const [draft, setDraft] = createSignal<PackDraft | null>(null);
  const [status, setStatus] = createSignal("Loading…");
  const fresh = `${name}/drafts/d${Date.now().toString(36)}`;
  const load = async () => {
    const [p, ds] = await Promise.all([get(name), packDraftClient().listPackDrafts({ parent: name, pageSize: 50 })]);
    setPack(() => p);
    setDraft(ds.drafts[0] ?? null);
  };
  void load()
    .then(() => setStatus(""))
    .catch((err) => setStatus(explain(err)));
  return {
    kind,
    id,
    name,
    pack,
    draft,
    draftName: () => draft()?.name ?? fresh,
    readOnly: () => {
      const p = pack();
      return p && keptSourceWords(p) ? linkedWhy(keptSourceWords(p)) : "";
    },
    reload: async () => {
      try {
        await load();
      } catch (err) {
        setStatus(explain(err));
      }
    },
    status: setStatus,
    statusText: status,
    url: (section) => keptSectionUrl(kind, id, section),
  };
}

// PackFrame is a pack's page around one section: the menu, each section's count of the draft's
// changes, the draft bar, why a linked pack is read-only, and Export yaml.
export function PackFrame<P extends Kept>(props: {
  page: PackPage<P>;
  sections: { id: string; label: string }[];
  changes: (ops: PackOperation[]) => Map<string, number>;
  current: string;
  render: () => Promise<RenderedPack>;
  children: JSX.Element;
}) {
  const p = props.page;
  const k = p.kind;
  const exportYaml = async () => {
    try {
      const r = await props.render();
      const url = URL.createObjectURL(new Blob([new Uint8Array(r.content)], { type: r.contentType || "application/yaml" }));
      const a = document.createElement("a");
      a.href = url;
      a.download = r.filename || "project.yaml";
      a.click();
      URL.revokeObjectURL(url);
    } catch (err) {
      p.status(explain(err));
    }
  };
  const changes = () => props.changes(p.draft()?.operations ?? []);
  return (
    <Show when={p.pack()} fallback={<p class="lb-status" data-testid={`${k.one}-status`}>{p.statusText()}</p>}>
      {(pk) => (
        <EntityPage
          here={k.list}
          trail={{ label: k.nouns[0].toUpperCase() + k.nouns.slice(1), href: k.page }}
          title={pk().title || p.id}
          meta={
            <>
              {p.name} · {pk().hash.slice(0, 19)}… · updated {when(pk())}
            </>
          }
          actions={
            <button type="button" class="lb-btn" data-action="export" onClick={() => void exportYaml()}>
              Export yaml
            </button>
          }
          sections={props.sections.map((s) => {
            const n = s.id === "draft" ? (p.draft()?.operations.length ?? 0) : (changes().get(s.id) ?? 0);
            return { id: s.id, label: s.label, href: p.url(s.id), badge: n ? String(n) : undefined };
          })}
          current={props.current}
          bar={<DraftBar page={p} />}
        >
          <Show when={p.readOnly()}>
            <p class="lb-refused" data-testid={`${k.one}-linked`}>
              {p.readOnly()}
            </p>
          </Show>
          <p class="lb-status" data-testid={`${k.one}-status`}>
            {p.statusText()}
          </p>
          {props.children}
        </EntityPage>
      )}
    </Show>
  );
}

// DraftBar sits on every section. It says how many changes the draft holds, and tries, commits or
// discards it.
export function DraftBar<P extends Kept>(props: { page: PackPage<P> }) {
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
      window.location.assign(p.url("draft"));
      return "";
    });
  const commit = () =>
    run("Committing", async () => {
      const r = await packDraftClient().commitPackDraft({ name: p.draftName() });
      return `Committed as ${r.hash.slice(0, 19)}…`;
    });
  return (
    <div class="lb-draft-bar" data-testid="draft-bar">
      <Show when={n()} fallback={<span class="lb-note">No draft. The first edit starts one, and nothing reaches the {p.kind.noun} until it commits.</span>}>
        <span>
          <b>Draft {lastSegment(p.draftName())}</b>: {n() === 1 ? "1 change" : `${n()} changes`}, not yet in the {p.kind.noun}
        </span>
        <a class="lb-btn" href={p.url("draft")} data-action="review">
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
          note={`Its changes go with it. The ${p.kind.noun} is left as it is.`}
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

// PackSource says where the pack comes from, with Sync and Unlink for a linked one, Replace from a
// project folder for one kept here, and Delete.
export function PackSource<P extends Kept>(props: { page: PackPage<P>; deleteNote: string }) {
  const p = props.page;
  const k = p.kind;
  const [note, setNote] = createSignal("");
  const [deleting, setDeleting] = createSignal(false);
  const pk = () => p.pack()!;
  const act = async (f: () => Promise<string>) => {
    try {
      setNote(await f());
      await p.reload();
    } catch (err) {
      setNote(explain(err));
    }
  };
  return (
    <>
      <h2>Source</h2>
      <Show when={keptSourceWords(pk())} fallback={<p class="lb-meta">Kept on this server.</p>}>
        <p class="lb-meta" data-testid="kept-source">
          From {keptSourceWords(pk())}{" "}
          <Show when={pk().source?.follow}>
            <button
              type="button"
              class="lb-btn"
              onClick={() =>
                void act(async () => {
                  const r = await k.calls().sync(p.name);
                  return r.changed ? `Moved to ${r.toVersion.slice(0, 12)}.` : "Already at the source's version.";
                })
              }
            >
              Sync
            </button>{" "}
          </Show>
          <button
            type="button"
            class="lb-btn"
            onClick={() =>
              void act(async () => {
                await k.calls().unlink(p.name);
                return `Unlinked. The ${k.noun} keeps what it holds, and its parts are editable here.`;
              })
            }
          >
            Unlink
          </button>
        </p>
      </Show>
      <details>
        <summary>{pk().files.length} files</summary>
        <ul class="lb-files">
          <For each={pk().files}>{(f) => <li>{f.path}</li>}</For>
        </ul>
      </details>
      <p class="lb-status" data-testid="kept-status">
        {note()}
      </p>
      <Show when={!keptSourceWords(pk())}>
        <KeptUpload
          kind={k}
          label="Replace from a project folder"
          id={p.id}
          onDone={() => {
            void p.reload();
            p.status("Replaced.");
          }}
        />
      </Show>
      <button type="button" class="lb-btn lb-delete" data-action={`delete-${k.one}`} onClick={() => setDeleting(true)}>
        Delete {k.noun}
      </button>
      <Show when={deleting()}>
        <ConfirmRemove
          what={`${k.noun} ${p.id}`}
          note={props.deleteNote}
          onClose={() => setDeleting(false)}
          onRemove={async () => {
            await k.calls().remove(p.name);
            window.location.assign(k.page);
          }}
        />
      </Show>
    </>
  );
}

// Mark shows how the draft changes a row.
export function Mark(props: { mark: RowMark }) {
  return (
    <Show when={props.mark}>
      <span class="lb-mark" data-mark={props.mark}>
        {props.mark}
      </span>
    </Show>
  );
}

// SectionHead is a section's heading, what it does, and its one New or Edit action.
export function SectionHead(props: { title: string; about: string; action: string; testid: string; off: string; onAction: () => void }) {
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

// DraftSection lists the draft's operations, each with Undo, and what the last Try found. rowOf says
// what an operation does, and labelOf names a section.
export function DraftSection<P extends Kept>(props: { page: PackPage<P>; rowOf: (op: PackOperation) => OpRow; labelOf: (section: string) => string; tryNote: string }) {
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
      <p class="lb-note">Every section's edits wait here as operations. Try runs them on the designs that read under the {p.kind.noun}, and Commit makes them its next version.</p>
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
              const r = props.rowOf(op);
              return (
                <tr data-section={r.section}>
                  <td>{r.verb}</td>
                  <td>
                    <a href={p.url(r.section)}>{props.labelOf(r.section)}</a>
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
      <Show when={p.draft()!.lastTry} fallback={<p class="lb-meta" data-testid="draft-untried">Not tried yet. Try on every design reads each design under the {p.kind.noun}, with and without the draft.</p>}>
        {(t) => (
          <div data-testid="draft-try">
            <p class="lb-meta">
              Read {t().designs.length ? t().designs.map(lastSegment).join(", ") : `no design: none reads under this ${p.kind.noun}`}. {props.tryNote}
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
