import { DEFAULT_FONT_STACK, type Label, type Image } from "./packed.js";
import { captionNotes, type CaptionMode } from "./cellcaption.js";
import type { CameraView } from "./camera.js";
import type { Turn } from "./orient.js";
import type { Vec3 } from "./stackcamera.js";
import { planeMatrix } from "./stacktext.js";
import type { Recolour } from "./layercolours.js";
import { themed, type Theme } from "./theme.js";

const SVGNS = "http://www.w3.org/2000/svg";

// Browsers clamp an SVG <text> font-size to a few thousand px, applied before any ancestor
// transform. The overlay bakes text at world coordinates and shrinks the layer with one tiny CSS
// scale, so a nanometer-scale font-size (1.27e6 user units for 1.27 mm) hits the clamp and then
// shrinks to a sub-pixel glyph, taking the images on the same layer with it. So the overlay divides
// the baked space by a per-sheet factor that puts the largest font-size near SAFE_FONT_UNITS, and
// update() multiplies the CSS scale back by it. The clamp ignores a CSS scale, so geometry is unchanged.
const SAFE_FONT_UNITS = 2000;

// appendRuns writes a label's markup runs into its <text> as <tspan>s, styled as core/render/svg.go's
// markupSpans styles them: an overbar as an overline, and a subscript or superscript smaller and
// off the baseline. A plain run is a bare text node.
export function appendRuns(t: Element, runs: { text: string; kind: number }[]): void {
  for (const r of runs) {
    if (r.kind === 0) {
      t.appendChild(document.createTextNode(r.text));
      continue;
    }
    const s = document.createElementNS(SVGNS, "tspan");
    if (r.kind === 1) s.setAttribute("text-decoration", "overline");
    else {
      s.setAttribute("baseline-shift", r.kind === 2 ? "sub" : "super");
      s.setAttribute("font-size", "70%");
    }
    s.textContent = r.text;
    t.appendChild(s);
  }
}

// bakeDivisor picks the per-sheet divisor that brings the largest font-size near SAFE_FONT_UNITS.
// It never goes below 1, so a sheet already under the clamp is baked unchanged.
export function bakeDivisor(maxFontUnits: number): number {
  return maxFontUnits > SAFE_FONT_UNITS ? maxFontUnits / SAFE_FONT_UNITS : 1;
}

// imageAttrs computes the SVG <image> attributes for a sheet image in the overlay's Y-flipped
// world space. The image's world min corner is (x, y) and it spans w/h, so its top edge is the
// world max-Y. Baked (y -> -y), that edge is -(y + h), the SVG top-left, and the image draws down
// from there.
// Rotation and mirror follow core/render/svg.go's drawImage about the image center, in the baked
// space. k is the shared bake multiplier (1 / bakeScale) that keeps images in the labels' user
// space, and defaults to 1 (no rescale).
export function imageAttrs(
  im: Image,
  k = 1,
): {
  x: number;
  y: number;
  width: number;
  height: number;
  href: string;
  transform?: string;
} {
  const bakedY = -(im.y + im.h);
  const attrs = { x: im.x * k, y: bakedY * k, width: im.w * k, height: im.h * k, href: im.href };
  if (!im.rotationDeg && !im.mirror) return attrs;
  const cx = (im.x + im.w / 2) * k;
  const cy = (bakedY + im.h / 2) * k;
  let t = im.rotationDeg ? `rotate(${im.rotationDeg} ${cx} ${cy})` : "";
  if (im.mirror) t += `${t ? " " : ""}translate(${2 * cx} 0) scale(-1 1)`;
  return { ...attrs, transform: t };
}

// naturalTextWidth estimates a run's rendered width in fontSize units as ~0.6*fontSize per code
// point, mirroring core/render/svg.go's naturalTextWidthPx. setContent uses it to decide whether a
// box-bounded caption needs condensing. DEFAULT_FONT_STACK is proportional, so 0.6 is an average.
// core/render/svg.go's glyphAdvanceEm holds the calibration, and both must change together.
export function naturalTextWidth(text: string, fontSize: number): number {
  return 0.6 * fontSize * [...text].length;
}

// lineHeight is the multiplier on font size for stacking multi-line label text. It mirrors
// core/render/svg.go's lineHeight so both backends stack the same way.
export const lineHeight = 1.2;

