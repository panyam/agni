import { describe, it, expect } from "vitest";
import { LIVE, PopoutDocuments, liveStyle } from "./popouts.js";

const tick = () => new Promise((r) => setTimeout(r, 0));

// A popout window's document as dockview leaves it: the page's rules copied in, one to a style. Each
// style here holds one rule, and jsdom gives a document with no window no sheets, so the copy takes
// each style's text.
function popoutOf(page: Document): Document {
  const doc = document.implementation.createHTMLDocument("popout");
  for (const src of page.head.querySelectorAll("style")) {
    if (!src.textContent) continue;
    const s = doc.createElement("style");
    s.textContent = src.textContent;
    doc.head.appendChild(s);
  }
  return doc;
}

describe("PopoutDocuments", () => {
  it("gives a window the page's theme and follows it", async () => {
    const page = document.implementation.createHTMLDocument("page");
    page.documentElement.setAttribute("data-theme", "dark");
    const doc = popoutOf(page);
    const p = new PopoutDocuments(page);
    p.opened(doc);
    expect(doc.documentElement.dataset.theme).toBe("dark");
    page.documentElement.setAttribute("data-theme", "light");
    await tick();
    expect(doc.documentElement.dataset.theme).toBe("light");
    p.closed(doc);
    page.documentElement.setAttribute("data-theme", "dark");
    await tick();
    expect(doc.documentElement.dataset.theme).toBe("light");
  });

  it("drops the stale copies of live rules, mirrors the live styles, and keeps them current", async () => {
    const page = document.implementation.createHTMLDocument("page");
    const fixed = page.createElement("style");
    fixed.textContent = ".a { color: red; }";
    page.head.appendChild(fixed);
    const live = liveStyle(page);
    live.textContent = ".hide-in1 { display: none; }";
    const doc = popoutOf(page);
    expect(doc.head.querySelectorAll("style").length).toBe(2);

    const p = new PopoutDocuments(page);
    p.opened(doc);
    const texts = () => [...doc.head.querySelectorAll("style")].map((s) => `${s.hasAttribute("data-live-copy") ? "live " : ""}${s.textContent}`);
    expect(texts()).toEqual([".a { color: red; }", "live .hide-in1 { display: none; }"]);

    live.textContent = ".hide-in2 { display: none; }";
    await tick();
    expect(texts()).toEqual([".a { color: red; }", "live .hide-in2 { display: none; }"]);

    const later = liveStyle(page);
    later.textContent = ".b { fill: blue; }";
    await tick();
    expect(texts()).toContain("live .b { fill: blue; }");

    p.closed(doc);
    expect(texts()).toEqual([".a { color: red; }"]);
    expect(live.hasAttribute(LIVE)).toBe(true);
  });
});
