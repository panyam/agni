import { describe, it, expect } from "vitest";
import { readdirSync, readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

// Every page colour is a variable that BasePage.html defines for light and for dark (agni issue 2179).
// A rule that names a colour itself would stay light on a dark page, so the page CSS names none
// outside those two blocks, and every variable a page uses has both values.
const templates = join(dirname(fileURLToPath(import.meta.url)), "..", "templates");
const styles = (html: string): string => [...html.matchAll(/<style>([\s\S]*?)<\/style>/g)].map((m) => m[1]).join("\n");
const block = (css: string, head: string): string => {
  const at = css.indexOf(head);
  if (at < 0) throw new Error(`no ${head} block`);
  return css.slice(at, css.indexOf("}", at) + 1);
};
const defined = (css: string): Set<string> => new Set([...css.matchAll(/(--[\w-]+)\s*:/g)].map((m) => m[1]));

describe("the page's colours", () => {
  const base = styles(readFileSync(join(templates, "BasePage.html"), "utf8"));
  const light = block(base, ":root {");
  const dark = block(base, ':root[data-theme="dark"] {');
  const files = readdirSync(templates).filter((f) => f.endsWith(".html"));

  it("are defined for both themes", () => {
    expect(files.length).toBeGreaterThan(5);
    expect([...defined(light)].filter((v) => !defined(dark).has(v))).toEqual([]);
    expect(defined(light).size).toBeGreaterThan(100);
  });

  it("are named only through the variables", () => {
    for (const f of files) {
      let css = styles(readFileSync(join(templates, f), "utf8"));
      css = css.replace(light, "").replace(dark, "");
      const raw = [...css.matchAll(/#[0-9a-fA-F]{3,6}\b|:\s*[^;{}]*\b(?:white|black)\b|rgba?\(\s*\d/g)].map((m) => m[0]);
      // rgba is fine for a shadow or a scrim, which reads the same on either theme. A light one is a
      // background, which goes through --glass.
      const light255 = raw.filter((r) => !r.startsWith("rgb"));
      expect(light255, f).toEqual([]);
      expect(css.match(/background[^;{}]*rgba\(\s*255\s*,\s*255\s*,\s*255/g), f).toBeNull();
      for (const m of css.matchAll(/var\((--[\w-]+)\)/g)) expect(defined(light).has(m[1]), `${f} uses ${m[1]}`).toBe(true);
    }
  });
});
