// The demo journeys (agni issue 1545, mission #1442), played through tsappkit-walk (agni issue 2713).
// In the gate, every journey in journeys.ts plays in the walk's check mode and checks each step, on
// the cut of Jetson unless the journey names another design, so a journey that breaks fails here and
// names the step it broke at.
//
// `make try JOURNEY=<name>` sets TRY and plays one journey at a pace a viewer can follow. The walk
// shows a caption before each step and moves a pointer to what it clicks, so the viewer itself
// carries no demo code.
// - Headed, the default, the walk runs live and hands the browser to the reviewer when the journey
//   ends, or before the step UNTIL names, until they close its window. STEP=1 puts a Next button in
//   the page, and each step waits for it. RECORD=1 records the window, the reviewer's own clicks
//   included, as DEMO_OUT/<name>-try.mp4 once it closes, and HANDOVER=0 closes it when the journey
//   ends.
// - HEADED=0 records the journey as DEMO_OUT/<name>.mp4 at 1080p after a title card, for the docsite
//   and release notes, with the walk's screenshots and guide.md beside it in DEMO_OUT/<name>-walk.
//   Playwright records from the moment the page exists, so the video is cut to start at the title card.

import { execFileSync } from "node:child_process";
import { existsSync, mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { describe, expect, inject, it } from "vitest";
import type { Page } from "playwright-core";
import { type WalkOptions, type WalkResult, walk, WalkError } from "@panyam/tsappkit-walk";
import { chromePath, headed } from "./browser.js";
import { type Design, type Journey, designs, journeyNames, journeys, readingTime, stepsFor, testPace, viewerPace } from "./journeys.js";
import { playedSteps, stepsBefore } from "./trysteps.js";

const base = (): string => inject("baseUrl");
const out = process.env.DEMO_OUT || "/tmp/agni-demo";
const only = process.env.JOURNEY ?? "";
const recordOn = process.env.DEMO_DESIGN ?? "jetson";
const trying = process.env.TRY === "1";


// walkJourney plays a journey on a design through tsappkit-walk (agni issue 2713). A step that throws
// stops the journey, and the error names the journey, the step's number among those the design plays,
// its caption and the cause. The walk's overlay lets every click through, as the journeys click the
// canvas by its coordinates. o sets the mode and anything else the run needs.
async function walkJourney(j: Journey, d: Design, o: Partial<WalkOptions> & Pick<WalkOptions, "mode">): Promise<WalkResult> {
  const steps = stepsFor(j, d, base());
  try {
    return await walk(steps, {
      url: "about:blank",
      launch: { headless: !headed, executablePath: chromePath() },
      viewport: { width: 1400, height: 1000 },
      context: { reducedMotion: "reduce" },
      block: false,
      log: () => {},
      out: mkdtempSync(join(tmpdir(), `agni-walk-${j.name}-`)),
      ...o,
    });
  } catch (e) {
    if (!(e instanceof WalkError)) throw e;
    const cause = e.message.replace(/^step \d+ \([^)]*\): /, "");
    throw new Error(`${j.name} broke at step ${e.index + 1}, "${steps[e.index].text}": ${cause}`);
  }
}

describe("the demo journeys, at test pace on the gate's designs", () => {
  // The mission asks that a broken journey fail with the step it broke at, so a video never goes
  // stale without anyone noticing.
  it("names the step a broken journey stopped at", async () => {
    const broken: Journey = {
      name: "broken",
      title: "Broken",
      steps: [
        { caption: "First", run: async () => {} },
        { caption: "Second", run: async () => { throw new Error("R0 is not in the answer"); } },
        { caption: "Third", run: async () => {} },
      ],
    };
    const ran: string[] = [];
    broken.steps = broken.steps.map((s) => ({ ...s, run: async (r, d) => { ran.push(s.caption as string); await s.run(r, d); } }));
    await expect(walkJourney(broken, designs.cut, { mode: "check" })).rejects.toThrow('broken broke at step 2, "Second": R0 is not in the answer');
    expect(ran).not.toContain("Third");
  });

  // make try stops before the step UNTIL names, and with STEP=1 waits for Next before each step.
  it("stops before the step it is told to, and waits before each step it plays", async () => {
    const ran: string[] = [];
    const steps = ["First", "Second", "Third"].map((caption) => ({ caption, run: async () => void ran.push(caption) }));
    const j: Journey = { name: "three", title: "Three", steps };
    let waited = 0;
    // Live mode asks before each step it plays, and until stops before the third.
    await walkJourney(j, designs.cut, { mode: "live", pace: testPace, until: 3, ask: async () => { waited++; return ""; } });
    expect(ran).toEqual(["First", "Second"]);
    expect(waited).toBe(2);
    ran.length = 0;
    await walkJourney(j, designs.cut, { mode: "check" });
    expect(ran).toEqual(["First", "Second", "Third"]);
  });

  for (const j of journeys) {
    it(`plays ${j.name}`, async () => {
      const d = designs[j.gate ?? "cut"];
      if (!d) throw new Error(`${j.name} names no design ${j.gate}`);
      const errors: string[] = [];
      const played = await walkJourney(j, d, {
        mode: "check",
        setup: (context) => void context.on("page", (p) => p.on("pageerror", (e) => errors.push(String(e)))),
      });
      // A count guard: a walk that played none of the journey's steps would pass with no errors.
      expect(played.steps.length).toBe(stepsFor(j, d, base()).length);
      expect(errors).toEqual([]);
    }, 180_000);
  }
});

