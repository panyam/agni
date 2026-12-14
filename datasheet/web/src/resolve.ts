// Finding a part's document for a resolve request (agni issue 261). A review names a part it could
// not judge, such as RP2040, and the workbench opens /datasheets/resolve/RP2040/IOVDD. The corpus
// listing says which document covers the part, so the person never searches the tree for it.
import { Code, ConnectError } from "@connectrpc/connect";
import { uriMount, uriPath } from "@agni/web-shared/uri.js";
import type { Datasheet } from "./gen/agni/v1/param/listing_pb.js";

// Found is what the listing answered for a part.
//   - open: exactly one listed document can be opened here, at mount and path.
//   - choose: several can, and the person picks one. They come sorted, datasheets first.
//   - none: nothing listed can be opened here. why says what the listing answered, for the page.
export type Found =
  | { kind: "open"; mount: string; path: string; row: Datasheet }
  | { kind: "choose"; rows: { mount: string; path: string; row: Datasheet }[] }
  | { kind: "none"; why: string };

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

// findDocument asks the listing for mpn's documents. A server with no listing registered answers
// Unimplemented or NotFound, and that reads as "none" with the reason, not as an error.
export async function findDocument(listing: ListingLookup, mpn: string): Promise<Found> {
  try {
    const resp = await listing.listDatasheets({ variant: mpn });
    return pickListed(mpn, resp.datasheets);
  } catch (e) {
    if (e instanceof ConnectError && (e.code === Code.Unimplemented || e.code === Code.NotFound)) {
      return { kind: "none", why: "This server has no corpus listing. Start agnids serve with --corpus." };
    }
    throw e;
  }
}

// sameMpn compares part numbers as the listing does (param.MPNKey): ignoring case and surrounding
// spaces.
export function sameMpn(a: string, b: string): boolean {
  return a.trim().toUpperCase() === b.trim().toUpperCase();
}
