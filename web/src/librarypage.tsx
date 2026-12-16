// A library's page (agni issues 2638, 2646, the views #2651 approved). A team keeps a library on the
// server and edits it here. The library is one versioned unit, so every section's edit goes into one
// draft of it: the bar under the section menu says what the draft holds, tries it on every design
// that reads under the library, and commits it as the library's next version. Each section is a
// read-only table, and New and Edit open a modal that saves into the draft. A linked library's
// sections are read-only, since a sync would overwrite an edit made here.

import { createResource, For, Show, type JSX } from "solid-js";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import type { Library } from "@panyam/agni-client/gen/agni/v1/webapi/libraries_pb";
import type { Project } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { libraryClient } from "./api.js";
import { listProjects } from "./librarypanels.jsx";
import { changesBySection, overviewRows, sectionOf, SECTIONS, type Section } from "./libraryedit.js";
import { PackFrame, packPage, PackSource, type PackPage } from "./packpage.jsx";
import { LIBRARIES } from "./keptkinds.js";
import { lastSegment, librarySectionUrl, projectUrl } from "./storepages.js";

type Page = PackPage<Library>;

function LibraryPage(props: { id: string; section: Section }) {
  const page = packPage(LIBRARIES, props.id, (name) => libraryClient().getLibrary({ name }));
  return (
    <PackFrame page={page} sections={SECTIONS} changes={changesBySection} current={props.section} render={() => libraryClient().renderLibrary({ name: page.name })}>
      {sectionView(props.section, page)}
    </PackFrame>
  );
}

function sectionView(_s: Section, page: Page): JSX.Element {
  return <Overview page={page} />;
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

// libraryPageIsland mounts a library's page at one of its sections.
export function libraryPageIsland(el: HTMLElement, eventBus: EventBus | null, id: string, section: string): SolidIsland {
  return new SolidIsland("library", el, () => <LibraryPage id={id} section={sectionOf(section)} />, eventBus);
}
