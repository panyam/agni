import { describe, it, expect } from "vitest";
import { Code, ConnectError } from "@connectrpc/connect";
import { create } from "@bufbuild/protobuf";
import { BlobsMissingSchema } from "@panyam/agni-client/gen/agni/v1/webapi/snapshot_pb";
import { DesignSchema } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { ArtifactSchema, ArtifactType } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import { addArtifact, extendsWords, slotId, groupBySeries, importFolder, leftOutOf, nextArtifactId, libraryRoute, libraryUrl, manifestOf, missingUnread, pickedFolder, pickWords, roundWords, sizeWords, stripCommonFolder, summarize, unreadWords, withUploads, type Picked, type Round } from "./libraryupload.js";

const bytes = (s: string) => new TextEncoder().encode(s);

function blobsMissing(hashes: string[], unread: string[] = []): ConnectError {
  return new ConnectError("contents missing", Code.FailedPrecondition, undefined, [{ desc: BlobsMissingSchema, value: { sha256: hashes, unread } }]);
}

describe("stripCommonFolder", () => {
  it("drops the folder a dropped folder's files share, and leaves loose files alone", () => {
    expect(Object.keys(stripCommonFolder({ "bb/a.kicad_sch": bytes("a"), "bb/sub/b.kicad_sch": bytes("b") })).sort()).toEqual(["a.kicad_sch", "sub/b.kicad_sch"]);
    expect(Object.keys(stripCommonFolder({ "a.edn": bytes("a"), "bb/b.edn": bytes("b") })).sort()).toEqual(["a.edn", "bb/b.edn"]);
  });
});

// agni issue 2568: a new design with no title takes its folder's name.
describe("pickedFolder", () => {
  it("names the folder every picked path shares, and nothing for loose files", () => {
    expect(pickedFolder({ "jetson-cut/a.kicad_sch": bytes("a"), "jetson-cut/sub/b.kicad_sch": bytes("b") })).toBe("jetson-cut");
    expect(pickedFolder({ "a.edn": bytes("a"), "bb/b.edn": bytes("b") })).toBe("");
    expect(pickedFolder({ "a.edn": bytes("a") })).toBe("");
    expect(pickedFolder({})).toBe("");
  });
});

describe("manifestOf", () => {
  it("hashes each file and leaves hidden ones out", async () => {
    const m = await manifestOf({ "a.edn": bytes("abc"), ".git/config": bytes("x"), "sub/.hidden": bytes("y") });
    expect(m.files.map((f) => f.path)).toEqual(["a.edn"]);
    // sha256("abc")
    expect(m.files[0].sha256).toBe("sha256:ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad");
    expect(m.files[0].size).toBe(3n);
    expect(m.byHash.get(m.files[0].sha256)).toEqual(bytes("abc"));
  });
});

