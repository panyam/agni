// A symbol pack's page (agni issue 2683). A team keeps a symbol pack on the server,
// symbolPacks/{id}, and edits it here through one draft, as a lexicon's page does. The overview says
// where the pack's symbols come from, its own files or a folder on a mount, with Edit in a modal.
// The symbols section lists each key the pack answers, with New, Replace and Remove for its own
// files. A mount pack's symbols change at the mount, so the page lists them read-only.

import { createResource, createSignal, For, Show, type JSX } from "solid-js";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import type { PackOperation } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import type { SymbolPack } from "@panyam/agni-client/gen/agni/v1/webapi/symbol_packs_pb";
import type { SnapshotFile } from "@panyam/agni-client/gen/agni/v1/webapi/snapshot_pb";
import { symbolPackClient } from "./api.js";
import { ConfirmRemove, EntityModal } from "./entity.jsx";
import { marked, type OpRow } from "./packedit.js";
import { DraftSection, Mark, PackFrame, packPage, PackSource, SectionHead, type PackPage } from "./packpage.jsx";
import { SYMBOL_PACKS } from "./keptkinds.js";

type Page = PackPage<SymbolPack>;

const SECTIONS = [
  { id: "overview", label: "Overview" },
  { id: "symbols", label: "Symbols" },
  { id: "draft", label: "Draft" },
];

function sectionOf(rest: string): string {
  return SECTIONS.find((s) => s.id === rest)?.id ?? "overview";
}

// isSymbolFile says whether a pack's file is a symbol a key can name, as the server lists them.
export function isSymbolFile(path: string): boolean {
  return path.endsWith(".sym") || path.endsWith(".kicad_sym");
}

// symbolOpRow says what one operation of a symbol pack's draft does. A put of a key the pack's own
// files hold replaces it, and one they lack adds it.
export function symbolOpRow(op: PackOperation, files: SnapshotFile[]): OpRow {
  switch (op.op.case) {
    case "putSymbolPackConfig":
      return { section: "overview", verb: "changed", what: `source: ${sourceWords(op.op.value.folder)}` };
    case "putSymbol": {
      const key = op.op.value.key;
      return { section: "symbols", verb: files.some((f) => f.path === key) ? "changed" : "added", what: key };
    }
    case "removeSymbol":
      return { section: "symbols", verb: "removed", what: op.op.value };
    default:
      return { section: "overview", verb: "changed", what: op.op.case ?? "an operation" };
  }
}

function changes(ops: PackOperation[]): Map<string, number> {
  const out = new Map<string, number>();
  for (const op of ops) {
    const s = symbolOpRow(op, []).section;
    out.set(s, (out.get(s) ?? 0) + 1);
  }
  return out;
}

// sourceWords names where a pack's symbols are, "" being its own files.
function sourceWords(folder: string | undefined): string {
  return folder ? folder : "its own files";
}

// symbolName is one symbol's resource name, its key path-escaped as the server's url.PathEscape
// does, so a key with a slash stays one segment.
export function symbolName(pack: string, key: string): string {
  return `${pack}/symbols/${encodeURIComponent(key)}`;
}

function SymbolPackPage(props: { id: string; section: string }) {
  const page = packPage(SYMBOL_PACKS, props.id, (name) => symbolPackClient().getSymbolPack({ name }));
  return (
    <PackFrame page={page} sections={SECTIONS} changes={changes} current={props.section}>
      {sectionView(props.section, page)}
    </PackFrame>
  );
}

function sectionView(s: string, page: Page): JSX.Element {
  switch (s) {
    case "symbols":
      return <SymbolsSection page={page} />;
    case "draft":
      return (
        <DraftSection
          page={page}
          rowOf={(op) => symbolOpRow(op, page.pack()?.files ?? [])}
          labelOf={(id) => SECTIONS.find((x) => x.id === id)?.label ?? id}
          tryNote="It reads each design's schematic with the draft's symbols."
        />
      );
    default:
      return <Overview page={page} />;
  }
}

