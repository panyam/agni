// The viewer's light and dark themes (agni issue 2179). tsappkit's ThemeManager keeps the reader's
// choice under "theme", light, dark or none for the system's, and sets <html data-theme> to the
// theme in effect. BasePage.html sets it before the page paints. The page's own colours are CSS
// variables that follow the attribute. A drawing the server rendered in DefaultStyle draws as
// DarkStyle would: SVG by style rules over the colours it carries, WebGL by mapping its packed
// colours. Nothing is fetched again when the theme changes.

import { ThemeManager } from "@panyam/tsappkit";
import { DARK_PALETTE } from "./darkpalette.js";

export type Theme = "light" | "dark";

// currentTheme is the theme in effect, as <html data-theme> says.
export function currentTheme(doc: Document = document): Theme {
  return doc.documentElement.getAttribute("data-theme") === "dark" ? "dark" : "light";
}

// onThemeChange calls back with the theme in effect each time <html data-theme> changes, and returns
// the function that stops it.
export function onThemeChange(l: (t: Theme) => void, doc: Document = document): () => void {
  let last = currentTheme(doc);
  const obs = new MutationObserver(() => {
    const t = currentTheme(doc);
    if (t === last) return;
    last = t;
    l(t);
  });
  obs.observe(doc.documentElement, { attributes: true, attributeFilter: ["data-theme"] });
  return () => obs.disconnect();
}

// themed is the colour a drawing draws hex in under the theme: hex itself in light, and DarkStyle's
// colour for it in dark. text says the colour is a text's, which maps through the text colours
// first.
export function themed(hex: string, theme: Theme, text = false): string {
  if (theme === "light") return hex;
  const h = hex.toLowerCase();
  return (text ? DARK_PALETTE.text[h] : undefined) ?? DARK_PALETTE.geometry[h] ?? (text ? undefined : DARK_PALETTE.text[h]) ?? hex;
}

// DRAWINGS are the hosts the server's SVG drawings sit in: the canvas, each sheet view, the two sides
// of a visual diff, and the Files page's preview.
export const DRAWINGS = '#svg-view, .sheetview-canvas, [id^="diff-svg-"], #browse-preview';

// darkDrawingCss is the style that draws a DefaultStyle SVG as DarkStyle would, for the drawings
// scope selects, when root matches. Each rule has no specificity, so a reader's own layer colour
// (layercolours.ts) still wins. A parked drawing is an image the page's rules never reach, so it
// takes the same rules with empty root and scope.
export function darkDrawingCss(root: string, scope: string): string {
  const at = (sel: string) => (root || scope ? `:where(${[root, scope ? `:is(${scope})` : ""].filter(Boolean).join(" ")}) ` : "") + `:where(${sel})`;
  const rules: string[] = [];
  for (const [from, to] of Object.entries(DARK_PALETTE.geometry)) {
    rules.push(`${at(`[fill="${from}" i]:not(text, tspan)`)} { fill: ${to}; }`);
    rules.push(`${at(`[stroke="${from}" i]`)} { stroke: ${to}; }`);
  }
  for (const from of new Set([...Object.keys(DARK_PALETTE.text), ...Object.keys(DARK_PALETTE.geometry)])) {
    rules.push(`${at(`:is(text, tspan)[fill="${from}" i]`)} { fill: ${themed(from, "dark", true)}; }`);
  }
  return rules.join("\n");
}

// installDarkDrawings puts the page's dark drawing rules in the document head once.
export function installDarkDrawings(doc: Document = document): void {
  if (doc.getElementById("dark-drawings")) return;
  const style = doc.createElement("style");
  style.id = "dark-drawings";
  style.textContent = darkDrawingCss('[data-theme="dark"]', DRAWINGS);
  doc.head.appendChild(style);
}

const LABELS: Record<string, string> = { light: "Light", dark: "Dark", system: "System" };

// themeButton makes button cycle the reader's theme, light to dark to the system's, showing the
// choice now in effect. With the system's choice the page follows the system as it changes.
export function themeButton(button: HTMLButtonElement, win: Window = window): void {
  const show = () => {
    const setting = ThemeManager.getCurrentThemeSetting();
    button.innerHTML = ThemeManager.getIconSVG(setting);
    button.dataset.theme = setting;
    button.title = `theme: ${LABELS[setting] ?? setting}, click for ${LABELS[ThemeManager.getNextTheme(setting)]}`;
    button.setAttribute("aria-label", button.title);
  };
  button.addEventListener("click", () => {
    ThemeManager.setTheme(ThemeManager.getNextTheme(ThemeManager.getCurrentThemeSetting()));
    show();
  });
  win.matchMedia?.("(prefers-color-scheme: dark)").addEventListener?.("change", () => {
    if (ThemeManager.getCurrentThemeSetting() === ThemeManager.SYSTEM) ThemeManager.initialize();
  });
  show();
}
