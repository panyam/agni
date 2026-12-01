// "Publish here" on a mounted folder the person may write to (agni issue 2006). They drop a folder,
// see which files it adds and which it replaces, and confirm. The steps live in publish.ts.
import { createSignal, Show } from "solid-js";
import { workspaceClient, uploadsClient } from "./api.js";
import { explain, FilePicker } from "./librarypanels.jsx";
import type { Picked } from "./libraryupload.js";
import { changedSince, planPublish, sendPublish, tooLarge, type PublishPlan } from "./publish.js";

// shownPaths lists up to max paths, and says how many more there are.
function shownPaths(paths: string[], max = 8): string {
  if (paths.length <= max) return paths.join(", ");
  return `${paths.slice(0, max).join(", ")} and ${paths.length - max} more`;
}

export function PublishHere(props: { mount: string; path: string; onPublished: (note: string) => void }) {
  const [picked, setPicked] = createSignal<Picked | null>(null);
  const [plan, setPlan] = createSignal<PublishPlan | null>(null);
  const [message, setMessage] = createSignal("");
  const [status, setStatus] = createSignal("");
  const [busy, setBusy] = createSignal(false);
  const review = async (files: Picked, note = "") => {
    setPicked(files);
    setPlan(null);
    setStatus("Looking at what is there…");
    try {
      setPlan(await planPublish(workspaceClient(), props.mount, props.path, files));
      setStatus(note);
    } catch (err) {
      setStatus(explain(err));
    }
  };
  const publish = async () => {
    const p = plan();
    if (!p) return;
    setBusy(true);
    setStatus("Publishing…");
    try {
      const r = await sendPublish(workspaceClient(), uploadsClient(), p, message());
      setPlan(null);
      setPicked(null);
      setMessage("");
      const moved = r.designs.length ? ` Moved ${r.designs.map((d) => d.replace(/^designs\//, "")).join(", ")}.` : "";
      props.onPublished(`Published ${r.written.length} files.${moved}`);
    } catch (err) {
      const files = picked();
      if (changedSince(err) && files) {
        // Someone wrote here since the review. Nothing was written, so read the folder again and
        // let the person look before they publish.
        await review(files, "Some of these files changed since you looked, and nothing was published. Check the list again.");
      } else {
        setStatus(explain(err));
      }
    } finally {
      setBusy(false);
    }
  };
  const cancel = () => {
    setPlan(null);
    setPicked(null);
    setStatus("");
  };
  return (
    <div class="br-publish" data-testid="publish-here">
      <h3>Publish here</h3>
      <Show
        when={plan()}
        fallback={<FilePicker label={`Drop a folder to publish into ${props.mount}/${props.path}, or`} testid="publish-files" onPick={(f) => void review(f)} />}
      >
        {(p) => (
          <div data-testid="publish-review">
            <Show when={p().adds.length > 0}>
              <p data-testid="publish-adds">
                Adds {p().adds.length}: <span class="br-folder-name">{shownPaths(p().adds)}</span>
              </p>
            </Show>
            <Show when={p().replaces.length > 0}>
              <p class="br-publish-replaces" data-testid="publish-replaces">
                Replaces {p().replaces.length}: <span class="br-folder-name">{shownPaths(p().replaces)}</span>
              </p>
            </Show>
            <Show when={tooLarge(p())}>{(why) => <p class="br-folder-note error">{why()}</p>}</Show>
            <p>
              <label>
                Message <input name="message" value={message()} onInput={(e) => setMessage(e.currentTarget.value)} placeholder="What changed" />
              </label>
            </p>
            <p>
              <button type="button" class="br-open" data-testid="publish-send" disabled={busy() || tooLarge(p()) !== ""} onClick={() => void publish()}>
                {p().replaces.length ? `Publish, replacing ${p().replaces.length}` : "Publish"}
              </button>{" "}
              <button type="button" class="lb-pick" disabled={busy()} onClick={cancel}>
                Cancel
              </button>
            </p>
          </div>
        )}
      </Show>
      <p class="br-folder-note" data-testid="publish-status">
        {status()}
      </p>
    </div>
  );
}
