// The store's project, library and rule set pages (agni issues 1697, 2451). /projects/ lists the
// projects a server holds and makes one, and /projects/<id> shows a project's designs and its default
// rule sets. /libraries/ and /rulesets/ list each kind and keep one from a dropped project folder, and
// /libraries/<id> and /rulesets/<id> show what one holds and replace it. The designs pages are in
// librarypanels.tsx.

import { createSignal, For, Show } from "solid-js";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import type { Design, Project, Series } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { MountKind, type Mount } from "@panyam/agni-client/gen/agni/v1/webapi/workspace_pb";
import { projectClient, uploadsClient, workspaceClient } from "./api.js";
import { EntityModal, SectionHead } from "./entity.jsx";
import { explain, FilePicker, listAll, listAllSeries, listProjects, StoreNav, when } from "./librarypanels.jsx";
import { designId, libraryUrl, type Picked } from "./libraryupload.js";
import { byRevision } from "./seriespanels.jsx";
import { LIBRARIES, listKept, RULE_SETS, type Kept, type KeptKind } from "./keptkinds.js";
import { designViewUrl, importKept, keptPageOf, keptSourceWords, keptUrl, lastSegment, linkKept, PROJECTS_PREFIX, projectUrl, seriesUrl } from "./storepages.js";


// Projects lists the projects a server holds, one row each with its series and default libraries
// and rule sets. New project opens a modal: a title, the defaults, and the id under More, which the
// server makes from the title when it is left empty (agni issues 2568, 2660).
function Projects() {
  const [projects, setProjects] = createSignal<Project[]>([]);
  const [series, setSeries] = createSignal<Series[]>([]);
  const [status, setStatus] = createSignal("Loading…");
  const [making, setMaking] = createSignal(false);
  void listProjects()
    .then((ps) => {
      setProjects(ps);
      setStatus(ps.length ? "" : "No projects yet. Press New project to make one.");
    })
    .catch((err) => setStatus(explain(err)));
  void listAllSeries("")
    .then(setSeries)
    .catch(() => setSeries([]));
  const seriesOf = (p: Project) => series().filter((x) => x.project === p.name);
  return (
    <div class="lb-library">
      <StoreNav here="projects" />
      <SectionHead
        title="Projects"
        about="A project groups a board's series, and names the libraries and rule sets its designs read under by default."
        action="New project"
        testid="new-project"
        off=""
        onAction={() => setMaking(true)}
      />
      <p class="lb-status" data-testid="projects-status">
        {status()}
      </p>
      <Show when={projects().length}>
        <table class="lb-artifacts" data-testid="projects-table">
          <thead>
            <tr>
              <th>Project</th>
              <th>Title</th>
              <th>Series</th>
              <th>Default libraries</th>
              <th>Default rule sets</th>
            </tr>
          </thead>
          <tbody>
            <For each={projects()}>
              {(p) => (
                <tr data-project={p.name}>
                  <td>
                    <a class="lb-link" href={projectUrl(lastSegment(p.name))}>
                      {lastSegment(p.name)}
                    </a>
                  </td>
                  <td>{p.title}</td>
                  <td>{seriesOf(p).map((x) => x.title || lastSegment(x.name)).join(", ") || <span class="lb-meta">none</span>}</td>
                  <td>{p.defaultLibraries.map(lastSegment).join(", ") || <span class="lb-meta">none</span>}</td>
                  <td>{p.defaultRuleSets.map(lastSegment).join(", ") || <span class="lb-meta">none</span>}</td>
                </tr>
              )}
            </For>
          </tbody>
        </table>
      </Show>
      <Show when={making()}>
        <ProjectModal
          onClose={() => setMaking(false)}
          onSave={async (id, fields) => {
            const p = await projectClient().createProject({ projectId: id, project: fields });
            window.location.assign(projectUrl(lastSegment(p.name)));
          }}
        />
      </Show>
    </div>
  );
}

