// A rule set's page (agni issue 2647, the views #2651 approved). A rule set says what to check on a
// design: asserts over group kinds, and the edge classes paths cross. It has the same draft, Try and
// Commit as a library's page, through packpage.tsx. Each part is a read-only table, and New and Edit
// open a modal that saves into the rule set's one draft. An assert's form shows only the parameters
// its template reads, and offers the draft's own kinds, roles and edge classes to pick from.

import { createResource, createSignal, For, Show, type JSX } from "solid-js";
import type { MessageInitShape } from "@bufbuild/protobuf";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import type { Assert, AssertSchema, EdgeClass, EdgeClassSchema, GroupKind, GroupKindSchema } from "@panyam/agni-client/gen/agni/v1/config/packs_pb";
import type { Project } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import type { RuleSet } from "@panyam/agni-client/gen/agni/v1/webapi/rulesets_pb";
import { ruleSetAssertClient, ruleSetClient, ruleSetEdgeClassClient, ruleSetGroupKindClient } from "./api.js";
import { ConfirmRemove, EntityModal } from "./entity.jsx";
import { listProjects } from "./librarypanels.jsx";
import { parseSets, setsText } from "./libraryedit.js";
import { commaList, marked } from "./packedit.js";
import { DraftSection, Mark, PackFrame, packPage, PackSource, SectionHead, type PackPage } from "./packpage.jsx";
import { RULE_SETS } from "./keptkinds.js";
import {
  assertSummary,
  edgeClassSummary,
  groupKindSummary,
  PARAM_LABELS,
  partRows,
  RULESET_SECTIONS,
  ruleSetChanges,
  ruleSetOpRow,
  ruleSetSectionOf,
  TEMPLATES,
  type RuleSetSection,
} from "./rulesetedit.js";
import { lastSegment, projectUrl } from "./storepages.js";

type Page = PackPage<RuleSet>;

function RuleSetPage(props: { id: string; section: RuleSetSection }) {
  const page = packPage(RULE_SETS, props.id, (name) => ruleSetClient().getRuleSet({ name }));
  return (
    <PackFrame page={page} sections={RULESET_SECTIONS} changes={ruleSetChanges} current={props.section} render={() => ruleSetClient().renderRuleSet({ name: page.name })}>
      {sectionView(props.section, page)}
    </PackFrame>
  );
}

function sectionView(s: RuleSetSection, page: Page): JSX.Element {
  switch (s) {
    case "asserts":
      return <AssertsSection page={page} />;
    case "edge-classes":
      return <EdgeClassesSection page={page} />;
    case "group-kinds":
      return <GroupKindsSection page={page} />;
    case "draft":
      return (
        <DraftSection
          page={page}
          rowOf={(op) => ruleSetOpRow(op, page.pack()?.config)}
          labelOf={(id) => RULESET_SECTIONS.find((s) => s.id === id)?.label ?? id}
          tryNote="Nothing evaluates edge classes, group kinds or asserts yet, so a try finds no change in a design's read (agni issue 2491)."
        />
      );
    default:
      return <Overview page={page} />;
  }
}