describe("withUploads", () => {
  it("uploads the contents the server asks for, then writes again", async () => {
    const m = await manifestOf({ "a.edn": bytes("a"), "b.edn": bytes("b") });
    const asked = [m.files[1].sha256];
    const sent: Uint8Array[][] = [];
    let calls = 0;
    const got = await withUploads({ uploadBlobs: async ({ contents }) => sent.push(contents) }, m, async () => {
      calls++;
      if (calls === 1) throw blobsMissing(asked);
      return "written";
    });
    expect(got).toBe("written");
    expect(calls).toBe(2);
    expect(sent).toEqual([[bytes("b")]]);
  });

  // agni issue 2204: an import asks in rounds, a root sheet before the sheets it names.
  it("keeps uploading while each answer asks for contents not sent yet, and tells each round", async () => {
    const m = await manifestOf({ "bb.kicad_sch": bytes("root"), "sub.kicad_sch": bytes("child"), "README.md": bytes("notes") });
    const h = (p: string) => m.files.find((f) => f.path === p)!.sha256;
    const answers = [blobsMissing([h("bb.kicad_sch")], ["README.md", "sub.kicad_sch"]), blobsMissing([h("sub.kicad_sch")], ["README.md"])];
    const sent: Uint8Array[][] = [];
    const rounds: Round[] = [];
    let calls = 0;
    const got = await withUploads(
      { uploadBlobs: async ({ contents }) => sent.push(contents) },
      m,
      async () => {
        const a = answers[calls++];
        if (a) throw a;
        return "written";
      },
      (r) => rounds.push(r),
    );
    expect(got).toBe("written");
    expect(calls).toBe(3);
    expect(sent).toEqual([[bytes("root")], [bytes("child")]]);
    expect(rounds).toEqual([
      { files: 1, bytes: 4, unread: ["README.md", "sub.kicad_sch"] },
      { files: 1, bytes: 5, unread: ["README.md"] },
    ]);
  });

  it("passes the server's error on when it asks again for contents already sent", async () => {
    const m = await manifestOf({ "a.edn": bytes("a") });
    let uploads = 0;
    await expect(
      withUploads({ uploadBlobs: async () => uploads++ }, m, async () => {
        throw blobsMissing([m.files[0].sha256]);
      }),
    ).rejects.toThrow("contents missing");
    expect(uploads).toBe(1);
  });

  it("passes any other error through without uploading", async () => {
    const m = await manifestOf({ "a.edn": bytes("a") });
    let uploads = 0;
    await expect(
      withUploads({ uploadBlobs: async () => uploads++ }, m, async () => {
        throw new ConnectError("no such design", Code.NotFound);
      }),
    ).rejects.toThrow("no such design");
    expect(uploads).toBe(0);
  });
});

describe("importFolder", () => {
  it("sends a dropped folder's files by their paths inside it", async () => {
    const seen: string[][] = [];
    const files: Picked = { "bb-1.1.3/bb.kicad_sch": bytes("s"), "bb-1.1.3/bb.kicad_pcb": bytes("p") };
    await importFolder(
      {
        importDesignFiles: async (req) => {
          seen.push(req.files.map((f) => f.path));
          return { artifacts: [], unread: [] } as never;
        },
        updateArtifact: async () => ({}) as never,
      },
      { uploadBlobs: async () => undefined },
      "designs/bb",
      files,
    );
    expect(seen).toEqual([["bb.kicad_pcb", "bb.kicad_sch"]]);
  });
});

describe("adding one artifact (agni issue 2205)", () => {
  it("names a new artifact by its kind, past the ones already there", () => {
    expect(nextArtifactId("board", [])).toBe("board");
    expect(nextArtifactId("board", ["board", "board-2", "schematic"])).toBe("board-3");
    expect(nextArtifactId("other", ["files"])).toBe("files-2");
  });

  it("writes a slot's upload over the artifact it holds, or names a new one (agni issue 2218)", () => {
    const art = (name: string, type: ArtifactType) => create(ArtifactSchema, { name: `designs/g/artifacts/${name}`, type });
    expect(slotId("board", [art("pcb", ArtifactType.BOARD)])).toBe("pcb");
    expect(slotId("board", [art("board", ArtifactType.OTHER)])).toBe("board-2");
    expect(slotId("schematic", [art("pcb", ArtifactType.BOARD)])).toBe("schematic");
  });

  it("sends the picked files as one artifact of the kind, never grouped", async () => {
    const seen: unknown[] = [];
    await addArtifact(
      {
        importDesignFiles: async () => {
          throw new Error("an added artifact is never grouped");
        },
        updateArtifact: async (req) => {
          seen.push({ name: req.artifact.name, paths: req.artifact.files.map((f) => f.path), allowMissing: req.allowMissing, expectType: req.expectType });
          return {} as never;
        },
      },
      { uploadBlobs: async () => undefined },
      "designs/glasgow",
      "board",
      "board",
      { "glasgow/glasgow.kicad_pcb": bytes("p"), "glasgow/glasgow.kicad_pro": bytes("{}") },
    );
    expect(seen).toEqual([{ name: "designs/glasgow/artifacts/board", paths: ["glasgow.kicad_pcb", "glasgow.kicad_pro"], allowMissing: true, expectType: ArtifactType.BOARD }]);
  });
});

