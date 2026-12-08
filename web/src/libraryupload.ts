// Sending files to a server's design store from the designs page (agni issue 1719). A design's
// files go up the way the CLI's `agni designs push` sends them: a manifest of paths and hashes
// first, then only the contents the server says it lacks, then the same request again. The server
// groups a folder into artifacts (ImportDesignFiles), so this page never decides which file is the
// schematic and which the board.
import { ConnectError } from "@connectrpc/connect";
import { create } from "@bufbuild/protobuf";
import type { Design } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { SnapshotFileSchema, BlobsMissingSchema, type SnapshotFile } from "@panyam/agni-client/gen/agni/v1/webapi/snapshot_pb";
import type { Artifact, ImportDesignFilesResponse } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";

// Picked is files read from a drop or a file input, by their path in what was picked.
export type Picked = Record<string, Uint8Array>;

// Manifest is a picked set as the server is sent it, and the contents by hash for when it asks.
export interface Manifest {
  files: SnapshotFile[];
  byHash: Map<string, Uint8Array>;
}

// UploadsClient is the part of SnapshotService an upload needs.
export interface UploadsClient {
  uploadBlobs(req: { contents: Uint8Array[] }): Promise<unknown>;
}

// uploadBatchBytes bounds one UploadBlobs request, as the CLI's does, so a large board goes in
// several.
export const uploadBatchBytes = 32 << 20;

// stripCommonFolder drops the folder every path shares, so a dropped folder "bb-1.1.3/" sends
// "bb.kicad_sch" rather than "bb-1.1.3/bb.kicad_sch". A loose set of files is left as it is.
export function stripCommonFolder(files: Picked): Picked {
  const paths = Object.keys(files);
  if (paths.length === 0) return files;
  const top = paths[0].split("/")[0];
  if (!paths.every((p) => p.startsWith(top + "/"))) return files;
  const out: Picked = {};
  for (const [p, b] of Object.entries(files)) out[p.slice(top.length + 1)] = b;
  return out;
}

// hidden reports a path the server refuses, a dot-file or one under a dot-folder.
function hidden(path: string): boolean {
  return path.split("/").some((seg) => seg.startsWith("."));
}

async function sha256(b: Uint8Array): Promise<string> {
  const d = new Uint8Array(await crypto.subtle.digest("SHA-256", b as Uint8Array<ArrayBuffer>));
  return "sha256:" + Array.from(d, (x) => x.toString(16).padStart(2, "0")).join("");
}

// manifestOf hashes picked files into the manifest the server is sent. Hidden files are left out,
// since the server refuses them.
export async function manifestOf(files: Picked): Promise<Manifest> {
  const out: Manifest = { files: [], byHash: new Map() };
  for (const path of Object.keys(files).sort()) {
    if (hidden(path)) continue;
    const b = files[path];
    const h = await sha256(b);
    out.files.push(create(SnapshotFileSchema, { path, sha256: h, size: BigInt(b.length) }));
    out.byHash.set(h, b);
  }
  return out;
}

// missingHashes reads the hashes a FAILED_PRECONDITION with a BlobsMissing detail names, and none
// for any other error.
export function missingHashes(err: unknown): string[] {
  const ce = ConnectError.from(err);
  return ce.findDetails(BlobsMissingSchema).flatMap((d) => d.sha256);
}

// missingUnread reads the paths a BlobsMissing detail names as unread: files no reader opens, which
// the server never asks for (agni issue 2204).
export function missingUnread(err: unknown): string[] {
  const ce = ConnectError.from(err);
  return ce.findDetails(BlobsMissingSchema).flatMap((d) => d.unread);
}

// Round is one answer that asked for contents: the files it asked for, their bytes, and the files
// it left out as unread.
export interface Round {
  files: number;
  bytes: number;
  unread: string[];
}

// withUploads makes a write, and while the server answers that it lacks contents, uploads them from
// the manifest in batches and makes the write again. An import asks in rounds, a KiCad root sheet
// before the child sheets it names (agni issue 2204). onRound hears each round before its upload.
// An answer that names only contents already sent is the server's error, passed on.
export async function withUploads<T>(uploads: UploadsClient, m: Manifest, write: () => Promise<T>, onRound: (r: Round) => void = () => undefined): Promise<T> {
  const sent = new Set<string>();
  for (;;) {
    try {
      return await write();
    } catch (err) {
      const fresh = missingHashes(err).filter((h) => !sent.has(h));
      if (fresh.length === 0) throw err;
      const bytes = fresh.reduce((n, h) => n + (m.byHash.get(h)?.length ?? 0), 0);
      onRound({ files: m.files.filter((f) => fresh.includes(f.sha256)).length, bytes, unread: missingUnread(err) });
      await uploadMissing(uploads, m, fresh);
      for (const h of fresh) sent.add(h);
    }
  }
}

// PickSummary is what a pick holds before anything is sent: the files that go in the manifest, their
// bytes, and the hidden files left out.
export interface PickSummary {
  files: number;
  bytes: number;
  hidden: number;
}

// summarize counts a pick as importFolder will send it, so the page can show it before sending (agni
// issue 2204).
export function summarize(files: Picked): PickSummary {
  const out: PickSummary = { files: 0, bytes: 0, hidden: 0 };
  for (const [p, b] of Object.entries(stripCommonFolder(files))) {
    if (hidden(p)) out.hidden++;
    else {
      out.files++;
      out.bytes += b.length;
    }
  }
  return out;
}