// splitLabelLines splits a label's (possibly multi-line) text into per-line runs, each stacked one
// line height below the previous in the baked Y-down space. EDIF %10% decodes to a real newline,
// for example in an OrCAD table-of-contents sheet list. An SVG <text> does not break on a newline,
// so the overlay emits one <text> per line as core/render/svg.go's drawText does. A single-line
// label yields one run at bakedY0.
export function splitLabelLines(
  text: string,
  bakedY0: number,
  fontPx: number,
  justify = "",
): { text: string; y: number }[] {
  const lines = text.split("\n");
  const step = fontPx * lineHeight;
  // A justify anchors the whole BLOCK, not its first line, so only a top-anchored block starts at
  // the anchor. A bottom-anchored block grows up from it, and a centered one grows both ways. This
  // mirrors core/render/svg.go's blockTop, whose comment says why this is not cosmetic. The baked
  // space is Y-DOWN (labels are stored at -y), so "up" is a NEGATIVE offset here, the same sign as
  // in the SVG backend.
  const span = (lines.length - 1) * step;
  let top = bakedY0;
  if (lines.length > 1 && !justify.includes("top")) {
    top = justify.includes("bottom") ? bakedY0 - span : bakedY0 - span / 2;
  }
  return lines.map((line, n) => ({ text: line, y: top + n * step }));
}

// justify -> SVG text-anchor / dominant-baseline, mirroring core/render/svg.go's justifyText so the
// overlay aligns text the same way the SVG oracle does.
export function labelAnchor(justify: string): string {
  if (justify.includes("left")) return "start";
  if (justify.includes("right")) return "end";
  return "middle";
}
export function labelBaseline(justify: string): string {
  if (justify.includes("top")) return "text-before-edge";
  if (justify.includes("bottom")) return "text-after-edge";
  return "central";
}

// overlayTransform maps world -> CSS pixels for the whole label layer as a uniform scale plus a
// translation, applied as one GPU-composited CSS transform. worldPerPixel is world units per
// DEVICE pixel and the overlay is in CSS pixels, so scale divides by dpr. With labels baked at
// (x, -y), screen = (tx + x*scale, ty - y*scale), i.e. Y-up with upright glyphs.
export function overlayTransform(
  view: CameraView,
  cssW: number,
  cssH: number,
  dpr: number,
): { scale: number; tx: number; ty: number } {
  const scale = 1 / (view.worldPerPixel * dpr);
  return { scale, tx: cssW / 2 - view.centerX * scale, ty: cssH / 2 + view.centerY * scale };
}

const UPRIGHT_TURN: Turn = { a: 1, b: 0, c: 0, d: 1 };

// turnedOverlayCss is the overlay layer's CSS transform. Upright it is overlayTransform's translate
// and scale. A turned view turns the layer about the view's centre by the camera's turn, so the text
// stays on the geometry the camera turned (agni issue 1368). bakeScale undoes the per-sheet shrink
// baked into the coordinates (see setContent).
export function turnedOverlayCss(view: CameraView, cssW: number, cssH: number, dpr: number, bakeScale: number, turn: Turn): string {
  const { scale, tx, ty } = overlayTransform(view, cssW, cssH, dpr);
  const s = scale * bakeScale;
  if (turn.a === 1 && turn.b === 0 && turn.c === 0 && turn.d === 1) return `translate(${tx}px, ${ty}px) scale(${s})`;
  // Baked coordinates are (x, -y) over bakeScale, so the view's centre sits at (cx, -cy) over it.
  const bx = -view.centerX / bakeScale;
  const by = view.centerY / bakeScale;
  return `translate(${cssW / 2}px, ${cssH / 2}px) matrix(${turn.a}, ${turn.b}, ${turn.c}, ${turn.d}, 0, 0) scale(${s}) translate(${bx}px, ${by}px)`;
}

// TextOverlay draws schematic text over the WebGL canvas as an SVG layer, since a GPU line
// pipeline renders no glyphs. Text nodes are positioned once per sheet in a Y-flipped world
// space (y -> -y), so glyphs are upright. Pan/zoom is a single CSS transform on the <svg>
// layer, a translate plus a uniform scale. The browser composites that transform on the GPU in
// lockstep with the canvas, so a frame costs one style write and no per-node relayout.
// pointer-events are off, so the layer never intercepts canvas input. hide() removes it in
// non-WebGL modes.
// CAPTION_MARK_FILL colours the ≠ after a caption that isn't its part's MPN. Amber reads on the light
// and the dark page.
const CAPTION_MARK_FILL = "#d97706";