// Overview says where the pack's symbols are, as the draft leaves it, with Edit.
function Overview(props: { page: Page }) {
  const p = props.page;
  const [editing, setEditing] = createSignal(false);
  const [folder] = createResource(
    () => [p.draft()?.name ?? "", p.draft()?.operations.length ?? 0, p.pack()?.hash ?? ""] as const,
    async ([draft]) => (draft ? (await symbolPackClient().getSymbolPack({ name: p.name, draft })).config?.folder : p.pack()?.config?.folder) ?? "",
  );
  return (
    <>
      <p class="lb-note">A project or a design names this pack in its read config, agni projects config --symbol-pack {p.id}, and reads its schematics' symbols from it.</p>
      <SectionHead title="Symbols from" about="A pack answers from its own files, or from a folder on a mount, such as mount://kicad/symbols." action="Edit" testid="edit-source" off={p.readOnly()} onAction={() => setEditing(true)} />
      <p class="lb-meta" data-testid="symbol-pack-source">
        {sourceWords(folder())}
      </p>
      <Show when={editing()}>
        <SourceModal
          folder={folder() ?? ""}
          onClose={() => setEditing(false)}
          onSave={async (next) => {
            await symbolPackClient().updateSymbolPack({ symbolPack: { name: p.name, config: { folder: next } }, updateMask: { paths: ["config.folder"] }, draft: p.draftName() });
            await p.reload();
          }}
        />
      </Show>
      <PackSource page={p} deleteNote="A design whose read config names it then fails to read, naming the pack." />
    </>
  );
}

function SourceModal(props: { folder: string; onClose: () => void; onSave: (folder: string) => Promise<void> }) {
  const [folder, setFolder] = createSignal(props.folder);
  return (
    <EntityModal
      title="Edit where the symbols come from"
      testid="source-modal"
      onClose={props.onClose}
      onSave={async () => {
        await props.onSave(folder().trim());
        return undefined;
      }}
    >
      <div class="lb-new">
        <label>
          Folder <input name="folder" placeholder="empty for the pack's own files" value={folder()} onInput={(e) => setFolder(e.currentTarget.value)} />
        </label>
        <p class="lb-note">A mount folder, such as mount://kicad/symbols, holds the pack's symbols, and its keys follow the folder's files. The server refuses a folder it cannot read.</p>
      </div>
    </EntityModal>
  );
}

// SymbolRow is one key the pack answers, with the file's hash when it is the pack's own.
interface SymbolRow {
  key: string;
  sha: string;
}

