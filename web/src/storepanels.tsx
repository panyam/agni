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
import { DesignList, explain, FilePicker, listAll, listAllSeries, listProjects, StoreNav, when } from "./librarypanels.jsx";
import { designId, type Picked } from "./libraryupload.js";
import { LIBRARIES, listKept, RULE_SETS, type Kept, type KeptKind } from "./keptkinds.js";
import { importKept, keptPageOf, keptSourceWords, keptUrl, lastSegment, linkKept, projectUrl, seriesUrl } from "./storepages.js";


// Projects lists the projects a server holds, with the form to make one.
function Projects() {
  const [projects, setProjects] = createSignal<Project[]>([]);
  const [status, setStatus] = createSignal("Loading…");
  const [id, setId] = createSignal("");
  const [title, setTitle] = createSignal("");
  void listProjects()
    .then((ps) => {
      setProjects(ps);
      setStatus(ps.length ? "" : "No projects yet.");
    })
    .catch((err) => setStatus(explain(err)));
  const make = async () => {
    try {
      const p = await projectClient().createProject({ projectId: id(), project: { title: title() } });
      window.location.assign(projectUrl(lastSegment(p.name)));
    } catch (err) {
      setStatus(explain(err));
    }
  };
  return (
    <div class="lb-library">
      <StoreNav here="projects" />
      <p class="lb-tagline">A project lists designs and the rule sets a check of them applies first. A design can be in several projects.</p>
      <p class="lb-status" data-testid="projects-status">
        {status()}
      </p>
      <ul class="lb-list">
        <For each={projects()}>
          {(p) => (
            <li class="lb-row" data-project={p.name}>
              <a class="lb-link" href={projectUrl(lastSegment(p.name))}>
                <span class="lb-label">{p.title || lastSegment(p.name)}</span>
                <span class="lb-id">{lastSegment(p.name)}</span>
              </a>
              <span class="lb-when">
                {p.designs.length} designs
                <Show when={p.defaultRuleSets.length}> · rule sets {p.defaultRuleSets.map(lastSegment).join(", ")}</Show>
              </span>
            </li>
          )}
        </For>
      </ul>
      <form
        class="lb-new"
        data-testid="new-project"
        onSubmit={(ev) => {
          ev.preventDefault();
          void make();
        }}
      >
        <h2>New project</h2>
        <label>
          Id <input name="id" pattern="[a-z0-9][a-z0-9._\-]*" placeholder="empty for one the server picks" value={id()} onInput={(e) => setId(e.currentTarget.value)} />
        </label>
        <label>
          Title <input name="title" placeholder="Bring-up bench" value={title()} onInput={(e) => setTitle(e.currentTarget.value)} />
        </label>
        <button type="submit" class="lb-submit" disabled={!id() && !title().trim()}>
          Create
        </button>
      </form>
    </div>
  );
}

// ProjectSeries lists the series a project holds, each with its title and latest revision, and makes
// one (agni issue 2442).
function ProjectSeries(props: { project: string }) {
  const [series, setSeries] = createSignal<Series[]>([]);
  const [title, setTitle] = createSignal("");
  const [status, setStatus] = createSignal("");
  const load = async () => setSeries(await listAllSeries(`project = "${props.project}"`));
  void load().catch((err) => setStatus(explain(err)));
  const make = () => {
    setStatus("Making the series…");
    void projectClient()
      .createSeries({ series: { title: title(), project: props.project } })
      .then(() => {
        setTitle("");
        setStatus("");
        return load();
      })
      .catch((err) => setStatus(explain(err)));
  };
  return (
    <>
      <h2>Series</h2>
      <Show when={series().length > 0} fallback={<p class="lb-note">No series in this project yet.</p>}>
        <ul class="lb-list" data-testid="project-series">
          <For each={series()}>
            {(s) => (
              <li class="lb-row" data-series={s.name}>
                <a class="lb-link" href={seriesUrl(lastSegment(s.name))}>
                  <span class="lb-label">{s.title || lastSegment(s.name)}</span>
                  <span class="lb-id">{lastSegment(s.name)}</span>
                </a>
                <Show when={s.latestRevision > 0}>
                  <span class="lb-revision">@{s.latestRevision}</span>
                </Show>
              </li>
            )}
          </For>
        </ul>
      </Show>
      <form
        class="lb-add"
        data-testid="new-series"
        onSubmit={(e) => {
          e.preventDefault();
          make();
        }}
      >
        <input name="title" placeholder="DV0" value={title()} onInput={(e) => setTitle(e.currentTarget.value)} />
        <button type="submit" disabled={!title().trim()}>
          New series
        </button>
        <span class="lb-note">{status()}</span>
      </form>
    </>
  );
}

