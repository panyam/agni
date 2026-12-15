// The library page's import form (agni issue 2036). A person names a GitHub repo and a ref, and the
// server copies that commit into a design everyone on the server can open. When the
// server holds no GitHub connection of theirs that reads the repo, it answers with where to connect
// one. The form opens that page in a window of its own, waits for it to say GitHub is connected, and
// asks again once.

import { createSignal } from "solid-js";
import { Code, ConnectError } from "@connectrpc/connect";
import { ConnectGitHubSchema, AddOutcome, type ImportDesignResponse } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import { designClient } from "./api.js";
import { repoName } from "./mountform.js";

// ImportRequest is what the form sends, as ImportDesignRequest names it.
export interface ImportRequest {
  designId: string;
  source: string;
  ref: string;
  folder: string;
}

// ImportClient is the part of DesignService an import calls.
export interface ImportClient {
  importDesign(req: ImportRequest): Promise<ImportDesignResponse>;
}

// connectUrl is the page where the server says to connect GitHub, from a FAILED_PRECONDITION's
// ConnectGitHub detail, or "" when err carries none or the server has no GitHub App.
export function connectUrl(err: unknown): string {
  const ce = ConnectError.from(err);
  if (ce.code !== Code.FailedPrecondition) return "";
  return ce.findDetails(ConnectGitHubSchema)[0]?.url ?? "";
}

// importWithConnect imports req. When the server answers that the caller needs a GitHub connection,
// it waits on connect with the page to make one, and imports again once. A second refusal, or any
// other error, is the caller's to show.
export async function importWithConnect(c: ImportClient, req: ImportRequest, connect: (url: string) => Promise<void>): Promise<ImportDesignResponse> {
  try {
    return await c.importDesign(req);
  } catch (err) {
    const url = connectUrl(err);
    if (!url) throw err;
    await connect(url);
    return c.importDesign(req);
  }
}

// CONNECTED is the message the connect page posts to the window that opened it.
export const CONNECTED = "github-connected";

// connectInWindow opens url in a window of its own, with next naming this page, and resolves once
// the page there posts CONNECTED from this server's origin. It rejects when the window is closed
// first, or a browser blocked it.
export function connectInWindow(url: string): Promise<void> {
  const w = window.open(`${url}?next=${encodeURIComponent(window.location.pathname)}`, "agni-connect-github", "popup,width=720,height=720");
  if (!w) return Promise.reject(new Error("The browser blocked the window that connects GitHub. Allow pop-ups for this page and import again."));
  return new Promise((resolve, reject) => {
    const done = (): void => {
      window.removeEventListener("message", onMessage);
      clearInterval(poll);
    };
    const onMessage = (e: MessageEvent): void => {
      if (e.origin !== window.location.origin || (e.data as { agni?: string } | null)?.agni !== CONNECTED) return;
      done();
      resolve();
    };
    const poll = setInterval(() => {
      if (!w.closed) return;
      done();
      reject(new Error("The window closed before GitHub was connected."));
    }, 500);
    window.addEventListener("message", onMessage);
  });
}

// outcomeWords says what an import did to the design.
export function outcomeWords(r: ImportDesignResponse): string {
  const commit = r.revision?.imports[0]?.commit.slice(0, 12) ?? "";
  switch (r.outcome) {
    case AddOutcome.ADDED:
      return `Imported at ${commit}.`;
    case AddOutcome.UPDATED:
      return `Imported at ${commit}, as a new revision.`;
    default:
      return `The design already holds these files, at ${commit}.`;
  }
}

// importDesignId names an imported design from its repo and folder, in the server's id pattern: the
// repo's name, then the folder's last segment. The form asks for no id (agni issue 2568), and an
// import of the same repo and folder again adds a revision to the same design.
export function importDesignId(repo: string, folder: string): string {
  const slug = (s: string) =>
    s
      .toLowerCase()
      .replace(/[^a-z0-9._-]+/g, "-")
      .replace(/^[._-]+|[._-]+$/g, "");
  const name = slug((repo.split("/").pop() ?? "").replace(/\.git$/i, ""));
  const leaf = slug(folder.split("/").filter(Boolean).pop() ?? "");
  return [name, leaf].filter(Boolean).join("-") || "design";
}

// ImportFromGitHub is the form. onDone gets the design's id once an import is kept.
export function ImportFromGitHub(props: { onDone: (id: string) => void }) {
  const [busy, setBusy] = createSignal(false);
  const [status, setStatus] = createSignal("");
  const submit = async (e: SubmitEvent): Promise<void> => {
    e.preventDefault();
    const form = e.currentTarget as HTMLFormElement;
    const field = (n: string) => ((form.elements.namedItem(n) as HTMLInputElement | null)?.value ?? "").trim();
    const source = repoName(field("repo"));
    const req = { designId: importDesignId(source, field("folder")), source, ref: field("ref"), folder: field("folder") };
    setBusy(true);
    setStatus(`Reading ${req.source}…`);
    try {
      const r = await importWithConnect(designClient(), req, (url) => {
        setStatus("Connect GitHub in the window that opened, and the import carries on.");
        return connectInWindow(url);
      });
      setStatus(outcomeWords(r));
      props.onDone(req.designId);
    } catch (err) {
      setStatus(err instanceof ConnectError ? err.rawMessage : String(err instanceof Error ? err.message : err));
    } finally {
      setBusy(false);
    }
  };
  return (
    <form class="lb-new" data-testid="import-design" onSubmit={(e) => void submit(e)}>
      <h2>Import from GitHub</h2>
      <p class="lb-note">The server copies one commit of the repo. Everyone who can open this server can open the design, with no GitHub account. Import again at a newer commit to add a revision.</p>
      <label>
        Repo <input name="repo" required placeholder="owner/repo" />
      </label>
      <label>
        Ref <input name="ref" placeholder="tag, branch or commit (default branch)" />
      </label>
      <label>
        Folder <input name="folder" placeholder="folder in the repo (its root)" />
      </label>
      <button type="submit" class="lb-submit" disabled={busy()}>
        Import
      </button>
      <p class="lb-status" data-testid="import-status">
        {status()}
      </p>
    </form>
  );
}
