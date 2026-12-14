// NetLabelOverlay draws net names on a board's copper over one surface (agni issue 2029). It sits in
// the surface's stage beside the measuring tool's overlay, and reads the board's map from the same
// BoardMeasurer, so it draws over WebGL and SVG alike. netlabels.ts decides which names fit and where.
//
// The names are SVG text in screen pixels, so they keep their size and read the right way round on a
// turned or flipped board. A view change asks for one placement on the next animation frame.

import type { BoardMeasurer } from "./measure.js";
import type { Feature, FeatureSet } from "./measurefeatures.js";
import { affineFrom, placeNetLabels, type NetLabel } from "./netlabels.js";
import { appendRuns } from "./textoverlay.js";

const SVG_NS = "http://www.w3.org/2000/svg";

export class NetLabelOverlay {
  private on = false;
  private paused = false;
  private features: FeatureSet | null = null;
  // lens is each net's colour-by value and colour (agni issue 2425), or null with the lens off.
  private lens: Map<string, { value: string; color: string }> | null = null;
  private shown: (f: Feature) => boolean = () => true;
  private loading = false;
  private frame = 0;
  private readonly root: SVGSVGElement;

  // load asks for the board's features the first time names show on a board. It answers null when the
  // surface draws no board.
  load: (() => Promise<FeatureSet | null>) | null = null;

  constructor(
    private readonly stage: HTMLElement,
    private readonly measurer: () => BoardMeasurer | null,
  ) {
    this.root = stage.ownerDocument.createElementNS(SVG_NS, "svg") as SVGSVGElement;
    this.root.classList.add("net-labels");
    this.root.dataset.netLabels = "0";
    this.root.style.display = "none";
    stage.appendChild(this.root);
  }

  get active(): boolean {
    return this.on;
  }

  // setActive shows or hides the names. The features load the first time they show over a board.
  setActive(on: boolean): void {
    if (on === this.on) return;
    this.on = on;
    this.redraw();
  }

  // setPaused hides the names while the view cannot show them flat, as in a board view's Stack (agni
  // issue 2182). active still reports the reader's setting, so resuming draws whatever it says by then.
  setPaused(paused: boolean): void {
    if (paused === this.paused) return;
    this.paused = paused;
    this.redraw();
  }

  // setFeatures hands the overlay a board's features, or null to forget them, and says which the reader
  // shows.
  setFeatures(set: FeatureSet | null, shown: (f: Feature) => boolean = () => true): void {
    this.features = set;
    this.shown = shown;
    this.redraw();
  }

  // setLens adds each net's lens value to its name, "PMIC_IO_1V8 · io", in the lens colour, so on
  // copper the lens colours the labels rather than every trace. Null takes the values off.
  setLens(lens: Map<string, { value: string; color: string }> | null): void {
    this.lens = lens;
    this.redraw();
  }

  // redraw places the names again on the next animation frame, as the view or the rows on show change.
  redraw(): void {
    if (this.frame) return;
    const raf = this.stage.ownerDocument.defaultView?.requestAnimationFrame;
    if (!raf) return this.place();
    this.frame = raf(() => {
      this.frame = 0;
      this.place();
    });
  }

  // place draws the names that fit now. It is redraw's work, run at once.
  place(): void {
    const measurer = this.showing() ? this.measurer() : null;
    if (!measurer) return this.draw([]);
    if (!this.features) {
      this.fetch();
      return this.draw([]);
    }
    const rect = this.stage.getBoundingClientRect();
    const map = affineFrom((p) => {
      const c = measurer.client(p);
      return c ? { x: c.x - rect.left, y: c.y - rect.top } : null;
    });
    if (!map) return this.draw([]);
    const t0 = performance.now();
    const labels = placeNetLabels(this.features.features, this.shown, map, { width: rect.width, height: rect.height });
    // The last placement's time, for a spec and the exercise to read.
    this.root.dataset.netLabelsMs = (performance.now() - t0).toFixed(1);
    this.draw(labels);
  }

  private fetch(): void {
    if (this.loading || !this.load) return;
    this.loading = true;
    this.load()
      .then((set) => {
        if (set && !this.features) this.setFeatures(set, this.shown);
      })
      .catch((e) => console.warn("agni: the board's features did not load", e))
      .finally(() => (this.loading = false));
  }

  private draw(labels: NetLabel[]): void {
    const doc = this.root.ownerDocument;
    const texts = labels.map((l) => {
      const t = doc.createElementNS(SVG_NS, "text");
      t.setAttribute("x", l.x.toFixed(1));
      t.setAttribute("y", l.y.toFixed(1));
      t.setAttribute("font-size", l.size.toFixed(1));
      if (l.angle) t.setAttribute("transform", `rotate(${l.angle.toFixed(1)} ${l.x.toFixed(1)} ${l.y.toFixed(1)})`);
      t.dataset.net = l.net;
      t.dataset.kind = l.kind;
      appendRuns(t, l.runs);
      const lens = this.lens?.get(l.net);
      if (lens) {
        t.style.fill = lens.color;
        t.dataset.lens = lens.value;
        t.append(doc.createTextNode(` · ${lens.value}`));
      }
      return t;
    });
    this.root.replaceChildren(...texts);
    this.root.dataset.netLabels = String(labels.length);
    this.root.style.display = this.showing() ? "" : "none";
  }

  private showing(): boolean {
    return this.on && !this.paused;
  }
}

// NetNamesSetting is whether a design's board draws net names, kept across reloads. Every board on the
// page reads one setting, so the canvas and each board view beside it follow the same toggle.
export class NetNamesSetting {
  private value: boolean;
  private readonly listeners = new Set<(on: boolean) => void>();

  constructor(
    private readonly storage: Storage | null,
    private readonly key: string,
  ) {
    this.value = storage?.getItem(key) === "1";
  }

  get on(): boolean {
    return this.value;
  }

  set(on: boolean): void {
    if (on === this.value) return;
    this.value = on;
    try {
      if (on) this.storage?.setItem(this.key, "1");
      else this.storage?.removeItem(this.key);
    } catch {
      // A full or refused store keeps the choice for this page alone.
    }
    for (const l of this.listeners) l(on);
  }

  toggle(): void {
    this.set(!this.value);
  }

  // subscribe calls fn now and on every change, and returns the call that stops it.
  subscribe(fn: (on: boolean) => void): () => void {
    this.listeners.add(fn);
    fn(this.value);
    return () => this.listeners.delete(fn);
  }
}

// netNamesKey is where a design's choice is stored, by the page's design path.
export function netNamesKey(path: string): string {
  return `agni.netNames:${path.replace(/\/view$/, "")}`;
}
