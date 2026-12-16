// A part list's page (agni issue 2677). A team keeps the parts it approves on the server,
// partLists/{id}, and edits them here through a draft, as a lexicon's page does. The table and form
// came from a library's page, which held approved parts until agni issue 2677.

import { createResource, createSignal, For, Show, type JSX } from "solid-js";
import { create, type MessageInitShape } from "@bufbuild/protobuf";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import type { ApprovedPart, ApprovedPartSchema } from "@panyam/agni-client/gen/agni/v1/ir/ir_pb";
import type { PartList } from "@panyam/agni-client/gen/agni/v1/webapi/part_lists_pb";
import { LibraryConfigSchema } from "@panyam/agni-client/gen/agni/v1/webapi/libraries_pb";
import { libraryClient, partListClient } from "./api.js";
import { ConfirmRemove, EntityModal } from "./entity.jsx";
import { changesBySection, marked, opRow, partOfID, sourcesSummary } from "./libraryedit.js";
import { DraftSection, Mark, PackFrame, packPage, PackSource, SectionHead, type PackPage } from "./packpage.jsx";
import { PART_LISTS } from "./keptkinds.js";
import { lastSegment } from "./storepages.js";

type Page = PackPage<PartList>;

const SECTIONS = [
  { id: "overview", label: "Parts" },
  { id: "draft", label: "Draft" },
];

function changes(ops: Parameters<typeof changesBySection>[0]): Map<string, number> {
  return new Map([["overview", changesBySection(ops).get("approved-parts") ?? 0]]);
}

function PartListPage(props: { id: string; section: string }) {
  const page = packPage(PART_LISTS, props.id, (name) => partListClient().getPartList({ name }));
  const render = async () => {
    const r = await partListClient().listApprovedParts({ parent: page.name, pageSize: 10000 });
    return libraryClient().renderLibrary({ config: { approvedParts: r.approvedParts.flatMap((x) => (x.part ? [x.part] : [])) }, title: page.pack()?.title || page.id });
  };
  return (
    <PackFrame page={page} sections={SECTIONS} changes={changes} current={props.section} render={render}>
      {sectionView(props.section, page)}
    </PackFrame>
  );
}

function sectionView(s: string, page: Page): JSX.Element {
  if (s === "draft") {
    return (
      <DraftSection
        page={page}
        rowOf={(op) => ({ ...opRow(op, create(LibraryConfigSchema, {})), section: "overview" })}
        labelOf={() => "Parts"}
        tryNote="A check judges each placement against every source of its part."
      />
    );
  }
  return (
    <>
      <ApprovedPartsSection page={page} />
      <PackSource page={page} deleteNote="A design whose read config names it then fails to read, naming the part list." />
    </>
  );
}

// ApprovedPartsSection lists the parts the list approves, each with the maker parts it may be built
// with, marking what the draft adds, changes and removes (agni issue 2665). A row is keyed by the
// part's id as the server names it, so a renumbered part reads as changed rather than replaced.
function ApprovedPartsSection(props: { page: Page }) {
  const p = props.page;
  const [editing, setEditing] = createSignal<{ id: string; part: ApprovedPart } | "new" | null>(null);
  const [removing, setRemoving] = createSignal("");
  const [rows] = createResource(
    () => [p.draft()?.name ?? "", p.draft()?.operations.length ?? 0, p.pack()?.hash ?? ""] as const,
    async ([draft]) => {
      const c = partListClient();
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
              const c = partListClient();
              if (e() === "new") await c.createApprovedPart({ parent: p.name, approvedPartId: id, approvedPart: { part }, draft: p.draftName() });
              else await c.updateApprovedPart({ approvedPart: { name: `${p.name}/parts/${id}`, part }, draft: p.draftName() });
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
            await partListClient().deleteApprovedPart({ name: `${p.name}/parts/${removing()}`, draft: p.draftName() });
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
          <p class="lb-note">The part's name in the list, partLists/…/parts/{"{id}"}. Empty takes its part number. It stays when the part number changes.</p>
        </details>
      </div>
    </EntityModal>
  );
}

// partListPageIsland mounts a part list's page at one of its sections.
export function partListPageIsland(el: HTMLElement, eventBus: EventBus | null, id: string, section: string): SolidIsland {
  return new SolidIsland("partList", el, () => <PartListPage id={id} section={section === "draft" ? "draft" : "overview"} />, eventBus);
}