// sizeWords says a byte count in the largest unit that fits, as "41 MB" or "320 KB".
export function sizeWords(n: number): string {
  for (const [word, size] of [
    ["GB", 1 << 30],
    ["MB", 1 << 20],
    ["KB", 1 << 10],
  ] as const) {
    if (n >= size) return `${Number((n / size).toFixed(1))} ${word}`;
  }
  return `${n} bytes`;
}

// pickWords says a pick's summary in one line: "23 files, 41 MB", and the hidden files left out.
export function pickWords(s: PickSummary): string {
  const out = `${s.files} ${s.files === 1 ? "file" : "files"}, ${sizeWords(s.bytes)}`;
  return s.hidden ? `${out}. ${s.hidden} hidden ${s.hidden === 1 ? "file stays" : "files stay"} behind` : out;
}

// roundWords says what one round sends, and how many files no reader opens stay behind.
export function roundWords(r: Round): string {
  const out = `Sending ${r.files} ${r.files === 1 ? "file" : "files"}, ${sizeWords(r.bytes)}`;
  return r.unread.length ? `${out}. ${r.unread.length} ${r.unread.length === 1 ? "file" : "files"} no reader opens ${r.unread.length === 1 ? "stays" : "stay"} behind…` : `${out}…`;
}

// uploadMissing sends the contents of the hashes named, from the manifest, in batches.
export async function uploadMissing(uploads: UploadsClient, m: Manifest, missing: string[]): Promise<void> {
  let batch: Uint8Array[] = [];
  let size = 0;
  for (const h of missing) {
    const b = m.byHash.get(h);
    if (!b) throw new Error(`the server asked for contents this upload did not send (${h})`);
    if (size + b.length > uploadBatchBytes && batch.length) {
      await uploads.uploadBlobs({ contents: batch });
      batch = [];
      size = 0;
    }
    batch.push(b);
    size += b.length;
  }
  if (batch.length) await uploads.uploadBlobs({ contents: batch });
}

// DesignsClient is the part of DesignService the library page calls.
export interface DesignsClient {
  importDesignFiles(req: { parent: string; files: SnapshotFile[] }): Promise<ImportDesignFilesResponse>;
  updateArtifact(req: { artifact: { name: string; files: SnapshotFile[] }; allowMissing: boolean }): Promise<Artifact>;
}

// importFolder sends picked files to a design, and the server groups them into artifacts. The server
// asks only for the files the design reads or keeps (agni issue 2204), and status hears each round.
export async function importFolder(designs: DesignsClient, uploads: UploadsClient, design: string, files: Picked, status: (s: string) => void = () => undefined): Promise<ImportDesignFilesResponse> {
  const m = await manifestOf(stripCommonFolder(files));
  if (m.files.length === 0) throw new Error("nothing to send: every file picked is hidden");
  return withUploads(uploads, m, () => designs.importDesignFiles({ parent: design, files: m.files }), (r) => status(roundWords(r)));
}

// unreadWords says which files an import left out because no reader opens them, naming the first
// few, or nothing when it left none out.
export function unreadWords(unread: string[]): string {
  if (unread.length === 0) return "";
  const shown = unread.slice(0, 3).join(", ");
  const more = unread.length > 3 ? ` and ${unread.length - 3} more` : "";
  return `Left out ${unread.length} ${unread.length === 1 ? "file" : "files"} no reader opens: ${shown}${more}.`;
}

// replaceArtifact replaces one artifact's files whole with picked files.
export async function replaceArtifact(designs: DesignsClient, uploads: UploadsClient, artifact: string, files: Picked): Promise<Artifact> {
  const m = await manifestOf(stripCommonFolder(files));
  if (m.files.length === 0) throw new Error("nothing to send: every file picked is hidden");
  return withUploads(uploads, m, () => designs.updateArtifact({ artifact: { name: artifact, files: m.files }, allowMissing: true }));
}

// SeriesGroup is the designs of one series, or the designs in none under series "".
export interface SeriesGroup {
  series: string;
  designs: Design[];
}

// groupBySeries groups designs by series, named series first in name order, then the designs in no
// series. Order within a group is the listing's.
export function groupBySeries(designs: Design[]): SeriesGroup[] {
  const by = new Map<string, Design[]>();
  for (const d of designs) {
    const k = d.series;
    by.set(k, [...(by.get(k) ?? []), d]);
  }
  const named = [...by.keys()].filter((k) => k !== "").sort();
  const out = named.map((series) => ({ series, designs: by.get(series)! }));
  if (by.has("")) out.push({ series: "", designs: by.get("")! });
  return out;
}

// LibraryRoute is what a /designs/ URL addresses: the list, or one design by id.
export type LibraryRoute = { kind: "list" } | { kind: "design"; id: string };

// DESIGNS_PREFIX is the designs' URL space, the mirror of designsPrefix in cmd/agni/webpage.go.
export const DESIGNS_PREFIX = "/designs/";

// libraryRoute reads a pathname under /designs/.
export function libraryRoute(pathname: string): LibraryRoute {
  const rest = pathname.startsWith(DESIGNS_PREFIX) ? pathname.slice(DESIGNS_PREFIX.length).replace(/\/+$/, "") : "";
  return rest === "" ? { kind: "list" } : { kind: "design", id: decodeURIComponent(rest) };
}

// libraryUrl is a design's page, /designs/<id>.
export function libraryUrl(id: string): string {
  return DESIGNS_PREFIX + encodeURIComponent(id);
}

// designId is the id in "designs/{design}".
export function designId(name: string): string {
  return name.replace(/^designs\//, "");
}
