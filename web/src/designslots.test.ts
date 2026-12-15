import { describe, it, expect, vi, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import { ArtifactSchema, ArtifactType } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import { OperationSchema, OperationState } from "@panyam/agni-client/gen/agni/v1/webapi/operations_pb";
import type { OperationsClient } from "./preparing.js";

const fake = vi.hoisted(() => ({ features: [] as string[], updated: [] as unknown[], unread: [] as string[], calls: 0 }));
vi.mock("./api.js", () => ({
  serverClient: () => ({ getServerInfo: async () => ({ features: fake.features }) }),
  designClient: () => ({
    updateArtifact: async (req: { artifact: { name: string; files: { sha256: string }[] }; expectType?: number }) => {
      // The first write of an upload with unread files asks for the rest and names those it leaves out.
      if (fake.unread.length && fake.calls++ === 0) {
        throw new ConnectError("blobs missing", Code.FailedPrecondition, undefined, [
          { desc: BlobsMissingSchema, value: { sha256: req.artifact.files.map((f) => f.sha256), unread: fake.unread } },
        ]);
      }
      fake.updated.push({ name: req.artifact.name, expectType: req.expectType });
      return {};
    },
  }),
  uploadsClient: () => ({ uploadBlobs: async () => undefined }),
  operationsClient: () => ({ listOperations: async () => ({ operations: [] }) }),
}));
import { Code, ConnectError } from "@connectrpc/connect";
import { BlobsMissingSchema } from "@panyam/agni-client/gen/agni/v1/webapi/snapshot_pb";
import { forgetFeatures, keepAddNote, storedFilesControl, takeAddNote, type NoteStorage, type StoredClient } from "./designslots.jsx";

const client = (readOnly: boolean): StoredClient => ({
  getDesign: async () => ({ readOnly }),
  listArtifacts: async () => ({ artifacts: [create(ArtifactSchema, { name: "designs/g/artifacts/pcb", type: ArtifactType.BOARD })], nextPageToken: "" }),
});

// memoryNotes is a sessionStorage for the add note.
function memoryNotes(): NoteStorage & { items: Map<string, string> } {
  const items = new Map<string, string>();
  return { items, getItem: (k) => items.get(k) ?? null, setItem: (k, v) => void items.set(k, v), removeItem: (k) => void items.delete(k) };
}

beforeEach(() => {
  fake.features = ["design_files", "design_store"];
  fake.updated = [];
  fake.unread = [];
  fake.calls = 0;
  vi.stubGlobal("sessionStorage", memoryNotes());
  forgetFeatures();
});

// agni issue 2219: the viewer changes a stored design's files only where the design page could.
describe("storedFilesControl", () => {
  it("offers no slots for a revision, a mounted design or a server that keeps no files", async () => {
    expect(await storedFilesControl("designs/g@v1", [], vi.fn(), client(false))).toBeUndefined();
    expect(await storedFilesControl("designs/g", [], vi.fn(), client(true))).toBeUndefined();
    // A frozen revision takes no artifact write (agni issue 2434).
    expect(await storedFilesControl("designs/g", [], vi.fn(), { ...client(false), getDesign: async () => ({ readOnly: false, freezeTime: { seconds: 1n } }) })).toBeUndefined();
    expect(await storedFilesControl("designs/g", [], vi.fn(), client(false))).toBeDefined();
    fake.features = ["design_store"];
    forgetFeatures();
    expect(await storedFilesControl("designs/g", [], vi.fn(), client(false))).toBeUndefined();
  });

  it("writes an upload over the slot's artifact, then opens the design's current version under its rule sets", async () => {
    const go = vi.fn();
    const c = await storedFilesControl("designs/g", ["rulesets/house"], go, client(false));
    await c!.upload("board", { "g.kicad_pcb": new TextEncoder().encode("(kicad_pcb)") });
    expect(fake.updated).toEqual([{ name: "designs/g/artifacts/pcb", expectType: ArtifactType.BOARD }]);
    expect(go).toHaveBeenCalledWith("/designs/g/view?ruleset=house");
  });

  // agni issue 2318: the upload waits on the write's preparation before it opens the new version.
  it("opens the design only once its preparation is done, and stays when it failed", async () => {
    const ops = (end: OperationState): OperationsClient & { log: string[] } => {
      const log: string[] = [];
      let listed = 0;
      return {
        log,
        listOperations: async () => {
          listed++;
          // The first list is the page's pickup on load, before any upload.
          return { operations: listed === 1 ? [] : [create(OperationSchema, { name: "operations/1-a", design: "designs/g", state: OperationState.RUNNING })] };
        },
        waitOperation: async () => {
          log.push("waited");
          return create(OperationSchema, { name: "operations/1-a", design: "designs/g", state: end, error: "no board" });
        },
      };
    };
    const go = vi.fn((_u: string) => undefined);
    const done = ops(OperationState.DONE);
    const c = await storedFilesControl("designs/g", [], (u) => {
      done.log.push("opened");
      go(u);
    }, client(false), done);
    await c!.upload("board", { "g.kicad_pcb": new Uint8Array([1]) });
    expect(done.log).toEqual(["waited", "opened"]);

    const failed = ops(OperationState.FAILED);
    const stay = vi.fn();
    const f = await storedFilesControl("designs/g", [], stay, client(false), failed);
    await f!.upload("board", { "g.kicad_pcb": new Uint8Array([1]) });
    expect(stay).not.toHaveBeenCalled();
    expect(f!.preparing!.words()).toBe("Preparing the design failed: no board");
  });

  it("does not move the page when the server refuses the files", async () => {
    const go = vi.fn();
    const c = await storedFilesControl("designs/g", [], go, { ...client(false), listArtifacts: async () => Promise.reject(new Error("gone")) });
    await expect(c!.upload("board", { "g.kicad_pcb": new Uint8Array([1]) })).rejects.toThrow("gone");
    expect(go).not.toHaveBeenCalled();
  });
});

// agni issue 2569: the viewer's Add menu adds a symbol library beside the design's others, and says
// what it did after the reload that opens the new version.
describe("adding from the viewer", () => {
  it("adds a symbol library as a new artifact rather than over one the design holds", async () => {
    const held = [
      create(ArtifactSchema, { name: "designs/g/artifacts/pcb", type: ArtifactType.BOARD }),
      create(ArtifactSchema, { name: "designs/g/artifacts/symbols", type: ArtifactType.SYMBOLS }),
    ];
    const c = await storedFilesControl("designs/g", [], vi.fn(), { ...client(false), listArtifacts: async () => ({ artifacts: held, nextPageToken: "" }) });
    await c!.upload("symbols", { "lib/a.sym": new Uint8Array([1]) });
    expect(fake.updated).toEqual([{ name: "designs/g/artifacts/symbols-2", expectType: ArtifactType.SYMBOLS }]);
  });

  it("keeps a note of what it added and what the server left out, for the page it opens", async () => {
    fake.unread = ["notes.txt"];
    const go = vi.fn();
    const rounds: string[] = [];
    const c = await storedFilesControl("designs/g", [], go, { ...client(false), listArtifacts: async () => ({ artifacts: [], nextPageToken: "" }) });
    const out = await c!.upload("board", { "g.kicad_pcb": new Uint8Array([1]), "notes.txt": new Uint8Array([2]) }, (s) => rounds.push(s));
    expect(out).toEqual({ failed: false, words: "Added the board in g. Left out 1 file no reader opens: notes.txt." });
    expect(rounds).toEqual(["Sending 2 files, 2 bytes. 1 file no reader opens stays behind…"]);
    expect(go).toHaveBeenCalledWith("/designs/g/view");
    expect(takeAddNote("designs/g")).toBe("Added the board in g. Left out 1 file no reader opens: notes.txt.");
    expect(takeAddNote("designs/g")).toBe("");
  });

  it("says it replaced a slot the design held", async () => {
    const c = await storedFilesControl("designs/g", [], vi.fn(), client(false));
    expect((await c!.upload("board", { "g.kicad_pcb": new Uint8Array([1]) })).words).toBe("Replaced the board in g.");
  });

  it("answers why preparing failed, and keeps no note", async () => {
    const ops: OperationsClient = {
      listOperations: async () => ({ operations: [create(OperationSchema, { name: "operations/1-a", design: "designs/g", state: OperationState.FAILED, error: "no board" })] }),
      waitOperation: async () => Promise.reject(new Error("finished operations are not waited on")),
    };
    const go = vi.fn();
    const c = await storedFilesControl("designs/g", [], go, client(false), ops);
    const out = await c!.upload("board", { "g.kicad_pcb": new Uint8Array([1]) });
    expect(out).toEqual({ failed: true, words: "The server took the board. Preparing the design failed: no board" });
    expect(go).not.toHaveBeenCalled();
    expect(takeAddNote("designs/g")).toBe("");
  });

  it("gives a note only to the page of the design it names", () => {
    const store = memoryNotes();
    keepAddNote("designs/g", "Added the board in g.", store);
    expect(takeAddNote("designs/h", store)).toBe("");
    expect(store.items.size).toBe(0);
  });
});
