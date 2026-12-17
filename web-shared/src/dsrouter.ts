// The datasheets workbench's URL <-> state codec (WS13-006), the analogue of router.ts for the
// viewer. Pure functions with no page imports, so it is testable and the viewer router never has
// to know about the datasheets space. A datasheet lives at /datasheets/mounts/<mount>/<path...>,
// mirroring the viewer's /mounts/<mount>/<path...>. parseDsUrl returns the empty location for any
// path outside the datasheets space (including the viewer's /mounts/), so the two codecs never
// mis-parse each other's URLs.

// DsLocation is the URL-addressable state of the workbench: which datasheet is open. Empty
// mount+path is the bare /datasheets landing (no datasheet selected).
export interface DsLocation {
  mount: string;
  path: string;
}

const DS_MOUNTS_PREFIX = "/datasheets/mounts/";

// emptyDs is the no-datasheet-open location (the /datasheets landing).
export function emptyDs(): DsLocation {
  return { mount: "", path: "" };
}

// hasDatasheet reports whether a location names a datasheet to open (both mount and path set).
export function hasDatasheet(loc: DsLocation): boolean {
  return loc.mount !== "" && loc.path !== "";
}

// dsToUrl renders a location as a root-relative URL, each segment percent-encoded so paths with
// spaces or other unsafe characters round-trip. The empty location is the /datasheets landing.
export function dsToUrl(loc: DsLocation): string {
  if (!hasDatasheet(loc)) return "/datasheets/";
  const segs = [loc.mount, ...loc.path.split("/")].filter((s) => s !== "").map(encodeURIComponent);
  return DS_MOUNTS_PREFIX + segs.join("/");
}

// parseDsUrl reads a location back out of a pathname. A path not under /datasheets/mounts/ (the
// bare /datasheets landing, or any viewer URL) yields the empty location. The first segment is the
// mount; the rest, rejoined, is the mount-relative datasheet path (a datasheet needs both).
export function parseDsUrl(pathname: string): DsLocation {
  const loc = emptyDs();
  if (!pathname.startsWith(DS_MOUNTS_PREFIX)) return loc;
  const rest = pathname.slice(DS_MOUNTS_PREFIX.length);
  const segs = rest.split("/").filter((s) => s !== "").map(decodeURIComponent);
  if (segs.length < 2) return loc; // a datasheet needs a mount and at least one path segment
  loc.mount = segs[0];
  loc.path = segs.slice(1).join("/");
  return loc;
}

// currentDs reads the workbench location from the browser's address bar.
export function currentDs(): DsLocation {
  return parseDsUrl(window.location.pathname);
}

// DsResolve names a part and the parameter a person is asked to find for it, such as RP2040 and
// IOVDD (agni issue 261). A review's unmet item names both. The workbench finds the part's document
// through the corpus listing, so the URL names no file. symbol is empty when only the part is named.
// maker is the part's manufacturer when the link knows it, as a needs row does, so a draft started
// from it names its maker from the first save (agni issue 2633). page is the page to open the
// document at, when the link cites one, as the viewer's parts panel does for a parameter (agni issue
// 1212). With no page the document opens at its first.
export interface DsResolve {
  mpn: string;
  symbol: string;
  maker?: string;
  page?: number;
}

const DS_RESOLVE_PREFIX = "/datasheets/resolve/";

// resolveToUrl renders a resolve request as
// /datasheets/resolve/<mpn>[/<symbol>][?maker=<maker>][&page=<n>]. Each segment is percent-encoded
// whole, so a part number with a slash, such as LM1117MP-3.3/NOPB, stays one segment. A page below 1
// is left out.
export function resolveToUrl(r: DsResolve): string {
  const segs = [r.mpn, r.symbol].filter((s) => s !== "").map(encodeURIComponent);
  const q = new URLSearchParams();
  if (r.maker?.trim()) q.set("maker", r.maker.trim());
  if (r.page && r.page >= 1) q.set("page", String(Math.floor(r.page)));
  const query = q.toString();
  return DS_RESOLVE_PREFIX + segs.join("/") + (query ? "?" + query : "");
}

// parseResolveUrl reads a resolve request back out of a pathname and its query, or returns null when
// the path is not one or names no part.
export function parseResolveUrl(pathname: string, search = ""): DsResolve | null {
  if (!pathname.startsWith(DS_RESOLVE_PREFIX)) return null;
  const segs = pathname
    .slice(DS_RESOLVE_PREFIX.length)
    .split("/")
    .filter((s) => s !== "")
    .map(decodeURIComponent);
  if (segs.length === 0) return null;
  const q = new URLSearchParams(search);
  const out: DsResolve = { mpn: segs[0], symbol: segs[1] ?? "" };
  const maker = q.get("maker")?.trim() ?? "";
  if (maker) out.maker = maker;
  const page = Number(q.get("page"));
  if (Number.isInteger(page) && page >= 1) out.page = page;
  return out;
}

// A pushed datasheet's page is /datasheets/<id>, where id is the 64 lowercase hex digits of its PDF's
// SHA-256 (agni issues 2577, 2578). It is the URL `agnids datasheets create` prints. A browser asks
// for the page there, and an API client gets the record as JSON from the same URL.
const DS_PUSHED = /^\/datasheets\/([0-9a-f]{64})\/?$/;

// pushedToUrl renders a pushed datasheet's id, or its name "datasheets/<id>", as its page's URL.
export function pushedToUrl(idOrName: string): string {
  return "/datasheets/" + idOrName.replace(/^datasheets\//, "");
}

// parsePushedUrl reads a pushed datasheet's id back out of a pathname, or returns null when the path
// names none. Any other single segment under /datasheets/, such as healthz, is not a datasheet.
export function parsePushedUrl(pathname: string): string | null {
  return DS_PUSHED.exec(pathname)?.[1] ?? null;
}

const DS_TRANSCRIBE = /^\/datasheets\/([0-9a-f]{64})\/transcribe\/?$/;

// transcribeToUrl is the URL of the workbench over a pushed datasheet, where a person transcribes its
// values with no folder mounting its PDF (agni issue 2595).
export function transcribeToUrl(idOrName: string): string {
  return pushedToUrl(idOrName) + "/transcribe";
}

// parseTranscribeUrl reads the pushed datasheet's id back out of a transcribe URL, or null.
export function parseTranscribeUrl(pathname: string): string | null {
  return DS_TRANSCRIBE.exec(pathname)?.[1] ?? null;
}