export class TextOverlay {
  private svg: SVGSVGElement;
  // Per-sheet divisor from bakeDivisor (see SAFE_FONT_UNITS). update() multiplies the CSS scale by it.
  private bakeScale = 1;

  constructor(host: HTMLElement) {
    const svg = document.createElementNS(SVGNS, "svg");
    svg.setAttribute("width", "1");
    svg.setAttribute("height", "1");
    Object.assign(svg.style, {
      position: "absolute",
      left: "0",
      top: "0",
      overflow: "visible", // text sits at world coords, well outside the 1x1 box
      transformOrigin: "0 0",
      pointerEvents: "none",
    });
    host.appendChild(svg);
    this.svg = svg;
  }

  // setContent rebuilds the overlay for a new sheet. Raster images go first so text draws over
  // them, as the SVG backend layers them, then the text nodes in the given font family (chosen
  // server-side to match the SVG backend). Positions are baked in Y-flipped world space, and
  // update() does pan/zoom without touching them.
  setContent(images: Image[], labels: Label[], fontFamily: string): void {
    this.svg.style.fontFamily = fontFamily || DEFAULT_FONT_STACK;
    this.svg.replaceChildren();
    this.planes = new Map();
    // A plane recoloured by placeOnPlanes sets --look-fill, and this rule outranks each text's own
    // fill attribute.
    const style = document.createElementNS(SVGNS, "style");
    style.textContent = "g[data-look-fill] text { fill: var(--look-fill); }";
    this.svg.appendChild(style);
    // Images share the layer, so they bake with the same multiplier as the labels.
    const maxFont = labels.reduce((mx, l) => Math.max(mx, l.height), 0);
    this.bakeScale = bakeDivisor(maxFont);
    const k = 1 / this.bakeScale;
    for (const im of images) {
      const a = imageAttrs(im, k);
      const el = document.createElementNS(SVGNS, "image");
      el.setAttribute("x", String(a.x));
      el.setAttribute("y", String(a.y));
      el.setAttribute("width", String(a.width));
      el.setAttribute("height", String(a.height));
      el.setAttribute("href", a.href);
      if (a.transform) el.setAttribute("transform", a.transform);
      this.svg.appendChild(el);
    }
    this.labelEls = [];
    this.labels = labels;
    this.marked = [];
    this.occluded = new Set();
    for (const l of labels) {
      const entry = { x: l.x, y: l.y, group: l.group ?? 0, els: [] as SVGElement[] };
      this.labelEls.push(entry);
      const x = l.x * k;
      const fontPx = l.height * k;
      // One <text> per line; see splitLabelLines.
      for (const line of splitLabelLines(l.text, -l.y * k, fontPx, l.justify)) {
        const t = document.createElementNS(SVGNS, "text");
        t.setAttribute("x", String(x));
        t.setAttribute("y", String(line.y));
        t.setAttribute("font-size", String(fontPx));
        if (l.fontFamily) t.setAttribute("font-family", l.fontFamily);
        t.setAttribute("data-fill", l.color);
        t.setAttribute("text-anchor", labelAnchor(l.justify));
        t.setAttribute("dominant-baseline", labelBaseline(l.justify));
        // A board text whose run length the engine knows draws at exactly that length, as the SVG
        // backend's BoardSVG does.
        if (l.width && l.width > 0) {
          t.setAttribute("textLength", String(l.width * k));
          t.setAttribute("lengthAdjust", "spacingAndGlyphs");
        } else if (l.maxWidth > 0) {
          // A box-bounded caption (maxWidth > 0) is condensed to fit its symbol box width rather
          // than spilling past it, matching core/render/svg.go's drawText. textLength forces the run
          // to that width (baked by k, like x/height) and lengthAdjust squeezes glyphs
          // horizontally, keeping the font height. This applies only when the caption would
          // otherwise overflow, so a short caption is not stretched.
          const maxW = l.maxWidth * k;
          if (naturalTextWidth(line.text, fontPx) > maxW) {
            t.setAttribute("textLength", String(maxW));
            t.setAttribute("lengthAdjust", "spacingAndGlyphs");
          }
        }
        // Rotation is per-label and static, in world CCW degrees. The baked Y-down space makes SVG's
        // clockwise-positive rotate() match, as in the SVG backend.
        const turned = l.rotationDeg ? `rotate(${l.rotationDeg} ${x} ${line.y})` : "";
        // A mirrored label flips about its anchor first, then turns, as BoardSVG's boardTextTransform
        // draws back-side text (agni issue 1368).
        const mirrored = l.mirror ? `translate(${2 * x} 0) scale(-1 1)` : "";
        const transform = [turned, mirrored].filter(Boolean).join(" ");
        if (transform) t.setAttribute("transform", transform);
        if (l.runs.length > 0 && !l.text.includes("\n")) appendRuns(t, l.runs);
        else t.textContent = line.text;
        if (l.group) t.setAttribute("data-group", String(l.group));
        // Its kind lets the reader show, hide or thin each kind of board text (agni issue 2251).
        if (l.textKind) t.setAttribute("data-text-kind", l.textKind);
        entry.els.push(t);
        this.plane(l.group ?? 0).appendChild(t);
      }
    }
    this.applyHidden();
    this.applyRecolour();
  }

