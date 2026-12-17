import { describe, it, expect } from "vitest";
import { Code, ConnectError } from "@connectrpc/connect";
import { create } from "@bufbuild/protobuf";
import { BlobsMissingSchema, type SnapshotFile } from "@panyam/agni-client/gen/agni/v1/webapi/snapshot_pb";
import { DesignSchema } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { ReportSchema } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import { RuleSetSchema } from "@panyam/agni-client/gen/agni/v1/webapi/rulesets_pb";
import { designViewUrl, diffUrl, findingUrl, importKept, keptPageOf, keptSectionUrl, keptUrl, projectUrl, reportState, resolvedConfig, seriesUrl, storeRoute, whereOf } from "./storepages.js";
import { LEXICONS, RULE_SETS } from "./keptkinds.js";
import { moveUp } from "./storepanels.jsx";

const bytes = (s: string) => new TextEncoder().encode(s);

describe("storeRoute", () => {
  it("reads the list or one resource under each of the prefixes", () => {
    expect(storeRoute("/designs/")).toEqual({ kind: "designs" });
    expect(storeRoute("/designs/bb-1.1.3")).toEqual({ kind: "design", id: "bb-1.1.3" });
    expect(storeRoute("/projects/")).toEqual({ kind: "projects" });
    expect(storeRoute("/series/s4qd2m7x")).toEqual({ kind: "series", id: "s4qd2m7x" });
    expect(storeRoute("/series/")).toEqual({ kind: "projects" });
    expect(seriesUrl("s4qd2m7x")).toBe("/series/s4qd2m7x");
    expect(storeRoute(projectUrl("bench") + "/")).toEqual({ kind: "project", id: "bench" });
    expect(storeRoute("/packs/jetson")).toEqual({ kind: "designs" });
    expect(storeRoute("/rulesets/")).toEqual({ kind: "rulesets" });
    expect(storeRoute(keptUrl(RULE_SETS, "jetson"))).toEqual({ kind: "ruleset", id: "jetson", section: "" });
    expect(storeRoute(keptSectionUrl(RULE_SETS, "jetson", "group-kinds"))).toEqual({ kind: "ruleset", id: "jetson", section: "group-kinds" });
    expect(storeRoute(keptUrl(LEXICONS, "jetson"))).toEqual({ kind: "lexicon", id: "jetson", section: "" });
    expect(storeRoute(keptSectionUrl(LEXICONS, "jetson", "keys"))).toEqual({ kind: "lexicon", id: "jetson", section: "keys" });
    expect(keptSectionUrl(LEXICONS, "jetson", "overview")).toBe("/lexicons/jetson");
    expect(storeRoute("/libraries/")).toEqual({ kind: "designs" });
    expect(storeRoute("/libraries/jetson")).toEqual({ kind: "designs" });
    expect(keptPageOf("lexicons/mb")).toBe("/lexicons/mb");
    expect(keptPageOf("rulesets/team")).toBe("/rulesets/team");
  });
});

describe("whereOf", () => {
  it("names the mount a read-only design is in, and nothing for a stored one", () => {
    expect(whereOf(create(DesignSchema, { uri: "mount://uploads/bb/r", readOnly: false }))).toBe("");
    expect(whereOf(create(DesignSchema, { uri: "mount://tut/designs/g", readOnly: true }))).toBe("tut");
  });
});

describe("reportState", () => {
  it("says current, or what changed since the report ran", () => {
    expect(reportState(create(ReportSchema, {}))).toBe("current");
    expect(reportState(create(ReportSchema, { designChanged: true, readConfigChanged: ["lexicons/b"], ruleSetsChanged: ["rulesets/a"] }))).toBe("run on earlier design files; lexicons/b changed since; rulesets/a changed since");
  });
});

describe("diffUrl", () => {
  // Both designs go by name, so the viewer reads each with its project and prepared parts (agni issue
  // 2566). A serving replica refuses a design read by its files alone.
  it("opens the first design by name against the second, also by name", () => {
    const a = create(DesignSchema, { name: "designs/bb-1.1.3", entryUri: "mount://uploads/bb-1.1.3/r3/schematic/bb.kicad_sch" });
    const b = create(DesignSchema, { name: "designs/bb-1.1.2", entryUri: "mount://uploads/bb-1.1.2/r2/schematic/bb.kicad_sch" });
    expect(diffUrl(a, b)).toBe("/designs/bb-1.1.3/view?against=designs%2Fbb-1.1.2");
    expect(diffUrl(a, create(DesignSchema, {}))).toBe("");
  });
});

describe("designViewUrl", () => {
  it("names the design and each rule set in order, as the server's redirect reads them", () => {
    expect(designViewUrl("designs/bb-1.1.3", ["rulesets/jetson", "rulesets/house"])).toBe("/designs/bb-1.1.3/view?ruleset=jetson&ruleset=house");
    expect(designViewUrl("designs/bb", [])).toBe("/designs/bb/view");
  });
});

describe("findingUrl", () => {
  it("opens the finding's verdict under the report's rule sets, and nothing for a finding with no verdict", () => {
    expect(findingUrl("designs/bb", ["rulesets/jetson"], { rule: "r", verdictIds: ["r:(net:A,net:B)"] })).toBe("/designs/bb/view?ruleset=jetson&verdict=r%3A%28net%3AA%2Cnet%3AB%29&rule=r");
    expect(findingUrl("designs/bb", [], { rule: "r", verdictIds: ["r:(net:A)"] })).toBe("/designs/bb/view?verdict=r%3A%28net%3AA%29&rule=r");
    expect(findingUrl("designs/bb", [], { rule: "r", verdictIds: [] })).toBe("");
  });
});

