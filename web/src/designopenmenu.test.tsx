// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import { DesignSchema } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { designOpenIsland, matchDesigns, type OpenList } from "./designopenmenu.jsx";

const d = (id: string, title: string, series = "", revision = 0) => create(DesignSchema, { name: `designs/${id}`, title, series, revision });

const stored: OpenList = {
  designs: [d("jetson-cut", "Jetson cut", "series/s1", 1), d("jetson-cut-r2", "Jetson cut", "series/s1", 2), d("gateway", "Gateway")],
  seriesTitles: new Map([["series/s1", "Jetson baseboard"]]),
};

// mount puts the server's link in a host, as ViewerPage.html does, and mounts the menu over it.
function mount(current: string, list: OpenList) {
  const el = document.createElement("div");
  el.innerHTML = '<a id="drop-open" class="drop-open" href="/mounts/local/load/">Open files…</a>';
  document.body.appendChild(el);
  const go = vi.fn();
  designOpenIsland(el, null, current, async () => list, go).activate();
  return { el, go };
}

async function openMenu(el: HTMLElement) {
  (el.querySelector('[data-testid="design-open"]') as HTMLButtonElement).click();
  await vi.waitFor(() => expect(el.querySelector('[data-testid="design-open-list"]')).not.toBeNull());
}

beforeEach(() => document.body.replaceChildren());

// agni issue 2569: Open goes to another stored design's viewer page, and local files stay reachable.
describe("the viewer's Open menu", () => {
  it("replaces the Open files link with a button", () => {
    const { el } = mount("", stored);
    expect(el.querySelector('[data-testid="design-open"]')?.textContent).toBe("Open ▾");
    expect(el.querySelector("a.drop-open")).toBeNull();
  });

  it("lists the stored designs by series, marking the open one", async () => {
    const { el } = mount("designs/jetson-cut", stored);
    await openMenu(el);
    await vi.waitFor(() => expect(el.querySelectorAll(".design-open-series").length).toBe(2));
    expect([...el.querySelectorAll(".design-open-series")].map((h) => h.textContent)).toEqual(["Jetson baseboard", "No series"]);
    expect([...el.querySelectorAll(".design-open-item")].map((b) => b.textContent)).toEqual(["Jetson cut @1 (open)", "Jetson cut @2", "Gateway"]);
    expect(el.querySelector('[data-design="designs/jetson-cut"]')?.tagName).toBe("SPAN");
  });

  it("opens a picked design's viewer page", async () => {
    const { el, go } = mount("designs/jetson-cut", stored);
    await openMenu(el);
    await vi.waitFor(() => expect(el.querySelector('button[data-design="designs/gateway"]')).not.toBeNull());
    (el.querySelector('button[data-design="designs/gateway"]') as HTMLButtonElement).click();
    expect(go).toHaveBeenCalledWith("/designs/gateway/view");
  });

  it("filters by title or name", async () => {
    const { el } = mount("", stored);
    await openMenu(el);
    const search = (await vi.waitFor(() => {
      const s = el.querySelector('[data-testid="design-open-search"]');
      expect(s).not.toBeNull();
      return s;
    })) as HTMLInputElement;
    search.value = "GATE";
    search.dispatchEvent(new Event("input", { bubbles: true }));
    await vi.waitFor(() => expect([...el.querySelectorAll(".design-open-item")].map((b) => b.textContent)).toEqual(["Gateway"]));
    search.value = "zzz";
    search.dispatchEvent(new Event("input", { bubbles: true }));
    await vi.waitFor(() => expect(el.querySelector(".design-open-none")?.textContent).toBe("No design matches."));
    expect(matchDesigns(stored.designs, "cut-r2").map((x) => x.name)).toEqual(["designs/jetson-cut-r2"]);
  });

  it("keeps the Load page last, and shows only it on a server with no stored designs", async () => {
    const { el } = mount("", { designs: [], seriesTitles: new Map() });
    await openMenu(el);
    const local = el.querySelector("#drop-open") as HTMLAnchorElement;
    expect(local.textContent).toBe("From your machine…");
    expect(local.getAttribute("href")).toBe("/mounts/local/load/");
    expect(el.querySelector('[data-testid="design-open-search"]')).toBeNull();
    expect(el.querySelectorAll(".design-open-item").length).toBe(0);
  });
});