function titleCard(title: string, about: string): string {
  return `<!doctype html><html><body style="margin:0;height:100vh;display:flex;flex-direction:column;align-items:center;justify-content:center;background:#141821;color:#fff;font-family:-apple-system,'Segoe UI',Helvetica,Arial,sans-serif">
<div style="font-size:64px;font-weight:600">${title}</div><div style="font-size:30px;margin-top:20px;opacity:0.75">agni, on ${about}</div></body></html>`;
}

// toMp4 turns a page's webm into an mp4 a chat or a release note can play, cut to start cutAt seconds
// in, and answers its size as ffprobe reads it, such as "1920,1080".
function toMp4(webm: string, mp4: string, cutAt: number): string {
  execFileSync("ffmpeg", ["-y", "-loglevel", "error", "-ss", cutAt.toFixed(2), "-i", webm, "-c:v", "libx264", "-preset", "slow", "-crf", "18", "-pix_fmt", "yuv420p", "-movflags", "+faststart", mp4]);
  return execFileSync("ffprobe", ["-v", "error", "-select_streams", "v:0", "-show_entries", "stream=width,height", "-of", "csv=p=0", mp4]).toString().trim();
}

// SVG_FIRST makes a page open in SVG, as the gate and the recording do in headless Chrome. The
// journeys check the board's SVG elements, and a visible Chrome on a hardware GPU would open the board
// in WebGL. The viewer chooses WebGL only when a context asked with failIfMajorPerformanceCaveat
// succeeds (web/src/rendercaps.ts), and nothing else asks that way. So refusing that one request
// changes the default and leaves the WebGL box working on the real GPU once the browser is handed over.
const SVG_FIRST = `
(() => {
  const getContext = HTMLCanvasElement.prototype.getContext;
  HTMLCanvasElement.prototype.getContext = function (kind, opts) {
    if (opts && opts.failIfMajorPerformanceCaveat) return null;
    return getContext.call(this, kind, opts);
  };
})();
`;

// A day, as the test timeout. A reviewer closes the window when they are done, and the run ends then.
const reviewerTime = 24 * 60 * 60 * 1000;

// The size of a recording made headless, for the docsite, the README and release notes.
const published = { width: 1920, height: 1080 };

// DEMO_LOOK gives the walk's caption the look agni's demo videos have always had: a bar along the
// bottom of the page, over a page that isn't dimmed. A journey centres its subject in the view, and
// the tour puts a step's caption in the middle of the page when the step names no target, over the
// subject. The tour reads its dimming from --tsappkit-tour-dim and places its panel inline, so a
// stylesheet that wins over the inline style moves it.
const DEMO_LOOK = `
(() => {
  const add = () => {
    if (document.getElementById("demo-look")) return;
    const style = document.createElement("style");
    style.id = "demo-look";
    style.textContent = ":root { --tsappkit-tour-dim: transparent; }" +
      ".tsappkit-tour-panel { top: auto !important; bottom: 48px !important; left: 50% !important; right: auto !important;" +
      " transform: translateX(-50%) !important; max-width: 80% !important; width: auto !important;" +
      " font: 500 28px/1.3 -apple-system, 'Segoe UI', Helvetica, Arial, sans-serif !important; }";
    document.documentElement.append(style);
  };
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", add); else add();
})();
`;

// NEXT_BUTTON puts a Next button in the page for make try's STEP=1, as window.__demoNext, which
// resolves when it is clicked. It sits above the walk's caption and takes the click itself.
const NEXT_BUTTON = `
(() => {
  window.__demoNext = () => new Promise((done) => {
    const b = document.createElement("button");
    b.textContent = "Next";
    Object.assign(b.style, { position: "fixed", right: "32px", bottom: "32px", zIndex: "2147483647", padding: "8px 22px",
      borderRadius: "6px", border: "none", background: "#ffc400", color: "#141821", font: "600 22px/1.2 sans-serif", cursor: "pointer" });
    b.onclick = () => { b.remove(); done(); };
    document.documentElement.append(b);
  });
})();
`;