// ProjectPage shows one project: its series, its designs, in the design list's form, and its
// default rule sets.
function ProjectPage(props: { id: string }) {
  const name = `projects/${props.id}`;
  const [project, setProject] = createSignal<Project | null>(null);
  const [designs, setDesigns] = createSignal<Design[]>([]);
  const [all, setAll] = createSignal<Design[]>([]);
  const [packs, setPacks] = createSignal<Kept[]>([]);
  const [status, setStatus] = createSignal("Loading…");
  const load = async () => {
    const p = await projectClient().getProject({ name });
    setProject(p);
    setDesigns((await listAll(`project = "${name}"`)).designs);
    setStatus("");
  };
  void load().catch((err) => setStatus(explain(err)));
  void listAll()
    .then((r) => setAll(r.designs))
    .catch(() => setAll([]));
  void listKept(RULE_SETS)
    .then(setPacks)
    .catch(() => setPacks([]));
  const update = (patch: { designs?: string[]; defaultRuleSets?: string[] }, paths: string[]) => {
    setStatus("Saving…");
    void projectClient()
      .updateProject({ project: { name, ...patch }, updateMask: { paths } })
      .then(load)
      .catch((err) => setStatus(explain(err)));
  };
  const setDesignList = (names: string[]) => update({ designs: names }, ["designs"]);
  const setPackList = (names: string[]) => update({ defaultRuleSets: names }, ["default_rule_sets"]);
  const outside = () => all().filter((d) => !project()?.designs.includes(d.name));
  const unused = () => packs().filter((k) => !project()?.defaultRuleSets.includes(k.name));
  return (
    <div class="lb-design" data-testid="project-page">
      <StoreNav here="projects" />
      <Show when={project()}>
        {(p) => (
          <>
            <h2 class="lb-title">{p().title || props.id}</h2>
            <p class="lb-meta">{name}</p>
            <ProjectSeries project={name} />
            <h2>Default rule sets</h2>
            <p class="lb-note">A check of this project's designs applies these first, in this order, after each design's libraries.</p>
            <ol class="lb-packs" data-testid="project-rulesets">
              <For each={p().defaultRuleSets}>
                {(k, i) => (
                  <li data-ruleset={k}>
                    <a href={keptPageOf(k)}>{k}</a>{" "}
                    <Show when={i() > 0}>
                      <button type="button" onClick={() => setPackList(moveUp(p().defaultRuleSets, i()))}>
                        Up
                      </button>
                    </Show>{" "}
                    <button type="button" class="lb-delete" onClick={() => setPackList(p().defaultRuleSets.filter((x) => x !== k))}>
                      Remove
                    </button>
                  </li>
                )}
              </For>
            </ol>
            <Show when={unused().length > 0}>
              <AddOne label="Add a rule set" testid="add-ruleset" options={unused().map((k) => ({ value: k.name, label: k.title || lastSegment(k.name) }))} onAdd={(k) => setPackList([...p().defaultRuleSets, k])} />
            </Show>
            <h2>Designs</h2>
            <Show when={designs().length > 0} fallback={<p class="lb-note">No designs in this project yet.</p>}>
              <DesignList
                designs={designs()}
                action={(d) => (
                  <button type="button" class="lb-delete" onClick={() => setDesignList(p().designs.filter((n) => n !== d.name))}>
                    Remove
                  </button>
                )}
              />
            </Show>
            <Show when={outside().length > 0}>
              <AddOne label="Add a design" testid="add-design" options={outside().map((d) => ({ value: d.name, label: d.title || designId(d.name) }))} onAdd={(d) => setDesignList([...p().designs, d])} />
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

// KeptUpload keeps a library or a rule set from a dropped project folder. With no id, the project's
// name is the id.
function KeptUpload(props: { kind: KeptKind; label: string; id?: string; onDone: (k: Kept) => void }) {
  const [id, setId] = createSignal(props.id ?? "");
  const [picked, setPicked] = createSignal<Picked | null>(null);
  const [status, setStatus] = createSignal("");
  const [busy, setBusy] = createSignal(false);
  const submit = async () => {
    const files = picked();
    if (!files) return;
    setBusy(true);
    setStatus(`Sending the project's ${props.kind.noun}…`);
    try {
      props.onDone(await importKept(props.kind.calls(), uploadsClient(), { id: id(), title: "" }, files));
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
      <Show when={props.id === undefined}>
        <label>
          Id <input name="id" pattern="[a-z0-9][a-z0-9._\-]*" placeholder="the project's name" value={id()} onInput={(e) => setId(e.currentTarget.value)} />
        </label>
      </Show>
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
// project.yaml, and the ref, as `agni rulesets link` takes them.
function KeptLink(props: { kind: KeptKind; onDone: (k: Kept) => void }) {
  const [mounts, setMounts] = createSignal<Mount[]>([]);
  const [id, setId] = createSignal("");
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
      props.onDone(await linkKept(props.kind.calls(), { id: id(), mount: mount(), path: path(), ref: ref() }));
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
        Id <input name="id" pattern="[a-z0-9][a-z0-9._\-]*" placeholder="the project's name" value={id()} onInput={(e) => setId(e.currentTarget.value)} />
      </label>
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

// KeptPage shows what one library or rule set holds, and replaces or deletes it.
function KeptPage(props: { kind: KeptKind; id: string }) {
  const k = props.kind;
  const name = k.prefix + props.id;
  const calls = k.calls();
  const [kept, setKept] = createSignal<Kept | null>(null);
  const [status, setStatus] = createSignal("Loading…");
  void calls
    .get(name)
    .then((x) => {
      setKept(x);
      setStatus("");
    })
    .catch((err) => setStatus(explain(err)));
  return (
    <div class="lb-design" data-testid="kept-page">
      <StoreNav here={k.list} />
      <Show when={kept()}>
        {(x) => (
          <>
            <h2 class="lb-title">{x().title || props.id}</h2>
            <p class="lb-meta">
              {name} · {x().hash.slice(0, 19)}… · updated {when(x())}
            </p>
            <Show when={keptSourceWords(x())}>
              <p class="lb-meta" data-testid="kept-source">
                From {keptSourceWords(x())}{" "}
                <Show when={x().source?.follow}>
                  <button
                    type="button"
                    onClick={() =>
                      void calls
                        .sync(name)
                        .then((r) => {
                          if (r.kept) setKept(r.kept);
                          setStatus(r.changed ? `Moved to ${r.toVersion.slice(0, 12)}.` : "Already at the source's version.");
                        })
                        .catch((err) => setStatus(explain(err)))
                    }
                  >
                    Sync
                  </button>{" "}
                </Show>
                <button
                  type="button"
                  onClick={() =>
                    void calls
                      .unlink(name)
                      .then((next) => {
                        setKept(next);
                        setStatus(`Unlinked. The ${k.noun} keeps what it holds, and no push moves it.`);
                      })
                      .catch((err) => setStatus(explain(err)))
                  }
                >
                  Unlink
                </button>
              </p>
            </Show>
            <table class="lb-artifacts" data-testid="kept-sections">
              <tbody>
                <For each={k.sections(x())}>
                  {(row) => (
                    <tr>
                      <th>{row.label}</th>
                      <td>{row.value}</td>
                    </tr>
                  )}
                </For>
              </tbody>
            </table>
            <details>
              <summary>{x().files.length} files</summary>
              <ul class="lb-files">
                <For each={x().files}>{(f) => <li>{f.path}</li>}</For>
              </ul>
            </details>
            <Show when={!keptSourceWords(x())}>
              <KeptUpload
                kind={k}
                label="Replace from a project folder"
                id={props.id}
                onDone={(next) => {
                  setKept(next);
                  setStatus("Replaced.");
                }}
              />
            </Show>
            <button
              type="button"
              class="lb-delete"
              onClick={() =>
                void calls
                  .remove(name)
                  .then(() => window.location.assign(k.page))
                  .catch((err) => setStatus(explain(err)))
              }
            >
              Delete {k.noun}
            </button>
          </>
        )}
      </Show>
      <p class="lb-status" data-testid="kept-status">
        {status()}
      </p>
    </div>
  );
}

// projectsIsland, projectIsland, keptListIsland and keptIsland mount the store's pages beyond
// designs.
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

// keptIsland mounts one library's or one rule set's page.
export function keptIsland(el: HTMLElement, eventBus: EventBus | null, kind: KeptKind, id: string): SolidIsland {
  return new SolidIsland(kind.one, el, () => <KeptPage kind={kind} id={id} />, eventBus);
}

export { LIBRARIES, RULE_SETS };
