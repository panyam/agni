// The Connect client for the datasheet service's API (agni.v1.dsapi). The workbench talks only to
// agnids, which serves this page. Its calls go under /datasheets/api, so on the viewer's own host one
// ingress path reaches agnids, and the viewer's own WorkspaceService at the root is left alone
// (agni issue 2528).
const API_BASE = "/datasheets/api";
import { createClient, type Client } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { DatasheetService } from "./gen/agni/v1/dsapi/datasheet_pb.js";
import { WorkspaceService } from "./gen/agni/v1/webapi/workspace_pb.js";
import { DatasheetListingService } from "./gen/agni/v1/param/listing_pb.js";
import { DatasheetStoreService } from "./gen/agni/v1/dsapi/datasheets_pb.js";
import { PartSpecService } from "./gen/agni/v1/param/service_pb.js";
import { fetchDatasheetPart, type FetchPart } from "./partpages.js";
import type { CatalogClients } from "./landingdata.js";
import { needRowsFrom, type NeedsCall, type WorkItem } from "./needs.js";
import { DesignService } from "./gen/agni/v1/webapi/designs_pb.js";
import { OperationService } from "./gen/agni/v1/webapi/operations_pb.js";

// datasheetClient returns a typed client for DatasheetService. The service serves a datasheet's
// doc-IR, its shared PartSpec draft, and the per-author annotations.
export function datasheetClient(baseUrl = API_BASE): Client<typeof DatasheetService> {
  return createClient(DatasheetService, createConnectTransport({ baseUrl }));
}

// workspaceClient returns a typed client for the engine's WorkspaceService, which agnids serves over
// its mounts (agni issue 1734). The folder tree lists through it, as the viewer's does.
export function workspaceClient(baseUrl = API_BASE): Client<typeof WorkspaceService> {
  return createClient(WorkspaceService, createConnectTransport({ baseUrl }));
}

// listingClient returns a typed client for the corpus listing, which says which document covers a
// part (agni issue 2516). agnids serves it beside the workbench when it has a corpus with a listing.
export function listingClient(baseUrl = API_BASE): Client<typeof DatasheetListingService> {
  return createClient(DatasheetListingService, createConnectTransport({ baseUrl }));
}

// datasheetStoreClient returns a typed client for the pushed datasheets agnids keeps (agni issue 2577).
// operationClient answers OperationService, which agnids serves under the API for a datasheet's
// preparing (agni issue 2577).
export function operationClient(baseUrl = API_BASE): Client<typeof OperationService> {
  return createClient(OperationService, createConnectTransport({ baseUrl }));
}

export function datasheetStoreClient(baseUrl = API_BASE): Client<typeof DatasheetStoreService> {
  return createClient(DatasheetStoreService, createConnectTransport({ baseUrl }));
}

// partFetcher reads a pushed datasheet's parts from agnids by hash.
export function partFetcher(): FetchPart {
  return fetchDatasheetPart;
}

// partSpecClient returns a typed client for the published specs, which agnids serves from its corpus.
export function partSpecClient(baseUrl = API_BASE): Client<typeof PartSpecService> {
  return createClient(PartSpecService, createConnectTransport({ baseUrl }));
}

// catalogClients are the four sources the landing page searches (agni issue 2578).
export function catalogClients(): CatalogClients {
  return { store: datasheetStoreClient(), listing: listingClient(), specs: partSpecClient(), drafts: datasheetClient() };
}

// AGNI_BASE is agni's own API, at the root of the host the workbench is served under. A workbench
// served alone, with no agni beside it, answers NotFound there, and the landing page then says no
// boards report needs yet.
const AGNI_BASE = "/";

// NEEDS_PAGES caps the pages of work items the landing page reads.
const NEEDS_PAGES = 10;

// needsCall asks agni which parts the stored designs need datasheet facts for, through
// DesignService.ListDatasheetWork (agni issue 2578).
export function needsCall(baseUrl = AGNI_BASE): NeedsCall {
  const client = createClient(DesignService, createConnectTransport({ baseUrl }));
  return async ({ allRevisions }) => {
    const items: WorkItem[] = [];
    let pageToken = "";
    for (let i = 0; i < NEEDS_PAGES; i++) {
      const resp = await client.listDatasheetWork({ allRevisions, pageSize: 200, pageToken });
      items.push(...resp.items);
      pageToken = resp.nextPageToken;
      if (!pageToken) break;
    }
    return { parts: needRowsFrom(items) };
  };
}
