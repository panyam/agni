// The New modals of the kinds a list page makes on the server rather than from a project folder
// (agni issue 2683). A symbol pack starts empty or on a mount folder, and a module starts from its
// path and text. Each one's id sits under More, and an empty id lets the server make one, from a
// pack's title or a module's path.

import { createSignal, type JSX } from "solid-js";
import { moduleClient, symbolPackClient } from "./api.js";
import { EntityModal } from "./entity.jsx";

// NewKeptProps is what KeptList hands a New modal: how to close it, and where to go once it made one.
export interface NewKeptProps {
  onClose: () => void;
  onDone: (name: string) => void;
}

// MoreId is the id field under More, which a person changes only to pick a different one.
function MoreId(props: { id: string; setID: (s: string) => void; from: string; name: string; testid: string }): JSX.Element {
  return (
    <details data-testid={props.testid}>
      <summary>More</summary>
      <label>
        Id <input name="id" placeholder={`made from the ${props.from}`} value={props.id} onInput={(e) => props.setID(e.currentTarget.value)} />
      </label>
      <p class="lb-note">The {props.name}'s name. Change it only to pick a different one.</p>
    </details>
  );
}

const noSlash = "An id has no /. Leave it empty to make one.";

// NewSymbolPack makes a pack with its own files, empty until its page adds symbols, or one on a
// mount folder.
export function NewSymbolPack(props: NewKeptProps) {
  const [title, setTitle] = createSignal("");
  const [folder, setFolder] = createSignal("");
  const [id, setID] = createSignal("");
  return (
    <EntityModal
      title="New symbol pack"
      testid="new-symbolPack"
      saveLabel="Create symbol pack"
      saveOff={title().trim() ? undefined : "A symbol pack needs a title."}
      onClose={props.onClose}
      onSave={async () => {
        if (id().includes("/")) return noSlash;
        const p = await symbolPackClient().createSymbolPack({ symbolPackId: id().trim(), symbolPack: { title: title().trim(), config: { folder: folder().trim() } } });
        props.onDone(p.name);
        return undefined;
      }}
    >
      <div class="lb-new">
        <label>
          Title <input name="title" placeholder="Lab symbols" value={title()} onInput={(e) => setTitle(e.currentTarget.value)} />
        </label>
        <label>
          Folder <input name="folder" placeholder="empty for the pack's own files" value={folder()} onInput={(e) => setFolder(e.currentTarget.value)} />
        </label>
        <p class="lb-note">A pack of its own files starts empty, and its page adds symbols. A mount folder, such as mount://kicad/symbols, answers with the folder's files.</p>
        <MoreId id={id()} setID={setID} from="title" name="symbol pack" testid="new-symbolPack-more" />
      </div>
    </EntityModal>
  );
}

// NewModule makes a module from its path and text. The server refuses text that does not parse,
// naming the clause, and the modal stays open to fix it.
export function NewModule(props: NewKeptProps) {
  const [title, setTitle] = createSignal("");
  const [path, setPath] = createSignal("");
  const [text, setText] = createSignal("");
  const [id, setID] = createSignal("");
  return (
    <EntityModal
      title="New module"
      testid="new-module"
      saveLabel="Create module"
      saveOff={path().trim() ? undefined : "A module needs a path."}
      onClose={props.onClose}
      onSave={async () => {
        if (id().includes("/")) return noSlash;
        const m = await moduleClient().createModule({ moduleId: id().trim(), module: { title: title().trim(), config: { path: path().trim(), text: text() } } });
        props.onDone(m.name);
        return undefined;
      }}
    >
      <div class="lb-new">
        <label>
          Title <input name="title" placeholder="House relations" value={title()} onInput={(e) => setTitle(e.currentTarget.value)} />
        </label>
        <label>
          Path <input name="path" placeholder="house" value={path()} onInput={(e) => setPath(e.currentTarget.value)} />
        </label>
        <label>
          Text <textarea name="text" rows="10" spellcheck={false} value={text()} onInput={(e) => setText(e.currentTarget.value)} />
        </label>
        <MoreId id={id()} setID={setID} from="path" name="module" testid="new-module-more" />
      </div>
    </EntityModal>
  );
}