// ProjectModal makes a project, or edits one when current is given: its title and its default
// libraries and rule sets, each in read order. A new project's id sits under More, and an empty one
// lets the server make it from the title.
function ProjectModal(props: { current?: Project; onClose: () => void; onSave: (id: string, fields: { title: string; defaultLibraries: string[]; defaultRuleSets: string[] }) => Promise<void> }) {
  const c = props.current;
  const [title, setTitle] = createSignal(c?.title ?? "");
  const [libs, setLibs] = createSignal<string[]>(c?.defaultLibraries ?? []);
  const [sets, setSets] = createSignal<string[]>(c?.defaultRuleSets ?? []);
  const [id, setID] = createSignal("");
  const [libraries, setLibraries] = createSignal<Kept[]>([]);
  const [ruleSets, setRuleSets] = createSignal<Kept[]>([]);
  void listKept(LIBRARIES)
    .then(setLibraries)
    .catch(() => setLibraries([]));
  void listKept(RULE_SETS)
    .then(setRuleSets)
    .catch(() => setRuleSets([]));
  return (
    <EntityModal
      title={c ? `Edit project ${lastSegment(c.name)}` : "New project"}
      testid={c ? "edit-project" : "new-project"}
      saveLabel={c ? "Save" : "Create project"}
      saveOff={title().trim() ? undefined : "A project needs a title."}
      onClose={props.onClose}
      onSave={async () => {
        if (id().includes("/")) return "An id has no /. Leave it empty to make one from the title.";
        await props.onSave(id().trim(), { title: title().trim(), defaultLibraries: libs(), defaultRuleSets: sets() });
        return undefined;
      }}
    >
      <div class="lb-new">
        <label>
          Title <input name="title" placeholder="Bring-up bench" value={title()} onInput={(e) => setTitle(e.currentTarget.value)} />
        </label>
        <h3>Default libraries, read in this order</h3>
        <KeptOrder names={libs()} kept={libraries()} testid="project-libraries" attr="data-library" add="Add a library" addTestid="add-library" empty="None. Its designs read under the server's default libraries, if it names any." onChange={setLibs} />
        <h3>Default rule sets, applied in this order</h3>
        <KeptOrder names={sets()} kept={ruleSets()} testid="project-rulesets" attr="data-ruleset" add="Add a rule set" addTestid="add-ruleset" onChange={setSets} />
        <Show when={!c}>
          <details data-testid="new-project-more">
            <summary>More</summary>
            <label>
              Id <input name="id" placeholder="made from the title" value={id()} onInput={(e) => setID(e.currentTarget.value)} />
            </label>
            <p class="lb-note">The project's name, projects/{"{id}"}. Change it only to pick a different one.</p>
          </details>
        </Show>
      </div>
    </EntityModal>
  );
}

// ProjectSeries lists the series a project holds, one row each with its latest revision and how many
// it has, and Rename and Archive (agni issues 2442, 2660). designs are the project's designs. Each
// series opens its latest revision in the viewer, and folds the earlier ones under it (agni issue
// 2568). New series is a modal the page's own button opens.
function ProjectSeries(props: { project: string; designs: Design[]; making: boolean; onMade: () => void; onClose: () => void }) {
  const [series, setSeries] = createSignal<Series[]>([]);
  const [status, setStatus] = createSignal("");
  const [renaming, setRenaming] = createSignal<Series | null>(null);
  const load = async () => setSeries(await listAllSeries(`project = "${props.project}"`, true));
  void load().catch((err) => setStatus(explain(err)));
  const update = (s: Series, patch: { title?: string; archived?: boolean }, path: string) =>
    projectClient()
      .updateSeries({ series: { name: s.name, ...patch }, updateMask: { paths: [path] } })
      .then(load);
  return (
    <>
      <h2>Series</h2>
      <p class="lb-note">A project's designs are the revisions in its series. A design moves with its series.</p>
      <Show when={props.designs.length === 0}>
        <p class="lb-note" data-testid="project-no-designs">
          No designs in this project yet.
        </p>
      </Show>
      <Show when={series().length > 0} fallback={<p class="lb-note">No series in this project yet.</p>}>
        <table class="lb-artifacts" data-testid="project-series">
          <thead>
            <tr>
              <th>Series</th>
              <th>Title</th>
              <th>Latest</th>
              <th>Revisions</th>
              <th />
            </tr>
          </thead>
          <tbody>
            <For each={series()}>
              {(s) => (
                <SeriesRow
                  series={s}
                  designs={byRevision(props.designs.filter((d) => d.series === s.name)).reverse()}
                  onRename={() => setRenaming(s)}
                  onArchive={() => void update(s, { archived: !s.archived }, "archived").catch((err) => setStatus(explain(err)))}
                />
              )}
            </For>
          </tbody>
        </table>
      </Show>
      <p class="lb-status" data-testid="project-series-status">
        {status()}
      </p>
      <Show when={renaming()}>
        {(s) => <RenameSeries series={s()} onClose={() => setRenaming(null)} onSave={(title) => update(s(), { title }, "title")} />}
      </Show>
      <Show when={props.making}>
        <NewSeries
          project={props.project}
          onClose={props.onClose}
          onMade={async (made, upload) => {
            await load();
            props.onMade();
            if (upload) window.location.assign(`${seriesUrl(lastSegment(made.name))}?new=revision`);
          }}
        />
      </Show>
    </>
  );
}

