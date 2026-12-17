import { describe, expect, it, vi } from "vitest";
import { create } from "@bufbuild/protobuf";
import { AssignmentSchema } from "@panyam/agni-client/gen/agni/v1/config/naming_pb";
import { ClaimLayer, CompareAssignmentsResponseSchema, ListAssignmentsResponseSchema } from "@panyam/agni-client/gen/agni/v1/webapi/properties_pb";
import { CommitPackDraftResponseSchema, PackDraftSchema } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import { OperationSchema, OperationState } from "@panyam/agni-client/gen/agni/v1/webapi/operations_pb";
import { PackPresenter, type PackClients, type PackState } from "./pack.js";

class MemStorage {
  private m = new Map<string, string>();
  getItem(k: string) {
    return this.m.get(k) ?? null;
  }
  setItem(k: string, v: string) {
    this.m.set(k, v);
  }
  removeItem(k: string) {
    this.m.delete(k);
  }
}

// The properties example's rev 1 under its conventions: the default pack's feedback, and the
// project's rail-prefix, which overlaps feedback on 12V_FB until it yields (agni issue 2423).
function clients(): PackClients & { calls: Record<string, unknown[]> } {
  const calls: Record<string, unknown[]> = {};
  const log = (k: string, v: unknown) => (calls[k] ??= []).push(v);
  return {
    calls,
    property: {
      listAssignments: async () =>
        create(ListAssignmentsResponseSchema, {
          assignments: [
            { assignment: { name: "feedback", match: ["_FB$"], sets: { role: "feedback" } }, layer: ClaimLayer.BUILTIN },
            { assignment: { name: "rail-prefix", match: ["^[0-9]+V"], sets: { role: "rail" } }, layer: ClaimLayer.PROJECT, layerName: "properties" },
          ],
        }),
      compareAssignments: async (req) => {
        log("compare", req);
        return create(CompareAssignmentsResponseSchema, { tables: [{ name: "claim_changes", columns: [{ name: "snapshot" }, { name: "subject" }], rows: [{ cells: ["s", "12V_FB"] }] }] });
      },
    },
    lexicon: {
      listLexicons: async () => ({ lexicons: [{ name: "lexicons/house", title: "House" }] }),
      listLexiconAssignments: async () => ({ assignments: [{ name: "lexicons/house/assignments/zone", assignment: create(AssignmentSchema, { name: "zone", match: ["^Z"], sets: { role: "rail" } }) }] }),
      listLexiconKeys: async () => ({ keys: [{ name: "lexicons/house/keys/zone", spec: { type: "enum", values: ["a", "b"] } as never }] }),
      renderConvention: async (req) => {
        log("renderConvention", req);
        return { filename: "conventions.yaml", contentType: "application/yaml", content: new Uint8Array([1]) };
      },
    },
    drafts: {
      createPackDraft: async (req) => {
        log("create", req);
        return create(PackDraftSchema, { name: `${req.parent}/drafts/${req.draftId}` });
      },
      updatePackDraft: async (req) => {
        log("update", req);
        return create(PackDraftSchema, { name: req.draft.name });
      },
      getPackDraft: async (req) => create(PackDraftSchema, { name: req.name, lastTry: { designs: ["designs/gw"], tables: [{ name: "claim_changes" }] } }),
      tryPackDraft: async () => create(OperationSchema, { name: "operations/1", state: OperationState.RUNNING }),
      commitPackDraft: async (req) => {
        log("commit", req);
        return create(CommitPackDraftResponseSchema, { pack: "lexicons/house", hash: "sha256:x" });
      },
      renderPack: async (req) => {
        log("render", req);
        return { filename: "project.yaml", contentType: "application/yaml", content: new Uint8Array([1]) } as never;
      },
    },
    operations: { waitOperation: async () => create(OperationSchema, { name: "operations/1", state: OperationState.DONE }) },
  };
}

function harness(c = clients(), storage = new MemStorage()) {
  const states: PackState[] = [];
  const download = vi.fn();
  const p = new PackPresenter(c, { setState: (s) => states.push(s) }, {
    snapshot: async () => "snapshots/s",
    convention: async () => null,
    download,
    storage: () => storage as unknown as Storage,
  });
  return { p, c, storage, download, last: () => states[states.length - 1] };
}

describe("PackPresenter", () => {
  it("lists the design's assignments, the default pack's as not editable", async () => {
    const { p, last } = harness();
    await p.reload();
    expect(last().packs.map((x) => x.name)).toEqual(["conventions", "lexicons/house"]);
    expect(last().rows.map((r) => [r.name, r.layer, r.editable])).toEqual([
      ["feedback", "builtin", false],
      ["rail-prefix", "project (properties)", true],
    ]);
  });

  it("makes rail-prefix yield, keeps the draft across a reload, and tries it on this design", async () => {
    const h = harness();
    await h.p.reload();
    h.p.setRanks("rail-prefix", [], ["feedback", "switching"]);
    expect(h.last().draft).toBe(1);
    expect(h.last().rows[1]).toMatchObject({ edited: "put", yieldsTo: ["feedback", "switching"] });
    const again = harness(h.c, h.storage);
    await again.p.reload();
    expect(again.last().draft).toBe(1);
    await again.p.tryHere();
    const sent = h.c.calls.compare[0] as { snapshots: string[]; operations: { op: { case: string; value: { name: string; yieldsTo: string[] } } }[] };
    expect(sent.snapshots).toEqual(["snapshots/s"]);
    expect(sent.operations[0].op.case).toBe("put");
    expect(sent.operations[0].op.value.yieldsTo).toEqual(["feedback", "switching"]);
    expect(again.last()).toMatchObject({ tried: "this design", busy: false });
    expect(again.last().tables?.[0].rows[0].cells).toEqual(["s", "12V_FB"]);
  });

  it("refuses to try a key change on one design", async () => {
    const { p, last } = harness();
    await p.reload();
    p.addKey("zone", "string", []);
    await p.tryHere();
    expect(last().error).toContain("every design");
  });

  it("tries a stored lexicon's draft on every design and commits it", async () => {
    const h = harness();
    await h.p.reload();
    await h.p.open("lexicons/house");
    expect(h.last().rows.map((r) => `${r.kind}:${r.name}`)).toEqual(["assignment:zone", "key:zone"]);
    expect(h.last().canTryAll).toBe(true);
    h.p.remove("assignment", "zone");
    await h.p.tryEverywhere();
    expect(h.last()).toMatchObject({ tried: "designs/gw", busy: false });
    await h.p.tryEverywhere();
    expect(h.c.calls.create).toHaveLength(1);
    expect(h.c.calls.update).toHaveLength(1);
    await h.p.commit();
    expect(h.c.calls.commit).toHaveLength(1);
    expect(h.last().draft).toBe(0);
  });

  it("saves the design's conventions with the draft applied", async () => {
    const h = harness();
    await h.p.reload();
    h.p.addAssignment("zone", "^Z_", { role: "rail" });
    await h.p.save();
    const req = h.c.calls.renderConvention[0] as { conventions: { lexicon: { assign: { name: string }[] } } };
    expect(req.conventions.lexicon.assign.map((a) => a.name)).toEqual(["zone"]);
    expect(h.download).toHaveBeenCalledTimes(1);
  });

  it("saves a stored lexicon through RenderPack", async () => {
    const h = harness();
    await h.p.reload();
    await h.p.open("lexicons/house");
    await h.p.save();
    expect(h.c.calls.render).toEqual([{ name: "lexicons/house" }]);
    expect(h.download).toHaveBeenCalledTimes(1);
  });
});
