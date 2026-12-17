// Entry point for the extraction workbench (the /datasheets page, WS13-006). A tree selection loads
// a datasheet into the region viewer. The URL holds the open datasheet
// (/datasheets/mounts/<mount>/<path>), so a refresh or a shared link reopens it. With no document
// open, the page shows the landing page, which asks which part (agni issue 2578). The page shapes are
// in docsite/content/architecture/web-app.md#the-pages.

import { BaseComponent, EventBus, LifecycleController, type LCMComponent } from "@panyam/tsappkit";
import { dsTreeIsland, type DsTreeView } from "./dstree.js";
import { workbenchIsland, type RegionView } from "./regionview.js";
import { realPdfSource } from "./pdfrender.js";
import { paramsPanelIsland } from "./paramspanel.js";
import { gapsPanelIsland } from "./gapspanel.js";
import type { GapsState } from "./gaps.js";
import type { Parameter } from "./gen/agni/v1/param/param_pb.js";
import { currentDs, dsToUrl, hasDatasheet, parseResolveUrl, type DsLocation, type DsResolve } from "@agni/web-shared/dsrouter.js";
import { resolveBarIsland, type ResolveView } from "./resolvebar.js";
import { findDocument, pushedHit, type PushedHit } from "./resolve.js";
import { catalogClients, datasheetClient, datasheetStoreClient, listingClient, needsCall, operationClient, partFetcher, partSpecClient, workspaceClient } from "./api.js";
import { baseName, noteOpen } from "@agni/web-shared/recents.js";
import { landingIsland } from "./landing.js";
import { pushedViewIsland, type PushedViewHandle } from "./pushedview.js";
import { parsePushedUrl, parseTranscribeUrl, transcribeToUrl } from "@agni/web-shared/dsrouter.js";
import { FileKind } from "./gen/agni/v1/webapi/workspace_pb.js";

// anyMounted reports whether the server mounts any folder of datasheet PDFs, so the resolve bar points
// at the tree only when there is one to pick from (agni issue 2595). Not knowing reads as mounted.
async function anyMounted(): Promise<boolean> {
  try {
    return (await workspaceClient().listMounts({ opens: [FileKind.DATASHEET] })).mounts.length > 0;
  } catch (e) {
    console.error("listing the mounts failed", e);
    return true;
  }
}

// DsView is what the page's main area shows. The body carries it as data-ds-view, and the page's
// CSS shows the matching hole. landing is the opening page, document the workbench over one
// mounted datasheet, and pushed a pushed datasheet's page.
export type DsView = "landing" | "document" | "pushed";

function showView(v: DsView): void {
  document.body.dataset.dsView = v;
}

// openBrowse shows the mounted folders' tree, which sits closed behind Browse files.
function openBrowse(): void {
  const el = document.getElementById("ds-browse");
  if (el instanceof HTMLDetailsElement) el.open = true;
}

// resolving is the part and parameter the page was opened to resolve, from /datasheets/resolve/
// (agni issue 261). While it is set, every document opened, from the listing or the tree, opens for
// that part, and the address bar keeps the resolve URL so a refresh asks the listing again.
let resolving: DsResolve | null = null;

// restoring guards the URL feedback loop, like the viewer's main.ts. While replaying a URL (initial
// load or back/forward) we load the datasheet but must not push a duplicate history entry.
let restoring = false;

// syncUrl reflects the open datasheet into the address bar, pushing history only on a real change
// and not mid-restore, so normal navigation builds a back-stack while a replay does not.
function syncUrl(loc: DsLocation): void {
  document.title = hasDatasheet(loc) ? `${loc.path || loc.mount} — Agni datasheets` : "Agni datasheets";
  if (restoring || resolving) return;
  const url = dsToUrl(loc);
  if (url !== window.location.pathname) window.history.pushState(null, "", url);
}