describe.runIf(trying)("a journey to try or record", () => {
  it(`tries ${only || "a journey"}`, async () => {
    const j = journeys.find((x) => x.name === only);
    if (!j) throw new Error(`JOURNEY=${only} names no journey; the journeys are ${journeyNames().join(", ")}`);
    const d = designs[recordOn];
    if (!d) throw new Error(`DEMO_DESIGN=${recordOn} names no design; use ${Object.keys(designs).join(", ")}`);
    const played = playedSteps(j, d);
    // Written straight to stdout, since vitest holds a test's console output until the test ends, and
    // this one ends when the reviewer closes the window.
    const say = (text: string) => void process.stdout.write(`${text}\n`);
    say(`${j.name} on ${d.label}, where UNTIL=<number> stops before a step:\n${played.map((p) => `  ${p.n}. ${p.caption}`).join("\n")}`);
    // An unknown UNTIL fails here, before the browser opens a page.
    const stop = stepsBefore(j, d, process.env.UNTIL ?? "");
    // Headless there is no one to hand over to, so the run records the journey at the published size,
    // after a title card, and checks the page logged no error. Headed it records only on RECORD=1.
    const record = !headed || process.env.RECORD === "1";
    const handOver = headed && process.env.HANDOVER !== "0";
    if (record) mkdirSync(out, { recursive: true });

    // The walk opens the viewer first, as a returning reader does, so the Load page stays out of the
    // picture. Its first step waits for the sheet, then shows the title: a card when recording for the
    // docsite, a caption over the viewer otherwise. The recording is cut to start there.
    const began = Date.now();
    let cut = 0;
    let page: Page | undefined;
    const title = {
      id: "title",
      text: `${j.title}, on ${d.label}`,
      before: async (b: { page: Page }) => {
        page = b.page;
        await b.page.waitForSelector("#svg-view svg", { timeout: 180_000 });
        if (!headed) await b.page.setContent(titleCard(j.title, d.label));
        cut = (Date.now() - began) / 1000;
      },
    };
    const steps = [title, ...stepsFor(j, d, base())];
    // The title is step 1 of the walk, so a journey's step n is the walk's n + 1.
    const until = stop < played.length ? stop + 2 : undefined;
    // Live mode asks before each step. A reviewer with STEP=1 presses Next in the page, and anyone
    // else reads the caption for its time. A failed step stops the run, as it always has.
    const next = async (question: string): Promise<string> => {
      if (question.includes("r to retry")) return "q";
      if (!page || page.isClosed()) return "";
      if (process.env.STEP === "1") await page.evaluate(() => (window as unknown as { __demoNext: () => Promise<void> }).__demoNext());
      else {
        const text = await page.locator(".tsappkit-tour-text").textContent().catch(() => "");
        await page.waitForTimeout(readingTime(viewerPace, text ?? ""));
      }
      return "";
    };
    const errors: string[] = [];
    const walkOut = join(out, `${j.name}-walk`);
    let failed: unknown;
    try {
      await walk(steps, {
        url: `${base()}/mounts/${d.mount}/${d.path}/view?mode=svg`,
        mode: headed ? "live" : "record",
        pace: viewerPace,
        ...(headed ? { ask: next } : {}),
        until,
        handOver,
        video: record,
        // The view glides to each subject, as a reader without reduced motion sees it.
        context: { reducedMotion: "no-preference" },
        viewport: headed ? null : published,
        block: false,
        launch: { headless: !headed, executablePath: chromePath(), args: headed ? ["--start-maximized"] : [] },
        setup: async (context) => {
          await context.addInitScript(SVG_FIRST);
          await context.addInitScript(NEXT_BUTTON);
          await context.addInitScript(DEMO_LOOK);
          context.on("page", (p) => p.on("pageerror", (e) => errors.push(String(e))));
        },
        title: j.title,
        out: walkOut,
        log: say,
      });
    } catch (e) {
      failed = e;
    }
    // The video is written after a broken step too, so it shows where the journey broke.
    const webm = join(walkOut, "walk.webm");
    if (record && existsSync(webm)) {
      const mp4 = join(out, headed ? `${j.name}-try.mp4` : `${j.name}.mp4`);
      const probed = toMp4(webm, mp4, cut);
      rmSync(webm, { force: true });
      say(`wrote ${mp4} (${probed.replace(",", " by ")})`);
      if (!headed) expect(probed).toBe(`${published.width},${published.height}`);
    }
    if (failed) {
      // A reviewer who closes the window part way through has finished trying, which is no failure.
      if (headed && page?.isClosed()) return;
      if (failed instanceof WalkError && failed.index > 0) {
        throw new Error(`${j.name} broke at step ${failed.index}, "${steps[failed.index].text}": ${failed.message.replace(/^step \d+ \([^)]*\): /, "")}`);
      }
      throw failed;
    }
    if (!handOver) expect(errors).toEqual([]);
  }, reviewerTime);
});
