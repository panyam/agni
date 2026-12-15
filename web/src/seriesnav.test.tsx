// @vitest-environment jsdom
import { describe, it, expect, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import type { MessageInitShape } from "@bufbuild/protobuf";
import { DesignSchema, type Design } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { loadSeriesNav, neighbours, seriesNavIsland, type NavClient } from "./seriesnav.jsx";
import type { CompareTarget } from "./comparepicker.js";

const d = (name: string, series: string, revision: number, more: MessageInitShape<typeof DesignSchema> = {}): Design =>
  create(DesignSchema, { name, series, revision, entryUri: `mount://uploads/${name.slice(8)}/mb.tel`, ...more });

// MotherBoard holds DV0 (@1, @2, and @3 archived) and DV1, whose @1 came after DV0 @2.
const designs: Record<string, Design> = {
  "designs/a1": d("designs/a1", "series/sdv0", 1),
  "designs/a2": d("designs/a2", "series/sdv0", 2, { predecessor: "designs/a1" }),
  "designs/a3": d("designs/a3", "series/sdv0", 3, { predecessor: "designs/a2", archived: true }),
  "designs/b1": d("designs/b1", "series/sdv1", 1, { predecessor: "designs/a2" }),
  "designs/b2": d("designs/b2", "series/sdv1", 2, { predecessor: "designs/b1" }),
  "designs/loose": d("designs/loose", "", 0),
};

const client: NavClient = {
  getDesign: async (name) => {
    const found = designs[name];
    if (!found) throw new Error(`no ${name}`);
    return found;
  },
  // Like the server, a series listing leaves archived revisions out.
  listSeriesDesigns: async (series) => Object.values(designs).filter((x) => x.series === series && !x.archived),
  seriesTitle: async (series) => ({ title: series === "series/sdv0" ? "DV0" : "DV1", project: "projects/pmb" }),
  projectTitle: async () => "MotherBoard",
};

beforeEach(() => document.body.replaceChildren());

describe("neighbours", () => {
  it("finds the nearest revision on each side, across gaps", () => {
    const n = neighbours([designs["designs/a1"], designs["designs/b2"], d("designs/x5", "s", 5)], 2);
    expect(n.prev?.name).toBe("designs/a1");
    expect(n.next?.name).toBe("designs/x5");
  });
});

describe("loadSeriesNav", () => {
  it("names the project, the series and the revision, and labels a predecessor in another series by its series", async () => {
    const n = await loadSeriesNav("designs/b1", client);
    expect(n?.projectTitle).toBe("MotherBoard");
    expect(n?.seriesTitle).toBe("DV1");
    expect(n?.design.revision).toBe(1);
    expect(n?.prev).toBeNull();
    expect(n?.next?.name).toBe("designs/b2");
    expect(n?.predecessor?.name).toBe("designs/a2");
    expect(n?.predecessorLabel).toBe("DV0 @2");
  });

  it("labels a predecessor in the same series by its revision, and skips an archived next revision", async () => {
    const n = await loadSeriesNav("designs/a2", client);
    expect(n?.predecessorLabel).toBe("@1");
    expect(n?.prev?.name).toBe("designs/a1");
    expect(n?.next).toBeNull();
  });

  it("shows nothing for a design in no series, or a git revision", async () => {
    expect(await loadSeriesNav("designs/loose", client)).toBeNull();
    expect(await loadSeriesNav("designs/a2@v1", client)).toBeNull();
  });
});

describe("seriesNavIsland", () => {
  it("links the neighbours and compares against the predecessor in one click", async () => {
    const el = document.createElement("span");
    document.body.appendChild(el);
    const picked: CompareTarget[] = [];
    seriesNavIsland(el, null, "designs/b1", ["rulesets/team"], (t) => picked.push(t), (n) => loadSeriesNav(n, client)).activate();
    await expect.poll(() => el.querySelector("[data-testid=series-nav]")).not.toBeNull();
    expect(el.textContent).toContain("MotherBoard / DV1 @1");
    expect(el.querySelector("[data-testid=series-prev]")).toBeNull();
    expect(el.querySelector("[data-testid=series-next]")?.getAttribute("href")).toBe("/designs/b2/view?ruleset=team");
    const button = el.querySelector<HTMLButtonElement>("[data-testid=compare-predecessor]");
    expect(button?.textContent).toBe("Compare with DV0 @2");
    button?.click();
    expect(picked).toEqual([{ mount: "uploads", path: "a2/mb.tel", design: "designs/a2" }]);
  });

  it("marks an archived revision", async () => {
    const el = document.createElement("span");
    document.body.appendChild(el);
    seriesNavIsland(el, null, "designs/a3", [], () => {}, (n) => loadSeriesNav(n, client)).activate();
    await expect.poll(() => el.querySelector(".series-archived")?.textContent).toBe("archived");
    expect(el.querySelector("[data-testid=series-prev]")?.getAttribute("href")).toBe("/designs/a2/view");
  });
});
