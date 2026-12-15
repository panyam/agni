// Sending files to a server's design store from the designs page (agni issue 1719). A design's
// files go up the way the CLI's `agni designs push` sends them: a manifest of paths and hashes
// first, then only the contents the server says it lacks, then the same request again. A whole folder
// goes to ImportDesignFiles, and the server groups it into artifacts. One artifact goes to
// UpdateArtifact with the kind the person named, and the server checks the files hold it (agni issue
// 2205). Either way the server reads the files, and this page never decides which is the entry.
import { ConnectError } from "@connectrpc/connect";
import { create } from "@bufbuild/protobuf";
import type { Design } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { SnapshotFileSchema, BlobsMissingSchema, type SnapshotFile } from "@panyam/agni-client/gen/agni/v1/webapi/snapshot_pb";
import { ArtifactType, type Artifact, type ImportDesignFilesResponse } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";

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

// pickedFolder is the folder every picked path shares, as a dropped folder's files do, or "" for a
// loose set of files. A new design with no title takes it (agni issue 2568).
export function pickedFolder(files: Picked): string {
  const paths = Object.keys(files);
  if (paths.length === 0 || !paths[0].includes("/")) return "";
  const top = paths[0].split("/")[0];
  return paths.every((p) => p.startsWith(top + "/")) ? top : "";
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
  updateArtifact(req: { artifact: { name: string; files: SnapshotFile[] }; allowMissing: boolean; expectType?: ArtifactType }): Promise<Artifact>;
}

// importFolder sends picked files to a design, and the server groups them into artifacts. The server
// asks only for the files the design reads or keeps (agni issue 2204), and status hears each round.
export async function importFolder(designs: DesignsClient, uploads: UploadsClient, design: string, files: Picked, status: (s: string) => void = () => undefined): Promise<ImportDesignFilesResponse> {
  const m = await manifestOf(stripCommonFolder(files));
  if (m.files.length === 0) throw new Error("nothing to send: every file picked is hidden");
  return withUploads(uploads, m, () => designs.importDesignFiles({ parent: design, files: m.files }), (r) => status(roundWords(r)));
}

// ArtifactKind is what a person says an artifact holds when they add it (agni issue 2205). The server
// checks the files read as that type. "folder" sends a whole design folder for the server to sort
// into artifacts, as New from folder does.
export type ArtifactKind = "schematic" | "board" | "netlist" | "symbols" | "other" | "folder";

// KindChoice is one entry of the Add artifact choices: the words it shows, what to pick (hint reads
// after "Pick"), whether a folder may be picked for it, and the type the server checks the files
// against.
export interface KindChoice {
  kind: ArtifactKind;
  label: string;
  hint: string;
  folder: boolean;
  type: ArtifactType;
}

// ARTIFACT_KINDS are the Add artifact choices, in the order the page shows them. A folder fits a
// schematic's sheets, an ODB++ job or a symbol library, and never a netlist, which is one file.
export const ARTIFACT_KINDS: KindChoice[] = [
  { kind: "schematic", label: "Schematic", hint: "a root sheet and its child sheets, with the .kicad_pro if there is one", folder: true, type: ArtifactType.SCHEMATIC },
  { kind: "board", label: "Board", hint: "a .kicad_pcb with its .kicad_pro, or an ODB++ job's folder", folder: true, type: ArtifactType.BOARD },
  { kind: "netlist", label: "Netlist", hint: "one netlist file, such as an EDIF .edn. A KiCad schematic carries its own netlist, so a KiCad design leaves this empty", folder: false, type: ArtifactType.NETLIST },
  { kind: "symbols", label: "Symbol library", hint: "a folder of .sym or .kicad_sym files", folder: true, type: ArtifactType.SYMBOLS },
  { kind: "other", label: "Other files", hint: "files kept with the design and never read, such as a PDF", folder: false, type: ArtifactType.OTHER },
  { kind: "folder", label: "Whole design folder", hint: "a folder the server sorts into artifacts, leaving out files no reader opens", folder: true, type: ArtifactType.UNSPECIFIED },
];

// SLOT_KINDS are the three kinds a design reads at most one of each (agni issue 2218). The page shows
// a slot for each, and a slot that holds one replaces it.
export const SLOT_KINDS: ArtifactKind[] = ["netlist", "schematic", "board"];

// SUPPORT_KINDS are the kinds a design may hold any number of, and the whole-folder upload.
export const SUPPORT_KINDS: ArtifactKind[] = ["symbols", "other", "folder"];

// slotArtifact is the artifact a design holds in kind's slot, or undefined when the slot is empty.
export function slotArtifact(kind: ArtifactKind, artifacts: Artifact[]): Artifact | undefined {
  const t = kindChoice(kind).type;
  return artifacts.find((a) => a.type === t);
}

