// A module's page (agni issue 2683). A team keeps a module of Datalog relations on the server,
// modules/{id}, and edits it here through one draft. The page shows the module's path and text
// read-only, and Edit opens a modal. The server parses the text where it is written, so Save is
// refused with the line and column jaala stopped at and the clause it refused, and the modal stays
// open to fix it.

import { createResource, createSignal, Show, type JSX } from "solid-js";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import type { PackOperation } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import type { Module, ModuleConfig } from "@panyam/agni-client/gen/agni/v1/webapi/modules_pb";
import { moduleClient } from "./api.js";
import { EntityModal } from "./entity.jsx";
import type { OpRow } from "./packedit.js";
import { DraftSection, PackFrame, packPage, PackSource, SectionHead, type PackPage } from "./packpage.jsx";
import { MODULES } from "./keptkinds.js";

type Page = PackPage<Module>;

const SECTIONS = [
  { id: "overview", label: "Module" },
  { id: "draft", label: "Draft" },
];

function sectionOf(rest: string): string {
  return SECTIONS.find((s) => s.id === rest)?.id ?? "overview";
}

// moduleOpRow says what one operation of a module's draft does.
export function moduleOpRow(op: PackOperation): OpRow {
  if (op.op.case === "putModuleConfig") {
    const c = op.op.value;
    const n = c.text.split("\n").filter((l) => l.trim()).length;
    return { section: "overview", verb: "changed", what: `path ${c.path || "(none)"}, ${n === 1 ? "1 line" : `${n} lines`}` };
  }
  return { section: "overview", verb: "changed", what: op.op.case ?? "an operation" };
}

function changes(ops: PackOperation[]): Map<string, number> {
  return new Map([["overview", ops.length]]);
}

function ModulePage(props: { id: string; section: string }) {
  const page = packPage(MODULES, props.id, (name) => moduleClient().getModule({ name }));
  return (
    <PackFrame page={page} sections={SECTIONS} changes={changes} current={props.section}>
      {sectionView(props.section, page)}
    </PackFrame>
  );
}

function sectionView(s: string, page: Page): JSX.Element {
  if (s === "draft") {
    return <DraftSection page={page} rowOf={moduleOpRow} labelOf={() => "Module"} tryNote="It checks each design with the draft's relations." />;
  }
  return <Overview page={page} />;
}

// Overview shows the module's path and text as its draft leaves them, with Edit.
function Overview(props: { page: Page }) {
  const p = props.page;
  const [editing, setEditing] = createSignal(false);
  const [config] = createResource(
    () => [p.draft()?.name ?? "", p.draft()?.operations.length ?? 0, p.pack()?.hash ?? ""] as const,
    async ([draft]) => (draft ? (await moduleClient().getModule({ name: p.name, draft })).config : p.pack()?.config),
  );
  return (
    <>
      <p class="lb-note">A project or a design names this module in its check config, agni projects config --module {p.id}, and a check or a query calculates with its relations.</p>
      <SectionHead
        title="Relations"
        about="The module's path names where its relations register, house for house.<relation>."
        action="Edit"
        testid="edit-module"
        off={p.readOnly()}
        onAction={() => setEditing(true)}
      />
      <table class="lb-artifacts">
        <tbody>
          <tr>
            <td>Path</td>
            <td data-testid="module-path">{config()?.path}</td>
          </tr>
          <tr>
            <td>Language</td>
            <td>{config()?.language || "datalog"}</td>
          </tr>
        </tbody>
      </table>
      <pre class="lb-code" data-testid="module-text">
        {config()?.text}
      </pre>
      <Show when={editing() && config()}>
        {(c) => (
          <ModuleModal
            config={c()}
            onClose={() => setEditing(false)}
            onSave={async (path, text) => {
              await moduleClient().updateModule({ module: { name: p.name, config: { path, text } }, updateMask: { paths: ["config.path", "config.text"] }, draft: p.draftName() });
              await p.reload();
            }}
          />
        )}
      </Show>
      <PackSource page={p} deleteNote="A design whose check config names it then fails its check, naming the module." />
    </>
  );
}

// ModuleModal edits a module's path and text. An error from Save, such as the clause the text fails
// to parse at, shows in the modal and keeps it open.
function ModuleModal(props: { config: ModuleConfig; onClose: () => void; onSave: (path: string, text: string) => Promise<void> }) {
  const c = props.config;
  const [path, setPath] = createSignal(c.path);
  const [text, setText] = createSignal(c.text);
  return (
    <EntityModal
      title="Edit module"
      testid="module-modal"
      saveOff={path().trim() ? undefined : "A module needs a path."}
      onClose={props.onClose}
      onSave={async () => {
        await props.onSave(path().trim(), text());
        return undefined;
      }}
    >
      <div class="lb-new">
        <label>
          Path <input name="path" placeholder="house" value={path()} onInput={(e) => setPath(e.currentTarget.value)} />
        </label>
        <label>
          Text <textarea name="text" rows="16" spellcheck={false} value={text()} onInput={(e) => setText(e.currentTarget.value)} />
        </label>
      </div>
    </EntityModal>
  );
}

// modulePageIsland mounts a module's page at one of its sections.
export function modulePageIsland(el: HTMLElement, eventBus: EventBus | null, id: string, section: string): SolidIsland {
  return new SolidIsland("module", el, () => <ModulePage id={id} section={sectionOf(section)} />, eventBus);
}