  // planes holds one <g> per primitive group, holding that group's text, so the stack view can put
  // each group's text on its own plane (agni issue 1607). Images sit outside them.
  private planes = new Map<number, SVGGElement>();
  private onPlanes = false;

  private plane(group: number): SVGGElement {
    let g = this.planes.get(group);
    if (!g) {
      g = document.createElementNS(SVGNS, "g");
      g.setAttribute("data-plane", String(group));
      this.svg.appendChild(g);
      this.planes.set(group, g);
    }
    return g;
  }

  // placeOnPlanes puts each group's text on its plane in the stack view. place gives the world z of a
  // group's plane and the colour its text takes, or null to hide the group's text. project and dpr
  // are the stack camera's, for planeMatrix. Images hide while the text sits on planes.
  placeOnPlanes(project: (p: Vec3) => { x: number; y: number }, dpr: number, place: (group: number) => { z: number; fill?: string } | null): void {
    this.onPlanes = true;
    this.svg.style.transform = "none";
    for (const el of this.svg.querySelectorAll<SVGElement>(":scope > image")) el.style.display = "none";
    const byZ = new Map<number, string>();
    for (const [group, g] of this.planes) {
      const at = place(group);
      if (!at) {
        g.style.display = "none";
        continue;
      }
      let m = byZ.get(at.z);
      if (m === undefined) {
        m = `matrix(${planeMatrix(project, at.z, this.bakeScale, dpr).join(" ")})`;
        byZ.set(at.z, m);
      }
      g.style.display = "";
      g.setAttribute("transform", m);
      if (at.fill) {
        g.setAttribute("data-look-fill", "");
        g.style.setProperty("--look-fill", at.fill);
      } else {
        g.removeAttribute("data-look-fill");
        g.style.removeProperty("--look-fill");
      }
    }
  }

  // labelEls holds each label's world anchor, its group and the <text> elements it drew, in the
  // order setContent took them, for the stack view's occlusion (agni issue 1657).
  private labelEls: { x: number; y: number; group: number; els: SVGElement[] }[] = [];
  private occluded = new Set<number>();

  // anchors lists each label's world anchor and group, in setContent's order.
  anchors(): readonly { x: number; y: number; group: number }[] {
    return this.labelEls;
  }

  // setOccluded hides the labels whose indexes it names, and shows the rest. It hides by
  // visibility, so a group the reader hid, which hides by display, stays hidden either way.
  setOccluded(hidden: ReadonlySet<number>): void {
    for (const i of this.occluded) if (!hidden.has(i)) for (const el of this.labelEls[i]?.els ?? []) el.style.visibility = "";
    for (const i of hidden) if (!this.occluded.has(i)) for (const el of this.labelEls[i]?.els ?? []) el.style.visibility = "hidden";
    this.occluded = new Set(hidden);
  }

  // flat takes the text off the stack view's planes, back to the flat layer update() moves.
  flat(): void {
    if (!this.onPlanes) return;
    this.onPlanes = false;
    for (const el of this.svg.querySelectorAll<SVGElement>(":scope > image")) el.style.display = "";
    for (const g of this.planes.values()) {
      g.style.display = "";
      g.removeAttribute("transform");
      g.removeAttribute("data-look-fill");
      g.style.removeProperty("--look-fill");
    }
  }

