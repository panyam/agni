import { describe, it, expect } from "vitest";
import { parseDsUrl, dsToUrl, emptyDs, hasDatasheet, parsePushedUrl, parseResolveUrl, parseTranscribeUrl, pushedToUrl, resolveToUrl, transcribeToUrl } from "./dsrouter.js";

describe("dsrouter", () => {
  it("round-trips a datasheet location", () => {
    const loc = { mount: "ds", path: "ti/LM1117.pdf" };
    expect(dsToUrl(loc)).toBe("/datasheets/mounts/ds/ti/LM1117.pdf");
    expect(parseDsUrl(dsToUrl(loc))).toEqual(loc);
  });

  it("treats bare /datasheets as the empty location", () => {
    expect(parseDsUrl("/datasheets/")).toEqual(emptyDs());
    expect(dsToUrl(emptyDs())).toBe("/datasheets/");
  });

  it("ignores the viewer's /mounts/ URLs (the two codecs never cross-parse)", () => {
    expect(parseDsUrl("/mounts/ds/x.kicad_sch")).toEqual(emptyDs());
    expect(hasDatasheet(parseDsUrl("/mounts/ds/x.kicad_sch"))).toBe(false);
  });

  it("percent-encodes and decodes unsafe path characters", () => {
    const loc = { mount: "d s", path: "a b/c.pdf" };
    const url = dsToUrl(loc);
    expect(url).toBe("/datasheets/mounts/d%20s/a%20b/c.pdf");
    expect(parseDsUrl(url)).toEqual(loc);
  });

  it("needs a mount and at least one path segment", () => {
    expect(parseDsUrl("/datasheets/mounts/onlymount")).toEqual(emptyDs());
  });

  it("round-trips a part and the parameter a person is asked for", () => {
    const r = { mpn: "RP2040", symbol: "IOVDD" };
    expect(resolveToUrl(r)).toBe("/datasheets/resolve/RP2040/IOVDD");
    expect(parseResolveUrl(resolveToUrl(r))).toEqual(r);
  });

  it("resolves a part with no parameter named", () => {
    expect(resolveToUrl({ mpn: "LM1117", symbol: "" })).toBe("/datasheets/resolve/LM1117");
    expect(parseResolveUrl("/datasheets/resolve/LM1117")).toEqual({ mpn: "LM1117", symbol: "" });
  });

  it("encodes a part number with a slash or a space", () => {
    const r = { mpn: "LM1117MP-3.3/NOPB", symbol: "V IN" };
    const url = resolveToUrl(r);
    expect(url).toBe("/datasheets/resolve/LM1117MP-3.3%2FNOPB/V%20IN");
    expect(parseResolveUrl(url)).toEqual(r);
  });

  // agni issue 2633: a needs row names the part's maker, so a draft started from it names it too.
  it("round-trips the maker a link knows, and names none it doesn't", () => {
    const r = { mpn: "TXB0104PWR", symbol: "VCCA", maker: "Texas Instruments" };
    const url = resolveToUrl(r);
    expect(url).toBe("/datasheets/resolve/TXB0104PWR/VCCA?maker=Texas+Instruments");
    const at = new URL(url, "https://example.test");
    expect(parseResolveUrl(at.pathname, at.search)).toEqual(r);
    expect(resolveToUrl({ mpn: "LM1117", symbol: "", maker: "  " })).toBe("/datasheets/resolve/LM1117");
    expect(parseResolveUrl("/datasheets/resolve/LM1117", "?maker=")).toEqual({ mpn: "LM1117", symbol: "" });
  });

  // agni issue 1212: the viewer's parts panel links a cited parameter to its page.
  it("round-trips the page a citation names, and drops one that is not a page", () => {
    const r = { mpn: "LM1117", symbol: "VIN", maker: "Texas Instruments", page: 5 };
    const url = resolveToUrl(r);
    expect(url).toBe("/datasheets/resolve/LM1117/VIN?maker=Texas+Instruments&page=5");
    const at = new URL(url, "https://example.test");
    expect(parseResolveUrl(at.pathname, at.search)).toEqual(r);
    expect(resolveToUrl({ mpn: "LM1117", symbol: "VIN", page: 0 })).toBe("/datasheets/resolve/LM1117/VIN");
    expect(parseResolveUrl("/datasheets/resolve/LM1117/VIN", "?page=0")).toEqual({ mpn: "LM1117", symbol: "VIN" });
    expect(parseResolveUrl("/datasheets/resolve/LM1117/VIN", "?page=x")).toEqual({ mpn: "LM1117", symbol: "VIN" });
    expect(parseResolveUrl("/datasheets/resolve/LM1117/VIN", "?page=2.5")).toEqual({ mpn: "LM1117", symbol: "VIN" });
  });

  it("reads no part from a URL that is not a resolve URL", () => {
    expect(parseResolveUrl("/datasheets/resolve/")).toBeNull();
    expect(parseResolveUrl("/datasheets/mounts/ds/ti/LM1117.pdf")).toBeNull();
    expect(parseDsUrl("/datasheets/resolve/RP2040/IOVDD")).toEqual(emptyDs());
  });

  it("round-trips a pushed datasheet's page by its PDF's hash", () => {
    const id = "19068bb66f42e6c257ecd88324a405378b050e8b5e210c72dc8a81771d51d97c";
    expect(pushedToUrl(id)).toBe(`/datasheets/${id}`);
    expect(pushedToUrl(`datasheets/${id}`)).toBe(`/datasheets/${id}`);
    expect(parsePushedUrl(pushedToUrl(id))).toBe(id);
    expect(parsePushedUrl(`/datasheets/${id}/`)).toBe(id);
  });

  it("round-trips the workbench over a pushed datasheet, apart from its page", () => {
    const id = "19068bb66f42e6c257ecd88324a405378b050e8b5e210c72dc8a81771d51d97c";
    expect(transcribeToUrl(`datasheets/${id}`)).toBe(`/datasheets/${id}/transcribe`);
    expect(parseTranscribeUrl(transcribeToUrl(id))).toBe(id);
    expect(parsePushedUrl(transcribeToUrl(id))).toBeNull();
    expect(parseTranscribeUrl(pushedToUrl(id))).toBeNull();
  });

  it("reads no pushed datasheet from other workbench paths", () => {
    expect(parsePushedUrl("/datasheets/")).toBeNull();
    expect(parsePushedUrl("/datasheets/healthz")).toBeNull();
    expect(parsePushedUrl("/datasheets/resolve/LM1117")).toBeNull();
    expect(parsePushedUrl(`/datasheets/${"A".repeat(64)}`)).toBeNull();
  });
});