describe("what a pick and an import say (agni issue 2204)", () => {
  it("counts a pick's files and bytes as it will go, with hidden files apart", () => {
    const s = summarize({ "bb/a.kicad_sch": bytes("abc"), "bb/b.kicad_pcb": new Uint8Array(3 << 20), "bb/.git/config": bytes("x") });
    expect(s).toEqual({ files: 2, bytes: 3 + (3 << 20), hidden: 1 });
    expect(pickWords(s)).toBe("2 files, 3 MB. 1 hidden file stays behind");
    expect(pickWords({ files: 1, bytes: 512, hidden: 0 })).toBe("1 file, 512 bytes");
    expect(sizeWords(1536)).toBe("1.5 KB");
  });

  it("says what a round sends and what stays behind", () => {
    expect(roundWords({ files: 18, bytes: 12 << 20, unread: ["README.md", "a.png", "b.png", "c.png", "d.png"] })).toBe("Sending 18 files, 12 MB. 5 files no reader opens stay behind…");
    expect(roundWords({ files: 1, bytes: 10, unread: [] })).toBe("Sending 1 file, 10 bytes…");
    expect(unreadWords([])).toBe("");
    expect(unreadWords(["README.md", "a.png", "b.png", "c.png", "d.png"])).toBe("Left out 5 files no reader opens: README.md, a.png, b.png and 2 more.");
  });

  // agni issue 2607
  it("says when the design.yaml extends a project the upload did not hold", () => {
    expect(extendsWords("")).toBe("");
    expect(extendsWords("../../project.yaml")).toBe(
      "The design.yaml extends ../../project.yaml, which the upload did not hold, so the design reads without it. A project's default libraries, on its project page, give its designs that project's lexicon and symbols.",
    );
  });

  it("reads the unread paths a BlobsMissing names", () => {
    expect(missingUnread(blobsMissing(["sha256:1"], ["README.md"]))).toEqual(["README.md"]);
    expect(missingUnread(new ConnectError("no", Code.NotFound))).toEqual([]);
  });
});

describe("groupBySeries", () => {
  it("puts named series first, by name, then the designs in none", () => {
    const d = (name: string, series: string) => create(DesignSchema, { name, series });
    const groups = groupBySeries([d("designs/x", ""), d("designs/b2", "b"), d("designs/a1", "a"), d("designs/b1", "b")]);
    expect(groups.map((g) => [g.series, g.designs.map((x) => x.name)])).toEqual([
      ["a", ["designs/a1"]],
      ["b", ["designs/b2", "designs/b1"]],
      ["", ["designs/x"]],
    ]);
  });

  it("lists a series' designs by revision number", () => {
    const d = (name: string, revision: number) => create(DesignSchema, { name, series: "series/s", revision });
    expect(groupBySeries([d("designs/c", 3), d("designs/a", 1), d("designs/b", 2)])[0].designs.map((x) => x.name)).toEqual(["designs/a", "designs/b", "designs/c"]);
  });
});

describe("libraryRoute", () => {
  it("reads the list and a design from the URL, and libraryUrl writes one back", () => {
    expect(libraryRoute("/designs/")).toEqual({ kind: "list" });
    expect(libraryRoute("/designs")).toEqual({ kind: "list" });
    expect(libraryRoute("/designs/bb-1.1.3")).toEqual({ kind: "design", id: "bb-1.1.3" });
    expect(libraryRoute(libraryUrl("bb-1.1.3") + "/")).toEqual({ kind: "design", id: "bb-1.1.3" });
  });
});

// agni issue 2212: an artifact's upload says what the server left out, as its last round split it.
describe("leftOutOf", () => {
  it("keeps the last round's unread files and passes each round on as words", () => {
    const said: string[] = [];
    const rounds = leftOutOf((s) => said.push(s));
    expect(rounds.unread()).toEqual([]);
    rounds.onRound({ files: 1, bytes: 10, unread: ["README.md", "sub/power.kicad_sch"] });
    rounds.onRound({ files: 1, bytes: 10, unread: ["README.md"] });
    expect(rounds.unread()).toEqual(["README.md"]);
    expect(said).toHaveLength(2);
    expect(said[1]).toMatch(/^Sending 1 file, .*1 file no reader opens stays behind/);
  });
});