  // setHiddenGroups hides the text of hidden primitive groups, so a board's silkscreen text hides
  // with its layer as its graphics do (agni 1351). It is kept across setContent.
  setHiddenGroups(groups: Iterable<number>): void {
    this.hidden = new Set(groups);
    this.applyHidden();
  }
  private hidden = new Set<number>();

  // setRecolour draws the text of a reader's recoloured layers in the reader's colour (agni issue
  // 2179). A text keeps the colour it was packed in unless its group and that colour match a change.
  // The change rewrites the fill attribute, so the stack view's board look, a style rule, still wins.
  // It is kept across setContent.
  setRecolour(changes: readonly Recolour[]): void {
    this.recolour = new Map();
    for (const ch of changes) for (const g of ch.groups) this.recolour.set(`${g} ${ch.from}`, ch.to);
    this.applyRecolour();
  }
  private recolour = new Map<string, string>();

  // setTheme draws the text in the theme's colours (agni issue 2179), as the renderer draws the
  // geometry. A reader's layer colour wins over it. It is kept across setContent.
  setTheme(theme: Theme): void {
    this.theme = theme;
    this.applyRecolour();
  }
  private theme: Theme = "light";

  private applyRecolour(): void {
    for (const el of this.svg.querySelectorAll<SVGElement>("text[data-fill]")) {
      const from = el.getAttribute("data-fill") ?? "";
      const to = this.recolour.get(`${el.getAttribute("data-group") ?? "0"} ${from.toLowerCase()}`);
      el.setAttribute("fill", to ?? themed(from, this.theme, true));
    }
  }

  private applyHidden(): void {
    for (const el of this.svg.querySelectorAll<SVGElement>("[data-group]")) {
      el.style.display = this.hidden.has(Number(el.getAttribute("data-group"))) ? "none" : "";
    }
  }

  // labels are the sheet's labels, in setContent's order, and marked the indexes of the captions
  // markCaptions changed.
  private labels: readonly Label[] = [];
  private marked: number[] = [];

  // markCaptions marks each Cell caption on the drawn sheet that differs from its part's MPN (agni
  // issue 2581). The caption shows its text for the mode, a small ≠ after it, and the note's hover
  // text, and it takes the pointer so hovering shows the part's MPN. Captions from an earlier call go
  // back to the export's text first. A null mpnOf marks none.
  markCaptions(mpnOf: ((refDes: string) => string | undefined) | null, mode: CaptionMode): void {
    const notes = mpnOf ? captionNotes(this.labels, mpnOf, mode) : [];
    for (const i of this.marked) {
      const el = this.labelEls[i]?.els[0];
      const l = this.labels[i];
      if (!el || !l) continue;
      el.textContent = "";
      if (l.runs.length > 0) appendRuns(el, l.runs);
      else el.textContent = l.text;
      el.removeAttribute("data-caption-differs");
      el.style.pointerEvents = "";
      el.style.cursor = "";
    }
    this.marked = [];
    for (const n of notes) {
      const el = this.labelEls[n.label]?.els;
      // A caption drawn on several lines keeps the export's text, since the note is one line.
      if (!el || el.length !== 1) continue;
      const t = el[0];
      t.textContent = n.text;
      const mark = document.createElementNS(SVGNS, "tspan");
      mark.setAttribute("class", "caption-mark");
      mark.setAttribute("baseline-shift", "super");
      mark.setAttribute("font-size", "70%");
      mark.setAttribute("fill", CAPTION_MARK_FILL);
      mark.textContent = "\u2009\u2260";
      const title = document.createElementNS(SVGNS, "title");
      title.textContent = n.title;
      t.append(mark, title);
      t.setAttribute("data-caption-differs", n.refDes);
      t.style.pointerEvents = "auto";
      t.style.cursor = "help";
      this.marked.push(n.label);
    }
  }

  // update applies overlayTransform from the same camera the WebGL renderer uses, turned by the
  // camera's turn.
  update(view: CameraView, cssW: number, cssH: number, dpr: number, turn: Turn = UPRIGHT_TURN): void {
    this.svg.style.transform = turnedOverlayCss(view, cssW, cssH, dpr, this.bakeScale, turn);
  }

  show(): void {
    this.svg.style.display = "";
  }
  hide(): void {
    this.svg.style.display = "none";
  }
}
