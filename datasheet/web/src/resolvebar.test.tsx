// @vitest-environment jsdom
import { describe, it, expect, vi } from "vitest";
import { create } from "@bufbuild/protobuf";
import { DatasheetSchema } from "./gen/agni/v1/param/listing_pb.js";
import { resolveBarIsland } from "./resolvebar.jsx";

function mountBar() {
  const el = document.createElement("div");
  document.body.appendChild(el);
  const onOpen = vi.fn();
  const { island, view } = resolveBarIsland(el, null, onOpen);
  island.activate();
  return { el, view, onOpen };
}

describe("resolve bar", () => {
  it("opens the document a person picks from several", async () => {
    const { el, view, onOpen } = mountBar();
    const row = (pdf: string, title: string, kind = "datasheet") => ({
      mount: "ds",
      path: pdf,
      row: create(DatasheetSchema, { pdf, title, kind }),
    });
    view.setState({
      want: { mpn: "LM1117", symbol: "VIN" },
      found: { kind: "choose", rows: [row("ti/LM1117.pdf", "LM1117 LDO"), row("ti/errata.pdf", "LM1117 errata", "errata")] },
    });
    await vi.waitFor(() => expect(el.querySelectorAll(".rs-choice").length).toBe(2));
    expect(el.querySelector(".rs-kind")?.textContent).toBe("errata");
    (el.querySelectorAll(".rs-choice")[1] as HTMLButtonElement).click();
    expect(onOpen).toHaveBeenCalledWith("ds", "ti/errata.pdf");
  });

  it("says what the listing answered when it names nothing", async () => {
    const { el, view } = mountBar();
    view.setState({ want: { mpn: "XYZ", symbol: "" }, found: { kind: "none", why: "The corpus listing names no document for XYZ." } });
    await vi.waitFor(() => expect(el.querySelector(".rs-note")?.textContent).toContain("names no document for XYZ."));
    expect(el.querySelector(".rs-note")?.textContent).toContain("The draft for XYZ will cite it.");
    expect(el.querySelector(".rs-symbol")).toBeNull();
  });

  // On a team install with no mounted folder, there is no tree to pick a PDF from, so the bar says to
  // add the datasheet and push it (agni issue 2595).
  it("offers Add a datasheet, and drops the tree when nothing is mounted", async () => {
    const { el, view } = mountBar();
    view.setState({ want: { mpn: "FUSB302BMPX", symbol: "VBUS" }, mounted: false, found: { kind: "none", why: "The corpus listing names no document for FUSB302BMPX." } });
    await vi.waitFor(() => expect(el.querySelector(".rs-add-link")).toBeTruthy());
    expect(el.querySelector(".rs-note")?.textContent).not.toContain("tree");
    expect(el.querySelector(".rs-add-link")?.getAttribute("href")).toBe("/datasheets/?add=FUSB302BMPX#add");
    expect(el.querySelector(".rs-add")?.textContent).toContain("agnids push");
  });

  it("names the pushed datasheet it opened", async () => {
    const { el, view } = mountBar();
    view.setState({ want: { mpn: "FUSB302BMPX", symbol: "" }, found: { kind: "pushed", ds: { id: "e".repeat(64), label: "x.pdf", title: "FUSB302B", pdfUri: "" } } });
    await vi.waitFor(() => expect(el.querySelector(".rs-note")?.textContent).toBe("Opened FUSB302B, a datasheet pushed to this server."));
  });
});