class DatasheetsRoot extends BaseComponent {
  // view/tree are exposed so the boot code can reach the islands once they init.
  view: RegionView | null = null;
  tree: DsTreeView | null = null;
  // A deep-link restore must go through open. Calling view.load + tree.setState directly skips
  // whatever open adds, such as recording the datasheet as recent (#318).
  open: ((mount: string, path: string) => void) | null = null;
  resolveBar: ResolveView | null = null;
  pushed: PushedViewHandle | null = null;
  // openPushed opens the workbench over a pushed datasheet no folder mounts (agni issue 2595).
  openPushed: ((ds: PushedHit) => void) | null = null;

  override performLocalInit(): LCMComponent[] {
    const children: LCMComponent[] = [];
    const treeEl = document.getElementById("ds-tree");
    const viewEl = document.getElementById("ds-view");
    const paramsEl = document.getElementById("ds-params");
    if (!treeEl || !viewEl || !paramsEl) return children;

    // The workbench pushes its parameter list to the params panel. This is a forward ref, because
    // the panel is built after the workbench so its onLocate can call workbench.locate.
    let pushParams: (p: Parameter[]) => void = () => {};
    // pdf.js enters the app HERE and nowhere else, so the workbench can be rendered by a test.
    // The gaps panel is optional, so an older page shell still opens datasheets (agni issue 1212).
    let pushGaps: (g: GapsState) => void = () => {};
    const region = workbenchIsland(viewEl, this._eventBus, (p) => pushParams(p), realPdfSource, (g) => pushGaps(g));
    const params = paramsPanelIsland(paramsEl, this._eventBus, (page, regionId) => region.view.locate(page, regionId));
    pushParams = params.view.setState;
    const gapsEl = document.getElementById("ds-gaps");
    const gaps = gapsEl ? gapsPanelIsland(gapsEl, this._eventBus, (page, regionId) => region.view.locate(page, regionId)) : null;
    if (gaps) pushGaps = gaps.view.setState;

    let treeView: DsTreeView | null = null;
    // open is the single "show this datasheet" action, shared by a tree click and a URL restore.
    const open = (mount: string, path: string): void => {
      showView("document");
      // A mounted document shows where it sits in the tree.
      openBrowse();
      region.view.load(mount, path, resolving ?? undefined);
      treeView?.setState({ mount, path });
      syncUrl({ mount, path });
      // Feeds the landing page's Recent list. A deep link and back/forward come through here too, so
      // arriving by URL counts as an opening, as it does in the viewer.
      noteOpen({ kind: "datasheet", mount, path, label: baseName(path) });
    };
    // openPushed is open for a pushed datasheet: the workbench over its pages, at its transcribe URL.
    const openPushed = (ds: PushedHit): void => {
      showView("document");
      region.view.loadPushed(ds.id, ds.label, ds.pdfUri, resolving ?? undefined);
      treeView?.setState({ mount: "", path: "" });
      document.title = `${ds.title || ds.label} — Agni datasheets`;
      const url = transcribeToUrl(ds.id);
      if (!restoring && !resolving && url !== window.location.pathname) window.history.pushState(null, "", url);
    };
    this.openPushed = openPushed;
    const tree = dsTreeIsland(treeEl, this._eventBus, open);
    treeView = tree.view;
    this.view = region.view;
    this.tree = tree.view;
    this.open = open;

    children.push(tree.island, region.island, params.island);
    if (gaps) children.push(gaps.island);
    // The resolve bar is optional, so a page without its hole still opens datasheets.
    const resolveEl = document.getElementById("ds-resolve");
    if (resolveEl) {
      const bar = resolveBarIsland(resolveEl, this._eventBus, open);
      this.resolveBar = bar.view;
      children.push(bar.island);
    }
    // A pushed datasheet's page, at /datasheets/<sha256> (agni issue 2578).
    const pushedEl = document.getElementById("ds-pushed");
    if (pushedEl) {
      const pv = pushedViewIsland(pushedEl, this._eventBus, {
        store: datasheetStoreClient(),
        fetchPart: partFetcher(),
        pdf: realPdfSource,
        facts: { batchGetPartSpecs: (r) => partSpecClient().batchGetPartSpecs(r), listDrafts: (r) => datasheetClient().listDrafts(r) },
        operations: operationClient(),
        transcribe: (rec) => openPushed(pushedHit([rec])!),
        origin: window.location.origin,
        copy: (text) => navigator.clipboard.writeText(text),
      });
      this.pushed = pv.view;
      children.push(pv.island);
    }
    // The landing page is optional too, so an older page shell still opens datasheets.
    const landingEl = document.getElementById("ds-landing");
    if (landingEl) {
      const store = datasheetStoreClient();
      const landing = landingIsland(landingEl, this._eventBus, {
        browse: openBrowse,
        catalog: catalogClients(),
        needs: needsCall(),
        countPages: (bytes) => realPdfSource.countPages(bytes),
        create: (req) => store.createDatasheet(req),
        addParts: new URLSearchParams(window.location.search).get("add") ?? "",
        origin: window.location.origin,
        copy: (text) => navigator.clipboard.writeText(text),
      });
      children.push(landing.island);
    }
    return children;
  }
}