// Overview lists the three kinds of part with what the draft changes, the rule set's file sections,
// the projects that check their designs under it, and its source.
function Overview(props: { page: Page }) {
  const p = props.page;
  const [projects] = createResource(async () => (await listProjects()).filter((pr: Project) => pr.defaultRuleSets.some((r) => r === p.name || r.startsWith(`${p.name}@`))));
  const rs = () => p.pack()!;
  return (
    <>
      <p class="lb-note">The rule set is one versioned unit. Every part's edits go into one draft, Try shows what it changes, and Commit makes it the rule set's next version.</p>
      <table class="lb-artifacts" data-testid="ruleset-overview">
        <thead>
          <tr>
            <th>Part</th>
            <th>Holds</th>
            <th>Draft</th>
          </tr>
        </thead>
        <tbody>
          <For each={partRows(rs().config, p.draft()?.operations ?? [])}>
            {(r) => (
              <tr data-row={r.section}>
                <td>
                  <a href={p.url(r.page)}>{r.section}</a>
                </td>
                <td>{r.holds}</td>
                <td>{r.changes ? <span class="lb-mark">{r.changes === 1 ? "1 change" : `${r.changes} changes`}</span> : ""}</td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <h2>Files</h2>
      <p class="lb-note">These sections are files the rule set keeps. Replace them from a project folder below.</p>
      <table class="lb-artifacts" data-testid="kept-sections">
        <tbody>
          <For each={RULE_SETS.sections(rs())} fallback={<tr><td class="lb-meta">none</td></tr>}>
            {(row) => (
              <tr>
                <th>{row.label}</th>
                <td>{row.value}</td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <h2>Used by</h2>
      <p class="lb-meta" data-testid="ruleset-used-by">
        <Show when={!projects.loading} fallback="…">
          <Show when={projects()?.length} fallback="No project names it among its default rule sets. A check or a report may still name it.">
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
      <PackSource page={p} deleteNote="A project that names it among its default rule sets, or a report, then names a rule set that is gone." />
    </>
  );
}

// draftKey re-reads a section when the draft or the rule set changes.
const draftKey = (p: Page) => [p.draft()?.name ?? "", p.draft()?.operations.length ?? 0, p.pack()?.hash ?? ""] as const;
const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

// RowButtons are a row's Edit and Remove, off on a linked rule set and on a row the draft removes.
function RowButtons(props: { page: Page; mark: string; onEdit: () => void; onRemove: () => void }) {
  return (
    <Show when={props.mark !== "removed in draft"}>
      <button type="button" class="lb-btn" data-action="edit" disabled={!!props.page.readOnly()} title={props.page.readOnly()} onClick={() => props.onEdit()}>
        Edit
      </button>{" "}
      <button type="button" class="lb-btn" data-action="remove" disabled={!!props.page.readOnly()} title={props.page.readOnly()} onClick={() => props.onRemove()}>
        Remove
      </button>
    </Show>
  );
}

// AssertsSection lists the draft's asserts in the rule set's order.
function AssertsSection(props: { page: Page }) {
  const p = props.page;
  const [editing, setEditing] = createSignal<Assert | "new" | null>(null);
  const [removing, setRemoving] = createSignal("");
  const [data] = createResource(
    () => draftKey(p),
    async ([draft]) => {
      const [as, gk, ec] = await Promise.all([
        ruleSetAssertClient().listRuleSetAsserts({ parent: p.name, draft, pageSize: 1000 }),
        ruleSetGroupKindClient().listRuleSetGroupKinds({ parent: p.name, draft, pageSize: 1000 }),
        ruleSetEdgeClassClient().listRuleSetEdgeClasses({ parent: p.name, draft, pageSize: 1000 }),
      ]);
      const base = new Map((p.pack()?.config?.asserts ?? []).map((a) => [a.name, a]));
      return {
        rows: marked(base, as.asserts.flatMap((x) => (x.assertion ? [{ name: x.assertion.name, value: x.assertion }] : [])), same),
        kinds: new Map(gk.groupKinds.flatMap((g) => (g.groupKind ? [[lastSegment(g.name), g.groupKind] as const] : []))),
        classes: ec.edgeClasses.map((e) => lastSegment(e.name)),
      };
    },
  );
  return (
    <>
      <SectionHead
        title="Asserts"
        about="An assert applies a shipped template to every group of a kind, such as pulled-up over i2c. Its form shows only the arguments its template reads."
        action="New assert"
        testid="new-assert"
        off={p.readOnly()}
        onAction={() => setEditing("new")}
      />
      <table class="lb-artifacts" data-testid="asserts-table">
        <thead>
          <tr>
            <th>Assert</th>
            <th>Checks</th>
            <th />
          </tr>
        </thead>
        <tbody>
          <For each={data()?.rows} fallback={<tr><td colspan="3" class="lb-meta">No asserts yet.</td></tr>}>
            {(r) => (
              <tr data-name={r.name} classList={{ "lb-removed": r.mark === "removed in draft" }}>
                <td>
                  {r.name} <Mark mark={r.mark} />
                </td>
                <td class="lb-subject">{assertSummary(r.value)}</td>
                <td class="lb-row-actions">
                  <RowButtons page={p} mark={r.mark} onEdit={() => setEditing(r.value)} onRemove={() => setRemoving(r.name)} />
                </td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <Show when={editing()}>
        {(e) => (
          <AssertModal
            assertion={e() === "new" ? undefined : (e() as Assert)}
            kinds={data()?.kinds ?? new Map()}
            classes={data()?.classes ?? []}
            onClose={() => setEditing(null)}
            onSave={async (id, a) => {
              const c = ruleSetAssertClient();
              if (e() === "new") await c.createRuleSetAssert({ parent: p.name, assertId: id, assertion: { assertion: a }, draft: p.draftName() });
              else await c.updateRuleSetAssert({ assertion: { name: `${p.name}/asserts/${id}`, assertion: a }, updateMask: { paths: ["assertion.template", "assertion.params"] }, draft: p.draftName() });
              await p.reload();
            }}
          />
        )}
      </Show>
      <Show when={removing()}>
        <ConfirmRemove
          what={`assert ${removing()}`}
          note="The removal goes into the draft."
          onClose={() => setRemoving("")}
          onRemove={async () => {
            await ruleSetAssertClient().deleteRuleSetAssert({ name: `${p.name}/asserts/${removing()}`, draft: p.draftName() });
            await p.reload();
          }}
        />
      </Show>
    </>
  );
}

function AssertModal(props: {
  assertion?: Assert;
  kinds: Map<string, GroupKind>;
  classes: string[];
  onClose: () => void;
  onSave: (id: string, a: MessageInitShape<typeof AssertSchema>) => Promise<void>;
}) {
  const a = props.assertion;
  const [name, setName] = createSignal(a?.name ?? "");
  const [template, setTemplate] = createSignal(a?.template || "roles-present");
  const [kind, setKind] = createSignal(a?.params?.kind || [...props.kinds.keys()][0] || "");
  const [roles, setRoles] = createSignal(a?.params?.roles.join(", ") ?? "");
  const [host, setHost] = createSignal(a?.params?.host ?? "");
  const [high, setHigh] = createSignal(a?.params?.high ?? "");
  const [low, setLow] = createSignal(a?.params?.low ?? "");
  const [clamp, setClamp] = createSignal(a?.params?.clamp ?? "");
  const [to, setTo] = createSignal(a?.params?.to ?? "");
  const [count, setCount] = createSignal(String(a?.params?.count ?? 1));
  const takes = (param: string) => (TEMPLATES[template()] ?? []).includes(param as never);
  const kindRoles = () => props.kinds.get(kind())?.roles ?? [];
  const roleSelect = (label: string, field: string, value: () => string, set: (v: string) => void) => (
    <label>
      {label}{" "}
      <select name={field} value={value()} onChange={(e) => set(e.currentTarget.value)}>
        <option value="">choose a role</option>
        <For each={kindRoles()}>{(r) => <option value={r}>{r}</option>}</For>
      </select>
    </label>
  );
  return (
    <EntityModal
      title={a ? `Edit assert ${a.name}` : "New assert"}
      testid="assert-modal"
      saveOff={!name().trim() ? "An assert needs a name." : !kind() ? "Declare a group kind first; every template runs over one." : undefined}
      onClose={props.onClose}
      onSave={async () => {
        await props.onSave(name().trim(), {
          template: template(),
          params: {
            kind: kind(),
            roles: takes("roles") ? commaList(roles()) : [],
            host: takes("host") ? host() : "",
            high: takes("high") ? high() : "",
            low: takes("low") ? low() : "",
            clamp: takes("clamp") ? clamp() : "",
            to: takes("to") ? to() : "",
            count: takes("count") ? Number(count()) || 0 : 0,
          },
        });
        return undefined;
      }}
    >
      <div class="lb-new">
        <label>
          Name <input name="name" value={name()} disabled={!!a} onInput={(e) => setName(e.currentTarget.value)} />
        </label>
        <label>
          Template{" "}
          <select name="template" value={template()} onChange={(e) => setTemplate(e.currentTarget.value)}>
            <For each={Object.keys(TEMPLATES).sort()}>{(t) => <option value={t}>{t}</option>}</For>
          </select>
        </label>
        <label>
          Group kind{" "}
          <select name="kind" value={kind()} onChange={(e) => setKind(e.currentTarget.value)}>
            <For each={[...props.kinds.keys()]}>{(k) => <option value={k}>{k}</option>}</For>
          </select>
        </label>
        <Show when={takes("roles")}>
          <label>
            {PARAM_LABELS.roles} <input name="roles" placeholder={kindRoles().join(", ")} value={roles()} onInput={(e) => setRoles(e.currentTarget.value)} />
          </label>
        </Show>
        <Show when={takes("host")}>{roleSelect(PARAM_LABELS.host, "host", host, setHost)}</Show>
        <Show when={takes("high")}>{roleSelect(PARAM_LABELS.high, "high", high, setHigh)}</Show>
        <Show when={takes("low")}>{roleSelect(PARAM_LABELS.low, "low", low, setLow)}</Show>
        <Show when={takes("clamp")}>
          <label>
            {PARAM_LABELS.clamp}{" "}
            <select name="clamp" value={clamp()} onChange={(e) => setClamp(e.currentTarget.value)}>
              <option value="">choose an edge class</option>
              <For each={props.classes}>{(c) => <option value={c}>{c}</option>}</For>
            </select>
          </label>
        </Show>
        <Show when={takes("to")}>
          <label>
            {PARAM_LABELS.to}{" "}
            <select name="to" value={to()} onChange={(e) => setTo(e.currentTarget.value)}>
              <option value="">choose a group kind</option>
              <For each={[...props.kinds.keys()]}>{(k) => <option value={k}>{k}</option>}</For>
            </select>
          </label>
        </Show>
        <Show when={takes("count")}>
          <label>
            {PARAM_LABELS.count} <input name="count" type="number" min="0" value={count()} onInput={(e) => setCount(e.currentTarget.value)} />
          </label>
        </Show>
        <p class="lb-note">The form shows only the arguments {template()} reads.</p>
      </div>
    </EntityModal>
  );
}

// EdgeClassesSection lists the draft's edge classes, by name.
function EdgeClassesSection(props: { page: Page }) {
  const p = props.page;
  const [editing, setEditing] = createSignal<{ name: string; edge?: EdgeClass } | "new" | null>(null);
  const [removing, setRemoving] = createSignal("");
  const [rows] = createResource(
    () => draftKey(p),
    async ([draft]) => {
      const r = await ruleSetEdgeClassClient().listRuleSetEdgeClasses({ parent: p.name, draft, pageSize: 1000 });
      const base = new Map(Object.entries(p.pack()?.config?.edgeClasses ?? {}));
      return marked(base, r.edgeClasses.flatMap((x) => (x.edgeClass ? [{ name: lastSegment(x.name), value: x.edgeClass }] : [])), same);
    },
  );
  return (
    <>
      <SectionHead
        title="Edge classes"
        about="An edge class says what a path may cross, such as a series resistor or a TVS diode, and where it stops. An assert names one to say how a clamp or a termination is reached."
        action="New edge class"
        testid="new-edge-class"
        off={p.readOnly()}
        onAction={() => setEditing("new")}
      />
      <table class="lb-artifacts" data-testid="edge-classes-table">
        <thead>
          <tr>
            <th>Edge class</th>
            <th>Crosses</th>
            <th />
          </tr>
        </thead>
        <tbody>
          <For each={rows()} fallback={<tr><td colspan="3" class="lb-meta">No edge classes yet.</td></tr>}>
            {(r) => (
              <tr data-name={r.name} classList={{ "lb-removed": r.mark === "removed in draft" }}>
                <td>
                  {r.name} <Mark mark={r.mark} />
                </td>
                <td>{edgeClassSummary(r.value)}</td>
                <td class="lb-row-actions">
                  <RowButtons page={p} mark={r.mark} onEdit={() => setEditing({ name: r.name, edge: r.value })} onRemove={() => setRemoving(r.name)} />
                </td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <Show when={editing()}>
        {(e) => (
          <EdgeClassModal
            current={e() === "new" ? undefined : (e() as { name: string; edge?: EdgeClass })}
            onClose={() => setEditing(null)}
            onSave={async (id, edge) => {
              const c = ruleSetEdgeClassClient();
              if (e() === "new") await c.createRuleSetEdgeClass({ parent: p.name, edgeClassId: id, edgeClass: { edgeClass: edge }, draft: p.draftName() });
              else await c.updateRuleSetEdgeClass({ edgeClass: { name: `${p.name}/edge-classes/${id}`, edgeClass: edge }, draft: p.draftName() });
              await p.reload();
            }}
          />
        )}
      </Show>
      <Show when={removing()}>
        <ConfirmRemove
          what={`edge class ${removing()}`}
          note="An assert that still names it makes the draft refuse the removal."
          onClose={() => setRemoving("")}
          onRemove={async () => {
            await ruleSetEdgeClassClient().deleteRuleSetEdgeClass({ name: `${p.name}/edge-classes/${removing()}`, draft: p.draftName() });
            await p.reload();
          }}
        />
      </Show>
    </>
  );
}

function EdgeClassModal(props: { current?: { name: string; edge?: EdgeClass }; onClose: () => void; onSave: (id: string, e: MessageInitShape<typeof EdgeClassSchema>) => Promise<void> }) {
  const c = props.current;
  const e = c?.edge;
  const [name, setName] = createSignal(c?.name ?? "");
  const [classes, setClasses] = createSignal(e?.part?.class.join(", ") ?? "");
  const [notClasses, setNotClasses] = createSignal(e?.part?.notClass.join(", ") ?? "");
  const [maxPins, setMaxPins] = createSignal(e?.part?.maxConnectedPins ? String(e.part.maxConnectedPins) : "");
  const [properties, setProperties] = createSignal(setsText(e?.part?.properties ?? {}));
  const [throughRails, setThroughRails] = createSignal(e?.throughRails ?? false);
  const [pairedPins, setPairedPins] = createSignal(e?.pairedPins ?? false);
  const [stopAt, setStopAt] = createSignal(setsText(e?.stopAt ?? {}));
  return (
    <EntityModal
      title={c ? `Edit edge class ${c.name}` : "New edge class"}
      testid="edge-class-modal"
      saveOff={name().trim() ? undefined : "An edge class needs a name."}
      onClose={props.onClose}
      onSave={async () => {
        const props_ = parseSets(properties());
        if (props_.error) return `Part properties: ${props_.error}`;
        const stops = parseSets(stopAt());
        if (stops.error) return `Stops at: ${stops.error}`;
        const n = maxPins().trim() === "" ? 0 : Number(maxPins());
        if (!Number.isInteger(n) || n < 0) return "At most is a whole number of pins.";
        await props.onSave(name().trim(), {
          part: { class: commaList(classes()), notClass: commaList(notClasses()), maxConnectedPins: n, properties: props_.sets },
          throughRails: throughRails(),
          pairedPins: pairedPins(),
          stopAt: stops.sets,
        });
        return undefined;
      }}
    >
      <div class="lb-new">
        <label>
          Name <input name="name" value={name()} disabled={!!c} onInput={(ev) => setName(ev.currentTarget.value)} />
        </label>
        <label>
          Part classes <input name="class" placeholder="any of these, such as resistor, ferrite" value={classes()} onInput={(ev) => setClasses(ev.currentTarget.value)} />
        </label>
        <label>
          Not classes <input name="notClass" value={notClasses()} onInput={(ev) => setNotClasses(ev.currentTarget.value)} />
        </label>
        <label>
          At most <input name="maxConnectedPins" placeholder="connected pins, empty for any" value={maxPins()} onInput={(ev) => setMaxPins(ev.currentTarget.value)} />
        </label>
        <label>
          Part properties <textarea name="properties" rows="1" placeholder="one key=value per line" value={properties()} onInput={(ev) => setProperties(ev.currentTarget.value)} />
        </label>
        <label>
          <input type="checkbox" name="throughRails" checked={throughRails()} onChange={(ev) => setThroughRails(ev.currentTarget.checked)} /> Cross rail nets
        </label>
        <label>
          <input type="checkbox" name="pairedPins" checked={pairedPins()} onChange={(ev) => setPairedPins(ev.currentTarget.checked)} /> Cross a part only between paired pins
        </label>
        <label>
          Stops at <textarea name="stopAt" rows="1" placeholder="a net property, such as role=rail" value={stopAt()} onInput={(ev) => setStopAt(ev.currentTarget.value)} />
        </label>
      </div>
    </EntityModal>
  );
}

// GroupKindsSection lists the draft's group kinds, by name.
function GroupKindsSection(props: { page: Page }) {
  const p = props.page;
  const [editing, setEditing] = createSignal<{ name: string; kind?: GroupKind } | "new" | null>(null);
  const [removing, setRemoving] = createSignal("");
  const [rows] = createResource(
    () => draftKey(p),
    async ([draft]) => {
      const r = await ruleSetGroupKindClient().listRuleSetGroupKinds({ parent: p.name, draft, pageSize: 1000 });
      const base = new Map(Object.entries(p.pack()?.config?.groupKinds ?? {}));
      return marked(base, r.groupKinds.flatMap((x) => (x.groupKind ? [{ name: lastSegment(x.name), value: x.groupKind }] : [])), same);
    },
  );
  return (
    <>
      <SectionHead
        title="Group kinds"
        about="A group kind says which property makes a group, such as bus, which property gives each member its role, and the roles a complete group has."
        action="New group kind"
        testid="new-group-kind"
        off={p.readOnly()}
        onAction={() => setEditing("new")}
      />
      <table class="lb-artifacts" data-testid="group-kinds-table">
        <thead>
          <tr>
            <th>Group kind</th>
            <th>Groups by</th>
            <th />
          </tr>
        </thead>
        <tbody>
          <For each={rows()} fallback={<tr><td colspan="3" class="lb-meta">No group kinds yet.</td></tr>}>
            {(r) => (
              <tr data-name={r.name} classList={{ "lb-removed": r.mark === "removed in draft" }}>
                <td>
                  {r.name} <Mark mark={r.mark} />
                </td>
                <td>{groupKindSummary(r.value)}</td>
                <td class="lb-row-actions">
                  <RowButtons page={p} mark={r.mark} onEdit={() => setEditing({ name: r.name, kind: r.value })} onRemove={() => setRemoving(r.name)} />
                </td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
      <Show when={editing()}>
        {(e) => (
          <GroupKindModal
            current={e() === "new" ? undefined : (e() as { name: string; kind?: GroupKind })}
            others={(rows() ?? []).map((r) => r.name).filter((n) => e() === "new" || n !== (e() as { name: string }).name)}
            onClose={() => setEditing(null)}
            onSave={async (id, kind) => {
              const c = ruleSetGroupKindClient();
              if (e() === "new") await c.createRuleSetGroupKind({ parent: p.name, groupKindId: id, groupKind: { groupKind: kind }, draft: p.draftName() });
              else await c.updateRuleSetGroupKind({ groupKind: { name: `${p.name}/group-kinds/${id}`, groupKind: kind }, draft: p.draftName() });
              await p.reload();
            }}
          />
        )}
      </Show>
      <Show when={removing()}>
        <ConfirmRemove
          what={`group kind ${removing()}`}
          note="An assert or another kind's link that still names it makes the draft refuse the removal."
          onClose={() => setRemoving("")}
          onRemove={async () => {
            await ruleSetGroupKindClient().deleteRuleSetGroupKind({ name: `${p.name}/group-kinds/${removing()}`, draft: p.draftName() });
            await p.reload();
          }}
        />
      </Show>
    </>
  );
}

function GroupKindModal(props: { current?: { name: string; kind?: GroupKind }; others: string[]; onClose: () => void; onSave: (id: string, g: MessageInitShape<typeof GroupKindSchema>) => Promise<void> }) {
  const c = props.current;
  const g = c?.kind;
  const [name, setName] = createSignal(c?.name ?? "");
  const [key, setKey] = createSignal(g?.key ?? "");
  const [role, setRole] = createSignal(g?.role ?? "");
  const [roles, setRoles] = createSignal(g?.roles.join(", ") ?? "");
  const [attaches, setAttaches] = createSignal(g?.links?.attaches ?? "");
  const [through, setThrough] = createSignal(g?.links?.through ?? "");
  return (
    <EntityModal
      title={c ? `Edit group kind ${c.name}` : "New group kind"}
      testid="group-kind-modal"
      saveOff={!name().trim() ? "A group kind needs a name." : !key().trim() ? "A group kind needs the property that makes a group." : undefined}
      onClose={props.onClose}
      onSave={async () => {
        await props.onSave(name().trim(), { key: key().trim(), role: role().trim(), roles: commaList(roles()), links: attaches() ? { attaches: attaches(), through: through() } : undefined });
        return undefined;
      }}
    >
      <div class="lb-new">
        <label>
          Name <input name="name" value={name()} disabled={!!c} onInput={(e) => setName(e.currentTarget.value)} />
        </label>
        <label>
          Groups by <input name="key" placeholder="the property that tells groups apart, such as bus" value={key()} onInput={(e) => setKey(e.currentTarget.value)} />
        </label>
        <label>
          Role from <input name="role" placeholder="the property that gives a member its role, such as signal" value={role()} onInput={(e) => setRole(e.currentTarget.value)} />
        </label>
        <label>
          Roles <input name="roles" placeholder="the roles a complete group has, such as scl, sda" value={roles()} onInput={(e) => setRoles(e.currentTarget.value)} />
        </label>
        <label>
          Attaches to{" "}
          <select name="attaches" value={attaches()} onChange={(e) => setAttaches(e.currentTarget.value)}>
            <option value="">no other kind</option>
            <For each={props.others}>{(k) => <option value={k}>{k}</option>}</For>
          </select>
        </label>
        <Show when={attaches()}>
          <label>
            Through the role{" "}
            <select name="through" value={through()} onChange={(e) => setThrough(e.currentTarget.value)}>
              <option value="">choose a role</option>
              <For each={commaList(roles())}>{(r) => <option value={r}>{r}</option>}</For>
            </select>
          </label>
        </Show>
      </div>
    </EntityModal>
  );
}

// ruleSetPageIsland mounts a rule set's page at one of its sections.
export function ruleSetPageIsland(el: HTMLElement, eventBus: EventBus | null, id: string, section: string): SolidIsland {
  return new SolidIsland("ruleset", el, () => <RuleSetPage id={id} section={ruleSetSectionOf(section)} />, eventBus);
}