// NewSeries makes a series in a project. First revision says what comes next: Upload files opens the
// new series' page on its New revision modal, and Later leaves it empty for a push to add @1. The id
// sits under More.
function NewSeries(props: { project: string; onClose: () => void; onMade: (s: Series, upload: boolean) => Promise<void> }) {
  const [title, setTitle] = createSignal("");
  const [first, setFirst] = createSignal<"upload" | "later">("upload");
  const [id, setID] = createSignal("");
  return (
    <EntityModal
      title="New series"
      testid="new-series"
      saveLabel="Create series"
      saveOff={title().trim() ? undefined : "A series needs a title."}
      onClose={props.onClose}
      onSave={async () => {
        if (id().includes("/")) return "An id has no /. Leave it empty to make one from the title.";
        const s = await projectClient().createSeries({ seriesId: id().trim(), series: { title: title().trim(), project: props.project } });
        await props.onMade(s, first() === "upload");
        return undefined;
      }}
    >
      <div class="lb-new">
        <label>
          Title <input name="title" placeholder="DV0" value={title()} onInput={(e) => setTitle(e.currentTarget.value)} />
        </label>
        <fieldset class="lb-choices" data-testid="new-series-first">
          <legend>First revision</legend>
          <label>
            <input type="radio" name="first" value="upload" checked={first() === "upload"} onChange={() => setFirst("upload")} /> Upload files: a schematic, board, BOM and companions, uploaded next
          </label>
          <label>
            <input type="radio" name="first" value="later" checked={first() === "later"} onChange={() => setFirst("later")} /> Later: the series starts empty, and a push adds @1
          </label>
        </fieldset>
        <details data-testid="new-series-more">
          <summary>More</summary>
          <label>
            Id <input name="id" placeholder="made from the title" value={id()} onInput={(e) => setID(e.currentTarget.value)} />
          </label>
          <p class="lb-note">The series' name, series/{"{id}"}. Change it only to pick a different one.</p>
        </details>
      </div>
    </EntityModal>
  );
}

// RenameSeries changes a series' title. Its id stays.
export function RenameSeries(props: { series: Series; onClose: () => void; onSave: (title: string) => Promise<unknown> }) {
  const [title, setTitle] = createSignal(props.series.title);
  return (
    <EntityModal
      title={`Rename ${props.series.title || lastSegment(props.series.name)}`}
      testid="series-info"
      saveLabel="Rename"
      saveOff={title().trim() ? undefined : "A series needs a title."}
      onClose={props.onClose}
      onSave={async () => {
        await props.onSave(title().trim());
        return undefined;
      }}
    >
      <div class="lb-new">
        <label>
          Title <input name="title" value={title()} onInput={(e) => setTitle(e.currentTarget.value)} />
        </label>
        <p class="lb-note">The series keeps its name, {props.series.name}, and its revisions keep theirs.</p>
      </div>
    </EntityModal>
  );
}

// SeriesRow is one series on its project's page, with designs newest first. Its latest design opens
// in the viewer from the row, and the earlier ones wait under a closed disclosure.
function SeriesRow(props: { series: Series; designs: Design[]; onRename: () => void; onArchive: () => void }) {
  const s = props.series;
  const latest = () => props.designs[0];
  const open = (d: Design | undefined) => (
    <Show when={d?.entryUri ? d : undefined}>
      {(x) => (
        <a class="lb-open" href={designViewUrl(x().name, [])}>
          Open in viewer
        </a>
      )}
    </Show>
  );
  return (
    <tr class="lb-series-row" data-series={s.name} data-design={latest()?.name}>
      <td>
        <a class="lb-link" href={seriesUrl(lastSegment(s.name))}>
          {lastSegment(s.name)}
        </a>
        <Show when={s.archived}>
          {" "}
          <span class="lb-archived">archived</span>
        </Show>
      </td>
      <td>{s.title}</td>
      <td>
        <Show when={s.latestRevision > 0} fallback={<span class="lb-meta">none yet</span>}>
          <span class="lb-revision">@{s.latestRevision}</span> {open(latest())}
        </Show>
        <Show when={props.designs.length > 1}>
          <details class="lb-older">
            <summary>{`${props.designs.length - 1} earlier revision${props.designs.length > 2 ? "s" : ""}`}</summary>
            <ul class="lb-list">
              <For each={props.designs.slice(1)}>
                {(d) => (
                  <li class="lb-row" data-design={d.name}>
                    <span class="lb-revision">@{d.revision}</span>
                    <a class="lb-link" href={libraryUrl(designId(d.name))}>
                      <span class="lb-label">{d.title || designId(d.name)}</span>
                    </a>
                    <span class="lb-when">{when(d)}</span>
                    {open(d)}
                  </li>
                )}
              </For>
            </ul>
          </details>
        </Show>
      </td>
      <td>{props.designs.length}</td>
      <td class="lb-row-actions">
        <button type="button" class="lb-btn" data-action="rename" onClick={() => props.onRename()}>
          Rename
        </button>{" "}
        <button type="button" class="lb-btn" data-action="archive" onClick={() => props.onArchive()}>
          {s.archived ? "Unarchive" : "Archive"}
        </button>
      </td>
    </tr>
  );
}