// SymbolsSection lists the keys the pack answers as its draft leaves it, marking what the draft
// adds, replaces and removes. A mount pack's keys come from the mount and take no edit.
function SymbolsSection(props: { page: Page }) {
  const p = props.page;
  const [editing, setEditing] = createSignal<string | "new" | null>(null);
  const [removing, setRemoving] = createSignal("");
  const mount = () => p.pack()?.config?.folder ?? "";
  const off = () => p.readOnly() || (mount() ? `Its symbols change at ${mount()}.` : "");
  const [rows] = createResource(
    () => [p.draft()?.name ?? "", p.draft()?.operations.length ?? 0, p.pack()?.hash ?? ""] as const,
    async ([draft]) => {
      const c = symbolPackClient();
      if (mount()) {
        const r = await c.listSymbols({ parent: p.name, pageSize: 1000 });
        return r.symbols.map((s) => ({ name: s.key, value: { key: s.key, sha: "" }, mark: "" as const }));
      }
      const of = (files: SnapshotFile[]) => files.filter((f) => isSymbolFile(f.path)).map((f) => ({ name: f.path, value: { key: f.path, sha: f.sha256 } }));
      const base = new Map(of(p.pack()?.files ?? []).map((r) => [r.name, r.value]));
      const next = draft ? (await c.getSymbolPack({ name: p.name, draft })).files : (p.pack()?.files ?? []);
      return marked(base, of(next), (a: SymbolRow, b: SymbolRow) => a.sha === b.sha);
    },
  );
  return (
    <>
      <SectionHead
        title="Symbols"
        about="Each key is the file a schematic names, such as devices/res.sym, or a KiCad library such as Device.kicad_sym."
        action="New symbol"
        testid="new-symbol"
        off={off()}
        onAction={() => setEditing("new")}
      />
      <table class="lb-artifacts" data-testid="symbols-table">
        <thead>
          <tr>
            <th>Key</th>
            <th />
          </tr>
        </thead>
        <tbody>
          <For each={rows()} fallback={<tr><td colspan="2" class="lb-meta">No symbols yet.</td></tr>}>
            {(r) => (
              <tr data-name={r.name} classList={{ "lb-removed": r.mark === "removed in draft" }}>
                <td>
                  {r.name} <Mark mark={r.mark} />
                </td>
                <td class="lb-row-actions">
                  <Show when={r.mark !== "removed in draft"}>
                    <button type="button" class="lb-btn" data-action="replace" disabled={!!off()} title={off()} onClick={() => setEditing(r.name)}>
                      Replace
                    </button>{" "}
                    <button type="button" class="lb-btn" data-action="remove" disabled={!!off()} title={off()} onClick={() => setRemoving(r.name)}>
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
          <SymbolModal
            symbolKey={e() === "new" ? undefined : e()}
            onClose={() => setEditing(null)}
            onSave={async (key, content) => {
              const c = symbolPackClient();
              if (e() === "new") {
                await c.createSymbol({ parent: p.name, symbol: { key, content }, draft: p.draftName() });
              } else {
                await c.updateSymbol({ symbol: { name: symbolName(p.name, key), key, content }, draft: p.draftName() });
              }
              await p.reload();
            }}
          />
        )}
      </Show>
      <Show when={removing()}>
        <ConfirmRemove
          what={`symbol ${removing()}`}
          note="The removal goes into the draft. The pack keeps the symbol until the draft commits."
          onClose={() => setRemoving("")}
          onRemove={async () => {
            await symbolPackClient().deleteSymbol({ name: symbolName(p.name, removing()), draft: p.draftName() });
            await p.reload();
          }}
        />
      </Show>
    </>
  );
}

// SymbolModal takes a symbol file for a new key or for an existing one. A new key starts as the
// picked file's name.
function SymbolModal(props: { symbolKey?: string; onClose: () => void; onSave: (key: string, content: Uint8Array) => Promise<void> }) {
  const had = props.symbolKey;
  const [key, setKey] = createSignal(had ?? "");
  const [file, setFile] = createSignal<File | null>(null);
  const why = () => (!key().trim() ? "A symbol needs a key." : !isSymbolFile(key().trim()) ? "A key names a .sym or .kicad_sym file." : !file() ? "Pick the symbol's file." : undefined);
  return (
    <EntityModal
      title={had ? `Replace ${had}` : "New symbol"}
      testid="symbol-modal"
      saveOff={why()}
      onClose={props.onClose}
      onSave={async () => {
        await props.onSave(key().trim(), new Uint8Array(await file()!.arrayBuffer()));
        return undefined;
      }}
    >
      <div class="lb-new">
        <label>
          Key <input name="key" placeholder="devices/res.sym" value={key()} disabled={!!had} onInput={(e) => setKey(e.currentTarget.value)} />
        </label>
        <label>
          File{" "}
          <input
            name="file"
            type="file"
            accept=".sym,.kicad_sym"
            onChange={(e) => {
              const f = e.currentTarget.files?.[0] ?? null;
              setFile(f);
              if (f && !had && !key()) setKey(f.name);
            }}
          />
        </label>
      </div>
    </EntityModal>
  );
}

// symbolPackPageIsland mounts a symbol pack's page at one of its sections.
export function symbolPackPageIsland(el: HTMLElement, eventBus: EventBus | null, id: string, section: string): SolidIsland {
  return new SolidIsland("symbolPack", el, () => <SymbolPackPage id={id} section={sectionOf(section)} />, eventBus);
}