describe("importKept", () => {
  it("uploads what each answer asks for until the server keeps the rule set", async () => {
    const files = { "proj/project.yaml": bytes("name: house\n"), "proj/profiles/can.yaml": bytes("name: can\n"), "proj/designs/g/g.edn": bytes("(edif g)") };
    const sent: SnapshotFile[][] = [];
    const uploaded: string[] = [];
    let calls = 0;
    const packs = {
      importFiles: async (req: { files: SnapshotFile[] }) => {
        sent.push(req.files);
        calls++;
        const byPath = new Map(req.files.map((f) => [f.path, f.sha256]));
        if (calls === 1) throw new ConnectError("missing", Code.FailedPrecondition, undefined, [{ desc: BlobsMissingSchema, value: { sha256: [byPath.get("project.yaml")!] } }]);
        if (calls === 2) throw new ConnectError("missing", Code.FailedPrecondition, undefined, [{ desc: BlobsMissingSchema, value: { sha256: [byPath.get("profiles/can.yaml")!] } }]);
        return create(RuleSetSchema, { name: "rulesets/house" });
      },
    };
    const uploads = {
      uploadBlobs: async (req: { contents: Uint8Array[] }) => {
        uploaded.push(...req.contents.map((b) => new TextDecoder().decode(b)));
      },
    };
    const made = await importKept(packs, uploads, { id: "", title: "" }, files);
    expect(made.name).toBe("rulesets/house");
    expect(calls).toBe(3);
    expect(uploaded).toEqual(["name: house\n", "name: can\n"]);
    expect(sent[0].map((f) => f.path)).toEqual(["designs/g/g.edn", "profiles/can.yaml", "project.yaml"]);
  });

  it("passes an error that names no contents on", async () => {
    const packs = {
      importFiles: async () => {
        throw new ConnectError("no project.yaml", Code.InvalidArgument);
      },
    };
    await expect(importKept(packs, { uploadBlobs: async () => undefined }, { id: "", title: "" }, { "a.txt": bytes("a") })).rejects.toThrow(/no project.yaml/);
  });
});

describe("moveUp", () => {
  it("swaps an item with the one before it", () => {
    expect(moveUp(["a", "b", "c"], 2)).toEqual(["a", "c", "b"]);
  });
});


// A lexicon, a BOM mapping and a part list each have a list page and a page per record, at their
// resources' names (agni issue 2677).
describe("the read config's kinds' pages", () => {
  it("routes each kind's list and one record's sections", () => {
    expect(storeRoute("/lexicons/")).toEqual({ kind: "lexicons" });
    expect(storeRoute("/lexicons/house/keys")).toEqual({ kind: "lexicon", id: "house", section: "keys" });
    expect(storeRoute("/bomMappings/team")).toEqual({ kind: "bomMapping", id: "team", section: "" });
    expect(storeRoute("/partLists/approved/draft")).toEqual({ kind: "partList", id: "approved", section: "draft" });
  });

  it("routes symbol packs and modules, each at its resources' name (agni issue 2683)", () => {
    expect(storeRoute("/symbolPacks/")).toEqual({ kind: "symbolPacks" });
    expect(storeRoute("/symbolPacks/house/symbols")).toEqual({ kind: "symbolPack", id: "house", section: "symbols" });
    expect(storeRoute("/modules/house")).toEqual({ kind: "module", id: "house", section: "" });
    expect(keptPageOf("symbolPacks/house@3f2a9c1b7d0e")).toBe("/symbolPacks/house");
    expect(keptPageOf("modules/house")).toBe("/modules/house");
  });

  it("links each reference to its kind's page, without its version", () => {
    expect(keptPageOf("lexicons/house@3f2a9c1b7d0e")).toBe("/lexicons/house");
    expect(keptPageOf("bomMappings/team")).toBe("/bomMappings/team");
    expect(keptPageOf("partLists/approved")).toBe("/partLists/approved");
    expect(keptPageOf("rulesets/jetson")).toBe("/rulesets/jetson");
  });
});

// A design's page lists what it reads under by kind, each field from the design when it sets it, else
// from its project, and a list whole from one place (agni issue 2678).
describe("resolvedConfig", () => {
  it("takes each field from the design, else its project", () => {
    const project = { readConfig: { lexicon: "lexicons/house", bomMapping: "bomMappings/team", partList: "", symbolPacks: ["symbolPacks/a", "symbolPacks/b"] }, checkConfig: { ruleSets: ["rulesets/house"], modules: [] } };
    const design = { readConfig: { lexicon: "lexicons/board", bomMapping: "", partList: "partLists/x", symbolPacks: ["symbolPacks/c"] } };
    expect(resolvedConfig(design, project).map((r) => `${r.kind}|${r.ref}|${r.from}`)).toEqual([
      "Lexicon|lexicons/board|design",
      "BOM mapping|bomMappings/team|project",
      "Part list|partLists/x|design",
      "Symbol pack|symbolPacks/c|design",
      "Rule set|rulesets/house|project",
    ]);
    expect(resolvedConfig({})).toEqual([]);
  });
});