const bus = new EventBus();
const controller = new LifecycleController(bus);
const root = new DatasheetsRoot("app", document.body, bus);
void controller.initializeFromRoot(root).then(() => {
  // applyResolve asks the listing for the part's document and opens it when there is exactly one.
  // With several the bar lists them, and with none the person picks one in the tree.
  const applyResolve = async (want: DsResolve): Promise<void> => {
    resolving = want;
    showView("document");
    document.title = `${want.mpn}${want.symbol ? " " + want.symbol : ""} — Agni datasheets`;
    root.resolveBar?.setState({ want });
    try {
      const [found, mounted] = await Promise.all([findDocument(listingClient(), want.mpn, datasheetStoreClient()), anyMounted()]);
      root.resolveBar?.setState({ want, found, mounted });
      if (found.kind === "open") root.open?.(found.mount, found.path);
      else if (found.kind === "pushed") root.openPushed?.(found.ds);
      // With no single document, the person picks one in the tree, when there is one.
      else if (mounted) openBrowse();
    } catch (e) {
      console.error("listing failed", e);
      root.resolveBar?.setState({ want, error: "Asking the corpus listing failed (see console)." });
    }
  };

  // applyUrl opens whatever the current URL addresses, at boot and on every popstate.
  const applyUrl = (): void => {
    const want = parseResolveUrl(window.location.pathname, window.location.search);
    if (want) {
      void applyResolve(want);
      return;
    }
    resolving = null;
    root.resolveBar?.setState(null);
    const transcribing = parseTranscribeUrl(window.location.pathname);
    if (transcribing) {
      restoring = true;
      void datasheetStoreClient()
        .getDatasheet({ name: `datasheets/${transcribing}` })
        .then((rec) => root.openPushed?.(pushedHit([rec])!))
        .catch((e) => console.error("opening the pushed datasheet failed", e))
        .finally(() => {
          restoring = false;
        });
      return;
    }
    const id = parsePushedUrl(window.location.pathname);
    if (id && root.pushed) {
      showView("pushed");
      document.title = "Datasheet — Agni datasheets";
      root.pushed.open(id);
      return;
    }
    const loc = currentDs();
    if (!hasDatasheet(loc)) {
      // Bare /datasheets/, the landing page.
      showView("landing");
      document.title = "Agni datasheets";
      return;
    }
    restoring = true;
    try {
      // The same action a tree click takes. syncUrl pushes nothing while restoring.
      root.open?.(loc.mount, loc.path);
    } finally {
      restoring = false;
    }
  };
  window.addEventListener("popstate", () => applyUrl());
  applyUrl();
});
