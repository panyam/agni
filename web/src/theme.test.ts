import { describe, it, expect } from "vitest";
import { currentTheme, darkDrawingCss, onThemeChange, themed } from "./theme.js";

describe("themed", () => {
  it("keeps a colour in light and maps it to DarkStyle's in dark", () => {
    expect(themed("#FDFDFB", "light")).toBe("#FDFDFB");
    expect(themed("#fdfdfb", "dark")).toBe("#111111");
    expect(themed("#c1b61b", "dark")).toBe("#f2eda1");
    expect(themed("#c83434", "dark")).toBe("#c83434");
  });

  it("parts annotation text from free graphics, which share #333333 in light", () => {
    expect(themed("#333333", "dark", true)).toBe("#dddddd");
    expect(themed("#333333", "dark")).toBe("#bbbbbb");
  });
});

describe("darkDrawingCss", () => {
  it("scopes rules to the drawings with no specificity, and leaves text to the text colours", () => {
    const css = darkDrawingCss('[data-theme="dark"]', "#svg-view").split("\n");
    expect(css).toContain(':where([data-theme="dark"] :is(#svg-view)) :where([fill="#fdfdfb" i]:not(text, tspan)) { fill: #111111; }');
    expect(css).toContain(':where([data-theme="dark"] :is(#svg-view)) :where(:is(text, tspan)[fill="#333333" i]) { fill: #dddddd; }');
    expect(css).toContain(':where([data-theme="dark"] :is(#svg-view)) :where([stroke="#333333" i]) { stroke: #bbbbbb; }');
  });

  it("drops the scope for a parked image", () => {
    expect(darkDrawingCss("", "").split("\n")[0]).toMatch(/^:where\(\[fill=/);
  });
});

describe("onThemeChange", () => {
  it("hears <html data-theme> change, once per change", async () => {
    const root = document.documentElement;
    root.setAttribute("data-theme", "light");
    const heard: string[] = [];
    const stop = onThemeChange((t) => heard.push(t));
    root.setAttribute("data-theme", "dark");
    await Promise.resolve();
    root.setAttribute("data-theme", "dark");
    await Promise.resolve();
    expect(currentTheme()).toBe("dark");
    root.setAttribute("data-theme", "light");
    await Promise.resolve();
    stop();
    root.setAttribute("data-theme", "dark");
    await Promise.resolve();
    expect(heard).toEqual(["dark", "light"]);
    root.removeAttribute("data-theme");
  });
});