// ProjectPage shows one project: its default libraries and rule sets, read-only with Edit project, and
// its series with New series (agni issue 2660).
function ProjectPage(props: { id: string }) {
  const name = `projects/${props.id}`;
  const [project, setProject] = createSignal<Project | null>(null);
  const [designs, setDesigns] = createSignal<Design[]>([]);
  const [status, setStatus] = createSignal("Loading…");
  const [editing, setEditing] = createSignal(false);
  const [making, setMaking] = createSignal(false);
  const load = async () => {
    const p = await projectClient().getProject({ name });
    setProject(p);
    setDesigns((await listAll(`project = "${name}"`)).designs);
    setStatus("");
  };
  void load().catch((err) => setStatus(explain(err)));
  const ordered = (names: string[], testid: string, attr: string, empty: string) => (
    <Show when={names.length} fallback={<p class="lb-note" data-testid={`${testid}-empty`}>{empty}</p>}>
      <ol class="lb-packs" data-testid={testid}>
        <For each={names}>
          {(k) => (
            <li {...{ [attr]: k }}>
              <a href={keptPageOf(k)}>{k}</a>
            </li>
          )}
        </For>
      </ol>
    </Show>
  );
  return (
    <div class="lb-design" data-testid="project-page">
      <StoreNav here="projects" />
      <Show when={project()}>
        {(p) => (
          <>
            <p class="lb-meta">
              <a href={PROJECTS_PREFIX}>Projects</a> /
            </p>
            <div class="lb-head">
              <h2 class="lb-title">{p().title || props.id}</h2>
              <span class="lb-entity-actions">
                <button type="button" class="lb-btn" data-action="edit-project" onClick={() => setEditing(true)}>
                  Edit project
                </button>{" "}
                <button type="button" class="lb-btn lb-view" data-action="new-series" onClick={() => setMaking(true)}>
                  New series
                </button>
              </span>
            </div>
            <p class="lb-meta">{name}</p>
            <h2>Default libraries</h2>
            <p class="lb-note">
              Every design in this project reads under these, in this order, before its own libraries. A library says how to read a design: its symbols, derived relations, BOM mapping and naming lexicon.
            </p>
            {ordered(p().defaultLibraries, "project-libraries", "data-library", "None. This project's designs read under the server's default libraries, if it names any.")}
            <h2>Default rule sets</h2>
            <p class="lb-note">A check of this project's designs applies these first, in this order, after each design's libraries.</p>
            {ordered(p().defaultRuleSets, "project-rulesets", "data-ruleset", "None.")}
            <ProjectSeries project={name} designs={designs()} making={making()} onMade={() => void load()} onClose={() => setMaking(false)} />
            <Show when={editing()}>
              <ProjectModal
                current={p()}
                onClose={() => setEditing(false)}
                onSave={async (_, fields) => {
                  await projectClient().updateProject({ project: { name, ...fields }, updateMask: { paths: ["title", "default_libraries", "default_rule_sets"] } });
                  await load();
                }}
              />
            </Show>
          </>
        )}
      </Show>
      <p class="lb-status" data-testid="project-status">
        {status()}
      </p>
    </div>
  );
}

