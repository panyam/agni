// The facts that cite a pushed datasheet (agni issue 2578). A published spec or a draft names the
// documents it was read from, each with the PDF's content hash, and each parameter cites one of them
// by its page and region. The datasheet's page lists the parameters citing it, so a datasheet whose
// PDF is not kept still shows what was read from it and where.
import { Code, ConnectError } from "@connectrpc/connect";
import type { PartSpec } from "./gen/agni/v1/param/param_pb.js";
import { REGION_ATTR } from "./bank.js";
import { fmtVal } from "./paramspanel.jsx";

// Fact is one parameter citing the datasheet.
export interface Fact {
  part: string;
  // from says where the row is: a published spec or a draft.
  from: "published" | "draft";
  name: string;
  value: string;
  page: number;
  // region is the cited region's id on its page, or "" when the row names none.
  region: string;
}

// FactSources are the calls that find the specs and drafts for a datasheet's parts.
export interface FactSources {
  batchGetPartSpecs(req: { mpns: string[] }): Promise<{ specs: PartSpec[] }>;
  listDrafts(req: { documentUri: string }): Promise<{ drafts: { mpn: string; spec?: PartSpec }[] }>;
}

// factsIn are the parameters of spec citing the document whose content hash is contentHash.
export function factsIn(spec: PartSpec, contentHash: string, from: Fact["from"]): Fact[] {
  const ids = new Set(spec.docs.filter((d) => d.contentHash === contentHash).map((d) => d.id));
  return spec.parameters
    .filter((p) => p.prov && ids.has(p.prov.docRef))
    .map((p) => ({
      part: spec.mpn,
      from,
      name: p.name || p.symbol,
      value: fmtVal(p),
      page: p.prov?.page ?? 0,
      region: p.attributes[REGION_ATTR] ?? "",
    }));
}

// quiet answers what a source this server lacks reads as: nothing.
async function quiet<T>(read: Promise<T>, none: T): Promise<T> {
  try {
    return await read;
  } catch (e) {
    if (e instanceof ConnectError && [Code.Unimplemented, Code.NotFound, Code.FailedPrecondition, Code.Unavailable].includes(e.code)) return none;
    throw e;
  }
}

// loadFacts finds the facts citing a datasheet among the published specs and the drafts of the parts
// it names, published first, each in page order.
export async function loadFacts(src: FactSources, parts: string[], contentHash: string): Promise<Fact[]> {
  if (parts.length === 0) return [];
  const want = new Set(parts.map((p) => p.trim().toUpperCase()));
  const [specs, drafts] = await Promise.all([
    quiet(src.batchGetPartSpecs({ mpns: parts }), { specs: [] }),
    quiet(src.listDrafts({ documentUri: "" }), { drafts: [] }),
  ]);
  const byPage = (a: Fact, b: Fact): number => a.page - b.page || a.part.localeCompare(b.part) || a.name.localeCompare(b.name);
  const published = specs.specs.flatMap((s) => factsIn(s, contentHash, "published")).sort(byPage);
  const drafted = drafts.drafts
    .filter((d) => d.spec && want.has(d.mpn.trim().toUpperCase()))
    .flatMap((d) => factsIn(d.spec!, contentHash, "draft"))
    .sort(byPage);
  return [...published, ...drafted];
}
