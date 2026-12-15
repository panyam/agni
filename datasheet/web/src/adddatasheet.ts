// Adding a datasheet from the landing page, with no upload (agni issue 2578). The person picks a PDF
// on their machine. The browser reads its SHA-256 with WebCrypto and its page count with pdf.js, and
// CreateDatasheet makes the datasheet from those and the part numbers. The PDF's pages are read on
// the person's machine afterwards, by `agnids push`, which the page prints with the datasheet's URL.
import { Code, ConnectError } from "@connectrpc/connect";
import { pushedToUrl } from "@agni/web-shared/dsrouter.js";
import type { StoredDs } from "./landingdata.js";

// CountPages answers how many pages a PDF's bytes hold. pdfrender.ts implements it over pdf.js, and a
// test passes its own, so the landing page renders without loading pdf.js.
export type CountPages = (bytes: Uint8Array) => Promise<number>;

// OpenPdf is pdf.js's getDocument, as much of it as countPdfPages uses.
export type OpenPdf = (src: { data: Uint8Array }) => { promise: Promise<{ numPages: number }>; destroy(): Promise<void> };

// countPdfPages reads the page count with pdf.js. pdf.js may take the buffer it is given, so it gets
// a copy, and the caller can still read its bytes.
export async function countPdfPages(open: OpenPdf, bytes: Uint8Array): Promise<number> {
  const task = open({ data: bytes.slice() });
  try {
    return (await task.promise).numPages;
  } finally {
    void task.destroy();
  }
}

// sha256Hex is the SHA-256 of bytes in lowercase hex, the datasheet's id. WebCrypto hashes only on a
// secure page, https or localhost, so elsewhere this says so rather than failing blankly.
export async function sha256Hex(bytes: Uint8Array): Promise<string> {
  const subtle = globalThis.crypto?.subtle;
  if (!subtle) throw new Error("This browser hashes files only on an https page or localhost.");
  const d = await subtle.digest("SHA-256", bytes as BufferSource);
  return [...new Uint8Array(d)].map((b) => b.toString(16).padStart(2, "0")).join("");
}

// PickedPdf is what the browser read from the picked file.
export interface PickedPdf {
  fileName: string;
  sha256: string;
  pageCount: number;
}

// readPicked hashes and counts a picked PDF.
export async function readPicked(file: File, count: CountPages): Promise<PickedPdf> {
  const bytes = new Uint8Array(await file.arrayBuffer());
  const sha256 = await sha256Hex(bytes);
  const pageCount = await count(bytes);
  if (pageCount < 1) throw new Error(`${file.name} has no pages.`);
  return { fileName: file.name, sha256, pageCount };
}

// CreateCall is DatasheetStoreService's CreateDatasheet, as the form calls it.
export type CreateCall = (req: {
  datasheet: { contentHash: string; pageCount: number; title: string; maker: string; variants: string[]; sourceUrl: string; fileName: string };
}) => Promise<StoredDs>;

// AddForm is what the person typed beside the picked file.
export interface AddForm {
  parts: string;
  maker: string;
  title: string;
  sourceUrl: string;
}

// partNumbers splits the part numbers field on commas and white space.
export function partNumbers(s: string): string[] {
  return s
    .split(/[\s,]+/)
    .map((p) => p.trim())
    .filter((p) => p !== "");
}

// createFrom calls CreateDatasheet for the picked PDF. The same PDF created again answers the
// datasheet already there.
export function createFrom(create: CreateCall, pdf: PickedPdf, form: AddForm): Promise<StoredDs> {
  return create({
    datasheet: {
      contentHash: `sha256:${pdf.sha256}`,
      pageCount: pdf.pageCount,
      title: form.title.trim(),
      maker: form.maker.trim(),
      variants: partNumbers(form.parts),
      sourceUrl: form.sourceUrl.trim(),
      fileName: pdf.fileName,
    },
  });
}

// shellQuote quotes a file name for a POSIX shell when it needs it.
export function shellQuote(s: string): string {
  return /^[A-Za-z0-9._\/+-]+$/.test(s) ? s : `'${s.replace(/'/g, `'\\''`)}'`;
}

// datasheetUrl is the datasheet's page on this server, the URL `agnids push` takes.
export function datasheetUrl(origin: string, ds: { name: string }): string {
  return origin + pushedToUrl(ds.name);
}

// pushCommand is the command that reads pages first..last of the PDF on the person's machine and
// sends them. --remote names this server.
export function pushCommand(origin: string, ds: { name: string }, fileName: string, first: number, last: number): string {
  return `agnids push ${datasheetUrl(origin, ds)} ${shellQuote(fileName)} --remote ${origin} --pages ${first}-${last}`;
}

// PLACEHOLDER_PDF stands for the PDF's file name in a push command when the datasheet records none,
// as one created before the record kept it.
export const PLACEHOLDER_PDF = "<file.pdf>";

// pushCommands are the commands that send a datasheet's missing pages, one per run of pages not yet
// read, each prefilled with the datasheet's URL and the PDF's file name. A datasheet with every page
// read needs none.
export function pushCommands(origin: string, ds: { name: string; fileName?: string }, missing: { from: number; to: number }[]): string[] {
  const file = ds.fileName ? ds.fileName : PLACEHOLDER_PDF;
  return missing.map((r) =>
    ds.fileName ? pushCommand(origin, ds, file, r.from, r.to) : `agnids push ${datasheetUrl(origin, ds)} ${file} --remote ${origin} --pages ${r.from}-${r.to}`,
  );
}

// refusal says why the server refused the create. Creating needs the permission publishing does.
export function refusal(e: unknown): string {
  if (e instanceof ConnectError) {
    if (e.code === Code.PermissionDenied || e.code === Code.Unauthenticated) {
      return `The server refused to create the datasheet: ${e.rawMessage}. Creating a datasheet needs the permission publishing a spec does.`;
    }
    return `Creating the datasheet failed: ${e.rawMessage}`;
  }
  return `Creating the datasheet failed: ${e instanceof Error ? e.message : String(e)}`;
}