// KeptOrder is an ordered list of library or rule set names, each with Up and Remove, and a picker
// that adds one the list does not hold yet. attr names the data attribute each row carries its name
// in. onChange gets the whole new list.
function KeptOrder(props: { names: string[]; kept: Kept[]; testid: string; attr: string; add: string; addTestid: string; empty?: string; onChange: (names: string[]) => void }) {
  const unused = () => props.kept.filter((k) => !props.names.includes(k.name));
  return (
    <>
      <Show when={props.names.length === 0 && props.empty}>
        <p class="lb-note" data-testid={`${props.testid}-empty`}>
          {props.empty}
        </p>
      </Show>
      <ol class="lb-packs" data-testid={props.testid}>
        <For each={props.names}>
          {(k, i) => (
            <li {...{ [props.attr]: k }}>
              <a href={keptPageOf(k)}>{k}</a>{" "}
              <Show when={i() > 0}>
                <button type="button" onClick={() => props.onChange(moveUp(props.names, i()))}>
                  Up
                </button>
              </Show>{" "}
              <button type="button" class="lb-delete" onClick={() => props.onChange(props.names.filter((x) => x !== k))}>
                Remove
              </button>
            </li>
          )}
        </For>
      </ol>
      <Show when={unused().length > 0}>
        <AddOne label={props.add} testid={props.addTestid} options={unused().map((k) => ({ value: k.name, label: k.title || lastSegment(k.name) }))} onAdd={(k) => props.onChange([...props.names, k])} />
      </Show>
    </>
  );
}

// moveUp swaps the item at i with the one before it.
export function moveUp(list: string[], i: number): string[] {
  const out = [...list];
  [out[i - 1], out[i]] = [out[i], out[i - 1]];
  return out;
}

// AddOne is a select and a button that adds the chosen option.
function AddOne(props: { label: string; testid: string; options: { value: string; label: string }[]; onAdd: (value: string) => void }) {
  const [chosen, setChosen] = createSignal("");
  return (
    <p class="lb-add" data-testid={props.testid}>
      <select value={chosen()} onChange={(e) => setChosen(e.currentTarget.value)}>
        <option value="">{props.label.toLowerCase()}…</option>
        <For each={props.options}>{(o) => <option value={o.value}>{o.label}</option>}</For>
      </select>{" "}
      <button type="button" disabled={!chosen()} onClick={() => props.onAdd(chosen())}>
        {props.label}
      </button>
    </p>
  );
}

// KeptList lists the libraries or the rule sets a server keeps, with the forms that keep one from a
// project folder or link one from a mount.
function KeptList(props: { kind: KeptKind }) {
  const k = props.kind;
  const [items, setItems] = createSignal<Kept[]>([]);
  const [status, setStatus] = createSignal("Loading…");
  void listKept(k)
    .then((ks) => {
      setItems(ks);
      setStatus(ks.length ? "" : `No ${k.nouns} yet.`);
    })
    .catch((err) => setStatus(explain(err)));
  const open = (x: Kept) => window.location.assign(keptUrl(k, lastSegment(x.name)));
  return (
    <div class="lb-library">
      <StoreNav here={k.list} />
      <p class="lb-tagline">{k.tagline}</p>
      <p class="lb-status" data-testid={`${k.list}-status`}>
        {status()}
      </p>
      <ul class="lb-list">
        <For each={items()}>
          {(x) => (
            <li class="lb-row" data-kept={x.name}>
              <a class="lb-link" href={keptUrl(k, lastSegment(x.name))}>
                <span class="lb-label">{x.title || lastSegment(x.name)}</span>
                <span class="lb-id">{lastSegment(x.name)}</span>
              </a>
              <span class="lb-when">
                {x.files.length} files · {when(x)}
                <Show when={keptSourceWords(x)}> · from {keptSourceWords(x)}</Show>
              </span>
            </li>
          )}
        </For>
      </ul>
      <KeptUpload kind={k} label={`New ${k.noun}`} onDone={open} />
      <KeptLink kind={k} onDone={open} />
    </div>
  );
}

