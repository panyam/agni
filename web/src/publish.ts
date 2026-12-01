// Publishing a folder into a mount from the browse page (agni issue 2006). A person drops a folder
// on a mounted folder they may write to. The page asks the server which of those files already exist
// there, says which the publish adds and which it replaces, and on confirmation sends the contents
// by hash, as the library sends a design's files. Each file carries the version the page read, so a
// file someone else changed in the meantime aborts the publish rather than being overwritten.
import { Code, ConnectError } from "@connectrpc/connect";
import type { StatMountFilesResponse, WriteMountFilesResponse } from "@panyam/agni-client/gen/agni/v1/webapi/workspace_pb";
import { artifactUri } from "@agni/web-shared/uri.js";
import { manifestOf, stripCommonFolder, withUploads, type Manifest, type Picked, type UploadsClient } from "./libraryupload.js";

// PublishClient is the part of WorkspaceService a publish calls.
export interface PublishClient {
  statMountFiles(req: { uri: string; paths: string[] }): Promise<StatMountFilesResponse>;
  writeMountFiles(req: {
    uri: string;
    message: string;
    files: { path: string; sha256: string; ifMatch: string; ifAbsent: boolean }[];
  }): Promise<WriteMountFilesResponse>;
}

// PublishPlan is what a publish would do, for the person to confirm.
export interface PublishPlan {
  uri: string;
  manifest: Manifest;
  // adds and replaces are paths under the folder. versions holds each replaced file's version.
  adds: string[];
  replaces: string[];
  versions: Map<string, string>;
  bytes: number;
  maxBytes: number;
}

// tooLarge says why a plan can't be sent, or "" when it can.
export function tooLarge(p: PublishPlan): string {
  if (p.maxBytes > 0 && p.bytes > p.maxBytes) {
    return `These files add up to ${mb(p.bytes)}, over the ${mb(p.maxBytes)} this server takes in one publish.`;
  }
  return "";
}

function mb(n: number): string {
  return `${(n / (1 << 20)).toFixed(n < 10 << 20 ? 1 : 0)} MB`;
}

// planPublish reads which of the picked files exist under the folder, without sending any contents.
export async function planPublish(ws: PublishClient, mount: string, path: string, files: Picked): Promise<PublishPlan> {
  const manifest = await manifestOf(stripCommonFolder(files));
  if (manifest.files.length === 0) throw new Error("Nothing to publish: every file picked is hidden.");
  const uri = artifactUri(mount, path);
  const paths = manifest.files.map((f) => f.path);
  const stat = await ws.statMountFiles({ uri, paths });
  const versions = new Map<string, string>();
  const adds: string[] = [];
  const replaces: string[] = [];
  stat.files.forEach((f) => {
    if (f.version) {
      versions.set(f.path, f.version);
      replaces.push(f.path);
    } else {
      adds.push(f.path);
    }
  });
  const bytes = manifest.files.reduce((n, f) => n + Number(f.size), 0);
  return { uri, manifest, adds, replaces, versions, bytes, maxBytes: Number(stat.maxBytes) };
}

// sendPublish writes a confirmed plan. A new file must still be absent and a replaced one must still
// have the version the plan read. The server checks every file before it writes any.
export async function sendPublish(ws: PublishClient, uploads: UploadsClient, plan: PublishPlan, message: string): Promise<WriteMountFilesResponse> {
  const why = tooLarge(plan);
  if (why) throw new Error(why);
  const files = plan.manifest.files.map((f) => {
    const v = plan.versions.get(f.path) ?? "";
    return { path: f.path, sha256: f.sha256, ifMatch: v, ifAbsent: v === "" };
  });
  return withUploads(uploads, plan.manifest, () => ws.writeMountFiles({ uri: plan.uri, message, files }));
}

// changedSince reports a publish the server aborted because files changed after the plan read them.
export function changedSince(err: unknown): boolean {
  return ConnectError.from(err).code === Code.Aborted;
}
