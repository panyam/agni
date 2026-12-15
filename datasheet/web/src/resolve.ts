// Finding a part's document for a resolve request (agni issue 261). A review names a part it could
// not judge, such as RP2040, and the workbench opens /datasheets/resolve/RP2040/IOVDD. The corpus
// listing says which document covers the part, so the person never searches the tree for it.
import { Code, ConnectError } from "@connectrpc/connect";
import { uriMount, uriPath } from "@agni/web-shared/uri.js";
import type { Datasheet } from "./gen/agni/v1/param/listing_pb.js";

// Found is what the listing answered for a part.
//   - open: exactly one listed document can be opened here, at mount and path.
//   - choose: several can, and the person picks one. They come sorted, datasheets first.
//   - pushed: no listed document opens here, and a datasheet pushed with agnids push names the part
//     among its covers or variants (agni issue 2595). It opens by its id.
//   - none: nothing opens here. why says what the listing answered, for the page.
export type Found =
  | { kind: "open"; mount: string; path: string; row: Datasheet }
  | { kind: "choose"; rows: { mount: string; path: string; row: Datasheet }[] }
  | { kind: "pushed"; ds: PushedHit }
  | { kind: "none"; why: string };

// PushedHit is a pushed datasheet the workbench opens for a part: its id, the PDF's hex SHA-256, the
// name it shows, and where its PDF is kept, or "" when it keeps none.
export interface PushedHit {
  id: string;
  label: string;
  title: string;
  pdfUri: string;
}

// PushedRow is what findDocument reads of a pushed datasheet's record.
export interface PushedRow {
  name: string;
  title: string;
  fileName?: string;
  pdfUri: string;
}

// PushedLookup is the DatasheetStoreService call findDocument makes for a part's pushed datasheets.
export interface PushedLookup {
  listDatasheets(req: { filter: string }): Promise<{ datasheets: PushedRow[] }>;
}

// pushedHit picks the pushed datasheet to open from those naming the part: the first by title, so a
// visit opens the same one.
export function pushedHit(rows: PushedRow[]): PushedHit | null {
  const first = [...rows].sort((a, b) => a.title.localeCompare(b.title) || a.name.localeCompare(b.name))[0];
  if (!first) return null;
  const id = first.name.replace(/^datasheets\//, "");
  return { id, label: first.fileName || first.title || id, title: first.title, pdfUri: first.pdfUri };
}

// openable reads a row's mount and path from its document URI. A row whose document is not a mount
// URI, such as a vendor URL when the server mounts no documents, cannot open in the workbench.
function openable(row: Datasheet): { mount: string; path: string } | null {
  const mount = uriMount(row.document);
  const path = uriPath(row.document);
  return mount && path ? { mount, path } : null;
}

// rank puts a datasheet ahead of errata and application notes, then sorts by title, then by path,
// so the list reads the same on every visit.
function rank(a: Datasheet, b: Datasheet): number {
  const ds = (r: Datasheet): number => (r.kind === "" || r.kind === "datasheet" ? 0 : 1);
  return ds(a) - ds(b) || a.title.localeCompare(b.title) || a.pdf.localeCompare(b.pdf);
}

// pickListed decides what to open from the listing's rows for mpn.
export function pickListed(mpn: string, rows: Datasheet[]): Found {
  const usable = [...rows]
    .sort(rank)
    .map((row) => ({ row, at: openable(row) }))
    .filter((x) => x.at !== null)
    .map((x) => ({ ...x.at!, row: x.row }));
  if (usable.length === 1) return { kind: "open", ...usable[0] };
  if (usable.length > 1) return { kind: "choose", rows: usable };
  if (rows.length > 0) {
    // Listed, but this server does not mount the documents. The source URL is where to get it.
    const src = rows.map((r) => r.sourceUrl).find((u) => u !== "");
    return { kind: "none", why: `The listing names a document for ${mpn}, but this server does not mount it${src ? ` (it comes from ${src})` : ""}.` };
  }
  return { kind: "none", why: `The corpus listing names no document for ${mpn}.` };
}

// ListingLookup is the one call findDocument makes, so a test passes a stub.
export interface ListingLookup {
  listDatasheets(req: { variant: string }): Promise<{ datasheets: Datasheet[] }>;
}

// findDocument asks the listing for mpn's documents, then, when none opens here, the pushed
// datasheets naming mpn. A server with no listing registered answers Unimplemented or NotFound, and
// one keeping no pushed datasheets FailedPrecondition, and each reads as "none" with the reason, not
// as an error.
export async function findDocument(listing: ListingLookup, mpn: string, pushed?: PushedLookup): Promise<Found> {
  let listed: Found;
  try {
    const resp = await listing.listDatasheets({ variant: mpn });
    listed = pickListed(mpn, resp.datasheets);
  } catch (e) {
    if (!(e instanceof ConnectError && (e.code === Code.Unimplemented || e.code === Code.NotFound))) throw e;
    listed = { kind: "none", why: "This server has no corpus listing. Start agnids serve with --corpus." };
  }
  if (listed.kind !== "none" || !pushed) return listed;
  try {
    const hit = pushedHit((await pushed.listDatasheets({ filter: `part = "${mpn.replace(/"/g, "")}"` })).datasheets);
    return hit ? { kind: "pushed", ds: hit } : { kind: "none", why: `${listed.why} No pushed datasheet names ${mpn} either.` };
  } catch (e) {
    if (e instanceof ConnectError && (e.code === Code.FailedPrecondition || e.code === Code.Unimplemented)) return listed;
    throw e;
  }
}

// sameMpn compares part numbers as the listing does (param.MPNKey): ignoring case and surrounding
// spaces.
export function sameMpn(a: string, b: string): boolean {
  return a.trim().toUpperCase() === b.trim().toUpperCase();
}