// KeptUpload keeps a library or a rule set from a dropped project folder. A new one asks for no id,
// and the server takes project.yaml's name (agni issue 2568). A replace names the one it replaces.
export function KeptUpload(props: { kind: KeptKind; label: string; id?: string; onDone: (k: Kept) => void }) {
  const [picked, setPicked] = createSignal<Picked | null>(null);
  const [status, setStatus] = createSignal("");
  const [busy, setBusy] = createSignal(false);
  const submit = async () => {
    const files = picked();
    if (!files) return;
    setBusy(true);
    setStatus(`Sending the project's ${props.kind.noun}…`);
    try {
      props.onDone(await importKept(props.kind.calls(), uploadsClient(), { id: props.id ?? "", title: "" }, files));
    } catch (err) {
      setStatus(explain(err));
    } finally {
      setBusy(false);
    }
  };
  return (
    <form
      class="lb-new"
      data-testid="kept-upload"
      onSubmit={(ev) => {
        ev.preventDefault();
        void submit();
      }}
    >
      <h2>{props.label}</h2>
      <FilePicker label="Drop a project folder, with its project.yaml at the top, or" testid="kept-files" onPick={setPicked} />
      <Show when={picked()}>{(p) => <p class="lb-note">{Object.keys(p()).length} files picked; only the ones its {props.kind.noun} sections name are sent</p>}</Show>
      <button type="submit" class="lb-submit" disabled={busy() || !picked()}>
        Keep the {props.kind.noun}
      </button>
      <p class="lb-status" data-testid="kept-upload-status">
        {status()}
      </p>
    </form>
  );
}

// KeptLink reads a library or a rule set from a project folder in a mount, at a ref, and follows the
// ref when it names a branch or nothing (agni issue 1801). It names the mount, the folder holding
// project.yaml, and the ref, as `agni rulesets link` takes them. It asks for no id, and the server
// takes project.yaml's name (agni issue 2568).
function KeptLink(props: { kind: KeptKind; onDone: (k: Kept) => void }) {
  const [mounts, setMounts] = createSignal<Mount[]>([]);
  const [mount, setMount] = createSignal("");
  const [path, setPath] = createSignal("");
  const [ref, setRef] = createSignal("");
  const [status, setStatus] = createSignal("");
  const [busy, setBusy] = createSignal(false);
  void workspaceClient()
    .listMounts({})
    .then((r) => setMounts(r.mounts.filter((m) => !m.sourceHidden && m.kind !== MountKind.UPLOADS)))
    .catch((err) => setStatus(explain(err)));
  const choose = (name: string) => {
    setMount(name);
    // A mount over a repo starts from its own ref unless the person names another.
    setRef(mounts().find((m) => m.name === name)?.ref ?? "");
  };
  const submit = async () => {
    setBusy(true);
    setStatus(`Reading the project's ${props.kind.noun}…`);
    try {
      props.onDone(await linkKept(props.kind.calls(), { id: "", mount: mount(), path: path(), ref: ref() }));
    } catch (err) {
      setStatus(explain(err));
    } finally {
      setBusy(false);
    }
  };
  return (
    <form
      class="lb-new"
      data-testid="kept-link"
      onSubmit={(ev) => {
        ev.preventDefault();
        void submit();
      }}
    >
      <h2>Link a {props.kind.noun} from a mount</h2>
      <p class="lb-note">The server reads the folder's project.yaml. A branch, or no ref, is followed, so a push moves the {props.kind.noun}. A tag or commit pins it.</p>
      <label>
        Mount{" "}
        <select name="mount" value={mount()} onChange={(e) => choose(e.currentTarget.value)}>
          <option value="">choose a mount</option>
          <For each={mounts()}>{(m) => <option value={m.name}>{m.source ? `${m.name} (${m.source.replace(/^github:\/\//, "")})` : m.name}</option>}</For>
        </select>
      </label>
      <label>
        Folder <input name="path" placeholder="the mount's root" value={path()} onInput={(e) => setPath(e.currentTarget.value)} />
      </label>
      <label>
        Ref <input name="ref" placeholder="the mount's branch" value={ref()} onInput={(e) => setRef(e.currentTarget.value)} />
      </label>
      <button type="submit" class="lb-submit" disabled={busy() || !mount()}>
        Link the {props.kind.noun}
      </button>
      <p class="lb-status" data-testid="kept-link-status">
        {status()}
      </p>
    </form>
  );
}

// projectsIsland, projectIsland and keptListIsland mount the store's pages beyond designs. A
// library's and a rule set's own page is librarypage.tsx and rulesetpage.tsx.
export function projectsIsland(el: HTMLElement, eventBus: EventBus | null): SolidIsland {
  return new SolidIsland("projects", el, () => <Projects />, eventBus);
}

export function projectIsland(el: HTMLElement, eventBus: EventBus | null, id: string): SolidIsland {
  return new SolidIsland("project", el, () => <ProjectPage id={id} />, eventBus);
}

// keptListIsland mounts the list of libraries or of rule sets.
export function keptListIsland(el: HTMLElement, eventBus: EventBus | null, kind: KeptKind): SolidIsland {
  return new SolidIsland(kind.list, el, () => <KeptList kind={kind} />, eventBus);
}

export { LIBRARIES, RULE_SETS };
