// A BOM mapping's page (agni issue 2677). A team keeps a BOM mapping on the server,
// bomMappings/{id}, and edits it here through a draft, as a lexicon's page does. The form came from a
// library's page, which held a BOM mapping until agni issue 2677.

import { createResource, createSignal, For, Show, type JSX } from "solid-js";
import { create, type MessageInitShape } from "@bufbuild/protobuf";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import type { BomMapping as BomColumns, BomMappingSchema } from "@panyam/agni-client/gen/agni/v1/config/bom_pb";
import type { BomMapping } from "@panyam/agni-client/gen/agni/v1/webapi/bom_mappings_pb";
import { LibraryConfigSchema } from "@panyam/agni-client/gen/agni/v1/webapi/libraries_pb";
import { bomMappingClient, libraryClient } from "./api.js";
import { EntityModal } from "./entity.jsx";
import { BOM_FIELDS, bomSummary, changesBySection, opRow } from "./libraryedit.js";
import { DraftSection, Mark, PackFrame, packPage, PackSource, SectionHead, type PackPage } from "./packpage.jsx";
import { BOM_MAPPINGS } from "./keptkinds.js";

type Page = PackPage<BomMapping>;

const SECTIONS = [
  { id: "overview", label: "Overview" },
  { id: "draft", label: "Draft" },
];

// changes counts the draft's operations, each on the mapping's one section.
function changes(ops: Parameters<typeof changesBySection>[0]): Map<string, number> {
  return new Map([["overview", changesBySection(ops).get("bom-mapping") ?? 0]]);
}

function BomMappingPage(props: { id: string; section: string }) {
  const page = packPage(BOM_MAPPINGS, props.id, (name) => bomMappingClient().getBomMapping({ name }));
  return (
    <PackFrame
      page={page}
      sections={SECTIONS}
      changes={changes}
      current={props.section}
      render={() => libraryClient().renderLibrary({ config: { bom: page.pack()?.mapping }, title: page.pack()?.title || page.id })}
    >
      {sectionView(props.section, page)}
    </PackFrame>
  );
}

function sectionView(s: string, page: Page): JSX.Element {
  if (s === "draft") {
    return (
      <DraftSection
        page={page}
        rowOf={(op) => ({ ...opRow(op, create(LibraryConfigSchema, { bom: page.pack()?.mapping })), section: "overview" })}
        labelOf={() => "Columns"}
        tryNote="It compares each design's BOM lines, read under the mapping and under the draft."
      />
    );
  }
  return (
    <>
      <BomSection page={page} />
      <PackSource page={page} deleteNote="A design whose read config names it then fails to read its BOM, naming the mapping." />
    </>
  );
}

function sameBom(a: BomColumns | undefined, b: BomColumns | undefined): boolean {
  return JSON.stringify(a ?? {}) === JSON.stringify(b ?? {});
}

// BomSection shows the BOM mapping as a table, and Edit mapping opens the form.
function BomSection(props: { page: Page }) {
  const p = props.page;
  const [editing, setEditing] = createSignal(false);
  const [m, { refetch }] = createResource(
    () => [p.draft()?.name ?? "", p.pack()?.hash ?? ""] as const,
    async ([draft]) => (await bomMappingClient().getBomMapping({ name: p.name, draft })).mapping,
  );
  const base = () => p.pack()?.mapping;
  const changed = (f: (typeof BOM_FIELDS)[number]["field"]) => (base()?.[f] ?? "") !== (m()?.[f] ?? "");
  return (
    <>
      <SectionHead
        title="Columns"
        about="How a BOM file's columns read for every design that names this mapping. Edit mapping saves the whole form into the draft as one change."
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
          The mapping reads {base() ? bomSummary(base()!) || "no column" : "no BOM"} until the draft commits.
        </p>
      </Show>
      <Show when={editing()}>
        <BomModal
          mapping={m()}
          onClose={() => setEditing(false)}
          onSave={async (next) => {
            await bomMappingClient().updateBomMapping({ bomMapping: { name: p.name, mapping: next }, updateMask: { paths: ["mapping"] }, draft: p.draftName() });
            await p.reload();
            void refetch();
          }}
        />
      </Show>
    </>
  );
}

function BomModal(props: { mapping?: BomColumns; onClose: () => void; onSave: (m: MessageInitShape<typeof BomMappingSchema>) => Promise<void> }) {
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

// bomMappingPageIsland mounts a BOM mapping's page at one of its sections.
export function bomMappingPageIsland(el: HTMLElement, eventBus: EventBus | null, id: string, section: string): SolidIsland {
  return new SolidIsland("bomMapping", el, () => <BomMappingPage id={id} section={section === "draft" ? "draft" : "overview"} />, eventBus);
}