// slotId names the artifact an upload into kind's slot writes: the one already there, so an upload
// replaces it, or else a new id named for the kind.
export function slotId(kind: ArtifactKind, artifacts: Artifact[]): string {
  const id = (name: string) => name.slice(name.lastIndexOf("/") + 1);
  const held = slotArtifact(kind, artifacts);
  return held ? id(held.name) : nextArtifactId(kind, artifacts.map((a) => id(a.name)));
}

// addId names the artifact an add of kind writes. A slot kind writes its slot, as slotId names it. A
// support kind, such as a symbol library, always writes a new artifact beside the ones held.
export function addId(kind: ArtifactKind, artifacts: Artifact[]): string {
  if (SLOT_KINDS.includes(kind)) return slotId(kind, artifacts);
  return nextArtifactId(kind, artifacts.map((a) => a.name.slice(a.name.lastIndexOf("/") + 1)));
}

// kindChoice is the choice for a kind.
export function kindChoice(kind: ArtifactKind): KindChoice {
  return ARTIFACT_KINDS.find((c) => c.kind === kind)!;
}

// nextArtifactId names a new artifact of kind for a design that holds taken, as the server names an
// imported one: the kind's word, then "-2", "-3" past one already there. Other files are "files".
export function nextArtifactId(kind: ArtifactKind, taken: string[]): string {
  const base = kind === "other" ? "files" : kind;
  let id = base;
  for (let i = 2; taken.includes(id); i++) id = `${base}-${i}`;
  return id;
}

// addArtifact sends picked files to a design as artifact id, which the server checks holds kind. An
// artifact of that id is replaced whole. It never groups them, so a board picked alone is a board
// (agni issue 2205).
// The server keeps only the files a reader opens (agni issue 2212), and onRound hears each round with
// the files it left out.
export async function addArtifact(designs: DesignsClient, uploads: UploadsClient, design: string, id: string, kind: ArtifactKind, files: Picked, onRound: (r: Round) => void = () => undefined): Promise<Artifact> {
  const m = await manifestOf(stripCommonFolder(files));
  if (m.files.length === 0) throw new Error("nothing to send: every file picked is hidden");
  return withUploads(uploads, m, () => designs.updateArtifact({ artifact: { name: `${design}/artifacts/${id}`, files: m.files }, allowMissing: true, expectType: kindChoice(kind).type }), onRound);
}

// unreadWords says which files an import left out because no reader opens them, naming the first
// few, or nothing when it left none out.
export function unreadWords(unread: string[]): string {
  if (unread.length === 0) return "";
  const shown = unread.slice(0, 3).join(", ");
  const more = unread.length > 3 ? ` and ${unread.length - 3} more` : "";
  return `Left out ${unread.length} ${unread.length === 1 ? "file" : "files"} no reader opens: ${shown}${more}.`;
}

// extendsWords says the uploaded design.yaml extends a project the upload did not hold, so the design
// reads without that project's config, or nothing when it held it (agni issue 2607).
export function extendsWords(extendsLeftOut: string): string {
  if (!extendsLeftOut) return "";
  return `The design.yaml extends ${extendsLeftOut}, which the upload did not hold, so the design reads without it. A project's default libraries, on its project page, give its designs that project's lexicon and symbols.`;
}

// replaceArtifact replaces one artifact's files whole with picked files. The server keeps only the
// files a reader opens (agni issue 2212), and onRound hears each round with the files it left out.
export async function replaceArtifact(designs: DesignsClient, uploads: UploadsClient, artifact: string, files: Picked, onRound: (r: Round) => void = () => undefined): Promise<Artifact> {
  const m = await manifestOf(stripCommonFolder(files));
  if (m.files.length === 0) throw new Error("nothing to send: every file picked is hidden");
  return withUploads(uploads, m, () => designs.updateArtifact({ artifact: { name: artifact, files: m.files }, allowMissing: true }), onRound);
}

// leftOutOf collects what an upload's rounds left out, for unreadWords once it is done. The last
// round's split is the server's final one, since a child sheet is unread until its root sheet is held.
export function leftOutOf(status: (s: string) => void = () => undefined): { onRound: (r: Round) => void; unread: () => string[] } {
  let unread: string[] = [];
  return {
    onRound: (r) => {
      unread = r.unread;
      status(roundWords(r));
    },
    unread: () => unread,
  };
}

// SeriesGroup is the designs of one series, or the designs in none under series "".
export interface SeriesGroup {
  series: string;
  designs: Design[];
}

// groupBySeries groups designs by series, named series first in name order, then the designs in no
// series. A group lists its designs by revision number (agni issue 2442), and designs with one number
// keep the listing's order.
export function groupBySeries(designs: Design[]): SeriesGroup[] {
  const by = new Map<string, Design[]>();
  for (const d of designs) {
    const k = d.series;
    by.set(k, [...(by.get(k) ?? []), d]);
  }
  const named = [...by.keys()].filter((k) => k !== "").sort();
  const out = named.map((series) => ({ series, designs: [...by.get(series)!].sort((a, b) => a.revision - b.revision) }));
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
