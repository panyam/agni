// The parts the team's boards need datasheet facts for, as the landing page lists them (agni issue
// 2578). agni works the list out from its stored designs, and an rpc of agni's answers it. The page
// codes against NeedsCall, so wiring the rpc is one change in api.ts. Until then, and on a server
// without the rpc, the page says no boards report needs yet.
import { Code, ConnectError } from "@connectrpc/connect";
import { resolveToUrl } from "@agni/web-shared/dsrouter.js";

// NeedRow is one part the boards need data for.
export interface NeedRow {
  // mpn is the part number the boards carry, and maker the manufacturer they name, which may be
  // empty or a guess.
  mpn: string;
  maker: string;
  // symbols are the parameters the checks need, such as VIH or VCCA.
  symbols: string[];
  // checksBlocked counts the checks that cannot judge the part without them.
  checksBlocked: number;
  // boards name the designs that carry the part.
  boards: string[];
}

// NeedsCall asks for the list. allRevisions false reads the latest revision of each series, and
// true every stored revision. The rows come in the order the page shows them: most checks blocked
// first, then most boards.
export type NeedsCall = (req: { allRevisions: boolean }) => Promise<{ parts: NeedRow[] }>;

// readNeeds answers the rows, or null when the server cannot say: no call wired, or a server that
// answers Unimplemented or NotFound.
export async function readNeeds(call: NeedsCall | null, allRevisions: boolean): Promise<NeedRow[] | null> {
  if (!call) return null;
  try {
    return (await call({ allRevisions })).parts;
  } catch (e) {
    if (e instanceof ConnectError && (e.code === Code.Unimplemented || e.code === Code.NotFound)) return null;
    throw e;
  }
}

// needTarget opens the part's resolve page for the first parameter it needs.
export function needTarget(r: NeedRow): string {
  return resolveToUrl({ mpn: r.mpn, symbol: r.symbols[0] ?? "" });
}
